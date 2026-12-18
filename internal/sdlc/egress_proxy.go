package sdlc

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (

	ProxyTokenHeader = "X-Darkmatter-Proxy-Token"

	ProxyCredentialSlotHeader = "X-Darkmatter-Credential-Slot"

	ProxyTargetURLHeader = "X-Darkmatter-Target-URL"

	maxProxyResponseBytes = 2 * 1024 * 1024
)

type SecretResolver func(slot CredentialSlotConfig) (string, bool)

func DefaultEnvSecretResolver(slot CredentialSlotConfig) (string, bool) {
	if strings.TrimSpace(slot.EnvVar) == "" {
		return "", false
	}
	v, ok := os.LookupEnv(strings.TrimSpace(slot.EnvVar))
	if !ok || strings.TrimSpace(v) == "" {
		return "", false
	}
	return v, true
}

type EgressProxyOptions struct {
	AllowedHosts    []string
	CredentialSlots map[string]CredentialSlotConfig
	ResolveSecret   SecretResolver
	Timeout         time.Duration

	UpstreamTransport http.RoundTripper

	AllowLoopbackForTest bool
}

type EgressProxy struct {
	listener     net.Listener
	server       *http.Server
	baseURL      string
	token        string
	allowedHosts []string
	slots        map[string]CredentialSlotConfig
	resolve      SecretResolver
	client       *http.Client
	allowLoop    bool

	mu        sync.Mutex
	closed    bool
	usedHosts map[string]int
}

func StartEgressProxy(opts EgressProxyOptions) (*EgressProxy, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultExtensionTimeout
	}
	resolver := opts.ResolveSecret
	if resolver == nil {
		resolver = DefaultEnvSecretResolver
	}

	var rnd [32]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return nil, fmt.Errorf("generate egress proxy token: %w", err)
	}
	token := hex.EncodeToString(rnd[:])

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen egress proxy: %w", err)
	}

	p := &EgressProxy{
		listener:     ln,
		baseURL:      "http://" + ln.Addr().String(),
		token:        token,
		allowedHosts: normalizeAllowedHosts(opts.AllowedHosts),
		slots:        cloneCredentialSlots(opts.CredentialSlots),
		resolve:      resolver,
		allowLoop:    opts.AllowLoopbackForTest,
		usedHosts:    map[string]int{},
	}

	transport := opts.UpstreamTransport
	if transport == nil {
		dialer := &net.Dialer{
			Timeout:   8 * time.Second,
			KeepAlive: 15 * time.Second,
		}
		transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
			},
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          8,
			IdleConnTimeout:       30 * time.Second,
			ResponseHeaderTimeout: opts.Timeout,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return p.safeDialContext(ctx, dialer, network, addr)
			},
		}
	}

	p.client = &http.Client{
		Transport: transport,
		Timeout:   opts.Timeout,

		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	p.server = &http.Server{
		Handler:           http.HandlerFunc(p.handleProxyRequest),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		_ = p.server.Serve(ln)
	}()

	return p, nil
}

func (p *EgressProxy) BaseURL() string {
	if p == nil {
		return ""
	}
	return p.baseURL
}

func (p *EgressProxy) Token() string {
	if p == nil {
		return ""
	}
	return p.token
}

func (p *EgressProxy) Close() error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := p.server.Shutdown(ctx)
	_ = p.listener.Close()
	return err
}

