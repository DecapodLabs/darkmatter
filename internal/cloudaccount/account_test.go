package cloudaccount

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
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
	"time"
)

type fakeCloud struct {
	t            *testing.T
	srv          *httptest.Server
	mu           sync.Mutex
	challenge    string
	syncBodies   []map[string]any
	syncStatus   int
	refreshCalls int
	logoutCalls  int
	authHeaders  []string
}

const fakeUser = `{"id":"7b9a0e0e-0000-4000-8000-000000000001","email":"octo@example.com","user_metadata":{"user_name":"octocat","provider_id":"583231","full_name":"The Octocat","avatar_url":"https://avatars.githubusercontent.com/u/583231?v=4"},"identities":[{"provider":"github","identity_data":{"user_name":"octocat","provider_id":"583231"}}]}`

func newFakeCloud(t *testing.T) *fakeCloud {
	f := &fakeCloud{t: t, syncStatus: http.StatusOK}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeCloud) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case r.Method == http.MethodGet && r.URL.Path == onboardingPrefix+"/config":
		_ = json.NewEncoder(w).Encode(map[string]any{"version": 1, "project_origin": f.srv.URL, "publishable_key": "sb_publishable_testKEY_123"})
	case r.Method == http.MethodPost && r.URL.Path == "/auth/v1/token" && r.URL.Query().Get("grant_type") == "pkce":
		if r.Header.Get("apikey") != "sb_publishable_testKEY_123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		sum := sha256.Sum256([]byte(body["code_verifier"]))
		if body["auth_code"] != "auth-code-123456" || base64.RawURLEncoding.EncodeToString(sum[:]) != f.challenge {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error_code":"bad_code_verifier"}`)
			return
		}
		_, _ = io.WriteString(w, `{"access_token":"access-1","refresh_token":"refresh-1","expires_in":3600,"provider_token":"gho_providertoken","user":`+fakeUser+`}`)
	case r.Method == http.MethodPost && r.URL.Path == "/auth/v1/token" && r.URL.Query().Get("grant_type") == "refresh_token":
		f.refreshCalls++
		_, _ = io.WriteString(w, `{"access_token":"access-2","refresh_token":"refresh-2","expires_in":3600,"user":`+fakeUser+`}`)
	case r.Method == http.MethodPost && r.URL.Path == "/auth/v1/logout":
		f.logoutCalls++
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost && r.URL.Path == onboardingPrefix+"/darkmatter-profile-sync":
		f.authHeaders = append(f.authHeaders, r.Header.Get("Authorization"))
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.syncBodies = append(f.syncBodies, body)
		if f.syncStatus != http.StatusOK {
			w.WriteHeader(f.syncStatus)
			_, _ = io.WriteString(w, `{"error":{"code":"unsupported_operation"}}`)
			return
		}
		imported, _ := body["imported_repositories"].([]any)
		_ = json.NewEncoder(w).Encode(map[string]any{"version": 1, "status": "synced", "github_login": "octocat", "account_repository_count": 42, "imported_repository_count": len(imported), "account_repositories_refreshed": true, "synced_at": "2026-12-19T18:00:00Z"})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func newTestManager(t *testing.T, f *fakeCloud, now *time.Time) *Manager {
	t.Helper()
	return New(Config{
		APIOrigin:             f.srv.URL,
		SessionPath:           filepath.Join(t.TempDir(), "Darkmatter", "cloud-account.json"),
		ClientVersion:         "5.2.9",
		HTTPClient:            f.srv.Client(),
		Now:                   func() time.Time { return *now },
		DisableBackgroundSync: true,
		ImportedRepositories: func() []string {
			return []string{"DecapodLabs/darkmatter", "decapodlabs/DARKMATTER", "bad slug", "../etc", "-x/y", "octocat/Hello-World"}
		},
	})
}

