package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

type workspaceInspectLiveTestProvider struct {
	repoRoot string
}

func (p *workspaceInspectLiveTestProvider) Mode() string                         { return "local_sqlite" }
func (p *workspaceInspectLiveTestProvider) Watermark(ctx context.Context) string { return "ws-inspect" }
func (p *workspaceInspectLiveTestProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return snapshot.Snapshot{}, nil
}
func (p *workspaceInspectLiveTestProvider) ResolveRepoRoot(repoID string) (string, bool) {
	if !isDefaultRepository(repoID) {
		return "", false
	}
	return p.repoRoot, true
}
func (p *workspaceInspectLiveTestProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	return []manifold.AssemblyRepoTarget{{ID: "default", RepoRoot: p.repoRoot}}
}

func workspaceInspectDo(t *testing.T, h http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, target, nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	return rec
}

func workspaceInspectDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v (%s)", err, rec.Body.String())
	}
	return out
}

func TestWorkspaceInspectFixtureRoutes(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}, Version: "5.0.0-test"})

	cases := []struct {
		target string
		schema string
		keys   []string
	}{
		{"/api/codebase/v1/epochs", manifold.WorkspaceEpochsSchemaVersion, []string{"head_sha", "head_short", "anchor", "anchor_sha", "anchor_included", "total_governed_commits_exact", "total_indexed_commits", "coverage_ratio", "epoch_count", "epochs", "contributions", "file_details", "coverage"}},
		{"/api/codebase/v1/epoch?epoch_id=" + fixtureWorkspaceEpochID, manifold.WorkspaceEpochDetailSchemaVersion, []string{"epoch_id", "total_commits_in_epoch", "resolved_commits_count", "bounded_sampled", "contributions", "architecture_transformation", "coverage_disclosure"}},
		{"/api/codebase/v1/source?path=src/core/engine.go&line=3", manifold.WorkspaceSourceSchemaVersion, []string{"revision", "path", "total_lines", "start_line", "focus_line", "truncated", "content"}},
		{"/api/codebase/v1/diff?sha=2222222", manifold.WorkspaceDiffSchemaVersion, []string{"sha", "total_lines", "truncated", "diff"}},
		{"/api/codebase/v1/symbols?path=src/core/engine.go&rev=HEAD", manifold.WorkspaceSymbolsSchemaVersion, []string{"revision", "path", "loc", "symbols"}},
	}
	for _, tc := range cases {
		rec := workspaceInspectDo(t, h, http.MethodGet, tc.target)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d: %s", tc.target, rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("%s: expected Cache-Control no-store, got %q", tc.target, cc)
		}
		body := workspaceInspectDecode(t, rec)
		if body["schema_version"] != tc.schema {
			t.Fatalf("%s: schema %v", tc.target, body["schema_version"])
		}
		for _, k := range tc.keys {
			if _, ok := body[k]; !ok {
				t.Fatalf("%s: missing key %q", tc.target, k)
			}
		}
		if strings.ContainsRune(rec.Body.String(), '\u2014') {
			t.Fatalf("%s: em dash in payload", tc.target)
		}
	}

	rec := workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/epoch?epoch_id="+fixtureWorkspaceEpochID)
	var detail manifold.WorkspaceEpochDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if _, ok := detail.ArchitectureTransformation.ComponentStates["src/core"]; !ok || detail.ArchitectureTransformation.SchemaVersion != manifold.WorkspaceEpochArchSchemaVersion {
		t.Fatalf("unexpected arch: %+v", detail.ArchitectureTransformation)
	}

	notFound := []string{
		"/api/codebase/v1/epoch?epoch_id=epoch_repo_99_x_y",
		"/api/codebase/v1/source?path=missing.go",
		"/api/codebase/v1/diff?sha=abcdef0",
		"/api/codebase/v1/symbols?path=missing.go",
		"/api/codebase/v1/epochs?repo=other-repo",
	}
	for _, target := range notFound {
		if rec := workspaceInspectDo(t, h, http.MethodGet, target); rec.Code != http.StatusNotFound {
			t.Fatalf("%s: expected 404, got %d: %s", target, rec.Code, rec.Body.String())
		}
	}

	badRequests := []string{
		"/api/codebase/v1/epoch",
		"/api/codebase/v1/epoch?epoch_id=../x",
		"/api/codebase/v1/epochs?pinned_head=--all",
		"/api/codebase/v1/source",
		"/api/codebase/v1/source?path=../etc/passwd",
		"/api/codebase/v1/source?path=/etc/passwd",
		"/api/codebase/v1/source?path=a%00b",
		"/api/codebase/v1/source?path=src/core/engine.go&rev=main",
		"/api/codebase/v1/source?path=src/core/engine.go&line=abc",
		"/api/codebase/v1/diff",
		"/api/codebase/v1/diff?sha=xyz",
		"/api/codebase/v1/diff?sha=--stat",
		"/api/codebase/v1/diff?sha=abc",
		"/api/codebase/v1/symbols?path=a/../../b",
		"/api/codebase/v1/symbols?path=src/core/engine.go&rev=HEAD~1",
		"/api/codebase/v1/epochs?repo=bad%20repo!",
	}
	for _, target := range badRequests {
		if rec := workspaceInspectDo(t, h, http.MethodGet, target); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: expected 400, got %d: %s", target, rec.Code, rec.Body.String())
		}
	}

	for _, route := range []string{"/api/codebase/v1/epochs", "/api/codebase/v1/epoch", "/api/codebase/v1/source", "/api/codebase/v1/diff", "/api/codebase/v1/symbols"} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
			if rec := workspaceInspectDo(t, h, method, route); rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s: expected 405, got %d", method, route, rec.Code)
			}
		}
	}
}

