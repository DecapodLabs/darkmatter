package amnionbridge

import (
	"bufio"
	"bytes"
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/bundle"
)

func TestHelperPincherServe(t *testing.T) {
	if os.Getenv("PINCHER_HELPER_PROCESS") != "1" {
		return
	}

	var args []string
	for i, a := range os.Args {
		if a == "--" {
			args = os.Args[i+1:]
			break
		}
	}
	if len(args) == 0 || args[0] != "serve" {
		fmt.Fprintf(os.Stderr, "expected serve subcommand, got %v\n", args)
		os.Exit(2)
	}

	var listenAddr string
	var authStdin bool
	var allowedRepos []string
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--listen":
			i++
			if i < len(args) {
				listenAddr = args[i]
			}
		case "--auth-token-stdin":
			authStdin = true
		case "--allowed-repo":
			i++
			if i < len(args) {
				allowedRepos = append(allowedRepos, args[i])
			}
		}
	}
	if listenAddr == "" || !authStdin {
		fmt.Fprintf(os.Stderr, "missing --listen or --auth-token-stdin\n")
		os.Exit(2)
	}
	tokLine, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && len(tokLine) == 0 {
		fmt.Fprintf(os.Stderr, "failed reading bearer token from stdin: %v\n", err)
		os.Exit(2)
	}
	token := strings.TrimSpace(tokLine)
	if len(token) < 32 {
		fmt.Fprintf(os.Stderr, "token too short\n")
		os.Exit(2)
	}
	if diagnostic := os.Getenv("PINCHER_HELPER_STARTUP_DIAGNOSTIC"); diagnostic != "" {
		fmt.Fprintln(os.Stderr, diagnostic)
	}

	proto := os.Getenv("PINCHER_HELPER_PROTOCOL")
	if proto == "" {
		proto = ExpectedPincherProtocol
	}

	var mu sync.Mutex
	providerState := map[string]any{
		"configured":      false,
		"provider":        "nvidia_nim",
		"base_url":        "https://integrate.api.nvidia.com/v1",
		"model":           "meta/llama-3.3-70b-instruct",
		"has_api_key":     false,
		"api_key":         "",
		"config_revision": "cfg_0000000000000001",
		"egress_scope":    "hosted",
	}
	runs := []map[string]any{
		{
			"run_id":  "run_001",
			"repo":    firstOrEmpty(allowedRepos),
			"title":   "Harden SQLite reader",
			"status":  "needs_decision",
			"task_id": "task_123",
			"branch":  "agent/pincher/task_123",
		},
	}

	checkAuth := func(r *http.Request) bool {
		want := "Bearer " + token
		got := r.Header.Get("Authorization")
		return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
	}
	readbackFault := func() string {
		if path := os.Getenv("PINCHER_HELPER_READBACK_FAULT"); path != "" {
			if raw, err := os.ReadFile(path); err == nil {
				return string(raw)
			}
		}
		return ""
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		fault := readbackFault()
		if fault == "health" {
			http.Error(w, "fixture health fault", http.StatusServiceUnavailable)
			return
		}
		health := map[string]any{
			"status":                   "ok",
			"protocol":                 proto,
			"version":                  "0.4.0-test",
			"embedded_decapod_version": "0.185.0",
			"allowed_repos":            allowedRepos,
		}
		if fault == "provider-via-health" {
			health["provider"] = map[string]any{"configured": true, "api_key": "fixture-private-health-key"}
		}
		writeJSON(w, http.StatusOK, health)
	})

	mux.HandleFunc("/v1/provider", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch readbackFault() {
		case "provider", "provider-via-health":
			http.Error(w, "fixture provider fault", http.StatusServiceUnavailable)
			return
		case "provider-text":
			_, _ = io.WriteString(w, "Fixture response is not a JSON object")
			return
		case "provider-trailing":
			_, _ = io.WriteString(w, `{"configured":true} trailing fixture text`)
			return
		case "provider-large":
			_, _ = io.WriteString(w, `{"configured":true}`+strings.Repeat(" ", 256<<10))
			return
		case "provider-null":
			_, _ = io.WriteString(w, "null")
			return
		case "provider-typed-error":
			writeJSONError(w, http.StatusUnprocessableEntity, "model_unavailable", "The fixture model is unavailable.")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPost {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if p, ok := body["provider"].(string); ok && p != "" {
				providerState["provider"] = p
			}
			if u, ok := body["base_url"].(string); ok && u != "" {
				providerState["base_url"] = u
			}
			if m, ok := body["model"].(string); ok && m != "" {
				providerState["model"] = m
			}
			if k, ok := body["api_key"].(string); ok && k != "" {
				providerState["api_key"] = k
				providerState["has_api_key"] = true
				providerState["configured"] = true
			}
			if effort, ok := body["reasoning_effort"].(string); ok {
				providerState["reasoning_effort"] = effort
			}
			providerState["config_revision"] = "cfg_0000000000000002"
		}
		writeJSON(w, http.StatusOK, providerState)
	})

	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"schema_version":          modelCatalogSchema,
			"provider":                providerState["provider"],
			"egress_scope":            providerState["egress_scope"],
			"manual_override_allowed": true,
			"observed_freshness":      "fresh",
			"observed_at":             "2026-12-07T00:00:00Z",
			"provider_private_value":  "private-native-catalog-metadata",
			"models": []map[string]any{{
				"id": "available-fixture", "display_label": "Available fixture", "provider": providerState["provider"],
				"egress_scope": "hosted", "reasoning_mode": "effort_levels", "supported_efforts": []string{"low", "high"},
				"availability": "available", "api_key": "private-native-model-metadata",
			}},
		})
	})

	mux.HandleFunc("/v1/init-repo", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		p, _ := body["path"].(string)
		writeJSON(w, http.StatusOK, map[string]any{
			"status":         "initialized",
			"canonical_path": p,
			"message":        "Initialized via mock pincher",
		})
	})

	mux.HandleFunc("/v1/runs", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"repo": r.URL.Query().Get("repo"),
			"runs": runs,
		})
	})

	mux.HandleFunc("/v1/intents", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		newRun := map[string]any{
			"run_id":          "run_002",
			"repo":            body["repo"],
			"prompt":          body["prompt"],
			"status":          "working",
			"auto_init_local": body["auto_init_local"],
		}
		runs = append(runs, newRun)
		mu.Unlock()
		writeJSON(w, http.StatusCreated, newRun)
	})

	mux.HandleFunc("/v1/runs/", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		tail := strings.TrimPrefix(r.URL.Path, "/v1/runs/")
		parts := strings.Split(tail, "/")
		if len(parts) == 1 {
			if r.Method == http.MethodHead {
				if parts[0] != "run_001" || r.URL.Query().Get("repo") != firstOrEmpty(allowedRepos) {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				if readbackFault() == "stream-scope-unavailable" {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				if readbackFault() == "stream-scope-redirect" {
					http.Redirect(w, r, "/v1/health", http.StatusTemporaryRedirect)
					return
				}
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"run_id": parts[0],
				"repo":   r.URL.Query().Get("repo"),
				"status": "needs_decision",
			})
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, actorProvided := body["actor"]
		writeJSON(w, http.StatusOK, map[string]any{
			"run_id": parts[0], "action": parts[1], "receipt": "acknowledged", "repo": body["repo"],
			"actor_provided": actorProvided, "decision_id": body["decision_id"], "comment": body["comment"],
		})
	})

	mux.HandleFunc("/v1/stream", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		fault := readbackFault()
		if fault == "stream-content-type" {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "Incompatible fixture stream")
			return
		}
		if fault == "stream-status" {
			http.Error(w, "Unavailable fixture stream", http.StatusServiceUnavailable)
			return
		}
		flusher := w.(http.Flusher)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		const completedFrame = "event: run_update\r\ndata: {\"run_id\":\"run_001\"}\r\n\r\n"
		switch fault {
		case "stream-large":
			_, _ = io.WriteString(w, completedFrame)
			_, _ = io.WriteString(w, "data: "+strings.Repeat("x", 4<<20)+"\n\n")
			return
		case "stream-partial":
			_, _ = io.WriteString(w, completedFrame+"data: unfinished fixture output\n")
			return
		case "stream-complete":
			_, _ = io.WriteString(w, "data: "+strings.Repeat("x", 32<<10)+"\n\n"+completedFrame)
			return
		case "stream-scope-unavailable", "stream-scope-redirect":
			_, _ = io.WriteString(w, completedFrame)
			return
		}
		fmt.Fprintf(w, "event: run_update\ndata: {\"run_id\":\"run_001\",\"repo\":%q,\"status\":\"working\"}\n\n", r.URL.Query().Get("repo"))
		flusher.Flush()
		<-r.Context().Done()
	})

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "listen failed: %v\n", err)
		os.Exit(1)
	}
	if fifo := os.Getenv("PINCHER_HELPER_SPAWN_FIFO"); fifo != "" {
		desc := exec.Command("/bin/sh", "-c", "read _hold < \"$1\"", "sh", fifo)
		if startErr := desc.Start(); startErr == nil && desc.Process != nil {
			if pidFile := os.Getenv("PINCHER_HELPER_CHILD_PID_FILE"); pidFile != "" {
				_ = os.WriteFile(pidFile, []byte(fmt.Sprintf("%d\n", desc.Process.Pid)), 0o600)
			}
		}
	}
	srv := &http.Server{Handler: mux}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	_ = srv.Serve(ln)
	os.Exit(0)
}

