package manifold

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func buildWorkspaceInspectRepo(t *testing.T) (dir string, shas []string) {
	t.Helper()
	ResetCodebaseCaches()
	ResetWorkspaceInspectCaches()
	dir = initTempGitRepo(t)

	writeAnchorTestFile(t, dir, "go.mod", "module example.com/demo\n\ngo 1.22\n")
	writeAnchorTestFile(t, dir, "internal/core/core.go", "package core\n\n// HelloCore greets.\nfunc HelloCore() string { return \"ok\" }\n\nfunc helper() {}\n\ntype Engine struct{}\n")
	shas = append(shas, commitAll(t, dir, "Pre-Decapod initial source"))

	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, ".decapod/managed/specs/INTENT.md", "# Intent\n\n## Scope\n")
	shas = append(shas, commitAll(t, dir, "Initialize Decapod governance"))

	writeAnchorTestFile(t, dir, "internal/api/api.go", "package api\n\nimport \"example.com/demo/internal/core\"\n\nfunc Call() string { return core.HelloCore() }\n")
	writeAnchorTestFile(t, dir, ".decapod/governance.json", "{}\n")
	runGitCmd(t, dir, "add", "-A")
	runGitCmd(t, dir, "commit", "-m", "Add API layer (#12)", "-m", "Task todo_abcdef1234\n\nDecapod-Checkpoint: {\"change_id\":\"chg_api_layer\",\"id\":\"cp1\"}")
	shas = append(shas, strings.TrimSpace(runGitCmd(t, dir, "rev-parse", "HEAD")))

	runGitCmd(t, dir, "mv", "internal/api/api.go", "internal/api/handlers.go")
	shas = append(shas, commitAll(t, dir, "Rename api file"))

	writeAnchorTestFile(t, dir, "web/app.js", "export function boot() {}\nclass Widget {}\nexport const VERSION = 1\n")
	shas = append(shas, commitAll(t, dir, "Add web shell"))
	return dir, shas
}

