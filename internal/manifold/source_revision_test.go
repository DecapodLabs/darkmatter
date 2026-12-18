package manifold

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"reflect"
	"testing"
)

func TestObserveSourceRevisionBindsCommittedTopology(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	runGitTest(t, repo, "init", "-b", "main")
	save := func(subject string) string {
		runGitTest(t, repo, "add", "-A")
		runGitTest(t, repo, "-c", "commit.gpgSign=false", "commit", "-m", subject)
		return runGitTest(t, repo, "rev-parse", "HEAD")
	}
	writeTestFile(t, repo, "go.mod", "module example.com/source\n\ngo 1.27\n")
	writeTestFile(t, repo, "internal/a/main.go", "package a\nimport \"example.com/source/internal/b\"\n")
	writeTestFile(t, repo, "internal/b/source with a space.go", "package b\n")
	writeTestFile(t, repo, "internal/c/main.go", "package c\n")
	earliest := save("Committed source topology")

	runGitTest(t, repo, "switch", "-c", "secondary")
	writeTestFile(t, repo, "internal/secondary/main.go", "package secondary\n")
	secondary := save("Secondary parent source")
	runGitTest(t, repo, "switch", "main")
	writeTestFile(t, repo, ".decapod/governance.json", `{"tasks":[],"proofs":["state-changed"]}`)
	governanceOnly := save("Record task and proof changes")
	writeTestFile(t, repo, "internal/a/main.go", "package a\nimport \"example.com/source/internal/c\"\n")
	rewired := save("Rewire dependency with identical source counts")
	for range MaxRevisionLimit {
		runGitTest(t, repo, "-c", "commit.gpgSign=false", "commit", "--allow-empty", "-m", "Accepted history")
	}
	runGitTest(t, repo, "-c", "commit.gpgSign=false", "merge", "--no-ff", "-s", "ours", "secondary", "-m", "Accept merge without secondary source tree")
	head := runGitTest(t, repo, "rev-parse", "HEAD")

	initial, err := ObserveSourceRevision(ctx, repo, earliest, head)
	if err != nil || initial.AcceptedHead != head || initial.Commit != earliest ||
		initial.Tree != runGitTest(t, repo, "rev-parse", earliest+"^{tree}") ||
		initial.ObservedFiles != 4 || initial.ObservedNodes != 4 || initial.Bounded {
		t.Fatalf("initial source revision: %+v (%v)", initial, err)
	}
	if len(initial.Relationships) != 1 || initial.Relationships[0].From != "internal/a" || initial.Relationships[0].To != "internal/b" {
		t.Fatalf("initial dependency: %+v", initial.Relationships)
	}
	recorded, err := ObserveSourceRevision(ctx, repo, governanceOnly, head)
	if err != nil || recorded.Tree == initial.Tree ||
		!reflect.DeepEqual(recorded.Components, initial.Components) || !reflect.DeepEqual(recorded.Relationships, initial.Relationships) {
		t.Fatalf("governance-only commit changed source geometry: %+v (%v)", recorded, err)
	}
	after, err := ObserveSourceRevision(ctx, repo, rewired, head)
	if err != nil || !reflect.DeepEqual(after.Components, initial.Components) ||
		len(after.Relationships) != 1 || after.Relationships[0].To != "internal/c" {
		t.Fatalf("equal counts concealed changed topology: %+v (%v)", after, err)
	}
	if _, err := ObserveSourceRevision(ctx, repo, secondary, head); !errors.Is(err, ErrSourceRevisionUnknown) {
		t.Fatalf("secondary parent was accepted: %v", err)
	}
	if _, err := ObserveSourceRevision(ctx, repo, earliest, rewired); !errors.Is(err, ErrSourceHeadChanged) {
		t.Fatalf("stale history was accepted: %v", err)
	}
	if _, err := newGitRunner(repo).readCommittedTree(ctx, head, 1); !errors.Is(err, ErrSourceRevisionBudget) {
		t.Fatalf("the committed tree budget was ignored: %v", err)
	}

	clone := filepath.Join(t.TempDir(), "shallow")
	remote := url.URL{Scheme: "file", Path: repo}
	runGitTest(t, repo, "clone", "--depth=1", "--branch=main", remote.String(), clone)
	if _, err := ObserveSourceRevision(ctx, clone, earliest, head); !errors.Is(err, ErrSourceHistoryPartial) {
		t.Fatalf("missing shallow history was treated as complete: %v", err)
	}
}
