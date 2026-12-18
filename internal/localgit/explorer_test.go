package localgit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func runTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Test",
		"GIT_AUTHOR_EMAIL=test@decapodlabs.local",
		"GIT_COMMITTER_NAME=Darkmatter Test",
		"GIT_COMMITTER_EMAIL=test@decapodlabs.local",
		"GIT_TERMINAL_PROMPT=0",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func treeContentDigest(t *testing.T, root string) string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rErr := filepath.Rel(root, p)
		if rErr != nil {
			return rErr
		}
		if rel == "." {
			return nil
		}
		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, rel := range paths {
		full := filepath.Join(root, rel)
		info, lErr := os.Lstat(full)
		if lErr != nil {
			t.Fatalf("lstat %s: %v", full, lErr)
		}
		h.Write([]byte(rel))
		h.Write([]byte{0})
		h.Write([]byte(info.Mode().String()))
		h.Write([]byte{0})
		if info.Mode()&os.ModeSymlink != 0 {
			target, _ := os.Readlink(full)
			h.Write([]byte("symlink:" + target))
			h.Write([]byte{0})
			continue
		}
		if info.Mode().IsRegular() {
			f, oErr := os.Open(full)
			if oErr != nil {
				t.Fatalf("open %s: %v", full, oErr)
			}
			_, _ = io.Copy(h, f)
			f.Close()
			h.Write([]byte{0})
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func sha256FileHex(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func buildExplorerFixtureRepo(t *testing.T) (repoDir, wtDir, wtID, baselineSHA string) {
	t.Helper()
	tmp := t.TempDir()
	repoDir = filepath.Join(tmp, "repo")
	outsideSecret := filepath.Join(tmp, "outside_secret.txt")
	if err := os.WriteFile(outsideSecret, []byte("TOP_SECRET_OUTSIDE_REPO\n"), 0o600); err != nil {
		t.Fatalf("write outside secret: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repoDir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod", "managed", "specs"), 0o755); err != nil {
		t.Fatal(err)
	}

	runTestGit(t, repoDir, "init", "-b", "main")
	write := func(dir, rel, content string) {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(repoDir, "pkg/staged.go", "package pkg\n\nfunc StagedFunc() int { return 1 }\n")
	write(repoDir, "pkg/unstaged.go", "package pkg\n\nfunc UnstagedFunc() int { return 1 }\n")
	write(repoDir, "pkg/both.go", "package pkg\n\nfunc BothFunc() int { return 1 }\n")
	write(repoDir, "pkg/deleted.go", "package pkg\n\nfunc DeletedFunc() int { return 1 }\n")
	write(repoDir, "pkg/committed.go", "package pkg\n\nfunc CommittedFunc() int { return 1 }\n")
	write(repoDir, ".decapod/managed/specs/INTERFACES.md", "# Interfaces\n\n## Explorer API\nRead-only workspace observation.\n")
	write(repoDir, ".decapod/governance.json", `{"schema_version":"1.0.0","sections":{"plan":{"title":"Explorer Plan","intent":"Observe live workspace","state":"APPROVED"}},"claims":{"claim-1":{"status":"verified","statement":"Read-only observation preserves tree invariance"}}}`)

	runTestGit(t, repoDir, "add", ".")
	runTestGit(t, repoDir, "commit", "-m", "Baseline commit on main")
	baselineSHA = runTestGit(t, repoDir, "rev-parse", "HEAD")

	wtID = "agent-wt-1"
	wtDir = filepath.Join(repoDir, ".decapod", "workspaces", wtID)
	runTestGit(t, repoDir, "worktree", "add", "-b", "agent/test/todo-5-explorer", wtDir, "main")

	write(wtDir, "pkg/committed.go", "package pkg\n\nfunc CommittedFunc() int { return 2 }\n")
	runTestGit(t, wtDir, "add", "pkg/committed.go")
	runTestGit(t, wtDir, "commit", "-m", "Branch commit ahead of baseline")

	write(wtDir, "pkg/staged.go", "package pkg\n\nfunc StagedFunc() int { return 42 }\n")
	runTestGit(t, wtDir, "add", "pkg/staged.go")

	write(wtDir, "pkg/unstaged.go", "package pkg\n\nfunc UnstagedFunc() int { return 99 }\n")

	write(wtDir, "pkg/both.go", "package pkg\n\nfunc BothFunc() int { return 2 }\n")
	runTestGit(t, wtDir, "add", "pkg/both.go")
	write(wtDir, "pkg/both.go", "package pkg\n\nfunc BothFunc() int { return 3 }\n")

	if err := os.Remove(filepath.Join(wtDir, "pkg", "deleted.go")); err != nil {
		t.Fatal(err)
	}

	write(wtDir, "pkg/untracked.go", "package pkg\n\nfunc UntrackedFunc() string { return \"live\" }\n")

	write(wtDir, ".env.local", "API_TOKEN=super-secret-value\n")
	if err := os.Symlink(outsideSecret, filepath.Join(wtDir, "escape_link.txt")); err != nil {
		t.Fatal(err)
	}

	return repoDir, wtDir, wtID, baselineSHA
}

func TestObserveWorkspaceAllStatesDigestsAndZeroMutation(t *testing.T) {
	repoDir, wtDir, wtID, baselineSHA := buildExplorerFixtureRepo(t)

	beforeDigest := treeContentDigest(t, repoDir)

	obs, err := ObserveWorkspace(context.Background(), ObserveWorkspaceOptions{
		RepoRoot:     repoDir,
		WorktreeID:   wtID,
		BaselineRef:  "main",
		InspectPath:  "pkg/staged.go",
		IncludePatch: false,
	})
	if err != nil {
		t.Fatalf("ObserveWorkspace failed: %v", err)
	}

	afterDigest := treeContentDigest(t, repoDir)
	if beforeDigest != afterDigest {
		t.Fatalf("repository mutated during read-only observation: before=%s after=%s", beforeDigest, afterDigest)
	}

	if obs.Baseline.CommitSHA != baselineSHA {
		t.Fatalf("expected baseline commit %s, got %s", baselineSHA, obs.Baseline.CommitSHA)
	}
	if obs.Baseline.TreeSHA == "" {
		t.Fatalf("expected non-empty baseline tree SHA")
	}
	if len(obs.Worktrees) < 2 {
		t.Fatalf("expected at least 2 worktrees (main + linked), got %d", len(obs.Worktrees))
	}
	if obs.SelectedWorktree.ID != wtID {
		t.Fatalf("expected selected worktree %q, got %q", wtID, obs.SelectedWorktree.ID)
	}
	if obs.NonAtomicWarning {
		t.Fatalf("unexpected non-atomic warning on stable read: %s", obs.NonAtomicDisclosure)
	}
	if obs.ObservedStartedAt == "" || obs.ObservedCompletedAt == "" {
		t.Fatalf("expected observation timestamps to be populated")
	}

	byPath := map[string]ObservedLiveFile{}
	for _, f := range obs.LiveChanges {
		byPath[f.Path] = f
	}

	wantStates := map[string]string{
		"pkg/staged.go":    "staged",
		"pkg/unstaged.go":  "unstaged",
		"pkg/both.go":      "both_staged_and_unstaged",
		"pkg/deleted.go":   "deleted",
		"pkg/untracked.go": "untracked",
	}
	for rel, wantState := range wantStates {
		got, ok := byPath[rel]
		if !ok {
			t.Fatalf("missing live change entry for %s", rel)
		}
		if got.ChangeState != wantState {
			t.Fatalf("%s: expected change_state=%q, got %q (XY=%q)", rel, wantState, got.ChangeState, got.StatusXY)
		}
		if wantState != "deleted" {
			wantSHA := sha256FileHex(t, filepath.Join(wtDir, rel))
			if got.SHA256 != wantSHA {
				t.Fatalf("%s: expected sha256=%s, got %s", rel, wantSHA, got.SHA256)
			}
			if got.MTime == "" {
				t.Fatalf("%s: expected non-empty mtime", rel)
			}
			if got.SizeBytes <= 0 {
				t.Fatalf("%s: expected positive size_bytes", rel)
			}
		} else if got.AnchorStatus != "deleted" {
			t.Fatalf("deleted file should have anchor_status=deleted, got %q", got.AnchorStatus)
		}
	}

	if envEntry, ok := byPath[".env.local"]; !ok || !envEntry.SensitiveRedacted || envEntry.SHA256 != "" || envEntry.AnchorStatus != "sensitive_excluded" {
		t.Fatalf("expected .env.local to be redacted, got %+v", envEntry)
	}

	if linkEntry, ok := byPath["escape_link.txt"]; !ok || linkEntry.AnchorStatus != "symlink_rejected" || linkEntry.SHA256 != "" {
		t.Fatalf("expected escape_link.txt to be symlink_rejected, got %+v", linkEntry)
	}

	if len(obs.CommittedDelta) != 1 || obs.CommittedDelta[0].Path != "pkg/committed.go" {
		t.Fatalf("expected committed delta [pkg/committed.go], got %+v", obs.CommittedDelta)
	}

	if len(obs.Specs) != 1 || obs.Specs[0].Name != "INTERFACES.md" {
		t.Fatalf("expected INTERFACES.md spec observation, got %+v", obs.Specs)
	}
	if !obs.GovernanceFile.Present || obs.GovernanceFile.SHA256 == "" {
		t.Fatalf("expected .decapod/governance.json raw observation")
	}
	if len(obs.SymbolReferences) == 0 {
		t.Fatalf("expected symbol references to be extracted")
	}

	if obs.FileAudit == nil || obs.FileAudit.Path != "pkg/staged.go" {
		t.Fatalf("expected file audit for pkg/staged.go, got %+v", obs.FileAudit)
	}
	if obs.FileAudit.PatchIncluded || obs.FileAudit.PatchExcerpt != "" {
		t.Fatalf("patch must not be included by default")
	}
	if !strings.Contains(obs.FileAudit.BaselineExcerpt, "return 1") || !strings.Contains(obs.FileAudit.LiveExcerpt, "return 42") {
		t.Fatalf("expected baseline vs live excerpts to reflect pinned vs live code")
	}

	obsPatch, err := ObserveWorkspace(context.Background(), ObserveWorkspaceOptions{
		RepoRoot:     repoDir,
		WorktreeID:   wtID,
		BaselineRef:  "main",
		InspectPath:  "pkg/staged.go",
		IncludePatch: true,
	})
	if err != nil {
		t.Fatalf("ObserveWorkspace with IncludePatch failed: %v", err)
	}
	if obsPatch.FileAudit == nil || !obsPatch.FileAudit.PatchIncluded || !strings.Contains(obsPatch.FileAudit.PatchExcerpt, "+func StagedFunc() int { return 42 }") {
		t.Fatalf("expected opt-in patch excerpt, got %+v", obsPatch.FileAudit)
	}
	if treeContentDigest(t, repoDir) != beforeDigest {
		t.Fatalf("repository mutated during opt-in patch read")
	}
}

func TestObserveWorkspaceSecurityRejections(t *testing.T) {
	repoDir, _, wtID, _ := buildExplorerFixtureRepo(t)

	for _, badPath := range []string{"../outside_secret.txt", "/etc/passwd", ".git/config", "pkg/../staged.go", "-dash.go"} {
		if _, err := ObserveWorkspace(context.Background(), ObserveWorkspaceOptions{
			RepoRoot:    repoDir,
			WorktreeID:  wtID,
			InspectPath: badPath,
		}); !errors.Is(err, ErrInvalidPath) {
			t.Fatalf("path %q: expected ErrInvalidPath, got %v", badPath, err)
		}
	}

	if _, err := ObserveWorkspace(context.Background(), ObserveWorkspaceOptions{
		RepoRoot:    repoDir,
		WorktreeID:  wtID,
		InspectPath: ".env.local",
	}); !errors.Is(err, ErrSensitivePath) {
		t.Fatalf("expected ErrSensitivePath for .env.local, got %v", err)
	}

	if _, err := ObserveWorkspace(context.Background(), ObserveWorkspaceOptions{
		RepoRoot:    repoDir,
		WorktreeID:  wtID,
		InspectPath: "escape_link.txt",
	}); !errors.Is(err, ErrSymlinkRejected) {
		t.Fatalf("expected ErrSymlinkRejected for symlink, got %v", err)
	}
}

func TestObserveWorkspaceDetectsNonAtomicMidReadChanges(t *testing.T) {
	repoDir, wtDir, wtID, _ := buildExplorerFixtureRepo(t)

	obsFileDrift, err := ObserveWorkspace(context.Background(), ObserveWorkspaceOptions{
		RepoRoot:    repoDir,
		WorktreeID:  wtID,
		BaselineRef: "main",
		InspectPath: "pkg/unstaged.go",
		AfterInitialPassHook: func() {
			target := filepath.Join(wtDir, "pkg", "unstaged.go")
			_ = os.WriteFile(target, []byte("package pkg\n\nfunc UnstagedFunc() int { return 777 }\n"), 0o644)
			future := time.Now().Add(2 * time.Second)
			_ = os.Chtimes(target, future, future)
		},
	})
	if err != nil {
		t.Fatalf("ObserveWorkspace mid-read file drift failed: %v", err)
	}
	if !obsFileDrift.NonAtomicWarning {
		t.Fatalf("expected non_atomic_warning=true when file changed during read")
	}
	if len(obsFileDrift.FilesChangedDuring) == 0 || obsFileDrift.FilesChangedDuring[0] != "pkg/unstaged.go" {
		t.Fatalf("expected files_changed_during_read to include pkg/unstaged.go, got %v", obsFileDrift.FilesChangedDuring)
	}
	if obsFileDrift.FileAudit == nil || obsFileDrift.FileAudit.AnchorStatus != "moved_during_read" {
		t.Fatalf("expected file_audit anchor_status=moved_during_read, got %+v", obsFileDrift.FileAudit)
	}

	obsHeadDrift, err := ObserveWorkspace(context.Background(), ObserveWorkspaceOptions{
		RepoRoot:    repoDir,
		WorktreeID:  wtID,
		BaselineRef: "main",
		AfterInitialPassHook: func() {
			runTestGit(t, wtDir, "commit", "--allow-empty", "-m", "Mid-read HEAD move")
		},
	})
	if err != nil {
		t.Fatalf("ObserveWorkspace mid-read HEAD drift failed: %v", err)
	}
	if !obsHeadDrift.NonAtomicWarning || !obsHeadDrift.HeadChangedDuringRead {
		t.Fatalf("expected head_changed_during_read=true and non_atomic_warning=true, got %+v", obsHeadDrift)
	}
	if obsHeadDrift.HeadBefore == obsHeadDrift.HeadAfter {
		t.Fatalf("expected head_before != head_after")
	}
}
