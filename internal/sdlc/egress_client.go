package sdlc

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var (
	ErrEgressDenied        = errors.New("egress target denied by host allowlist")
	ErrSSRFBlocked         = errBlockedSSRFTarget
	ErrRedirectBlocked     = errors.New("http redirects are blocked by read-only egress policy")
	ErrMethodNotAllowed    = errors.New("read-only egress client permits GET and HEAD only")
	ErrCredentialMissing   = errors.New("credential slot is not configured in host environment")
	ErrCredentialForbidden = errors.New("credential slot is not authorized for target host")
)

type EgressResponse struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
	Truncated  bool
	TargetHost string
}

type EgressClient struct {
	proxy        *EgressProxy
	allowedHosts []string
	slots        map[string]CredentialSlotConfig
	resolve      SecretResolver
	client       *http.Client
	allowLoop    bool
	timeout      time.Duration
}

func NewEgressClient(opts EgressProxyOptions) *EgressClient {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultExtensionTimeout
	}
	resolver := opts.ResolveSecret
	if resolver == nil {
		resolver = DefaultEnvSecretResolver
	}

	c := &EgressClient{
		allowedHosts: normalizeAllowedHosts(opts.AllowedHosts),
		slots:        cloneCredentialSlots(opts.CredentialSlots),
		resolve:      resolver,
		allowLoop:    opts.AllowLoopbackForTest,
		timeout:      timeout,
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
			ResponseHeaderTimeout: timeout,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return c.safeDialContext(ctx, dialer, network, addr)
			},
		}
	}

	c.client = &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return c
}

