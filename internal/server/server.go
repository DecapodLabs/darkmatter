package server

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/controlplane"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/diligence"
	"github.com/DecapodLabs/darkmatter/internal/investigations"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/programs"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	"github.com/DecapodLabs/darkmatter/internal/terminal"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
	"github.com/DecapodLabs/darkmatter/internal/warroom"
	"github.com/DecapodLabs/darkmatter/internal/workstation"
	"github.com/DecapodLabs/darkmatter/web"
)

const (
	StrictCSP = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'self'"

	maxSnapshotFileBytes            = 16 * 1024 * 1024
	maxConcurrentRepoSummaries      = 4
	maxQuickSummaryCacheEntries     = 4096
	quickSummaryCacheTTL            = 15 * time.Second
	maxAssemblyRepositories         = 16
	defaultMaxConcurrentSnapshots   = 16
	defaultSnapshotBackpressureWait = 250 * time.Millisecond
	minSSEPollInterval              = 10 * time.Millisecond
)

var safeEventStreamQueryPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

var safeRepoIDPattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,128}$`)

type SnapshotProvider interface {
	Mode() string
	Watermark(ctx context.Context) string
	ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error)
}

type MultiRepoProvider interface {
	SnapshotProvider
	ListRepositories(ctx context.Context) ([]snapshot.RepositorySummary, error)
	ReadRepositorySnapshot(ctx context.Context, repoID string) (snapshot.Snapshot, bool, error)
	RepositoryWatermark(ctx context.Context, repoID string) (string, bool)
}

type DiscoveryProvider interface {
	ListRepositoriesWithDiscovery(ctx context.Context) ([]snapshot.RepositorySummary, snapshot.DiscoveryReport, error)
	DiscoveryReport() snapshot.DiscoveryReport
}

type EventPageProvider interface {
	ReadEventPage(ctx context.Context, repoID string, opts sqliteadapter.EventPageOptions) (sqliteadapter.EventPage, bool, error)
}

// WatermarkNotifier allows providers to wake connected SSE streams immediately
// on local mutations without shorter polling intervals (#124).
type WatermarkNotifier interface {
	WatermarkChanged() <-chan struct{}
}

type ManifoldRepoResolver interface {
	ResolveRepoRoot(repoID string) (repoRoot string, found bool)
	ListRepoRoots() []manifold.AssemblyRepoTarget
}

type SQLiteProvider struct {
	Reader        *sqliteadapter.Reader
	mutationEpoch atomic.Int64

	notifyMu sync.Mutex
	notifyCh chan struct{}
}

func (p *SQLiteProvider) Mode() string { return "local_sqlite" }
func (p *SQLiteProvider) WatermarkChanged() <-chan struct{} {
	if p == nil {
		return nil
	}
	p.notifyMu.Lock()
	defer p.notifyMu.Unlock()
	if p.notifyCh == nil {
		p.notifyCh = make(chan struct{})
	}
	return p.notifyCh
}
func (p *SQLiteProvider) BumpWatermark(_ string) {
	if p == nil {
		return
	}
	p.mutationEpoch.Add(1)
	p.notifyMu.Lock()
	if p.notifyCh != nil {
		close(p.notifyCh)
		p.notifyCh = make(chan struct{})
	}
	p.notifyMu.Unlock()
}
func (p *SQLiteProvider) Watermark(ctx context.Context) string {
	wm := p.Reader.Watermark(ctx)
	if gen := p.mutationEpoch.Load(); gen > 0 {
		return wm + ":m" + strconv.FormatInt(gen, 10)
	}
	return wm
}
func (p *SQLiteProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return p.Reader.ReadSnapshot(ctx)
}
func (p *SQLiteProvider) ReadEventPage(ctx context.Context, repoID string, opts sqliteadapter.EventPageOptions) (sqliteadapter.EventPage, bool, error) {
	if p.Reader == nil || !isDefaultRepository(repoID) {
		return sqliteadapter.EventPage{}, false, nil
	}
	page, err := p.Reader.ReadEventPage(ctx, opts)
	return page, true, err
}
func (p *SQLiteProvider) ResolveRepoRoot(repoID string) (string, bool) {
	if p.Reader == nil || p.Reader.RepoRoot == "" || !isDefaultRepository(repoID) {
		return "", false
	}
	return p.Reader.RepoRoot, true
}
func (p *SQLiteProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	if p.Reader == nil || p.Reader.RepoRoot == "" {
		return nil
	}
	return []manifold.AssemblyRepoTarget{{ID: "default", RepoRoot: p.Reader.RepoRoot}}
}

type MultiSQLiteProvider struct {
	mu          sync.RWMutex
	Repos       []sqliteadapter.DiscoveredRepo
	ScanDirs    []string
	DefaultRepo string

	mutationMu     sync.RWMutex
	mutationEpochs map[string]int64

	notifyMu sync.Mutex
	notifyCh chan struct{}

	initSummarySlots sync.Once
	summarySlots     chan struct{}

	summaryCacheMu sync.RWMutex
	summaryCache   map[string]cachedQuickSummary
}

type cachedQuickSummary struct {
	watermark string
	id        string
	label     string
	expiresAt time.Time
	summary   snapshot.RepositorySummary
}

func (p *MultiSQLiteProvider) FlushQuickSummaryCache() int {
	if p == nil {
		return 0
	}
	p.summaryCacheMu.Lock()
	n := len(p.summaryCache)
	p.summaryCache = nil
	p.summaryCacheMu.Unlock()
	return n
}

func (p *MultiSQLiteProvider) quickSummaryWatermark(ctx context.Context, repo sqliteadapter.DiscoveredRepo) string {
	wm := repo.Reader.Watermark(ctx)
	if wm == "" || wm == "disconnected" {
		return "disconnected"
	}
	govMtime := int64(0)
	govSize := int64(0)
	if gi, err := os.Stat(filepath.Join(repo.RepoRoot, ".decapod", "governance.json")); err == nil && gi.Mode().IsRegular() {
		govMtime = gi.ModTime().UnixNano()
		govSize = gi.Size()
	}
	p.mutationMu.RLock()
	gen := p.mutationEpochs[repo.ID]
	p.mutationMu.RUnlock()
	return wm + ":gov:" + strconv.FormatInt(govMtime, 10) + ":" + strconv.FormatInt(govSize, 10) + ":m" + strconv.FormatInt(gen, 10)
}

func (p *MultiSQLiteProvider) WatermarkChanged() <-chan struct{} {
	if p == nil {
		return nil
	}
	p.notifyMu.Lock()
	defer p.notifyMu.Unlock()
	if p.notifyCh == nil {
		p.notifyCh = make(chan struct{})
	}
	return p.notifyCh
}

func (p *MultiSQLiteProvider) BumpWatermark(repoID string) {
	if p == nil {
		return
	}
	key := strings.TrimSpace(repoID)
	if isDefaultRepository(key) {
		if repo, ok := p.selectRepo(p.currentRepos(), ""); ok {
			key = repo.ID
		} else {
			key = "default"
		}
	}
	p.mutationMu.Lock()
	if p.mutationEpochs == nil {
		p.mutationEpochs = map[string]int64{}
	}
	p.mutationEpochs[key]++
	p.mutationMu.Unlock()
	p.notifyMu.Lock()
	if p.notifyCh != nil {
		close(p.notifyCh)
		p.notifyCh = make(chan struct{})
	}
	p.notifyMu.Unlock()
}

func (p *MultiSQLiteProvider) RegisterRepoPath(canonicalPath string) (string, error) {
	discovered, err := sqliteadapter.FromPaths([]string{canonicalPath})
	if err != nil {
		return "", err
	}
	if len(discovered) == 0 {
		return "", fmt.Errorf("no discoverable repository at %q", canonicalPath)
	}
	item := discovered[0]
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, existing := range p.Repos {
		if existing.RepoRoot == item.RepoRoot {
			return existing.ID, nil
		}
	}
	p.Repos = append(p.Repos, item)
	if p.DefaultRepo == "" {
		p.DefaultRepo = item.ID
	}
	return item.ID, nil
}

func (p *MultiSQLiteProvider) discoverRepos() ([]sqliteadapter.DiscoveredRepo, snapshot.DiscoveryReport) {
	p.mu.RLock()
	pinned := make([]sqliteadapter.DiscoveredRepo, len(p.Repos))
	copy(pinned, p.Repos)
	scanDirs := make([]string, len(p.ScanDirs))
	copy(scanDirs, p.ScanDirs)
	p.mu.RUnlock()

	if len(scanDirs) == 0 {
		status := snapshot.DiscoveryStatusEmpty
		if len(pinned) > 0 {
			status = snapshot.DiscoveryStatusReady
		}
		report := snapshot.DiscoveryReport{
			Status:          status,
			ScannedPaths:    []string{},
			DiscoveredCount: len(pinned),
			Recovery:        snapshot.DefaultDiscoveryRecovery(),
			ReadOnly:        true,
		}
		report.Summary = snapshot.FormatDiscoverySummary(report)
		return pinned, report
	}

	scanned, report := sqliteadapter.ScanDirectoriesDetailed(scanDirs)
	merged := scanned
	if len(pinned) > 0 {
		seen := map[string]bool{}
		merged = make([]sqliteadapter.DiscoveredRepo, 0, len(pinned)+len(scanned))
		for _, r := range pinned {
			seen[r.RepoRoot] = true
			merged = append(merged, r)
		}
		for _, r := range scanned {
			if !seen[r.RepoRoot] {
				seen[r.RepoRoot] = true
				merged = append(merged, r)
			}
		}
	}
	report.DiscoveredCount = len(merged)
	if len(merged) > 0 {
		if report.IssueCount > 0 {
			report.Status = snapshot.DiscoveryStatusPartialError
		} else {
			report.Status = snapshot.DiscoveryStatusReady
		}
		report.Summary = snapshot.FormatDiscoverySummary(report)
	}
	return merged, report
}

func (p *MultiSQLiteProvider) currentRepos() []sqliteadapter.DiscoveredRepo {
	repos, _ := p.discoverRepos()
	return repos
}

func (p *MultiSQLiteProvider) DiscoveryReport() snapshot.DiscoveryReport {
	_, report := p.discoverRepos()
	return report
}

func (p *MultiSQLiteProvider) Mode() string { return "local_sqlite" }

func isDefaultRepository(id string) bool {
	id = strings.TrimSpace(id)
	return id == "" || id == "default"
}

func (p *MultiSQLiteProvider) selectRepo(repos []sqliteadapter.DiscoveredRepo, repoID string) (sqliteadapter.DiscoveredRepo, bool) {
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		target = p.DefaultRepo
		if target == "" && len(repos) > 0 {
			return repos[0], true
		}
	}
	for _, r := range repos {
		if r.ID == target {
			return r, true
		}
	}
	return sqliteadapter.DiscoveredRepo{}, false
}

func (p *MultiSQLiteProvider) Watermark(ctx context.Context) string {
	watermark, found := p.RepositoryWatermark(ctx, "")
	if !found {
		return "disconnected"
	}
	return watermark
}

func (p *MultiSQLiteProvider) RepositoryWatermark(ctx context.Context, repoID string) (string, bool) {
	repos := p.currentRepos()
	if len(repos) == 0 && isDefaultRepository(repoID) {
		return "disconnected", true
	}
	repo, found := p.selectRepo(repos, repoID)
	if !found {
		return "", false
	}
	wm := repo.ID + ":" + repo.Reader.Watermark(ctx)
	p.mutationMu.RLock()
	gen := p.mutationEpochs[repo.ID]
	p.mutationMu.RUnlock()
	if gen > 0 {
		wm += ":m" + strconv.FormatInt(gen, 10)
	}
	return wm, true
}

func (p *MultiSQLiteProvider) ListRepositoriesWithDiscovery(ctx context.Context) ([]snapshot.RepositorySummary, snapshot.DiscoveryReport, error) {
	if err := ctx.Err(); err != nil {
		return nil, snapshot.DiscoveryReport{}, err
	}
	repos, report := p.discoverRepos()
	out := make([]snapshot.RepositorySummary, len(repos))

	p.initSummarySlots.Do(func() {
		p.summarySlots = make(chan struct{}, maxConcurrentRepoSummaries)
	})
	now := time.Now().UTC()
	var reads sync.WaitGroup
	for i, repo := range repos {
		// Fast path: watermark-verified non-authoritative summary cache avoids
		// re-opening 550-4,000 SQLite databases on warm estate navigation (#118).
		wm := p.quickSummaryWatermark(ctx, repo)
		if wm != "disconnected" {
			p.summaryCacheMu.RLock()
			ent, ok := p.summaryCache[repo.RepoRoot]
			p.summaryCacheMu.RUnlock()
			if ok && ent.watermark == wm && ent.id == repo.ID && ent.label == repo.Name && now.Before(ent.expiresAt) {
				out[i] = ent.summary
				continue
			}
		}
		select {
		case p.summarySlots <- struct{}{}:
		case <-ctx.Done():
			reads.Wait()
			return nil, snapshot.DiscoveryReport{}, ctx.Err()
		}
		reads.Go(func() {
			defer func() { <-p.summarySlots }()
			sum := repo.Reader.ReadQuickSummary(ctx, repo.ID, repo.Name)
			out[i] = sum
			if wm != "disconnected" && sum.Freshness == "live" {
				p.summaryCacheMu.Lock()
				if p.summaryCache == nil {
					p.summaryCache = make(map[string]cachedQuickSummary, min(len(repos), maxQuickSummaryCacheEntries))
				}
				if len(p.summaryCache) >= maxQuickSummaryCacheEntries {
					for k, v := range p.summaryCache {
						if !now.Before(v.expiresAt) {
							delete(p.summaryCache, k)
						}
					}
					if len(p.summaryCache) >= maxQuickSummaryCacheEntries {
						p.summaryCache = make(map[string]cachedQuickSummary, min(len(repos), maxQuickSummaryCacheEntries))
					}
				}
				p.summaryCache[repo.RepoRoot] = cachedQuickSummary{
					watermark: wm,
					id:        repo.ID,
					label:     repo.Name,
					expiresAt: now.Add(quickSummaryCacheTTL),
					summary:   sum,
				}
				p.summaryCacheMu.Unlock()
			}
		})
	}
	reads.Wait()
	if err := ctx.Err(); err != nil {
		return nil, snapshot.DiscoveryReport{}, err
	}
	return out, report, nil
}

func (p *MultiSQLiteProvider) ListRepositories(ctx context.Context) ([]snapshot.RepositorySummary, error) {
	out, report, err := p.ListRepositoriesWithDiscovery(ctx)
	if err != nil {
		return nil, err
	}
	if report.IssueCount > 0 {
		return out, &sqliteadapter.ScanError{Report: report}
	}
	return out, nil
}

func (p *MultiSQLiteProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	snap, found, err := p.ReadRepositorySnapshot(ctx, "")
	if !found {
		return snapshot.DisconnectedSnapshot("local-scan", "The default checkout is no longer available."), err
	}
	return snap, err
}

func (p *MultiSQLiteProvider) ReadRepositorySnapshot(ctx context.Context, repoID string) (snapshot.Snapshot, bool, error) {
	repos, report := p.discoverRepos()
	if len(repos) == 0 && isDefaultRepository(repoID) {
		snap := snapshot.DisconnectedSnapshot("local-scan", report.Summary)
		snap.Source.LocalState = report.LocalSourceState()
		disc := report
		snap.Source.Discovery = &disc
		return snap, true, nil
	}
	repo, found := p.selectRepo(repos, repoID)
	if !found {
		return snapshot.Snapshot{}, false, nil
	}
	snap, err := repo.Reader.ReadSnapshot(ctx)
	if report.IssueCount > 0 {
		disc := report
		snap.Source.Discovery = &disc
	}
	return snap, true, err
}

func (p *MultiSQLiteProvider) ReadEventPage(ctx context.Context, repoID string, opts sqliteadapter.EventPageOptions) (sqliteadapter.EventPage, bool, error) {
	repos, report := p.discoverRepos()
	if len(repos) == 0 && isDefaultRepository(repoID) {
		return sqliteadapter.EventPage{
			SchemaVersion: sqliteadapter.EventPageSchemaVersion,
			GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
			Repository:    "local-scan",
			Freshness:     "disconnected",
			Watermark:     "disconnected",
			ReadOnly:      true,
			Direction:     "tail",
			CursorStatus:  "empty",
			Notice:        report.Summary,
			Events:        []snapshot.Event{},
		}, true, nil
	}
	repo, found := p.selectRepo(repos, repoID)
	if !found {
		return sqliteadapter.EventPage{}, false, nil
	}
	page, err := repo.Reader.ReadEventPage(ctx, opts)
	return page, true, err
}

func (p *MultiSQLiteProvider) ResolveRepoRoot(repoID string) (string, bool) {
	repo, found := p.selectRepo(p.currentRepos(), repoID)
	return repo.RepoRoot, found
}

func (p *MultiSQLiteProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	repos := p.currentRepos()
	out := make([]manifold.AssemblyRepoTarget, 0, len(repos))
	for _, r := range repos {
		if r.RepoRoot != "" {
			out = append(out, manifold.AssemblyRepoTarget{ID: r.ID, RepoRoot: r.RepoRoot})
		}
	}
	return out
}

type FixtureProvider struct{}

func (p *FixtureProvider) Mode() string                         { return "fixture" }
func (p *FixtureProvider) Watermark(ctx context.Context) string { return "fixture-v1" }
func (p *FixtureProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return snapshot.FixtureSnapshot(), nil
}

type FileProvider struct {
	Path string
}

func (p *FileProvider) Mode() string { return "snapshot_file" }
func (p *FileProvider) Watermark(ctx context.Context) string {
	info, err := os.Lstat(p.Path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxSnapshotFileBytes {
		return "disconnected"
	}
	return fmt.Sprintf("file:%d:%d", info.ModTime().UnixNano(), info.Size())
}

func (p *FileProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	raw, notice := p.readCapture()
	if notice != "" {
		return snapshot.DisconnectedSnapshot("snapshot-file", notice), nil
	}
	var snap snapshot.Snapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return snapshot.DisconnectedSnapshot("snapshot-file", "Snapshot JSON file is malformed."), nil
	}
	if snap.SchemaVersion == "" {
		snap.SchemaVersion = snapshot.SchemaVersion
	} else if snap.SchemaVersion != snapshot.SchemaVersion {
		return snapshot.DisconnectedSnapshot("snapshot-file", "Unsupported snapshot schema version. Expected "+snapshot.SchemaVersion+"."), nil
	}
	snap.Source.ReadOnly = true
	if !snap.Source.Replayed || snap.Source.CapturedFreshness == "" {
		snap.Source.CapturedFreshness = snap.Source.Freshness
	}
	snap.Source.Replayed = true
	if snap.Source.Freshness == "live" {
		snap.Source.Freshness = "stale"
	}
	snap.EnsureNonNilSlices()
	if snap.Summary.TasksTotal == 0 && len(snap.Tasks) > 0 {
		snap.RecomputeSummary(snap.Summary.EventCount)
	} else {
		snap.BuildEvolutionCapsules()
		if snap.ProspectiveDelivery == nil {
			snap.BuildProspectiveDelivery(nil)
		}
		if snap.IntentCoverage == nil {
			snap.BuildIntentCoverage()
		}
		if snap.CockpitOverview == nil {
			snap.BuildCockpitOverview()
		}
		if snap.EvolutionMap == nil {
			snap.BuildEvolutionMap()
		}
	}
	if err := snap.Validate(); err != nil {
		return snapshot.DisconnectedSnapshot("snapshot-file", "Snapshot JSON file failed schema validation."), nil
	}
	return snap, nil
}

func (p *FileProvider) readCapture() ([]byte, string) {
	const changed = "Snapshot JSON file changed during the read. Retry to load a stable capture."
	info, err := os.Lstat(p.Path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, "Snapshot replay requires a readable regular JSON file."
	}
	if info.Size() > maxSnapshotFileBytes {
		return nil, "Snapshot JSON file exceeds the 16 MiB replay limit."
	}
	file, err := os.Open(p.Path)
	if err != nil {
		return nil, "Unable to read snapshot JSON file."
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !sameSnapshotFile(info, opened) {
		return nil, changed
	}
	raw, err := io.ReadAll(io.LimitReader(file, maxSnapshotFileBytes+1))
	if err != nil {
		return nil, "Unable to read snapshot JSON file."
	}
	current, err := os.Lstat(p.Path)
	if err != nil || int64(len(raw)) != info.Size() || !sameSnapshotFile(info, current) {
		return nil, changed
	}
	return raw, ""
}

func sameSnapshotFile(first, next os.FileInfo) bool {
	return next.Mode().IsRegular() && os.SameFile(first, next) && first.Size() == next.Size() && first.ModTime().Equal(next.ModTime())
}

type Options struct {
	Provider                    SnapshotProvider
	ManifoldEngine              *manifold.Engine
	InvestigationStore          *investigations.Store
	ProgramStore                *programs.Store
	SDLCHost                    *sdlc.Host
	ConnectorRegistry           *connectors.Registry
	DeliveryPlane               *delivery.Plane
	VaultBridge                 *vaultbridge.Bridge
	WarRoomStore                *warroom.Store
	ControlPlaneStore           *controlplane.Store
	ControlPlaneHosted          bool
	CrossHarnessObserver        CrossHarnessObservationSource
	VerifyAmnionToken           func(string) bool
	SecretGateCanaries          []string
	AmnionHandler               http.Handler
	AmnionStartupUnavailable    bool
	ComponentsMode              string
	InteractionDegraded         bool
	DegradedComponents          []string
	CloudConnector              *CloudConnector
	RemoteView                  *RemoteViewAuthorizer
	ReadOnly                    bool
	DecapodBinary               string
	Version                     string
	BuildCommit                 string
	BuildTime                   string
	SSEPollInterval             time.Duration
	MaxSSEStreams               int
	MaxConcurrentSnapshots      int
	SnapshotBackpressureTimeout time.Duration
	GroupManifestPath           string
	AirGapMode                  bool
	AirGapBundlePath            string
	SovereignRegion             string
	PartnerGrants               []diligence.PartnerGrant
	TerminalManager             *terminal.Manager
	WorkstationJournal          *workstation.JournalStore
	WorkloadReconciler          *workstation.WorkloadReconciler
	FrictionLog                 *workstation.FrictionLog
	PerformanceCollector        *workstation.PerformanceCollector
	PerfOptIn                   bool
	EnableDiskCache             bool
	ShutdownCh                  <-chan struct{}
}

func resolveDefaultBuildInfo() (string, string) {
	var commit, buildTime string
	if info, ok := debug.ReadBuildInfo(); ok && info != nil {
		var vcsRev, vcsTime string
		var vcsModified bool
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				vcsRev = strings.TrimSpace(setting.Value)
			case "vcs.time":
				vcsTime = strings.TrimSpace(setting.Value)
			case "vcs.modified":
				vcsModified = strings.EqualFold(strings.TrimSpace(setting.Value), "true")
			}
		}
		if vcsRev != "" {
			if len(vcsRev) > 8 {
				vcsRev = vcsRev[:8]
			}
			if vcsModified {
				vcsRev += "-dirty"
			}
			commit = vcsRev
		}
		buildTime = vcsTime
	}
	if commit == "" {
		commit = "dev"
	}
	return commit, buildTime
}

func NewHandler(opts Options) http.Handler {
	if opts.Version == "" {
		opts.Version = "5.2.0"
	}
	opts.BuildCommit = strings.TrimSpace(opts.BuildCommit)
	opts.BuildTime = strings.TrimSpace(opts.BuildTime)
	if opts.BuildCommit == "" || opts.BuildTime == "" {
		defCommit, defTime := resolveDefaultBuildInfo()
		if opts.BuildCommit == "" {
			opts.BuildCommit = defCommit
		}
		if opts.BuildTime == "" {
			opts.BuildTime = defTime
		}
	}
	if opts.SSEPollInterval <= 0 {
		opts.SSEPollInterval = 1500 * time.Millisecond
	} else if opts.SSEPollInterval < minSSEPollInterval {
		opts.SSEPollInterval = minSSEPollInterval
	}
	maxSSE := opts.MaxSSEStreams
	if maxSSE <= 0 {
		maxSSE = defaultMaxSSEStreams
	}
	maxSnaps := opts.MaxConcurrentSnapshots
	if maxSnaps <= 0 {
		maxSnaps = defaultMaxConcurrentSnapshots
	}
	snapWait := opts.SnapshotBackpressureTimeout
	if snapWait == 0 {
		snapWait = defaultSnapshotBackpressureWait
	}
	snapshotSlots := make(chan struct{}, maxSnaps)
	var activeSSE atomic.Int64
	manifoldEngine := opts.ManifoldEngine
	if manifoldEngine == nil {
		manifoldEngine = manifold.NewEngine()
	}
	investigationStore := opts.InvestigationStore
	if investigationStore == nil {
		investigationStore, _ = investigations.NewDefaultStore()
	}
	programStore := opts.ProgramStore
	if programStore == nil {
		programStore, _ = programs.NewDefaultStore()
	}
	sdlcHost := opts.SDLCHost
	if sdlcHost == nil {
		sdlcHost = sdlc.NewHost(sdlc.HostOptions{
			ExplicitConfig:   &sdlc.HostConfig{},
			DisableDiskCache: true,
		})
	}
	connectorReg := opts.ConnectorRegistry
	if connectorReg == nil {
		connectorReg = connectors.NewRegistry(connectors.RegistryOptions{})
	}
	deliveryPlane := opts.DeliveryPlane
	if deliveryPlane == nil {
		deliveryPlane = delivery.NewPlane(delivery.PlaneOptions{})
	}
	vBridge := opts.VaultBridge
	if vBridge == nil {
		vBridge = vaultbridge.New(vaultbridge.Config{Enabled: false})
	}
	warRoomStore := opts.WarRoomStore
	if warRoomStore == nil {
		warRoomStore = warroom.NewStore(nil)
	}
	controlPlaneStore := opts.ControlPlaneStore
	if controlPlaneStore == nil {
		controlPlaneStore = controlplane.NewStore(controlplane.StoreOptions{})
	}
	secretGate := NewZeroSecretGate(opts.SecretGateCanaries)
	verifyAmnionToken := opts.VerifyAmnionToken
	if verifyAmnionToken == nil {
		if v, ok := opts.AmnionHandler.(amnionTokenVerifier); ok {
			verifyAmnionToken = v.VerifySessionToken
		}
	}
	sceneCache := newSceneObservationCache(maxSceneCacheEntries, opts.EnableDiskCache)
	govTrajCache := newGovTrajectoryObservationCache(maxGovTrajectoryCacheEntries)
	sseGate := newSSELimiter(opts.MaxSSEStreams)
	wsRuntime := newWorkstationRuntime(opts, serverResourceRefs{
		sceneCache:    sceneCache,
		govTrajCache:  govTrajCache,
		activeSSE:     &activeSSE,
		maxSSE:        maxSSE,
		snapshotSlots: snapshotSlots,
		maxSnaps:      maxSnaps,
		flushRepoSummary: func() int {
			if flusher, ok := opts.Provider.(interface{ FlushQuickSummaryCache() int }); ok {
				return flusher.FlushQuickSummaryCache()
			}
			return 0
		},
	}, secretGate)

	staticFiles := map[string]string{
		"/":                                           "morphogenesis/index.html",
		"/index.html":                                 "morphogenesis/index.html",
		"/classic":                                    "index.html",
		"/classic/":                                   "index.html",
		"/classic/index.html":                         "index.html",
		"/darkmatter-ui.js":                           "darkmatter-ui.js",
		"/darkmatter-ui.css":                          "darkmatter-ui.css",
		"/amnion-ui.js":                               "amnion-ui.js",
		"/standalone.js":                              "standalone.js",
		"/standalone.css":                             "standalone.css",
		"/morphogenesis":                              "morphogenesis/index.html",
		"/morphogenesis/":                             "morphogenesis/index.html",
		"/morphogenesis/index.html":                   "morphogenesis/index.html",
		"/morphogenesis/morphogenesis.js":             "morphogenesis/morphogenesis.js",
		"/morphogenesis/topology_layout.js":           "morphogenesis/topology_layout.js",
		"/morphogenesis/spatial_query.js":             "morphogenesis/spatial_query.js",
		"/morphogenesis/reasoning_algebra.js":         "morphogenesis/reasoning_algebra.js",
		"/morphogenesis/reasoning_program.js":         "morphogenesis/reasoning_program.js",
		"/morphogenesis/design_space.js":              "morphogenesis/design_space.js",
		"/morphogenesis/split_comparator.js":          "morphogenesis/split_comparator.js",
		"/morphogenesis/webgl2_engine.js":             "morphogenesis/webgl2_engine.js",
		"/morphogenesis/superstructure_controller.js": "morphogenesis/superstructure_controller.js",
		"/morphogenesis/preview_adapter.js":           "morphogenesis/preview_adapter.js",
		"/morphogenesis/local_http_adapter.js":        "morphogenesis/local_http_adapter.js",
		"/morphogenesis/renderer.js":                  "morphogenesis/renderer.js",
		"/morphogenesis/superstructure.css":           "morphogenesis/superstructure.css",
		"/morphogenesis/style.css":                    "morphogenesis/style.css",
		"/morphogenesis/workspace_substrate.js":       "morphogenesis/workspace_substrate.js",
		"/morphogenesis/workspace_mesh3d.js":          "morphogenesis/workspace_mesh3d.js",
		"/morphogenesis/workspace_planar.js":          "morphogenesis/workspace_planar.js",
		"/morphogenesis/workspace_amnion.js":          "morphogenesis/workspace_amnion.js",
		"/morphogenesis/workstation_perf.js":          "morphogenesis/workstation_perf.js",
		"/morphogenesis/workstation_shell.js":         "morphogenesis/workstation_shell.js",
		"/morphogenesis/workstation_commands.js":      "morphogenesis/workstation_commands.js",
		"/morphogenesis/terminal_surface.js":          "morphogenesis/terminal_surface.js",
		"/morphogenesis/browser_surface.js":           "morphogenesis/browser_surface.js",
		"/morphogenesis/workspace_shell.js":           "morphogenesis/workspace_shell.js",
		"/morphogenesis/workspace.css":                "morphogenesis/workspace.css",
		"/vendor/xterm/xterm.mjs":                     "vendor/xterm/xterm.mjs",
		"/vendor/xterm/addon-fit.mjs":                 "vendor/xterm/addon-fit.mjs",
		"/vendor/xterm/xterm.css":                     "vendor/xterm/xterm.css",
		"/assets/obsidian-fluted-plate.jpg":           "assets/obsidian-fluted-plate.jpg",
	}
	contentTypes := map[string]string{
		"index.html":                                 "text/html; charset=utf-8",
		"darkmatter-ui.js":                           "application/javascript; charset=utf-8",
		"darkmatter-ui.css":                          "text/css; charset=utf-8",
		"amnion-ui.js":                               "application/javascript; charset=utf-8",
		"standalone.js":                              "application/javascript; charset=utf-8",
		"standalone.css":                             "text/css; charset=utf-8",
		"morphogenesis/index.html":                   "text/html; charset=utf-8",
		"morphogenesis/morphogenesis.js":             "application/javascript; charset=utf-8",
		"morphogenesis/topology_layout.js":           "application/javascript; charset=utf-8",
		"morphogenesis/spatial_query.js":             "application/javascript; charset=utf-8",
		"morphogenesis/reasoning_algebra.js":         "application/javascript; charset=utf-8",
		"morphogenesis/reasoning_program.js":         "application/javascript; charset=utf-8",
		"morphogenesis/design_space.js":              "application/javascript; charset=utf-8",
		"morphogenesis/split_comparator.js":          "application/javascript; charset=utf-8",
		"morphogenesis/webgl2_engine.js":             "application/javascript; charset=utf-8",
		"morphogenesis/superstructure_controller.js": "application/javascript; charset=utf-8",
		"morphogenesis/preview_adapter.js":           "application/javascript; charset=utf-8",
		"morphogenesis/local_http_adapter.js":        "application/javascript; charset=utf-8",
		"morphogenesis/renderer.js":                  "application/javascript; charset=utf-8",
		"morphogenesis/superstructure.css":           "text/css; charset=utf-8",
		"morphogenesis/style.css":                    "text/css; charset=utf-8",
		"morphogenesis/workspace_substrate.js":       "application/javascript; charset=utf-8",
		"morphogenesis/workspace_mesh3d.js":          "application/javascript; charset=utf-8",
		"morphogenesis/workspace_planar.js":          "application/javascript; charset=utf-8",
		"morphogenesis/workspace_amnion.js":          "application/javascript; charset=utf-8",
		"morphogenesis/workstation_perf.js":          "application/javascript; charset=utf-8",
		"morphogenesis/workstation_shell.js":         "application/javascript; charset=utf-8",
		"morphogenesis/workstation_commands.js":      "application/javascript; charset=utf-8",
		"morphogenesis/terminal_surface.js":          "application/javascript; charset=utf-8",
		"morphogenesis/browser_surface.js":           "application/javascript; charset=utf-8",
		"morphogenesis/workspace_shell.js":           "application/javascript; charset=utf-8",
		"morphogenesis/workspace.css":                "text/css; charset=utf-8",
		"vendor/xterm/xterm.mjs":                     "application/javascript; charset=utf-8",
		"vendor/xterm/addon-fit.mjs":                 "application/javascript; charset=utf-8",
		"vendor/xterm/xterm.css":                     "text/css; charset=utf-8",
		"assets/obsidian-fluted-plate.jpg":           "image/jpeg",
	}

	remoteViewActive := opts.RemoteView != nil && opts.RemoteView.Enabled()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if wsRuntime.perfCollector.Enabled() {
			started := time.Now()
			cat := perfCategoryForPath(r.URL.Path)
			defer func() {
				wsRuntime.perfCollector.RecordOperation(cat, time.Since(started))
			}()
		}
		setSecurityHeaders(w)
		activeProvider := opts.Provider
		var remotePrincipal RemoteViewPrincipal
		var remoteAuditRepo string
		sseAuditRecorded := false

		if remoteViewActive {
			setRemoteViewResponseHeaders(w)

			if hasUnsafeRequestPath(r) {
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  "anonymous",
					OrgID:      opts.RemoteView.OrgID(),
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: http.StatusBadRequest,
					Decision:   "deny",
					Reason:     "path_traversal",
				})
				writeJSONError(w, http.StatusBadRequest, "invalid_path", "Path traversal is not permitted.")
				return
			}

			if !opts.RemoteView.HostAllowed(r) {
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  "anonymous",
					OrgID:      opts.RemoteView.OrgID(),
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: http.StatusForbidden,
					Decision:   "deny",
					Reason:     "host_forbidden",
				})
				writeJSONError(w, http.StatusForbidden, "host_forbidden", "Host is not authorized for remote view access.")
				return
			}

			p, authStatus, authCode, authReason := opts.RemoteView.AuthenticateRequest(r)
			if authStatus != http.StatusOK {
				if authStatus == http.StatusUnauthorized {
					if authCode == "missing_token" {
						w.Header().Set("WWW-Authenticate", `Bearer realm="darkmatter"`)
					} else {
						w.Header().Set("WWW-Authenticate", `Bearer realm="darkmatter", error="invalid_token"`)
					}
				}
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  nonEmptyOr(p.Principal, "anonymous"),
					TokenID:    p.TokenID,
					OrgID:      nonEmptyOr(p.OrgID, opts.RemoteView.OrgID()),
					Repo:       strings.TrimSpace(r.URL.Query().Get("repo")),
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: authStatus,
					Decision:   "deny",
					Reason:     authReason,
				})
				if reqClass := sourceRequestClassForPath(r.URL.Path); reqClass != "" {
					writeSourceReadError(w, r, authStatus, authCode, remoteViewAuthErrorMessage(authCode), reqClass, "", "", "", true)
				} else {
					writeJSONError(w, authStatus, authCode, remoteViewAuthErrorMessage(authCode))
				}
				return
			}
			remotePrincipal = p

			if blockCode, blockMsg, blocked := isRemoteViewWorkstationOrTerminalRoute(r.URL.Path); blocked {
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  p.Principal,
					TokenID:    p.TokenID,
					OrgID:      p.OrgID,
					Repo:       strings.TrimSpace(r.URL.Query().Get("repo")),
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: http.StatusForbidden,
					Decision:   "deny",
					Reason:     blockCode,
				})
				writeJSONError(w, http.StatusForbidden, blockCode, blockMsg)
				return
			}

			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				if r.Method == http.MethodPost && isControlPlanePath(r.URL.Path) {
					opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
						Principal:  p.Principal,
						TokenID:    p.TokenID,
						OrgID:      p.OrgID,
						Repo:       strings.TrimSpace(r.URL.Query().Get("repo")),
						Path:       r.URL.Path,
						Method:     r.Method,
						StatusCode: http.StatusForbidden,
						Decision:   "deny",
						Reason:     "control_plane_read_only",
					})
					secretGate.ServeGated(w, r, func(gw http.ResponseWriter, _ *http.Request) {
						writeJSON(gw, http.StatusForbidden, map[string]any{
							"error":            controlplane.ErrCodeControlPlaneReadOnly,
							"message":          "Control-plane mutations are strictly forbidden in remote authenticated read-only view.",
							"read_only":        true,
							"grants_readiness": false,
						})
					})
					return
				}
				w.Header().Set("Allow", "GET, HEAD")
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  p.Principal,
					TokenID:    p.TokenID,
					OrgID:      p.OrgID,
					Repo:       strings.TrimSpace(r.URL.Query().Get("repo")),
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: http.StatusMethodNotAllowed,
					Decision:   "deny",
					Reason:     "method_not_allowed",
				})
				writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Remote authenticated view is strictly read-only; only GET and HEAD are permitted.")
				return
			}

			if blockCode, blockMsg, blocked := isRemoteViewForbiddenRoute(r.URL.Path); blocked {
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  p.Principal,
					TokenID:    p.TokenID,
					OrgID:      p.OrgID,
					Repo:       strings.TrimSpace(r.URL.Query().Get("repo")),
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: http.StatusForbidden,
					Decision:   "deny",
					Reason:     "route_forbidden",
				})
				writeJSONError(w, http.StatusForbidden, blockCode, blockMsg)
				return
			}

			auditRepo, scopeStatus, scopeCode, scopeMsg, scopeReason := validateRemoteViewRepoScope(r, p, opts.Provider)
			if scopeStatus != http.StatusOK {
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  p.Principal,
					TokenID:    p.TokenID,
					OrgID:      p.OrgID,
					Repo:       auditRepo,
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: scopeStatus,
					Decision:   "deny",
					Reason:     scopeReason,
				})
				if reqClass := sourceRequestClassForPath(r.URL.Path); reqClass != "" {
					writeSourceReadError(w, r, scopeStatus, scopeCode, scopeMsg, reqClass, "", "", "", scopeStatus == http.StatusForbidden)
				} else {
					writeJSONError(w, scopeStatus, scopeCode, scopeMsg)
				}
				return
			}
			remoteAuditRepo = auditRepo
			activeProvider = wrapScopedProvider(opts.Provider, p)

			cw := &statusCapturingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			w = cw
			defer func() {
				if sseAuditRecorded {
					return
				}
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  p.Principal,
					TokenID:    p.TokenID,
					OrgID:      p.OrgID,
					Repo:       remoteAuditRepo,
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: cw.statusCode,
					Decision:   "allow",
					Reason:     "authorized",
				})
			}()
		} else {
			if reason := accountRequestRejection(r); reason != "" {
				writeJSONError(w, http.StatusForbidden, "local_request_required", reason)
				return
			}

			if hasUnsafeRequestPath(r) {
				writeJSONError(w, http.StatusBadRequest, "invalid_path", "Path traversal is not permitted.")
				return
			}

			if opts.AmnionHandler != nil && r.URL.Path != "/api/amnion/v1/spatial-query" && (r.URL.Path == "/api/amnion/v1" || strings.HasPrefix(r.URL.Path, "/api/amnion/v1/")) {
				opts.AmnionHandler.ServeHTTP(w, r)
				return
			}

			if r.URL.Path == "/api/v1/workstation" || strings.HasPrefix(r.URL.Path, "/api/v1/workstation/") {
				wsRuntime.handleWorkstationRoute(w, r)
				return
			}

			if r.URL.Path == "/api/v1/terminal/sessions" || strings.HasPrefix(r.URL.Path, "/api/v1/terminal/sessions/") {
				wsRuntime.handleTerminalRoute(w, r)
				return
			}

			if opts.AirGapMode && (r.URL.Path == "/api/v1/cloud" || strings.HasPrefix(r.URL.Path, "/api/v1/cloud/")) {
				w.Header().Set("Cache-Control", "no-store")
				writeJSONError(w, http.StatusForbidden, "unsupported_in_air_gap", "External Darkmatter Pro routes are blocked fail-closed in Sovereign Air-Gap mode (zero external network egress).")
				return
			}

			if opts.CloudConnector != nil && strings.HasPrefix(r.URL.Path, "/api/v1/cloud/") {
				switch r.URL.Path {
				case "/api/v1/cloud/status":
					if r.Method != http.MethodGet {
						w.Header().Set("Allow", "GET")
						writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/v1/cloud/status.")
						return
					}
					opts.CloudConnector.handleStatus(w, r)
					return
				case "/api/v1/cloud/login":
					if r.Method != http.MethodPost {
						w.Header().Set("Allow", "POST")
						writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/cloud/login.")
						return
					}
					opts.CloudConnector.handleLogin(w, r)
					return
				case cloudAuthCallbackPath, "/api/v1/cloud/account", "/api/v1/cloud/account/logout", "/api/v1/cloud/account/sync", cloudAccountAvatarPath:
					if opts.CloudConnector.Account == nil {
						writeJSONError(w, http.StatusNotFound, "not_found", "GitHub account sign-in is not configured in this session.")
						return
					}
					wantMethod := http.MethodPost
					if r.URL.Path == cloudAuthCallbackPath || r.URL.Path == cloudAccountAvatarPath || r.URL.Path == "/api/v1/cloud/account" {
						wantMethod = http.MethodGet
					}
					if r.Method != wantMethod {
						w.Header().Set("Allow", wantMethod)
						writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use "+wantMethod+" for "+r.URL.Path+".")
						return
					}
					switch r.URL.Path {
					case cloudAuthCallbackPath:
						opts.CloudConnector.handleAuthCallback(w, r)
					case "/api/v1/cloud/account":
						opts.CloudConnector.handleAccountStatus(w, r)
					case "/api/v1/cloud/account/logout":
						opts.CloudConnector.handleAccountLogout(w, r)
					case "/api/v1/cloud/account/sync":
						opts.CloudConnector.handleAccountSync(w, r)
					default:
						opts.CloudConnector.handleAccountAvatar(w, r)
					}
					return
				case "/api/v1/cloud/snapshot":
					if r.Method != http.MethodGet {
						w.Header().Set("Allow", "GET")
						writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/v1/cloud/snapshot.")
						return
					}
					opts.CloudConnector.handleSnapshot(w, r)
					return
				case "/api/v1/cloud/billing":
					if r.Method != http.MethodPost {
						w.Header().Set("Allow", "POST")
						writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/cloud/billing.")
						return
					}
					opts.CloudConnector.handleBillingPortal(w, r)
					return
				case "/api/v1/cloud/members":
					if r.Method != http.MethodPost {
						w.Header().Set("Allow", "POST")
						writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/cloud/members.")
						return
					}
					opts.CloudConnector.handleAddMember(w, r)
					return
				case "/api/v1/cloud/init-backend":
					if r.Method != http.MethodPost {
						w.Header().Set("Allow", "POST")
						writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/cloud/init-backend.")
						return
					}
					opts.CloudConnector.handleInitBackend(w, r)
					return
				}
			}

			if r.URL.Path == "/api/codebase/v1/reason" {
				if r.Method != http.MethodPost {
					w.Header().Set("Allow", "POST")
					writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for read-only /api/codebase/v1/reason evaluation.")
					return
				}
				serveCodebaseReason(w, r, opts.Provider)
				return
			}

			if r.URL.Path == "/api/codebase/v1/program" || r.URL.Path == "/api/codebase/v1/programs/evaluate" {
				if r.Method != http.MethodPost {
					w.Header().Set("Allow", "POST")
					writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for read-only analytical DAG program evaluation.")
					return
				}
				serveCodebaseProgram(w, r, opts.Provider)
				return
			}

			if r.URL.Path == "/api/codebase/v1/counterfactual" {
				if r.Method != http.MethodPost {
					w.Header().Set("Allow", "POST")
					writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for read-only /api/codebase/v1/counterfactual evaluation.")
					return
				}
				serveCodebaseCounterfactual(w, r, opts.Provider)
				return
			}

			if r.URL.Path == "/api/codebase/v1/design-space" {
				if r.Method != http.MethodPost {
					w.Header().Set("Allow", "POST")
					writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for read-only /api/codebase/v1/design-space evaluation.")
					return
				}
				serveCodebaseDesignSpace(w, r, opts.Provider)
				return
			}

			if r.URL.Path == "/api/codebase/v1/design-space/temporal-drift" {
				if r.Method != http.MethodPost {
					w.Header().Set("Allow", "POST")
					writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for read-only /api/codebase/v1/design-space/temporal-drift evaluation.")
					return
				}
				serveCodebaseDesignSpaceTemporalDrift(w, r, opts.Provider)
				return
			}

			if r.URL.Path == "/api/codebase/v1/sensitivity" {
				if r.Method != http.MethodGet {
					w.Header().Set("Allow", "GET")
					writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for read-only /api/codebase/v1/sensitivity evaluation.")
					return
				}
				serveCodebaseSensitivity(w, r, opts.Provider)
				return
			}

			if r.URL.Path == "/api/investigations/v1" || strings.HasPrefix(r.URL.Path, "/api/investigations/v1/") {
				serveInvestigationsV1(w, r, opts.Provider, investigationStore)
				return
			}

			if r.URL.Path == "/api/programs/v1" || strings.HasPrefix(r.URL.Path, "/api/programs/v1/") {
				serveProgramsV1(w, r, opts.Provider, programStore)
				return
			}

			if r.URL.Path == "/api/sdlc/v1/refresh" {
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					serveSDLCRefresh(gw, gr, opts.Provider, sdlcHost, verifyAmnionToken)
				})
				return
			}
			if r.URL.Path == "/api/sdlc/v1/test" {
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					serveSDLCTest(gw, gr, opts.Provider, sdlcHost, verifyAmnionToken)
				})
				return
			}

			switch r.URL.Path {
			case "/api/delivery/v1/policy":
				if r.Method == http.MethodPost {
					secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
						serveDeliveryPolicyPost(gw, gr, opts.Provider, deliveryPlane, verifyAmnionToken)
					})
					return
				}
			case "/api/delivery/v1/preview":
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					if gr.Method != http.MethodPost {
						gw.Header().Set("Allow", "POST")
						writeJSONError(gw, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/delivery/v1/preview.")
						return
					}
					serveDeliveryPreview(gw, gr, opts.Provider, deliveryPlane, verifyAmnionToken)
				})
				return
			case "/api/delivery/v1/execute":
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					if gr.Method != http.MethodPost {
						gw.Header().Set("Allow", "POST")
						writeJSONError(gw, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/delivery/v1/execute.")
						return
					}
					serveDeliveryExecute(gw, gr, opts.Provider, deliveryPlane, verifyAmnionToken)
				})
				return
			case "/api/delivery/v1/rollback":
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					if gr.Method != http.MethodPost {
						gw.Header().Set("Allow", "POST")
						writeJSONError(gw, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/delivery/v1/rollback.")
						return
					}
					serveDeliveryRollback(gw, gr, opts.Provider, deliveryPlane, verifyAmnionToken)
				})
				return
			case "/api/delivery/v1/hooks":
				if r.Method == http.MethodPost {
					secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
						serveDeliveryHooksPost(gw, gr, opts.Provider, deliveryPlane, verifyAmnionToken)
					})
					return
				}
			}

			if sessionID, subAct, ok := parseWarRoomPath(r.URL.Path); ok && r.Method == http.MethodPost {
				if subAct == "list" {
					secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
						serveWarRoomCreate(gw, gr, opts.Provider, sdlcHost, deliveryPlane, warRoomStore, verifyAmnionToken)
					})
					return
				}
				if subAct == "events" {
					secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
						serveWarRoomEventPost(gw, gr, sessionID, warRoomStore, verifyAmnionToken)
					})
					return
				}
			}

			if r.URL.Path == "/api/v1/sandbox/simulate" && r.Method == http.MethodPost {
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					serveSandboxSimulate(gw, gr, opts.Provider, manifoldEngine, sdlcHost, deliveryPlane, verifyAmnionToken)
				})
				return
			}

			if rawDomain, ok := parseControlPlaneDomainPath(r.URL.Path); ok && r.Method == http.MethodPost {
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					serveControlPlaneDomainPost(
						gw, gr, rawDomain, controlPlaneStore, opts.Provider, sdlcHost, connectorReg,
						deliveryPlane, vBridge, warRoomStore, opts.GroupManifestPath, opts.AirGapMode,
						opts.SovereignRegion, opts.PartnerGrants, opts.AmnionHandler != nil,
						opts.ControlPlaneHosted && !opts.AirGapMode, verifyAmnionToken,
					)
				})
				return
			}
			if isControlPlanePath(r.URL.Path) && r.Method != http.MethodGet && r.Method != http.MethodHead {
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, _ *http.Request) {
					gw.Header().Set("Allow", "GET, HEAD")
					writeJSONError(gw, http.StatusMethodNotAllowed, "method_not_allowed", "Control-plane manifest and agent-config endpoints are strictly read-only (GET/HEAD).")
				})
				return
			}

			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				w.Header().Set("Allow", "GET, HEAD")
				writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Darkmatter is strictly read-only; only GET and HEAD are permitted.")
				return
			}
		}

		switch r.URL.Path {
		case "/api/v1/health":
			w.Header().Set("Cache-Control", "no-store")
			mode := "disconnected"
			if activeProvider != nil {
				mode = activeProvider.Mode()
			}
			projectionKind, modeLabel := classifyObservationMode(mode)
			componentsMode := strings.TrimSpace(opts.ComponentsMode)
			if componentsMode == "" {
				if opts.AmnionHandler == nil && !opts.AmnionStartupUnavailable {
					componentsMode = "disabled"
				} else {
					componentsMode = "unconfigured"
				}
			}
			startupUnavailable := !remoteViewActive && opts.AmnionStartupUnavailable && opts.AmnionHandler == nil
			interactionDegraded := !remoteViewActive && (opts.InteractionDegraded || startupUnavailable)
			resp := map[string]any{
				"status":                     "ok",
				"mode":                       mode,
				"projection_kind":            projectionKind,
				"is_fixture":                 mode == "fixture",
				"mode_label":                 modeLabel,
				"version":                    opts.Version,
				"build_commit":               opts.BuildCommit,
				"read_only":                  true,
				"observation_read_only":      true,
				"governance_model":           "session_native_autonomous",
				"mandatory_approval_ui":      false,
				"amnion_enabled":             !remoteViewActive && opts.AmnionHandler != nil,
				"amnion_startup_unavailable": startupUnavailable,
				"interaction_degraded":       interactionDegraded,
				"components_mode":            componentsMode,
				"cloud_connect_enabled":      !remoteViewActive && !opts.AirGapMode && opts.CloudConnector != nil,
				"air_gap_enforced":           opts.AirGapMode,
				"sse_active_streams":         activeSSE.Load(),
				"sse_max_streams":            maxSSE,
			}
			if opts.BuildTime != "" {
				resp["build_time"] = opts.BuildTime
			}
			if len(opts.DegradedComponents) > 0 {
				degradedCopy := make([]string, len(opts.DegradedComponents))
				copy(degradedCopy, opts.DegradedComponents)
				resp["degraded_components"] = degradedCopy
			}
			if !remoteViewActive {
				if dp, ok := activeProvider.(DiscoveryProvider); ok {
					resp["discovery"] = dp.DiscoveryReport()
				}
			}
			if remoteViewActive {
				resp["remote_view_enabled"] = true
				resp["remote_view"] = map[string]any{
					"schema_version": RemoteViewSchemaVersion,
					"org_id":         remotePrincipal.OrgID,
					"principal":      remotePrincipal.Principal,
					"allowed_repos":  remotePrincipal.AllowedRepos,
					"read_only":      true,
				}
			}
			writeJSON(w, http.StatusOK, resp)
			return

		case "/api/v1/remote-view/status":
			if !remoteViewActive {
				writeJSONError(w, http.StatusNotFound, "not_found", "Resource not found.")
				return
			}
			setRemoteViewResponseHeaders(w)
			writeJSON(w, http.StatusOK, map[string]any{
				"schema_version": RemoteViewSchemaVersion,
				"enabled":        true,
				"read_only":      true,
				"org_id":         remotePrincipal.OrgID,
				"principal":      remotePrincipal.Principal,
				"token_id":       remotePrincipal.TokenID,
				"allowed_repos":  remotePrincipal.AllowedRepos,
				"expires_at":     remotePrincipal.ExpiresAt.UTC().Format(time.RFC3339),
			})
			return

		case "/api/v1/repositories":
			w.Header().Set("Cache-Control", "no-store")
			list, disc, err := collectRepositoriesWithDiscovery(r.Context(), activeProvider)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "repositories_unavailable", "Unable to list local repositories.")
				return
			}
			payload := map[string]any{
				"repositories": list,
				"read_only":    true,
			}
			if disc != nil && !remoteViewActive {
				payload["discovery"] = disc
			}
			writeJSON(w, http.StatusOK, payload)
			return

		case "/api/v1/horizon":
			w.Header().Set("Cache-Control", "no-store")
			list, disc, err := collectRepositoriesWithDiscovery(r.Context(), activeProvider)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "horizon_unavailable", "Unable to build organization horizon summary.")
				return
			}
			hz := buildHorizonSnapshot(list)
			if disc != nil && !remoteViewActive {
				hz.Discovery = disc
			}
			writeJSON(w, http.StatusOK, hz)
			return

		case "/api/v1/inbox":
			w.Header().Set("Cache-Control", "no-store")
			list, err := collectRepositorySummaries(r.Context(), activeProvider)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "inbox_unavailable", "Unable to build portfolio attention inbox.")
				return
			}
			writeJSON(w, http.StatusOK, buildPortfolioInbox(r.Context(), activeProvider, list))
			return

		case "/api/v1/snapshot":
			w.Header().Set("Cache-Control", "no-store")
			repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
			if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
				writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
				return
			}
			releaseSlot, acquired := acquireBackpressureSlot(r.Context(), snapshotSlots, snapWait)
			if !acquired {
				wsRuntime.perfCollector.RecordBackpressureReject()
				w.Header().Set("Retry-After", "1")
				writeJSONError(w, http.StatusServiceUnavailable, "snapshot_backpressure", "Snapshot read concurrency budget exhausted; retry shortly.")
				return
			}
			defer releaseSlot()
			if mp, ok := activeProvider.(MultiRepoProvider); ok {
				snap, found, err := mp.ReadRepositorySnapshot(r.Context(), repoID)
				if !found {
					writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
					return
				}
				if err != nil && snap.SchemaVersion == "" {
					snap = snapshot.DisconnectedSnapshot(repoID, "Read-only snapshot temporarily unavailable.")
				}
				snap.Source.ReadOnly = true
				if snap.Capsules == nil {
					snap.BuildEvolutionCapsules()
				}
				trimLargeInlineConstellation(&snap)
				writeJSON(w, http.StatusOK, snap)
				return
			}
			if !isDefaultRepository(repoID) {
				writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
				return
			}
			if activeProvider == nil {
				snap := snapshot.DisconnectedSnapshot("unconnected", "")
				if snap.Capsules == nil {
					snap.BuildEvolutionCapsules()
				}
				writeJSON(w, http.StatusOK, snap)
				return
			}
			snap, err := activeProvider.ReadSnapshot(r.Context())
			if err != nil && snap.SchemaVersion == "" {
				snap = snapshot.DisconnectedSnapshot("unconnected", "Read-only snapshot temporarily unavailable.")
			}
			snap.Source.ReadOnly = true
			if snap.Capsules == nil {
				snap.BuildEvolutionCapsules()
			}
			trimLargeInlineConstellation(&snap)
			writeJSON(w, http.StatusOK, snap)
			return

		case "/api/v1/events/page":
			w.Header().Set("Cache-Control", "no-store")
			releaseSlot, acquired := acquireBackpressureSlot(r.Context(), snapshotSlots, snapWait)
			if !acquired {
				wsRuntime.perfCollector.RecordBackpressureReject()
				w.Header().Set("Retry-After", "1")
				writeJSONError(w, http.StatusServiceUnavailable, "snapshot_backpressure", "Event page concurrency budget exhausted; retry shortly.")
				return
			}
			defer releaseSlot()
			serveEventPage(w, r, activeProvider)
			return

		case "/api/v1/delivery", "/api/scene/v1/delivery":
			serveProspectiveDelivery(w, r, activeProvider)
			return

		case "/api/v1/capsules":
			w.Header().Set("Cache-Control", "no-store")
			repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
			if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
				writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
				return
			}
			var snap snapshot.Snapshot
			if mp, ok := activeProvider.(MultiRepoProvider); ok {
				var found bool
				var err error
				snap, found, err = mp.ReadRepositorySnapshot(r.Context(), repoID)
				if !found {
					writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
					return
				}
				if err != nil && snap.SchemaVersion == "" {
					snap = snapshot.DisconnectedSnapshot(repoID, "Read-only snapshot temporarily unavailable.")
				}
			} else if !isDefaultRepository(repoID) {
				writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
				return
			} else if activeProvider == nil {
				snap = snapshot.DisconnectedSnapshot("unconnected", "")
			} else {
				var err error
				snap, err = activeProvider.ReadSnapshot(r.Context())
				if err != nil && snap.SchemaVersion == "" {
					snap = snapshot.DisconnectedSnapshot("unconnected", "Read-only snapshot temporarily unavailable.")
				}
			}
			snap.Source.ReadOnly = true
			if snap.Capsules == nil {
				snap.BuildEvolutionCapsules()
			}
			if snap.Capsules != nil && snap.Capsules.ClusteringDigest != "" {
				w.Header().Set("X-Darkmatter-Clustering-Digest", snap.Capsules.ClusteringDigest)
			}
			writeJSON(w, http.StatusOK, snap.Capsules)
			return

		case "/api/v1/intent-coverage":
			serveIntentCoverageV1(w, r, activeProvider)
			return

		case "/api/v1/cockpit":
			serveCockpitV1(w, r, activeProvider)
			return

		case "/api/v1/evolution-map":
			serveEvolutionMapV1(w, r, activeProvider, manifoldEngine)
			return

		case "/api/v1/events":
			repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
			if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
				writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
				return
			}
			var checkActive func() bool
			if remoteViewActive {
				sseAuditRecorded = true
				opts.RemoteView.RecordAudit(RemoteViewAuditEntry{
					Principal:  remotePrincipal.Principal,
					TokenID:    remotePrincipal.TokenID,
					OrgID:      remotePrincipal.OrgID,
					Repo:       remoteAuditRepo,
					Path:       r.URL.Path,
					Method:     r.Method,
					StatusCode: http.StatusOK,
					Decision:   "allow",
					Reason:     "authorized",
				})
				tokenID := remotePrincipal.TokenID
				checkActive = func() bool {
					return opts.RemoteView.IsPrincipalActive(tokenID)
				}
			}
			serveSSE(w, r, activeProvider, repoID, opts.SSEPollInterval, sseGate, &activeSSE, opts.ShutdownCh, checkActive)
			return

		case "/api/v1/activity":
			serveActivityV1(w, r, activeProvider, false)
			return

		case "/api/v1/explorer":
			serveExplorerV1(w, r, activeProvider)
			return

		case "/api/v1/adapter/evidence":
			serveAdapterEvidence(w, r, activeProvider)
			return

		case "/api/v1/sessions/cross-harness":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveCrossHarnessSessions(gw, gr, activeProvider, opts.CrossHarnessObserver, remoteViewActive, remotePrincipal, wsRuntime.perfCollector)
			})
			return

		case "/api/v1/evolution-capsules":
			serveEvolutionCapsules(w, r, activeProvider)
			return

		case "/api/manifold", "/api/v1/manifold":
			serveManifold(w, r, activeProvider, manifoldEngine)
			return

		case "/api/manifold/lineage", "/api/v1/manifold/lineage":
			serveManifoldLineage(w, r, activeProvider, manifoldEngine)
			return

		case "/api/manifold/source-history", "/api/v1/manifold/source-history":
			serveSourceHistory(w, r, activeProvider)
			return

		case "/api/manifold/source-revision", "/api/v1/manifold/source-revision":
			serveSourceRevision(w, r, activeProvider)
			return

		case "/api/manifold/projection", "/api/v1/manifold/projection":
			serveManifoldProjection(w, r, activeProvider, manifoldEngine)
			return

		case "/api/manifold/assembly", "/api/v1/manifold/assembly":
			serveManifoldAssembly(w, r, activeProvider, manifoldEngine)
			return

		case "/api/v1/constellation":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				if isFleetConstellationQuery(gr) {
					serveFleetConstellation(gw, gr, activeProvider, sdlcHost, opts.GroupManifestPath, remoteViewActive, remotePrincipal)
					return
				}
				serveValidationConstellation(gw, gr, activeProvider, manifoldEngine, sceneCache, true)
			})
			return

		case "/api/v1/constellation/fleet":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveFleetConstellation(gw, gr, activeProvider, sdlcHost, opts.GroupManifestPath, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/constellation/matrix":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveConvergenceMatrix(gw, gr, activeProvider, sdlcHost, opts.GroupManifestPath, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/constellation/blast-radius":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveFleetBlastRadius(gw, gr, activeProvider, sdlcHost, opts.GroupManifestPath, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/workbench/pr":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveWorkbenchPR(gw, gr, activeProvider, sdlcHost, remoteViewActive, !remoteViewActive && opts.AmnionHandler != nil)
			})
			return

		case "/api/v1/perspectives/validate":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				servePermalinkValidate(gw, gr, secretGate)
			})
			return

		case "/api/v1/lenses/security":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSecurityLens(gw, gr, activeProvider, sdlcHost, vBridge, remoteViewActive)
			})
			return

		case "/api/v1/lenses/inquisition":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveInquisitionCockpit(gw, gr, activeProvider, sdlcHost, remoteViewActive)
			})
			return

		case "/api/v1/steering/overview":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSteeringOverview(gw, gr, activeProvider, sdlcHost, vBridge, deliveryPlane, !remoteViewActive && opts.AmnionHandler != nil, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/identity/cockpit":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveIdentityCockpit(gw, gr, activeProvider, sdlcHost, deliveryPlane, opts.RemoteView, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/scorecards/overview":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveScorecardsOverview(gw, gr, activeProvider, sdlcHost, deliveryPlane, opts.GroupManifestPath, !remoteViewActive && opts.AmnionHandler != nil, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/scorecards/briefing":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveScorecardsBriefing(gw, gr, activeProvider, sdlcHost, deliveryPlane, opts.GroupManifestPath, !remoteViewActive && opts.AmnionHandler != nil, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/marketplace/catalog":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveMarketplaceCatalog(gw, gr, activeProvider, remoteViewActive)
			})
			return

		case "/api/v1/sandbox/overview":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSandboxOverview(gw, gr, activeProvider, manifoldEngine, sdlcHost, deliveryPlane, !remoteViewActive && verifyAmnionToken != nil, remoteViewActive)
			})
			return

		case "/api/v1/sandbox/simulate":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, _ *http.Request) {
				gw.Header().Set("Allow", "POST")
				writeJSONError(gw, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/sandbox/simulate.")
			})
			return

		case "/api/v1/diligence/room":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveDiligenceRoom(gw, gr, activeProvider, manifoldEngine, sdlcHost, deliveryPlane, opts.AirGapMode, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/diligence/airgap":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveDiligenceAirGap(gw, gr, activeProvider, opts.AirGapMode, opts.AirGapBundlePath, opts.SovereignRegion, remoteViewActive)
			})
			return

		case "/api/v1/diligence/partner":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveDiligencePartner(gw, gr, activeProvider, manifoldEngine, sdlcHost, deliveryPlane, opts.AirGapMode, opts.PartnerGrants, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/v1/formal/strata":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveFormalStrata(gw, gr, activeProvider, remoteViewActive)
			})
			return

		case "/api/v1/formal/pq-graph":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveFormalPQGraph(gw, gr, activeProvider, sdlcHost, remoteViewActive)
			})
			return

		case "/api/v1/formal/outcomes":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveFormalOutcomes(gw, gr, activeProvider, sdlcHost, deliveryPlane, remoteViewActive)
			})
			return

		case "/api/v1/control-plane/manifest":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveControlPlaneManifest(
					gw, gr, controlPlaneStore, activeProvider, sdlcHost, connectorReg,
					deliveryPlane, vBridge, warRoomStore, opts.GroupManifestPath, opts.AirGapMode,
					opts.SovereignRegion, opts.PartnerGrants, !remoteViewActive && opts.AmnionHandler != nil,
					opts.ControlPlaneHosted && !opts.AirGapMode, remoteViewActive, remotePrincipal,
				)
			})
			return

		case "/api/v1/control-plane/agent-config":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveControlPlaneAgentConfig(
					gw, gr, controlPlaneStore, activeProvider, sdlcHost, connectorReg,
					deliveryPlane, vBridge, warRoomStore, opts.GroupManifestPath, opts.AirGapMode,
					opts.SovereignRegion, opts.PartnerGrants, !remoteViewActive && opts.AmnionHandler != nil,
					opts.ControlPlaneHosted && !opts.AirGapMode, remoteViewActive, remotePrincipal,
				)
			})
			return

		case "/api/scene/v1":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSceneV1(gw, gr, activeProvider, manifoldEngine, sceneCache)
			})
			return

		case "/api/scene/v1/constellation":
			serveValidationConstellation(w, r, activeProvider, manifoldEngine, sceneCache, false)
			return

		case "/api/scene/v1/atlas", "/api/v1/atlas":
			serveSceneAtlas(w, r, activeProvider, manifoldEngine, sceneCache)
			return

		case "/api/scene/v1/intent-coverage":
			serveSceneIntentCoverageV1(w, r, activeProvider, manifoldEngine, sceneCache)
			return

		case "/api/scene/v1/activity":
			serveActivityV1(w, r, activeProvider, true)
			return

		case "/api/scene/v1/explorer":
			serveSceneExplorerV1(w, r, activeProvider, manifoldEngine, sceneCache)
			return

		case "/api/scene/v1/cockpit":
			serveSceneCockpitV1(w, r, activeProvider, manifoldEngine, sceneCache)
			return

		case "/api/scene/v1/evolution-map":
			serveSceneEvolutionMapV1(w, r, activeProvider, manifoldEngine, sceneCache)
			return

		case "/api/scene/v1/reentry-delta", "/api/scene/v1/supervisory":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSceneReentryDelta(gw, gr, activeProvider, manifoldEngine, opts.DecapodBinary, sceneCache)
			})
			return

		case "/api/scene/v1/return-to-work-briefing":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSceneReturnToWorkBriefing(gw, gr, activeProvider, manifoldEngine, opts.DecapodBinary, sceneCache, remoteViewActive, remotePrincipal)
			})
			return

		case "/api/scene/v1/intervention-preview":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSceneInterventionPreview(gw, gr, activeProvider, manifoldEngine, opts.DecapodBinary, sceneCache)
			})
			return

		case "/api/codebase/v1/history":
			serveCodebaseHistory(w, r, activeProvider)
			return

		case "/api/codebase/v1/mesh":
			serveCodebaseMesh(w, r, activeProvider)
			return

		case "/api/codebase/v1/component-history":
			serveCodebaseComponentHistory(w, r, activeProvider)
			return

		case "/api/codebase/v1/component-detail":
			serveCodebaseComponentDetail(w, r, activeProvider)
			return

		case "/api/codebase/v1/overlay":
			serveCodebaseOverlay(w, r, activeProvider)
			return

		case "/api/codebase/v1/trajectory":
			serveCodebaseTrajectory(w, r, activeProvider)
			return

		case "/api/codebase/v1/ecosystem":
			serveCodebaseEcosystem(w, r, activeProvider)
			return

		case "/api/codebase/v1/metrics":
			serveCodebaseMetrics(w, r, activeProvider)
			return

		case "/api/codebase/v1/epochs":
			serveCodebaseEpochs(w, r, activeProvider)
			return

		case "/api/codebase/v1/epoch":
			serveCodebaseEpochDetail(w, r, activeProvider)
			return

		case "/api/codebase/v1/source":
			serveCodebaseSource(w, r, activeProvider)
			return

		case "/api/codebase/v1/diff":
			serveCodebaseDiff(w, r, activeProvider)
			return

		case "/api/codebase/v1/git/refs":
			serveCodebaseGitRefs(w, r, activeProvider)
			return

		case "/api/codebase/v1/git/commits":
			serveCodebaseGitCommits(w, r, activeProvider)
			return

		case "/api/codebase/v1/git/commit":
			serveCodebaseGitCommit(w, r, activeProvider)
			return

		case "/api/codebase/v1/git/tree":
			serveCodebaseGitTree(w, r, activeProvider)
			return

		case "/api/codebase/v1/tracked-context":
			serveCodebaseTrackedContext(w, r, activeProvider)
			return

		case "/api/codebase/v1/symbols":
			serveCodebaseSymbols(w, r, activeProvider)
			return

		case "/api/codebase/v1/surgical":
			serveCodebaseSurgical(w, r, activeProvider)
			return

		case "/api/codebase/v1/fusion":
			serveCodebaseFusion(w, r, activeProvider)
			return

		case "/api/amnion/v1/spatial-query":
			serveSpatialAmnionQuery(w, r, activeProvider)
			return

		case "/api/governance/v1/trajectory":
			serveGovernanceTrajectory(w, r, activeProvider, manifoldEngine, sceneCache, govTrajCache)
			return

		case "/api/sdlc/v1/status":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSDLCStatus(gw, gr, activeProvider, sdlcHost)
			})
			return

		case "/api/sdlc/v1/observation":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSDLCObservation(gw, gr, activeProvider, sdlcHost)
			})
			return

		case "/api/sdlc/v1/component":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSDLCComponent(gw, gr, activeProvider, sdlcHost)
			})
			return

		case "/api/v1/infra/summary":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveInfraSummary(gw, gr, activeProvider, sdlcHost)
			})
			return

		case "/api/v1/infra/cbom":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveInfraCBOM(gw, gr, activeProvider, sdlcHost)
			})
			return

		case "/api/v1/secrets/status":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSecretsStatus(gw, gr, vBridge)
			})
			return

		case "/api/sdlc/v1/connectors":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveSDLCConnectorsList(gw, gr, activeProvider, connectorReg)
			})
			return

		case "/api/delivery/v1/policy":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveDeliveryPolicyGet(gw, gr, activeProvider, deliveryPlane)
			})
			return

		case "/api/delivery/v1/adapters":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveDeliveryAdapters(gw, gr, deliveryPlane)
			})
			return

		case "/api/delivery/v1/hooks":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveDeliveryHooksGet(gw, gr, activeProvider, deliveryPlane)
			})
			return

		case "/api/delivery/v1/receipts":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveDeliveryReceipts(gw, gr, activeProvider, deliveryPlane)
			})
			return

		case "/api/v1/discovery/illuminate":
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveDiscoveryIlluminate(gw, gr, activeProvider, sdlcHost, connectorReg, deliveryPlane, remoteViewActive)
			})
			return
		}

		if connID, act, ok := parseConnectorSubroute(r.URL.Path); ok {
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				if act == "observe" {
					serveSDLCConnectorObserve(gw, gr, activeProvider, connectorReg, connID)
					return
				}
				serveSDLCConnectorHealth(gw, gr, activeProvider, connectorReg, connID)
			})
			return
		}

		if sessionID, subAct, ok := parseWarRoomPath(r.URL.Path); ok {
			canMutate := !remoteViewActive && verifyAmnionToken != nil
			switch subAct {
			case "list":
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					serveWarRoomSessionsList(gw, gr, activeProvider, sdlcHost, deliveryPlane, warRoomStore, canMutate, remoteViewActive, remotePrincipal)
				})
				return
			case "events":
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, _ *http.Request) {
					gw.Header().Set("Allow", "POST")
					writeJSONError(gw, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/warroom/sessions/{id}/events.")
				})
				return
			default:
				if subAct == "detail" && (r.URL.Query().Get("stream") == "1" || strings.Contains(r.Header.Get("Accept"), "text/event-stream")) {
					serveWarRoomSessionSSE(w, r, sessionID, activeProvider, sdlcHost, deliveryPlane, warRoomStore, secretGate, canMutate, remoteViewActive, remotePrincipal)
					return
				}
				secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
					serveWarRoomSessionGet(gw, gr, sessionID, subAct, activeProvider, sdlcHost, deliveryPlane, warRoomStore, canMutate, remoteViewActive, remotePrincipal)
				})
				return
			}
		}

		if extID, ok := parseMarketplaceWizardID(r.URL.Path); ok {
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveMarketplaceWizard(gw, gr, extID, remoteViewActive)
			})
			return
		}

		if rawDomain, ok := parseControlPlaneDomainPath(r.URL.Path); ok {
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, gr *http.Request) {
				serveControlPlaneDomainGet(
					gw, gr, rawDomain, controlPlaneStore, activeProvider, sdlcHost, connectorReg,
					deliveryPlane, vBridge, warRoomStore, opts.GroupManifestPath, opts.AirGapMode,
					opts.SovereignRegion, opts.PartnerGrants, !remoteViewActive && opts.AmnionHandler != nil,
					opts.ControlPlaneHosted && !opts.AirGapMode, remoteViewActive, remotePrincipal,
				)
			})
			return
		}

		if isZeroSecretGatedPath(r.URL.Path) {
			secretGate.ServeGated(w, r, func(gw http.ResponseWriter, _ *http.Request) {
				writeJSONError(gw, http.StatusNotFound, "not_found", "Resource not found.")
			})
			return
		}

		assetName, ok := staticFiles[r.URL.Path]
		if !ok {
			writeJSONError(w, http.StatusNotFound, "not_found", "Resource not found.")
			return
		}
		data, err := fs.ReadFile(web.Assets, assetName)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "asset_unavailable", "Embedded asset unavailable.")
			return
		}
		w.Header().Set("Content-Type", contentTypes[assetName])
		if remoteViewActive {
			setRemoteViewResponseHeaders(w)
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	})
}

func remoteViewAuthErrorMessage(code string) string {
	switch code {
	case "missing_token":
		return "Bearer token is required for remote authenticated view."
	case "token_expired":
		return "Remote view bearer token has expired."
	case "token_revoked":
		return "Remote view bearer token has been revoked."
	case "tenant_forbidden":
		return "Token is not authorized for the requested organization."
	default:
		return "Remote view bearer token is invalid."
	}
}

type snapshotNotification struct {
	Watermark      string `json:"watermark"`
	ReadOnly       bool   `json:"read_only,omitempty"`
	CursorStatus   string `json:"cursor_status,omitempty"`
	ResyncRequired bool   `json:"resync_required,omitempty"`
	ResyncReason   string `json:"resync_reason,omitempty"`
	ActivityCursor string `json:"activity_cursor,omitempty"`
}

func acquireBackpressureSlot(ctx context.Context, slots chan struct{}, wait time.Duration) (func(), bool) {
	select {
	case slots <- struct{}{}:
		return func() { <-slots }, true
	default:
	}
	if wait <= 0 {
		return nil, false
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case slots <- struct{}{}:
		return func() { <-slots }, true
	case <-ctx.Done():
		return nil, false
	case <-timer.C:
		return nil, false
	}
}

func isValidOpaqueSSECursor(raw string) bool {
	if len(raw) != 64 {
		return false
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func serveEventPage(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	limit := sqliteadapter.DefaultEventPageLimit
	if rawLim := strings.TrimSpace(q.Get("limit")); rawLim != "" {
		v, err := strconv.Atoi(rawLim)
		if err != nil || v < 1 || v > sqliteadapter.MaxEventPageLimit {
			writeJSONError(w, http.StatusBadRequest, "invalid_limit", fmt.Sprintf("Limit must be an integer between 1 and %d.", sqliteadapter.MaxEventPageLimit))
			return
		}
		limit = v
	}
	var afterSeq, beforeSeq int64
	if rawAfter := strings.TrimSpace(q.Get("after_seq")); rawAfter != "" {
		v, err := strconv.ParseInt(rawAfter, 10, 64)
		if err != nil || v < 0 {
			writeJSONError(w, http.StatusBadRequest, "invalid_after_seq", "after_seq must be a non-negative integer.")
			return
		}
		afterSeq = v
	}
	if rawBefore := strings.TrimSpace(q.Get("before_seq")); rawBefore != "" {
		v, err := strconv.ParseInt(rawBefore, 10, 64)
		if err != nil || v <= 0 {
			writeJSONError(w, http.StatusBadRequest, "invalid_before_seq", "before_seq must be a positive integer.")
			return
		}
		beforeSeq = v
	}
	stream := strings.TrimSpace(q.Get("stream"))
	if stream != "" && !safeEventStreamQueryPattern.MatchString(stream) {
		writeJSONError(w, http.StatusBadRequest, "invalid_stream", "Invalid event stream filter.")
		return
	}
	tier := strings.ToLower(strings.TrimSpace(q.Get("tier")))
	switch tier {
	case "", "all", "milestone", "heartbeat", "system":
	default:
		writeJSONError(w, http.StatusBadRequest, "invalid_tier", "Tier must be all, milestone, heartbeat, or system.")
		return
	}
	cursor := strings.TrimSpace(q.Get("cursor"))
	if len(cursor) > 512 {
		writeJSONError(w, http.StatusBadRequest, "invalid_cursor", "Cursor exceeds maximum length.")
		return
	}

	opts := sqliteadapter.EventPageOptions{
		Cursor:    cursor,
		AfterSeq:  afterSeq,
		BeforeSeq: beforeSeq,
		Limit:     limit,
		Stream:    stream,
		Tier:      tier,
	}

	if ep, ok := provider.(EventPageProvider); ok {
		page, found, err := ep.ReadEventPage(r.Context(), repoID, opts)
		if !found {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		if err != nil && page.SchemaVersion == "" {
			page = sqliteadapter.EventPage{
				SchemaVersion: sqliteadapter.EventPageSchemaVersion,
				GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
				Repository:    repoID,
				Freshness:     "disconnected",
				Watermark:     "disconnected",
				ReadOnly:      true,
				Direction:     "tail",
				Limit:         limit,
				CursorStatus:  "empty",
				Notice:        "Read-only event page temporarily unavailable.",
				Events:        []snapshot.Event{},
			}
		}
		page.ReadOnly = true
		writeJSON(w, http.StatusOK, page)
		return
	}

	if provider != nil && provider.Mode() == "fixture" {
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		fix := snapshot.FixtureSnapshot()
		evs := make([]snapshot.Event, 0, min(len(fix.Events), limit))
		for _, ev := range fix.Events {
			if len(evs) >= limit {
				break
			}
			ev.Payload = nil
			evs = append(evs, ev)
		}
		reset := cursor != ""
		status := "ok"
		reason := ""
		if reset {
			status = "cursor_reset"
			reason = "fixture_cursor_reset"
		}
		writeJSON(w, http.StatusOK, sqliteadapter.EventPage{
			SchemaVersion:     sqliteadapter.EventPageSchemaVersion,
			GeneratedAt:       time.Now().UTC().Format(time.RFC3339),
			Repository:        fix.Source.Repository,
			CheckoutID:        fix.Source.CheckoutID,
			Freshness:         "fixture",
			Watermark:         fix.Source.Watermark,
			ReadOnly:          true,
			Direction:         "tail",
			Limit:             limit,
			Returned:          len(evs),
			CursorStatus:      status,
			CursorReset:       reset,
			CursorResetReason: reason,
			Events:            evs,
		})
		return
	}

	writeJSONError(w, http.StatusNotFound, "event_page_unavailable", "Incremental event pagination requires a local SQLite provider.")
}

func writeSnapshotNotification(w io.Writer, event, id string, notice snapshotNotification) {
	data, _ := json.Marshal(notice)
	fmt.Fprintf(w, "event: %s\ndata: %s\nid: %s\n\n", event, data, id)
}

func classifyObservationMode(mode string) (projectionKind, modeLabel string) {
	switch mode {
	case "fixture":
		return "offline_fixture", "OFFLINE FIXTURE (demonstration data; not live repository truth)"
	case "snapshot_file":
		return "snapshot_replay", "SAVED SNAPSHOT REPLAY (historical capture; not live repository truth)"
	case "local_sqlite":
		return "real_projection", "REAL PROJECTION (local read-only repository observation)"
	default:
		return "disconnected", "DISCONNECTED (no active repository source)"
	}
}

func serveSSE(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, repoID string, interval time.Duration, limiter *sseLimiter, activeSSE *atomic.Int64, shutdownCh <-chan struct{}, checkActive func() bool) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSONError(w, http.StatusInternalServerError, "streaming_unsupported", "Streaming unsupported.")
		return
	}
	requestedCursor := r.Header.Get("Last-Event-ID")
	if !validateSSECursorHeader(requestedCursor) {
		writeJSONError(w, http.StatusBadRequest, "invalid_cursor", "Invalid Last-Event-ID header.")
		return
	}
	getWM := func() (string, bool) {
		if mp, ok := provider.(MultiRepoProvider); ok {
			return mp.RepositoryWatermark(r.Context(), repoID)
		}
		if !isDefaultRepository(repoID) {
			return "", false
		}
		if provider == nil {
			return "", true
		}
		return provider.Watermark(r.Context()), true
	}

	lastWM, found := getWM()
	if !found {
		writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
		return
	}
	cursor := func(watermark string) string {
		return fmt.Sprintf("%x", sha256.Sum256([]byte(repoID+"\x00"+watermark)))
	}
	id := cursor(lastWM)
	connected := snapshotNotification{
		Watermark:      lastWM,
		ReadOnly:       true,
		ActivityCursor: currentActivityResumeCursor(r.Context(), provider, repoID),
	}
	emitCursorReset := false
	resetReason := ""
	requested := strings.TrimSpace(requestedCursor)
	if requested == "" {
		requested = strings.TrimSpace(r.URL.Query().Get("cursor"))
	}
	if requested != "" {
		if requested == id {
			connected.CursorStatus = "current"
		} else {
			connected.CursorStatus = "superseded"
			connected.ResyncRequired = true
			if !isValidOpaqueSSECursor(requested) {
				resetReason = "invalid_cursor"
			} else {
				resetReason = "cursor_superseded_or_restart"
			}
			connected.ResyncReason = resetReason
			emitCursorReset = true
		}
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	if r.Method != http.MethodHead {
		if !limiter.acquire() {
			w.Header().Set("Retry-After", "5")
			writeJSONError(w, http.StatusTooManyRequests, "too_many_streams", "Too many concurrent event streams.")
			return
		}
		if activeSSE != nil {
			activeSSE.Add(1)
			defer activeSSE.Add(-1)
		}
		defer limiter.release()
	}

	w.WriteHeader(http.StatusOK)
	writeSnapshotNotification(w, "connected", id, connected)
	if emitCursorReset {
		writeSnapshotNotification(w, "cursor_reset", id, snapshotNotification{
			Watermark:      lastWM,
			ReadOnly:       true,
			CursorStatus:   "cursor_reset",
			ResyncRequired: true,
			ResyncReason:   resetReason,
		})
	}
	flusher.Flush()

	if r.Method == http.MethodHead {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	notifier, _ := provider.(WatermarkNotifier)
	var notifyCh <-chan struct{}
	if notifier != nil {
		notifyCh = notifier.WatermarkChanged()
	}

	checkAndEmit := func() bool {
		if checkActive != nil && !checkActive() {
			return false
		}
		wm, found := getWM()
		if !found {
			writeSnapshotNotification(w, "snapshot_changed", "", snapshotNotification{Watermark: "disconnected"})
			flusher.Flush()
			return false
		}
		if wm != lastWM {
			lastWM = wm
			writeSnapshotNotification(w, "snapshot_changed", cursor(wm), snapshotNotification{
				Watermark:      wm,
				ActivityCursor: currentActivityResumeCursor(r.Context(), provider, repoID),
			})
			flusher.Flush()
		}
		return true
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case <-shutdownCh:
			return
		case <-notifyCh:
			if notifier != nil {
				notifyCh = notifier.WatermarkChanged()
			}
			if !checkAndEmit() {
				return
			}
		case <-ticker.C:
			if !checkAndEmit() {
				return
			}
		}
	}
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", StrictCSP)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
}

const maxInlineConstellationBindings = 64

func trimLargeInlineConstellation(snap *snapshot.Snapshot) {
	if snap == nil {
		return
	}
	if snap.ValidationConstellation != nil && len(snap.ValidationConstellation.Bindings) > maxInlineConstellationBindings {
		snap.ValidationConstellation = nil
	}
	if snap.IntentCoverage != nil && (len(snap.IntentCoverage.Obligations) > maxInlineConstellationBindings || len(snap.IntentCoverage.Graph.Nodes) > maxInlineConstellationBindings*2) {
		snap.IntentCoverage = nil
	}
	if snap.ProspectiveDelivery != nil && (len(snap.ProspectiveDelivery.RequiredEvidence) > maxInlineConstellationBindings || len(snap.ProspectiveDelivery.RemainingObligations) > maxInlineConstellationBindings) {
		snap.ProspectiveDelivery = nil
	}
	if snap.CockpitOverview != nil && len(snap.Tasks) > maxInlineConstellationBindings*4 {
		snap.CockpitOverview = nil
	}
	if snap.EvolutionMap != nil && len(snap.Tasks) > maxInlineConstellationBindings*4 {
		snap.EvolutionMap = nil
	}
	if snap.Capsules != nil && (len(snap.Capsules.Items) > maxInlineConstellationBindings || len(snap.Tasks) > maxInlineConstellationBindings*4) {
		trimmed := *snap.Capsules
		items := make([]snapshot.EvolutionCapsule, len(snap.Capsules.Items))
		copy(items, snap.Capsules.Items)
		for i := range items {
			items[i].Contract = nil
		}
		trimmed.Items = items
		snap.Capsules = &trimmed
	}
}

var jsonWriterPool = sync.Pool{
	New: func() any {
		return bufio.NewWriterSize(io.Discard, 32*1024)
	},
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	bw := jsonWriterPool.Get().(*bufio.Writer)
	bw.Reset(w)
	_ = json.NewEncoder(bw).Encode(payload)
	_ = bw.Flush()
	bw.Reset(io.Discard)
	jsonWriterPool.Put(bw)
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]any{
		"error":   code,
		"message": RedactSecretText(message),
	})
}

func collectRepositorySummaries(ctx context.Context, provider SnapshotProvider) ([]snapshot.RepositorySummary, error) {
	list, _, err := collectRepositoriesWithDiscovery(ctx, provider)
	return list, err
}

func collectRepositoriesWithDiscovery(ctx context.Context, provider SnapshotProvider) ([]snapshot.RepositorySummary, *snapshot.DiscoveryReport, error) {
	if provider == nil {
		return []snapshot.RepositorySummary{}, nil, nil
	}
	if dp, ok := provider.(DiscoveryProvider); ok {
		list, report, err := dp.ListRepositoriesWithDiscovery(ctx)
		if err != nil {
			return nil, nil, err
		}
		list = append([]snapshot.RepositorySummary{}, list...)
		for i := range list {
			dims := snapshot.ClassifyRepositoryDimensions(list[i])
			list[i].Dimensions = &dims
			list[i].Posture = snapshot.ClassifyRepositoryPosture(list[i])
		}
		disambiguateDuplicateClones(list)
		return list, &report, nil
	}
	if mp, ok := provider.(MultiRepoProvider); ok {
		list, err := mp.ListRepositories(ctx)
		var scanErr *sqliteadapter.ScanError
		var disc *snapshot.DiscoveryReport
		if err != nil {
			if errors.As(err, &scanErr) {
				r := scanErr.Report
				disc = &r
			} else {
				return nil, nil, err
			}
		}
		list = append([]snapshot.RepositorySummary{}, list...)
		for i := range list {
			dims := snapshot.ClassifyRepositoryDimensions(list[i])
			list[i].Dimensions = &dims
			list[i].Posture = snapshot.ClassifyRepositoryPosture(list[i])
		}
		disambiguateDuplicateClones(list)
		return list, disc, nil
	}
	snap, _ := provider.ReadSnapshot(ctx)
	humanAtt := 0
	openObligations := 0
	failedProofs := 0
	for _, a := range snap.Attention {
		if a.Category == "unresolved_obligation" {
			openObligations++
		}
		if a.Category == "failed_proof" {
			failedProofs++
		}
		if a.RequiresHumanAction && a.Category != "claimed_unverified_gap" {
			humanAtt++
		}
	}
	if snap.Summary.TasksBlocked > humanAtt {
		humanAtt = snap.Summary.TasksBlocked
	}
	canonicalKey := ""
	canonicalProven := false
	if strings.Contains(snap.Source.Repository, "/") {
		canonicalKey = strings.ToLower(strings.TrimSpace(snap.Source.Repository))
		canonicalProven = true
	}
	single := snapshot.RepositorySummary{
		ID:                      "default",
		Name:                    snap.Source.Repository,
		Label:                   snap.Source.Repository,
		CanonicalKey:            canonicalKey,
		CanonicalIdentityProven: canonicalProven,
		Mode:                    snap.Source.Mode,
		Freshness:               snap.Source.Freshness,
		Replayed:                snap.Source.Replayed,
		AttentionBreakdown: &snapshot.AttentionBreakdown{
			HumanDecisions:    snap.Summary.TasksBlocked + openObligations,
			BlockedTasks:      snap.Summary.TasksBlocked,
			OpenObligations:   openObligations,
			FailedProofs:      failedProofs,
			StaleLeases:       snap.Summary.TasksStaleLeased,
			ClaimedUnverified: snap.Summary.TasksClaimedDone,
		},
		ActiveAgents:               snap.Summary.ActiveAgents,
		TasksOpen:                  snap.Summary.TasksOpen,
		TasksInProgress:            snap.Summary.TasksInProgress,
		TasksBlocked:               snap.Summary.TasksBlocked,
		TasksDone:                  snap.Summary.TasksDone,
		TasksVerifiedDone:          snap.Summary.TasksVerifiedDone,
		TasksClaimedDone:           snap.Summary.TasksClaimedDone,
		TasksActiveLeased:          snap.Summary.TasksActiveLeased,
		TasksStaleLeased:           snap.Summary.TasksStaleLeased,
		ProofsApplicableCount:      snap.Summary.ProofsApplicableCount,
		ProofsCurrentVerifiedCount: snap.Summary.ProofsCurrentVerifiedCount,
		ProofsStaleCount:           snap.Summary.ProofsStaleCount,
		ProofsFailedCount:          snap.Summary.ProofsFailedCount,
		ProofsContradictoryCount:   snap.Summary.ProofsContradictoryCount,
		ProofsUnknownBindingCount:  snap.Summary.ProofsUnknownBindingCount,
		GravityMass:                len(snap.GravityWells),
		AttentionCount:             len(snap.Attention),
		HumanAttentionCount:        humanAtt,
		EventCount:                 snap.Summary.EventCount,
		EventCountIsLowerBound:     snap.Summary.EventCountIsLowerBound,
		Watermark:                  snap.Source.Watermark,
	}
	singleDims := snapshot.ClassifyRepositoryDimensions(single)
	single.Dimensions = &singleDims
	single.Posture = snapshot.ClassifyRepositoryPosture(single)
	return []snapshot.RepositorySummary{single}, nil, nil
}

func shortCheckoutTag(id string) string {
	trimmed := strings.TrimSpace(id)
	if len(trimmed) <= 12 {
		return trimmed
	}
	if strings.HasPrefix(trimmed, "checkout-") && len(trimmed) > 17 {
		return trimmed[len(trimmed)-8:]
	}
	return trimmed[:12]
}

func perfCategoryForPath(p string) string {
	switch {
	case p == "/api/v1/snapshot":
		return "snapshot"
	case p == "/api/v1/repositories" || p == "/api/v1/horizon" || p == "/api/v1/inbox":
		return "repositories"
	case p == "/api/scene/v1" || strings.HasPrefix(p, "/api/scene/v1/"):
		return "scene"
	case p == "/api/v1/events/page" || p == "/api/v1/events":
		return "event_page"
	case p == "/api/v1/sessions/cross-harness":
		return "cross_harness"
	case strings.HasPrefix(p, "/api/v1/terminal/"):
		return "terminal"
	case strings.HasPrefix(p, "/api/v1/workstation/"):
		return "workstation"
	case strings.HasPrefix(p, "/api/codebase/"):
		return "codebase"
	case p == "/" || strings.HasPrefix(p, "/morphogenesis") || strings.HasPrefix(p, "/vendor/") || strings.HasPrefix(p, "/assets/"):
		return "static_ui"
	default:
		return "other"
	}
}

func disambiguateDuplicateClones(repos []snapshot.RepositorySummary) {
	n := len(repos)
	if n == 0 {
		return
	}
	cloneFirst := make(map[string]int, n)
	var cloneDups map[string][]int
	for i := range repos {
		if strings.TrimSpace(repos[i].Label) == "" {
			if strings.TrimSpace(repos[i].Name) != "" {
				repos[i].Label = repos[i].Name
			} else {
				repos[i].Label = repos[i].ID
			}
		}
		key := strings.ToLower(strings.TrimSpace(repos[i].CanonicalKey))
		if !repos[i].CanonicalIdentityProven {
			if key != "" && strings.Contains(key, "/") {
				repos[i].CanonicalIdentityProven = true
			} else if key == "" && strings.Contains(repos[i].Name, "/") {
				key = strings.ToLower(strings.TrimSpace(repos[i].Name))
				repos[i].CanonicalKey = key
				repos[i].CanonicalIdentityProven = true
			}
		}
		if repos[i].CanonicalIdentityProven && key != "" {
			repos[i].CanonicalKey = key
			if first, seen := cloneFirst[key]; !seen {
				cloneFirst[key] = i
			} else {
				if cloneDups == nil {
					cloneDups = make(map[string][]int)
				}
				if len(cloneDups[key]) == 0 {
					cloneDups[key] = []int{first, i}
				} else {
					cloneDups[key] = append(cloneDups[key], i)
				}
			}
		}
	}
	for _, idxs := range cloneDups {
		for _, idx := range idxs {
			repos[idx].IsDuplicateClone = true
			repos[idx].CloneGroupCount = len(idxs)
		}
	}

	labelFirst := make(map[string]int, n)
	var labelDups map[string][]int
	for i := range repos {
		lk := strings.ToLower(strings.TrimSpace(repos[i].Label))
		if first, seen := labelFirst[lk]; !seen {
			labelFirst[lk] = i
		} else {
			if labelDups == nil {
				labelDups = make(map[string][]int)
			}
			if len(labelDups[lk]) == 0 {
				labelDups[lk] = []int{first, i}
			} else {
				labelDups[lk] = append(labelDups[lk], i)
			}
		}
	}
	if len(cloneDups) == 0 && len(labelDups) == 0 {
		return
	}

	disambiguateGroup := func(idxs []int) {
		checkoutFreq := make(map[string]int, len(idxs))
		hintFreq := make(map[string]int, len(idxs))
		for _, idx := range idxs {
			if c := strings.TrimSpace(repos[idx].CheckoutName); c != "" {
				checkoutFreq[strings.ToLower(c)]++
			}
			if h := strings.TrimSpace(repos[idx].CheckoutPathHint); h != "" {
				hintFreq[strings.ToLower(h)]++
			}
		}
		for _, idx := range idxs {
			base := strings.TrimSpace(repos[idx].Name)
			if base == "" {
				base = strings.TrimSpace(repos[idx].Label)
			}
			tag := ""
			if c := strings.TrimSpace(repos[idx].CheckoutName); c != "" && checkoutFreq[strings.ToLower(c)] == 1 {
				tag = c
			} else if h := strings.TrimSpace(repos[idx].CheckoutPathHint); h != "" && hintFreq[strings.ToLower(h)] == 1 {
				tag = h
			} else {
				tag = shortCheckoutTag(repos[idx].ID)
			}
			if tag != "" && !strings.Contains(repos[idx].Label, "["+tag+"]") {
				repos[idx].Label = fmt.Sprintf("%s [%s]", base, tag)
			}
		}
	}
	var handled map[int]bool
	if len(cloneDups) > 0 {
		handled = make(map[int]bool)
		for _, idxs := range cloneDups {
			disambiguateGroup(idxs)
			for _, idx := range idxs {
				handled[idx] = true
			}
		}
	}
	for _, idxs := range labelDups {
		var pending []int
		for _, idx := range idxs {
			if !handled[idx] {
				pending = append(pending, idx)
			}
		}
		if len(pending) > 1 {
			disambiguateGroup(pending)
		}
	}

	finalFirst := make(map[string]int, n)
	var finalDups map[string][]int
	for i := range repos {
		lk := strings.ToLower(strings.TrimSpace(repos[i].Label))
		if first, seen := finalFirst[lk]; !seen {
			finalFirst[lk] = i
		} else {
			if finalDups == nil {
				finalDups = make(map[string][]int)
			}
			if len(finalDups[lk]) == 0 {
				finalDups[lk] = []int{first, i}
			} else {
				finalDups[lk] = append(finalDups[lk], i)
			}
		}
	}
	for _, idxs := range finalDups {
		for _, idx := range idxs {
			if repos[idx].ID != "" {
				repos[idx].Label = fmt.Sprintf("%s [%s]", repos[idx].Label, repos[idx].ID)
			}
		}
	}
}

func buildHorizonSnapshot(repos []snapshot.RepositorySummary) snapshot.HorizonSnapshot {
	if repos == nil {
		repos = []snapshot.RepositorySummary{}
	}
	disambiguateDuplicateClones(repos)
	canonicalSeen := map[string]bool{}
	totals := snapshot.HorizonTotals{
		RepositoriesTotal: len(repos),
	}
	for i := range repos {
		r := &repos[i]
		dims := snapshot.ClassifyRepositoryDimensions(*r)
		r.Dimensions = &dims
		if !r.Replayed {
			r.Posture = snapshot.ClassifyRepositoryPosture(*r)
		}
		isPrimaryCanonical := true
		if r.CanonicalIdentityProven && r.CanonicalKey != "" {
			if !canonicalSeen[r.CanonicalKey] {
				canonicalSeen[r.CanonicalKey] = true
				totals.CanonicalRepositoriesTotal++
			} else {
				totals.DuplicateClonesCount++
				isPrimaryCanonical = false
			}
		} else {
			totals.CanonicalRepositoriesTotal++
		}
		if r.Replayed {
			continue
		}
		switch r.Posture {
		case "quiet_verified":
			totals.QuietVerifiedCount++
		case "active_verified":
			totals.ActiveVerifiedCount++
		case "busy_unproven":
			totals.BusyUnprovenCount++
		case "attention_required":
			totals.AttentionRequiredCount++
		}
		if dims.Activity == "active" {
			totals.ActiveReposCount++
		}
		switch dims.Assurance {
		case "verified":
			totals.VerifiedReposCount++
		case "mixed":
			totals.MixedAssuranceReposCount++
		case "claimed_only", "unproven":
			totals.UnprovenReposCount++
		}
		switch dims.Attention {
		case "human_required":
			totals.HumanAttentionReposCount++
		case "hygiene":
			totals.HygieneAttentionReposCount++
		}
		if r.HasLiveVerifiedOutcomes() {
			totals.RepositoriesWithReportedVerification++
			totals.TotalVerifiedDone += r.TasksVerifiedDone
			if isPrimaryCanonical {
				totals.CanonicalVerifiedDone += r.TasksVerifiedDone
			}
		}
		if r.HasActiveWork() {
			totals.RepositoriesWithActiveWork++
		}
		if r.HasReportedAttention() {
			totals.RepositoriesWithReportedAttention++
		}
		if r.Freshness != "live" {
			totals.RepositoriesWithoutLiveObservation++
		}
		effHuman := r.EffectiveHumanAttention()
		totals.TotalClaimedUnverified += r.TasksClaimedDone
		totals.TotalActiveLeases += r.TasksActiveLeased
		totals.TotalStaleLeases += r.TasksStaleLeased
		totals.TotalBlockedTasks += r.TasksBlocked
		totals.TotalHumanAttention += effHuman
		if isPrimaryCanonical {
			totals.CanonicalClaimedUnverified += r.TasksClaimedDone
			totals.CanonicalBlockedTasks += r.TasksBlocked
			totals.CanonicalHumanAttention += effHuman
		}
		totals.TotalHumanAttentionIsLowerBound = totals.TotalHumanAttentionIsLowerBound || r.AttentionCountIsLowerBound
	}
	return snapshot.HorizonSnapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		ReadOnly:      true,
		Totals:        totals,
		Repositories:  repos,
	}
}

type portfolioInboxItem struct {
	ID                        string   `json:"id"`
	CanonicalDecisionID       string   `json:"canonical_decision_id"`
	RepoID                    string   `json:"repo_id"`
	RepoLabel                 string   `json:"repo_label"`
	Category                  string   `json:"category"`
	GovernanceState           string   `json:"governance_state"`
	Severity                  string   `json:"severity"`
	RequiresHumanAction       bool     `json:"requires_human_action"`
	MandatoryApprovalRequired bool     `json:"mandatory_approval_required"`
	Title                     string   `json:"title"`
	Detail                    string   `json:"detail"`
	Count                     int      `json:"count,omitempty"`
	Provenance                []string `json:"provenance,omitempty"`
	Freshness                 string   `json:"freshness"`
}

func buildPortfolioInbox(ctx context.Context, provider SnapshotProvider, repos []snapshot.RepositorySummary) map[string]any {
	items := make([]portfolioInboxItem, 0, len(repos)*2)
	autonomousCount := 0
	evidencePendingCount := 0
	rejectedOrBlockedCount := 0
	externalBlockerCount := 0
	verifiedCompletionCount := 0
	for _, r := range repos {
		if r.Freshness == "disconnected" {
			externalBlockerCount++
			items = append(items, portfolioInboxItem{
				ID:                        "inbox:external:" + r.ID,
				CanonicalDecisionID:       "external_blocker:" + r.ID,
				RepoID:                    r.ID,
				RepoLabel:                 r.Label,
				Category:                  "external_blocker",
				GovernanceState:           "external_blocker",
				Severity:                  "medium",
				RequiresHumanAction:       false,
				MandatoryApprovalRequired: false,
				Title:                     "External prerequisite: repository store unavailable",
				Detail:                    "Local Decapod store could not be read for " + r.Label + "; observed truthfully without mandatory approval prompts.",
				Freshness:                 r.Freshness,
			})
			continue
		}
		if r.TasksBlocked > 0 || r.HumanAttentionCount > 0 {
			rejectedOrBlockedCount++
			items = append(items, portfolioInboxItem{
				ID:                        "inbox:blocked:" + r.ID,
				CanonicalDecisionID:       "rejected_or_blocked:" + r.ID,
				RepoID:                    r.ID,
				RepoLabel:                 r.Label,
				Category:                  "rejected_or_blocked",
				GovernanceState:           "rejected_or_blocked",
				Severity:                  "high",
				RequiresHumanAction:       false,
				MandatoryApprovalRequired: false,
				Title:                     fmt.Sprintf("%d kernel-rejected or blocked item(s)", maxInt(r.HumanAttentionCount, r.TasksBlocked)),
				Detail:                    fmt.Sprintf("%d blocked tasks, %d governance exception(s) in %s.", r.TasksBlocked, r.HumanAttentionCount, r.Label),
				Count:                     maxInt(r.HumanAttentionCount, r.TasksBlocked),
				Freshness:                 r.Freshness,
			})
		}
		if r.TasksClaimedDone > 0 {
			evidencePendingCount++
			items = append(items, portfolioInboxItem{
				ID:                        "inbox:evidence:" + r.ID,
				CanonicalDecisionID:       "evidence_pending:" + r.ID,
				RepoID:                    r.ID,
				RepoLabel:                 r.Label,
				Category:                  "evidence_pending",
				GovernanceState:           "evidence_pending",
				Severity:                  "medium",
				RequiresHumanAction:       false,
				MandatoryApprovalRequired: false,
				Title:                     fmt.Sprintf("%d claimed-only completion(s) awaiting verified proof", r.TasksClaimedDone),
				Detail:                    fmt.Sprintf("%s has %d completed task(s) without independently verified Decapod proof.", r.Label, r.TasksClaimedDone),
				Count:                     r.TasksClaimedDone,
				Freshness:                 r.Freshness,
			})
		}
		if r.TasksStaleLeased > 0 {
			autonomousCount++
			items = append(items, portfolioInboxItem{
				ID:                        "inbox:autonomous:" + r.ID,
				CanonicalDecisionID:       "autonomous_remediation:" + r.ID,
				RepoID:                    r.ID,
				RepoLabel:                 r.Label,
				Category:                  "autonomous_remediation",
				GovernanceState:           "autonomous_remediation",
				Severity:                  "low",
				RequiresHumanAction:       false,
				MandatoryApprovalRequired: false,
				Title:                     fmt.Sprintf("%d stale task lease(s) eligible for autonomous reclamation", r.TasksStaleLeased),
				Detail:                    fmt.Sprintf("%s has %d expired task lease(s) eligible for autonomous session-native reconciliation.", r.Label, r.TasksStaleLeased),
				Count:                     r.TasksStaleLeased,
				Freshness:                 r.Freshness,
			})
		}
		if r.Freshness == "live" && !r.Replayed && r.TasksVerifiedDone > 0 && r.TasksBlocked == 0 && r.TasksClaimedDone == 0 && r.HumanAttentionCount == 0 {
			verifiedCompletionCount++
		}
	}
	return map[string]any{
		"schema_version":        "darkmatter.inbox.v1",
		"generated_at":          time.Now().UTC().Format(time.RFC3339),
		"read_only":             true,
		"governance_model":      "session_native_autonomous",
		"mandatory_approval_ui": false,
		"governance_states": map[string]int{
			"autonomous_remediation": autonomousCount,
			"evidence_pending":       evidencePendingCount,
			"rejected_or_blocked":    rejectedOrBlockedCount,
			"external_blocker":       externalBlockerCount,
			"verified_completion":    verifiedCompletionCount,
		},
		"counts": map[string]int{
			"autonomous_remediation": autonomousCount,
			"evidence_pending":       evidencePendingCount,
			"rejected_or_blocked":    rejectedOrBlockedCount,
			"external_blocker":       externalBlockerCount,
			"verified_completion":    verifiedCompletionCount,
			"total":                  len(items),
		},
		"items": items,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func resolveManifoldRepo(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) (string, string, bool) {
	w.Header().Set("Cache-Control", "no-store")
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return "", "", false
	}
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok || provider == nil {
		writeJSONError(w, http.StatusNotFound, "manifold_unavailable", "System Manifold requires a local Git repository provider.")
		return "", "", false
	}
	repoRoot, found := resolver.ResolveRepoRoot(repoID)
	if !found || repoRoot == "" {
		writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
		return "", "", false
	}
	return repoID, repoRoot, true
}

func parseLimitQuery(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, true
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > manifold.MaxRevisionLimit {
		return 0, false
	}
	return n, true
}

func serveManifold(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, engine *manifold.Engine) {
	repoID, repoRoot, ok := resolveManifoldRepo(w, r, provider)
	if !ok {
		return
	}
	q := r.URL.Query()
	rev := strings.TrimSpace(q.Get("rev"))
	compare := strings.TrimSpace(q.Get("compare"))
	cursor := strings.TrimSpace(q.Get("cursor"))
	isolate := strings.TrimSpace(q.Get("isolate"))
	limit, limOK := parseLimitQuery(q.Get("limit"))

	if !limOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_limit", "Limit must be an integer between 1 and 150.")
		return
	}
	if !manifold.ValidateRevParam(rev) || !manifold.ValidateRevParam(compare) || !manifold.ValidateRevParam(cursor) {
		writeJSONError(w, http.StatusBadRequest, "invalid_revision", "Revision parameters must be valid commit SHAs or HEAD.")
		return
	}
	if !manifold.ValidateComponentParam(isolate) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "Invalid isolate component identifier.")
		return
	}

	resp, err := engine.BuildManifold(r.Context(), manifold.ManifoldOptions{
		RepoID:           repoID,
		RepoRoot:         repoRoot,
		Rev:              rev,
		CompareRev:       compare,
		IsolateComponent: isolate,
		Cursor:           cursor,
		Limit:            limit,
	})
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "manifold_error", "Unable to observe Git history for the selected repository and revision.")
		return
	}

	resp.Proposed = buildProposedOverlay(r.Context(), provider, repoID)
	writeJSON(w, http.StatusOK, resp)
}

func serveSourceHistory(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	_, repoRoot, ok := resolveManifoldRepo(w, r, provider)
	if !ok {
		return
	}
	limit, ok := parseSceneBoundedInt(r.URL.Query().Get("limit"), manifold.DefaultSourceHistoryLimit, 1, manifold.MaxSourceHistoryLimit)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_limit", "Limit must be an integer between 1 and 1024.")
		return
	}
	history, err := manifold.ObserveSourceHistory(r.Context(), repoRoot, limit)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "source_history_unavailable", "Unable to read accepted source history for the selected repository.")
		return
	}
	writeJSON(w, http.StatusOK, history)
}

func serveSourceRevision(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	_, repoRoot, ok := resolveManifoldRepo(w, r, provider)
	if !ok {
		return
	}
	q := r.URL.Query()
	rev, head := q.Get("rev"), q.Get("head")
	if rev != "" && !manifold.ValidSourceObjectID(rev) || head != "" && !manifold.ValidSourceObjectID(head) {
		writeJSONError(w, http.StatusBadRequest, "invalid_revision", "Source revisions require full, lowercase Git object identifiers.")
		return
	}
	source, err := manifold.ObserveSourceRevision(r.Context(), repoRoot, rev, head)
	switch {
	case errors.Is(err, manifold.ErrSourceHeadChanged):
		writeJSONError(w, http.StatusConflict, "accepted_head_changed", "The accepted Git head changed after the source history was read.")
	case errors.Is(err, manifold.ErrSourceHistoryPartial):
		writeJSONError(w, http.StatusConflict, "source_history_incomplete", "Available accepted history does not establish the requested revision.")
	case errors.Is(err, manifold.ErrSourceRevisionBudget):
		writeJSONError(w, http.StatusUnprocessableEntity, "source_revision_budget", "The committed tree exceeds the source observation budget.")
	case err != nil:
		writeJSONError(w, http.StatusNotFound, "source_revision_unavailable", "Unable to observe the requested accepted source revision.")
	default:
		writeJSON(w, http.StatusOK, source)
	}
}

func buildProposedOverlay(ctx context.Context, provider SnapshotProvider, repoID string) *manifold.ProposedOverlay {
	out := &manifold.ProposedOverlay{
		Items:      []manifold.ProposedItem{},
		Disclaimer: "Recorded intent, open obligations, and autonomous reconciliation items; not observed code changes or verified effects.",
	}
	if provider == nil {
		return out
	}
	var snap snapshot.Snapshot
	var err error
	if mp, ok := provider.(MultiRepoProvider); ok {
		var found bool
		snap, found, err = mp.ReadRepositorySnapshot(ctx, repoID)
		if !found || err != nil {
			return out
		}
	} else {
		snap, err = provider.ReadSnapshot(ctx)
		if err != nil {
			return out
		}
	}
	for _, t := range snap.Tasks {
		st := strings.ToLower(strings.TrimSpace(t.Status))
		if st == "done" || st == "closed" {
			continue
		}
		kind := "obligation"
		if st == "blocked" {
			kind = "blocked"
		}
		out.Items = append(out.Items, manifold.ProposedItem{
			ID:         t.ID,
			Kind:       kind,
			Title:      t.Title,
			Status:     t.Status,
			Component:  t.Component,
			Owner:      t.AssignedTo,
			Provenance: []string{"task:" + t.ID},
		})
		if len(out.Items) >= 48 {
			break
		}
	}
	for _, a := range snap.Attention {
		if a.Category == "human_decision" {
			out.Items = append(out.Items, manifold.ProposedItem{
				ID:         a.ID,
				Kind:       "decision",
				Title:      a.Title,
				Status:     "awaiting_decision",
				Provenance: a.ProvenanceIDs,
			})
		}
	}
	return out
}

func serveManifoldLineage(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, engine *manifold.Engine) {
	repoID, repoRoot, ok := resolveManifoldRepo(w, r, provider)
	if !ok {
		return
	}
	q := r.URL.Query()
	comp := strings.TrimSpace(q.Get("component"))
	rev := strings.TrimSpace(q.Get("rev"))
	cursor := strings.TrimSpace(q.Get("cursor"))
	limit, limOK := parseLimitQuery(q.Get("limit"))

	if comp == "" || !manifold.ValidateComponentParam(comp) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "A valid component parameter is required.")
		return
	}
	if !limOK || !manifold.ValidateRevParam(cursor) || !manifold.ValidateRevParam(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_query", "Invalid limit, revision, or cursor parameter.")
		return
	}

	resp, err := engine.BuildLineage(r.Context(), manifold.LineageOptions{
		RepoID:      repoID,
		RepoRoot:    repoRoot,
		ComponentID: comp,
		Rev:         rev,
		Cursor:      cursor,
		Limit:       limit,
	})
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "lineage_error", "Unable to observe lineage for the selected component and revision.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveManifoldProjection(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, engine *manifold.Engine) {
	repoID, repoRoot, ok := resolveManifoldRepo(w, r, provider)
	if !ok {
		return
	}
	q := r.URL.Query()
	unit := strings.ToLower(strings.TrimSpace(q.Get("unit")))
	if unit == "" {
		unit = "overview"
	}
	if unit != "overview" && unit != "delta" && unit != "component" {
		writeJSONError(w, http.StatusBadRequest, "invalid_unit", "Projection unit must be overview, delta, or component.")
		return
	}
	rev := strings.TrimSpace(q.Get("rev"))
	compare := strings.TrimSpace(q.Get("compare"))
	comp := strings.TrimSpace(q.Get("component"))
	cursor := strings.TrimSpace(q.Get("cursor"))
	limit, limOK := parseLimitQuery(q.Get("limit"))

	if !limOK || !manifold.ValidateRevParam(rev) || !manifold.ValidateRevParam(compare) {
		writeJSONError(w, http.StatusBadRequest, "invalid_query", "Invalid revision or limit parameter.")
		return
	}
	if !manifold.ValidateComponentParam(comp) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "Invalid component parameter.")
		return
	}
	if unit == "overview" && !manifold.ValidateRevParam(cursor) {
		writeJSONError(w, http.StatusBadRequest, "invalid_cursor", "Overview cursor must be a valid commit SHA.")
		return
	}
	if unit == "component" && comp == "" {
		writeJSONError(w, http.StatusBadRequest, "missing_component", "Component parameter is required for unit=component.")
		return
	}

	proj, byteSize, err := engine.BuildProjection(r.Context(), manifold.ProjectionOptions{
		RepoID:      repoID,
		RepoRoot:    repoRoot,
		Unit:        unit,
		Rev:         rev,
		CompareRev:  compare,
		ComponentID: comp,
		Cursor:      cursor,
		Limit:       limit,
	})
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "projection_error", "Unable to build the requested structural projection.")
		return
	}
	w.Header().Set("X-Darkmatter-Projection-Bytes", strconv.Itoa(byteSize))
	writeJSON(w, http.StatusOK, proj)
}

func serveManifoldAssembly(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, engine *manifold.Engine) {
	w.Header().Set("Cache-Control", "no-store")
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok || provider == nil {
		writeJSONError(w, http.StatusNotFound, "assembly_unavailable", "Multi-repository System Assembly requires a local Git repository provider.")
		return
	}
	var allowed []string
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_query", "Invalid System Assembly query.")
		return
	}
	if selection, explicit := query["repos"]; explicit {
		if len(selection) != 1 {
			writeJSONError(w, http.StatusBadRequest, "invalid_repository_selection", "Choose repositories in one Assembly selection.")
			return
		}
		seen := make(map[string]bool)
		for part := range strings.SplitSeq(selection[0], ",") {
			id := strings.ToLower(strings.TrimSpace(part))
			if id == "" {
				continue
			}
			if !safeRepoIDPattern.MatchString(id) {
				writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier in repos parameter.")
				return
			}
			if !seen[id] {
				if len(allowed) == maxAssemblyRepositories {
					writeJSONError(w, http.StatusBadRequest, "assembly_repository_limit",
						fmt.Sprintf("Choose at most %d repositories for System Assembly.", maxAssemblyRepositories))
					return
				}
				seen[id] = true
				allowed = append(allowed, id)
			}
		}
		if len(allowed) == 0 {
			writeJSONError(w, http.StatusBadRequest, "invalid_repository_selection", "Choose at least one repository for an explicit Assembly selection.")
			return
		}
	}
	targets := resolver.ListRepoRoots()
	limited := len(allowed) == 0 && len(targets) > maxAssemblyRepositories
	if limited {
		targets = targets[:maxAssemblyRepositories]
	}
	resp, err := engine.BuildAssembly(r.Context(), manifold.AssemblyOptions{
		Targets:      targets,
		AllowedRepos: allowed,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "assembly_error", "Unable to build the structural assembly for the selected repositories.")
		return
	}
	resp.RepositoryLimit = maxAssemblyRepositories
	resp.RepositoryScopeLimited = limited
	writeJSON(w, http.StatusOK, resp)
}

func readSnapshotForDelivery(ctx context.Context, provider SnapshotProvider, repoID string) (snapshot.Snapshot, bool, error) {
	if mp, ok := provider.(MultiRepoProvider); ok {
		snap, found, err := mp.ReadRepositorySnapshot(ctx, repoID)
		if !found {
			return snapshot.Snapshot{}, false, nil
		}
		if err != nil && snap.SchemaVersion == "" {
			snap = snapshot.DisconnectedSnapshot(repoID, "Read-only delivery observation temporarily unavailable.")
		}
		return snap, true, nil
	}
	if !isDefaultRepository(repoID) {
		return snapshot.Snapshot{}, false, nil
	}
	if provider == nil {
		return snapshot.DisconnectedSnapshot("unconnected", ""), true, nil
	}
	snap, err := provider.ReadSnapshot(ctx)
	if err != nil && snap.SchemaVersion == "" {
		snap = snapshot.DisconnectedSnapshot("unconnected", "Read-only delivery observation temporarily unavailable.")
	}
	return snap, true, nil
}

func serveProspectiveDelivery(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	snap, found, _ := readSnapshotForDelivery(r.Context(), provider, repoID)
	if !found {
		writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
		return
	}
	snap.Source.ReadOnly = true
	if snap.ProspectiveDelivery == nil {
		snap.BuildProspectiveDelivery(nil)
	}
	writeJSON(w, http.StatusOK, snap.ProspectiveDelivery)
}