func TestWorkspaceEpochIndexAndDetail(t *testing.T) {
	dir, shas := buildWorkspaceInspectRepo(t)
	ctx := context.Background()
	head := shas[len(shas)-1]

	idx, err := BuildWorkspaceEpochIndex(ctx, WorkspaceEpochOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("BuildWorkspaceEpochIndex: %v", err)
	}
	if idx.SchemaVersion != WorkspaceEpochsSchemaVersion || idx.HeadSHA != head || idx.HeadShort != head[:8] {
		t.Fatalf("unexpected header: %+v", idx)
	}
	if idx.AnchorSHA == nil || idx.Anchor == nil || *idx.AnchorSHA != shas[1] || !idx.AnchorIncluded {
		t.Fatalf("expected anchor %s, got %+v", shas[1], idx.AnchorSHA)
	}

	if idx.TotalGovernedCommitsExact != 4 || idx.TotalIndexedCommits != 4 || idx.CoverageRatio != 1 {
		t.Fatalf("unexpected counts exact=%d indexed=%d ratio=%v", idx.TotalGovernedCommitsExact, idx.TotalIndexedCommits, idx.CoverageRatio)
	}
	if idx.EpochCount != len(idx.Epochs) || idx.EpochCount != 4 {
		t.Fatalf("expected 4 epochs, got %d", idx.EpochCount)
	}
	e0 := idx.Epochs[0]
	if !e0.ContainsAnchor || e0.FromSHA != shas[1] || !strings.HasPrefix(e0.EpochID, "epoch_repo_01_") || !strings.HasPrefix(e0.Label, "E01 · ") || !e0.TouchesSpecs {
		t.Fatalf("unexpected first epoch: %+v", e0)
	}
	e1 := idx.Epochs[1]
	if e1.CheckpointCount != 1 || e1.EpistemicClass != "checkpoint_trailer_observed" || e1.GovernanceClockLatest != nil || !e1.TouchesGovernance {
		t.Fatalf("unexpected checkpoint epoch: %+v", e1)
	}
	if len(e1.TopComponents) == 0 || len(e1.ComponentIDs) != len(e1.TopComponents) {
		t.Fatalf("expected component impact in epoch 2: %+v", e1)
	}

	if len(idx.Contributions) != 5 {
		t.Fatalf("expected 5 contribution units, got %d", len(idx.Contributions))
	}
	var cpUnit, renameUnit *WorkspaceContribution
	for i := range idx.Contributions {
		u := &idx.Contributions[i]
		if !strings.HasPrefix(u.ID, "contrib_repo_") {
			t.Fatalf("bad unit id %s", u.ID)
		}
		if u.ChangeID != nil && *u.ChangeID == "chg_api_layer" {
			cpUnit = u
		}
		if u.HasRenameOrSplit {
			renameUnit = u
		}
	}
	if cpUnit == nil || cpUnit.CheckpointCount != 1 || cpUnit.PRNumber == nil || *cpUnit.PRNumber != 12 || cpUnit.TaskID == nil || *cpUnit.TaskID != "todo_abcdef1234" || cpUnit.EpistemicClass != "checkpoint_trailer_observed" || cpUnit.GovernanceClock != nil {
		t.Fatalf("unexpected checkpoint unit: %+v", cpUnit)
	}
	if cpUnit.ParentSHA != shas[1] || cpUnit.TreeSHA != strings.TrimSpace(runGitCmd(t, dir, "rev-parse", shas[2]+"^{tree}")) {
		t.Fatal("indexed comparison differs from Git")
	}
	if cpUnit.SourceClock == "" || !strings.Contains(cpUnit.CoverageNote, "custody and governance time are unavailable") {
		t.Fatalf("checkpoint trailer must preserve the Git observation and disclose missing custody: %+v", cpUnit)
	}
	if renameUnit == nil || len(renameUnit.FilesChanged) != 1 || renameUnit.FilesChanged[0].Path != "internal/api/handlers.go" || !renameUnit.FilesChanged[0].Renamed || renameUnit.FilesChanged[0].ComponentID == nil {
		t.Fatalf("unexpected rename unit: %+v", renameUnit)
	}
	if idx.Contributions[0].IsPreDecapodAnchor || !idx.Contributions[1].IsPreDecapodAnchor {
		t.Fatalf("anchor flag mismatch")
	}

	fd, ok := idx.FileDetails["internal/core/core.go"]
	if !ok || fd.LOC == 0 || len(fd.Symbols) == 0 || fd.Symbols[0].Name != "HelloCore" || fd.Symbols[0].Line != 4 {
		t.Fatalf("unexpected file details: %+v (keys=%d)", fd, len(idx.FileDetails))
	}
	if idx.Coverage.ContributionUnits != 5 || idx.Coverage.EpochCount != 4 || !idx.Coverage.FullHistoryProgressivelyAccessible {
		t.Fatalf("unexpected coverage: %+v", idx.Coverage)
	}

	raw, _ := json.Marshal(idx)
	for _, k := range []string{`"epoch_id"`, `"top_components"`, `"governance_clock_latest"`, `"files_changed"`, `"file_details"`, `"anchor_sha"`, `"coverage_ratio"`} {
		if !strings.Contains(string(raw), k) {
			t.Fatalf("missing key %s", k)
		}
	}
	if strings.Contains(string(raw), "commits_meta") || strings.ContainsRune(string(raw), '\u2014') {
		t.Fatalf("unexpected payload content")
	}

	idx2, err := BuildWorkspaceEpochIndex(ctx, WorkspaceEpochOptions{RepoRoot: dir})
	if err != nil || idx2.Epochs[0].EpochID != e0.EpochID {
		t.Fatalf("cache repeat mismatch: %v", err)
	}

	detail, found, err := BuildWorkspaceEpochDetail(ctx, WorkspaceEpochOptions{RepoRoot: dir}, e1.EpochID)
	if err != nil || !found {
		t.Fatalf("detail: found=%v err=%v", found, err)
	}
	if detail.SchemaVersion != WorkspaceEpochDetailSchemaVersion || detail.TotalCommitsInEpoch != 1 || detail.BoundedSampled || len(detail.Contributions) != 1 || !strings.HasPrefix(detail.Contributions[0].ID, "ep02_repo_01_") {
		t.Fatalf("unexpected detail: %+v", detail)
	}
	arch := detail.ArchitectureTransformation
	if arch.SchemaVersion != WorkspaceEpochArchSchemaVersion || arch.RevisionSHA != shas[2] || arch.PrevRevisionSHA == nil || *arch.PrevRevisionSHA != shas[1] {
		t.Fatalf("unexpected arch header: %+v", arch)
	}
	api, ok := arch.ComponentStates["internal/api"]
	if !ok || api.Status != "born_in_epoch" || api.FilesAtEpoch != 1 || api.FilesAtPrev != 0 || api.AttributionClass != "checkpoint_trailer_observed" {
		t.Fatalf("unexpected internal/api state: %+v (states=%v)", api, arch.ComponentStates)
	}
	web, ok := arch.ComponentStates["web"]
	if !ok || web.Status != "absent_at_epoch" || web.AttributionClass != "absent_at_epoch" {
		t.Fatalf("unexpected web state: %+v", web)
	}
	core, ok := arch.ComponentStates["internal/core"]
	if !ok || core.Status != "preexisting_unchanged" || core.AttributionClass != "pre_window_baseline" {
		t.Fatalf("unexpected core state: %+v", core)
	}
	if arch.Summary.TotalHeadComponents != len(arch.ComponentStates) || arch.Summary.BornInEpoch < 1 || arch.Summary.AbsentAtEpoch < 1 {
		t.Fatalf("unexpected summary: %+v", arch.Summary)
	}

	if _, found, err := BuildWorkspaceEpochDetail(ctx, WorkspaceEpochOptions{RepoRoot: dir}, "epoch_repo_99_nope"); err != nil || found {
		t.Fatalf("expected not found, got found=%v err=%v", found, err)
	}
}

