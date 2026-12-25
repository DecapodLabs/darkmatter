package server

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (
	defaultPrewarmerStartupDelay = 150 * time.Millisecond
	defaultPrewarmerRepoYield    = 25 * time.Millisecond
	defaultPrewarmerMaxRepos     = 32
	defaultPrewarmerHistoryLimit = 48
)

// PrewarmerOptions configures the bounded, low-priority background projection
// pre-warmer used during local interactive server startup.
type PrewarmerOptions struct {
	Enabled      bool
	StartupDelay time.Duration
	RepoYield    time.Duration
	MaxRepos     int
	OnRepoWarmed func(repoRoot string)
}

// StartProjectionPrewarmer starts a single low-priority background worker
// (concurrency 1) that pre-populates the persistent disk projection cache
// (mesh, history, overlay, metrics) for discovered local repositories so
// clicking any repository in Galaxy view opens sub-second even on the first
// click. It returns a cancel-and-wait stop function.
//
// When opts.Enabled is false, resolver is nil, or manifold.DiskCacheEnabled()
// is false (e.g. --read-only, --fixture, --snapshot, or -export-projection),
// StartProjectionPrewarmer is a strict no-op.
func StartProjectionPrewarmer(parentCtx context.Context, resolver ManifoldRepoResolver, opts PrewarmerOptions) func() {
	if !opts.Enabled || resolver == nil || !manifold.DiskCacheEnabled() {
		return func() {}
	}
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	startupDelay := opts.StartupDelay
	if startupDelay == 0 {
		startupDelay = defaultPrewarmerStartupDelay
	}
	repoYield := opts.RepoYield
	if repoYield == 0 {
		repoYield = defaultPrewarmerRepoYield
	}
	maxRepos := opts.MaxRepos
	if maxRepos <= 0 {
		maxRepos = defaultPrewarmerMaxRepos
	}

	ctx, cancel := context.WithCancel(parentCtx)
	done := make(chan struct{})
	var stopOnce sync.Once

	go func() {
		defer close(done)
		if startupDelay > 0 {
			timer := time.NewTimer(startupDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}

		targets := resolver.ListRepoRoots()
		if len(targets) > maxRepos {
			targets = targets[:maxRepos]
		}

		seen := make(map[string]bool, len(targets))
		for _, target := range targets {
			if ctx.Err() != nil || !manifold.DiskCacheEnabled() {
				return
			}
			repoRoot := strings.TrimSpace(target.RepoRoot)
			if repoRoot == "" || seen[repoRoot] {
				continue
			}
			seen[repoRoot] = true

			_, _ = manifold.BuildCodebaseMesh(ctx, manifold.CodebaseMeshOptions{
				RepoRoot: repoRoot,
				Rev:      "HEAD",
			})
			if ctx.Err() != nil {
				return
			}
			_, _ = manifold.BuildCodebaseHistory(ctx, manifold.CodebaseHistoryOptions{
				RepoRoot: repoRoot,
				Limit:    defaultPrewarmerHistoryLimit,
			})
			if ctx.Err() != nil {
				return
			}
			_, _ = manifold.BuildCodebaseGovernanceOverlay(ctx, repoRoot, "HEAD", "")
			if ctx.Err() != nil {
				return
			}
			_, _ = manifold.BuildCodebaseMetrics(ctx, manifold.CodebaseMetricsOptions{
				RepoRoot: repoRoot,
				Rev:      "HEAD",
			})
			if opts.OnRepoWarmed != nil {
				opts.OnRepoWarmed(repoRoot)
			}

			if repoYield > 0 {
				timer := time.NewTimer(repoYield)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
			}
		}
	}()

	return func() {
		stopOnce.Do(func() {
			cancel()
			<-done
		})
	}
}