func TestWorkspaceInspectHandlersRejectNonGETDirectly(t *testing.T) {
	handlers := []func(http.ResponseWriter, *http.Request, SnapshotProvider){
		serveCodebaseEpochs, serveCodebaseEpochDetail, serveCodebaseSource, serveCodebaseDiff, serveCodebaseSymbols,
	}
	for i, fn := range handlers {
		rec := httptest.NewRecorder()
		fn(rec, httptest.NewRequest(http.MethodPost, "/x", nil), &FixtureProvider{})
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("handler %d: expected 405 no-store, got %d", i, rec.Code)
		}
	}
}

func TestWorkspaceInspectLiveRepo(t *testing.T) {
	manifold.ResetCodebaseCaches()
	manifold.ResetWorkspaceInspectCaches()
	dir := filepath.Join(t.TempDir(), "repo")
	runCapsulesHandlerTestGit(t, filepath.Dir(dir), "init", "-b", "main", dir)
	writeServerTestFile(t, filepath.Join(dir, "internal/core/core.go"), "package core\n\nfunc Hello() string { return \"hi\" }\n")
	runCapsulesHandlerTestGit(t, dir, "add", ".")
	runCapsulesHandlerTestGit(t, dir, "commit", "-m", "seed")
	writeServerTestFile(t, filepath.Join(dir, ".decapod/config.toml"), "schema_version = \"1.0.0\"\n")
	writeServerTestFile(t, filepath.Join(dir, ".decapod/governance.json"), "{}\n")
	runCapsulesHandlerTestGit(t, dir, "add", ".")
	runCapsulesHandlerTestGit(t, dir, "commit", "-m", "Initialize Decapod (#3)", "-m", "Decapod-Checkpoint: {\"change_id\":\"chg_init\"}")
	runCapsulesHandlerTestGit(t, dir, "mv", "internal/core/core.go", "internal/core/hello.go")
	runCapsulesHandlerTestGit(t, dir, "commit", "-m", "rename core")
	head := runCapsulesHandlerTestGit(t, dir, "rev-parse", "HEAD")

	h := NewHandler(Options{Provider: &workspaceInspectLiveTestProvider{repoRoot: dir}, Version: "5.0.0-test"})

	rec := workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/epochs")
	if rec.Code != http.StatusOK {
		t.Fatalf("epochs: %d %s", rec.Code, rec.Body.String())
	}
	var idx manifold.WorkspaceEpochIndexResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &idx); err != nil {
		t.Fatal(err)
	}
	if idx.HeadSHA != head || idx.EpochCount == 0 || len(idx.Contributions) != 3 {
		t.Fatalf("unexpected live index: head=%s epochs=%d contribs=%d", idx.HeadSHA, idx.EpochCount, len(idx.Contributions))
	}

	rec = workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/epoch?epoch_id="+idx.Epochs[0].EpochID)
	if rec.Code != http.StatusOK {
		t.Fatalf("epoch: %d %s", rec.Code, rec.Body.String())
	}
	if rec := workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/epoch?epoch_id=epoch_repo_77_aaaaaaa_bbbbbbb"); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown epoch, got %d", rec.Code)
	}

	rec = workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/source?path=internal/core/hello.go&line=2")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "func Hello") {
		t.Fatalf("source: %d %s", rec.Code, rec.Body.String())
	}
	if rec := workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/source?path=internal/core/core.go"); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for path removed at HEAD, got %d", rec.Code)
	}
	rec = workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/diff?sha="+head[:12])
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "rename") {
		t.Fatalf("diff: %d %s", rec.Code, rec.Body.String())
	}
	if rec := workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/diff?sha=0000000000000000000000000000000000000000"); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown sha, got %d", rec.Code)
	}
	rec = workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/symbols?path=internal/core/hello.go&rev="+head)
	if rec.Code != http.StatusOK {
		t.Fatalf("symbols: %d %s", rec.Code, rec.Body.String())
	}
	var syms manifold.WorkspaceSymbolsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &syms); err != nil || len(syms.Symbols) != 1 || syms.Symbols[0].Name != "Hello" || syms.Symbols[0].Line != 3 {
		t.Fatalf("unexpected symbols: %+v err=%v", syms, err)
	}

	if st := runCapsulesHandlerTestGit(t, dir, "status", "--porcelain"); st != "" {
		t.Fatalf("expected clean worktree, got %q", st)
	}
}