func TestWorkspaceSourceDiffSymbols(t *testing.T) {
	dir, shas := buildWorkspaceInspectRepo(t)
	ctx := context.Background()

	src, err := ReadWorkspaceSource(ctx, dir, "", "internal/core/core.go", 1)
	if err != nil {
		t.Fatalf("source: %v", err)
	}
	if src.Revision != shas[len(shas)-1] || src.StartLine != 1 || src.FocusLine != 1 || src.Truncated || src.TotalLines != 9 || !strings.Contains(src.Content, "func HelloCore") {
		t.Fatalf("unexpected source: %+v", src)
	}

	old, err := ReadWorkspaceSource(ctx, dir, shas[2], "internal/api/api.go", 20)
	if err != nil || old.Revision != shas[2] || old.FocusLine != 20 || old.StartLine != 1 || !strings.Contains(old.Content, "func Call") {
		t.Fatalf("historical source: %+v err=%v", old, err)
	}
	if _, err := ReadWorkspaceSource(ctx, dir, "HEAD", "internal/api/api.go", 1); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("expected not found for renamed path at HEAD, got %v", err)
	}
	if _, err := ReadWorkspaceSource(ctx, dir, "", "internal/core", 1); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("expected not found for tree path, got %v", err)
	}
	if _, err := ReadWorkspaceSource(ctx, dir, "deadbeefdeadbeef", "go.mod", 1); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("expected not found for unknown rev, got %v", err)
	}

	diff, err := ReadWorkspaceCommitDiff(ctx, dir, shas[3][:10])
	if err != nil || diff.SHA != shas[3] || diff.ParentSHA != shas[2] || !strings.Contains(diff.Diff, "rename") || diff.TotalLines == 0 || diff.Truncated {
		t.Fatalf("diff: %+v err=%v", diff, err)
	}
	if _, err := ReadWorkspaceCommitDiff(ctx, dir, "0000000000000000000000000000000000000000"); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("expected not found sha, got %v", err)
	}

	syms, err := ReadWorkspaceFileSymbols(ctx, dir, "", "web/app.js")
	if err != nil || syms.LOC != 4 || len(syms.Symbols) != 3 {
		t.Fatalf("symbols: %+v err=%v", syms, err)
	}
	if syms.Symbols[0].Kind != "function" || syms.Symbols[0].Visibility != "export" || syms.Symbols[1].Kind != "class" || syms.Symbols[1].Visibility != "internal" || syms.Symbols[2].Line != 3 {
		t.Fatalf("unexpected symbols: %+v", syms.Symbols)
	}
	goSyms, err := ReadWorkspaceFileSymbols(ctx, dir, "HEAD", "internal/core/core.go")
	if err != nil || len(goSyms.Symbols) != 3 || goSyms.Symbols[0].Kind != "func" || goSyms.Symbols[0].Visibility != "export" || goSyms.Symbols[2].Kind != "type" {
		t.Fatalf("go symbols: %+v err=%v", goSyms, err)
	}
}

