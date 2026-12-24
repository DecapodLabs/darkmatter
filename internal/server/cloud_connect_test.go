package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/cloudaccount"
	"github.com/DecapodLabs/darkmatter/internal/controlplane"
	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

type staticRepoResolver struct {
	roots map[string]string
}

func (s staticRepoResolver) ResolveRepoRoot(repoID string) (string, bool) {
	if repoID == "" {
		if r, ok := s.roots["default"]; ok {
			return r, true
		}
	}
	r, ok := s.roots[repoID]
	return r, ok
}

func (s staticRepoResolver) ListRepoRoots() []manifold.AssemblyRepoTarget {
	out := make([]manifold.AssemblyRepoTarget, 0, len(s.roots))
	for id, root := range s.roots {
		out = append(out, manifold.AssemblyRepoTarget{ID: id, RepoRoot: root})
	}
	return out
}

func writeFakeDecapodBin(t *testing.T, scriptBody string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fake-decapod")
	content := "#!/bin/sh\nset -eu\n" + scriptBody + "\n"
	if err := os.WriteFile(bin, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake decapod bin: %v", err)
	}
	return bin
}

func setupSampleGitRepo(t *testing.T, remoteURL, backend string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".git", "objects"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if remoteURL != "" {
		cfg := "[core]\n\trepositoryformatversion = 0\n[remote \"origin\"]\n\turl = " + remoteURL + "\n"
		if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte(cfg), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if backend != "" {
		if err := os.MkdirAll(filepath.Join(dir, ".decapod"), 0o755); err != nil {
			t.Fatal(err)
		}
		toml := "[repo]\nbackend = \"" + backend + "\"\nproduct_name = \"sample-repo\"\n"
		if err := os.WriteFile(filepath.Join(dir, ".decapod", "config.toml"), []byte(toml), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestParseGitHubRemoteSlugAndBackendNormalization(t *testing.T) {
	cases := map[string]string{
		"git@github.com:example-org/sample-repo.git":                 "example-org/sample-repo",
		"git@github.com:example-org/sample-repo":                     "example-org/sample-repo",
		"ssh://git@github.com/example-org/sample-repo.git":           "example-org/sample-repo",
		"https://github.com/example-org/sample-repo.git":             "example-org/sample-repo",
		"https://user:secret-token@github.com/example-org/sample.git": "example-org/sample",
		"https://gitlab.com/example-org/sample-repo.git":             "",
		"https://github.com/../escape.git":                           "",
		"not-a-url":                                                  "",
	}
	for raw, want := range cases {
		if got := localgit.ParseGitHubRemoteSlug(raw); got != want {
			t.Errorf("ParseGitHubRemoteSlug(%q) = %q, want %q", raw, got, want)
		}
	}

	if !controlplane.IsHostedRepoBackend("darkmatter") || !controlplane.IsHostedRepoBackend("cloud") {
		t.Fatalf("expected both darkmatter and cloud to be treated identically as hosted backends")
	}
	if controlplane.IsHostedRepoBackend("local") || controlplane.IsHostedRepoBackend("") {
		t.Fatalf("expected local/empty backend not to be treated as hosted")
	}

	dmRepo := setupSampleGitRepo(t, "", "darkmatter")
	cloudRepo := setupSampleGitRepo(t, "", "cloud")
	localRepo := setupSampleGitRepo(t, "", "local")
	if !amnionbridge.DetectRepoBackend(dmRepo).IsCloud {
		t.Fatalf("expected backend=darkmatter to report IsCloud=true")
	}
	if !amnionbridge.DetectRepoBackend(cloudRepo).IsCloud {
		t.Fatalf("expected backend=cloud to report IsCloud=true")
	}
	if amnionbridge.DetectRepoBackend(localRepo).IsCloud {
		t.Fatalf("expected backend=local to report IsCloud=false")
	}
}

func TestCloudRoutesFailClosedInAirGapMode(t *testing.T) {
	repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
	called := false
	cc := &CloudConnector{
		ResolveDecapodBin: func() (string, error) {
			called = true
			return "/nonexistent", nil
		},
		RepoResolver: staticRepoResolver{roots: map[string]string{"default": repoDir}},
	}
	handler := NewHandler(Options{
		AirGapMode:     true,
		CloudConnector: cc,
	})

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/cloud/status", ""},
		{http.MethodPost, "/api/v1/cloud/login", "{}"},
		{http.MethodPost, "/api/v1/cloud/billing", "{}"},
		{http.MethodPost, "/api/v1/cloud/init-backend", `{"repository":"example-org/sample-repo","confirm":true}`},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Host = "127.0.0.1:8787"
		if tc.method == http.MethodPost {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", "http://127.0.0.1:8787")
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s in AirGapMode: status=%d want=403 body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "unsupported_in_air_gap") {
			t.Fatalf("%s %s in AirGapMode: expected unsupported_in_air_gap, got %s", tc.method, tc.path, rec.Body.String())
		}
	}
	if called {
		t.Fatalf("AirGapMode must never invoke decapod binary for /api/v1/cloud/*")
	}
}

func TestCloudStatusReturnsLocalBackendAndDetectedRepo(t *testing.T) {
	repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
	bin := writeFakeDecapodBin(t, `
case "$1 $2" in
  "cloud status")
    printf '%s' '{"status":"signed_out","session_present":false,"device_key_present":false}'
    ;;
  *)
    exit 1
    ;;
esac
`)
	cc := &CloudConnector{
		ResolveDecapodBin: func() (string, error) { return bin, nil },
		RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
	}
	handler := NewHandler(Options{CloudConnector: cc})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cloud/status", nil)
	req.Host = "127.0.0.1:8787"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["repo_backend"] != "local" {
		t.Fatalf("repo_backend=%v want=local", payload["repo_backend"])
	}
	if payload["repo_backend_is_cloud"] != false {
		t.Fatalf("repo_backend_is_cloud=%v want=false", payload["repo_backend_is_cloud"])
	}
	if payload["detected_repo"] != "example-org/sample-repo" {
		t.Fatalf("detected_repo=%v want=example-org/sample-repo", payload["detected_repo"])
	}
	if payload["authenticated"] != false {
		t.Fatalf("authenticated=%v want=false", payload["authenticated"])
	}
	if payload["detected_repo_enrolled"] != false {
		t.Fatalf("detected_repo_enrolled=%v want=false", payload["detected_repo_enrolled"])
	}
}

func TestCloudInitBackendEntitlementChecksAndActivation(t *testing.T) {
	postInit := func(handler http.Handler, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/init-backend", bytes.NewBufferString(body))
		req.Host = "127.0.0.1:8787"
		req.Header.Set("Origin", "http://127.0.0.1:8787")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	t.Run("refuses when signed out", func(t *testing.T) {
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
		bin := writeFakeDecapodBin(t, `
case "$1 $2" in
  "cloud status") printf '%s' '{"status":"signed_out","session_present":false}' ;;
  "init --backend") echo "MUST_NOT_RUN" >&2; exit 99 ;;
  *) exit 1 ;;
esac
`)
		handler := NewHandler(Options{CloudConnector: &CloudConnector{
			ResolveDecapodBin: func() (string, error) { return bin, nil },
			RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
		}})
		rec := postInit(handler, `{"repository":"example-org/sample-repo","confirm":true}`)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "entitlement_unverified") {
			t.Fatalf("expected 403 entitlement_unverified, got %d %s", rec.Code, rec.Body.String())
		}
		if amnionbridge.DetectRepoBackend(repoDir).IsCloud {
			t.Fatalf("config.toml was unexpectedly switched to cloud while signed out")
		}
	})

	t.Run("refuses when repo not in server-verified enrolled list or revoked", func(t *testing.T) {
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
		bin := writeFakeDecapodBin(t, `
case "$1 $2" in
  "cloud status") printf '%s' '{"status":"authenticated","session_present":true,"github_login":"octocat"}' ;;
  "cloud projects") printf '%s' '{"projects":[{"repository":"example-org/other-repo","status":"active"},{"repository":"example-org/sample-repo","status":"revoked"}]}' ;;
  "init --backend") echo "MUST_NOT_RUN" >&2; exit 99 ;;
  *) exit 1 ;;
esac
`)
		handler := NewHandler(Options{CloudConnector: &CloudConnector{
			ResolveDecapodBin: func() (string, error) { return bin, nil },
			RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
		}})
		rec := postInit(handler, `{"repository":"example-org/sample-repo","confirm":true}`)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "entitlement_unverified") {
			t.Fatalf("expected 403 entitlement_unverified, got %d %s", rec.Code, rec.Body.String())
		}
		if amnionbridge.DetectRepoBackend(repoDir).IsCloud {
			t.Fatalf("config.toml was unexpectedly switched for revoked/unenrolled repo")
		}
	})

	t.Run("refuses when requested repository mismatches local git remote", func(t *testing.T) {
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/local-repo.git", "local")
		bin := writeFakeDecapodBin(t, `
case "$1 $2" in
  "cloud status") printf '%s' '{"status":"authenticated","session_present":true}' ;;
  "cloud projects") printf '%s' '{"projects":[{"repository":"example-org/other-enrolled","status":"active"}]}' ;;
  "init --backend") echo "MUST_NOT_RUN" >&2; exit 99 ;;
  *) exit 1 ;;
esac
`)
		handler := NewHandler(Options{CloudConnector: &CloudConnector{
			ResolveDecapodBin: func() (string, error) { return bin, nil },
			RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
		}})
		rec := postInit(handler, `{"repository":"example-org/other-enrolled","confirm":true}`)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "entitlement_unverified") {
			t.Fatalf("expected 403 entitlement_unverified on remote mismatch, got %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("succeeds when server-verified entitlement matches exact owner/repo", func(t *testing.T) {
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
		bin := writeFakeDecapodBin(t, `
case "$1 $2" in
  "cloud status") printf '%s' '{"status":"authenticated","session_present":true,"github_login":"octocat"}' ;;
  "cloud projects") printf '%s' '{"projects":[{"repository":"example-org/sample-repo","status":"active","entitled":true}]}' ;;
  "init --backend")
    if [ "$3" != "darkmatter" ]; then exit 2; fi
    printf '[repo]\nbackend = "darkmatter"\nproduct_name = "sample-repo"\n' > .decapod/config.toml
    printf '{"status":"ok","backend":"darkmatter"}\n'
    ;;
  *) exit 1 ;;
esac
`)
		handler := NewHandler(Options{CloudConnector: &CloudConnector{
			ResolveDecapodBin: func() (string, error) { return bin, nil },
			RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
		}})
		rec := postInit(handler, `{"repository":"example-org/sample-repo","confirm":true}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d %s", rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if out["ok"] != true || out["backend"] != "darkmatter" || out["repository"] != "example-org/sample-repo" || out["verified_entitlement"] != true {
			t.Fatalf("unexpected init-backend response: %+v", out)
		}
		meta := amnionbridge.DetectRepoBackend(repoDir)
		if !meta.IsCloud || meta.ConfigValue != "darkmatter" {
			t.Fatalf("expected DetectRepoBackend IsCloud=true ConfigValue=darkmatter, got %+v", meta)
		}
	})
}

func TestCloudLoginAndBillingPreserveStrictURLAllowlisting(t *testing.T) {
	repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
	bin := writeFakeDecapodBin(t, `
case "$1 $2" in
  "cloud login")
    printf 'Open https://api.decapodlabs.ai/auth/github/start?nonce=abc123\n'
    ;;
  "cloud billing")
    printf '%s' '{"url":"https://evil.example/phish"}'
    ;;
  *) exit 1 ;;
esac
`)
	handler := NewHandler(Options{CloudConnector: &CloudConnector{
		ResolveDecapodBin: func() (string, error) { return bin, nil },
		RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
	}})

	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/login", strings.NewReader("{}"))
	loginReq.Host = "127.0.0.1:8787"
	loginReq.Header.Set("Origin", "http://127.0.0.1:8787")
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	handler.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", loginRec.Code, loginRec.Body.String())
	}
	var loginOut map[string]any
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginOut); err != nil {
		t.Fatal(err)
	}
	if loginOut["authorize_url"] != "https://api.decapodlabs.ai/auth/github/start?nonce=abc123" {
		t.Fatalf("unexpected authorize_url: %v", loginOut["authorize_url"])
	}

	billReq := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/billing", strings.NewReader("{}"))
	billReq.Host = "127.0.0.1:8787"
	billReq.Header.Set("Origin", "http://127.0.0.1:8787")
	billReq.Header.Set("Content-Type", "application/json")
	billRec := httptest.NewRecorder()
	handler.ServeHTTP(billRec, billReq)
	if billRec.Code != http.StatusOK {
		t.Fatalf("billing status=%d body=%s", billRec.Code, billRec.Body.String())
	}
	var billOut map[string]any
	if err := json.Unmarshal(billRec.Body.Bytes(), &billOut); err != nil {
		t.Fatal(err)
	}
	if billOut["portal_url"] != canonicalDarkmatterProCheckoutURL {
		t.Fatalf("expected evil billing URL to be sanitized to canonical Darkmatter Pro fallback, got %v", billOut["portal_url"])
	}
	if billOut["signup_url"] != canonicalDarkmatterProCheckoutURL {
		t.Fatalf("expected canonical signup_url, got %v", billOut["signup_url"])
	}
	if strings.Contains(billRec.Body.String(), "/signup/") || strings.Contains(billRec.Body.String(), "AAL2") || strings.Contains(billRec.Body.String(), "Decapod Cloud") {
		t.Fatalf("billing response retained legacy /signup/ or jargon: %s", billRec.Body.String())
	}
	if got := sanitizePortalURL("https://billing.stripe.com/p/session/test_123", canonicalDarkmatterProCheckoutURL); got != "https://billing.stripe.com/p/session/test_123" {
		t.Fatalf("expected allowlisted billing.stripe.com URL to pass, got %q", got)
	}
	if got := sanitizePortalURL("https://checkout.stripe.com/c/pay/cs_test_123", canonicalDarkmatterProCheckoutURL); got != "https://checkout.stripe.com/c/pay/cs_test_123" {
		t.Fatalf("expected allowlisted checkout.stripe.com URL to pass, got %q", got)
	}
}

func TestCloudAccountSessionBridgesStatusBillingAndInitBackend(t *testing.T) {
	var mu sync.Mutex
	entitled := true
	stepUpRequired := false
	remoteHits := 0

	var apiSrv *httptest.Server
	apiSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		remoteHits++
		switch r.URL.Path {
		case "/functions/v1/decapod-onboarding/config":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"version":         1,
				"project_origin":  apiSrv.URL,
				"publishable_key": "sb_publishable_testKEY_123",
			})
		case "/auth/v1/token":
			_, _ = io.WriteString(w, `{"access_token":"tok_bridge_secret","refresh_token":"ref_bridge_secret","expires_in":3600,"user":{"id":"u_bridge","user_metadata":{"user_name":"octocat","full_name":"The Octocat"}}}`)
		case "/functions/v1/decapod-onboarding/account-status":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if pid, _ := body["project_id"].(string); pid != "" {
				if !entitled {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"version":            1,
						"status":             "entitlement_required",
						"project_id":         pid,
						"backend_authorized": false,
					})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"version":            1,
					"status":             "active",
					"project_id":         pid,
					"organization_id":    "org_bridge_1",
					"cloud_org_id":       "example-org",
					"backend_authorized": true,
					"admin":              true,
					"role":               "contributor",
				})
				return
			}
			projects := []map[string]any{}
			if entitled {
				projects = append(projects, map[string]any{
					"project_id":         "example-org/sample-repo",
					"status":             "active",
					"backend_authorized": true,
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"version":               1,
				"status":                "registered",
				"account_id":            "u_bridge",
				"marketing_eligibility": map[bool]string{true: "paid", false: "eligible"}[entitled],
				"organizations": []map[string]any{
					{"id": "org_bridge_1", "scm_owner_slug": "example-org", "admin": true},
				},
				"projects": projects,
			})
		case "/functions/v1/decapod-onboarding/billing-manage":
			if !entitled {
				_ = json.NewEncoder(w).Encode(map[string]any{"version": 1, "status": "unconfigured"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"version":                  1,
				"status":                   "active",
				"quantity":                 3,
				"overseer_quantity":        1,
				"billing_portal_available": true,
				"reservations":             []map[string]any{{"id": "res_bridge_1", "status": "available"}},
			})
		case "/functions/v1/decapod-onboarding/billing-portal":
			if stepUpRequired {
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": "AAL2_STEP_UP_REQUIRED"}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"version":    1,
				"portal_url": "https://billing.stripe.com/p/session/acct_bridge_123",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer apiSrv.Close()

	acct := cloudaccount.New(cloudaccount.Config{
		APIOrigin:             apiSrv.URL,
		SessionPath:           filepath.Join(t.TempDir(), "cloud-account.json"),
		HTTPClient:            apiSrv.Client(),
		DisableBackgroundSync: true,
	})
	rawAuth, err := acct.StartLogin(context.Background(), 47123)
	if err != nil {
		t.Fatalf("StartLogin: %v", err)
	}
	u, _ := url.Parse(rawAuth)
	redirect, _ := url.Parse(u.Query().Get("redirect_to"))
	state := strings.SplitN(redirect.Query().Get("dm_local"), ".", 2)[1]
	if _, err := acct.Complete(context.Background(), "auth-code-123456", state); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	// Fake decapod CLI has NO `decapod cloud login` session (signed_out),
	// proving desktop cloudaccount bridges cleanly without terminal login!
	bin := writeFakeDecapodBin(t, `
case "$1 $2" in
  "cloud status") printf '%s' '{"status":"signed_out","session_present":false}' ;;
  "cloud projects") exit 1 ;;
  "cloud billing") exit 1 ;;
  "init --backend")
    if [ "$3" != "darkmatter" ]; then exit 2; fi
    printf '[repo]\nbackend = "darkmatter"\nproduct_name = "sample-repo"\n' > .decapod/config.toml
    printf '{"status":"ok","backend":"darkmatter"}\n'
    ;;
  *) exit 1 ;;
