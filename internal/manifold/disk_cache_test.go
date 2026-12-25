package manifold

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func runCacheTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Cache Test",
		"GIT_AUTHOR_EMAIL=cache@example.invalid",
		"GIT_COMMITTER_NAME=Cache Test",
		"GIT_COMMITTER_EMAIL=cache@example.invalid",
		"GIT_AUTHOR_DATE=2026-12-20T12:00:00Z",
		"GIT_COMMITTER_DATE=2026-12-20T12:00:00Z",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeCacheTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func TestDiskCache_DecapodRepoStorageHitMissAndSHAInvalidation(t *testing.T) {
	dir := t.TempDir()
	runCacheTestGit(t, dir, "init", "-b", "main")
	writeCacheTestFile(t, dir, ".gitignore", ".decapod/data/*\n")
	writeCacheTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeCacheTestFile(t, dir, "go.mod", "module example.com/cachetest\n\ngo 1.24\n")
	writeCacheTestFile(t, dir, "internal/core/core.go", "package core\n\nfunc Value() int { return 42 }\n")
	runCacheTestGit(t, dir, "add", ".")
	runCacheTestGit(t, dir, "commit", "-m", "feat: initial core")
	c1 := runCacheTestGit(t, dir, "rev-parse", "HEAD")

	// Simulate an existing Decapod data directory (gitignored).
	if err := os.MkdirAll(filepath.Join(dir, ".decapod", "data"), 0o700); err != nil {
		t.Fatalf("mkdir .decapod/data: %v", err)
	}

	prevEnabled := DiskCacheEnabled()
	SetDiskCacheEnabled(true)
	defer SetDiskCacheEnabled(prevEnabled)
	ResetCodebaseCaches()
	ResetWorkspaceInspectCaches()

	cacheDir, loc, ok := ResolveDiskCacheDir(dir)
	if !ok || loc != "repo_decapod_data" {
		t.Fatalf("expected repo_decapod_data cache location, got ok=%v loc=%q dir=%q", ok, loc, cacheDir)
	}

	ctx := context.Background()
	mesh1, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: "HEAD"})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh c1: %v", err)
	}
	hist1, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir, Limit: 48})
	if err != nil {
		t.Fatalf("BuildCodebaseHistory c1: %v", err)
	}
	ov1, err := BuildCodebaseGovernanceOverlay(ctx, dir, "HEAD", "")
	if err != nil {
		t.Fatalf("BuildCodebaseGovernanceOverlay c1: %v", err)
	}
	met1, err := BuildCodebaseMetrics(ctx, CodebaseMetricsOptions{RepoRoot: dir, Rev: "HEAD"})
	if err != nil {
		t.Fatalf("BuildCodebaseMetrics c1: %v", err)
	}
	ep1, err := BuildWorkspaceEpochIndex(ctx, WorkspaceEpochOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("BuildWorkspaceEpochIndex c1: %v", err)
	}
	eng1 := NewEngine()
	mf1, err := eng1.BuildManifold(ctx, ManifoldOptions{RepoRoot: dir, Limit: 8})
	if err != nil {
		t.Fatalf("BuildManifold c1: %v", err)
	}

	// Verify git working tree remains completely clean.
	if st := runCacheTestGit(t, dir, "status", "--porcelain"); st != "" {
		t.Fatalf("expected zero git status noise after disk cache writes, got:\n%s", st)
	}

	// Verify disk cache subdirectories were populated inside .decapod/data/darkmatter-cache.
	for _, ns := range []string{"commit_spine", "tree_mesh", "codebase_mesh", "codebase_history", "codebase_overlay", "codebase_metrics", "workspace_epochs", "manifold"} {
		entries, rErr := os.ReadDir(filepath.Join(cacheDir, ns))
		if rErr != nil || len(entries) == 0 {
			t.Fatalf("expected disk cache entries in namespace %q, got err=%v count=%d", ns, rErr, len(entries))
		}
	}

	// Clear all RAM caches to simulate a full Darkmatter process restart.
	ResetCodebaseCaches()
	ResetWorkspaceInspectCaches()

	mesh2, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: "HEAD"})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh after restart: %v", err)
	}
	if !mesh2.CacheHit {
		t.Fatalf("expected CacheHit=true from persistent disk cache after RAM cache reset")
	}
	if mesh2.Revision.SHA != c1 || len(mesh2.Components) != len(mesh1.Components) {
		t.Fatalf("disk-cached mesh mismatch: sha=%s comps=%d want sha=%s comps=%d",
			mesh2.Revision.SHA, len(mesh2.Components), c1, len(mesh1.Components))
	}
	hist2, err := BuildCodebaseHistory(ctx, CodebaseHistoryOptions{RepoRoot: dir, Limit: 48})
	if err != nil || hist2.PinnedHeadSHA != hist1.PinnedHeadSHA || len(hist2.Commits) != len(hist1.Commits) {
		t.Fatalf("disk-cached history mismatch: err=%v sha=%s commits=%d", err, hist2.PinnedHeadSHA, len(hist2.Commits))
	}
	ov2, err := BuildCodebaseGovernanceOverlay(ctx, dir, "HEAD", "")
	if err != nil || ov2.RevisionSHA != ov1.RevisionSHA || ov2.Status != ov1.Status {
		t.Fatalf("disk-cached overlay mismatch: err=%v rev=%s status=%s", err, ov2.RevisionSHA, ov2.Status)
	}
	met2, err := BuildCodebaseMetrics(ctx, CodebaseMetricsOptions{RepoRoot: dir, Rev: "HEAD"})
	if err != nil || met2.Revision.SHA != met1.Revision.SHA {
		t.Fatalf("disk-cached metrics mismatch: err=%v rev=%s", err, met2.Revision.SHA)
	}
	ep2, err := BuildWorkspaceEpochIndex(ctx, WorkspaceEpochOptions{RepoRoot: dir})
	if err != nil || ep2.HeadSHA != ep1.HeadSHA || len(ep2.Epochs) != len(ep1.Epochs) {
		t.Fatalf("disk-cached epochs mismatch: err=%v head=%s epochs=%d", err, ep2.HeadSHA, len(ep2.Epochs))
	}
	eng2 := NewEngine()
	mf2, err := eng2.BuildManifold(ctx, ManifoldOptions{RepoRoot: dir, Limit: 8})
	if err != nil || mf2.SelectedRev != mf1.SelectedRev || len(mf2.Components) != len(mf1.Components) {
		t.Fatalf("disk-cached manifold mismatch: err=%v rev=%s comps=%d", err, mf2.SelectedRev, len(mf2.Components))
	}

	// Advance HEAD with a new commit and verify strict SHA/tree invalidation.
	writeCacheTestFile(t, dir, "cmd/app/main.go", "package main\n\nimport \"example.com/cachetest/internal/core\"\n\nfunc main() { _ = core.Value() }\n")
	runCacheTestGit(t, dir, "add", "cmd/app/main.go")
	runCacheTestGit(t, dir, "commit", "-m", "feat: add app entrypoint")
	c2 := runCacheTestGit(t, dir, "rev-parse", "HEAD")
	if c2 == c1 {
		t.Fatalf("expected distinct second commit SHA")
	}

	mesh3, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: dir, Rev: "HEAD"})
	if err != nil {
		t.Fatalf("BuildCodebaseMesh c2: %v", err)
	}
	if mesh3.Revision.SHA != c2 || len(mesh3.Components) <= len(mesh1.Components) {
		t.Fatalf("expected cache invalidation on new commit: got sha=%s comps=%d (prev sha=%s comps=%d)",
			mesh3.Revision.SHA, len(mesh3.Components), c1, len(mesh1.Components))
	}
	ep3, err := BuildWorkspaceEpochIndex(ctx, WorkspaceEpochOptions{RepoRoot: dir})
	if err != nil || ep3.HeadSHA != c2 {
		t.Fatalf("expected epoch index invalidation on new commit: err=%v head=%s want %s", err, ep3.HeadSHA, c2)
	}
}

