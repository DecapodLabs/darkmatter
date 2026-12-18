package manifold

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func managedHistoryTestFiles(release string) (string, string) {
	fingerprint := strings.Repeat("a", 64)
	entrypoint := fmt.Sprintf("<!-- decapod-release: %s -->\n<!-- decapod-fingerprint: %s -->\n# Managed fixture\n", release, fingerprint)
	manifest := fmt.Sprintf(`{"schema_version":"1.1.0","decapod_release":%q,"entrypoints":[{"path":"AGENTS.md","content_hash":"%x","fingerprint":%q}]}`, release, sha256.Sum256([]byte(entrypoint)), fingerprint)
	return manifest, entrypoint
}

func TestObserveSourceHistoryUsesExactAcceptedObjects(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	runGitTest(t, repo, "init", "-b", "main")
	save := func(subject string) string {
		runGitTest(t, repo, "add", "-A")
		runGitTest(t, repo, "-c", "commit.gpgSign=false", "commit", "--allow-empty", "-m", subject)
		return runGitTest(t, repo, "rev-parse", "HEAD")
	}
	writeTestFile(t, repo, "main.go", "package main\n")
	root := save("Source predates managed artifacts")

	manifest, entrypoint := managedHistoryTestFiles("0.182.4")
	writeTestFile(t, repo, sourceHistoryManifest, manifest)
	writeTestFile(t, repo, sourceHistoryEntrypoint, entrypoint)
	beforeInit, err := ObserveSourceHistory(ctx, repo, DefaultSourceHistoryLimit)
	if err != nil || beforeInit.Anchor != nil || beforeInit.AcceptedHead != root || beforeInit.Scanned != 1 {
		t.Fatalf("uncommitted metadata qualified as an anchor: %+v (%v)", beforeInit, err)
	}
	runGitTest(t, repo, "switch", "-c", "experiment")
	save("Managed files in unaccepted history")
	runGitTest(t, repo, "switch", "main")

	writeTestFile(t, repo, sourceHistoryManifest, manifest)
	writeTestFile(t, repo, sourceHistoryEntrypoint, entrypoint+"Different bytes\n")
	save("Metadata refers to a different entrypoint")
	writeTestFile(t, repo, sourceHistoryEntrypoint, entrypoint)
	anchorCommit := save("Accepted managed files")
	anchorTree := runGitTest(t, repo, "rev-parse", anchorCommit+"^{tree}")
	for i := 0; i < 10; i++ {
		save(fmt.Sprintf("Accepted source revision %d", i))
	}
	head := runGitTest(t, repo, "rev-parse", "main")
	runGitTest(t, repo, "switch", "experiment")
	writeTestFile(t, repo, sourceHistoryEntrypoint, "Untracked state outside the accepted tree")
	status := runGitTest(t, repo, "status", "--porcelain")
	full, err := ObserveSourceHistory(ctx, repo, DefaultSourceHistoryLimit)
	if err != nil || full.Bounded || full.Shallow || full.AcceptedHead != head || full.OldestScanned != root || full.Scanned != 13 {
		t.Fatalf("unexpected full ancestry: %+v (%v)", full, err)
	}
	a := full.Anchor
	if a == nil || a.Commit != anchorCommit || a.Tree != anchorTree || a.DecapodRelease != "0.182.4" ||
		a.Basis != "matched_committed_managed_entrypoint" ||
		a.ManifestBlob != runGitTest(t, repo, "rev-parse", anchorCommit+":"+sourceHistoryManifest) ||
		a.EntrypointBlob != runGitTest(t, repo, "rev-parse", anchorCommit+":"+sourceHistoryEntrypoint) {
		t.Fatalf("wrong source anchor: %+v", a)
	}
	if runGitTest(t, repo, "status", "--porcelain") != status {
		t.Fatal("history observation changed the checkout")
	}
	bounded, err := ObserveSourceHistory(ctx, repo, 4)
	if err != nil || !bounded.Bounded || bounded.Shallow || bounded.Scanned != 4 ||
		bounded.Anchor == nil || bounded.Anchor.Commit != bounded.OldestScanned || bounded.Anchor.Commit == anchorCommit {
		t.Fatalf("bounded history overstated the anchor: %+v (%v)", bounded, err)
	}

	clone := filepath.Join(t.TempDir(), "shallow")
	remote := url.URL{Scheme: "file", Path: repo}
	runGitTest(t, repo, "clone", "--depth=2", "--branch=main", remote.String(), clone)
	shallow, err := ObserveSourceHistory(ctx, clone, DefaultSourceHistoryLimit)
	if err != nil || !shallow.Shallow || shallow.Bounded || shallow.Scanned != 2 ||
		shallow.Anchor == nil || shallow.AcceptedHead != head || shallow.Anchor.Commit != shallow.OldestScanned ||
		shallow.Anchor.Commit == anchorCommit {
		t.Fatalf("shallow history overstated the anchor: %+v (%v)", shallow, err)
	}
}
