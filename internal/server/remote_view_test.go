package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

type fakeMultiRepoProvider struct {
	mu          sync.RWMutex
	defaultRepo string
	repos       map[string]snapshot.Snapshot
	watermarks  map[string]string
}

func (p *fakeMultiRepoProvider) Mode() string { return "local_sqlite" }

func (p *fakeMultiRepoProvider) Watermark(ctx context.Context) string {
	wm, ok := p.RepositoryWatermark(ctx, "")
	if !ok {
		return "disconnected"
	}
	return wm
}

func (p *fakeMultiRepoProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	snap, found, err := p.ReadRepositorySnapshot(ctx, "")
	if !found {
		return snapshot.DisconnectedSnapshot("fake", "not found"), err
	}
	return snap, err
}

func (p *fakeMultiRepoProvider) ListRepositories(ctx context.Context) ([]snapshot.RepositorySummary, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]snapshot.RepositorySummary, 0, len(p.repos))
	for id, snap := range p.repos {
		out = append(out, snapshot.RepositorySummary{
			ID:        id,
			Name:      snap.Source.Repository,
			Label:     snap.Source.Repository,
			Mode:      "local_sqlite",
			Freshness: "live",
			Watermark: p.watermarks[id],
			TasksOpen: len(snap.Tasks),
		})
	}
	return out, nil
}

func (p *fakeMultiRepoProvider) ReadRepositorySnapshot(ctx context.Context, repoID string) (snapshot.Snapshot, bool, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		target = p.defaultRepo
	}
	snap, ok := p.repos[target]
	return snap, ok, nil
}

func (p *fakeMultiRepoProvider) RepositoryWatermark(ctx context.Context, repoID string) (string, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		target = p.defaultRepo
	}
	wm, ok := p.watermarks[target]
	if !ok {
		return "", false
	}
	return target + ":" + wm, true
}

func newTestMultiRepoProvider() *fakeMultiRepoProvider {
	makeSnap := func(repoID, title string) snapshot.Snapshot {
		s := snapshot.Snapshot{
			SchemaVersion: snapshot.SchemaVersion,
			GeneratedAt:   "2026-12-11T00:00:00Z",
			Source: snapshot.Source{
				Mode:       "local_sqlite",
				Repository: repoID,
				Freshness:  "live",
				Watermark:  "wm-" + repoID,
				ReadOnly:   true,
			},
			Tasks: []snapshot.Task{
				{ID: "task-" + repoID, Title: title, Status: "open"},
			},
		}
		s.EnsureNonNilSlices()
		s.RecomputeSummary(1)
		return s
	}
	return &fakeMultiRepoProvider{
		defaultRepo: "repo-beta",
		repos: map[string]snapshot.Snapshot{
			"repo-alpha": makeSnap("repo-alpha", "Alpha secret architectural task"),
			"repo-beta":  makeSnap("repo-beta", "Beta confidential task"),
			"repo-gamma": makeSnap("repo-gamma", "Gamma cross-org task"),
		},
		watermarks: map[string]string{
			"repo-alpha": "1",
			"repo-beta":  "2",
			"repo-gamma": "3",
		},
	}
}

func remoteReq(method, host, path, bearer string) *http.Request {
	req := httptest.NewRequest(method, "https://"+host+path, nil)
	req.Host = host
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	return req
}

func assertNoStoreAndVary(t *testing.T, rec *httptest.ResponseRecorder, label string) {
	t.Helper()
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("%s: Cache-Control = %q, want %q", label, cc, "no-store")
	}
	if vary := rec.Header().Get("Vary"); vary != "Authorization" {
		t.Fatalf("%s: Vary = %q, want %q", label, vary, "Authorization")
	}
}

