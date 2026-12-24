package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

type ownershipQualProvider struct {
	defaultRepo string
	repos       map[string]snapshot.Snapshot
	roots       map[string]string
}

func (p *ownershipQualProvider) Mode() string { return "local_sqlite" }
func (p *ownershipQualProvider) Watermark(_ context.Context) string {
	return "wm-qual-80"
}
func (p *ownershipQualProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	s, ok, err := p.ReadRepositorySnapshot(ctx, p.defaultRepo)
	if !ok {
		return snapshot.DisconnectedSnapshot("unconnected", "missing default"), err
	}
	return s, err
}
func (p *ownershipQualProvider) ListRepositories(_ context.Context) ([]snapshot.RepositorySummary, error) {
	out := make([]snapshot.RepositorySummary, 0, len(p.repos))
	for id, s := range p.repos {
		out = append(out, snapshot.RepositorySummary{
			ID:        id,
			Name:      s.Source.Repository,
			Mode:      s.Source.Mode,
			Freshness: s.Source.Freshness,
		})
	}
	return out, nil
}
func (p *ownershipQualProvider) ReadRepositorySnapshot(_ context.Context, repoID string) (snapshot.Snapshot, bool, error) {
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		target = p.defaultRepo
	}
	s, ok := p.repos[target]
	return s, ok, nil
}
func (p *ownershipQualProvider) RepositoryWatermark(_ context.Context, repoID string) (string, bool) {
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		target = p.defaultRepo
	}
	if _, ok := p.repos[target]; !ok {
		return "", false
	}
	return "wm-" + target, true
}
func (p *ownershipQualProvider) ResolveRepoRoot(repoID string) (string, bool) {
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		target = p.defaultRepo
	}
	r, ok := p.roots[target]
	return r, ok
}
func (p *ownershipQualProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	out := make([]manifold.AssemblyRepoTarget, 0, len(p.roots))
	for id, root := range p.roots {
		out = append(out, manifold.AssemblyRepoTarget{ID: id, RepoRoot: root})
	}
	return out
}

func initQualGitRepo(t *testing.T, dir string, files map[string]string, commitMsg string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Qual Bot",
			"GIT_AUTHOR_EMAIL=qual@example.invalid",
			"GIT_COMMITTER_NAME=Qual Bot",
			"GIT_COMMITTER_EMAIL=qual@example.invalid",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v (%s)", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-b", "main")
	for rel, body := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("add", "-A")
	runGit("commit", "-m", commitMsg)
	return runGit("rev-parse", "HEAD")
}

