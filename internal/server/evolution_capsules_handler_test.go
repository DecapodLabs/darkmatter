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
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

type liveCapsulesTestProvider struct {
	repoRoot string
	snap     snapshot.Snapshot
}

func (p *liveCapsulesTestProvider) Mode() string                         { return "local_sqlite" }
func (p *liveCapsulesTestProvider) Watermark(ctx context.Context) string { return p.snap.Source.Watermark }
func (p *liveCapsulesTestProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return p.snap, nil
}
func (p *liveCapsulesTestProvider) ResolveRepoRoot(repoID string) (string, bool) {
	if !isDefaultRepository(repoID) {
		return "", false
	}
	return p.repoRoot, true
}
func (p *liveCapsulesTestProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	return []manifold.AssemblyRepoTarget{{ID: "default", RepoRoot: p.repoRoot}}
}

func runCapsulesHandlerTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Test",
		"GIT_AUTHOR_EMAIL=test@decapod.local",
		"GIT_COMMITTER_NAME=Darkmatter Test",
		"GIT_COMMITTER_EMAIL=test@decapod.local",
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeServerTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestEvolutionCapsulesHTTPReadOnlyAndThreeWayBaselines(t *testing.T) {
	tmp := t.TempDir()
	bareDir := filepath.Join(tmp, "origin.git")
	repoDir := filepath.Join(tmp, "repo")
	peerDir := filepath.Join(tmp, "peer")
	wtDir := filepath.Join(tmp, "wt-agent")

	runCapsulesHandlerTestGit(t, tmp, "init", "--bare", bareDir)
	runCapsulesHandlerTestGit(t, tmp, "init", "-b", "main", repoDir)
	runCapsulesHandlerTestGit(t, repoDir, "remote", "add", "origin", bareDir)

	writeServerTestFile(t, filepath.Join(repoDir, "internal/store/store.go"), "package store\n\nconst Version = 1\n")
	runCapsulesHandlerTestGit(t, repoDir, "add", ".")
	runCapsulesHandlerTestGit(t, repoDir, "commit", "-m", "ancestor")
	runCapsulesHandlerTestGit(t, repoDir, "push", "-u", "origin", "main")
	mergeBaseSHA := runCapsulesHandlerTestGit(t, repoDir, "rev-parse", "HEAD")
	mergeBaseTree := runCapsulesHandlerTestGit(t, repoDir, "rev-parse", "HEAD^{tree}")

	runCapsulesHandlerTestGit(t, repoDir, "worktree", "add", "-b", "agent/dm4/capsules", wtDir, mergeBaseSHA)

	runCapsulesHandlerTestGit(t, tmp, "clone", bareDir, peerDir)
	writeServerTestFile(t, filepath.Join(peerDir, "remote.txt"), "remote\n")
	runCapsulesHandlerTestGit(t, peerDir, "add", ".")
	runCapsulesHandlerTestGit(t, peerDir, "commit", "-m", "remote advance")
	runCapsulesHandlerTestGit(t, peerDir, "push", "origin", "main")
	runCapsulesHandlerTestGit(t, repoDir, "fetch", "origin")
	remoteSHA := runCapsulesHandlerTestGit(t, repoDir, "rev-parse", "refs/remotes/origin/main")
	remoteTree := runCapsulesHandlerTestGit(t, repoDir, "rev-parse", "refs/remotes/origin/main^{tree}")

	writeServerTestFile(t, filepath.Join(repoDir, "local.txt"), "local\n")
	runCapsulesHandlerTestGit(t, repoDir, "add", ".")
	runCapsulesHandlerTestGit(t, repoDir, "commit", "-m", "local advance")
	localSHA := runCapsulesHandlerTestGit(t, repoDir, "rev-parse", "refs/heads/main")
	localTree := runCapsulesHandlerTestGit(t, repoDir, "rev-parse", "refs/heads/main^{tree}")

	writeServerTestFile(t, filepath.Join(wtDir, "internal/store/store.go"), "package store\n\nconst Version = 2\n")
	runCapsulesHandlerTestGit(t, wtDir, "add", "internal/store/store.go")
	runCapsulesHandlerTestGit(t, wtDir, "commit", "-m", "update store")
	headSHA := runCapsulesHandlerTestGit(t, wtDir, "rev-parse", "HEAD")

	writeServerTestFile(t, filepath.Join(wtDir, "internal/store/store_test.go"), "package store\n")
	runCapsulesHandlerTestGit(t, wtDir, "add", "internal/store/store_test.go")
	writeServerTestFile(t, filepath.Join(wtDir, "internal/store/store.go"), "package store\n\nconst Version = 3\n")
	writeServerTestFile(t, filepath.Join(wtDir, "unlinked/stray.txt"), "unclassified live edit\n")

	beforePorcelain := runCapsulesHandlerTestGit(t, wtDir, "status", "--porcelain=v1", "-uall")

	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   "2026-12-11T06:35:00Z",
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			CheckoutID: "wt-agent",
			Branch:     "agent/dm4/capsules",
			HeadSHA:    headSHA,
			Watermark:  "wm-1",
			Freshness:  "live",
			ReadOnly:   true,
		},
		Tasks: []snapshot.Task{
			{ID: "t-store", Title: "Upgrade store version", IntentAnchor: "intent:store", Component: "internal/store", Status: "in_progress"},
		},
		Knowledge: []snapshot.KnowledgeItem{
			{ID: "intent:store", Kind: "intent", Title: "Store version upgrade", Content: "Move store schema safely."},
			{ID: "ob:store", Kind: "obligation", Provenance: "intent:store", Title: "Pass store race tests", Status: "unmet"},
		},
		Proofs: []snapshot.Proof{
			{ID: "p-old", Kind: "task_verification", TargetRef: "t-store", Status: "verified", CandidateSHA: mergeBaseSHA, Summary: "Old check"},
		},
	}

	handler := NewHandler(Options{
		Provider: &liveCapsulesTestProvider{repoRoot: wtDir, snap: snap},
	})

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		req := httptest.NewRequest(method, "http://127.0.0.1/api/v1/evolution-capsules", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /api/v1/evolution-capsules: expected 405, got %d", method, rec.Code)
		}
		if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "GET") || !strings.Contains(allow, "HEAD") {
			t.Fatalf("%s expected Allow: GET, HEAD, got %q", method, allow)
		}
	}

	headReq := httptest.NewRequest(http.MethodHead, "http://127.0.0.1/api/v1/evolution-capsules", nil)
	headRec := httptest.NewRecorder()
	handler.ServeHTTP(headRec, headReq)
	if headRec.Code != http.StatusOK || headRec.Header().Get("Cache-Control") != "no-store" || headRec.Body.Len() != 0 {
		t.Fatalf("unexpected HEAD response: code=%d cc=%q bodyLen=%d", headRec.Code, headRec.Header().Get("Cache-Control"), headRec.Body.Len())
	}

	getReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/evolution-capsules", nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK || getRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected GET response: code=%d cc=%q body=%s", getRec.Code, getRec.Header().Get("Cache-Control"), getRec.Body.String())
	}
	var proj snapshot.LiveEvolutionCapsuleProjection
	if err := json.Unmarshal(getRec.Body.Bytes(), &proj); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if proj.SchemaVersion != snapshot.LiveEvolutionCapsuleSchema || !proj.ReadOnly {
		t.Fatalf("unexpected schema/read_only: %s / %v", proj.SchemaVersion, proj.ReadOnly)
	}
	if proj.ObservationConsistency != localgit.ConsistencyConsistent || proj.Freshness != localgit.FreshnessLive {
		t.Fatalf("unexpected consistency/freshness: %s / %s", proj.ObservationConsistency, proj.Freshness)
	}
	if proj.Baseline.Role != localgit.BaselineRoleRemoteTracking || proj.Baseline.CommitSHA != remoteSHA || proj.Baseline.TreeSHA != remoteTree || !proj.Baseline.RefSeparationDistinct {
		t.Fatalf("unexpected default baseline: %+v", proj.Baseline)
	}
	if proj.Baseline.LocalBase == nil || proj.Baseline.LocalBase.CommitSHA != localSHA || proj.Baseline.LocalBase.TreeSHA != localTree {
		t.Fatalf("unexpected local_base: %+v", proj.Baseline.LocalBase)
	}
	if proj.Baseline.MergeBase == nil || proj.Baseline.MergeBase.CommitSHA != mergeBaseSHA || proj.Baseline.MergeBase.TreeSHA != mergeBaseTree {
		t.Fatalf("unexpected merge_base: %+v", proj.Baseline.MergeBase)
	}
	if !proj.Workspace.Dirty || proj.Workspace.StagedCount != 1 || proj.Workspace.UnstagedCount != 1 || proj.Workspace.UntrackedCount != 1 {
		t.Fatalf("unexpected workspace live counts: %+v", proj.Workspace)
	}
	if len(proj.Capsules) != 1 || len(proj.UnclassifiedChanges) == 0 || !proj.Coverage.HasUnclassifiedChanges {
		t.Fatalf("expected 1 capsule and preserved unclassified changes: caps=%d unclass=%+v", len(proj.Capsules), proj.UnclassifiedChanges)
	}

	for _, tc := range []struct {
		param    string
		wantRole string
		wantSHA  string
		wantTree string
	}{
		{"local_base", localgit.BaselineRoleLocalBase, localSHA, localTree},
		{"refs/heads/main", localgit.BaselineRoleLocalBase, localSHA, localTree},
		{"merge_base", localgit.BaselineRoleMergeBase, mergeBaseSHA, mergeBaseTree},
	} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/evolution-capsules?baseline_ref="+tc.param, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("baseline_ref=%s expected 200, got %d (%s)", tc.param, rec.Code, rec.Body.String())
		}
		var switched snapshot.LiveEvolutionCapsuleProjection
		if err := json.Unmarshal(rec.Body.Bytes(), &switched); err != nil {
			t.Fatalf("decode switched JSON: %v", err)
		}
		if switched.Baseline.Role != tc.wantRole || switched.Baseline.CommitSHA != tc.wantSHA || switched.Baseline.TreeSHA != tc.wantTree || !switched.Baseline.ExplicitSelection {
			t.Fatalf("baseline_ref=%s mismatch: got %+v", tc.param, switched.Baseline)
		}
	}

	for _, tc := range []struct {
		url  string
		code int
	}{
		{"http://127.0.0.1/api/v1/evolution-capsules?repo=../bad", http.StatusBadRequest},
		{"http://127.0.0.1/api/v1/evolution-capsules?baseline_ref=--exec=bad", http.StatusBadRequest},
		{"http://127.0.0.1/api/v1/evolution-capsules?baseline_ref=main..HEAD", http.StatusBadRequest},
		{"http://127.0.0.1/api/v1/evolution-capsules?baseline_ref=refs/heads/no-such-branch", http.StatusNotFound},
		{"http://127.0.0.1/api/v1/evolution-capsules?repo=unknown-repo", http.StatusNotFound},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.url, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Fatalf("GET %s expected %d, got %d (%s)", tc.url, tc.code, rec.Code, rec.Body.String())
		}
	}

	afterPorcelain := runCapsulesHandlerTestGit(t, wtDir, "status", "--porcelain=v1", "-uall")
	if beforePorcelain != afterPorcelain {
		t.Fatalf("repository mutated by HTTP handler:\nbefore:\n%s\nafter:\n%s", beforePorcelain, afterPorcelain)
	}
}

func TestEvolutionCapsulesHTTPDegradedWithoutLocalGit(t *testing.T) {
	handler := NewHandler(Options{Provider: &FixtureProvider{}})

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/evolution-capsules", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("expected 200 degraded fixture response, got %d", rec.Code)
	}
	var proj snapshot.LiveEvolutionCapsuleProjection
	if err := json.Unmarshal(rec.Body.Bytes(), &proj); err != nil {
		t.Fatalf("decode fixture JSON: %v", err)
	}
	if proj.SchemaVersion != snapshot.LiveEvolutionCapsuleSchema || proj.ObservationConsistency != localgit.ConsistencyDegraded {
		t.Fatalf("unexpected fixture live capsules response: %+v", proj)
	}

	reqExplicit := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/evolution-capsules?baseline_ref=main", nil)
	recExplicit := httptest.NewRecorder()
	handler.ServeHTTP(recExplicit, reqExplicit)
	if recExplicit.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for explicit baseline_ref in fixture mode, got %d", recExplicit.Code)
	}
}
