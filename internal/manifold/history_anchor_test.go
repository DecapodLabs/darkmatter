package manifold

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func runGitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test Author",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test Author",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return string(out)
}

func writeAnchorTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func initTempGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGitCmd(t, dir, "init", "-b", "main")
	runGitCmd(t, dir, "config", "user.name", "Test Author")
	runGitCmd(t, dir, "config", "user.email", "test@example.com")
	return dir
}

func commitAll(t *testing.T, dir, msg string) string {
	t.Helper()
	runGitCmd(t, dir, "add", "-A")
	runGitCmd(t, dir, "commit", "-m", msg)
	out := runGitCmd(t, dir, "rev-parse", "HEAD")
	return out[:len(out)-1]
}

func TestCodebaseAnchorAndZeroTaskInvariance(t *testing.T) {
	ResetCodebaseCaches()
	dir := initTempGitRepo(t)
	ctx := context.Background()

	writeAnchorTestFile(t, dir, "go.mod", "module example.com/demo\n\ngo 1.22\n")
	writeAnchorTestFile(t, dir, "internal/core/core.go", "package core\n\nfunc HelloCore() string { return \"ok\" }\n")
	_ = commitAll(t, dir, "Pre-Decapod initial source")

	writeAnchorTestFile(t, dir, "internal/api/api.go", "package api\n\nimport \"example.com/demo/internal/core\"\n\nfunc Call() string { return core.HelloCore() }\n")
	_ = commitAll(t, dir, "Pre-Decapod add API layer")

	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	genesisSHA := commitAll(t, dir, "Initialize Decapod governance")

	writeAnchorTestFile(t, dir, "internal/adapter/adapter.go", "package adapter\n\nimport \"example.com/demo/internal/core\"\n\nfunc Adapt() string { return core.HelloCore() }\n")
	headSHA := commitAll(t, dir, "Add adapter module")

	anchor, governed, _, _, _, err := ResolveDecapodAnchor(ctx, dir, "")
	if err != nil {
		t.Fatalf("ResolveDecapodAnchor: %v", err)
	}
	if anchor.AnchorSHA != genesisSHA {
		t.Fatalf("expected anchor %s, got %s", genesisSHA, anchor.AnchorSHA)
	}
	if anchor.Confidence != "verifiable_init" || anchor.Basis != "decapod_config_toml" {
		t.Fatalf("unexpected anchor confidence/basis: %+v", anchor)
	}
	if anchor.PreDecapodCommitCount != 2 || anchor.GovernedCommitCount != 2 || len(governed) != 2 {
		t.Fatalf("expected 2 pre-Decapod and 2 governed commits, got pre=%d gov=%d len=%d", anchor.PreDecapodCommitCount, anchor.GovernedCommitCount, len(governed))
	}

	genMesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: "genesis"})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh genesis: %v", err)
	}
	if !genMesh.Revision.IsGenesis || !genMesh.Revision.HistoricalReadOnly {
		t.Fatalf("expected genesis historical read-only metadata: %+v", genMesh.Revision)
	}
	if len(genMesh.Components) < 3 {
		t.Fatalf("expected full preexisting source tree at genesis, got %d components", len(genMesh.Components))
	}
	for _, c := range genMesh.Components {
		if c.ChangeKind != "baseline" {
			t.Fatalf("expected genesis component %s to be labeled baseline, got %s", c.ID, c.ChangeKind)
		}
	}
	if len(genMesh.Edges) == 0 {
		t.Fatalf("expected static import edges in zero-task repo")
	}

	headMeshA, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: headSHA})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh headA: %v", err)
	}
	writeAnchorTestFile(t, dir, ".decapod/data/decapod.db", "fake mutated task db bytes 12345")
	headMeshB, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: headSHA})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh headB: %v", err)
	}
	if !headMeshB.CacheHit {
		t.Fatalf("expected tree_sha cache hit when only mutable .decapod/data changed")
	}
	if len(headMeshA.Components) != len(headMeshB.Components) || len(headMeshA.Edges) != len(headMeshB.Edges) {
		t.Fatalf("mutating task state must produce exact zero geometry delta")
	}

	cmpMesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: headSHA, CompareRev: genesisSHA})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh compare: %v", err)
	}
	foundAdded := false
	for _, c := range cmpMesh.Components {
		if c.ID == "internal/adapter" && c.ChangeKind == "added" {
			foundAdded = true
		}
	}
	if !foundAdded {
		t.Fatalf("expected internal/adapter marked added in Genesis->HEAD compare")
	}

	ch, err := BuildComponentHistory(ctx, ComponentHistoryOptions{RepoRoot: dir, ComponentID: "internal/adapter"})
	if err != nil {
		t.Fatalf("BuildComponentHistory: %v", err)
	}
	if ch.IntroducedRev == nil || ch.IntroducedRev.SHA != headSHA {
		t.Fatalf("expected internal/adapter introduced at %s, got %+v", headSHA, ch.IntroducedRev)
	}

	ovGen, err := BuildCodebaseGovernanceOverlay(ctx, dir, genesisSHA, headSHA)
	if err != nil {
		t.Fatalf("BuildCodebaseGovernanceOverlay: %v", err)
	}
	if ovGen.IsCurrentHead || ovGen.Status != "unlinked" {
		t.Fatalf("expected historical unlinked overlay when no governance.json existed at genesis, got %+v", ovGen)
	}
}