func TestWorkspaceInspectValidation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	for _, p := range []string{"", "../etc/passwd", "a/../../b", "/etc/passwd", "a\x00b", "a\\b", "-rf", ":x", "a\nb", strings.Repeat("a", 2000)} {
		if _, err := ReadWorkspaceSource(ctx, dir, "", p, 1); !errors.Is(err, ErrWorkspaceInvalidPath) {
			t.Fatalf("path %q: expected invalid path, got %v", p, err)
		}
		if _, err := ReadWorkspaceFileSymbols(ctx, dir, "", p); !errors.Is(err, ErrWorkspaceInvalidPath) {
			t.Fatalf("symbols path %q: expected invalid path, got %v", p, err)
		}
	}
	for _, rev := range []string{"main", "HEAD~1", "--all", "abc..def", "zzzzzzz"} {
		if _, err := ReadWorkspaceSource(ctx, dir, rev, "go.mod", 1); !errors.Is(err, ErrWorkspaceInvalidRev) {
			t.Fatalf("rev %q: expected invalid rev, got %v", rev, err)
		}
	}
	for _, sha := range []string{"", "abc", "HEAD", "ABCDEF1234", "--stat", "deadbeef;rm", strings.Repeat("a", 41)} {
		if _, err := ReadWorkspaceCommitDiff(ctx, dir, sha); !errors.Is(err, ErrWorkspaceInvalidSHA) {
			t.Fatalf("sha %q: expected invalid sha, got %v", sha, err)
		}
	}
	if _, err := BuildWorkspaceEpochIndex(ctx, WorkspaceEpochOptions{RepoRoot: dir, PinnedHeadSHA: "--all"}); !errors.Is(err, ErrWorkspaceInvalidRev) {
		t.Fatalf("expected invalid pinned head, got %v", err)
	}
}

func TestImportPolicy(t *testing.T) {
	nodes := []CodebaseComponentNode{{ID: "a"}, {ID: "b"}}
	for _, kind := range []string{"", "spec_ref", "ci_validates", "infra_provisions", "unknown", "import"} {
		edges := []CodebaseDependencyEdge{{From: "a", To: "b", EdgeKind: kind}, {From: "b", To: "a", EdgeKind: kind}}
		code := computeStratumMetrics(nodes, edges, "code_graph", false)
		all := computeStratumMetrics(nodes, edges, "full_graph", true)
		if all.EDir != 2 || (code.EDir == 2) != (kind == "import") || (len(code.SCCs) > 0) != (kind == "import") {
			t.Errorf("kind %q import=%d all=%d", kind, code.EDir, all.EDir)
		}
	}
}

func TestDiffPaging(t *testing.T) {
	dir := initTempGitRepo(t)
	writeAnchorTestFile(t, dir, "z.js", "before\n")
	a := commitAll(t, dir, "base")
	writeAnchorTestFile(t, dir, "a.txt", strings.Repeat("x\n", 241))
	writeAnchorTestFile(t, dir, "z.js", "++after")
	b := commitAll(t, dir, "next")
	ctx := context.Background()
	root, e := ReadWorkspaceCommitDiff(ctx, dir, a)
	if e != nil || root.Comparison != "root" || root.ParentSHA != "" {
		t.Fatal(root, e)
	}
	first, e := ReadWorkspaceCommitDiff(ctx, dir, b)
	if e != nil || !first.Truncated || strings.Contains(first.Diff, "++after") {
		t.Fatal(e)
	}
	next, e := ReadWorkspaceDiffPage(ctx, dir, b, "", 200)
	if e != nil || next.NewLine < 1 || next.Truncated || !strings.Contains(next.Diff, "+++after") {
		t.Fatal(next, e)
	}
	focused, e := ReadWorkspaceDiffPage(ctx, dir, b, "z.js", 0)
	if e != nil || focused.ParentSHA != a || focused.Truncated || !strings.Contains(focused.Diff, "-before") || !strings.Contains(focused.Diff, "+++after") {
		t.Fatal(focused, e)
	}
}