func (p *EgressProxy) handleProxyRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	presented := strings.TrimSpace(r.Header.Get(ProxyTokenHeader))
	if presented == "" || subtle.ConstantTimeCompare([]byte(presented), []byte(p.token)) != 1 {
		writeProxyError(w, http.StatusUnauthorized, "proxy_unauthorized", "Missing or invalid egress proxy token.")
		return
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeProxyError(w, http.StatusMethodNotAllowed, "method_not_allowed", "SDLC egress proxy permits read-only GET and HEAD requests only.")
		return
	}

	rawTarget := strings.TrimSpace(r.URL.Query().Get("url"))
	if rawTarget == "" {
		rawTarget = strings.TrimSpace(r.Header.Get(ProxyTargetURLHeader))
	}
	if rawTarget == "" && r.URL.Scheme != "" && r.URL.Host != "" {
		rawTarget = r.URL.String()
	}
	if rawTarget == "" {
		writeProxyError(w, http.StatusBadRequest, "missing_target_url", "Provide target HTTPS URL via ?url= or X-Darkmatter-Target-URL.")
		return
	}

	targetURL, err := p.ValidateTargetURL(rawTarget)
	if err != nil {
		writeProxyError(w, http.StatusForbidden, "egress_denied", err.Error())
		return
	}

	outReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL.String(), nil)
	if err != nil {
		writeProxyError(w, http.StatusBadRequest, "invalid_target_url", "Unable to construct outbound request.")
		return
	}
	for _, h := range []string{"Accept", "Accept-Language", "User-Agent", "If-None-Match", "If-Modified-Since"} {
		if v := strings.TrimSpace(r.Header.Get(h)); v != "" {
			outReq.Header.Set(h, v)
		}
	}
	if outReq.Header.Get("User-Agent") == "" {
		outReq.Header.Set("User-Agent", "Darkmatter-SDLC-Egress-Proxy/1.0")
	}

	slotName := strings.TrimSpace(r.Header.Get(ProxyCredentialSlotHeader))
	if slotName != "" {
		slot, ok := p.slots[slotName]
		if !ok {
			writeProxyError(w, http.StatusForbidden, "unknown_credential_slot", "Requested credential slot is not declared in extension manifest.")
			return
		}
		if len(slot.Hosts) > 0 && !hostMatchesAllowlist(targetURL.Hostname(), normalizeAllowedHosts(slot.Hosts)) {
			writeProxyError(w, http.StatusForbidden, "credential_host_mismatch", "Credential slot is not authorized for target host.")
			return
		}
		secretVal, found := p.resolve(slot)
		if !found {
			writeProxyError(w, http.StatusUnauthorized, "credential_unavailable", "Credential slot is not configured in host environment.")
			return
		}
		headerName := strings.TrimSpace(slot.Header)
		if headerName == "" {
			headerName = "Authorization"
		}
		outReq.Header.Set(headerName, slot.Prefix+secretVal)
	}

	resp, err := p.client.Do(outReq)
	if err != nil {
		if errors.Is(err, errBlockedSSRFTarget) {
			writeProxyError(w, http.StatusForbidden, "ssrf_blocked", err.Error())
			return
		}
		writeProxyError(w, http.StatusBadGateway, "upstream_failed", "Upstream HTTPS request failed.")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		writeProxyError(w, http.StatusForbidden, "redirect_blocked", "HTTP redirects are blocked by the SDLC egress proxy.")
		return
	}

	p.mu.Lock()
	p.usedHosts[strings.ToLower(targetURL.Hostname())]++
	p.mu.Unlock()

	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	if etag := resp.Header.Get("ETag"); etag != "" {
		w.Header().Set("ETag", etag)
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method == http.MethodGet {
		_, _ = io.Copy(w, io.LimitReader(resp.Body, maxProxyResponseBytes))
	}
}

var errBlockedSSRFTarget = errors.New("egress target blocked by SSRF policy")

func (p *EgressProxy) ValidateTargetURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil {
		return nil, errors.New("malformed target URL")
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return nil, errors.New("only https:// egress targets are permitted")
	}
	if u.User != nil {
		return nil, errors.New("userinfo in egress URL is forbidden")
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return nil, errors.New("missing target host")
	}
	if isForbiddenMetadataHost(host) && !p.allowLoop {
		return nil, fmt.Errorf("%w: forbidden internal/metadata hostname %q", errBlockedSSRFTarget, host)
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if err := checkAllowedIP(ip, p.allowLoop); err != nil {
			return nil, err
		}
	}
	if len(p.allowedHosts) == 0 || !hostMatchesAllowlist(host, p.allowedHosts) {
		return nil, fmt.Errorf("host %q is not in extension allowed_hosts manifest", host)
	}
	return u, nil
}