func TestCodebaseFullIntervalPaginationBeyond150Cap(t *testing.T) {
	ResetCodebaseCaches()
	dir := initTempGitRepo(t)
	ctx := context.Background()

	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, "internal/core/v.go", "package core\nconst V = 0\n")
	_ = commitAll(t, dir, "Genesis commit")

	var sha12 string
	for i := 1; i <= 165; i++ {
		writeAnchorTestFile(t, dir, "internal/core/v.go", fmt.Sprintf("package core\nconst V = %d\n", i))
		sha := commitAll(t, dir, fmt.Sprintf("Commit #%d", i))
		if i == 12 {
			sha12 = sha
		}
	}

	histPage1, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir, Limit: 80})
	if err != nil {
		t.Fatalf("BuildCodebaseHistory page1: %v", err)
	}
	if histPage1.TotalGovernedCommits != 166 {
		t.Fatalf("expected all 166 commits beyond 150 cap, got %d", histPage1.TotalGovernedCommits)
	}
	if !histPage1.HasMore || histPage1.NextCursor != "80" {
		t.Fatalf("expected paginated next_cursor=80, got hasMore=%v cursor=%q", histPage1.HasMore, histPage1.NextCursor)
	}
	histPage2, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir, Cursor: histPage1.NextCursor, Limit: 100})
	if err != nil {
		t.Fatalf("BuildCodebaseHistory page2: %v", err)
	}
	if len(histPage2.Commits) != 86 || histPage2.HasMore {
		t.Fatalf("expected remaining 86 commits on page 2, got %d hasMore=%v", len(histPage2.Commits), histPage2.HasMore)
	}

	oldMesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: sha12})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh old commit #12: %v", err)
	}
	if oldMesh.Revision.SHA != sha12 || oldMesh.Revision.Index != 12 {
		t.Fatalf("expected commit #12 reconstructed cleanly, got %+v", oldMesh.Revision)
	}
}

func TestCodebaseExactGitRenameAndMissingGovernedGenesis(t *testing.T) {
	ResetCodebaseCaches()
	dir := initTempGitRepo(t)
	ctx := context.Background()

	writeAnchorTestFile(t, dir, "internal/oldmod/service.go", "package oldmod\n\nfunc ServeAlphaRequest(x int) int {\n\treturn x * 2 + 1\n}\n")
	sha1 := commitAll(t, dir, "Initial ungoverned commit")

	if err := os.MkdirAll(filepath.Join(dir, "internal/newmod"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGitCmd(t, dir, "mv", "internal/oldmod/service.go", "internal/newmod/service.go")
	sha2 := commitAll(t, dir, "Relocate oldmod to newmod")

	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: sha2, CompareRev: sha1})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh rename: %v", err)
	}
	if mesh.Anchor.Confidence != "missing_governed_genesis" || mesh.Anchor.HistoryCompleteness != "missing_governed_genesis" {
		t.Fatalf("expected honest missing_governed_genesis disclosure, got %+v", mesh.Anchor)
	}
	foundRename := false
	for _, c := range mesh.Components {
		if c.ID == "internal/newmod" && c.ChangeKind == "renamed_exact_git" && c.CorrespondenceBasis == "git_rename_exact" {
			foundRename = true
		}
	}
	if !foundRename {
		t.Fatalf("expected internal/newmod classified as renamed_exact_git, got %+v", mesh.Components)
	}
}

