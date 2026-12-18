package scene

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelectedTreeCannotBeBorrowedFromCurrentCheckout(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) { checkSelectedTree(t, format) })
	}
}

func checkSelectedTree(t *testing.T, format string) {
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgSign=false", "-c", "gc.auto=0"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Fixture", "GIT_AUTHOR_EMAIL=test@example.invalid", "GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=test@example.invalid")
		data, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v %s", args, err, data)
		}
		return strings.TrimSpace(string(data))
	}
	git("init", "--object-format="+format, "-b", "main")
	git("commit", "--allow-empty", "-m", "Original")
	old, oldTree := git("rev-parse", "HEAD"), git("rev-parse", "HEAD^{tree}")
	if err := os.WriteFile(filepath.Join(root, "reader"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "reader")
	git("commit", "-m", "Other revision")
	current, currentTree := git("rev-parse", "HEAD"), git("rev-parse", "HEAD^{tree}")
	adapter := NewAdapterV2(root)
	db := createLogicalContractV1Schema(t, adapter.DBPath)
	defer db.Close()
	journal := []byte(`{"validation":{"candidate_sha":"` + old + `","tree_sha":"` + oldTree + `","status":"passed","receipt_id":"rcpt_tree"}}`)
	if err := os.WriteFile(filepath.Join(root, ".decapod", "governance.json"), journal, 0600); err != nil {
		t.Fatal(err)
	}
	check := func(commit, tree string) {
		t.Helper()
		sc, err := adapter.ReadScene(context.Background(), ReadOptions{ObservedHeadSHA: commit})
		if err != nil {
			t.Fatal(err)
		}
		artifact := findEntity(sc, "governance_artifact", "governance.json")
		if artifact == nil || artifact.CandidateBinding == nil {
			t.Fatal("missing journal binding")
		}
		b := artifact.CandidateBinding
		if b.ObservedHeadSHA != commit || b.ObservedTreeSHA != tree {
			t.Errorf("requested %s with tree %q, got %s with %q", commit, tree, b.ObservedHeadSHA, b.ObservedTreeSHA)
		}
	}
	check(current, currentTree)
	check(old, oldTree)
	check(strings.Repeat("a", len(old)), "")

	path := func(id string) string { return filepath.Join(root, ".git", "objects", id[:2], id[2:]) }
	if err := os.Rename(path(old), path(old)+".saved"); err != nil {
		t.Fatal(err)
	}
	check(old, "")
	data, err := os.ReadFile(path(current))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path(old), data, 0600); err != nil {
		t.Fatal(err)
	}
	check(old, "")
}
