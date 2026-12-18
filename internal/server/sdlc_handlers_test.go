package server

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
)

func TestZeroSecretGateBlocksCanariesPatternsDSNsAndHeaders(t *testing.T) {
	canary := "MY_SUPER_SECRET_CUSTOM_CANARY_9876"
	gate := NewZeroSecretGate([]string{canary})

	synthGHP := "ghp" + "_" + strings.Repeat("a", 36)
	synthAWS := "AKIA" + "IOSFODNN7EXAMPLE"
	synthPEM := "-----BEGIN " + "RSA PRIVATE KEY-----"
	synthDSN := "postgres://" + "admin:" + "testpass123" + "@db.internal:5432/prod"
	synthJWT := "eyJ" + "hbGciOiJIUzI1NiJ9." + "eyJzdWIiOiJ1c2VyMTIzIn0." + "SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"
	synthCanary := "DARKMATTER_SECRET" + "_CANARY_TEST_01"

	leaks := []struct {
		name string
		body string
		hdr  string
		hval string
	}{
		{"custom_canary", `{"summary":"oops ` + canary + ` leaked"}`, "", ""},
		{"darkmatter_canary", `{"summary":"` + synthCanary + `"}`, "", ""},
		{"github_pat", `{"summary":"token=` + synthGHP + `"}`, "", ""},
		{"aws_key", `{"summary":"` + synthAWS + `"}`, "", ""},
		{"pem_private_key", `{"summary":"` + synthPEM + `"}`, "", ""},
		{"postgres_dsn", `{"summary":"` + synthDSN + `"}`, "", ""},
		{"jwt_token", `{"summary":"` + synthJWT + `"}`, "", ""},
		{"forbidden_json_field", `{"api_key":"plain-value-here"}`, "", ""},
		{"set_cookie_header", `{"ok":true}`, "Set-Cookie", "sid=12345"},
		{"secret_in_header", `{"ok":true}`, "X-Debug", "Bearer " + strings.Repeat("x", 32)},
	}

	for _, tc := range leaks {
		t.Run(tc.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/sdlc/v1/observation", nil)
			gate.ServeGated(rr, req, func(w http.ResponseWriter, _ *http.Request) {
				if tc.hdr != "" {
					w.Header().Set(tc.hdr, tc.hval)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(tc.body))
			})
			if rr.Code != http.StatusInternalServerError {
				t.Fatalf("%s: expected 500 secret_guard_blocked, got %d (%s)", tc.name, rr.Code, rr.Body.String())
			}
			if got := rr.Header().Get("Cache-Control"); got != "no-store" {
				t.Fatalf("%s: Cache-Control=%q, want no-store", tc.name, got)
			}
			var payload map[string]any
			if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
				t.Fatalf("%s: decode blocked response: %v", tc.name, err)
			}
			if payload["error"] != SecretGuardBlockedCode {
				t.Fatalf("%s: error=%v, want %q", tc.name, payload["error"], SecretGuardBlockedCode)
			}

			if strings.Contains(rr.Body.String(), canary) ||
				strings.Contains(rr.Body.String(), synthGHP) ||
				strings.Contains(rr.Body.String(), synthAWS) ||
				strings.Contains(rr.Body.String(), "testpass123") {
				t.Fatalf("%s: blocked response echoed secret bytes!", tc.name)
			}
		})
	}

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/sdlc/v1/status", nil)
	gate.ServeGated(rr, req, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"read_only": true, "grants_readiness": false, "auth_status": "authenticated_sso"})
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("clean metadata blocked unexpectedly: %d %s", rr.Code, rr.Body.String())
	}
	if rr.Header().Get("Cache-Control") != "no-store" || rr.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("missing zero-secret headers: %v", rr.Header())
	}
}