func TestDiskCache_NonDecapodFallbackAndDisabledZeroWrites(t *testing.T) {
	dir := t.TempDir()
	runCacheTestGit(t, dir, "init", "-b", "main")
	writeCacheTestFile(t, dir, "go.mod", "module example.com/plain\n\ngo 1.24\n")
	writeCacheTestFile(t, dir, "main.go", "package main\nfunc main() {}\n")
	runCacheTestGit(t, dir, "add", ".")
	runCacheTestGit(t, dir, "commit", "-m", "init plain repo")

	fakeUserCache := t.TempDir()
	restoreLimits := SetDiskCacheLimitsForTest(64, 16*1024*1024, func() (string, error) {
		return fakeUserCache, nil
	})
	defer restoreLimits()

	// 1. Disabled mode: strictly zero writes anywhere.
	prevEnabled := DiskCacheEnabled()
	SetDiskCacheEnabled(false)
	defer SetDiskCacheEnabled(prevEnabled)
	ResetCodebaseCaches()

	if _, err := BuildCodebaseMesh(context.Background(), CodebaseMeshOptions{RepoRoot: dir, Rev: "HEAD"}); err != nil {
		t.Fatalf("BuildCodebaseMesh disabled: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".decapod")); !os.IsNotExist(err) {
		t.Fatalf("disabled disk cache must never create .decapod in repo")
	}
	if entries, _ := os.ReadDir(fakeUserCache); len(entries) != 0 {
		t.Fatalf("disabled disk cache must never write to user cache dir, found %d entries", len(entries))
	}

	// 2. Enabled on non-Decapod repo: never creates .decapod/ in repo, falls back to user cache dir.
	SetDiskCacheEnabled(true)
	ResetCodebaseCaches()
	cacheDir, loc, ok := ResolveDiskCacheDir(dir)
	if !ok || loc != "user_cache" || !strings.HasPrefix(cacheDir, fakeUserCache) {
		t.Fatalf("expected user_cache fallback under %s, got ok=%v loc=%q dir=%q", fakeUserCache, ok, loc, cacheDir)
	}
	if _, err := BuildCodebaseMesh(context.Background(), CodebaseMeshOptions{RepoRoot: dir, Rev: "HEAD"}); err != nil {
		t.Fatalf("BuildCodebaseMesh fallback: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".decapod")); !os.IsNotExist(err) {
		t.Fatalf("non-Decapod fallback must never create .decapod in repo")
	}
	if st := runCacheTestGit(t, dir, "status", "--porcelain"); st != "" {
		t.Fatalf("expected clean git status on non-Decapod repo, got:\n%s", st)
	}
	entries, err := os.ReadDir(filepath.Join(cacheDir, "codebase_mesh"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("expected fallback user cache entry, err=%v count=%d", err, len(entries))
	}

	// 3. Git repo with .decapod/data/ that is NOT gitignored must also fall back to user_cache
	//    so git status stays clean and un-ignored repos are never written into.
	if err := os.MkdirAll(filepath.Join(dir, ".decapod", "data"), 0o700); err != nil {
		t.Fatalf("mkdir unignored .decapod/data: %v", err)
	}
	unignoredDir, unignoredLoc, unignoredOK := ResolveDiskCacheDir(dir)
	if !unignoredOK || unignoredLoc != "user_cache" || !strings.HasPrefix(unignoredDir, fakeUserCache) {
		t.Fatalf("expected user_cache fallback when .decapod/data is not gitignored, got ok=%v loc=%q dir=%q", unignoredOK, unignoredLoc, unignoredDir)
	}
	if _, err := os.Stat(filepath.Join(dir, ".decapod", "data", "darkmatter-cache")); !os.IsNotExist(err) {
		t.Fatalf("unignored .decapod/data must never receive darkmatter-cache directory")
	}

	// 4. Adding .decapod/data/* to .gitignore immediately activates repo_decapod_data.
	writeCacheTestFile(t, dir, ".gitignore", ".decapod/data/*\n")
	evalDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		evalDir = dir
	}
	ignoredDir, ignoredLoc, ignoredOK := ResolveDiskCacheDir(dir)
	if !ignoredOK || ignoredLoc != "repo_decapod_data" || !strings.HasPrefix(ignoredDir, filepath.Join(evalDir, ".decapod", "data")) {
		t.Fatalf("expected repo_decapod_data after adding .gitignore rule, got ok=%v loc=%q dir=%q", ignoredOK, ignoredLoc, ignoredDir)
	}
}

func TestDiskCache_BoundedLRUEviction(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".decapod", "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	prevEnabled := DiskCacheEnabled()
	SetDiskCacheEnabled(true)
	defer SetDiskCacheEnabled(prevEnabled)

	restore := SetDiskCacheLimitsForTest(3, 16*1024*1024, nil)
	defer restore()

	for i := 0; i < 6; i++ {
		key := "lru-key-" + string(rune('a'+i))
		if err := PutDiskCacheJSON(dir, "tree_mesh", key, map[string]int{"i": i}); err != nil {
			t.Fatalf("PutDiskCacheJSON %s: %v", key, err)
		}
		time.Sleep(15 * time.Millisecond)
	}

	cacheDir, _, ok := ResolveDiskCacheDir(dir)
	if !ok {
		t.Fatal("expected cache dir")
	}
	entries, err := os.ReadDir(filepath.Join(cacheDir, "tree_mesh"))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) > 3 {
		t.Fatalf("expected bounded LRU <= 3 entries, got %d", len(entries))
	}
	// Oldest entry must be evicted; newest must survive.
	var v map[string]int
	if GetDiskCacheJSON(dir, "tree_mesh", "lru-key-a", &v) {
		t.Fatalf("expected oldest entry lru-key-a to be evicted")
	}
	if !GetDiskCacheJSON(dir, "tree_mesh", "lru-key-f", &v) || v["i"] != 5 {
		t.Fatalf("expected newest entry lru-key-f to survive, got %+v", v)
	}
}

func TestSingleflight_ConcurrentCoalescing(t *testing.T) {
	var sf SingleflightGroup[string]
	var runs atomic.Int32
	gate := make(chan struct{})
	started := make(chan struct{}, 1)

	const workers = 12
	var wg sync.WaitGroup
	results := make([]string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			v, err, _ := sf.Do("same-key", func() (string, error) {
				runs.Add(1)
				select {
				case started <- struct{}{}:
				default:
				}
				<-gate
				return "coalesced-value", nil
			})
			if err != nil {
				t.Errorf("worker %d error: %v", idx, err)
			}
			results[idx] = v
		}(i)
	}

	<-started
	time.Sleep(25 * time.Millisecond)
	close(gate)
	wg.Wait()

	if got := runs.Load(); got != 1 {
		t.Fatalf("expected singleflight fn to execute exactly once across %d concurrent callers, got %d", workers, got)
	}
	for i, v := range results {
		if v != "coalesced-value" {
			t.Fatalf("worker %d got %q, want coalesced-value", i, v)
		}
	}
}