func TestCodebaseDiffAmbiguousAndPagedContinuationHTTP8And9(t *testing.T) {
	manifold.ResetCodebaseCaches()
	manifold.ResetWorkspaceInspectCaches()

	dir := t.TempDir()
	runCapsulesHandlerTestGit(t, dir, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.invalid/httpdiff\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var baseLarge strings.Builder
	for i := 1; i <= 215; i++ {
		baseLarge.WriteString("base_line_" + strconv.Itoa(i) + "\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "a_large.txt"), []byte(baseLarge.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "z_target.go"), []byte("package main\nconst V = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runCapsulesHandlerTestGit(t, dir, "add", "-A")
	runCapsulesHandlerTestGit(t, dir, "commit", "-m", "base")

	var nextLarge strings.Builder
	for i := 1; i <= 215; i++ {
		nextLarge.WriteString("next_line_" + strconv.Itoa(i) + "\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "a_large.txt"), []byte(nextLarge.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "z_target.go"), []byte("package main\nconst V = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runCapsulesHandlerTestGit(t, dir, "add", "-A")
	runCapsulesHandlerTestGit(t, dir, "commit", "-m", "large update before target")
	head := strings.TrimSpace(runCapsulesHandlerTestGit(t, dir, "rev-parse", "HEAD"))

	h := NewHandler(Options{Provider: &workspaceInspectLiveTestProvider{repoRoot: dir}})

	// Page 0 returns next_offset=200 and truncated=true.
	rec0 := workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/diff?sha="+head+"&offset=0")
	if rec0.Code != http.StatusOK {
		t.Fatalf("page 0: %d %s", rec0.Code, rec0.Body.String())
	}
	var p0 manifold.WorkspaceDiffResponse
	if err := json.Unmarshal(rec0.Body.Bytes(), &p0); err != nil {
		t.Fatal(err)
	}
	if !p0.Truncated || p0.NextOffset == nil || *p0.NextOffset != 200 {
		t.Fatalf("expected truncated=true next_offset=200, got %+v", p0)
	}

	// Page 200 preserves continuation coordinates including hunk header and paths.
	rec1 := workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/diff?sha="+head+"&offset=200")
	if rec1.Code != http.StatusOK {
		t.Fatalf("page 200: %d %s", rec1.Code, rec1.Body.String())
	}
	var p1 manifold.WorkspaceDiffResponse
	if err := json.Unmarshal(rec1.Body.Bytes(), &p1); err != nil {
		t.Fatal(err)
	}
	if p1.OldLine < 1 || p1.NewLine < 1 || p1.OldPath != "a_large.txt" || p1.NewPath != "a_large.txt" || !strings.HasPrefix(p1.Hunk, "@@ ") {
		t.Fatalf("page 200 lost continuation metadata: %+v", p1)
	}

	// Ambiguous abbreviation MUST return HTTP 409 ambiguous_revision.
	prefix := head[:8]
	tail := strings.Repeat("a", 32)
	if head[8:] == tail {
		tail = strings.Repeat("b", 32)
	}
	ambPath := filepath.Join(dir, ".git", "objects", prefix[:2], prefix[2:]+tail)
	if err := os.MkdirAll(filepath.Dir(ambPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ambPath, []byte("amb"), 0o644); err != nil {
		t.Fatal(err)
	}
	recAmb := workspaceInspectDo(t, h, http.MethodGet, "/api/codebase/v1/diff?sha="+prefix)
	if recAmb.Code != http.StatusConflict || !strings.Contains(recAmb.Body.String(), "ambiguous_revision") {
		t.Fatalf("expected HTTP 409 ambiguous_revision, got %d %s", recAmb.Code, recAmb.Body.String())
	}
}