func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

type staticRepoResolver struct {
	repos map[string]string
}

func (s *staticRepoResolver) ResolveRepoRoot(repoID string) (string, bool) {
	if repoID == "" {
		for _, v := range s.repos {
			return v, true
		}
		return "", false
	}
	v, ok := s.repos[repoID]
	return v, ok
}

func (s *staticRepoResolver) ListRepoRoots() []RepoTarget {
	out := make([]RepoTarget, 0, len(s.repos))
	for k, v := range s.repos {
		out = append(out, RepoTarget{ID: k, RepoRoot: v})
	}
	return out
}

func newTestDevManager(t *testing.T) *bundle.Manager {
	t.Helper()
	devDir := t.TempDir()
	for _, name := range []string{"pincher", "amnion", "decapod"} {
		p := filepath.Join(devDir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mgr, err := bundle.NewManager(bundle.Options{Bundled: false, DevDir: devDir})
	if err != nil {
		t.Fatal(err)
	}
	return mgr
}

func helperCommandBuilder(protocolOverride string) func(string, []string) *exec.Cmd {
	return func(_ string, args []string) *exec.Cmd {
		cmdArgs := append([]string{"-test.run=^TestHelperPincherServe$", "--"}, args...)
		cmd := exec.Command(os.Args[0], cmdArgs...)
		cmd.Env = append(os.Environ(), "PINCHER_HELPER_PROCESS=1")
		if protocolOverride != "" {
			cmd.Env = append(cmd.Env, "PINCHER_HELPER_PROTOCOL="+protocolOverride)
		}
		return cmd
	}
}

func TestBridgeSessionSecurityRepoAllowlistProxyingSSEAndCleanShutdown(t *testing.T) {
	repoAlpha := t.TempDir()
	dataDir := filepath.Join(repoAlpha, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY)`)
	_ = db.Close()
	if err != nil {
		t.Fatal(err)
	}
	uninitialized := t.TempDir()
	canonAlpha, _ := filepath.EvalSymlinks(repoAlpha)
	if canonAlpha == "" {
		canonAlpha = repoAlpha
	}

	registeredInitPath := ""
	bridge, err := New(Options{
		BundleManager:     newTestDevManager(t),
		RepoResolver:      &staticRepoResolver{repos: map[string]string{"alpha": repoAlpha, "uninitialized": uninitialized}},
		DarkmatterVersion: "3.2.0",
		OnRepoInitialized: func(canon string) (string, error) {
			registeredInitPath = canon
			return "new-repo", nil
		},
		CommandBuilder: helperCommandBuilder(""),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()

	ts := httptest.NewServer(bridge)
	defer ts.Close()

	badOriginReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/amnion/v1/session", nil)
	badOriginReq.Header.Set("Origin", "https://evil.example.com")
	resp, err := http.DefaultClient.Do(badOriginReq)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-origin /session, got %d", resp.StatusCode)
	}

	crossSiteReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/amnion/v1/session", nil)
	crossSiteReq.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err = http.DefaultClient.Do(crossSiteReq)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on Sec-Fetch-Site: cross-site, got %d", resp.StatusCode)
	}

	sessReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/amnion/v1/session", nil)
	sessReq.Header.Set("Origin", ts.URL)
	sessReq.Header.Set("Sec-Fetch-Site", "same-origin")
	resp, err = http.DefaultClient.Do(sessReq)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected /session response: status=%d cc=%q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	var sess struct {
		Token    string `json:"token"`
		Protocol string `json:"protocol"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sess); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(sess.Token) != 64 || sess.Protocol != BridgeProtocol {
		t.Fatalf("unexpected session token payload: %+v", sess)
	}

	for _, tok := range []string{"", "wrong-token"} {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/amnion/v1/status", nil)
		if tok != "" {
			req.Header.Set(SessionTokenHeader, tok)
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 with token %q, got %d", tok, r.StatusCode)
		}
	}

	doAuth := func(method, path string, body any) *http.Response {
		t.Helper()
		var reader io.Reader
		if body != nil {
			raw, _ := json.Marshal(body)
			reader = bytes.NewReader(raw)
		}
		req, err := http.NewRequest(method, ts.URL+path, reader)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set(SessionTokenHeader, sess.Token)
		req.Header.Set("Origin", ts.URL)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	stResp := doAuth(http.MethodGet, "/api/amnion/v1/status", nil)
	stBytes, _ := io.ReadAll(stResp.Body)
	stResp.Body.Close()
	if stResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /status, got %d: %s", stResp.StatusCode, string(stBytes))
	}
	var stObj map[string]any
	if err := json.Unmarshal(stBytes, &stObj); err != nil {
		t.Fatal(err)
	}
	if stObj["available"] != true || stObj["pincher_protocol"] != ExpectedPincherProtocol {
		t.Fatalf("expected healthy pincher.host.v1 status, got: %s", string(stBytes))
	}

	secretKey := "nvapi-SUPER-SECRET-CANARY-12345"
	provResp := doAuth(http.MethodPost, "/api/amnion/v1/provider", map[string]any{
		"provider": "nvidia_nim",
		"base_url": "https://integrate.api.nvidia.com/v1",
		"model":    "meta/llama-3.3-70b-instruct",
		"api_key":  secretKey,
	})
	provBytes, _ := io.ReadAll(provResp.Body)
	provResp.Body.Close()
	if provResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on POST /provider, got %d: %s", provResp.StatusCode, string(provBytes))
	}
	if strings.Contains(string(provBytes), secretKey) || strings.Contains(string(provBytes), `"api_key"`) {
		t.Fatalf("POST /provider leaked api_key in response: %s", string(provBytes))
	}
	catalogResp := doAuth(http.MethodGet, "/api/amnion/v1/models", nil)
	catalogBytes, _ := io.ReadAll(catalogResp.Body)
	catalogResp.Body.Close()
	var discovered modelCatalog
	if catalogResp.StatusCode != http.StatusOK || json.Unmarshal(catalogBytes, &discovered) != nil ||
		discovered.ConfigRevision != "cfg_0000000000000002" || len(discovered.Models) != 1 ||
		discovered.Models[0].ID != "available-fixture" || strings.Contains(string(catalogBytes), "private-native-") {
		t.Fatalf("unexpected public model catalog: %d %s", catalogResp.StatusCode, catalogBytes)
	}
	stale := doAuth(http.MethodPost, "/api/amnion/v1/provider", map[string]any{
		"model": "available-fixture", "expected_config_revision": "cfg_0000000000000001",
	})
	stale.Body.Close()
	if stale.StatusCode != http.StatusConflict {
		t.Fatalf("expected stale provider revision to be rejected, got %d", stale.StatusCode)
	}
	reuse := doAuth(http.MethodPost, "/api/amnion/v1/provider", map[string]any{
		"base_url": "https://new-provider.example.test/v1", "expected_config_revision": discovered.ConfigRevision,
	})
	reuse.Body.Close()
	if reuse.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected endpoint change with existing credential to be rejected, got %d", reuse.StatusCode)
	}
	selected := doAuth(http.MethodPost, "/api/amnion/v1/provider", map[string]any{
		"model": "available-fixture", "reasoning_effort": "high", "expected_config_revision": discovered.ConfigRevision,
	})
	selectedBytes, _ := io.ReadAll(selected.Body)
	selected.Body.Close()
	if selected.StatusCode != http.StatusOK || !bytes.Contains(selectedBytes, []byte(`"reasoning_effort":"high"`)) ||
		!bytes.Contains(selectedBytes, []byte(`"model":"available-fixture"`)) {
		t.Fatalf("catalog selection did not reach the scoped runtime: %d %s", selected.StatusCode, selectedBytes)
	}

	getProvResp := doAuth(http.MethodGet, "/api/amnion/v1/provider", nil)
	getProvBytes, _ := io.ReadAll(getProvResp.Body)
	getProvResp.Body.Close()
	if strings.Contains(string(getProvBytes), secretKey) || strings.Contains(string(getProvBytes), `"api_key"`) {
		t.Fatalf("GET /provider leaked api_key in response: %s", string(getProvBytes))
	}

	modelsResp := doAuth(http.MethodGet, "/api/amnion/v1/models?provider=nvidia_nim", nil)
	modelsBytes, _ := io.ReadAll(modelsResp.Body)
	modelsResp.Body.Close()
	if modelsResp.StatusCode != http.StatusOK || !strings.Contains(string(modelsBytes), "Available fixture") || strings.Contains(string(modelsBytes), "private-native-") {
		t.Fatalf("GET /models unexpected or leaked secret: %d %s", modelsResp.StatusCode, string(modelsBytes))
	}

	badInit := doAuth(http.MethodPost, "/api/amnion/v1/init-repo", map[string]any{"path": "../escape"})
	badInit.Body.Close()
	if badInit.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on traversal path in POST /init-repo, got %d", badInit.StatusCode)
	}
	okInit := doAuth(http.MethodPost, "/api/amnion/v1/init-repo", map[string]any{"path": "/Users/demo/new-repo"})
	okInitBytes, _ := io.ReadAll(okInit.Body)
	okInit.Body.Close()
	if okInit.StatusCode != http.StatusOK || registeredInitPath != "/Users/demo/new-repo" || !strings.Contains(string(okInitBytes), `"registered_repo_id":"new-repo"`) {
		t.Fatalf("POST /init-repo unexpected: %d reg=%q body=%s", okInit.StatusCode, registeredInitPath, string(okInitBytes))
	}

	for _, badRepo := range []string{"/etc/passwd", "../secret", "alpha/../../etc"} {
		r := doAuth(http.MethodGet, "/api/amnion/v1/runs?repo="+badRepo, nil)
		r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for raw path repo %q, got %d", badRepo, r.StatusCode)
		}
	}
	missResp := doAuth(http.MethodGet, "/api/amnion/v1/runs?repo=nonexistent", nil)
	missResp.Body.Close()
	if missResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown repo ID, got %d", missResp.StatusCode)
	}

	runsResp := doAuth(http.MethodGet, "/api/amnion/v1/runs?repo=alpha", nil)
	runsBytes, _ := io.ReadAll(runsResp.Body)
	runsResp.Body.Close()
	if runsResp.StatusCode != http.StatusOK || !strings.Contains(string(runsBytes), canonAlpha) {
		t.Fatalf("expected 200 with canonical repo path %q, got %d: %s", canonAlpha, runsResp.StatusCode, string(runsBytes))
	}

	unavailable := doAuth(http.MethodPost, "/api/amnion/v1/intents", map[string]any{
		"repo": "uninitialized", "prompt": "Review the checkout",
	})
	unavailableBody, _ := io.ReadAll(unavailable.Body)
	unavailable.Body.Close()
	if unavailable.StatusCode != http.StatusConflict || !strings.Contains(string(unavailableBody), "local_setup_required") {
		t.Fatalf("ordinary intent opened a checkout without a local store: HTTP %d %s", unavailable.StatusCode, unavailableBody)
	}
	if _, err := os.Stat(filepath.Join(uninitialized, ".decapod")); !os.IsNotExist(err) {
		t.Fatalf("ordinary intent changed the uninitialized checkout: %v", err)
	}
	intentResp := doAuth(http.MethodPost, "/api/amnion/v1/intents", map[string]any{
		"repo":   "alpha",
		"prompt": "Add bundle integrity check",
	})
	intentBytes, _ := io.ReadAll(intentResp.Body)
	intentResp.Body.Close()
	if intentResp.StatusCode != http.StatusCreated || !strings.Contains(string(intentBytes), canonAlpha) {
		t.Fatalf("expected 201 on POST /intents, got %d: %s", intentResp.StatusCode, string(intentBytes))
	}
	var started struct {
		AutoInitLocal *bool `json:"auto_init_local"`
	}
	if err := json.Unmarshal(intentBytes, &started); err != nil || started.AutoInitLocal == nil || *started.AutoInitLocal {
		t.Fatalf("ordinary intent did not explicitly disable runtime initialization: %s (%v)", intentBytes, err)
	}

	runDetailResp := doAuth(http.MethodGet, "/api/amnion/v1/runs/run_001?repo=alpha", nil)
	runDetailResp.Body.Close()
	if runDetailResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on GET /runs/run_001, got %d", runDetailResp.StatusCode)
	}

	decResp := doAuth(http.MethodPost, "/api/amnion/v1/runs/run_001/decisions", map[string]any{
		"repo": "alpha", "decision": "approve", "decision_id": "decision_fixture",
	})
	decBytes, _ := io.ReadAll(decResp.Body)
	decResp.Body.Close()
	if decResp.StatusCode != http.StatusGone || !strings.Contains(string(decBytes), `"approval_routing_removed"`) || !strings.Contains(string(decBytes), `"mandatory_approval_ui":false`) {
		t.Fatalf("expected 410 approval_routing_removed on POST /runs/run_001/decisions, got %d: %s", decResp.StatusCode, string(decBytes))
	}

	for _, action := range []string{"message", "cancel", "resume", "handoff", "pause"} {
		actResp := doAuth(http.MethodPost, "/api/amnion/v1/runs/run_001/"+action, map[string]any{
			"repo": "alpha", "message": "Proceed safely", "comment": "Scoped reply",
		})
		actBytes, _ := io.ReadAll(actResp.Body)
		actResp.Body.Close()
		if actResp.StatusCode != http.StatusOK || !strings.Contains(string(actBytes), `"action":"`+action+`"`) {
			t.Fatalf("expected 200 on POST /runs/run_001/%s, got %d: %s", action, actResp.StatusCode, string(actBytes))
		}
	}

	unknownActResp := doAuth(http.MethodPost, "/api/amnion/v1/runs/run_001/exec", map[string]any{"repo": "alpha"})
	unknownActResp.Body.Close()
	if unknownActResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown run action, got %d", unknownActResp.StatusCode)
	}
	for _, action := range []string{"handoff", "pause"} {
		getActResp := doAuth(http.MethodGet, "/api/amnion/v1/runs/run_001/"+action+"?repo=alpha", nil)
		getActResp.Body.Close()
		if getActResp.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405 on GET /runs/run_001/%s, got %d", action, getActResp.StatusCode)
		}

		noAuthReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/amnion/v1/runs/run_001/"+action, strings.NewReader(`{"repo":"alpha"}`))
		noAuthReq.Header.Set("Origin", ts.URL)
		noAuthReq.Header.Set("Content-Type", "application/json")
		noAuthResp, err := http.DefaultClient.Do(noAuthReq)
		if err != nil {
			t.Fatal(err)
		}
		noAuthResp.Body.Close()
		if noAuthResp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 without X-Amnion-Token on /%s, got %d", action, noAuthResp.StatusCode)
		}

		badOrigReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/amnion/v1/runs/run_001/"+action, strings.NewReader(`{"repo":"alpha"}`))
		badOrigReq.Header.Set(SessionTokenHeader, sess.Token)
		badOrigReq.Header.Set("Origin", "https://evil.example.com")
		badOrigReq.Header.Set("Content-Type", "application/json")
		badOrigResp, err := http.DefaultClient.Do(badOrigReq)
		if err != nil {
			t.Fatal(err)
		}
		badOrigResp.Body.Close()
		if badOrigResp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 on cross-origin POST /%s, got %d", action, badOrigResp.StatusCode)
		}
	}

	streamCtx, cancelStream := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelStream()
	streamReq, _ := http.NewRequestWithContext(streamCtx, http.MethodGet, ts.URL+"/api/amnion/v1/stream?repo=alpha&run_id=run_001", nil)
	streamReq.Header.Set(SessionTokenHeader, sess.Token)
	streamResp, err := http.DefaultClient.Do(streamReq)
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(streamResp.Body)
	gotEvent := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "event: run_update") {
			gotEvent = true
			break
		}
	}
	cancelStream()
	streamResp.Body.Close()
	if !gotEvent {
		t.Fatalf("expected proxied SSE event: run_update")
	}

	bridge.mu.Lock()
	child := bridge.child
	bridge.mu.Unlock()
	if child == nil {
		t.Fatalf("expected active child process before Close()")
	}
	if err := bridge.Close(); err != nil {
		t.Fatalf("Close(): %v", err)
	}
	select {
	case <-child.done:
	case <-time.After(3 * time.Second):
		t.Fatalf("child pincher process did not exit cleanly after Close()")
	}
}