func TestInventoryIndependentOfSymbols(t *testing.T) {
	dir, _ := buildWorkspaceInspectRepo(t)
	for i := 0; i < 140; i++ {
		writeAnchorTestFile(t, dir, "src/"+strconv.Itoa(100+i)+".mjs", "export const x=1")
	}
	writeAnchorTestFile(t, dir, "src/z.mjs", "x")
	rev := commitAll(t, dir, "late file")
	opts := ComponentDetailOptions{RepoRoot: dir, ComponentID: ComponentIDForPath("src/z.mjs"), Rev: rev, Inventory: true}
	a, err := BuildCodebaseComponentDetail(context.Background(), opts)
	if err != nil || len(a.Files) != 128 || a.NextPath == "" {
		t.Fatal(err, len(a.Files))
	}
	opts.After = a.NextPath
	b, err := BuildCodebaseComponentDetail(context.Background(), opts)
	if err != nil || len(b.Files) != 13 || b.Files[12].FilePath != "src/z.mjs" || b.NextPath != "" {
		t.Fatal(err, len(b.Files))
	}
}

func TestRecordedImportRequiresSyntax(t *testing.T) {
	files := map[string]bool{"src/Exporter.mjs": true, "other/Exporter.mjs": true}
	for _, tc := range []struct {
		line  string
		count int
	}{
		{"import { exportAudio } from './Exporter.mjs'", 1},
		{"const note = \"import { exportAudio } from './Exporter.mjs'\"", 0},
		{"// import './Exporter.mjs'", 0},
		{"const x=1 // require('./Exporter.mjs')", 0},
		{"const x = require('./Exporter.mjs')", 1},
		{"import('./Exporter.mjs')", 0},
	} {
		for _, from := range []string{"src/Book.mjs", "src/Interview.mjs"} {
			_, _, edges := extractJSTSSymbols(from, []string{tc.line}, files, nil, nil)
			if len(edges) != tc.count || (tc.count == 1 && edges[0].toFile != "src/Exporter.mjs") {
				t.Errorf("%s %q: %v", from, tc.line, edges)
			}
		}
	}
}

func TestFocusedRenamePreservesSides(t *testing.T) {
	dir := initTempGitRepo(t)
	const oldPath, newPath = "before file.txt", "after file.txt"
	lines := strings.Repeat("keep\n", 40)
	writeAnchorTestFile(t, dir, oldPath, lines+"before\n")
	commitAll(t, dir, "base")
	runGitCmd(t, dir, "mv", oldPath, newPath)
	writeAnchorTestFile(t, dir, newPath, lines+"after\n")
	writeAnchorTestFile(t, dir, "unrelated.txt", "unrelated\n")
	rev := commitAll(t, dir, "move and edit")
	for _, path := range []string{oldPath, newPath} {
		res, err := ReadWorkspaceDiffPage(context.Background(), dir, rev, path, 0)
		if err != nil || !strings.Contains(res.Diff, "rename from "+oldPath) || !strings.Contains(res.Diff, "rename to "+newPath) || !strings.Contains(res.Diff, "-before\n+after") || strings.Contains(res.Diff, "unrelated") {
			t.Errorf("selection %s lost rename or included unrelated content: %v %s", path, err, res.Diff)
		}
	}
}