func TestRemoteViewDefaultLocalModeRemainsLoginFreeAndOffline(t *testing.T) {
	provider := newTestMultiRepoProvider()
	disabledAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       false,
	})
	if err != nil {
		t.Fatalf("disabled remote view authorizer failed: %v", err)
	}

	for _, tc := range []struct {
		name string
		rv   *RemoteViewAuthorizer
	}{
		{name: "nil RemoteView (default)", rv: nil},
		{name: "explicitly disabled RemoteView", rv: disabledAuth},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(Options{
				Provider:   provider,
				RemoteView: tc.rv,
			})

			for _, path := range []string{"/api/v1/health", "/api/v1/repositories", "/api/v1/horizon", "/api/v1/snapshot?repo=repo-alpha", "/", "/darkmatter-ui.js"} {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, localRequest(http.MethodGet, path, nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("local GET %s = %d, want 200 (body=%s)", path, rec.Code, rec.Body.String())
				}
				if rec.Header().Get("WWW-Authenticate") != "" {
					t.Fatalf("local GET %s must not emit WWW-Authenticate header", path)
				}
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/remote-view/status", nil))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("local GET /api/v1/remote-view/status = %d, want 404", rec.Code)
			}

			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/health", nil))
			if strings.Contains(rec.Body.String(), "remote_view_enabled") {
				t.Fatalf("default local health must not enable remote view: %s", rec.Body.String())
			}
		})
	}
}