func startAndParse(t *testing.T, m *Manager, f *fakeCloud, port int) (state string) {
	t.Helper()
	raw, err := m.StartLogin(context.Background(), port)
	if err != nil {
		t.Fatalf("StartLogin: %v", err)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Path != "/auth/v1/authorize" || !strings.HasPrefix(raw, f.srv.URL) {
		t.Fatalf("unexpected authorize url %q", raw)
	}
	q := u.Query()
	if q.Get("provider") != "github" || q.Get("scopes") != "repo" || q.Get("code_challenge_method") != "s256" || q.Get("code_challenge") == "" {
		t.Fatalf("unexpected authorize params %v", q)
	}
	f.mu.Lock()
	f.challenge = q.Get("code_challenge")
	f.mu.Unlock()
	redirect, err := url.Parse(q.Get("redirect_to"))
	if err != nil || redirect.Scheme != "https" || redirect.Host != "decapodlabs.ai" || redirect.Path != "/darkmatter/" {
		t.Fatalf("redirect_to must be the hosted Darkmatter handoff, got %q", q.Get("redirect_to"))
	}
	dm := redirect.Query().Get("dm_local")
	parts := strings.SplitN(dm, ".", 2)
	if len(parts) != 2 || parts[0] != "47123" || !stateRe.MatchString(parts[1]) {
		t.Fatalf("dm_local must be <port>.<state>, got %q", dm)
	}
	return parts[1]
}

func TestLoginCompleteSyncAndLogout(t *testing.T) {
	f := newFakeCloud(t)
	now := time.Date(2026, 12, 19, 18, 0, 0, 0, time.UTC)
	m := newTestManager(t, f, &now)

	if st := m.Status(context.Background()); st.SignedIn {
		t.Fatal("fresh manager must be signed out")
	}
	if _, err := m.StartLogin(context.Background(), 80); err == nil {
		t.Fatal("privileged/invalid ports must be rejected")
	}
	state := startAndParse(t, m, f, 47123)

	if _, err := m.Complete(context.Background(), "auth-code-123456", strings.Repeat("A", 43)); err != ErrInvalidState {
		t.Fatalf("unknown state must be rejected, got %v", err)
	}
	prof, err := m.Complete(context.Background(), "auth-code-123456", state)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if prof.GitHubLogin != "octocat" || prof.Name != "The Octocat" || prof.GitHubID != "583231" || prof.UserID == "" {
		t.Fatalf("unexpected profile %+v", prof)
	}
	if _, err := m.Complete(context.Background(), "auth-code-123456", state); err != ErrInvalidState {
		t.Fatalf("state must be single-use, got %v", err)
	}

	info, err := os.Stat(m.sessionPath())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("session custody must be mode 0600: %v %v", info, err)
	}
	dirInfo, _ := os.Stat(filepath.Dir(m.sessionPath()))
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("custody directory must be 0700, got %v", dirInfo.Mode().Perm())
	}

	st := m.Status(context.Background())
	if !st.SignedIn || st.Profile.GitHubLogin != "octocat" || st.Sync.Status != "never" {
		t.Fatalf("unexpected status %+v", st)
	}
	statusJSON, _ := json.Marshal(st)
	for _, secret := range []string{"access-1", "refresh-1", "gho_providertoken"} {
		if strings.Contains(string(statusJSON), secret) {
			t.Fatalf("status must never expose credentials: %s", statusJSON)
		}
	}

	sync, err := m.Sync(context.Background())
	if err != nil || sync.Status != "synced" || sync.AccountRepositoryCount != 42 || sync.ImportedRepositoryCount != 2 || !sync.AccountRepositoriesRefreshed {
		t.Fatalf("unexpected sync %+v err=%v", sync, err)
	}
	body := f.syncBodies[0]
	if body["version"].(float64) != 1 || body["surface"] != "local_desktop" || body["client_version"] != "5.2.9" || body["github_token"] != "gho_providertoken" {
		t.Fatalf("sync body violates contract: %v", body)
	}
	imported := body["imported_repositories"].([]any)
	if len(imported) != 2 || imported[0] != "DecapodLabs/darkmatter" || imported[1] != "octocat/Hello-World" {
		t.Fatalf("imported repositories must be validated, deduplicated and sorted: %v", imported)
	}
	if f.authHeaders[0] != "Bearer access-1" {
		t.Fatalf("sync must authenticate with the user session, got %q", f.authHeaders[0])
	}
	for k := range body {
		switch k {
		case "version", "surface", "client_version", "github_token", "imported_repositories":
		default:
			t.Fatalf("unexpected sync key %q", k)
		}
	}

	// Expired access token triggers a refresh before syncing.
	now = now.Add(2 * time.Hour)
	if _, err := m.Sync(context.Background()); err != nil {
		t.Fatalf("sync after expiry: %v", err)
	}
	if f.refreshCalls != 1 || f.authHeaders[1] != "Bearer access-2" {
		t.Fatalf("expected refresh then sync with new token, refresh=%d auth=%v", f.refreshCalls, f.authHeaders)
	}
	if f.syncBodies[1]["github_token"] != "gho_providertoken" {
		t.Fatal("provider token must survive a session refresh")
	}

	if err := m.Logout(context.Background()); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := os.Stat(m.sessionPath()); !os.IsNotExist(err) {
		t.Fatal("logout must delete local custody")
	}
	if f.logoutCalls != 1 {
		t.Fatal("logout must revoke the remote session best-effort")
	}
	if m.Status(context.Background()).SignedIn {
		t.Fatal("status must be signed out after logout")
	}
}