func TestDirectedCycleBridgeEdgeBetweenDistinctSCCsNotInCycle(t *testing.T) {

	ids := []string{"a", "b", "c", "d", "e"}
	adj := map[string][]string{
		"a": {"b"},
		"b": {"a", "c"},
		"c": {"d"},
		"d": {"c"},
	}
	sccID := detectDirectedCycleNodes(ids, adj)
	if sccID["a"] <= 0 || sccID["a"] != sccID["b"] {
		t.Fatalf("expected a and b in same non-trivial SCC, got %+v", sccID)
	}
	if sccID["c"] <= 0 || sccID["c"] != sccID["d"] {
		t.Fatalf("expected c and d in same non-trivial SCC, got %+v", sccID)
	}
	if sccID["a"] == sccID["c"] {
		t.Fatalf("expected distinct SCC IDs for {a,b} and {c,d}, got %+v", sccID)
	}
	if sccID["e"] != 0 {
		t.Fatalf("expected isolated node e to have sccID 0, got %d", sccID["e"])
	}

	ResetCodebaseCaches()
	dir := initTempGitRepo(t)
	writeAnchorTestFile(t, dir, "go.mod", "module example.com/sccbridge\n\ngo 1.24\n")
	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, "internal/cyc1a/a.go", "package cyc1a\n\nimport _ \"example.com/sccbridge/internal/cyc1b\"\n")
	writeAnchorTestFile(t, dir, "internal/cyc1b/b.go", "package cyc1b\n\nimport (\n\t_ \"example.com/sccbridge/internal/cyc1a\"\n\t_ \"example.com/sccbridge/internal/cyc2a\"\n)\n")
	writeAnchorTestFile(t, dir, "internal/cyc2a/c.go", "package cyc2a\n\nimport _ \"example.com/sccbridge/internal/cyc2b\"\n")
	writeAnchorTestFile(t, dir, "internal/cyc2b/d.go", "package cyc2b\n\nimport _ \"example.com/sccbridge/internal/cyc2a\"\n")
	_ = commitAll(t, dir, "Two distinct SCCs linked by acyclic bridge")

	mesh, err := BuildCodebaseMesh(context.Background(), CodebaseMeshOptions{RepoRoot: dir, Rev: "HEAD"})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh: %v", err)
	}
	foundBridge := false
	intraCount := 0
	for _, ed := range mesh.Edges {
		if ed.From == "internal/cyc1b" && ed.To == "internal/cyc2a" {
			foundBridge = true
			if ed.InCycle {
				t.Fatalf("BUG-11 regression: acyclic bridge edge %s -> %s between distinct SCCs must have InCycle=false", ed.From, ed.To)
			}
		}
		if (ed.From == "internal/cyc1a" && ed.To == "internal/cyc1b") ||
			(ed.From == "internal/cyc1b" && ed.To == "internal/cyc1a") ||
			(ed.From == "internal/cyc2a" && ed.To == "internal/cyc2b") ||
			(ed.From == "internal/cyc2b" && ed.To == "internal/cyc2a") {
			intraCount++
			if !ed.InCycle {
				t.Fatalf("expected intra-SCC edge %s -> %s to have InCycle=true", ed.From, ed.To)
			}
		}
	}
	if !foundBridge || intraCount != 4 {
		t.Fatalf("expected bridge edge and 4 intra-SCC edges, foundBridge=%v intraCount=%d edges=%+v", foundBridge, intraCount, mesh.Edges)
	}
}

func TestValidateComponentParamRejectsLeadingDashAndEmergingWorkspacesSanitizesGitEnv(t *testing.T) {
	if ValidateComponentParam("-c") || ValidateComponentParam("--upload-pack=evil") || ValidateComponentParam(" -bad") {
		t.Fatalf("ValidateComponentParam must reject leading-dash flags")
	}
	if !ValidateComponentParam("internal/core") || !ValidateComponentParam("src/http_pool.rs") || !ValidateComponentParam("") {
		t.Fatalf("ValidateComponentParam rejected valid component ID")
	}

	dir := initTempGitRepo(t)
	writeAnchorTestFile(t, dir, "internal/core/core.go", "package core\nfunc A() {}\n")
	_ = commitAll(t, dir, "Initial commit")
	wsDir := filepath.Join(dir, ".decapod", "workspaces", "agent-test-ws")
	if err := os.MkdirAll(filepath.Dir(wsDir), 0o755); err != nil {
		t.Fatal(err)
	}
	runGitCmd(t, dir, "worktree", "add", "-b", "agent/test/ws", wsDir)
	writeAnchorTestFile(t, wsDir, "internal/core/core.go", "package core\nfunc A() {}\nfunc B() {}\n")

	t.Setenv("GIT_DIR", "/nonexistent/hostile/gitdir")
	t.Setenv("GIT_WORK_TREE", "/nonexistent/hostile/worktree")

	overlay := ReadEmergingWorkspaces(context.Background(), dir)
	if overlay == nil || len(overlay.Workspaces) != 1 || overlay.Workspaces[0].Branch != "agent/test/ws" {
		t.Fatalf("ReadEmergingWorkspaces failed under hostile ambient GIT_* env: %+v", overlay)
	}
}

