package localgit

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func runWorkspaceObsTestGit(t *testing.T, dir string, args ...string) string {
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
		t.Fatalf("git %s in %s failed: %v\n%s", strings.Join(args, " "), dir, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

type threeWayFixture struct {
	repoDir       string
	worktreeDir   string
	mergeBaseSHA  string
	mergeBaseTree string
	remoteMainSHA string
	remoteTree    string
	localMainSHA  string
	localTree     string
	workHeadSHA   string
}

func buildThreeWayLinkedWorktree(t *testing.T) threeWayFixture {
	t.Helper()
	tmp := t.TempDir()
	bareDir := filepath.Join(tmp, "origin.git")
	repoDir := filepath.Join(tmp, "repo")
	peerDir := filepath.Join(tmp, "peer")
	wtDir := filepath.Join(tmp, "wt-live")

	runWorkspaceObsTestGit(t, tmp, "init", "--bare", bareDir)
	runWorkspaceObsTestGit(t, tmp, "init", "-b", "main", repoDir)
	runWorkspaceObsTestGit(t, repoDir, "remote", "add", "origin", bareDir)

	writeTestFile(t, filepath.Join(repoDir, "README.md"), "# darkmatter fixture\n")
	writeTestFile(t, filepath.Join(repoDir, "internal/store/retention.go"), "package store\n\nfunc Retain() int { return 7 }\n")
	runWorkspaceObsTestGit(t, repoDir, "add", ".")
	runWorkspaceObsTestGit(t, repoDir, "commit", "-m", "base commit")
	runWorkspaceObsTestGit(t, repoDir, "push", "-u", "origin", "main")
	mergeBaseSHA := runWorkspaceObsTestGit(t, repoDir, "rev-parse", "HEAD")
	mergeBaseTree := runWorkspaceObsTestGit(t, repoDir, "rev-parse", "HEAD^{tree}")

	runWorkspaceObsTestGit(t, repoDir, "worktree", "add", "-b", "agent/dm4/live-delivery", wtDir, mergeBaseSHA)

	runWorkspaceObsTestGit(t, tmp, "clone", bareDir, peerDir)
	writeTestFile(t, filepath.Join(peerDir, "docs/remote_only.md"), "remote main advance\n")
	runWorkspaceObsTestGit(t, peerDir, "add", ".")
	runWorkspaceObsTestGit(t, peerDir, "commit", "-m", "remote main commit")
	runWorkspaceObsTestGit(t, peerDir, "push", "origin", "main")
	runWorkspaceObsTestGit(t, repoDir, "fetch", "origin")
	remoteMainSHA := runWorkspaceObsTestGit(t, repoDir, "rev-parse", "refs/remotes/origin/main")
	remoteTree := runWorkspaceObsTestGit(t, repoDir, "rev-parse", "refs/remotes/origin/main^{tree}")

	writeTestFile(t, filepath.Join(repoDir, "docs/local_only.md"), "local main advance\n")
	runWorkspaceObsTestGit(t, repoDir, "add", ".")
	runWorkspaceObsTestGit(t, repoDir, "commit", "-m", "local main commit")
	localMainSHA := runWorkspaceObsTestGit(t, repoDir, "rev-parse", "refs/heads/main")
	localTree := runWorkspaceObsTestGit(t, repoDir, "rev-parse", "refs/heads/main^{tree}")

	writeTestFile(t, filepath.Join(wtDir, "internal/store/retention.go"), "package store\n\nfunc Retain() int { return 14 }\n")
	runWorkspaceObsTestGit(t, wtDir, "add", "internal/store/retention.go")
	runWorkspaceObsTestGit(t, wtDir, "commit", "-m", "worktree committed change")
	workHeadSHA := runWorkspaceObsTestGit(t, wtDir, "rev-parse", "HEAD")

	writeTestFile(t, filepath.Join(wtDir, "internal/server/capsules_route.go"), "package server\n\nconst Route = \"/api/v1/evolution-capsules\"\n")
	runWorkspaceObsTestGit(t, wtDir, "add", "internal/server/capsules_route.go")

	writeTestFile(t, filepath.Join(wtDir, "internal/store/retention.go"), "package store\n\nfunc Retain() int { return 30 }\n// live unstaged edit\n")

	writeTestFile(t, filepath.Join(wtDir, "web/untracked_panel.js"), "export const livePanel = true;\n")

	return threeWayFixture{
		repoDir:       repoDir,
		worktreeDir:   wtDir,
		mergeBaseSHA:  mergeBaseSHA,
		mergeBaseTree: mergeBaseTree,
		remoteMainSHA: remoteMainSHA,
		remoteTree:    remoteTree,
		localMainSHA:  localMainSHA,
		localTree:     localTree,
		workHeadSHA:   workHeadSHA,
	}
}

func snapshotDirState(t *testing.T, dir string) map[string]string {
	t.Helper()
	state := map[string]string{}
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		state[rel] = info.Mode().String() + ":" + info.ModTime().UTC().Format("20060102150405.000000000")
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return state
}

func TestObserveLiveWorkspaceThreeWaySeparationAndZeroMutation(t *testing.T) {
	fix := buildThreeWayLinkedWorktree(t)

	if fix.localMainSHA == fix.remoteMainSHA || fix.localMainSHA == fix.mergeBaseSHA || fix.remoteMainSHA == fix.mergeBaseSHA {
		t.Fatalf("expected 3 distinct baseline SHAs: local=%s remote=%s mb=%s", fix.localMainSHA, fix.remoteMainSHA, fix.mergeBaseSHA)
	}
	if fix.localTree == fix.remoteTree || fix.localTree == fix.mergeBaseTree || fix.remoteTree == fix.mergeBaseTree {
		t.Fatalf("expected 3 distinct tree SHAs: local=%s remote=%s mb=%s", fix.localTree, fix.remoteTree, fix.mergeBaseTree)
	}

	paths, err := Resolve(fix.worktreeDir)
	if err != nil {
		t.Fatalf("Resolve linked worktree: %v", err)
	}
	beforePorcelain := runWorkspaceObsTestGit(t, fix.worktreeDir, "status", "--porcelain=v1", "-uall")
	beforeCommon := snapshotDirState(t, paths.CommonDir)
	beforeWorkGit := snapshotDirState(t, paths.GitDir)

	obs, err := ObserveLiveWorkspace(context.Background(), fix.worktreeDir, "")
	if err != nil {
		t.Fatalf("ObserveLiveWorkspace default: %v", err)
	}
	if obs.ObservationConsistency != ConsistencyConsistent || obs.Freshness != FreshnessLive {
		t.Fatalf("expected consistent/live observation, got %s/%s (%s)", obs.ObservationConsistency, obs.Freshness, obs.ConsistencyReason)
	}
	if obs.Baseline.Role != BaselineRoleRemoteTracking || obs.Baseline.Ref != "refs/remotes/origin/main" ||
		obs.Baseline.CommitSHA != fix.remoteMainSHA || obs.Baseline.TreeSHA != fix.remoteTree || obs.Baseline.ExplicitSelection {
		t.Fatalf("unexpected default pinned baseline: %+v", obs.Baseline)
	}
	if !obs.Baseline.RefSeparationDistinct {
		t.Fatal("expected RefSeparationDistinct == true when local, remote, and merge-base differ")
	}
	if obs.Baseline.LocalBase == nil || obs.Baseline.LocalBase.CommitSHA != fix.localMainSHA || obs.Baseline.LocalBase.TreeSHA != fix.localTree {
		t.Fatalf("unexpected local base candidate: %+v", obs.Baseline.LocalBase)
	}
	if obs.Baseline.RemoteTracking == nil || obs.Baseline.RemoteTracking.CommitSHA != fix.remoteMainSHA || obs.Baseline.RemoteTracking.TreeSHA != fix.remoteTree {
		t.Fatalf("unexpected remote tracking candidate: %+v", obs.Baseline.RemoteTracking)
	}
	if obs.Baseline.MergeBase == nil || obs.Baseline.MergeBase.CommitSHA != fix.mergeBaseSHA || obs.Baseline.MergeBase.TreeSHA != fix.mergeBaseTree {
		t.Fatalf("unexpected merge-base candidate: %+v", obs.Baseline.MergeBase)
	}

	if !obs.Workspace.IsLinkedWorktree || obs.Workspace.Branch != "agent/dm4/live-delivery" || obs.Workspace.HeadSHA != fix.workHeadSHA || !obs.Workspace.Dirty {
		t.Fatalf("unexpected live workspace state: %+v", obs.Workspace)
	}
	if obs.Workspace.StagedCount != 1 || obs.Workspace.UnstagedCount != 1 || obs.Workspace.UntrackedCount != 1 {
		t.Fatalf("expected staged=1 unstaged=1 untracked=1, got %+v", obs.Workspace)
	}

	byPath := map[string]WorkspaceFileChange{}
	for _, ch := range obs.Workspace.Changes {
		byPath[ch.Path] = ch
	}
	if ch := byPath["internal/server/capsules_route.go"]; !ch.Staged || !slices.Contains(ch.States, "staged") || ch.ContentDigest == "" {
		t.Fatalf("expected staged file with digest: %+v", ch)
	}
	if ch := byPath["internal/store/retention.go"]; !ch.Unstaged || !ch.InCommittedDiff || !slices.Contains(ch.States, "unstaged") || !slices.Contains(ch.States, "committed_ahead") {
		t.Fatalf("expected committed+unstaged file: %+v", ch)
	}
	if ch := byPath["web/untracked_panel.js"]; !ch.Untracked || ch.ChangeKind != "untracked" || ch.Additions != 1 || ch.ContentDigest == "" {
		t.Fatalf("expected untracked file with line count and digest: %+v", ch)
	}

	obsLocal, err := ObserveLiveWorkspace(context.Background(), fix.worktreeDir, BaselineRoleLocalBase)
	if err != nil {
		t.Fatalf("ObserveLiveWorkspace local_base: %v", err)
	}
	if obsLocal.Baseline.Role != BaselineRoleLocalBase || obsLocal.Baseline.CommitSHA != fix.localMainSHA || obsLocal.Baseline.TreeSHA != fix.localTree || !obsLocal.Baseline.ExplicitSelection {
		t.Fatalf("unexpected local_base selection: %+v", obsLocal.Baseline)
	}

	obsMB, err := ObserveLiveWorkspace(context.Background(), fix.worktreeDir, BaselineRoleMergeBase)
	if err != nil {
		t.Fatalf("ObserveLiveWorkspace merge_base: %v", err)
	}
	if obsMB.Baseline.Role != BaselineRoleMergeBase || obsMB.Baseline.CommitSHA != fix.mergeBaseSHA || obsMB.Baseline.TreeSHA != fix.mergeBaseTree {
		t.Fatalf("unexpected merge_base selection: %+v", obsMB.Baseline)
	}
	if obsMB.Workspace.WorkspaceDigest == obs.Workspace.WorkspaceDigest {
		t.Fatal("expected switching pinned baseline to change WorkspaceDigest")
	}

	obsExplicit, err := ObserveLiveWorkspace(context.Background(), fix.worktreeDir, fix.mergeBaseSHA)
	if err != nil {
		t.Fatalf("ObserveLiveWorkspace explicit SHA: %v", err)
	}
	if obsExplicit.Baseline.Role != BaselineRoleExplicitRef || obsExplicit.Baseline.CommitSHA != fix.mergeBaseSHA || obsExplicit.Baseline.TreeSHA != fix.mergeBaseTree {
		t.Fatalf("unexpected explicit SHA baseline: %+v", obsExplicit.Baseline)
	}

	if _, err := ObserveLiveWorkspace(context.Background(), fix.worktreeDir, "--exec=evil"); !errors.Is(err, ErrInvalidBaselineRef) {
		t.Fatalf("expected ErrInvalidBaselineRef, got %v", err)
	}
	if _, err := ObserveLiveWorkspace(context.Background(), fix.worktreeDir, "refs/heads/nonexistent-branch"); !errors.Is(err, ErrBaselineNotFound) {
		t.Fatalf("expected ErrBaselineNotFound, got %v", err)
	}

	afterCommon := snapshotDirState(t, paths.CommonDir)
	afterWorkGit := snapshotDirState(t, paths.GitDir)
	for k, v := range afterCommon {
		if beforeCommon[k] != v {
			t.Fatalf("common git dir mutated entry %s: before=%s after=%s", k, beforeCommon[k], v)
		}
	}
	for k, v := range afterWorkGit {
		if beforeWorkGit[k] != v {
			t.Fatalf("worktree git dir mutated entry %s: before=%s after=%s", k, beforeWorkGit[k], v)
		}
	}
	afterPorcelain := runWorkspaceObsTestGit(t, fix.worktreeDir, "status", "--porcelain=v1", "-uall")
	if beforePorcelain != afterPorcelain {
		t.Fatalf("porcelain status mutated:\nbefore:\n%s\nafter:\n%s", beforePorcelain, afterPorcelain)
	}

	writeTestFile(t, filepath.Join(fix.worktreeDir, "web/untracked_panel.js"), "export const livePanel = 'updated';\n")
	obsUpdated, err := ObserveLiveWorkspace(context.Background(), fix.worktreeDir, "")
	if err != nil {
		t.Fatalf("ObserveLiveWorkspace after untracked edit: %v", err)
	}
	if obsUpdated.Workspace.WorkspaceDigest == obs.Workspace.WorkspaceDigest {
		t.Fatal("expected live untracked edit to invalidate WorkspaceDigest immediately")
	}
}

func TestObserveLiveWorkspaceDetectsNonAtomicDrift(t *testing.T) {
	fix := buildThreeWayLinkedWorktree(t)

	prevHook := testHookAfterPreProbe
	defer func() { testHookAfterPreProbe = prevHook }()
	testHookAfterPreProbe = func() {

		writeTestFile(t, filepath.Join(fix.worktreeDir, "web/concurrent.js"), "export const race = 1;\n")
		runWorkspaceObsTestGit(t, fix.worktreeDir, "add", "web/concurrent.js")
		runWorkspaceObsTestGit(t, fix.worktreeDir, "commit", "-m", "concurrent mid-scan commit")
	}

	obs, err := ObserveLiveWorkspace(context.Background(), fix.worktreeDir, "")
	if err != nil {
		t.Fatalf("ObserveLiveWorkspace during concurrent drift: %v", err)
	}
	if obs.ObservationConsistency != ConsistencyNonAtomicDrift {
		t.Fatalf("expected non_atomic_drift, got %s", obs.ObservationConsistency)
	}
	if obs.Freshness != FreshnessStale {
		t.Fatalf("expected stale freshness on non_atomic_drift, got %s", obs.Freshness)
	}
	if obs.ConsistencyReason == "" {
		t.Fatal("expected descriptive consistency_reason on non_atomic_drift")
	}
}

func TestValidateBaselineRef(t *testing.T) {
	valid := []string{"", "main", "origin/main", "refs/heads/main", "refs/remotes/origin/main", "local_base", "remote_tracking", "merge_base", "deadbeef", "v4.4.1"}
	for _, ref := range valid {
		if !ValidateBaselineRef(ref) {
			t.Errorf("expected valid baseline ref %q", ref)
		}
	}
	invalid := []string{"-flag", "--upload-pack=sh", "../etc/passwd", "main..HEAD", "HEAD@{0}", "bad ref", "a~1", "a^2", "refs/heads/foo.lock", "bad:ref", "bad*ref"}
	for _, ref := range invalid {
		if ValidateBaselineRef(ref) {
			t.Errorf("expected invalid baseline ref %q", ref)
		}
	}
}