func NewEgressClientThroughProxy(proxy *EgressProxy, timeout time.Duration) *EgressClient {
	if timeout <= 0 {
		timeout = DefaultExtensionTimeout
	}
	var hosts []string
	var allowLoop bool
	if proxy != nil {
		hosts = append([]string(nil), proxy.allowedHosts...)
		allowLoop = proxy.allowLoop
	}
	return &EgressClient{
		proxy:        proxy,
		allowedHosts: hosts,
		allowLoop:    allowLoop,
		timeout:      timeout,
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *EgressClient) AllowedHosts() []string {
	if c == nil || len(c.allowedHosts) == 0 {
		return nil
	}
	out := make([]string, len(c.allowedHosts))
	copy(out, c.allowedHosts)
	return out
}

func (c *EgressClient) HasCredential(credentialSlot string) bool {
	if c == nil {
		return false
	}
	slotName := strings.TrimSpace(credentialSlot)
	if slotName == "" {
		return false
	}
	if c.proxy != nil {
		slot, ok := c.proxy.slots[slotName]
		if !ok {
			return false
		}
		_, found := c.proxy.resolve(slot)
		return found
	}
	slot, ok := c.slots[slotName]
	if !ok {
		return false
	}
	_, found := c.resolve(slot)
	return found
}

func (c *EgressClient) ValidateTargetURL(raw string) (*url.URL, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: egress client is nil", ErrEgressDenied)
	}
	if c.proxy != nil {
		return c.proxy.ValidateTargetURL(raw)
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil {
		return nil, fmt.Errorf("%w: malformed target URL", ErrEgressDenied)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return nil, fmt.Errorf("%w: only https:// egress targets are permitted", ErrEgressDenied)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%w: userinfo in egress URL is forbidden", ErrEgressDenied)
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return nil, fmt.Errorf("%w: missing target host", ErrEgressDenied)
	}
	if isForbiddenMetadataHost(host) && !c.allowLoop {
		return nil, fmt.Errorf("%w: forbidden internal/metadata hostname %q", ErrSSRFBlocked, host)
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if err := checkAllowedIP(ip, c.allowLoop); err != nil {
			return nil, err
		}
	}
	if len(c.allowedHosts) == 0 || !hostMatchesAllowlist(host, c.allowedHosts) {
		return nil, fmt.Errorf("%w: host %q is not in allowed_hosts", ErrEgressDenied, host)
	}
	return u, nil
}

func (c *EgressClient) safeDialContext(ctx context.Context, dialer *net.Dialer, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid dial address", ErrSSRFBlocked)
	}
	host = strings.ToLower(strings.TrimSpace(host))
	if isForbiddenMetadataHost(host) && !c.allowLoop {
		return nil, fmt.Errorf("%w: forbidden host %q", ErrSSRFBlocked, host)
	}
	if !hostMatchesAllowlist(host, c.allowedHosts) {
		return nil, fmt.Errorf("%w: host %q outside allowlist", ErrSSRFBlocked, host)
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if err := checkAllowedIP(ip, c.allowLoop); err != nil {
			return nil, err
		}
		return dialer.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
	}
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(addrs) == 0 {
		return nil, fmt.Errorf("dns lookup failed for %q", host)
	}
	for _, ip := range addrs {
		if err := checkAllowedIP(ip, c.allowLoop); err != nil {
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

func (c *EgressClient) DoReadOnly(ctx context.Context, method, rawURL, credentialSlot string, extraHeaders map[string]string) (EgressResponse, error) {
	var slots []string
	if s := strings.TrimSpace(credentialSlot); s != "" {
		slots = []string{s}
	}
	return c.DoReadOnlyWithSlots(ctx, method, rawURL, slots, extraHeaders)
}

func (c *EgressClient) DoReadOnlyWithSlots(ctx context.Context, method, rawURL string, credentialSlots []string, extraHeaders map[string]string) (EgressResponse, error) {
	if c == nil {
		return EgressResponse{}, fmt.Errorf("%w: egress client is nil", ErrEgressDenied)
	}
	m := strings.ToUpper(strings.TrimSpace(method))
	if m != http.MethodGet && m != http.MethodHead {
		return EgressResponse{}, fmt.Errorf("%w: got %q", ErrMethodNotAllowed, method)
	}
	targetURL, err := c.ValidateTargetURL(rawURL)
	if err != nil {
		return EgressResponse{}, err
	}

	if c.proxy != nil {
		slot := ""
		if len(credentialSlots) > 0 {
			slot = credentialSlots[0]
		}
		return c.doViaProxy(ctx, m, targetURL, slot, extraHeaders)
	}

	outReq, err := http.NewRequestWithContext(ctx, m, targetURL.String(), nil)
	if err != nil {
		return EgressResponse{}, fmt.Errorf("construct egress request: %w", err)
	}
	for k, v := range extraHeaders {
		if isSafeOutboundReadHeader(k) {
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				outReq.Header.Set(k, trimmed)
			}
		}
	}
	if outReq.Header.Get("User-Agent") == "" {
		outReq.Header.Set("User-Agent", "Darkmatter-SDLC-Connector/1.0")
	}
	if outReq.Header.Get("Accept") == "" {
		outReq.Header.Set("Accept", "application/json")
	}

	for _, rawSlot := range credentialSlots {
		slotName := strings.TrimSpace(rawSlot)
		if slotName == "" {
			continue
		}
		slot, ok := c.slots[slotName]
		if !ok {
			return EgressResponse{}, fmt.Errorf("%w: unknown credential slot %q", ErrCredentialForbidden, slotName)
		}
		if len(slot.Hosts) > 0 && !hostMatchesAllowlist(targetURL.Hostname(), normalizeAllowedHosts(slot.Hosts)) {
			return EgressResponse{}, fmt.Errorf("%w: credential slot %q not allowed for host %q", ErrCredentialForbidden, slotName, targetURL.Hostname())
		}
		secretVal, found := c.resolve(slot)
		if !found {
			return EgressResponse{}, fmt.Errorf("%w: slot %q", ErrCredentialMissing, slotName)
		}
		headerName := strings.TrimSpace(slot.Header)
		if headerName == "" {
			headerName = "Authorization"
		}
		outReq.Header.Set(headerName, slot.Prefix+secretVal)
	}

	resp, err := c.client.Do(outReq)
	if err != nil {
		return EgressResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return EgressResponse{}, fmt.Errorf("%w: upstream returned HTTP %d", ErrRedirectBlocked, resp.StatusCode)
	}

	return readBoundedEgressResponse(resp, m, targetURL.Hostname())
}

func (c *EgressClient) doViaProxy(ctx context.Context, method string, targetURL *url.URL, credentialSlot string, extraHeaders map[string]string) (EgressResponse, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.proxy.BaseURL(), nil)
	if err != nil {
		return EgressResponse{}, fmt.Errorf("construct proxied egress request: %w", err)
	}
	req.Header.Set(ProxyTokenHeader, c.proxy.Token())
	req.Header.Set(ProxyTargetURLHeader, targetURL.String())
	if slot := strings.TrimSpace(credentialSlot); slot != "" {
		req.Header.Set(ProxyCredentialSlotHeader, slot)
	}
	for k, v := range extraHeaders {
		if isSafeOutboundReadHeader(k) {
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				req.Header.Set(k, trimmed)
			}
		}
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return EgressResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		var errDoc struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		if json.Unmarshal(raw, &errDoc) == nil {
			switch errDoc.Error {
			case "redirect_blocked":
				return EgressResponse{}, fmt.Errorf("%w: %s", ErrRedirectBlocked, errDoc.Message)
			case "ssrf_blocked":
				return EgressResponse{}, fmt.Errorf("%w: %s", ErrSSRFBlocked, errDoc.Message)
			case "egress_denied":
				return EgressResponse{}, fmt.Errorf("%w: %s", ErrEgressDenied, errDoc.Message)
			case "unknown_credential_slot", "credential_host_mismatch":
				return EgressResponse{}, fmt.Errorf("%w: %s", ErrCredentialForbidden, errDoc.Message)
			}
		}
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return EgressResponse{}, fmt.Errorf("%w: upstream returned HTTP %d", ErrRedirectBlocked, resp.StatusCode)
	}
	return readBoundedEgressResponse(resp, method, targetURL.Hostname())
}