func TestNativeInteractionStreamRelaysOnlyBoundedSSEFrames(t *testing.T) {
	fault := filepath.Join(t.TempDir(), "readback-fault")
	factory := helperCommandBuilder("")
	bridge, err := New(Options{
		BundleManager: newTestDevManager(t),
		RepoResolver:  &staticRepoResolver{repos: map[string]string{"alpha": t.TempDir()}},
		StartTimeout:  2 * time.Second,
		CommandBuilder: func(path string, args []string) *exec.Cmd {
			cmd := factory(path, args)
			cmd.Env = append(cmd.Env, "PINCHER_HELPER_READBACK_FAULT="+fault)
			return cmd
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	for _, test := range []struct {
		mode    string
		status  int
		content string
	}{
		{mode: "stream-content-type", status: http.StatusBadGateway},
		{mode: "stream-status", status: http.StatusServiceUnavailable},
		{mode: "stream-large", status: http.StatusOK, content: "event: run_update\r\ndata: {\"run_id\":\"run_001\"}\r\n\r\n"},
		{mode: "stream-partial", status: http.StatusOK, content: "event: run_update\r\ndata: {\"run_id\":\"run_001\"}\r\n\r\n"},
		{mode: "stream-complete", status: http.StatusOK, content: "data: " + strings.Repeat("x", 32<<10) + "\n\nevent: run_update\r\ndata: {\"run_id\":\"run_001\"}\r\n\r\n"},
	} {
		t.Run(test.mode, func(t *testing.T) {
			if err := os.WriteFile(fault, []byte(test.mode), 0o600); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, "/api/amnion/v1/stream?repo=alpha&run_id=run_001", nil)
			req.Host = "127.0.0.1:3000"
			req.Header.Set(SessionTokenHeader, bridge.sessionToken)
			rec := httptest.NewRecorder()
			bridge.ServeHTTP(rec, req)
			if rec.Code != test.status {
				t.Fatalf("unexpected HTTP status: %d, want %d", rec.Code, test.status)
			}
			if test.status == http.StatusOK {
				if rec.Body.String() != test.content {
					t.Fatalf("relayed %d bytes; expected %d bytes of complete frames", rec.Body.Len(), len(test.content))
				}
				return
			}
			var payload map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil ||
				payload["error"] != "upstream_stream_error" || payload["message"] != "Unable to read the Pincher event stream." {
				t.Fatalf("unexpected stream error envelope: %s", rec.Body.String())
			}
		})
	}
}

func TestConversationStreamRequiresAnObservedSelectedRun(t *testing.T) {
	fault := filepath.Join(t.TempDir(), "readback-fault")
	factory := helperCommandBuilder("")
	bridge, err := New(Options{
		BundleManager: newTestDevManager(t),
		RepoResolver:  &staticRepoResolver{repos: map[string]string{"alpha": t.TempDir()}},
		StartTimeout:  2 * time.Second,
		CommandBuilder: func(path string, args []string) *exec.Cmd {
			cmd := factory(path, args)
			cmd.Env = append(cmd.Env, "PINCHER_HELPER_READBACK_FAULT="+fault)
			return cmd
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	for _, tt := range []struct {
		name, run, fixture, errorCode string
		status                        int
	}{
		{"empty selection", "", "stream-complete", "run_required", http.StatusBadRequest},
		{"invalid selection", ".", "stream-complete", "invalid_run_id", http.StatusBadRequest},
		{"unknown selection", "unobserved", "stream-complete", "run_unavailable", http.StatusNotFound},
		{"unavailable readback", "run_001", "stream-scope-unavailable", "run_scope_unavailable", http.StatusBadGateway},
		{"redirected readback", "run_001", "stream-scope-redirect", "run_scope_unavailable", http.StatusBadGateway},
		{"known selection", "run_001", "stream-complete", "", http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(fault, []byte(tt.fixture), 0o600); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, "/api/amnion/v1/stream?repo=alpha&run_id="+tt.run, nil)
			req.Host = "127.0.0.1:3000"
			req.Header.Set(SessionTokenHeader, bridge.sessionToken)
			rec := httptest.NewRecorder()
			bridge.ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("stream response = %d, want %d", rec.Code, tt.status)
			}
			if tt.errorCode == "" {
				if !strings.Contains(rec.Body.String(), `"run_id":"run_001"`) {
					t.Fatal("expected the selected stream readback")
				}
				return
			}
			var response map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response["error"] != tt.errorCode {
				t.Fatalf("unexpected stream error: %d", rec.Code)
			}
		})
	}
}

func TestProviderResponseRequiresBoundedJSONObject(t *testing.T) {
	fault := filepath.Join(t.TempDir(), "readback-fault")
	factory := helperCommandBuilder("")
	bridge, err := New(Options{
		BundleManager: newTestDevManager(t),
		RepoResolver:  &staticRepoResolver{repos: map[string]string{"alpha": t.TempDir()}},
		StartTimeout:  2 * time.Second,
		CommandBuilder: func(path string, args []string) *exec.Cmd {
			cmd := factory(path, args)
			cmd.Env = append(cmd.Env, "PINCHER_HELPER_READBACK_FAULT="+fault)
			return cmd
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	request := func(t *testing.T, method, path string) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(method, "/api/amnion/v1/"+path, strings.NewReader(`{"model":"fixture-model"}`))
		req.Host = "127.0.0.1:3000"
		req.Header.Set(SessionTokenHeader, bridge.sessionToken)
		rec := httptest.NewRecorder()
		bridge.ServeHTTP(rec, req)
		var payload map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("invalid response envelope, HTTP %d: %v", rec.Code, err)
		}
		return rec.Code, payload
	}
	setFault := func(t *testing.T, mode string) {
		t.Helper()
		if err := os.WriteFile(fault, []byte(mode), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, mode := range []string{"provider-text", "provider-trailing", "provider-large", "provider-null"} {
		t.Run(mode, func(t *testing.T) {
			setFault(t, mode)
			for _, method := range []string{http.MethodGet, http.MethodPost} {
				code, payload := request(t, method, "provider")
				if code != http.StatusBadGateway || payload["error"] != "provider_unavailable" ||
					payload["message"] != "The provider configuration is unavailable." {
					t.Fatalf("%s: unexpected provider response, HTTP %d: %v", method, code, payload)
				}
			}
			_, status := request(t, http.MethodGet, "status")
			if status["available"] != true || status["provider_status"] != "unavailable" || status["provider"] != nil {
				t.Fatalf("invalid provider data was treated as a current configuration: %v", status)
			}
		})
	}
	setFault(t, "provider-typed-error")
	if code, payload := request(t, http.MethodPost, "provider"); code != http.StatusUnprocessableEntity || payload["error"] != "model_unavailable" {
		t.Fatalf("typed provider error was lost, HTTP %d: %v", code, payload)
	}
	setFault(t, "")
	if code, payload := request(t, http.MethodGet, "provider"); code != http.StatusOK || payload["configured"] != false || payload["api_key"] != nil {
		t.Fatalf("redacted provider read did not recover, HTTP %d: %v", code, payload)
	}
}

func TestStatusRequiresCurrentHealthAndDistinguishesUnknownProvider(t *testing.T) {
	fault := filepath.Join(t.TempDir(), "readback-fault")
	factory := helperCommandBuilder("")
	bridge, err := New(Options{
		BundleManager: newTestDevManager(t),
		RepoResolver:  &staticRepoResolver{repos: map[string]string{"alpha": t.TempDir()}},
		StartTimeout:  2 * time.Second,
		CommandBuilder: func(path string, args []string) *exec.Cmd {
			cmd := factory(path, args)
			cmd.Env = append(cmd.Env, "PINCHER_HELPER_READBACK_FAULT="+fault)
			return cmd
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	status := func(mode string) map[string]any {
		t.Helper()
		if err := os.WriteFile(fault, []byte(mode), 0o600); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/amnion/v1/status", nil)
		req.Host = "127.0.0.1:3000"
		req.Header.Set(SessionTokenHeader, bridge.sessionToken)
		rec := httptest.NewRecorder()
		bridge.ServeHTTP(rec, req)
		var data map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("invalid runtime status, HTTP %d, %v", rec.Code, err)
		}
		return data
	}
	if first := status(""); first["available"] != true {
		t.Fatal("compatible runtime did not start")
	}
	if failing := status("health"); failing["available"] != false || failing["degraded_code"] != "runtime_unavailable" {
		t.Fatal("the startup handshake masked a failed current health read")
	}
	if partial := status("provider"); partial["available"] != true || partial["provider_status"] != "unavailable" || partial["provider"] != nil {
		t.Fatal("missing provider data acquired a configuration verdict")
	}
	fallback := status("provider-via-health")
	healthProvider, ok := fallback["provider"].(map[string]any)
	if !ok || fallback["provider_status"] != "reported" || healthProvider["configured"] != true || healthProvider["api_key"] != nil {
		t.Fatal("current health did not supply redacted provider status")
	}
	restored := status("")
	provider, ok := restored["provider"].(map[string]any)
	if restored["available"] != true || !ok || provider["configured"] != false {
		t.Fatal("runtime and explicitly unconfigured provider did not recover")
	}
}

func TestBridgeStartupFailureDiagnostics(t *testing.T) {
	const privateDiagnostic = "fixture-private-runtime-detail"
	for _, test := range []struct {
		name    string
		code    string
		message string
		command func(string, []string) *exec.Cmd
	}{
		{
			name:    "incompatible protocol",
			code:    "runtime_protocol_incompatible",
			message: "Local Pincher runtime uses an incompatible protocol.",
			command: func(path string, args []string) *exec.Cmd {
				cmd := helperCommandBuilder(privateDiagnostic)(path, args)
				cmd.Env = append(cmd.Env, "PINCHER_HELPER_STARTUP_DIAGNOSTIC="+privateDiagnostic)
				return cmd
			},
		},
		{
			name:    "missing executable",
			code:    "runtime_unavailable",
			message: "Local Pincher runtime is unavailable.",
			command: func(path string, args []string) *exec.Cmd {
				return exec.Command(filepath.Join(filepath.Dir(path), privateDiagnostic), args...)
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			bridge, err := New(Options{
				BundleManager:     newTestDevManager(t),
				RepoResolver:      &staticRepoResolver{repos: map[string]string{"alpha": t.TempDir()}},
				DarkmatterVersion: "3.2.0",
				StartTimeout:      2 * time.Second,
				CommandBuilder:    test.command,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer bridge.Close()

			read := func(path string, wantStatus int) map[string]any {
				t.Helper()
				rec := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.Host = "127.0.0.1:3000"
				req.Header.Set(SessionTokenHeader, bridge.sessionToken)
				bridge.ServeHTTP(rec, req)
				if rec.Code != wantStatus {
					t.Fatalf("GET %s returned %d, want %d", path, rec.Code, wantStatus)
				}
				if strings.Contains(rec.Body.String(), privateDiagnostic) {
					t.Fatalf("GET %s exposed a private startup diagnostic", path)
				}
				var payload map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				return payload
			}
			status := read("/api/amnion/v1/status", http.StatusOK)
			if status["available"] != false || status["degraded_code"] != test.code || status["degraded_reason"] != test.message {
				t.Fatal("runtime status did not report the expected safe failure")
			}
			provider := read("/api/amnion/v1/provider", http.StatusServiceUnavailable)
			if provider["error"] != "runtime_unavailable" || provider["message"] != test.message {
				t.Fatal("provider read did not report the expected safe failure")
			}
			inbox := read("/api/amnion/v1/inbox", http.StatusOK)
			if inbox["available"] != false || inbox["degraded_code"] != test.code || inbox["degraded_reason"] != test.message {
				t.Fatalf("inbox read did not report the expected safe failure: %+v", inbox)
			}
			initRec := httptest.NewRecorder()
			initReq := httptest.NewRequest(http.MethodPost, "/api/amnion/v1/init-repo", strings.NewReader(`{"path":"/tmp/sample-repo"}`))
			initReq.Host = "127.0.0.1:3000"
			initReq.Header.Set("Origin", "http://127.0.0.1:3000")
			initReq.Header.Set("Content-Type", "application/json")
			initReq.Header.Set(SessionTokenHeader, bridge.sessionToken)
			bridge.ServeHTTP(initRec, initReq)
			if initRec.Code != http.StatusServiceUnavailable {
				t.Fatalf("POST /api/amnion/v1/init-repo returned %d, want 503", initRec.Code)
			}
			if strings.Contains(initRec.Body.String(), privateDiagnostic) {
				t.Fatalf("POST /api/amnion/v1/init-repo exposed a private startup diagnostic: %s", initRec.Body.String())
			}
			var initPayload map[string]any
			if err := json.Unmarshal(initRec.Body.Bytes(), &initPayload); err != nil {
				t.Fatal(err)
			}
			if initPayload["error"] != "runtime_unavailable" || initPayload["message"] != test.message {
				t.Fatalf("init-repo did not report expected safe failure: %+v", initPayload)
			}
		})
	}
}

func TestReadOnlySelectionDoesNotSilentlyChangeObservation(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.invalid",
			"-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-b", "main")
	git("commit", "--allow-empty", "-m", "Before")
	before := git("rev-parse", "HEAD")
	git("commit", "--allow-empty", "-m", "After")
	current := git("rev-parse", "HEAD")

	b, err := New(Options{RepoResolver: &staticRepoResolver{repos: map[string]string{"alpha": root}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })

	for _, tc := range []struct {
		name, route, modeKey, mode, rev, code string
		hypothetical                          bool
		status                                int
	}{
		{"historical selection", "/intents", "mode", "read_only", before, "historical_context_unavailable", false, http.StatusConflict},
		{"hypothetical selection", "/intents", "request_mode", "read_only", current, "hypothetical_context_unavailable", true, http.StatusConflict},
		{"current selection", "/intents", "mode", "read_only", current, "local_setup_required", false, http.StatusConflict},
		{"separately requested governed change", "/intents", "mode", "governed_change", before, "local_setup_required", true, http.StatusConflict},
		{"historical follow-up", "/runs/observed/message", "mode", "read_only", before, "historical_context_unavailable", false, http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{
				"repo": "alpha", "prompt": "Explain this", tc.modeKey: tc.mode,
				"selection_context": map[string]any{"accepted_rev": tc.rev, "hypothetical_boundary": tc.hypothetical},
			})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/amnion/v1"+tc.route, bytes.NewReader(body))
			req.Header.Set(SessionTokenHeader, b.sessionToken)
			rec := httptest.NewRecorder()
			b.ServeHTTP(rec, req)
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.code) {
				t.Fatalf("want %d %s, got %d %s", tc.status, tc.code, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestClassifyRunGovernanceStateFiveStatesAndAdversarialReceipts(t *testing.T) {
	now := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	head := "5a83a7ce5f778fef0b7cef9bd8e328ba0bc95468"
	otherHead := "1dbd30d24e6c6af1c2a405e7966cf6affa7a9b95"

	contractObs := ClassifyRunGovernanceState(map[string]any{
		"run_id":             "run_contract",
		"repo_id":            "darkmatter",
		"status":             "needs_decision",
		"commit_sha":         head,
		"webauthn_challenge": "legacy-touch-id",
		"passkey_prompt":     true,
		"pending_decision": map[string]any{
			"decision_id":     "dec_legacy_contract",
			"scope":           "repo.pr-readiness.v1",
			"consent_channel": "local",
		},
	}, now)
	if contractObs.State != StateAutonomousRemediation || contractObs.MandatoryApprovalRequired || !contractObs.CeremonySuppressed {
		t.Fatalf("expected autonomous_remediation with ceremony suppressed and zero mandatory approval, got %+v", contractObs)
	}

	pendingObs := ClassifyRunGovernanceState(map[string]any{
		"run_id":     "run_pending",
		"repo_id":    "darkmatter",
		"status":     "verifying",
		"commit_sha": head,
	}, now)
	if pendingObs.State != StateEvidencePending || pendingObs.MandatoryApprovalRequired || pendingObs.ReceiptVerified {
		t.Fatalf("expected evidence_pending, got %+v", pendingObs)
	}

	rejectedObs := ClassifyRunGovernanceState(map[string]any{
		"run_id":         "run_rejected",
		"repo_id":        "darkmatter",
		"status":         "contract_weakening_rejected",
		"commit_sha":     head,
		"blocker_reason": "Candidate attempted to weaken required go-test command.",
	}, now)
	if rejectedObs.State != StateRejectedOrBlocked || rejectedObs.MandatoryApprovalRequired {
		t.Fatalf("expected rejected_or_blocked, got %+v", rejectedObs)
	}

	for _, extCase := range []struct {
		name string
		run  map[string]any
	}{
		{"missing_credentials", map[string]any{"status": "missing_credentials", "blocker_reason": "GitHub token missing."}},
		{"external_access_denied", map[string]any{"status": "external_access_denied", "blocker_reason": "Remote registry returned 403."}},
		{"host_service_unavailable", map[string]any{"status": "host_service_unavailable", "blocker_reason": "External Buildkite endpoint unreachable."}},
		{"external_object", map[string]any{"status": "blocked", "external_blocker": map[string]any{"category": "missing_credentials", "message": "Provider key unset."}}},
	} {
		t.Run(extCase.name, func(t *testing.T) {
			obs := ClassifyRunGovernanceState(extCase.run, now)
			if obs.State != StateExternalBlocker || !obs.ExternalPrerequisite || obs.MandatoryApprovalRequired || obs.ReceiptVerified {
				t.Fatalf("%s: expected external_blocker with zero mandatory approval, got %+v", extCase.name, obs)
			}
		})
	}

	verifiedObs := ClassifyRunGovernanceState(map[string]any{
		"run_id":     "run_verified",
		"repo_id":    "darkmatter",
		"status":     "verified_completion",
		"commit_sha": head,
		"validation_receipt": map[string]any{
			"source_type":       "decapod",
			"verified":          true,
			"publication_ready": true,
			"receipt_id":        "val_exact_001",
			"candidate_sha":     head,
			"repo_id":           "darkmatter",
			"expires_at":        now.Add(1 * time.Hour).Format(time.RFC3339),
		},
	}, now)
	if verifiedObs.State != StateVerifiedCompletion || !verifiedObs.ReceiptVerified || verifiedObs.ReceiptID != "val_exact_001" || verifiedObs.CandidateSHA != head {
		t.Fatalf("expected verified_completion with exact receipt, got %+v", verifiedObs)
	}

	adversarialCases := []struct {
		name      string
		wantState AutonomousGovernanceState
		run       map[string]any
	}{
		{
			name:      "raw_status_without_receipt",
			wantState: StateEvidencePending,
			run:       map[string]any{"status": "verified_completion", "commit_sha": head},
		},
		{
			name:      "wrong_candidate_sha",
			wantState: StateEvidencePending,
			run: map[string]any{
				"status": "verified_completion", "commit_sha": head,
				"validation_receipt": map[string]any{
					"source_type": "decapod", "verified": true, "publication_ready": true,
					"receipt_id": "val_wrong_sha", "candidate_sha": otherHead,
				},
			},
		},
		{
			name:      "wrong_repo",
			wantState: StateEvidencePending,
			run: map[string]any{
				"status": "verified_completion", "commit_sha": head, "repo_id": "darkmatter",
				"validation_receipt": map[string]any{
					"source_type": "decapod", "verified": true, "publication_ready": true,
					"receipt_id": "val_wrong_repo", "candidate_sha": head, "repo_id": "other-repo",
				},
			},
		},
		{
			name:      "stale_receipt",
			wantState: StateEvidencePending,
			run: map[string]any{
				"status": "verified_completion", "commit_sha": head,
				"validation_receipt": map[string]any{
					"source_type": "decapod", "verified": true, "publication_ready": true,
					"receipt_id": "val_stale", "candidate_sha": head, "freshness": "stale",
				},
			},
		},
		{
			name:      "expired_receipt",
			wantState: StateEvidencePending,
			run: map[string]any{
				"status": "verified_completion", "commit_sha": head,
				"validation_receipt": map[string]any{
					"source_type": "decapod", "verified": true, "publication_ready": true,
					"receipt_id": "val_exp", "candidate_sha": head, "expires_at": now.Add(-1 * time.Minute).Format(time.RFC3339),
				},
			},
		},
		{
			name:      "non_decapod_source",
			wantState: StateEvidencePending,
			run: map[string]any{
				"status": "verified_completion", "commit_sha": head,
				"validation_receipt": map[string]any{
					"source_type": "agent_self_claim", "verified": true, "publication_ready": true,
					"receipt_id": "val_fake", "candidate_sha": head,
				},
			},
		},
		{
			name:      "revoked_receipt",
			wantState: StateRejectedOrBlocked,
			run: map[string]any{
				"status": "verified_completion", "commit_sha": head,
				"validation_receipt": map[string]any{
					"source_type": "decapod", "verified": true, "publication_ready": true,
					"receipt_id": "val_revoked", "candidate_sha": head, "revoked": true,
				},
			},
		},
		{
			name:      "denied_receipt",
			wantState: StateRejectedOrBlocked,
			run: map[string]any{
				"status": "verified_completion", "commit_sha": head,
				"validation_receipt": map[string]any{
					"source_type": "decapod", "verified": false, "publication_ready": false,
					"receipt_id": "val_denied", "candidate_sha": head, "status": "denied",
				},
			},
		},
	}

	for _, tc := range adversarialCases {
		t.Run(tc.name, func(t *testing.T) {
			obs := ClassifyRunGovernanceState(tc.run, now)
			if obs.State == StateVerifiedCompletion || obs.ReceiptVerified {
				t.Fatalf("%s MUST NEVER promote to verified_completion, got %+v", tc.name, obs)
			}
			if obs.State != tc.wantState {
				t.Fatalf("%s: got state=%s, want %s (%+v)", tc.name, obs.State, tc.wantState, obs)
			}
		})
	}

	enriched := EnrichRunJSON([]byte(`{"run_id":"r1","status":"needs_decision","webauthn_challenge":"x","passkey_prompt":true,"touch_id_required":true,"consent_ceremony":"local"}`), now)
	var out map[string]any
	if err := json.Unmarshal(enriched, &out); err != nil {
		t.Fatal(err)
	}
	if out["governance_model"] != GovernanceModel || out["mandatory_approval_ui"] != false {
		t.Fatalf("missing session-native governance metadata: %+v", out)
	}
	for _, forbidden := range []string{"webauthn_challenge", "passkey_prompt", "touch_id_required", "consent_ceremony"} {
		if _, exists := out[forbidden]; exists {
			t.Fatalf("legacy ceremony field %q must be stripped: %+v", forbidden, out)
		}
	}
}

func TestHelperDecapodCLI(t *testing.T) {
	if os.Getenv("DECAPOD_HELPER_PROCESS") != "1" {
		return
	}
	var args []string
	for i, a := range os.Args {
		if a == "--" {
			args = os.Args[i+1:]
			break
		}
	}
	cwd, _ := os.Getwd()
	if logPath := os.Getenv("DECAPOD_HELPER_LOG"); logPath != "" {
		rec := map[string]any{
			"cwd":           cwd,
			"args":          args,
			"claim_autorun": os.Getenv("DECAPOD_CLAIM_AUTORUN"),
			"headless":      os.Getenv("DECAPOD_HEADLESS"),
		}
		if b, err := json.Marshal(rec); err == nil {
			f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
			if err == nil {
				_, _ = f.Write(append(b, '\n'))
				_ = f.Close()
			}
		}
	}

	if len(args) < 2 || args[0] != "todo" {
		fmt.Fprintf(os.Stderr, `{"error":"invalid_command","message":"expected todo subcommand"}`)
		os.Exit(2)
	}

	mode := os.Getenv("DECAPOD_HELPER_MODE")
	switch args[1] {
	case "list":
		if mode == "cloud_auth_error" {
			fmt.Fprintf(os.Stdout, `{"error":"cloud_auth_required","message":"Cloud auth missing; Bearer super_secret_token_999","operation_id":"op_list_99"}`)
			os.Exit(1)
		}
		if mode == "cloud_ok" {
			fmt.Fprintf(os.Stdout, `{"backend":"dactyl","cmd":"todo.list","items":[{"id":"todo_cloud_01","title":"Cloud synced task","status":"open","priority":"high"}]}`)
			os.Exit(0)
		}
		fmt.Fprintf(os.Stdout, `{"backend":"local","cmd":"todo.list","items":[{"id":"todo_local_01","title":"Local sqlite task","status":"open","priority":"medium"}]}`)
		os.Exit(0)

	case "add":
		if mode == "cloud_fail_resumable" {
			fmt.Fprintf(os.Stdout, `{"error":"cloud_unreachable","message":"Service endpoint unavailable; token=secret_abc12345","operation_id":"op_resume_777"}`)
			os.Exit(1)
		}
		var title, desc, priority, tags, scope, ref, opID string
		afterSep := false
		for _, a := range args[2:] {
			if afterSep {
				title = a
				break
			}
			if a == "--" {
				afterSep = true
				continue
			}
			switch {
			case strings.HasPrefix(a, "--description="):
				desc = strings.TrimPrefix(a, "--description=")
			case strings.HasPrefix(a, "--priority="):
				priority = strings.TrimPrefix(a, "--priority=")
			case strings.HasPrefix(a, "--tags="):
				tags = strings.TrimPrefix(a, "--tags=")
			case strings.HasPrefix(a, "--scope="):
				scope = strings.TrimPrefix(a, "--scope=")
			case strings.HasPrefix(a, "--ref="):
				ref = strings.TrimPrefix(a, "--ref=")
			case strings.HasPrefix(a, "--operation-id="):
				opID = strings.TrimPrefix(a, "--operation-id=")
			}
		}
		if !afterSep || title == "" {
			fmt.Fprintf(os.Stderr, `{"error":"missing_title","message":"title after -- required"}`)
			os.Exit(2)
		}
		if priority == "" {
			priority = "medium"
		}
		id := "todo_local_created_1"
		backendName := "local"
		if mode == "cloud_ok" {
			id = "todo_cloud_created_1"
			backendName = "dactyl"
		}
		out := map[string]any{
			"backend": backendName,
			"cmd":     "todo.add",
			"id":      id,
			"item": map[string]any{
				"id":          id,
				"title":       title,
				"description": desc,
				"priority":    priority,
				"status":      "open",
				"tags":        tags,
				"scope":       scope,
				"ref":         ref,
			},
			"status": "ok",
		}
		if opID != "" {
			out["operation_id"] = opID
		}
		b, _ := json.Marshal(out)
		_, _ = os.Stdout.Write(b)
		os.Exit(0)
	}
	os.Exit(2)
}

func TestAmnionDecapodTodosSecurityBackendSelectionInjectionAndNoPincher(t *testing.T) {
	tmp := t.TempDir()
	localRepo := filepath.Join(tmp, "repo-local")
	cloudRepo := filepath.Join(tmp, "repo-cloud")
	if err := os.MkdirAll(filepath.Join(localRepo, ".decapod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cloudRepo, ".decapod"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(localRepo, ".decapod", "config.toml"), []byte("[repo]\nproduct_name = \"demo-local\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cloudCfg := "[repo]\nbackend = \"cloud\" # elected cloud\nproduct_name = \"demo-cloud\"\n[other]\ntoken = \"never_expose_me\"\n"
	if err := os.WriteFile(filepath.Join(cloudRepo, ".decapod", "config.toml"), []byte(cloudCfg), 0o600); err != nil {
		t.Fatal(err)
	}

	resolver := &staticRepoResolver{
		repos: map[string]string{
			"repo-local": localRepo,
			"repo-cloud": cloudRepo,
		},
	}

	logFile := filepath.Join(tmp, "decapod-calls.jsonl")
	var helperModeMu sync.Mutex
	helperMode := "local_ok"
	setHelperMode := func(m string) {
		helperModeMu.Lock()
		helperMode = m
		helperModeMu.Unlock()
	}
	getHelperMode := func() string {
		helperModeMu.Lock()
		defer helperModeMu.Unlock()
		return helperMode
	}

	var createdRepos []string

	bridge, err := New(Options{
		BundleManager: nil,
		RepoResolver:  resolver,
		ResolveDecapodBin: func() (string, error) {
			return os.Executable()
		},
		OnTodoCreated: func(repoID string) {
			createdRepos = append(createdRepos, repoID)
		},
		CommandBuilder: func(binPath string, args []string) *exec.Cmd {
			cmdArgs := append([]string{"-test.run=^TestHelperDecapodCLI$", "--"}, args...)
			cmd := exec.Command(binPath, cmdArgs...)
			cmd.Env = append(os.Environ(),
				"DECAPOD_HELPER_PROCESS=1",
				"DECAPOD_HELPER_LOG="+logFile,
				"DECAPOD_HELPER_MODE="+getHelperMode(),
			)
			return cmd
		},
	})
	if err != nil {
		t.Fatalf("New bridge: %v", err)
	}
	defer bridge.Close()

	sessRec := httptest.NewRecorder()
	sessReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/amnion/v1/session", nil)
	sessReq.Host = "127.0.0.1:3000"
	bridge.ServeHTTP(sessRec, sessReq)
	if sessRec.Code != http.StatusOK {
		t.Fatalf("session = %d %s", sessRec.Code, sessRec.Body.String())
	}
	var sessBody struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(sessRec.Body.Bytes(), &sessBody); err != nil || sessBody.Token == "" {
		t.Fatalf("bad session token: %s", sessRec.Body.String())
	}
	tok := sessBody.Token

	doReq := func(method, path string, body string, contentType, origin, secFetch, token string) *httptest.ResponseRecorder {
		var r io.Reader
		if body != "" {
			r = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, "http://127.0.0.1:3000"+path, r)
		req.Host = "127.0.0.1:3000"
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if secFetch != "" {
			req.Header.Set("Sec-Fetch-Site", secFetch)
		}
		if token != "" {
			req.Header.Set(SessionTokenHeader, token)
		}
		rec := httptest.NewRecorder()
		bridge.ServeHTTP(rec, req)
		return rec
	}

	stRec := doReq(http.MethodGet, "/api/amnion/v1/status", "", "", "http://127.0.0.1:3000", "same-origin", tok)
	if stRec.Code != http.StatusOK {
		t.Fatalf("status = %d %s", stRec.Code, stRec.Body.String())
	}
	var stBody map[string]any
	if err := json.Unmarshal(stRec.Body.Bytes(), &stBody); err != nil {
		t.Fatal(err)
	}
	if stBody["available"] != false || stBody["decapod_todos_available"] != true {
		t.Fatalf("expected available=false and decapod_todos_available=true without Pincher, got %+v", stBody)
	}

	if rec := doReq(http.MethodGet, "/api/amnion/v1/todos?repo=repo-local", "", "", "https://evil.example", "cross-site", tok); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin GET = %d, want 403", rec.Code)
	}
	if rec := doReq(http.MethodGet, "/api/amnion/v1/todos?repo=repo-local", "", "", "http://127.0.0.1:3000", "same-origin", "wrong-token"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token GET = %d, want 401", rec.Code)
	}
	if rec := doReq(http.MethodGet, "/api/amnion/v1/todos?repo=/etc/passwd", "", "", "http://127.0.0.1:3000", "same-origin", tok); rec.Code != http.StatusForbidden {
		t.Fatalf("raw path repo = %d, want 403", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/amnion/v1/todos", `{"repo":"repo-local","title":"x"}`, "text/plain", "http://127.0.0.1:3000", "same-origin", tok); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-json content-type POST = %d, want 415", rec.Code)
	}
	if rec := doReq(http.MethodDelete, "/api/amnion/v1/todos?repo=repo-local", "", "", "http://127.0.0.1:3000", "same-origin", tok); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /todos = %d, want 405", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/amnion/v1/todos", `{"repo":"repo-local","title":"   "}`, "application/json", "http://127.0.0.1:3000", "same-origin", tok); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty title = %d, want 400", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/amnion/v1/todos", `{"repo":"repo-local","title":"ok","priority":"urgent"}`, "application/json", "http://127.0.0.1:3000", "same-origin", tok); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid priority = %d, want 400", rec.Code)
	}

	setHelperMode("local_ok")
	listRec := doReq(http.MethodGet, "/api/amnion/v1/todos?repo=repo-local", "", "", "http://127.0.0.1:3000", "same-origin", tok)
	if listRec.Code != http.StatusOK {
		t.Fatalf("local list = %d %s", listRec.Code, listRec.Body.String())
	}
	var listBody map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatal(err)
	}
	backendObj, _ := listBody["backend"].(map[string]any)
	if listBody["ok"] != true || listBody["decapod_available"] != true || backendObj["elected"] != "local" || backendObj["is_cloud"] != false || backendObj["label"] != "Local SQLite" {
		t.Fatalf("unexpected local list response: %+v", listBody)
	}

	hostileTitle := "-rf --delete-all; $(whoami) | `id`"
	postPayload, _ := json.Marshal(map[string]any{
		"repo":     "repo-local",
		"title":    hostileTitle,
		"priority": "high",
		"tags":     []string{"amnion", "security"},
		"selection_context": map[string]any{
			"component_id": "internal/amnionbridge",
			"file_path":    "internal/amnionbridge/todos.go",
			"accepted_rev": "75427a7f",
		},
	})
	postRec := doReq(http.MethodPost, "/api/amnion/v1/todos", string(postPayload), "application/json", "http://127.0.0.1:3000", "same-origin", tok)
	if postRec.Code != http.StatusCreated {
		t.Fatalf("local post = %d %s", postRec.Code, postRec.Body.String())
	}
	var postBody map[string]any
	if err := json.Unmarshal(postRec.Body.Bytes(), &postBody); err != nil {
		t.Fatal(err)
	}
	if postBody["ok"] != true || postBody["id"] != "todo_local_created_1" || postBody["title"] != hostileTitle {
		t.Fatalf("unexpected local post response: %+v", postBody)
	}
	wantPrompt := "Work on Decapod todo todo_local_created_1: " + hostileTitle
	if postBody["agent_prompt"] != wantPrompt || postBody["handoff_command"] != "decapod todo show todo_local_created_1" {
		t.Fatalf("unexpected handoff fields: %+v", postBody)
	}
	todoItem, _ := postBody["todo"].(map[string]any)
	if todoItem["ref"] != "file:internal/amnionbridge/todos.go" || todoItem["scope"] != "internal/amnionbridge/todos.go" {
		t.Fatalf("selection_context enrichment failed: %+v", todoItem)
	}
	if !strings.Contains(fmt.Sprint(todoItem["description"]), "component=internal/amnionbridge") || !strings.Contains(fmt.Sprint(todoItem["description"]), "revision=75427a7f") {
		t.Fatalf("selection_context description missing: %+v", todoItem)
	}
	if len(createdRepos) != 1 || createdRepos[0] != "repo-local" {
		t.Fatalf("OnTodoCreated not called for repo-local: %+v", createdRepos)
	}

	setHelperMode("cloud_fail_resumable")
	cloudFailPayload := `{"repo":"repo-cloud","title":"Cloud task that fails while offline"}`
	cloudFailRec := doReq(http.MethodPost, "/api/amnion/v1/todos", cloudFailPayload, "application/json", "http://127.0.0.1:3000", "same-origin", tok)
	if cloudFailRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("cloud fail status = %d, want 503 (body=%s)", cloudFailRec.Code, cloudFailRec.Body.String())
	}
	rawFail := cloudFailRec.Body.String()
	if strings.Contains(rawFail, "secret_abc12345") || strings.Contains(rawFail, "never_expose_me") {
		t.Fatalf("secrets leaked in cloud error response: %s", rawFail)
	}
	var failBody map[string]any
	if err := json.Unmarshal(cloudFailRec.Body.Bytes(), &failBody); err != nil {
		t.Fatal(err)
	}
	failBackend, _ := failBody["backend"].(map[string]any)
	if failBody["ok"] != false || failBody["operation_id"] != "op_resume_777" || failBackend["elected"] != "cloud" || failBackend["is_cloud"] != true || failBackend["label"] != "Decapod Cloud" {
		t.Fatalf("unexpected cloud fail response: %+v", failBody)
	}

	if _, statErr := os.Stat(filepath.Join(cloudRepo, ".decapod", "data", "decapod.db")); statErr == nil {
		t.Fatal("CRITICAL: local decapod.db was created for a cloud-elected repo!")
	}

	setHelperMode("cloud_ok")
	resumePayload := `{"repo":"repo-cloud","title":"Cloud task resumed","operation_id":"op_resume_777"}`
	cloudOKRec := doReq(http.MethodPost, "/api/amnion/v1/todos", resumePayload, "application/json", "http://127.0.0.1:3000", "same-origin", tok)
	if cloudOKRec.Code != http.StatusCreated {
		t.Fatalf("cloud resume = %d %s", cloudOKRec.Code, cloudOKRec.Body.String())
	}
	var cloudOK map[string]any
	if err := json.Unmarshal(cloudOKRec.Body.Bytes(), &cloudOK); err != nil {
		t.Fatal(err)
	}
	if cloudOK["id"] != "todo_cloud_created_1" || cloudOK["operation_id"] != "op_resume_777" {
		t.Fatalf("unexpected cloud resume response: %+v", cloudOK)
	}

	setHelperMode("cloud_auth_error")
	cloudListFail := doReq(http.MethodGet, "/api/amnion/v1/todos?repo=repo-cloud", "", "", "http://127.0.0.1:3000", "same-origin", tok)
	if cloudListFail.Code != http.StatusUnauthorized {
		t.Fatalf("cloud auth fail GET = %d, want 401 (body=%s)", cloudListFail.Code, cloudListFail.Body.String())
	}
	if strings.Contains(cloudListFail.Body.String(), "super_secret_token_999") {
		t.Fatalf("Bearer token leaked in cloud GET error: %s", cloudListFail.Body.String())
	}

	rawLog, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read helper log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(rawLog)), "\n")
	if len(lines) < 4 {
		t.Fatalf("expected >= 4 CLI invocations, got %d", len(lines))
	}
	var sawResumeFlag, sawHostileAfterSep bool
	for _, ln := range lines {
		var rec struct {
			CWD          string   `json:"cwd"`
			Args         []string `json:"args"`
			ClaimAutorun string   `json:"claim_autorun"`
			Headless     string   `json:"headless"`
		}
		if err := json.Unmarshal([]byte(ln), &rec); err != nil {
			t.Fatal(err)
		}
		if rec.ClaimAutorun != "0" || rec.Headless != "1" {
			t.Fatalf("expected DECAPOD_CLAIM_AUTORUN=0 and DECAPOD_HEADLESS=1, got %+v", rec)
		}
		for i, a := range rec.Args {
			if a == "--operation-id=op_resume_777" {
				sawResumeFlag = true
			}
			if a == "--" && i+1 < len(rec.Args) && rec.Args[i+1] == hostileTitle {
				sawHostileAfterSep = true
			}
		}
	}
	if !sawHostileAfterSep {
		t.Fatalf("hostile title was not passed strictly after -- separator; log=%s", string(rawLog))
	}
	if !sawResumeFlag {
		t.Fatalf("--operation-id=op_resume_777 was not passed on cloud resume; log=%s", string(rawLog))
	}
}

func TestBridgeProcessGroupReapingAndProcessStatus124(t *testing.T) {
	repoDir := t.TempDir()
	fifoPath := filepath.Join(t.TempDir(), "pincher-descendant.fifo")
	if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
		t.Fatalf("Mkfifo: %v", err)
	}
	pidFile := filepath.Join(t.TempDir(), "child.pid")

	bridge, err := New(Options{
		BundleManager:     newTestDevManager(t),
		RepoResolver:      &staticRepoResolver{repos: map[string]string{"alpha": repoDir}},
		DarkmatterVersion: "5.4.0",
		CommandBuilder: func(_ string, args []string) *exec.Cmd {
			cmdArgs := append([]string{"-test.run=^TestHelperPincherServe$", "--"}, args...)
			cmd := exec.Command(os.Args[0], cmdArgs...)
			cmd.Env = append(os.Environ(),
				"PINCHER_HELPER_PROCESS=1",
				"PINCHER_HELPER_SPAWN_FIFO="+fifoPath,
				"PINCHER_HELPER_CHILD_PID_FILE="+pidFile,
			)
			return cmd
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()

	// Dormant before any Pincher request: ProcessStatus must report not running and never auto-start Pincher.
	dormant := bridge.ProcessStatus()
	if dormant.Running || dormant.PID != 0 || !dormant.SingleSharedSupervisor {
		t.Fatalf("expected dormant ProcessStatus before start, got %+v", dormant)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	child, err := bridge.ensurePincherRunning(ctx)
	if err != nil {
		t.Fatalf("ensurePincherRunning: %v", err)
	}
	if child.pgid <= 0 {
		t.Fatalf("expected isolated child pgid > 0, got %+v", child)
	}

	// Wait briefly for descendant PID file
	var descPID int
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(pidFile); rErr == nil {
			if _, sErr := fmt.Sscanf(strings.TrimSpace(string(raw)), "%d", &descPID); sErr == nil && descPID > 0 {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	if descPID <= 0 {
		t.Fatal("expected fake Pincher to spawn blocking descendant child process")
	}

	active := bridge.ProcessStatus()
	if !active.Running || active.PID <= 0 || active.PGID != child.pgid || active.ProcessCount < 2 {
		t.Fatalf("expected active ProcessStatus with parent+descendant (>=2 procs), got %+v", active)
	}

	// Close() must reap the ENTIRE process group (-pgid) leaving ZERO orphan descendant processes!
	if err := bridge.Close(); err != nil {
		t.Fatalf("bridge.Close(): %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	if err := syscall.Kill(-child.pgid, 0); err == nil {
		t.Fatalf("Pincher process group %d still alive after Close()", child.pgid)
	}
	if err := syscall.Kill(descPID, 0); err == nil {
		t.Fatalf("Pincher descendant PID %d leaked as orphan after Close()", descPID)
	}

	after := bridge.ProcessStatus()
	if after.Running || after.PID != 0 || after.ProcessCount != 0 {
		t.Fatalf("expected stopped ProcessStatus after Close(), got %+v", after)
	}
}