func TestImportTargetBeyondSymbolPreview(t *testing.T) {
	dir, _ := buildWorkspaceInspectRepo(t)
	for i := 0; i < 82; i++ {
		writeAnchorTestFile(t, dir, "src/f"+strconv.Itoa(i)+".mjs", "export const x=1")
	}
	for _, name := range []string{"Book", "Interview"} {
		writeAnchorTestFile(t, dir, "src/"+name+".mjs", "import { exportAudio } from './z.mjs'\nexport const download = exportAudio")
	}
	writeAnchorTestFile(t, dir, "src/z.mjs", "export{}")
	rev := commitAll(t, dir, "target beyond declaration preview")
	detail, err := BuildCodebaseComponentDetail(context.Background(), ComponentDetailOptions{
		RepoRoot: dir, ComponentID: ComponentIDForPath("src/z.mjs"), Rev: rev,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Files) != maxComponentDetailFiles || detail.Coverage.TruncatedFiles != 5 {
		t.Fatalf("unexpected coverage %+v", detail.Coverage)
	}
	found := map[string]bool{}
	for _, link := range detail.FileEdges {
		if link.Kind == "static_import" && link.ToFile == "src/z.mjs" {
			found[link.FromFile] = true
		}
	}
	if len(found) != 2 || !found["src/Book.mjs"] || !found["src/Interview.mjs"] {
		t.Fatalf("import links: %v", found)
	}
}

func TestDiffIdentityAbbreviationMergeAndRoot8(t *testing.T) {
	dir := initTempGitRepo(t)
	ctx := context.Background()

	writeAnchorTestFile(t, dir, "pkg/target.go", "package pkg\n\nfunc Value() int { return 1 }\n")
	cRoot := commitAll(t, dir, "root commit")

	runGitCmd(t, dir, "checkout", "-b", "side")
	writeAnchorTestFile(t, dir, "pkg/side.go", "package pkg\n\nfunc Side() int { return 2 }\n")
	cSide := commitAll(t, dir, "side commit")

	runGitCmd(t, dir, "checkout", "main")
	writeAnchorTestFile(t, dir, "pkg/target.go", "package pkg\n\nfunc Value() int { return 3 }\n")
	cMain := commitAll(t, dir, "main update")

	runGitCmd(t, dir, "merge", "--no-ff", "side", "-m", "merge side into main")
	cMerge := strings.TrimSpace(runGitCmd(t, dir, "rev-parse", "HEAD"))

	// Root commit reports explicit root comparison and rejects non-existent parent.
	rootDiff, err := ReadWorkspaceDiffPageWithParent(ctx, dir, cRoot[:10], "", "", 0)
	if err != nil || rootDiff.SHA != cRoot || rootDiff.Comparison != "root" || rootDiff.ParentSHA != "" {
		t.Fatalf("root diff mismatch: err=%v resp=%+v", err, rootDiff)
	}
	if _, err := ReadWorkspaceDiffPageWithParent(ctx, dir, cRoot, cMain, "", 0); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("expected ErrWorkspaceNotFound for parent on root commit, got %v", err)
	}

	// Merge commit resolves unique abbreviated commit & parent SHAs cleanly for both parents.
	p1Diff, err := ReadWorkspaceDiffPageWithParent(ctx, dir, cMerge[:10], cMain[:10], "", 0)
	if err != nil || p1Diff.SHA != cMerge || p1Diff.ParentSHA != cMain || p1Diff.Comparison != "first_parent" {
		t.Fatalf("merge p1 diff mismatch: err=%v resp=%+v", err, p1Diff)
	}
	if !strings.Contains(p1Diff.Diff, "pkg/side.go") {
		t.Fatalf("expected p1 diff to show side.go, got:\n%s", p1Diff.Diff)
	}

	p2Diff, err := ReadWorkspaceDiffPageWithParent(ctx, dir, cMerge[:10], cSide[:10], "", 0)
	if err != nil || p2Diff.SHA != cMerge || p2Diff.ParentSHA != cSide || p2Diff.Comparison != "selected_parent" {
		t.Fatalf("merge p2 diff mismatch: err=%v resp=%+v", err, p2Diff)
	}
	if !strings.Contains(p2Diff.Diff, "return 3") {
		t.Fatalf("expected p2 diff to show main's target.go change, got:\n%s", p2Diff.Diff)
	}

	// Ambiguous abbreviation on either sha or parent MUST fail with ErrWorkspaceAmbiguousRevision.
	ambPrefix := cMerge[:8]
	fakeTail := strings.Repeat("f", 32)
	if cMerge[8:] == fakeTail {
		fakeTail = strings.Repeat("0", 32)
	}
	ambObjPath := filepath.Join(dir, ".git", "objects", ambPrefix[:2], ambPrefix[2:]+fakeTail)
	if err := os.MkdirAll(filepath.Dir(ambObjPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ambObjPath, []byte("ambiguous"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadWorkspaceDiffPageWithParent(ctx, dir, ambPrefix, "", "", 0); !errors.Is(err, ErrWorkspaceAmbiguousRevision) {
		t.Fatalf("expected ErrWorkspaceAmbiguousRevision for ambiguous sha %q, got %v", ambPrefix, err)
	}

	// Ambiguous parent abbreviation also returns ErrWorkspaceAmbiguousRevision.
	parentAmb := cSide[:8]
	parentTail := strings.Repeat("e", 32)
	if cSide[8:] == parentTail {
		parentTail = strings.Repeat("1", 32)
	}
	parentAmbPath := filepath.Join(dir, ".git", "objects", parentAmb[:2], parentAmb[2:]+parentTail)
	if err := os.MkdirAll(filepath.Dir(parentAmbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(parentAmbPath, []byte("ambiguous"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadWorkspaceDiffPageWithParent(ctx, dir, cMerge, parentAmb, "", 0); !errors.Is(err, ErrWorkspaceAmbiguousRevision) {
		t.Fatalf("expected ErrWorkspaceAmbiguousRevision for ambiguous parent %q, got %v", parentAmb, err)
	}
}

func TestDiffPagination200BoundarySplitHunkRenameNoNewlineAndLongLines9(t *testing.T) {
	dir := initTempGitRepo(t)
	ctx := context.Background()

	// Create base files: an early large file, a rename candidate, and a small target file without trailing newline.
	var baseLarge strings.Builder
	for i := 1; i <= 215; i++ {
		if i%17 == 0 {
			baseLarge.WriteString("\n") // blank line
		} else {
			baseLarge.WriteString("old_line_" + strconv.Itoa(i) + "\n")
		}
	}
	renameBase := "package m\n\n// Shared header lines for deterministic Git rename detection.\n" + strings.Repeat("const pad = 1\n", 12)
	writeAnchorTestFile(t, dir, "a_large.txt", baseLarge.String())
	writeAnchorTestFile(t, dir, "m_before.go", renameBase+"func OldName() string { return \"before\" }\n")
	writeAnchorTestFile(t, dir, "z_target.go", "package z\n\nconst Mode = \"old\"") // missing final newline
	baseSHA := commitAll(t, dir, "base")

	// Modify a_large.txt across >200 rows (including long line > 8 KiB, blank lines, split hunk across 199/200/201),
	// rename + edit m_before.go -> m_after.go, and edit z_target.go without trailing newline.
	var nextLarge strings.Builder
	longLine := "long_" + strings.Repeat("L", 9000)
	for i := 1; i <= 215; i++ {
		if i == 195 {
			nextLarge.WriteString(longLine + "\n")
		} else if i%17 == 0 {
			nextLarge.WriteString("\n")
		} else {
			nextLarge.WriteString("new_line_" + strconv.Itoa(i) + "\n")
		}
	}
	writeAnchorTestFile(t, dir, "a_large.txt", nextLarge.String())
	runGitCmd(t, dir, "mv", "m_before.go", "m_after.go")
	writeAnchorTestFile(t, dir, "m_after.go", renameBase+"func OldName() string { return \"after\" }\n")
	writeAnchorTestFile(t, dir, "z_target.go", "package z\n\nconst Mode = \"new\"") // still missing final newline
	nextSHA := commitAll(t, dir, "large change before small target")

	// Ground-truth full git diff-tree patch for exact coordinate comparison.
	rawGitDiff := strings.TrimSuffix(runGitCmd(t, dir, "-c", "core.quotePath=false", "diff-tree", "--root", "--no-commit-id", "-r", "--find-renames", "--unified=2", "--patch", "--no-ext-diff", "--no-textconv", "--no-color", baseSHA, nextSHA), "\n")
	gitLines := strings.Split(rawGitDiff, "\n")

	// Traverse page 0 -> page 200 -> page 400 -> page 200 -> page 0 (both directions!).
	p0, err := ReadWorkspaceDiffPage(ctx, dir, nextSHA, "", 0)
	if err != nil {
		t.Fatalf("page 0: %v", err)
	}
	if !p0.Truncated || p0.NextOffset == nil || *p0.NextOffset != 200 {
		t.Fatalf("expected truncated page 0 with next_offset=200, got truncated=%v next=%v", p0.Truncated, p0.NextOffset)
	}
	p0Lines := strings.Split(p0.Diff, "\n")
	if len(p0Lines) != 200 {
		t.Fatalf("expected 200 lines on page 0, got %d", len(p0Lines))
	}

	p200, err := ReadWorkspaceDiffPage(ctx, dir, nextSHA, "", 200)
	if err != nil {
		t.Fatalf("page 200: %v", err)
	}
	if p200.OldPath != "a_large.txt" || p200.NewPath != "a_large.txt" {
		t.Fatalf("page 200 lost split-hunk paths: old=%q new=%q", p200.OldPath, p200.NewPath)
	}
	if p200.OldLine <= 0 && p200.NewLine <= 0 {
		t.Fatalf("page 200 lost line coordinates: old=%d new=%d", p200.OldLine, p200.NewLine)
	}
	if !strings.HasPrefix(p200.Hunk, "@@ ") {
		t.Fatalf("page 200 lost split-hunk header continuation: hunk=%q", p200.Hunk)
	}
	p200Lines := strings.Split(p200.Diff, "\n")

	// Verify exact row continuity at 199 (index 198), 200 (index 199), and 201 (index 200) against Git.
	if p0Lines[198] != gitLines[198] || p0Lines[199] != gitLines[199] || p200Lines[0] != gitLines[200] {
		t.Fatalf("rows 199/200/201 diverged from git:\n199: %q vs %q\n200: %q vs %q\n201: %q vs %q",
			p0Lines[198], gitLines[198], p0Lines[199], gitLines[199], p200Lines[0], gitLines[200])
	}

	// Traverse remaining pages forward, then backward to page 0, collecting all lines and verifying 100% identity with Git.
	var reassembled []string
	for off := 0; off < p0.TotalLines; off += 200 {
		pg, pgErr := ReadWorkspaceDiffPage(ctx, dir, nextSHA, "", off)
		if pgErr != nil {
			t.Fatalf("forward page %d: %v", off, pgErr)
		}
		reassembled = append(reassembled, strings.Split(pg.Diff, "\n")...)
	}
	if strings.Join(reassembled, "\n") != rawGitDiff {
		t.Fatalf("reassembled paged diff did not match git ground truth (len %d vs %d)", len(reassembled), len(gitLines))
	}
	// Verify long line, blank line, missing final newline, rename, and z_target all survived intact.
	fullJoined := strings.Join(reassembled, "\n")
	for _, needle := range []string{longLine, "\\ No newline at end of file", "rename from m_before.go", "rename to m_after.go", "const Mode = \"new\""} {
		if !strings.Contains(fullJoined, needle) {
			t.Fatalf("reassembled diff missing expected content %q", needle[:minInt(len(needle), 40)])
		}
	}

	// Traverse backward (200 -> 0) and confirm identical deterministic results.
	p0Back, err := ReadWorkspaceDiffPage(ctx, dir, nextSHA, "", 0)
	if err != nil || p0Back.Diff != p0.Diff {
		t.Fatalf("backward return to page 0 diverged: err=%v", err)
	}

	// Direct focus on the small target file past the early 200+ row file succeeds in one page.
	targetDiff, err := ReadWorkspaceDiffPage(ctx, dir, nextSHA, "z_target.go", 0)
	if err != nil || targetDiff.Truncated || !strings.Contains(targetDiff.Diff, "const Mode = \"old\"") || !strings.Contains(targetDiff.Diff, "const Mode = \"new\"") {
		t.Fatalf("focused z_target.go diff failed: err=%v resp=%+v", err, targetDiff)
	}

	// Direct focus on renamed file from EITHER old or new path preserves both sides.
	for _, rp := range []string{"m_before.go", "m_after.go"} {
		rd, rErr := ReadWorkspaceDiffPage(ctx, dir, nextSHA, rp, 0)
		if rErr != nil || !strings.Contains(rd.Diff, "rename from m_before.go") || !strings.Contains(rd.Diff, "rename to m_after.go") {
			t.Fatalf("focused rename %q lost sides: err=%v diff=%s", rp, rErr, rd.Diff)
		}
	}

	// Unsupported binary/non-UTF-8 patch reports explicit Limit instead of corrupting output.
	writeAnchorTestFile(t, dir, "bad_utf8.txt", string([]byte{0xff, 0xfe, 0x00, 0x80, '\n'}))
	badSHA := commitAll(t, dir, "non-utf8 content")
	badDiff, err := ReadWorkspaceDiffPage(ctx, dir, badSHA, "", 0)
	if err != nil {
		t.Fatalf("non-utf8 diff returned hard error instead of explicit limit/binary handling: %v", err)
	}
	if badDiff.Limit == "" && !strings.Contains(badDiff.Diff, "Binary files") {
		t.Fatalf("expected explicit unsupported/binary indication, got %+v", badDiff)
	}
}