func TestSyncPendingServiceWhenEdgeActionUnavailable(t *testing.T) {
	f := newFakeCloud(t)
	f.syncStatus = http.StatusNotFound
	now := time.Date(2026, 12, 19, 18, 0, 0, 0, time.UTC)
	m := newTestManager(t, f, &now)
	state := startAndParse(t, m, f, 47123)
	if _, err := m.Complete(context.Background(), "auth-code-123456", state); err != nil {
		t.Fatal(err)
	}
	st, err := m.Sync(context.Background())
	if err == nil || st.Status != "pending_service" || st.ImportedRepositoryCount != 2 {
		t.Fatalf("expected honest pending_service, got %+v err=%v", st, err)
	}
	if m.syncDue(mustLoad(t, m)) {
		t.Fatal("pending sync must not retry before the retry interval")
	}
	now = now.Add(11 * time.Minute)
	if !m.syncDue(mustLoad(t, m)) {
		t.Fatal("pending sync must retry after the retry interval")
	}
}

func TestExpiredAndMalformedCallbacksFailClosed(t *testing.T) {
	f := newFakeCloud(t)
	now := time.Date(2026, 12, 19, 18, 0, 0, 0, time.UTC)
	m := newTestManager(t, f, &now)
	state := startAndParse(t, m, f, 47123)
	if _, err := m.Complete(context.Background(), "bad code<>", state); err != ErrInvalidCode {
		t.Fatalf("malformed code must fail closed, got %v", err)
	}
	if _, err := m.Complete(context.Background(), "auth-code-123456", state); err != ErrInvalidState {
		t.Fatal("a failed attempt must still consume the state")
	}
	state2 := startAndParse(t, m, f, 47123)
	now = now.Add(11 * time.Minute)
	if _, err := m.Complete(context.Background(), "auth-code-123456", state2); err != ErrInvalidState {
		t.Fatalf("expired state must be rejected, got %v", err)
	}
	if _, err := m.Complete(context.Background(), "auth-code-123456", "short"); err != ErrInvalidState {
		t.Fatal("malformed state must be rejected")
	}
}

func TestConfigMustMatchAPIOrigin(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"project_origin": "https://evil.example", "publishable_key": "sb_publishable_testKEY_123"})
	}))
	defer bad.Close()
	m := New(Config{APIOrigin: bad.URL, SessionPath: filepath.Join(t.TempDir(), "s.json"), HTTPClient: bad.Client()})
	if _, err := m.StartLogin(context.Background(), 47123); err != ErrServiceConfig {
		t.Fatalf("mismatched discovery must fail closed, got %v", err)
	}
}

func mustLoad(t *testing.T, m *Manager) *storedSession {
	t.Helper()
	s, err := m.load()
	if err != nil || s == nil {
		t.Fatalf("load: %v", err)
	}
	return s
}