esac
`)

	t.Run("verified cloudaccount bridges status, billing portal, and init-backend", func(t *testing.T) {
		mu.Lock()
		entitled = true
		stepUpRequired = false
		mu.Unlock()
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
		h := NewHandler(Options{CloudConnector: &CloudConnector{
			ResolveDecapodBin: func() (string, error) { return bin, nil },
			RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
			Account:           acct,
		}})

		stReq := httptest.NewRequest(http.MethodGet, "/api/v1/cloud/status", nil)
		stReq.Host = "127.0.0.1:8787"
		stRec := httptest.NewRecorder()
		h.ServeHTTP(stRec, stReq)
		if stRec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", stRec.Code, stRec.Body.String())
		}
		if strings.Contains(stRec.Body.String(), "tok_bridge_secret") || strings.Contains(stRec.Body.String(), "ref_bridge_secret") {
			t.Fatalf("status leaked session credentials: %s", stRec.Body.String())
		}
		var st map[string]any
		if err := json.Unmarshal(stRec.Body.Bytes(), &st); err != nil {
			t.Fatal(err)
		}
		if st["authenticated"] != true || st["account_session"] != true || st["detected_repo_enrolled"] != true ||
			st["settlement_verified"] != true || st["prior_purchaser"] != true || st["promotional_suppressed"] != true ||
			st["signup_url"] != canonicalDarkmatterProCheckoutURL {
			t.Fatalf("unexpected bridged status: %+v", st)
		}

		billReq := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/billing", strings.NewReader("{}"))
		billReq.Host = "127.0.0.1:8787"
		billReq.Header.Set("Origin", "http://127.0.0.1:8787")
		billReq.Header.Set("Content-Type", "application/json")
		billRec := httptest.NewRecorder()
		h.ServeHTTP(billRec, billReq)
		var bill map[string]any
		if err := json.Unmarshal(billRec.Body.Bytes(), &bill); err != nil {
			t.Fatal(err)
		}
		if billRec.Code != http.StatusOK || bill["portal_url"] != "https://billing.stripe.com/p/session/acct_bridge_123" {
			t.Fatalf("expected bridged Stripe billing portal URL, got %d %+v", billRec.Code, bill)
		}

		initReq := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/init-backend", strings.NewReader(`{"repository":"example-org/sample-repo","confirm":true}`))
		initReq.Host = "127.0.0.1:8787"
		initReq.Header.Set("Origin", "http://127.0.0.1:8787")
		initReq.Header.Set("Content-Type", "application/json")
		initRec := httptest.NewRecorder()
		h.ServeHTTP(initRec, initReq)
		if initRec.Code != http.StatusOK {
			t.Fatalf("expected bridged init-backend 200 OK, got %d %s", initRec.Code, initRec.Body.String())
		}
		var initOut map[string]any
		_ = json.Unmarshal(initRec.Body.Bytes(), &initOut)
		if initOut["ok"] != true || initOut["verified_entitlement"] != true || initOut["entitlement_source"] != "account" {
			t.Fatalf("unexpected init-backend response: %+v", initOut)
		}
		if !amnionbridge.DetectRepoBackend(repoDir).IsCloud {
			t.Fatalf("expected repo backend to switch to darkmatter after verified cloudaccount activation")
		}
	})

	t.Run("unentitled signed-in cloudaccount fails closed 403", func(t *testing.T) {
		mu.Lock()
		entitled = false
		mu.Unlock()
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
		h := NewHandler(Options{CloudConnector: &CloudConnector{
			ResolveDecapodBin: func() (string, error) { return bin, nil },
			RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
			Account:           acct,
		}})

		initReq := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/init-backend", strings.NewReader(`{"repository":"example-org/sample-repo","confirm":true}`))
		initReq.Host = "127.0.0.1:8787"
		initReq.Header.Set("Origin", "http://127.0.0.1:8787")
		initReq.Header.Set("Content-Type", "application/json")
		initRec := httptest.NewRecorder()
		h.ServeHTTP(initRec, initReq)
		if initRec.Code != http.StatusForbidden || !strings.Contains(initRec.Body.String(), "entitlement_unverified") {
			t.Fatalf("expected 403 entitlement_unverified for unentitled cloudaccount, got %d %s", initRec.Code, initRec.Body.String())
		}
		if amnionbridge.DetectRepoBackend(repoDir).IsCloud {
			t.Fatalf("unentitled cloudaccount must never switch config.toml")
		}
	})

	t.Run("read-only mode blocks init-backend even with verified cloudaccount", func(t *testing.T) {
		mu.Lock()
		entitled = true
		mu.Unlock()
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
		h := NewHandler(Options{CloudConnector: &CloudConnector{
			ResolveDecapodBin: func() (string, error) { return bin, nil },
			RepoResolver:      staticRepoResolver{roots: map[string]string{"default": repoDir}},
			Account:           acct,
			ReadOnly:          true,
		}})
		initReq := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/init-backend", strings.NewReader(`{"repository":"example-org/sample-repo","confirm":true}`))
		initReq.Host = "127.0.0.1:8787"
		initReq.Header.Set("Origin", "http://127.0.0.1:8787")
		initReq.Header.Set("Content-Type", "application/json")
		initRec := httptest.NewRecorder()
		h.ServeHTTP(initRec, initReq)
		if initRec.Code != http.StatusForbidden || !strings.Contains(initRec.Body.String(), "read_only_mode") {
			t.Fatalf("expected 403 read_only_mode, got %d %s", initRec.Code, initRec.Body.String())
		}
	})

	t.Run("air-gap mode makes zero remote cloudaccount calls", func(t *testing.T) {
		mu.Lock()
		hitsBefore := remoteHits
		mu.Unlock()
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
		h := NewHandler(Options{
			AirGapMode: true,
			CloudConnector: &CloudConnector{
				RepoResolver: staticRepoResolver{roots: map[string]string{"default": repoDir}},
				Account:      acct,
			},
		})
		stReq := httptest.NewRequest(http.MethodGet, "/api/v1/cloud/status", nil)
		stReq.Host = "127.0.0.1:8787"
		stRec := httptest.NewRecorder()
		h.ServeHTTP(stRec, stReq)
		mu.Lock()
		hitsAfter := remoteHits
		mu.Unlock()
		if stRec.Code != http.StatusForbidden || hitsAfter != hitsBefore {
			t.Fatalf("air-gap expected 403 and zero network hits, got %d (hits %d -> %d)", stRec.Code, hitsBefore, hitsAfter)
		}
	})

	t.Run("billing step-up fallback uses zero-jargon two-factor wording", func(t *testing.T) {
		mu.Lock()
		entitled = true
		stepUpRequired = true
		mu.Unlock()
		repoDir := setupSampleGitRepo(t, "git@github.com:example-org/sample-repo.git", "local")
		h := NewHandler(Options{CloudConnector: &CloudConnector{
			RepoResolver: staticRepoResolver{roots: map[string]string{"default": repoDir}},
			Account:      acct,
		}})
		billReq := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/billing", strings.NewReader("{}"))
		billReq.Host = "127.0.0.1:8787"
		billReq.Header.Set("Origin", "http://127.0.0.1:8787")
		billReq.Header.Set("Content-Type", "application/json")
		billRec := httptest.NewRecorder()
		h.ServeHTTP(billRec, billReq)
		body := billRec.Body.String()
		if billRec.Code != http.StatusOK || !strings.Contains(body, "two-factor verification") || strings.Contains(body, "AAL2") || strings.Contains(body, "/signup/") {
			t.Fatalf("expected zero-jargon two-factor fallback, got %d %s", billRec.Code, body)
		}
	})
}