// TestAuthorizedOwnershipContextAndSpatialDelegationQualification (#80)
// proves live server/kernel grant enforcement across differing principals,
// stale/expired access, live token and principal revocation, server-side
// rejection of unauthorized spatial delegation/mutations (no UI-only
// enforcement), separation of responsibility (named owner/lease) from
// permitted actions, zero leakage across search/graph/export/history,
// confidentiality of restricted cross-repo relationships, and preservation
// of local-free mode.
func TestAuthorizedOwnershipContextAndSpatialDelegationQualification(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	var clockMu sync.RWMutex
	clock := func() time.Time {
		clockMu.RLock()
		defer clockMu.RUnlock()
		return now
	}

	tmp := t.TempDir()
	alphaRoot := filepath.Join(tmp, "repo-alpha")
	betaRoot := filepath.Join(tmp, "repo-beta")

	// repo-alpha declares a manifest dependency on repo-beta to model a
	// restricted cross-repository relationship that must never leak to a
	// principal authorized only for repo-alpha.
	alphaHead := initQualGitRepo(t, alphaRoot, map[string]string{
		"go.mod":             "module example.com/repo-alpha\n\ngo 1.24\n",
		"pkg/alpha/alpha.go": "package alpha\n\nfunc AlphaReady() bool { return true }\n",
	}, "alpha: initial verified commit")
	betaHead := initQualGitRepo(t, betaRoot, map[string]string{
		"go.mod":           "module example.com/repo-beta\n\ngo 1.24\n",
		"pkg/beta/beta.go": "package beta\n\nconst BetaRestrictedSecret = \"CONFIDENTIAL_BETA_CANARY_80\"\n",
	}, "beta: restricted commit CONFIDENTIAL_BETA_CANARY_80")

	// Cross-repo constellation group manifest linking repo-alpha and repo-beta.
	groupManifestPath := filepath.Join(tmp, "constellation-groups.json")
	groupManifest := `{
  "schema_version": "darkmatter.group_manifest.v1",
  "groups": [
    {
      "id": "shared-train",
      "name": "Shared Release Train",
      "members": ["repo-alpha", "repo-beta"]
    },
    {
      "id": "beta-only-train",
      "name": "Confidential Beta Train",
      "members": ["repo-beta"]
    }
  ]
}`
	if err := os.WriteFile(groupManifestPath, []byte(groupManifest), 0o600); err != nil {
		t.Fatal(err)
	}

	// Build two repositories with named owners, active/stale leases, and
	// verified vs claimed-only states. Note defaultRepo is repo-beta so we
	// also prove that omitting ?repo= on single-repo routes (including
	// /api/manifold/source-revision) NEVER escapes Alice's authorized scope.
	alphaSnap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "acme/repo-alpha",
			Freshness:  "live",
			ReadOnly:   true,
			HeadSHA:    alphaHead,
		},
		Tasks: []snapshot.Task{
			{
				ID:                "task-alpha-active",
				Title:             "Alpha active-lease task owned by Alice",
				Status:            "in_progress",
				Owner:             "alice@acme.io",
				AssignedTo:        "agent-alpha",
				LeaseState:        "active",
				VerificationState: "unverified",
			},
			{
				ID:                "task-alpha-stale",
				Title:             "Alpha stale-lease task",
				Status:            "in_progress",
				Owner:             "alice@acme.io",
				AssignedTo:        "agent-alpha-stale",
				LeaseState:        "stale",
				VerificationState: "unverified",
			},
			{
				ID:                "task-alpha-verified",
				Title:             "Alpha verified completion",
				Status:            "done",
				Owner:             "alice@acme.io",
				AssignedTo:        "agent-alpha",
				VerificationState: "verified",
			},
		},
		Events: []snapshot.Event{
			{
				EventID: "ev-alpha-1",
				Seq:     1,
				TS:      now.Format(time.RFC3339),
				Stream:  "work",
				Kind:    "todo.claim",
				Actor:   "alice@acme.io",
				TaskID:  "task-alpha-active",
				Summary: "Alpha work claimed by Alice",
			},
		},
	}
	betaSnap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "beta-corp/repo-beta",
			Freshness:  "live",
			ReadOnly:   true,
			HeadSHA:    betaHead,
		},
		Tasks: []snapshot.Task{
			{
				ID:                "task-beta-secret",
				Title:             "CONFIDENTIAL_BETA_CANARY_80 restricted milestone",
				Status:            "in_progress",
				Owner:             "bob@beta.io",
				AssignedTo:        "agent-beta",
				LeaseState:        "active",
				VerificationState: "unverified",
			},
		},
		Events: []snapshot.Event{
			{
				EventID: "ev-beta-1",
				Seq:     1,
				TS:      now.Format(time.RFC3339),
				Stream:  "work",
				Kind:    "todo.claim",
				Actor:   "bob@beta.io",
				TaskID:  "task-beta-secret",
				Summary: "CONFIDENTIAL_BETA_CANARY_80 restricted beta event",
			},
		},
	}

	provider := &ownershipQualProvider{
		defaultRepo: "repo-beta",
		repos: map[string]snapshot.Snapshot{
			"repo-alpha": alphaSnap,
			"repo-beta":  betaSnap,
		},
		roots: map[string]string{
			"repo-alpha": alphaRoot,
			"repo-beta":  betaRoot,
		},
	}

	tokenAlice := "dm_qual80_alice_secret_token_111122223333"
	tokenBob := "dm_qual80_bob_secret_token_444455556666"
	tokenStale := "dm_qual80_stale_secret_token_777788889999"

	auth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		AllowedHosts:  []string{"viewer.acme.internal"},
		Now:           clock,
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-alice",
				TokenSHA256:  HashRemoteViewToken(tokenAlice),
				Principal:    "alice@acme.io",
				OrgID:        "org-alpha",
				AllowedRepos: []string{"repo-alpha"},
				ExpiresAt:    now.Add(2 * time.Hour),
			},
			{
				TokenID:      "tok-bob",
				TokenSHA256:  HashRemoteViewToken(tokenBob),
				Principal:    "bob@beta.io",
				OrgID:        "org-beta",
				AllowedRepos: []string{"repo-beta"},
				ExpiresAt:    now.Add(2 * time.Hour),
			},
			{
				TokenID:      "tok-stale",
				TokenSHA256:  HashRemoteViewToken(tokenStale),
				Principal:    "stale@acme.io",
				OrgID:        "org-alpha",
				AllowedRepos: []string{"repo-alpha"},
				ExpiresAt:    now.Add(-5 * time.Minute),
			},
		},
	})
	if err != nil {
		t.Fatalf("NewRemoteViewAuthorizer: %v", err)
	}

	var amnionDispatchCalls atomic.Int32
	h := NewHandler(Options{
		Provider:          provider,
		GroupManifestPath: groupManifestPath,
		RemoteView:        auth,
		AmnionHandler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			amnionDispatchCalls.Add(1)
			w.WriteHeader(http.StatusOK)
		}),
	})
	const host = "viewer.acme.internal"

	// 1. Stale/expired token is rejected fail-closed across search/graph/export/history.
	for _, path := range []string{
		"/api/v1/snapshot?repo=repo-alpha",
		"/api/codebase/v1/ecosystem",
		"/api/v1/diligence/room?repo=repo-alpha",
		"/api/manifold/source-revision?repo=repo-alpha",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, remoteReq(http.MethodGet, host, path, tokenStale))
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "token_expired") {
			t.Fatalf("stale token on %s = %d (%s), want 401 token_expired", path, rec.Code, rec.Body.String())
		}
	}

	// 2. Server/kernel validates requested delegation and mutations (no UI-only enforcement):
	// Even though Alice is the named owner of task-alpha-active, POST delegation/write/approval
	// routes are rejected by the server boundary regardless of spoofed headers.
	for _, path := range []string{
		"/api/amnion/v1/dispatch",
		"/api/delivery/v1/execute",
		"/api/v1/control-plane/agent-config",
		"/api/v1/warroom/sessions/wr-alpha/events",
		"/api/v1/sandbox/simulate",
	} {
		req := remoteReq(http.MethodPost, host, path, tokenAlice)
		req.Header.Set("X-Darkmatter-Role", "admin")
		req.Header.Set("X-Darkmatter-Owner", "alice@acme.io")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusForbidden {
			t.Fatalf("delegation/mutation POST %s = %d, want 403/405", path, rec.Code)
		}
	}
	if amnionDispatchCalls.Load() != 0 {
		t.Fatalf("Amnion delegation handler was invoked %d times in remote read-only mode, want 0", amnionDispatchCalls.Load())
	}

	// 3. Differing principals & restricted relationship confidentiality across
	// SEARCH, GRAPH, EXPORT, and HISTORY endpoints:
	// Alice (org-alpha, repo-alpha only) must NEVER see repo-beta, bob@beta.io,
	// org-beta, betaHead, or CONFIDENTIAL_BETA_CANARY_80, nor the restricted
	// cross-repo relationship to repo-beta.
	betaCanaries := []string{"repo-beta", "bob@beta.io", "org-beta", "CONFIDENTIAL_BETA_CANARY_80", "beta-only-train", betaHead}
	aliceAllowedEndpoints := []struct {
		surface string
		path    string
	}{
		// Search
		{"search:snapshot", "/api/v1/snapshot?repo=repo-alpha"},
		{"search:activity", "/api/v1/activity?repo=repo-alpha"},
		{"search:spatial-query", "/api/amnion/v1/spatial-query?repo=repo-alpha&q=Q3"},
		// Graph
		{"graph:ecosystem", "/api/codebase/v1/ecosystem"},
		{"graph:mesh", "/api/codebase/v1/mesh?repo=repo-alpha"},
		{"graph:constellation-fleet", "/api/v1/constellation/fleet"},
		{"graph:constellation-blast-radius", "/api/v1/constellation/blast-radius?repo=repo-alpha"},
		{"graph:identity-cockpit", "/api/v1/identity/cockpit?repo=repo-alpha"},
		// Export
		{"export:diligence-json", "/api/v1/diligence/room?repo=repo-alpha"},
		{"export:diligence-md", "/api/v1/diligence/room?repo=repo-alpha&format=markdown"},
		{"export:control-plane-manifest", "/api/v1/control-plane/manifest?repo=repo-alpha"},
		// History (including omitted ?repo= on /api/manifold/source-revision when defaultRepo is repo-beta!)
		{"history:source-history", "/api/manifold/source-history?repo=repo-alpha"},
		{"history:source-revision-explicit", "/api/manifold/source-revision?repo=repo-alpha"},
		{"history:source-revision-default", "/api/manifold/source-revision"},
		{"history:codebase-history", "/api/codebase/v1/history?repo=repo-alpha"},
		{"history:git-commits", "/api/codebase/v1/git/commits?repo=repo-alpha"},
	}

	for _, ep := range aliceAllowedEndpoints {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, remoteReq(http.MethodGet, host, ep.path, tokenAlice))
		if rec.Code != http.StatusOK {
			t.Fatalf("alice %s (%s) = %d, want 200 (body=%s)", ep.surface, ep.path, rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		for _, canary := range betaCanaries {
			if strings.Contains(body, canary) {
				t.Fatalf("confidentiality leak on %s (%s): response for alice contained restricted canary %q", ep.surface, ep.path, canary)
			}
		}
	}

	// Verify Alice sees her own ownership context (active/stale lease & verified state)
	// while permitted actions stay strictly read-only.
	recSnap := httptest.NewRecorder()
	h.ServeHTTP(recSnap, remoteReq(http.MethodGet, host, "/api/v1/snapshot?repo=repo-alpha", tokenAlice))
	if !strings.Contains(recSnap.Body.String(), "task-alpha-active") || !strings.Contains(recSnap.Body.String(), "alice@acme.io") {
		t.Fatalf("alice authorized snapshot missing expected ownership context: %s", recSnap.Body.String())
	}
	recIdent := httptest.NewRecorder()
	h.ServeHTTP(recIdent, remoteReq(http.MethodGet, host, "/api/v1/identity/cockpit?repo=repo-alpha", tokenAlice))
	var identBody map[string]any
	if err := json.Unmarshal(recIdent.Body.Bytes(), &identBody); err != nil {
		t.Fatalf("decode identity cockpit: %v", err)
	}
	if identBody["read_only"] != true || identBody["grants_readiness"] != false {
		t.Fatalf("identity cockpit must separate responsibility from permitted actions: read_only=%v grants_readiness=%v", identBody["read_only"], identBody["grants_readiness"])
	}

	// Alice cannot probe restricted repo-beta, restricted group beta-only-train, or cross-repo assembly.
	for _, forbiddenPath := range []string{
		"/api/v1/snapshot?repo=repo-beta",
		"/api/manifold/source-revision?repo=repo-beta",
		"/api/codebase/v1/history?repo=repo-beta",
		"/api/v1/diligence/room?repo=repo-beta",
		"/api/manifold/assembly?repos=repo-alpha,repo-beta",
		"/api/v1/constellation/fleet?group=beta-only-train",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, remoteReq(http.MethodGet, host, forbiddenPath, tokenAlice))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("alice forbidden probe %s = %d, want 403", forbiddenPath, rec.Code)
		}
	}

	// Bob (org-beta, repo-beta only) sees repo-beta and NEVER sees repo-alpha or alice@acme.io.
	recBob := httptest.NewRecorder()
	h.ServeHTTP(recBob, remoteReq(http.MethodGet, host, "/api/v1/snapshot?repo=repo-beta", tokenBob))
	if recBob.Code != http.StatusOK || !strings.Contains(recBob.Body.String(), "task-beta-secret") {
		t.Fatalf("bob authorized snapshot = %d, want 200 with repo-beta", recBob.Code)
	}
	if strings.Contains(recBob.Body.String(), "repo-alpha") || strings.Contains(recBob.Body.String(), "alice@acme.io") {
		t.Fatalf("cross-principal leak: bob saw repo-alpha data")
	}

	// 4. Live revocation immediately invalidates Alice (by raw token) and Bob (by org+principal)
	// across search, graph, export, and history.
	if !auth.RevokeRawToken(tokenAlice) {
		t.Fatal("expected RevokeRawToken(tokenAlice) to succeed")
	}
	if revoked := auth.RevokePrincipal("org-beta", "bob@beta.io"); revoked != 1 {
		t.Fatalf("RevokePrincipal(org-beta, bob@beta.io) = %d, want 1", revoked)
	}
	for _, tc := range []struct {
		token string
		path  string
	}{
		{tokenAlice, "/api/v1/snapshot?repo=repo-alpha"},
		{tokenAlice, "/api/codebase/v1/ecosystem"},
		{tokenAlice, "/api/v1/diligence/room?repo=repo-alpha"},
		{tokenAlice, "/api/manifold/source-revision?repo=repo-alpha"},
		{tokenBob, "/api/v1/snapshot?repo=repo-beta"},
		{tokenBob, "/api/codebase/v1/history?repo=repo-beta"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, remoteReq(http.MethodGet, host, tc.path, tc.token))
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "token_revoked") {
			t.Fatalf("post-revocation %s = %d (%s), want 401 token_revoked", tc.path, rec.Code, rec.Body.String())
		}
	}

	// 5. Local-free experience preserved: when RemoteView is nil, local loopback works without auth.
	localHandler := NewHandler(Options{
		Provider:          provider,
		GroupManifestPath: groupManifestPath,
	})
	localReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4242/api/v1/snapshot?repo=repo-alpha", nil)
	localReq.Host = "127.0.0.1:4242"
	localRec := httptest.NewRecorder()
	localHandler.ServeHTTP(localRec, localReq)
	if localRec.Code != http.StatusOK {
		t.Fatalf("local-free mode snapshot = %d, want 200", localRec.Code)
	}
	if !strings.Contains(localRec.Body.String(), "task-alpha-active") {
		t.Fatalf("local-free mode missing expected local repository task")
	}
}
