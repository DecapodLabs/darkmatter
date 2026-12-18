package manifold

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit1718Cmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	fullArgs := append([]string{"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false", "-c", "tag.forcesignannotated=false"}, args...)
	cmd := exec.Command("git", fullArgs...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Tester",
		"GIT_AUTHOR_EMAIL=tester@example.invalid",
		"GIT_COMMITTER_NAME=Tester",
		"GIT_COMMITTER_EMAIL=tester@example.invalid",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func write1718TestFile(t *testing.T, repo, rel, content string) {
	t.Helper()
	full := filepath.Join(repo, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func TestSourceBrowserAndTrackedDecapodContext17And18(t *testing.T) {
	repo := t.TempDir()
	runGit1718Cmd(t, repo, "init", "-b", "main")

	// Commit 1 (root): no .decapod tracked yet.
	write1718TestFile(t, repo, "pkg/core/alpha.go", "package core\n\nfunc Alpha() int { return 1 }\n")
	runGit1718Cmd(t, repo, "add", "-A")
	runGit1718Cmd(t, repo, "commit", "-m", "root commit without decapod")
	c1 := runGit1718Cmd(t, repo, "rev-parse", "HEAD")

	// Create untracked local .decapod/data/decapod.db on disk to verify it is NEVER treated as historical proof.
	write1718TestFile(t, repo, ".decapod/data/decapod.db", "UNTRACKED_LOCAL_DB_BYTES")

	ctx := context.Background()
	emptyCtx, err := ReadTrackedDecapodContext(ctx, repo, c1, "")
	if err != nil {
		t.Fatalf("ReadTrackedDecapodContext(c1): %v", err)
	}
	if emptyCtx.HasTrackedContext {
		t.Fatalf("expected HasTrackedContext=false on root without .decapod, got true")
	}
	if emptyCtx.EmptyReason == "" || !emptyCtx.UntrackedDBExcluded || emptyCtx.AuthoritativeForAuthorization {
		t.Fatalf("unexpected trust/empty fields: %+v", emptyCtx)
	}
	if emptyCtx.Comparison != "root" {
		t.Fatalf("expected comparison=root, got %q", emptyCtx.Comparison)
	}

	// Commit 2: add tracked .decapod/governance.json + spec + rename alpha.go -> beta.go.
	runGit1718Cmd(t, repo, "mv", "pkg/core/alpha.go", "pkg/core/beta.go")
	write1718TestFile(t, repo, ".decapod/managed/specs/INTENT.md", "# Intent\nTrack historical governance.\n")
	write1718TestFile(t, repo, ".decapod/governance.json", `{
  "plan": { "title": "Historical Context Plan", "state": "approved", "intent": "Compare tracked governance per commit" },
  "claims": [ { "id": "clm_1", "summary": "Tracked context isolated from local DB", "status": "verified" } ],
  "checkpoints": [ { "id": "cp_1", "summary": "Initial tracked checkpoint" } ],
  "trajectory": { "inspected_files": ["pkg/core/beta.go", "pkg/missing/gone.go"], "modified_files": ["pkg/core/beta.go"] }
}`)
	runGit1718Cmd(t, repo, "add", "-A")
	runGit1718Cmd(t, repo, "commit", "-m", "add tracked decapod context and rename alpha to beta")
	c2 := runGit1718Cmd(t, repo, "rev-parse", "HEAD")
	runGit1718Cmd(t, repo, "tag", "v0.1.0", c2)

	tracked2, err := ReadTrackedDecapodContext(ctx, repo, c2, "")
	if err != nil {
		t.Fatalf("ReadTrackedDecapodContext(c2): %v", err)
	}
	if !tracked2.HasTrackedContext || !tracked2.Plan.Present || !tracked2.Plan.Changed {
		t.Fatalf("expected tracked plan present+changed at c2, got %+v", tracked2.Plan)
	}
	if len(tracked2.Claims) != 1 || tracked2.Claims[0].Change != "added" {
		t.Fatalf("expected 1 added claim, got %+v", tracked2.Claims)
	}
	if len(tracked2.Checkpoints) != 1 || tracked2.Checkpoints[0].Change != "added" {
		t.Fatalf("expected 1 added checkpoint, got %+v", tracked2.Checkpoints)
	}
	foundBeta := false
	foundGone := false
	for _, rp := range tracked2.ResolvedPaths {
		if rp.Path == "pkg/core/beta.go" {
			foundBeta = true
			if !rp.ExistsAtRev || rp.RenamedFrom != "pkg/core/alpha.go" {
				t.Fatalf("expected beta.go exists_at_rev=true and renamed_from=pkg/core/alpha.go, got %+v", rp)
			}
		}
		if rp.Path == "pkg/missing/gone.go" {
			foundGone = true
			if rp.ExistsAtRev {
				t.Fatalf("expected gone.go exists_at_rev=false, got %+v", rp)
			}
		}
	}
	if !foundBeta || !foundGone {
		t.Fatalf("expected resolved paths for beta.go and gone.go, got %+v", tracked2.ResolvedPaths)
	}

	// Commit 3 on feature branch for multi-parent merge test.
	runGit1718Cmd(t, repo, "checkout", "-b", "feature/side", c2)
	write1718TestFile(t, repo, "pkg/side/side.go", "package side\n\nfunc Side() {}\n")
	runGit1718Cmd(t, repo, "add", "pkg/side/side.go")
	runGit1718Cmd(t, repo, "commit", "-m", "side branch change")
	cSide := runGit1718Cmd(t, repo, "rev-parse", "HEAD")

	// Commit 4 on main: malformed governance.json to verify fail-soft diagnostic.
	runGit1718Cmd(t, repo, "checkout", "main")
	write1718TestFile(t, repo, ".decapod/governance.json", "{ malformed json")
	runGit1718Cmd(t, repo, "add", ".decapod/governance.json")
	runGit1718Cmd(t, repo, "commit", "-m", "malformed governance json test")
	cMalformed := runGit1718Cmd(t, repo, "rev-parse", "HEAD")

	malCtx, err := ReadTrackedDecapodContext(ctx, repo, cMalformed, "")
	if err != nil {
		t.Fatalf("ReadTrackedDecapodContext(cMalformed): %v", err)
	}
	hasMalformedDiag := false
	for _, d := range malCtx.Diagnostics {
		if d.Malformed && d.Path == ".decapod/governance.json" {
			hasMalformedDiag = true
		}
	}
	if !hasMalformedDiag {
		t.Fatalf("expected malformed_json diagnostic, got %+v", malCtx.Diagnostics)
	}

	// Commit 5: merge feature/side into main (multi-parent merge commit).
	runGit1718Cmd(t, repo, "merge", "--no-ff", "feature/side", "-m", "merge feature/side")
	cMerge := runGit1718Cmd(t, repo, "rev-parse", "HEAD")

	// Multi-parent diff against Parent 2 (cSide) must report comparison=selected_parent.
	diffP2, err := ReadWorkspaceDiffPageWithParent(ctx, repo, cMerge, cSide, "", 0)
	if err != nil {
		t.Fatalf("ReadWorkspaceDiffPageWithParent(p2): %v", err)
	}
	if diffP2.Comparison != "selected_parent" || diffP2.ParentSHA != cSide || len(diffP2.Parents) != 2 {
		t.Fatalf("unexpected multi-parent diff response: comparison=%q parent=%q parents=%v", diffP2.Comparison, diffP2.ParentSHA, diffP2.Parents)
	}
	// Invalid parent SHA (c1 is not a direct parent of cMerge) must fail closed.
	if _, err := ReadWorkspaceDiffPageWithParent(ctx, repo, cMerge, c1, "", 0); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("expected ErrWorkspaceNotFound for non-parent SHA, got %v", err)
	}

	// Git refs, paged commits, strict commit lookup, and tree browsing including .decapod.
	refs, err := ReadWorkspaceGitRefs(ctx, repo)
	if err != nil {
		t.Fatalf("ReadWorkspaceGitRefs: %v", err)
	}
	if refs.DefaultBranch != "main" || refs.HeadSHA != cMerge || len(refs.Branches) < 2 || len(refs.Tags) != 1 {
		t.Fatalf("unexpected refs: %+v", refs)
	}

	page1, err := ReadWorkspaceGitCommits(ctx, repo, "main", 1, 2)
	if err != nil || len(page1.Commits) != 2 || !page1.HasMore || page1.NextPage != 2 {
		t.Fatalf("unexpected commits page 1: err=%v resp=%+v", err, page1)
	}
	page2, err := ReadWorkspaceGitCommits(ctx, repo, "main", 2, 2)
	if err != nil || len(page2.Commits) == 0 {
		t.Fatalf("unexpected commits page 2: err=%v resp=%+v", err, page2)
	}

	// Non-existent revision must fail closed without substituting another revision.
	if _, err := ReadWorkspaceGitCommit(ctx, repo, "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("expected ErrWorkspaceNotFound for missing SHA, got %v", err)
	}

	tree, err := ReadWorkspaceGitTree(ctx, repo, c2, ".decapod")
	if err != nil {
		t.Fatalf("ReadWorkspaceGitTree(.decapod): %v", err)
	}
	hasGovEntry := false
	for _, e := range tree.Entries {
		if e.Path == ".decapod/governance.json" {
			hasGovEntry = true
		}
	}
	if !hasGovEntry {
		t.Fatalf("expected .decapod/governance.json in tree at c2, got %+v", tree.Entries)
	}
}