func TestRemoteViewConfigFailClosedValidation(t *testing.T) {
	future := time.Now().UTC().Add(1 * time.Hour)
	validRaw := "dm_rv_super_secret_token_0123456789"
	validHash := HashRemoteViewToken(validRaw)

	badConfigs := []struct {
		name string
		cfg  RemoteViewConfig
	}{
		{
			name: "unsupported schema version",
			cfg:  RemoteViewConfig{SchemaVersion: "darkmatter.remote_view.v99", Enabled: true},
		},
		{
			name: "enabled with zero tokens",
			cfg:  RemoteViewConfig{SchemaVersion: RemoteViewSchemaVersion, Enabled: true},
		},
		{
			name: "missing expires_at",
			cfg: RemoteViewConfig{
				SchemaVersion: RemoteViewSchemaVersion,
				Enabled:       true,
				Tokens: []RemoteViewTokenSpec{{
					TokenID: "tok-1", TokenSHA256: validHash, Principal: "alice@acme.io", OrgID: "org-acme", AllowedRepos: []string{"repo-alpha"},
				}},
			},
		},
		{
			name: "empty allowed_repos",
			cfg: RemoteViewConfig{
				SchemaVersion: RemoteViewSchemaVersion,
				Enabled:       true,
				Tokens: []RemoteViewTokenSpec{{
					TokenID: "tok-1", TokenSHA256: validHash, Principal: "alice@acme.io", OrgID: "org-acme", AllowedRepos: nil, ExpiresAt: future,
				}},
			},
		},
		{
			name: "wildcard allowed_repos rejected",
			cfg: RemoteViewConfig{
				SchemaVersion: RemoteViewSchemaVersion,
				Enabled:       true,
				Tokens: []RemoteViewTokenSpec{{
					TokenID: "tok-1", TokenSHA256: validHash, Principal: "alice@acme.io", OrgID: "org-acme", AllowedRepos: []string{"*"}, ExpiresAt: future,
				}},
			},
		},
		{
			name: "short raw token rejected",
			cfg: RemoteViewConfig{
				SchemaVersion: RemoteViewSchemaVersion,
				Enabled:       true,
				Tokens: []RemoteViewTokenSpec{{
					TokenID: "tok-1", Token: "short", Principal: "alice@acme.io", OrgID: "org-acme", AllowedRepos: []string{"repo-alpha"}, ExpiresAt: future,
				}},
			},
		},
		{
			name: "mismatched raw token and sha256",
			cfg: RemoteViewConfig{
				SchemaVersion: RemoteViewSchemaVersion,
				Enabled:       true,
				Tokens: []RemoteViewTokenSpec{{
					TokenID: "tok-1", Token: validRaw, TokenSHA256: strings.Repeat("a", 64), Principal: "alice@acme.io", OrgID: "org-acme", AllowedRepos: []string{"repo-alpha"}, ExpiresAt: future,
				}},
			},
		},
		{
			name: "token org_id mismatch with server org_id",
			cfg: RemoteViewConfig{
				SchemaVersion: RemoteViewSchemaVersion,
				Enabled:       true,
				OrgID:         "org-acme",
				Tokens: []RemoteViewTokenSpec{{
					TokenID: "tok-1", TokenSHA256: validHash, Principal: "bob@other.io", OrgID: "org-other", AllowedRepos: []string{"repo-alpha"}, ExpiresAt: future,
				}},
			},
		},
		{
			name: "duplicate token digest",
			cfg: RemoteViewConfig{
				SchemaVersion: RemoteViewSchemaVersion,
				Enabled:       true,
				Tokens: []RemoteViewTokenSpec{
					{TokenID: "tok-1", Token: validRaw, Principal: "a@acme.io", OrgID: "org-acme", AllowedRepos: []string{"repo-alpha"}, ExpiresAt: future},
					{TokenID: "tok-2", TokenSHA256: validHash, Principal: "b@acme.io", OrgID: "org-acme", AllowedRepos: []string{"repo-beta"}, ExpiresAt: future},
				},
			},
		},
	}

	for _, tc := range badConfigs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewRemoteViewAuthorizer(tc.cfg); err == nil {
				t.Fatalf("expected error for invalid config %q, got nil", tc.name)
			}
		})
	}

	tmp := t.TempDir()
	goodPath := filepath.Join(tmp, "remote-view.json")
	goodPayload, _ := json.Marshal(map[string]any{
		"schema_version": RemoteViewSchemaVersion,
		"enabled":        true,
		"org_id":         "org-acme",
		"tokens": []map[string]any{{
			"token_id":      "tok-prehashed",
			"token_sha256":  validHash,
			"principal":     "alice@acme.io",
			"org_id":        "org-acme",
			"allowed_repos": []string{"repo-alpha"},
			"expires_at":    future.Format(time.RFC3339),
		}},
	})
	if err := os.WriteFile(goodPath, goodPayload, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadRemoteViewConfigFile(goodPath)
	if err != nil {
		t.Fatalf("LoadRemoteViewConfigFile valid failed: %v", err)
	}
	if _, err := NewRemoteViewAuthorizer(loaded); err != nil {
		t.Fatalf("NewRemoteViewAuthorizer from loaded config failed: %v", err)
	}

	unknownFieldPath := filepath.Join(tmp, "bad.json")
	if err := os.WriteFile(unknownFieldPath, []byte(`{"schema_version":"darkmatter.remote_view.v1","enabled":true,"unexpected":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRemoteViewConfigFile(unknownFieldPath); err == nil {
		t.Fatal("expected LoadRemoteViewConfigFile to reject unknown JSON fields")
	}
}

func TestRemoteViewFailClosedAuthTenantIsolationReadOnlyRevocationAndAudit(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	var clockMu sync.RWMutex
	clock := func() time.Time {
		clockMu.RLock()
		defer clockMu.RUnlock()
		return now
	}
	advanceClock := func(d time.Duration) {
		clockMu.Lock()
		now = now.Add(d)
		clockMu.Unlock()
	}

	tokenAlpha := "dm_rv_alpha_secret_canary_9988776655"
	tokenExpired := "dm_rv_expired_secret_canary_44332211"
	tokenPreRevoked := "dm_rv_revoked_secret_canary_11223344"
	tokenBetaOrgB := "dm_rv_orgb_secret_canary_5566778899"

	auditFile := filepath.Join(t.TempDir(), "remote_view_audit.jsonl")

	auth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		AllowedHosts:  []string{"viewer.acme.internal"},
		AuditLogPath:  auditFile,
		Now:           clock,
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-alpha",
				TokenSHA256:  HashRemoteViewToken(tokenAlpha),
				Principal:    "alice@acme.io",
				OrgID:        "org-alpha",
				AllowedRepos: []string{"repo-alpha"},
				ExpiresAt:    now.Add(1 * time.Hour),
			},
			{
				TokenID:      "tok-expired",
				Token:        tokenExpired,
				Principal:    "expired@acme.io",
				OrgID:        "org-alpha",
				AllowedRepos: []string{"repo-alpha"},
				ExpiresAt:    now.Add(-1 * time.Minute),
			},
			{
				TokenID:      "tok-pre-revoked",
				Token:        tokenPreRevoked,
				Principal:    "revoked@acme.io",
				OrgID:        "org-alpha",
				AllowedRepos: []string{"repo-alpha"},
				ExpiresAt:    now.Add(2 * time.Hour),
				Revoked:      true,
			},
			{
				TokenID:      "tok-orgb",
				TokenSHA256:  HashRemoteViewToken(tokenBetaOrgB),
				Principal:    "carol@beta.io",
				OrgID:        "org-beta",
				AllowedRepos: []string{"repo-gamma"},
				ExpiresAt:    now.Add(2 * time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatalf("NewRemoteViewAuthorizer failed: %v", err)
	}

	amnionHits := atomic.Int32{}
	h := NewHandler(Options{
		Provider: newTestMultiRepoProvider(),
		AmnionHandler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			amnionHits.Add(1)
			w.WriteHeader(http.StatusOK)
		}),
		CloudConnector:  &CloudConnector{},
		RemoteView:      auth,
		SSEPollInterval: 20 * time.Millisecond,
	})

	const allowedHost = "viewer.acme.internal"

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, "evil.example.com", "/api/v1/snapshot?repo=repo-alpha", tokenAlpha))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("disallowed host = %d, want 403", rec.Code)
	}
	assertNoStoreAndVary(t, rec, "disallowed host")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-alpha", ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token = %d, want 401", rec.Code)
	}
	if rec.Header().Get("WWW-Authenticate") == "" {
		t.Fatal("missing token must return WWW-Authenticate challenge")
	}
	assertNoStoreAndVary(t, rec, "missing token")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-alpha&token="+tokenAlpha, ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("query token = %d, want 401", rec.Code)
	}
	assertNoStoreAndVary(t, rec, "query token")

	for _, tc := range []struct {
		name      string
		authHdr   string
		wantError string
	}{
		{name: "unknown bearer", authHdr: "Bearer dm_rv_unknown_00000000000000000", wantError: "invalid_token"},
		{name: "basic auth rejected", authHdr: "Basic dXNlcjpwYXNz", wantError: "invalid_token"},
		{name: "expired token", authHdr: "Bearer " + tokenExpired, wantError: "token_expired"},
		{name: "pre-revoked token", authHdr: "Bearer " + tokenPreRevoked, wantError: "token_revoked"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "https://"+allowedHost+"/api/v1/snapshot?repo=repo-alpha", nil)
			req.Host = allowedHost
			req.Header.Set("Authorization", tc.authHdr)
			rRec := httptest.NewRecorder()
			h.ServeHTTP(rRec, req)
			if rRec.Code != http.StatusUnauthorized {
				t.Fatalf("%s = %d, want 401 (body=%s)", tc.name, rRec.Code, rRec.Body.String())
			}
			if !strings.Contains(rRec.Body.String(), tc.wantError) {
				t.Fatalf("%s body = %s, want error %q", tc.name, rRec.Body.String(), tc.wantError)
			}
			assertNoStoreAndVary(t, rRec, tc.name)
		})
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-alpha", tokenAlpha))
	if rec.Code != http.StatusOK {
		t.Fatalf("authorized snapshot = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	assertNoStoreAndVary(t, rec, "authorized snapshot")
	if !strings.Contains(rec.Body.String(), "Alpha secret architectural task") {
		t.Fatalf("expected repo-alpha task in snapshot, got: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "Beta confidential") || strings.Contains(rec.Body.String(), "Gamma cross-org") {
		t.Fatalf("cross-repo data leaked into repo-alpha snapshot: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/darkmatter-ui.js", tokenAlpha))
	if rec.Code != http.StatusOK {
		t.Fatalf("authorized static asset = %d, want 200", rec.Code)
	}
	assertNoStoreAndVary(t, rec, "authorized static asset")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/health", tokenAlpha))
	if rec.Code != http.StatusOK {
		t.Fatalf("remote health = %d, want 200", rec.Code)
	}
	assertNoStoreAndVary(t, rec, "remote health")
	var healthBody map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &healthBody); err != nil {
		t.Fatal(err)
	}
	if healthBody["read_only"] != true || healthBody["amnion_enabled"] != false || healthBody["cloud_connect_enabled"] != false || healthBody["remote_view_enabled"] != true {
		t.Fatalf("unexpected remote health payload: %+v", healthBody)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/remote-view/status", tokenAlpha))
	if rec.Code != http.StatusOK {
		t.Fatalf("remote status = %d, want 200", rec.Code)
	}
	assertNoStoreAndVary(t, rec, "remote status")
	if strings.Contains(rec.Body.String(), tokenAlpha) || strings.Contains(rec.Body.String(), HashRemoteViewToken(tokenAlpha)) {
		t.Fatalf("remote status must never expose raw token or token digest: %s", rec.Body.String())
	}

	for _, path := range []string{
		"/api/v1/snapshot?repo=repo-beta",
		"/api/v1/snapshot?repo=repo-gamma",
		"/api/v1/events?repo=repo-beta",
		"/api/manifold?repo=repo-beta",
		"/api/manifold/assembly?repos=repo-alpha,repo-beta",
	} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, path, tokenAlpha))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("cross-repo %s = %d, want 403 (body=%s)", path, rec.Code, rec.Body.String())
		}
		assertNoStoreAndVary(t, rec, "cross-repo "+path)
	}

	reqOrgMismatch := remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-alpha&org=org-beta", tokenAlpha)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqOrgMismatch)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-tenant org query = %d, want 403", rec.Code)
	}
	reqHeaderOrgMismatch := remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-alpha", tokenAlpha)
	reqHeaderOrgMismatch.Header.Set("X-Darkmatter-Org", "org-beta")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqHeaderOrgMismatch)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-tenant X-Darkmatter-Org header = %d, want 403", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot", tokenAlpha))
	if rec.Code != http.StatusOK {
		t.Fatalf("default-scoped snapshot = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "repo-alpha") || strings.Contains(rec.Body.String(), "repo-beta") {
		t.Fatalf("default snapshot leaked out-of-scope default repo: %s", rec.Body.String())
	}

	for _, portfolioPath := range []string{"/api/v1/repositories", "/api/v1/horizon", "/api/v1/inbox"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, portfolioPath, tokenAlpha))
		if rec.Code != http.StatusOK {
			t.Fatalf("portfolio %s = %d, want 200", portfolioPath, rec.Code)
		}
		assertNoStoreAndVary(t, rec, "portfolio "+portfolioPath)
		if strings.Contains(rec.Body.String(), "repo-beta") || strings.Contains(rec.Body.String(), "repo-gamma") {
			t.Fatalf("portfolio %s leaked unauthorized repos: %s", portfolioPath, rec.Body.String())
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-gamma", tokenBetaOrgB))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Gamma cross-org task") {
		t.Fatalf("org-beta authorized read failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-alpha", tokenBetaOrgB))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("org-beta cross-tenant repo read = %d, want 403", rec.Code)
	}

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions} {
		for _, path := range []string{
			"/api/v1/snapshot?repo=repo-alpha",
			"/api/amnion/v1/decisions",
			"/api/amnion/v1/todos",
			"/api/v1/cloud/login",
			"/api/investigations/v1",
			"/api/codebase/v1/reason",
		} {
			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, remoteReq(method, allowedHost, path, tokenAlpha))
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("valid token %s %s = %d, want 405 (body=%s)", method, path, rec.Code, rec.Body.String())
			}
			if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
				t.Fatalf("%s %s Allow = %q, want %q", method, path, allow, "GET, HEAD")
			}
			assertNoStoreAndVary(t, rec, method+" "+path)
		}
	}

	for _, blockedPath := range []string{"/api/amnion/v1/session", "/api/amnion/v1/todos?repo=repo-alpha", "/api/v1/cloud/status", "/api/investigations/v1"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, blockedPath, tokenAlpha))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("GET %s in remote view = %d, want 403", blockedPath, rec.Code)
		}
		assertNoStoreAndVary(t, rec, "GET "+blockedPath)
	}
	if amnionHits.Load() != 0 {
		t.Fatalf("AmnionHandler was invoked %d times in remote view mode, want 0", amnionHits.Load())
	}

	sseCtx, sseCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer sseCancel()
	sseReq := remoteReq(http.MethodGet, allowedHost, "/api/v1/events?repo=repo-alpha", tokenAlpha).WithContext(sseCtx)
	sseRec := httptest.NewRecorder()
	sseDone := make(chan struct{})
	go func() {
		defer close(sseDone)
		h.ServeHTTP(sseRec, sseReq)
	}()

	time.Sleep(35 * time.Millisecond)
	if !auth.RevokeToken("tok-alpha") {
		t.Fatal("expected RevokeToken(tok-alpha) to match active token")
	}
	select {
	case <-sseDone:

	case <-time.After(1500 * time.Millisecond):
		t.Fatal("active SSE stream did not terminate after live token revocation")
	}
	assertNoStoreAndVary(t, sseRec, "revoked SSE stream")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-alpha", tokenAlpha))
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "token_revoked") {
		t.Fatalf("post-revocation request = %d %s, want 401 token_revoked", rec.Code, rec.Body.String())
	}
	assertNoStoreAndVary(t, rec, "post-revocation")

	advanceClock(3 * time.Hour)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteReq(http.MethodGet, allowedHost, "/api/v1/snapshot?repo=repo-gamma", tokenBetaOrgB))
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "token_expired") {
		t.Fatalf("post-expiry request = %d %s, want 401 token_expired", rec.Code, rec.Body.String())
	}

	entries := auth.AuditEntries()
	if len(entries) < 10 {
		t.Fatalf("expected >= 10 audit entries, got %d", len(entries))
	}
	var sawAllow, sawMissing, sawExpired, sawRevoked, sawRepoForbidden, sawMethodNotAllowed bool
	for _, e := range entries {
		if e.SchemaVersion != RemoteViewAuditSchemaVersion || e.EventType != RemoteViewAuditEventType {
			t.Fatalf("invalid audit schema/event: %+v", e)
		}
		if e.Timestamp == "" || e.Method == "" || e.Path == "" || e.Decision == "" || e.Reason == "" {
			t.Fatalf("incomplete audit entry: %+v", e)
		}
		switch {
		case e.Decision == "allow" && e.Reason == "authorized":
			sawAllow = true
		case e.Decision == "deny" && e.Reason == "missing_token":
			sawMissing = true
		case e.Decision == "deny" && e.Reason == "token_expired":
			sawExpired = true
		case e.Decision == "deny" && e.Reason == "token_revoked":
			sawRevoked = true
		case e.Decision == "deny" && e.Reason == "repository_out_of_scope":
			sawRepoForbidden = true
		case e.Decision == "deny" && e.Reason == "method_not_allowed":
			sawMethodNotAllowed = true
		}
	}
	if !sawAllow || !sawMissing || !sawExpired || !sawRevoked || !sawRepoForbidden || !sawMethodNotAllowed {
		t.Fatalf("audit trail missing expected decisions: allow=%v missing=%v expired=%v revoked=%v repoForbidden=%v methodNotAllowed=%v",
			sawAllow, sawMissing, sawExpired, sawRevoked, sawRepoForbidden, sawMethodNotAllowed)
	}

	info, err := os.Stat(auditFile)
	if err != nil {
		t.Fatalf("audit file stat failed: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("audit file mode = %o, want 0600", perm)
	}
	rawAuditFile, err := os.ReadFile(auditFile)
	if err != nil {
		t.Fatalf("read audit file failed: %v", err)
	}
	lineCount := 0
	scanner := bufio.NewScanner(strings.NewReader(string(rawAuditFile)))
	for scanner.Scan() {
		lineCount++
		var parsed RemoteViewAuditEntry
		if err := json.Unmarshal(scanner.Bytes(), &parsed); err != nil {
			t.Fatalf("audit JSONL line %d invalid JSON: %v", lineCount, err)
		}
	}
	if lineCount != len(entries) {
		t.Fatalf("audit file lines = %d, in-memory entries = %d", lineCount, len(entries))
	}

	memBytes, _ := json.Marshal(entries)
	combinedAudit := string(memBytes) + "\n" + string(rawAuditFile)
	for _, secret := range []string{tokenAlpha, tokenExpired, tokenPreRevoked, tokenBetaOrgB, "dm_rv_unknown_00000000000000000"} {
		if strings.Contains(combinedAudit, secret) {
			t.Fatalf("CRITICAL: raw bearer token %q leaked into remote_view_audit log!", secret)
		}
	}
}

func TestRemoteViewConcurrentAccessAndRevocationRaceSafety(t *testing.T) {
	now := time.Now().UTC()
	tokA := "dm_rv_race_token_alpha_1234567890"
	tokB := "dm_rv_race_token_beta_0987654321"

	auth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-race-a",
				Token:        tokA,
				Principal:    "race-a@acme.io",
				OrgID:        "org-race",
				AllowedRepos: []string{"repo-alpha"},
				ExpiresAt:    now.Add(1 * time.Hour),
			},
			{
				TokenID:      "tok-race-b",
				Token:        tokB,
				Principal:    "race-b@acme.io",
				OrgID:        "org-race",
				AllowedRepos: []string{"repo-beta"},
				ExpiresAt:    now.Add(1 * time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	h := NewHandler(Options{
		Provider:   newTestMultiRepoProvider(),
		RemoteView: auth,
	})

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				rec := httptest.NewRecorder()
				if idx%2 == 0 {
					h.ServeHTTP(rec, remoteReq(http.MethodGet, "viewer.acme.internal", "/api/v1/snapshot?repo=repo-alpha", tokA))
					if rec.Code != http.StatusOK && rec.Code != http.StatusUnauthorized {
						t.Errorf("unexpected status %d for tokA", rec.Code)
					}
				} else {
					h.ServeHTTP(rec, remoteReq(http.MethodGet, "viewer.acme.internal", "/api/v1/snapshot?repo=repo-alpha", tokB))
					if rec.Code != http.StatusForbidden && rec.Code != http.StatusUnauthorized {
						t.Errorf("unexpected status %d for cross-repo tokB", rec.Code)
					}
				}
				_, _ = io.Copy(io.Discard, rec.Body)
			}
		}(i)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(5 * time.Millisecond)
		auth.RevokeRawToken(tokA)
		auth.RevokePrincipal("org-race", "race-b@acme.io")
	}()
	wg.Wait()

	if !auth.IsRevoked("tok-race-a") || !auth.IsRevoked("tok-race-b") {
		t.Fatal("expected both tokens to be revoked after concurrent RevokeRawToken and RevokePrincipal")
	}
}

func TestMultiSQLiteProviderBumpWatermarkAdvancesRepositoryWatermark(t *testing.T) {
	dir := t.TempDir()
	mp := &MultiSQLiteProvider{DefaultRepo: "repo-a"}
	if _, err := mp.RegisterRepoPath(dir); err != nil {
		t.Fatalf("RegisterRepoPath: %v", err)
	}
	repos := mp.currentRepos()
	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}
	id := repos[0].ID
	before, ok := mp.RepositoryWatermark(context.Background(), id)
	if !ok {
		t.Fatal("expected watermark before bump")
	}
	mp.BumpWatermark(id)
	after, ok := mp.RepositoryWatermark(context.Background(), id)
	if !ok {
		t.Fatal("expected watermark after bump")
	}
	if before == after || !strings.HasSuffix(after, ":m1") {
		t.Fatalf("BumpWatermark did not advance watermark: before=%q after=%q", before, after)
	}
}