func TestSDLCHandlersAuthMethodsRemoteViewScopingAndRefresh(t *testing.T) {
	repoA := createMinimalTestGitRepo(t, "repo-a")
	repoB := createMinimalTestGitRepo(t, "repo-b")

	provider := &MultiSQLiteProvider{
		Repos: []sqliteadapter.DiscoveredRepo{
			{ID: "repo-a", Name: "repo-a", RepoRoot: repoA, Reader: sqliteadapter.New(repoA)},
			{ID: "repo-b", Name: "repo-b", RepoRoot: repoB, Reader: sqliteadapter.New(repoB)},
		},
		DefaultRepo: "repo-a",
	}

	const validAmnionTok = "amnion-loopback-session-token-test-123456"
	sdlcHost := sdlc.NewHost(sdlc.HostOptions{
		ExplicitConfig:   &sdlc.HostConfig{},
		DisableDiskCache: true,
	})
	vBridge := vaultbridge.New(vaultbridge.Config{Enabled: false})

	localHandler := NewHandler(Options{
		Provider:    provider,
		SDLCHost:    sdlcHost,
		VaultBridge: vBridge,
		VerifyAmnionToken: func(presented string) bool {
			return subtle.ConstantTimeCompare([]byte(presented), []byte(validAmnionTok)) == 1
		},
	})

	for _, path := range []string{
		"/api/sdlc/v1/status?repo=repo-a",
		"/api/sdlc/v1/observation?repo=repo-a",
		"/api/sdlc/v1/component?repo=repo-a&component=terraform/prod",
		"/api/v1/infra/summary?repo=repo-a",
		"/api/v1/infra/cbom?repo=repo-a",
		"/api/v1/secrets/status",
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			req := httptest.NewRequest(method, "http://127.0.0.1:3000"+path, nil)
			rr := httptest.NewRecorder()
			localHandler.ServeHTTP(rr, req)
			if rr.Code != http.StatusOK {
				t.Fatalf("%s %s: status=%d body=%s", method, path, rr.Code, rr.Body.String())
			}
			if rr.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("%s %s: missing Cache-Control: no-store", method, path)
			}
			if rr.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
				t.Fatalf("%s %s: missing X-Darkmatter-Secret-Gate: enforced", method, path)
			}
		}

		postReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000"+path, nil)
		postRR := httptest.NewRecorder()
		localHandler.ServeHTTP(postRR, postReq)
		if postRR.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST %s: expected 405, got %d", path, postRR.Code)
		}
	}

	for _, ctrlPath := range []string{"/api/sdlc/v1/refresh?repo=repo-a", "/api/sdlc/v1/test?repo=repo-a&extension=builtin.local_iac"} {

		req1 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000"+ctrlPath, nil)
		rr1 := httptest.NewRecorder()
		localHandler.ServeHTTP(rr1, req1)
		if rr1.Code != http.StatusUnauthorized {
			t.Fatalf("POST %s without token: got %d, want 401", ctrlPath, rr1.Code)
		}

		req2 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000"+ctrlPath, nil)
		req2.Header.Set("Origin", "https://evil.example.com")
		req2.Header.Set(amnionbridge.SessionTokenHeader, validAmnionTok)
		rr2 := httptest.NewRecorder()
		localHandler.ServeHTTP(rr2, req2)
		if rr2.Code != http.StatusForbidden {
			t.Fatalf("POST %s evil origin: got %d, want 403", ctrlPath, rr2.Code)
		}

		req3 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000"+ctrlPath, nil)
		req3.Header.Set(amnionbridge.SessionTokenHeader, validAmnionTok)
		rr3 := httptest.NewRecorder()
		localHandler.ServeHTTP(rr3, req3)
		if rr3.Code != http.StatusOK {
			t.Fatalf("POST %s authorized: got %d (%s), want 200", ctrlPath, rr3.Code, rr3.Body.String())
		}
	}

	const remoteToken = "remote-view-token-scoped-repo-a-only-998877"
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-alpha",
		AllowedHosts:  []string{"dm.example.com"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-a",
				Token:        remoteToken,
				Principal:    "viewer@alpha",
				OrgID:        "org-alpha",
				AllowedRepos: []string{"repo-a"},
				ExpiresAt:    time.Now().Add(time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	remoteHandler := NewHandler(Options{
		Provider:    provider,
		SDLCHost:    sdlcHost,
		VaultBridge: vBridge,
		RemoteView:  rvAuth,
	})

	rvOK := httptest.NewRequest(http.MethodGet, "https://dm.example.com/api/sdlc/v1/observation?repo=repo-a", nil)
	rvOK.Header.Set("Authorization", "Bearer "+remoteToken)
	rvOKRR := httptest.NewRecorder()
	remoteHandler.ServeHTTP(rvOKRR, rvOK)
	if rvOKRR.Code != http.StatusOK {
		t.Fatalf("remote view repo-a observation failed: %d %s", rvOKRR.Code, rvOKRR.Body.String())
	}

	rvDeny := httptest.NewRequest(http.MethodGet, "https://dm.example.com/api/sdlc/v1/observation?repo=repo-b", nil)
	rvDeny.Header.Set("Authorization", "Bearer "+remoteToken)
	rvDenyRR := httptest.NewRecorder()
	remoteHandler.ServeHTTP(rvDenyRR, rvDeny)
	if rvDenyRR.Code != http.StatusForbidden {
		t.Fatalf("remote view repo-b expected 403, got %d (%s)", rvDenyRR.Code, rvDenyRR.Body.String())
	}

	rvSec := httptest.NewRequest(http.MethodGet, "https://dm.example.com/api/v1/secrets/status", nil)
	rvSec.Header.Set("Authorization", "Bearer "+remoteToken)
	rvSecRR := httptest.NewRecorder()
	remoteHandler.ServeHTTP(rvSecRR, rvSec)
	if rvSecRR.Code != http.StatusForbidden {
		t.Fatalf("remote view /api/v1/secrets/status expected 403, got %d", rvSecRR.Code)
	}

	rvRef := httptest.NewRequest(http.MethodPost, "https://dm.example.com/api/sdlc/v1/refresh?repo=repo-a", nil)
	rvRef.Header.Set("Authorization", "Bearer "+remoteToken)
	rvRefRR := httptest.NewRecorder()
	remoteHandler.ServeHTTP(rvRefRR, rvRef)
	if rvRefRR.Code != http.StatusMethodNotAllowed && rvRefRR.Code != http.StatusForbidden {
		t.Fatalf("remote view POST /refresh expected 405/403, got %d", rvRefRR.Code)
	}

	canaryRepo := createMinimalTestGitRepo(t, "repo-canary")
	canaryProvider := &MultiSQLiteProvider{
		Repos:       []sqliteadapter.DiscoveredRepo{{ID: "repo-canary", Name: "repo-canary", RepoRoot: canaryRepo, Reader: sqliteadapter.New(canaryRepo)}},
		DefaultRepo: "repo-canary",
	}
	canaryHandler := NewHandler(Options{
		Provider:           canaryProvider,
		SDLCHost:           sdlcHost,
		VaultBridge:        vBridge,
		SecretGateCanaries: []string{"terraform/prod"},
	})
	cReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/sdlc/v1/observation?repo=repo-canary", nil)
	cRR := httptest.NewRecorder()
	canaryHandler.ServeHTTP(cRR, cReq)
	if cRR.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 secret_guard_blocked on canary match in live observation, got %d (%s)", cRR.Code, cRR.Body.String())
	}
	if !strings.Contains(cRR.Body.String(), SecretGuardBlockedCode) || cRR.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected canary block payload/headers: %d %s %v", cRR.Code, cRR.Body.String(), cRR.Header())
	}
}

func createMinimalTestGitRepo(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(filepath.Join(dir, "terraform", "prod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "terraform", "prod", "main.tf"), []byte(`resource "aws_s3_bucket" "b" {}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "internal", "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "internal", "app", "crypto.go"), []byte("package app\nimport \"crypto/sha256\"\nfunc H() { _ = sha256.New() }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		full := append([]string{"-C", dir, "-c", "commit.gpgSign=false", "-c", "tag.gpgSign=false"}, args...)
		cmd := exec.Command("git", full...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Darkmatter Test",
			"GIT_AUTHOR_EMAIL=test@example.invalid",
			"GIT_COMMITTER_NAME=Darkmatter Test",
			"GIT_COMMITTER_EMAIL=test@example.invalid",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
	}
	run("init", "-b", "main")
	run("add", ".")
	run("commit", "-m", "init "+name)
	return dir
}