func TestHistoricalPinCannotFallThroughToCurrentHead(t *testing.T) {
	ResetCodebaseCaches()
	dir := initTempGitRepo(t)
	ctx := context.Background()
	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, "note.txt", "before")
	first := commitAll(t, dir, "governed")
	writeAnchorTestFile(t, dir, "src/runtime.rs", "pub fn run() {}")
	writeAnchorTestFile(t, dir, "note.txt", "after")
	head := commitAll(t, dir, "runtime")
	if _, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"not-a-pin", "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"} {
		if _, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir, PinnedHeadSHA: bad}); err == nil {
			t.Errorf("missing pin %q reused history of %s", bad, head)
		}
		if _, _, _, _, _, err := ResolveDecapodAnchor(ctx, dir, bad); err == nil {
			t.Errorf("missing pin %q selected current anchor", bad)
		}
	}
	runGitCmd(t, dir, "update-ref", "refs/tags/"+first[:8], head)
	got, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir, PinnedHeadSHA: first[:8]})
	if err != nil || got.PinnedHeadSHA != first {
		t.Errorf("hex tag displaced historical commit: got %s err %v", got.PinnedHeadSHA, err)
	}
	source, err := ReadWorkspaceSource(ctx, dir, first[:8], "note.txt", 1)
	if err != nil || source.Revision != first || source.Content != "before" {
		t.Errorf("source selected %s %q err %v", source.Revision, source.Content, err)
	}
	diff, err := ReadWorkspaceDiffPage(ctx, dir, first[:8], "", 0)
	if err != nil || diff.SHA != first || diff.ParentSHA != "" {
		t.Errorf("diff selected %s err %v", diff.SHA, err)
	}
	if _, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir, PinnedHeadSHA: runGitCmd(t, dir, "rev-parse", first+"^{tree}")[:40]}); err == nil {
		t.Errorf("tree accepted as commit")
	}
	overlay, err := BuildCodebaseGovernanceOverlay(ctx, dir, first[:8], head)
	if err != nil || overlay.RevisionSHA != first || overlay.IsCurrentHead {
		t.Errorf("overlay followed tag: %s %v", overlay.RevisionSHA, err)
	}
	if _, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir, Cursor: "broken"}); err == nil {
		t.Error("invalid cursor replayed the first page")
	}
}

func TestHistoricalComponentMembershipSurvivesDeletion(t *testing.T) {
	ResetCodebaseCaches()
	dir := initTempGitRepo(t)
	ctx := context.Background()
	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, "src/demo/core/storage.rs", "pub fn store() {}")
	commitAll(t, dir, "only storage")
	files := []string{"src/demo/core/cloud_files.rs", "src/runtime.rs", "README.md", ":literal/module.go"}
	for _, file := range files {
		writeAnchorTestFile(t, dir, file, "first\n")
	}
	intro := commitAll(t, dir, "new components")
	for _, file := range files {
		if err := os.Remove(filepath.Join(dir, file)); err != nil {
			t.Fatal(err)
		}
	}
	removed := commitAll(t, dir, "retire components")
	writeAnchorTestFile(t, dir, "src/demo/core/storage.rs", "pub fn store() { }")
	writeAnchorTestFile(t, dir, "literal/module.go", "unrelated\n")
	commitAll(t, dir, "sibling only")
	for _, file := range files {
		id := ComponentIDForPath(file)
		got, err := BuildComponentHistory(ctx, ComponentHistoryOptions{RepoRoot: dir, ComponentID: id})
		if err != nil {
			t.Fatal(err)
		}
		if got.IntroducedRev == nil || got.IntroducedRev.SHA != intro || got.LastTransformedRev == nil || got.LastTransformedRev.SHA != removed || got.TransformCount != 2 {
			t.Errorf("%s: got introduction %+v, last %+v, count %d", id, got.IntroducedRev, got.LastTransformedRev, got.TransformCount)
		}
	}
}