func (p *EgressProxy) safeDialContext(ctx context.Context, dialer *net.Dialer, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid dial address", errBlockedSSRFTarget)
	}
	host = strings.ToLower(strings.TrimSpace(host))
	if isForbiddenMetadataHost(host) && !p.allowLoop {
		return nil, fmt.Errorf("%w: forbidden host %q", errBlockedSSRFTarget, host)
	}
	if !hostMatchesAllowlist(host, p.allowedHosts) {
		return nil, fmt.Errorf("%w: host %q outside allowlist", errBlockedSSRFTarget, host)
	}

	if ip, err := netip.ParseAddr(host); err == nil {
		if err := checkAllowedIP(ip, p.allowLoop); err != nil {
			return nil, err
		}
		return dialer.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
	}

	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(addrs) == 0 {
		return nil, fmt.Errorf("dns lookup failed for %q", host)
	}

	for _, ip := range addrs {
		if err := checkAllowedIP(ip, p.allowLoop); err != nil {
			return nil, err
		}
	}
	var lastErr error
	for _, ip := range addrs {
		conn, dErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
		if dErr == nil {
			return conn, nil
		}
		lastErr = dErr
	}
	return nil, lastErr
}

func CheckAllowedIP(ip netip.Addr) error {
	return checkAllowedIP(ip, false)
}

var (
	cgnatPrefix     = netip.MustParsePrefix("100.64.0.0/10")
	awsIMDSv6Prefix = netip.MustParsePrefix("fd00:ec2::/32")
	benchmarkPrefix = netip.MustParsePrefix("198.18.0.0/15")
	zeroNetPrefix   = netip.MustParsePrefix("0.0.0.0/8")
)

func checkAllowedIP(raw netip.Addr, allowLoopback bool) error {
	if !raw.IsValid() {
		return fmt.Errorf("%w: invalid IP address", errBlockedSSRFTarget)
	}
	ip := raw.Unmap()
	if ip.IsLoopback() {
		if allowLoopback {
			return nil
		}
		return fmt.Errorf("%w: loopback address %s blocked", errBlockedSSRFTarget, ip)
	}
	if ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() ||
		ip.IsInterfaceLocalMulticast() ||
		cgnatPrefix.Contains(ip) ||
		awsIMDSv6Prefix.Contains(ip) ||
		benchmarkPrefix.Contains(ip) ||
		zeroNetPrefix.Contains(ip) {
		return fmt.Errorf("%w: non-public IP %s blocked", errBlockedSSRFTarget, ip)
	}
	return nil
}

func isForbiddenMetadataHost(host string) bool {
	h := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	switch h {
	case "localhost", "localhost.localdomain", "metadata", "metadata.google.internal", "metadata.goog", "instance-data", "instance-data.ec2.internal":
		return true
	}
	return strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal")
}

func normalizeAllowedHosts(raw []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, h := range raw {
		norm := strings.ToLower(strings.TrimSpace(h))
		norm = strings.TrimSuffix(norm, ".")
		if norm == "" || strings.ContainsAny(norm, "/\\ \t\r\n") {
			continue
		}
		if !seen[norm] {
			seen[norm] = true
			out = append(out, norm)
		}
	}
	return out
}

func hostMatchesAllowlist(host string, allowlist []string) bool {
	h := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if h == "" {
		return false
	}
	for _, pat := range allowlist {
		if pat == h {
			return true
		}
		if strings.HasPrefix(pat, "*.") {
			suffix := pat[1:]
			if strings.HasSuffix(h, suffix) && len(h) > len(suffix) {
				return true
			}
		}
	}
	return false
}

func cloneCredentialSlots(src map[string]CredentialSlotConfig) map[string]CredentialSlotConfig {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]CredentialSlotConfig, len(src))
	for k, v := range src {
		cp := v
		if len(v.Hosts) > 0 {
			cp.Hosts = append([]string(nil), v.Hosts...)
		}
		out[k] = cp
	}
	return out
}

func writeProxyError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":   code,
		"message": msg,
	})
}
