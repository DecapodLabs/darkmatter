package amnionbridge

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/bundle"
	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/loopback"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

const (

	ExpectedPincherProtocol = "pincher.host.v1"

	BridgeProtocol = "darkmatter.amnion.v1"

	SessionTokenHeader = "X-Amnion-Token"

	maxRequestBodyBytes      = 1 << 20
	maxProviderResponseBytes = 256 << 10
	maxStreamFrameBytes      = 4 << 20
)

var (
	safeRepoIDRe                   = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,128}$`)
	safeRunIDRe                    = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
	errPincherProtocolIncompatible = errors.New("incompatible Pincher protocol")
)

type RepoTarget struct {
	ID       string
	RepoRoot string
}

type RepoResolver interface {
	ResolveRepoRoot(repoID string) (repoRoot string, found bool)
	ListRepoRoots() []RepoTarget
}

type Options struct {
	BundleManager     *bundle.Manager
	RepoResolver      RepoResolver
	DarkmatterVersion string
	StartTimeout      time.Duration
	RequestTimeout    time.Duration

	OnRepoInitialized func(canonicalPath string) (repoID string, err error)

	ResolveDecapodBin func() (string, error)

	OnTodoCreated func(repoID string)

	CommandBuilder func(binPath string, args []string) *exec.Cmd

	// Optional override file path for per-user local agent routing overrides (defaults to UserConfigDir/darkmatter/routing-overrides.json).
	RoutingOverridePath string
}

type pincherHealthResponse struct {
	Status                 string `json:"status"`
	Protocol               string `json:"protocol"`
	Version                string `json:"version,omitempty"`
	EmbeddedDecapodVersion string `json:"embedded_decapod_version,omitempty"`
	DecapodKernelVersion   string `json:"decapod_kernel_version,omitempty"`
	DecapodVersion         string `json:"decapod_version,omitempty"`
	Provider               any    `json:"provider,omitempty"`
}

type ProcessStatus struct {
	Running                bool  `json:"running"`
	PID                    int   `json:"pid"`
	PGID                   int   `json:"pgid"`
	ProcessCount           int   `json:"process_count"`
	TotalRSSKB             int64 `json:"total_rss_kb"`
	SingleSharedSupervisor bool  `json:"single_shared_supervisor"`
}

type childRuntime struct {
	cmd          *exec.Cmd
	pgid         int
	baseURL      string
	bearerToken  string
	allowedRoots []string
	done         chan struct{}
	exitErr      error
	binPath      string
	binSHA256    string
}

type Bridge struct {
	opts         Options
	sessionToken string
	httpClient   *http.Client
	streamClient *http.Client
	providerMu   sync.Mutex
	routingMu    sync.Mutex
	stashed      stashedStore

	mu     sync.Mutex
	closed bool
	child  *childRuntime
}

func New(opts Options) (*Bridge, error) {
	if opts.StartTimeout <= 0 {
		opts.StartTimeout = 6 * time.Second
	}
	if opts.RequestTimeout <= 0 {
		opts.RequestTimeout = 180 * time.Second
	}
	if opts.DarkmatterVersion == "" {
		opts.DarkmatterVersion = "4.0.0"
	}
	tok, err := randomHexToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate session token: %w", err)
	}
	return &Bridge{
		opts:         opts,
		sessionToken: tok,
		httpClient:   &http.Client{Timeout: opts.RequestTimeout},
		streamClient: &http.Client{},
	}, nil
}

func (b *Bridge) Close() error {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	b.closed = true
	child := b.child
	b.child = nil
	b.mu.Unlock()

	if child != nil {
		stopChild(child)
	}
	return nil
}

// ProcessStatus returns truthful read-only process-tree telemetry for the
// shared local Pincher child without starting a dormant process (#124).
func (b *Bridge) ProcessStatus() ProcessStatus {
	st := ProcessStatus{SingleSharedSupervisor: true}
	if b == nil {
		return st
	}
	b.mu.Lock()
	child := b.child
	b.mu.Unlock()
	if child == nil || child.cmd == nil || child.cmd.Process == nil {
		return st
	}
	select {
	case <-child.done:
		return st
	default:
	}
	pid := child.cmd.Process.Pid
	pgid := child.pgid
	if pgid <= 0 {
		pgid = pid
	}
	st.Running = true
	st.PID = pid
	st.PGID = pgid
	st.ProcessCount, st.TotalRSSKB = sampleChildProcessGroup(pgid)
	if st.ProcessCount == 0 {
		st.ProcessCount = 1
	}
	return st
}

func (b *Bridge) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")

	if errMsg := loopback.RequestRejection(r); errMsg != "" {
		writeJSONError(w, http.StatusForbidden, "forbidden_origin", errMsg)
		return
	}

	subpath := strings.TrimPrefix(r.URL.Path, "/api/amnion/v1")
	if subpath == "" || subpath == "/" {
		writeJSONError(w, http.StatusNotFound, "not_found", "Amnion bridge route not found.")
		return
	}

	if subpath == "/session" {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/session.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"token":                           b.sessionToken,
			"protocol":                        BridgeProtocol,
			"scoped":                          true,
			"read_only_observation_preserved": true,
			"governance_model":                GovernanceModel,
			"mandatory_approval_ui":           false,
		})
		return
	}

	if !b.verifySessionToken(r.Header.Get(SessionTokenHeader)) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Missing or invalid X-Amnion-Token.")
		return
	}

	switch {
	case subpath == "/status":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/status.")
			return
		}
		b.handleStatus(w, r)
		return

	case subpath == "/provider":
		if r.Method == http.MethodGet {
			b.handleGetProvider(w, r)
			return
		}
		if r.Method == http.MethodPost {
			b.handlePostProvider(w, r)
			return
		}
		w.Header().Set("Allow", "GET, POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST for /api/amnion/v1/provider.")
		return

	case subpath == "/models":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/models.")
			return
		}
		b.handleGetModels(w, r)
		return

	case subpath == "/init-repo":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/amnion/v1/init-repo.")
			return
		}
		b.handleInitRepo(w, r)
		return

	case subpath == "/inbox":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/inbox.")
			return
		}
		b.handleInbox(w, r)
		return
	case subpath == "/runs":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/runs.")
			return
		}
		b.handleListRuns(w, r)
		return

	case subpath == "/stream":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/stream.")
			return
		}
		b.handleStream(w, r)
		return

	case subpath == "/todos":
		if r.Method == http.MethodGet {
			b.handleListTodos(w, r)
			return
		}
		if r.Method == http.MethodPost {
			b.handleCreateTodo(w, r)
			return
		}
		w.Header().Set("Allow", "GET, POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST for /api/amnion/v1/todos.")
		return

	case subpath == "/intents":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/amnion/v1/intents.")
			return
		}
		b.handleCreateIntent(w, r)
		return

	case subpath == "/routing":
		if r.Method == http.MethodGet {
			b.handleGetRouting(w, r)
			return
		}
		if r.Method == http.MethodPut || r.Method == http.MethodPost {
			b.handlePutRouting(w, r)
			return
		}
		w.Header().Set("Allow", "GET, PUT, POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or PUT for /api/amnion/v1/routing.")
		return

	case subpath == "/dispatch":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/amnion/v1/dispatch.")
			return
		}
		b.handleDispatch(w, r)
		return

	case subpath == "/stashed":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/stashed.")
			return
		}
		b.handleListStashed(w, r)
		return

	case strings.HasPrefix(subpath, "/runs/"):
		b.handleRunSubroute(w, r, strings.TrimPrefix(subpath, "/runs/"))
		return

	case subpath == "/automation" || strings.HasPrefix(subpath, "/automation/"):
		b.handleAutomationRoute(w, r, subpath)
		return
	}

	writeJSONError(w, http.StatusNotFound, "not_found", "Amnion bridge route not found.")
}

func (b *Bridge) VerifySessionToken(presented string) bool {
	if b == nil {
		return false
	}
	return b.verifySessionToken(presented)
}

func (b *Bridge) verifySessionToken(presented string) bool {
	if presented == "" || b.sessionToken == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(presented), []byte(b.sessionToken)) == 1
}

func (b *Bridge) resolveAllowedRepo(rawRepoID string) (repoID string, canonicalRoot string, status int, code string, msg string) {
	trimmed := strings.TrimSpace(rawRepoID)
	if trimmed != "" {

		if strings.ContainsAny(trimmed, `/\`) || strings.Contains(trimmed, "..") || !safeRepoIDRe.MatchString(trimmed) {
			return "", "", http.StatusForbidden, "repo_forbidden", "Repository parameter must be a discovered Darkmatter repository ID, not a filesystem path."
		}
	}
	if b.opts.RepoResolver == nil {
		return "", "", http.StatusForbidden, "repo_resolver_unavailable", "No local repository allowlist is configured."
	}
	root, found := b.opts.RepoResolver.ResolveRepoRoot(trimmed)
	if !found || strings.TrimSpace(root) == "" {
		return "", "", http.StatusNotFound, "repo_not_found", "Requested repository is not in Darkmatter's discovered local allowlist."
	}
	canon := canonicalizePath(root)
	if canon == "" {
		return "", "", http.StatusForbidden, "repo_forbidden", "Resolved repository path is inaccessible."
	}
	return trimmed, canon, http.StatusOK, "", ""
}

func (b *Bridge) collectAllowedRepoRoots() []string {
	if b.opts.RepoResolver == nil {
		return nil
	}
	targets := b.opts.RepoResolver.ListRepoRoots()
	seen := make(map[string]bool, len(targets))
	out := make([]string, 0, len(targets))
	for _, t := range targets {
		if c := canonicalizePath(t.RepoRoot); c != "" && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

func (b *Bridge) ensurePincherRunning(ctx context.Context) (*childRuntime, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return nil, errors.New("amnion bridge is closed")
	}

	if b.child != nil {
		select {
		case <-b.child.done:

			b.child = nil
		default:
			return b.child, nil
		}
	}

	if b.opts.BundleManager == nil {
		return nil, errors.New("bundle manager not configured")
	}

	pincherPath, spec, err := b.opts.BundleManager.VerifyAndResolve("pincher")
	if err != nil {
		return nil, fmt.Errorf("pincher runtime unavailable: %w", err)
	}

	allowedRoots := b.collectAllowedRepoRoots()
	port, err := reserveLoopbackPort()
	if err != nil {
		return nil, fmt.Errorf("allocate loopback port for pincher: %w", err)
	}
	listenAddr := fmt.Sprintf("127.0.0.1:%d", port)

	bearerToken, err := randomHexToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate pincher bearer token: %w", err)
	}

	args := []string{
		"serve",
		"--listen", listenAddr,
		"--auth-token-stdin",
	}
	for _, root := range allowedRoots {
		args = append(args, "--allowed-repo", root)
	}

	var cmd *exec.Cmd
	if b.opts.CommandBuilder != nil {
		cmd = b.opts.CommandBuilder(pincherPath, args)
	} else {
		cmd = exec.Command(pincherPath, args...)
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	} else {
		cmd.SysProcAttr.Setpgid = true
	}

	cmd.Stdin = strings.NewReader(bearerToken + "\n")
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	rawEnv := cmd.Env
	if len(rawEnv) == 0 {
		rawEnv = os.Environ()
	}
	env := make([]string, 0, len(rawEnv)+2)
	for _, entry := range rawEnv {
		if strings.HasPrefix(entry, "DECAPOD_AGENT_ID=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "DECAPOD_AGENT_ID=pincher")
	if decPath, _, decErr := b.opts.BundleManager.VerifyAndResolve("decapod"); decErr == nil && decPath != "" {
		env = append(env, "DARKMATTER_DECAPOD_BIN="+decPath)
	}
	cmd.Env = env

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start pincher serve: %w", err)
	}

	pgid := cmd.Process.Pid
	if g, pgErr := syscall.Getpgid(cmd.Process.Pid); pgErr == nil && g > 0 {
		pgid = g
	}

	child := &childRuntime{
		cmd:          cmd,
		pgid:         pgid,
		baseURL:      "http://" + listenAddr,
		bearerToken:  bearerToken,
		allowedRoots: allowedRoots,
		done:         make(chan struct{}),
		binPath:      pincherPath,
		binSHA256:    spec.SHA256,
	}

	go func() {
		child.exitErr = cmd.Wait()
		close(child.done)
	}()

	if _, err := b.waitForPincherHealth(ctx, child); err != nil {
		stopChild(child)
		return nil, fmt.Errorf("pincher health handshake failed: %w", err)
	}
	b.child = child
	return child, nil
}

func (b *Bridge) waitForPincherHealth(ctx context.Context, child *childRuntime) (pincherHealthResponse, error) {
	deadline := time.Now().Add(b.opts.StartTimeout)
	var lastErr error
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return pincherHealthResponse{}, ctx.Err()
		case <-child.done:
			return pincherHealthResponse{}, fmt.Errorf("pincher exited before ready: %v", child.exitErr)
		default:
		}

		reqCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, child.baseURL+"/v1/health", nil)
		if err != nil {
			cancel()
			return pincherHealthResponse{}, err
		}
		req.Header.Set("Authorization", "Bearer "+child.bearerToken)
		req.Header.Set("Accept", "application/json")

		resp, err := b.httpClient.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			time.Sleep(40 * time.Millisecond)
			continue
		}
		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
		resp.Body.Close()
		cancel()

		if readErr != nil {
			lastErr = readErr
			time.Sleep(40 * time.Millisecond)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("health returned HTTP %d", resp.StatusCode)
			time.Sleep(40 * time.Millisecond)
			continue
		}
		var h pincherHealthResponse
		if err := json.Unmarshal(raw, &h); err != nil {
			return pincherHealthResponse{}, fmt.Errorf("decode pincher health JSON: %w", err)
		}
		if err := validatePincherHealth(h); err != nil {
			return pincherHealthResponse{}, err
		}
		return h, nil
	}
	if lastErr == nil {
		lastErr = errors.New("timed out waiting for pincher /v1/health")
	}
	return pincherHealthResponse{}, lastErr
}

func validatePincherHealth(health pincherHealthResponse) error {
	if health.Protocol != ExpectedPincherProtocol {
		return errPincherProtocolIncompatible
	}
	if health.Status != "ok" {
		return errors.New("Pincher is not ready")
	}
	return nil
}

func pincherReadbackFailure(err error) (code, message string) {
	if errors.Is(err, errPincherProtocolIncompatible) {
		return "runtime_protocol_incompatible", "Local Pincher runtime uses an incompatible protocol."
	}
	return "runtime_unavailable", "Local Pincher runtime is unavailable."
}

func writeRuntimeUnavailable(w http.ResponseWriter, err error) {
	_, message := pincherReadbackFailure(err)
	writeJSONError(w, http.StatusServiceUnavailable, "runtime_unavailable", message)
}

func (b *Bridge) handleInbox(w http.ResponseWriter, r *http.Request) {
	child, err := b.ensurePincherRunning(r.Context())
	if err != nil {
		code, message := pincherReadbackFailure(err)
		writeJSON(w, http.StatusOK, map[string]any{
			"schema_version":        "pincher.host.v1",
			"available":             false,
			"degraded_code":         code,
			"degraded_reason":       message,
			"governance_model":      GovernanceModel,
			"mandatory_approval_ui": false,
			"governance_state": GovernanceStateObservation{
				State:                     StateExternalBlocker,
				Label:                     GovernanceStateLabel(StateExternalBlocker),
				Reason:                    message,
				MandatoryApprovalRequired: false,
				ExternalPrerequisite:      true,
				ExternalCategory:          code,
			},
			"items": []any{},
		})
		return
	}
	b.proxyJSONTransform(w, r, child, http.MethodGet, "/v1/inbox", nil, nil, false, func(raw []byte) []byte {
		return EnrichInboxJSON(raw, time.Now().UTC())
	})
}

func (b *Bridge) handleStatus(w http.ResponseWriter, r *http.Request) {
	var bundleSt bundle.BundleStatus
	if b.opts.BundleManager != nil {
		bundleSt = b.opts.BundleManager.Status()
	} else {
		bundleSt = bundle.BundleStatus{
			SchemaVersion: bundle.ManifestSchemaVersion,
			Mode:          "unconfigured",
			Components:    map[string]bundle.ComponentStatus{},
		}
	}

	allowedRoots := b.collectAllowedRepoRoots()
	payload := map[string]any{
		"protocol":                BridgeProtocol,
		"darkmatter_version":      b.opts.DarkmatterVersion,
		"available":               false,
		"decapod_todos_available": b.decapodAvailable(),
		"provider_status":         "unavailable",
		"governance_model":        GovernanceModel,
		"mandatory_approval_ui":   false,
		"bundle":                  bundleSt,
		"allowed_repos_count":     len(allowedRoots),
	}

	child, err := b.ensurePincherRunning(r.Context())
	statusCtx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	var health pincherHealthResponse
	if err == nil {
		health, err = b.fetchPincherHealth(statusCtx, child)
	}
	if err != nil {
		code, message := pincherReadbackFailure(err)
		payload["degraded_code"] = code
		payload["degraded_reason"] = message
		payload["pincher"] = map[string]any{
			"healthy":             false,
			"allowed_repos_count": len(allowedRoots),
		}
		writeJSON(w, http.StatusOK, payload)
		return
	}

	embeddedDecapod := health.EmbeddedDecapodVersion
	if embeddedDecapod == "" {
		embeddedDecapod = health.DecapodKernelVersion
	}
	if embeddedDecapod == "" {
		embeddedDecapod = health.DecapodVersion
	}
	if embeddedDecapod == "" {
		if ps, ok := bundleSt.Components["pincher"]; ok && ps.EmbeddedDecapod != "" {
			embeddedDecapod = ps.EmbeddedDecapod
		}
	}

	provider, _ := b.fetchRedactedProvider(statusCtx, child)
	providerSummary := observedProviderStatus(provider)
	if providerSummary == nil {
		providerSummary = observedProviderStatus(scrubSecrets(health.Provider))
	}

	payload["available"] = true
	payload["pincher_protocol"] = health.Protocol
	payload["pincher"] = map[string]any{
		"healthy":                  true,
		"protocol":                 health.Protocol,
		"version":                  health.Version,
		"embedded_decapod_version": embeddedDecapod,
		"sha256":                   child.binSHA256,
		"allowed_repos_count":      len(child.allowedRoots),
	}
	if providerSummary != nil {
		payload["provider"] = providerSummary
		payload["provider_status"] = "reported"
	}
	writeJSON(w, http.StatusOK, payload)
}

func observedProviderStatus(value any) map[string]any {
	provider, _ := value.(map[string]any)
	_, hasConfigured := provider["configured"].(bool)
	_, hasCredential := provider["has_api_key"].(bool)
	if hasConfigured || hasCredential {
		return provider
	}
	return nil
}

func (b *Bridge) fetchPincherHealth(ctx context.Context, child *childRuntime) (pincherHealthResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, child.baseURL+"/v1/health", nil)
	if err != nil {
		return pincherHealthResponse{}, err
	}
	req.Header.Set("Authorization", "Bearer "+child.bearerToken)
	req.Header.Set("Accept", "application/json")
	resp, err := b.httpClient.Do(req)
	if err != nil {
		return pincherHealthResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return pincherHealthResponse{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var h pincherHealthResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&h); err != nil {
		return pincherHealthResponse{}, err
	}
	return h, validatePincherHealth(h)
}

func (b *Bridge) fetchRedactedProvider(ctx context.Context, child *childRuntime) (any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, child.baseURL+"/v1/provider", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+child.bearerToken)
	req.Header.Set("Accept", "application/json")
	resp, err := b.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return readRedactedProvider(resp.Body)
}

func readRedactedProvider(body io.Reader) (any, error) {
	raw, err := io.ReadAll(io.LimitReader(body, maxProviderResponseBytes+1))
	if err != nil {
		return nil, err
	}
	var parsed map[string]any
	if len(raw) > maxProviderResponseBytes || json.Unmarshal(raw, &parsed) != nil || parsed == nil {
		return nil, errors.New("invalid provider response")
	}
	return scrubSecrets(parsed), nil
}

func (b *Bridge) handleGetProvider(w http.ResponseWriter, r *http.Request) {
	child, err := b.ensurePincherRunning(r.Context())
	if err != nil {
		writeRuntimeUnavailable(w, err)
		return
	}
	b.proxyJSON(w, r, child, http.MethodGet, "/v1/provider", nil, nil, true)
}

func (b *Bridge) handlePostProvider(w http.ResponseWriter, r *http.Request) {
	child, err := b.ensurePincherRunning(r.Context())
	if err != nil {
		writeRuntimeUnavailable(w, err)
		return
	}
	body, err := readJSONObject(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	baseURL, _ := body["base_url"].(string)
	baseURL = strings.TrimSpace(baseURL)
	if baseURL != "" {
		u, err := url.Parse(baseURL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_provider_url", "Provider base_url must be a valid http(s) URL.")
			return
		}
	}
	b.providerMu.Lock()
	defer b.providerMu.Unlock()
	provider, _ := body["provider_name"].(string)
	if provider == "" {
		provider, _ = body["provider"].(string)
	}
	provider = strings.TrimSpace(provider)
	expected, checkRevision := body["expected_config_revision"]
	revision, validRevision := expected.(string)
	if checkRevision && (!validRevision || !providerRevisionPattern.MatchString(revision)) {
		writeJSONError(w, http.StatusBadRequest, "invalid_provider_revision", "Refresh the provider before applying this selection.")
		return
	}
	if checkRevision || provider != "" || baseURL != "" {
		identity, err := b.modelCatalogProvider(r.Context(), child)
		if err != nil {
			writeJSONError(w, http.StatusBadGateway, "provider_unavailable", "The provider configuration is unavailable.")
			return
		}
		if checkRevision && identity.Revision != revision {
			writeJSONError(w, http.StatusConflict, "provider_configuration_changed", "The provider configuration changed. Refresh the model catalog.")
			return
		}
		key, _ := body["api_key"].(string)
		if identity.HasAPIKey && identity.changesEndpoint(provider, baseURL) && strings.TrimSpace(key) == "" {
			writeJSONError(w, http.StatusBadRequest, "provider_key_replacement_required", "Changing the provider endpoint requires its own credential or a Pincher session without the previous credential.")
			return
		}
	}
	delete(body, "expected_config_revision")
	body["persist"] = false
	raw, _ := json.Marshal(body)
	b.proxyJSON(w, r, child, http.MethodPost, "/v1/provider", nil, raw, true)
}

func (b *Bridge) handleInitRepo(w http.ResponseWriter, r *http.Request) {
	body, err := readJSONObject(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	rawPath, _ := body["path"].(string)
	trimmed := strings.TrimSpace(rawPath)
	if trimmed == "" || strings.ContainsRune(trimmed, 0) || strings.Contains(trimmed, "..") || trimmed == "/" {
		writeJSONError(w, http.StatusBadRequest, "invalid_repo_path", "Provide a valid target repository path without path traversal.")
		return
	}
	child, err := b.ensurePincherRunning(r.Context())
	if err != nil {
		writeRuntimeUnavailable(w, err)
		return
	}
	payload := map[string]any{
		"path": trimmed,
	}
	if cg, ok := body["create_git_if_missing"].(bool); ok {
		payload["create_git_if_missing"] = cg
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, child.baseURL+"/v1/init-repo", bytes.NewReader(raw))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "proxy_request_failed", "Failed to build init-repo request.")
		return
	}
	req.Header.Set("Authorization", "Bearer "+child.bearerToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.httpClient.Do(req)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "pincher_unreachable", "Bundled Pincher runtime did not respond to init-repo.")
		return
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "pincher_read_failed", "Failed to read init-repo response from Pincher.")
		return
	}
	var parsed map[string]any
	if json.Unmarshal(respBytes, &parsed) == nil && parsed != nil {
		scrubbed, _ := scrubSecrets(parsed).(map[string]any)
		if scrubbed == nil {
			scrubbed = parsed
		}
		st, _ := scrubbed["status"].(string)
		canonPath, _ := scrubbed["canonical_path"].(string)
		if (st == "initialized" || st == "already_managed") && strings.TrimSpace(canonPath) != "" && b.opts.OnRepoInitialized != nil {
			if regID, regErr := b.opts.OnRepoInitialized(strings.TrimSpace(canonPath)); regErr == nil && regID != "" {
				scrubbed["registered_repo_id"] = regID
			}
		}
		writeJSON(w, resp.StatusCode, scrubbed)
		return
	}
	writeJSONError(w, resp.StatusCode, "init_repo_failed", "Unexpected non-JSON response from Pincher init-repo.")
}

func (b *Bridge) handleListRuns(w http.ResponseWriter, r *http.Request) {
	_, canonRoot, status, code, msg := b.resolveAllowedRepo(r.URL.Query().Get("repo"))
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	child, err := b.ensurePincherRunning(r.Context())
	if err != nil {
		writeRuntimeUnavailable(w, err)
		return
	}
	q := url.Values{}
	q.Set("repo", canonRoot)
	b.proxyJSONTransform(w, r, child, http.MethodGet, "/v1/runs", q, nil, false, func(raw []byte) []byte {
		return EnrichRunsListJSON(raw, time.Now().UTC())
	})
}

func admitReadOnlySelection(w http.ResponseWriter, repoRoot string, body map[string]any) bool {
	if body["mode"] != "read_only" && body["request_mode"] != "read_only" {
		return true
	}
	selection, ok := body["selection_context"].(map[string]any)
	if !ok {
		return true
	}
	if selection["hypothetical_boundary"] == true || selection["entity_kind"] == "hypothetical_investigation" {
		writeJSONError(w, http.StatusConflict, "hypothetical_context_unavailable",
			"Amnion cannot inspect this hypothetical configuration in its live checkout. Use the workspace investigation to examine it.")
		return false
	}
	revision, _ := selection["accepted_rev"].(string)
	revision = strings.TrimSpace(revision)
	if revision == "" || strings.EqualFold(revision, "HEAD") {
		return true
	}
	_, head := localgit.ReadHead(repoRoot)
	if head != "" && strings.EqualFold(head, revision) {
		return true
	}
	writeJSONError(w, http.StatusConflict, "historical_context_unavailable",
		"Amnion can only read the current checkout. Open the selected revision in the workspace to inspect its source and evidence.")
	return false
}

func (b *Bridge) handleCreateIntent(w http.ResponseWriter, r *http.Request) {
	body, err := readJSONObject(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	rawRepo, _ := body["repo"].(string)
	if rawRepo == "" {
		rawRepo = r.URL.Query().Get("repo")
	}
	repoID, canonRoot, status, code, msg := b.resolveAllowedRepo(rawRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if !admitReadOnlySelection(w, canonRoot, body) {
		return
	}
	if !sqliteadapter.HasExistingIntentStore(r.Context(), canonRoot) {
		writeJSONError(w, http.StatusConflict, "local_setup_required", "Ordinary intents require an existing local Decapod store. Open a configured local checkout to continue.")
		return
	}
	body["repo"] = canonRoot
	body["auto_init_local"] = false
	if repoID != "" {
		body["repo_id"] = repoID
	}

	child, err := b.ensurePincherRunning(r.Context())
	if err != nil {
		writeRuntimeUnavailable(w, err)
		return
	}
	raw, _ := json.Marshal(body)
	b.proxyJSONTransform(w, r, child, http.MethodPost, "/v1/intents", nil, raw, false, func(raw []byte) []byte {
		return EnrichRunJSON(raw, time.Now().UTC())
	})
}

func (b *Bridge) handleRunSubroute(w http.ResponseWriter, r *http.Request, tail string) {
	parts := strings.Split(strings.Trim(tail, "/"), "/")
	if len(parts) == 0 || parts[0] == "" || !safeRunIDRe.MatchString(parts[0]) {
		writeJSONError(w, http.StatusBadRequest, "invalid_run_id", "Invalid run identifier.")
		return
	}
	runID := parts[0]

	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/runs/<runId>.")
			return
		}
		_, canonRoot, status, code, msg := b.resolveAllowedRepo(r.URL.Query().Get("repo"))
		if status != http.StatusOK {
			writeJSONError(w, status, code, msg)
			return
		}
		child, err := b.ensurePincherRunning(r.Context())
		if err != nil {
			writeRuntimeUnavailable(w, err)
			return
		}
		q := url.Values{}
		q.Set("repo", canonRoot)
		b.proxyJSONTransform(w, r, child, http.MethodGet, "/v1/runs/"+url.PathEscape(runID), q, nil, false, func(raw []byte) []byte {
			return EnrichRunJSON(raw, time.Now().UTC())
		})
		return
	}

	if len(parts) == 2 {
		action := parts[1]
		switch action {
		case "decisions", "message", "cancel", "resume", "handoff", "pause":
		default:
			writeJSONError(w, http.StatusNotFound, "not_found", "Unknown run action.")
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for run actions.")
			return
		}

		if action == "decisions" {
			w.Header().Set("Cache-Control", "no-store")
			writeJSON(w, http.StatusGone, map[string]any{
				"error":                 "approval_routing_removed",
				"governance_model":      GovernanceModel,
				"mandatory_approval_ui": false,
				"message":               "Mandatory human approval, consent, and passkey routing has been removed. An established Decapod session governs in-scope execution; use /message, /cancel, /pause, or /resume for optional human controls.",
			})
			return
		}

		body, err := readOptionalJSONObject(r.Body)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
			return
		}
		rawRepo, _ := body["repo"].(string)
		if rawRepo == "" {
			rawRepo = r.URL.Query().Get("repo")
		}
		if rawRepo != "" || b.opts.RepoResolver != nil {
			_, canonRoot, status, code, msg := b.resolveAllowedRepo(rawRepo)
			if status != http.StatusOK {
				writeJSONError(w, status, code, msg)
				return
			}
			if action == "message" && !admitReadOnlySelection(w, canonRoot, body) {
				return
			}
			body["repo"] = canonRoot
		}

		child, err := b.ensurePincherRunning(r.Context())
		if err != nil {
			writeRuntimeUnavailable(w, err)
			return
		}
		raw, _ := json.Marshal(body)
		b.proxyJSON(w, r, child, http.MethodPost, "/v1/runs/"+url.PathEscape(runID)+"/"+action, nil, raw, false)
		return
	}

	writeJSONError(w, http.StatusNotFound, "not_found", "Amnion bridge route not found.")
}

func (b *Bridge) streamRunStatus(ctx context.Context, child *childRuntime, repo, runID string) int {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	scope := url.Values{"repo": {repo}}
	target := child.baseURL + "/v1/runs/" + url.PathEscape(runID) + "?" + scope.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, target, nil)
	if err != nil {
		return http.StatusBadGateway
	}
	req.Header.Set("Authorization", "Bearer "+child.bearerToken)
	req.Header.Set("Accept", "application/json")
	client := *b.httpClient
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	resp, err := client.Do(req)
	if err != nil {
		return http.StatusBadGateway
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusNotFound:
		return resp.StatusCode
	default:
		return http.StatusBadGateway
	}
}

func (b *Bridge) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSONError(w, http.StatusInternalServerError, "streaming_unsupported", "Streaming unsupported.")
		return
	}
	_, canonRoot, status, code, msg := b.resolveAllowedRepo(r.URL.Query().Get("repo"))
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
	if runID == "" {
		writeJSONError(w, http.StatusBadRequest, "run_required", "Select a repository run to observe its conversation.")
		return
	}
	if !safeRunIDRe.MatchString(runID) || runID == "." || runID == ".." {
		writeJSONError(w, http.StatusBadRequest, "invalid_run_id", "Invalid run_id query parameter.")
		return
	}

	child, err := b.ensurePincherRunning(r.Context())
	if err != nil {
		writeRuntimeUnavailable(w, err)
		return
	}
	switch b.streamRunStatus(r.Context(), child, canonRoot, runID) {
	case http.StatusNotFound:
		writeJSONError(w, http.StatusNotFound, "run_unavailable", "The selected run is unavailable in this repository.")
		return
	case http.StatusOK:

	default:
		writeJSONError(w, http.StatusBadGateway, "run_scope_unavailable", "Unable to verify the selected run in this repository.")
		return
	}

	q := url.Values{"repo": {canonRoot}, "run_id": {runID}}
	targetURL := child.baseURL + "/v1/stream?" + q.Encode()

	upReq, err := http.NewRequestWithContext(r.Context(), http.MethodGet, targetURL, nil)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "upstream_request_error", "Unable to build upstream stream request.")
		return
	}
	upReq.Header.Set("Authorization", "Bearer "+child.bearerToken)
	upReq.Header.Set("Accept", "text/event-stream")
	if lastEventID := r.Header.Get("Last-Event-ID"); lastEventID != "" {
		upReq.Header.Set("Last-Event-ID", lastEventID)
	}

	upResp, err := b.streamClient.Do(upReq)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "upstream_stream_error", "Unable to connect to Pincher event stream.")
		return
	}
	defer upResp.Body.Close()

	if upResp.StatusCode != http.StatusOK {
		writeJSONError(w, upResp.StatusCode, "upstream_stream_error", "Unable to read the Pincher event stream.")
		return
	}
	mediaType, _, err := mime.ParseMediaType(upResp.Header.Get("Content-Type"))
	if err != nil || mediaType != "text/event-stream" {
		writeJSONError(w, http.StatusBadGateway, "upstream_stream_error", "Unable to read the Pincher event stream.")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	reader := bufio.NewReader(upResp.Body)
	var frame bytes.Buffer
	var fragmentedLine bool
	for {
		fragment, readErr := reader.ReadSlice('\n')
		if (readErr != nil && readErr != bufio.ErrBufferFull) || frame.Len()+len(fragment) > maxStreamFrameBytes {
			return
		}
		frame.Write(fragment)
		if readErr == bufio.ErrBufferFull {
			fragmentedLine = true
			continue
		}

		if !fragmentedLine && (bytes.Equal(fragment, []byte("\n")) || bytes.Equal(fragment, []byte("\r\n"))) {
			if _, writeErr := w.Write(frame.Bytes()); writeErr != nil {
				return
			}
			flusher.Flush()
			if frame.Cap() > 64<<10 {
				frame = bytes.Buffer{}
			} else {
				frame.Reset()
			}
		}
		fragmentedLine = false
	}
}

func (b *Bridge) proxyJSON(w http.ResponseWriter, r *http.Request, child *childRuntime, method, path string, query url.Values, body []byte, scrub bool) {
	b.proxyJSONTransform(w, r, child, method, path, query, body, scrub, nil)
}

func (b *Bridge) proxyJSONTransform(w http.ResponseWriter, r *http.Request, child *childRuntime, method, path string, query url.Values, body []byte, scrub bool, transform func([]byte) []byte) {
	targetURL := child.baseURL + path
	if len(query) > 0 {
		targetURL += "?" + query.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	upReq, err := http.NewRequestWithContext(r.Context(), method, targetURL, bodyReader)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "upstream_request_error", "Failed to prepare upstream request.")
		return
	}
	upReq.Header.Set("Authorization", "Bearer "+child.bearerToken)
	upReq.Header.Set("Accept", "application/json")
	if body != nil {
		upReq.Header.Set("Content-Type", "application/json")
	}

	upResp, err := b.httpClient.Do(upReq)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "upstream_unavailable", "Pincher host did not respond.")
		return
	}
	defer upResp.Body.Close()

	if scrub {
		provider, err := readRedactedProvider(upResp.Body)
		if err != nil {
			writeJSONError(w, http.StatusBadGateway, "provider_unavailable", "The provider configuration is unavailable.")
			return
		}
		writeJSON(w, upResp.StatusCode, provider)
		return
	}

	raw, err := io.ReadAll(io.LimitReader(upResp.Body, 4<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "upstream_read_error", "Failed reading response from Pincher host.")
		return
	}
	if transform != nil && upResp.StatusCode >= 200 && upResp.StatusCode < 300 {
		raw = transform(raw)
	}

	ct := upResp.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/json; charset=utf-8"
	}
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(upResp.StatusCode)
	_, _ = w.Write(raw)
}

func scrubSecrets(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			low := strings.ToLower(k)
			if low == "api_key" || low == "apikey" || low == "secret" || low == "token" || low == "access_token" || low == "authorization" || low == "password" {
				if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
					out["has_api_key"] = true
				}
				continue
			}
			out[k] = scrubSecrets(item)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = scrubSecrets(item)
		}
		return out
	default:
		return v
	}
}

func readJSONObject(r io.Reader) (map[string]any, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxRequestBodyBytes+1))
	if err != nil {
		return nil, errors.New("failed to read request body")
	}
	if len(raw) > maxRequestBodyBytes {
		return nil, errors.New("request body exceeds 1 MiB limit")
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return nil, errors.New("request body must be a valid JSON object")
	}
	return obj, nil
}

func readOptionalJSONObject(r io.Reader) (map[string]any, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxRequestBodyBytes+1))
	if err != nil {
		return nil, errors.New("failed to read request body")
	}
	if len(raw) > maxRequestBodyBytes {
		return nil, errors.New("request body exceeds 1 MiB limit")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}, nil
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return nil, errors.New("request body must be a valid JSON object")
	}
	return obj, nil
}

func reserveLoopbackPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok || addr.Port <= 0 {
		return 0, errors.New("failed to resolve ephemeral loopback port")
	}
	return addr.Port, nil
}

func randomHexToken(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func canonicalizePath(p string) string {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return ""
	}
	abs, err := filepath.Abs(trimmed)
	if err != nil {
		return ""
	}
	if realPath, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(realPath)
	}
	return filepath.Clean(abs)
}

func stopChild(child *childRuntime) {
	if child == nil || child.cmd == nil || child.cmd.Process == nil {
		return
	}
	pgid := child.pgid
	if pgid <= 0 {
		pgid = child.cmd.Process.Pid
	}

	select {
	case <-child.done:
		if pgid > 0 {
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
		}
		return
	default:
	}

	if pgid > 0 {
		_ = syscall.Kill(-pgid, syscall.SIGTERM)
	}
	_ = child.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-child.done:
		// Reap any remaining descendant processes in the isolated process group (#124).
		if pgid > 0 {
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
		}
		return
	case <-time.After(2 * time.Second):
	}
	if pgid > 0 {
		_ = syscall.Kill(-pgid, syscall.SIGKILL)
	}
	_ = child.cmd.Process.Kill()
	select {
	case <-child.done:
	case <-time.After(1 * time.Second):
	}
}

func sampleChildProcessGroup(pgid int) (count int, totalRSSKB int64) {
	if pgid <= 0 {
		return 0, 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "pid=,pgid=,rss=").Output()
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		g, err1 := strconv.Atoi(fields[1])
		rss, err2 := strconv.ParseInt(fields[2], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		if g == pgid {
			count++
			totalRSSKB += rss
		}
	}
	return count, totalRSSKB
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]any{
		"error":   code,
		"message": message,
	})
}
