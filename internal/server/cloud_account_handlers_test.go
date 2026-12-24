package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/cloudaccount"
)

func newFakeSupabaseForAccount(t *testing.T) (*httptest.Server, *string) {
	t.Helper()
	var mu sync.Mutex
	challenge := new(string)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/functions/v1/decapod-onboarding/config":
			_ = json.NewEncoder(w).Encode(map[string]any{"project_origin": srv.URL, "publishable_key": "sb_publishable_testKEY_123"})
		case r.URL.Path == "/auth/v1/token":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			sum := sha256.Sum256([]byte(body["code_verifier"]))
			if base64.RawURLEncoding.EncodeToString(sum[:]) != *challenge {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = io.WriteString(w, `{"access_token":"a","refresh_token":"r","expires_in":3600,"provider_token":"gho_x","user":{"id":"u1","user_metadata":{"user_name":"octocat","full_name":"The Octocat","avatar_url":"https://avatars.githubusercontent.com/u/583231"}}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, challenge
}

func TestLocalGitHubSignInRoundTripThroughLoopbackCallback(t *testing.T) {
	fake, challenge := newFakeSupabaseForAccount(t)
	acct := cloudaccount.New(cloudaccount.Config{
		APIOrigin:             fake.URL,
		SessionPath:           filepath.Join(t.TempDir(), "cloud-account.json"),
		HTTPClient:            fake.Client(),
		DisableBackgroundSync: true,
	})
	handler := NewHandler(Options{CloudConnector: &CloudConnector{Account: acct}})

	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/login", strings.NewReader("{}"))
	loginReq.Host = "127.0.0.1:47123"
	loginReq.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, loginReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	var login struct {
		Status       string `json:"status"`
		AuthorizeURL string `json:"authorize_url"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &login)
	authz, err := url.Parse(login.AuthorizeURL)
	if login.Status != "started" || err != nil {
		t.Fatalf("unexpected login response %s", rec.Body.String())
	}
	*challenge = authz.Query().Get("code_challenge")
	handoff, _ := url.Parse(authz.Query().Get("redirect_to"))
	dm := strings.SplitN(handoff.Query().Get("dm_local"), ".", 2)
	if dm[0] != "47123" {
		t.Fatalf("handoff must target the listener port, got %v", dm)
	}
	callback := "/api/v1/cloud/auth/callback?code=auth-code-123456&state=" + dm[1]

	// Non-navigation fetches and Origin-bearing requests are rejected.
	for _, hdr := range []map[string]string{
		{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"},
		{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "iframe"},
		{"Origin": "https://evil.example", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document"},
	} {
		req := httptest.NewRequest(http.MethodGet, callback, nil)
		req.Host = "127.0.0.1:47123"
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("callback with %v must be rejected, got %d", hdr, rec.Code)
		}
	}
	nonLoopback := httptest.NewRequest(http.MethodGet, callback, nil)
	nonLoopback.Host = "darkmatter.example:47123"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, nonLoopback)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback Host must be rejected, got %d", rec.Code)
	}

	// Cross-site top-level navigation from the hosted handoff completes sign-in.
	nav := httptest.NewRequest(http.MethodGet, callback, nil)
	nav.Host = "127.0.0.1:47123"
	nav.Header.Set("Sec-Fetch-Site", "cross-site")
	nav.Header.Set("Sec-Fetch-Mode", "navigate")
	nav.Header.Set("Sec-Fetch-Dest", "document")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, nav)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Signed in as @octocat") {
		t.Fatalf("callback: %d %s", rec.Code, rec.Body.String())
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") || strings.Contains(rec.Body.String(), "<script") {
		t.Fatalf("callback page must be script-free with a locked CSP, got %q", csp)
	}
	acct.WaitForSync()

	// Replay of the same callback fails closed.
	replay := httptest.NewRequest(http.MethodGet, callback, nil)
	replay.Host = "127.0.0.1:47123"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, replay)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "expired or was already used") {
		t.Fatalf("replayed callback must fail closed, got %d %s", rec.Code, rec.Body.String())
	}

	statusReq := httptest.NewRequest(http.MethodGet, "/api/v1/cloud/status", nil)
	statusReq.Host = "127.0.0.1:47123"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, statusReq)
	var st map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &st)
	if st["authenticated"] != true || st["account"] != "octocat" || st["account_session"] != true || st["account_avatar_url"] != "/api/v1/cloud/account/avatar" {
		t.Fatalf("status must report the GitHub session: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "gho_x") || strings.Contains(rec.Body.String(), `"a"`) {
		t.Fatalf("status must not leak credentials: %s", rec.Body.String())
	}

	// Cross-site requests to other cloud routes remain rejected.
	xs := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/account/logout", strings.NewReader("{}"))
	xs.Host = "127.0.0.1:47123"
	xs.Header.Set("Sec-Fetch-Site", "cross-site")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, xs)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site logout must be rejected, got %d", rec.Code)
	}

	out := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/account/logout", strings.NewReader("{}"))
	out.Host = "127.0.0.1:47123"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, out)
	if rec.Code != http.StatusOK || acct.Status(nav.Context()).SignedIn {
		t.Fatalf("logout: %d %s", rec.Code, rec.Body.String())
	}
}
