package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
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
	if billOut["portal_url"] != "https://decapodlabs.ai/signup/" {
		t.Fatalf("expected evil billing URL to be sanitized to fallback, got %v", billOut["portal_url"])
	}
	if got := sanitizePortalURL("https://billing.stripe.com/p/session/test_123", "https://decapodlabs.ai/signup/"); got != "https://billing.stripe.com/p/session/test_123" {
		t.Fatalf("expected allowlisted billing.stripe.com URL to pass, got %q", got)
	}
	if got := sanitizePortalURL("https://checkout.stripe.com/c/pay/cs_test_123", "https://decapodlabs.ai/signup/"); got != "https://checkout.stripe.com/c/pay/cs_test_123" {
		t.Fatalf("expected allowlisted checkout.stripe.com URL to pass, got %q", got)
	}
}