func readBoundedEgressResponse(resp *http.Response, method, targetHost string) (EgressResponse, error) {
	out := EgressResponse{
		StatusCode: resp.StatusCode,
		Headers:    cloneSafeResponseHeaders(resp.Header),
		TargetHost: strings.ToLower(strings.TrimSpace(targetHost)),
	}
	if method == http.MethodHead {
		return out, nil
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxProxyResponseBytes+1))
	if err != nil {
		return out, fmt.Errorf("read egress response: %w", err)
	}
	if len(raw) > maxProxyResponseBytes {
		out.Body = raw[:maxProxyResponseBytes]
		out.Truncated = true
		return out, nil
	}
	out.Body = raw
	return out, nil
}

func (c *EgressClient) GetJSON(ctx context.Context, rawURL, credentialSlot string, extraHeaders map[string]string, dst any) (EgressResponse, error) {
	resp, err := c.DoReadOnly(ctx, http.MethodGet, rawURL, credentialSlot, extraHeaders)
	if err != nil {
		return resp, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp, fmt.Errorf("upstream HTTP %d from %s", resp.StatusCode, resp.TargetHost)
	}
	if dst != nil && len(resp.Body) > 0 {
		if err := json.Unmarshal(resp.Body, dst); err != nil {
			return resp, fmt.Errorf("decode JSON from %s: %w", resp.TargetHost, err)
		}
	}
	return resp, nil
}

func isSafeOutboundReadHeader(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "accept", "accept-language", "user-agent", "if-none-match", "if-modified-since",
		"x-github-api-version", "x-amz-target", "x-vault-namespace":
		return true
	default:
		return false
	}
}

func cloneSafeResponseHeaders(hdr http.Header) http.Header {
	out := make(http.Header)
	for _, k := range []string{"Content-Type", "ETag", "Link", "X-Next-Page", "Retry-After", "X-RateLimit-Remaining", "X-RateLimit-Reset"} {
		if vals := hdr.Values(k); len(vals) > 0 {
			out[k] = append([]string(nil), vals...)
		}
	}
	return out
}
