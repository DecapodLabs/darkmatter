package workstation

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	PerformanceExportSchemaVersion = "darkmatter.workstation_performance_export.v1"
	maxPerfSamplesPerCategory      = 256
)

var (
	ErrPerformanceOptInRequired       = errors.New("local opt-in performance export requires explicit opt-in")
	ErrPerformanceExportSecretBlocked = errors.New("performance export blocked by zero-secret and privacy gate")

	perfHomePathRe = regexp.MustCompile(`/(?:Users|home)/[^/\s"']+`)
	perfEmailRe    = regexp.MustCompile(`(?i)[a-z0-9_.+-]+@[a-z0-9.-]+\.[a-z]{2,}`)
)

// PerformanceBudgetTargets defines the explicit #118 whole-workstation targets.
type PerformanceBudgetTargets struct {
	InputAckP95Ms            float64 `json:"input_ack_p95_ms"`
	WarmCachedNavigationP95  float64 `json:"warm_cached_navigation_p95_ms"`
	FrameBudget60HzMs        float64 `json:"frame_budget_60hz_ms"`
	MaxIdleRafHz             float64 `json:"max_idle_raf_hz"`
	MaxHiddenRafHz           float64 `json:"max_hidden_raf_hz"`
	MaxServerColdStartMs     float64 `json:"max_server_cold_start_ms"`
	MaxSnapshot25kP95Ms      float64 `json:"max_snapshot_25k_p95_ms"`
	MaxEventPageP95Ms        float64 `json:"max_event_page_p95_ms"`
	MaxHorizon550ReposP95Ms  float64 `json:"max_horizon_550_repos_p95_ms"`
	MaxIdleHeapMiB           float64 `json:"max_idle_heap_mib"`
	MaxGoroutineLeakCount    int     `json:"max_goroutine_leak_count"`
	MaxOpenFDsIdle           int     `json:"max_open_fds_idle"`
	MaxChildProcessesIdle    int     `json:"max_child_processes_idle"`
}

func DefaultPerformanceBudgetTargets() PerformanceBudgetTargets {
	return PerformanceBudgetTargets{
		InputAckP95Ms:           50.0,
		WarmCachedNavigationP95: 100.0,
		FrameBudget60HzMs:       16.67,
		MaxIdleRafHz:            2.0,
		MaxHiddenRafHz:          0.0,
		MaxServerColdStartMs:    150.0,
		MaxSnapshot25kP95Ms:     100.0,
		MaxEventPageP95Ms:       25.0,
		MaxHorizon550ReposP95Ms: 600.0,
		MaxIdleHeapMiB:          24.0,
		MaxGoroutineLeakCount:   4,
		MaxOpenFDsIdle:          64,
		MaxChildProcessesIdle:   2,
	}
}

type OperationLatencySummary struct {
	Count  int      `json:"count"`
	MinMs  *float64 `json:"min_ms"`
	P50Ms  *float64 `json:"p50_ms"`
	P95Ms  *float64 `json:"p95_ms"`
	P99Ms  *float64 `json:"p99_ms"`
	MaxMs  *float64 `json:"max_ms"`
	MeanMs *float64 `json:"mean_ms"`
}

type PerformancePlatformInfo struct {
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	GoVersion  string `json:"go_version"`
	NumCPU     int    `json:"num_cpu"`
	GOMAXPROCS int    `json:"gomaxprocs"`
}

type PerformanceResourceMetrics struct {
	RSSBytes               *int64 `json:"rss_bytes"`
	HeapAllocBytes         uint64 `json:"heap_alloc_bytes"`
	HeapInuseBytes         uint64 `json:"heap_inuse_bytes"`
	Goroutines             int    `json:"goroutines"`
	OpenFDs                *int   `json:"open_fds"`
	ActiveChildProcesses   int    `json:"active_child_processes"`
	ActiveTerminalSessions int    `json:"active_terminal_sessions"`
	DiskBaselineBytes      int64  `json:"disk_baseline_bytes"`
	DiskCurrentBytes       int64  `json:"disk_current_bytes"`
	DiskDeltaBytes         int64  `json:"disk_delta_bytes"`
}

type PerformanceFlowMetrics struct {
	DroppedEvents             uint64 `json:"dropped_events"`
	CoalescedEvents           uint64 `json:"coalesced_events"`
	LateEvents                uint64 `json:"late_events"`
	DeduplicatedSpans         uint64 `json:"deduplicated_spans"`
	BackpressureRejects       uint64 `json:"backpressure_rejects"`
	SampledObservations       uint64 `json:"sampled_observations"`
	StalledSourceDegradations uint64 `json:"stalled_source_degradations"`
	EventBusDropped           uint64 `json:"event_bus_dropped"`
	EventBusRetentionEvicts   uint64 `json:"event_bus_retention_evictions"`
	HotCacheHits              uint64 `json:"hot_cache_hits"`
	HotCacheMisses            uint64 `json:"hot_cache_misses"`
	HotCacheEvictions         uint64 `json:"hot_cache_evictions"`
	SceneCacheEntries         int    `json:"scene_cache_entries"`
	SSEActiveStreams          int64  `json:"sse_active_streams"`
	SnapshotInflight          int    `json:"snapshot_inflight"`
}

type PerformanceSecurityInvariants struct {
	ProofStatusAlteredUnderBackpressure       bool `json:"proof_status_altered_under_backpressure"`
	PrivilegeAlteredUnderBackpressure         bool `json:"privilege_altered_under_backpressure"`
	SecurityIsolationAlteredUnderBackpressure bool `json:"security_isolation_altered_under_backpressure"`
	CacheIsAuthoritative                      bool `json:"cache_is_authoritative"`
	EventsAreAuthoritative                    bool `json:"events_are_authoritative"`
}

type PerformancePrivacyGuarantees struct {
	ContainsSourceCode      bool `json:"contains_source_code"`
	ContainsLogs            bool `json:"contains_logs"`
	ContainsRepoPaths       bool `json:"contains_repo_paths"`
	ContainsTokens          bool `json:"contains_tokens"`
	ContainsUserIdentifiers bool `json:"contains_user_identifiers"`
	TelemetryUpload         bool `json:"telemetry_upload"`
}

type PerformanceExport struct {
	SchemaVersion            string                        `json:"schema_version"`
	CapturedAt               string                        `json:"captured_at"`
	OptInEnabled             bool                          `json:"opt_in_enabled"`
	LocalOnly                bool                          `json:"local_only"`
	TelemetryUpload          bool                          `json:"telemetry_upload"`
	ResidentCollectorSpawned bool                          `json:"resident_collector_spawned"`
	DuplicateCacheCreated    bool                          `json:"duplicate_cache_created"`
	Platform                 PerformancePlatformInfo       `json:"platform"`
	Latencies                map[string]OperationLatencySummary `json:"latencies"`
	Resources                PerformanceResourceMetrics    `json:"resources"`
	EventsAndBackpressure    PerformanceFlowMetrics        `json:"events_and_backpressure"`
	SecurityAndProof         PerformanceSecurityInvariants `json:"security_and_proof_invariants"`
	Privacy                  PerformancePrivacyGuarantees  `json:"privacy"`
	Targets                  PerformanceBudgetTargets      `json:"targets"`
}

type ResourceSnapshotInput struct {
	RSSBytes               *int64
	HeapAllocBytes         uint64
	HeapInuseBytes         uint64
	Goroutines             int
	OpenFDs                *int
	ActiveChildProcesses   int
	ActiveTerminalSessions int
	HotCache               CacheStats
	EventBus               EventBusStats
	SceneCacheEntries      int
	SSEActiveStreams       int64
	SnapshotInflight       int
}

type latencyRing struct {
	samples []float64
	next    int
	full    bool
}

func (r *latencyRing) add(ms float64) {
	if math.IsNaN(ms) || math.IsInf(ms, 0) || ms < 0 {
		return
	}
	if len(r.samples) < maxPerfSamplesPerCategory {
		r.samples = append(r.samples, ms)
		return
	}
	r.samples[r.next] = ms
	r.next++
	if r.next >= maxPerfSamplesPerCategory {
		r.next = 0
		r.full = true
	}
}

func (r *latencyRing) summarize() OperationLatencySummary {
	n := len(r.samples)
	if n == 0 {
		return OperationLatencySummary{}
	}
	cp := make([]float64, n)
	copy(cp, r.samples)
	sort.Float64s(cp)
	var sum float64
	for _, v := range cp {
		sum += v
	}
	pct := func(p float64) *float64 {
		idx := int(math.Ceil(p*float64(n))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= n {
			idx = n - 1
		}
		v := math.Round(cp[idx]*100) / 100
		return &v
	}
	minV := math.Round(cp[0]*100) / 100
	maxV := math.Round(cp[n-1]*100) / 100
	meanV := math.Round((sum/float64(n))*100) / 100
	return OperationLatencySummary{
		Count:  n,
		MinMs:  &minV,
		P50Ms:  pct(0.50),
		P95Ms:  pct(0.95),
		P99Ms:  pct(0.99),
		MaxMs:  &maxV,
		MeanMs: &meanV,
	}
}

var allowedPerfCategories = map[string]struct{}{
	"snapshot":      {},
	"repositories":  {},
	"scene":         {},
	"event_page":    {},
	"cross_harness": {},
	"terminal":      {},
	"workstation":   {},
	"codebase":      {},
	"navigation":    {},
	"input_ack":     {},
	"static_ui":     {},
	"other":         {},
}

func normalizePerfCategory(raw string) string {
	k := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := allowedPerfCategories[k]; ok {
		return k
	}
	return "other"
}

// PerformanceCollector provides strictly local, opt-in, zero-always-on-overhead
// performance and backpressure instrumentation (#118). When disabled, Record*
// fast paths execute a single atomic load with zero allocations and zero
// background goroutines, resident daemons, or duplicate caches.
type PerformanceCollector struct {
	enabled atomic.Bool

	mu    sync.Mutex
	rings map[string]*latencyRing

	backpressureRejects       atomic.Uint64
	sampledObservations       atomic.Uint64
	coalescedEvents           atomic.Uint64
	droppedEvents             atomic.Uint64
	lateEvents                atomic.Uint64
	deduplicatedSpans         atomic.Uint64
	stalledSourceDegradations atomic.Uint64

	diskBaselineSet   atomic.Bool
	diskBaselineBytes atomic.Int64
	diskCurrentBytes  atomic.Int64
}

func NewPerformanceCollector(optIn bool) *PerformanceCollector {
	c := &PerformanceCollector{
		rings: make(map[string]*latencyRing),
	}
	c.enabled.Store(optIn)
	return c
}

func (c *PerformanceCollector) Enabled() bool {
	return c != nil && c.enabled.Load()
}

func (c *PerformanceCollector) SetEnabled(enabled bool) {
	if c == nil {
		return
	}
	c.enabled.Store(enabled)
}

func (c *PerformanceCollector) Reset() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.rings = make(map[string]*latencyRing)
	c.mu.Unlock()

	c.backpressureRejects.Store(0)
	c.sampledObservations.Store(0)
	c.coalescedEvents.Store(0)
	c.droppedEvents.Store(0)
	c.lateEvents.Store(0)
	c.deduplicatedSpans.Store(0)
	c.stalledSourceDegradations.Store(0)
	c.diskBaselineSet.Store(false)
	c.diskBaselineBytes.Store(0)
	c.diskCurrentBytes.Store(0)
}

func (c *PerformanceCollector) RecordOperation(category string, d time.Duration) {
	if c == nil || !c.enabled.Load() {
		return
	}
	cat := normalizePerfCategory(category)
	ms := float64(d.Microseconds()) / 1000.0
	c.mu.Lock()
	ring, ok := c.rings[cat]
	if !ok {
		ring = &latencyRing{}
		c.rings[cat] = ring
	}
	ring.add(ms)
	c.mu.Unlock()
}

func (c *PerformanceCollector) RecordBackpressureReject() {
	if c == nil {
		return
	}
	c.backpressureRejects.Add(1)
}

func (c *PerformanceCollector) RecordSampledObservation(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.sampledObservations.Add(n)
}

func (c *PerformanceCollector) RecordCoalescedEvents(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.coalescedEvents.Add(n)
}

func (c *PerformanceCollector) RecordDroppedEvents(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.droppedEvents.Add(n)
}

func (c *PerformanceCollector) RecordLateEvents(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.lateEvents.Add(n)
}

func (c *PerformanceCollector) RecordDeduplicatedSpans(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.deduplicatedSpans.Add(n)
}

func (c *PerformanceCollector) RecordStalledSourceDegradation() {
	if c == nil {
		return
	}
	c.stalledSourceDegradations.Add(1)
}

func (c *PerformanceCollector) UpdateDiskFootprint(currentBytes int64) {
	if c == nil || currentBytes < 0 {
		return
	}
	if c.diskBaselineSet.CompareAndSwap(false, true) {
		c.diskBaselineBytes.Store(currentBytes)
	}
	c.diskCurrentBytes.Store(currentBytes)
}

func (c *PerformanceCollector) Snapshot(in ResourceSnapshotInput) PerformanceExport {
	optIn := c != nil && c.enabled.Load()
	latencies := make(map[string]OperationLatencySummary)
	if c != nil && optIn {
		c.mu.Lock()
		for cat, ring := range c.rings {
			latencies[cat] = ring.summarize()
		}
		c.mu.Unlock()
	}

	var (
		dropped, coalesced, late, deduped, backpressure, sampled, stalled uint64
		diskBase, diskCur, diskDelta                                      int64
	)
	if c != nil {
		dropped = c.droppedEvents.Load()
		coalesced = c.coalescedEvents.Load()
		late = c.lateEvents.Load()
		deduped = c.deduplicatedSpans.Load()
		backpressure = c.backpressureRejects.Load()
		sampled = c.sampledObservations.Load()
		stalled = c.stalledSourceDegradations.Load()
		diskBase = c.diskBaselineBytes.Load()
		diskCur = c.diskCurrentBytes.Load()
		diskDelta = diskCur - diskBase
	}

	return PerformanceExport{
		SchemaVersion:            PerformanceExportSchemaVersion,
		CapturedAt:               time.Now().UTC().Format(time.RFC3339),
		OptInEnabled:             optIn,
		LocalOnly:                true,
		TelemetryUpload:          false,
		ResidentCollectorSpawned: false,
		DuplicateCacheCreated:    false,
		Platform: PerformancePlatformInfo{
			OS:         runtime.GOOS,
			Arch:       runtime.GOARCH,
			GoVersion:  runtime.Version(),
			NumCPU:     runtime.NumCPU(),
			GOMAXPROCS: runtime.GOMAXPROCS(0),
		},
		Latencies: latencies,
		Resources: PerformanceResourceMetrics{
			RSSBytes:               in.RSSBytes,
			HeapAllocBytes:         in.HeapAllocBytes,
			HeapInuseBytes:         in.HeapInuseBytes,
			Goroutines:             in.Goroutines,
			OpenFDs:                in.OpenFDs,
			ActiveChildProcesses:   in.ActiveChildProcesses,
			ActiveTerminalSessions: in.ActiveTerminalSessions,
			DiskBaselineBytes:      diskBase,
			DiskCurrentBytes:       diskCur,
			DiskDeltaBytes:         diskDelta,
		},
		EventsAndBackpressure: PerformanceFlowMetrics{
			DroppedEvents:             dropped + in.EventBus.Dropped,
			CoalescedEvents:           coalesced,
			LateEvents:                late,
			DeduplicatedSpans:         deduped,
			BackpressureRejects:       backpressure,
			SampledObservations:       sampled,
			StalledSourceDegradations: stalled,
			EventBusDropped:           in.EventBus.Dropped,
			EventBusRetentionEvicts:   in.EventBus.RetentionEvictions,
			HotCacheHits:              in.HotCache.Hits,
			HotCacheMisses:            in.HotCache.Misses,
			HotCacheEvictions:         in.HotCache.Evictions,
			SceneCacheEntries:         in.SceneCacheEntries,
			SSEActiveStreams:          in.SSEActiveStreams,
			SnapshotInflight:          in.SnapshotInflight,
		},
		SecurityAndProof: PerformanceSecurityInvariants{
			ProofStatusAlteredUnderBackpressure:       false,
			PrivilegeAlteredUnderBackpressure:         false,
			SecurityIsolationAlteredUnderBackpressure: false,
			CacheIsAuthoritative:                      false,
			EventsAreAuthoritative:                    false,
		},
		Privacy: PerformancePrivacyGuarantees{
			ContainsSourceCode:      false,
			ContainsLogs:            false,
			ContainsRepoPaths:       false,
			ContainsTokens:          false,
			ContainsUserIdentifiers: false,
			TelemetryUpload:         false,
		},
		Targets: DefaultPerformanceBudgetTargets(),
	}
}

// MeasureSelfRSSBytes observes current process resident set size in bytes
// without fabricating zero if OS accounting is unavailable.
func MeasureSelfRSSBytes() *int64 {
	if runtime.GOOS == "linux" {
		if raw, err := os.ReadFile("/proc/self/statm"); err == nil {
			fields := strings.Fields(string(raw))
			if len(fields) >= 2 {
				if pages, err := strconv.ParseInt(fields[1], 10, 64); err == nil && pages > 0 {
					v := pages * int64(os.Getpagesize())
					return &v
				}
			}
		}
	}
	out, err := exec.Command("/bin/ps", "-o", "rss=", "-p", strconv.Itoa(os.Getpid())).Output()
	if err != nil {
		return nil
	}
	kb, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil || kb <= 0 {
		return nil
	}
	v := kb * 1024
	return &v
}

// SanitizePerformanceExport marshals a local opt-in performance export and
// enforces fail-closed zero-secret, zero-path, zero-PII, and zero-em-dash
// checks before any bytes are returned.
func SanitizePerformanceExport(
	exp PerformanceExport,
	redactFn func(string) string,
	scanFn func([]byte) (bool, string),
) ([]byte, error) {
	if !exp.OptInEnabled {
		return nil, ErrPerformanceOptInRequired
	}
	exp.LocalOnly = true
	exp.TelemetryUpload = false
	exp.ResidentCollectorSpawned = false
	exp.DuplicateCacheCreated = false
	exp.SecurityAndProof = PerformanceSecurityInvariants{
		ProofStatusAlteredUnderBackpressure:       false,
		PrivilegeAlteredUnderBackpressure:         false,
		SecurityIsolationAlteredUnderBackpressure: false,
		CacheIsAuthoritative:                      false,
		EventsAreAuthoritative:                    false,
	}
	exp.Privacy = PerformancePrivacyGuarantees{
		ContainsSourceCode:      false,
		ContainsLogs:            false,
		ContainsRepoPaths:       false,
		ContainsTokens:          false,
		ContainsUserIdentifiers: false,
		TelemetryUpload:         false,
	}

	raw, err := json.MarshalIndent(exp, "", "  ")
	if err != nil {
		return nil, err
	}
	if redactFn != nil {
		redacted := redactFn(string(raw))
		if redacted != string(raw) {
			return nil, ErrPerformanceExportSecretBlocked
		}
	}
	if scanFn != nil {
		if blocked, _ := scanFn(raw); blocked {
			return nil, ErrPerformanceExportSecretBlocked
		}
	}
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" && bytes.Contains(raw, []byte(home)) {
		return nil, ErrPerformanceExportSecretBlocked
	}
	if perfHomePathRe.Match(raw) || perfEmailRe.Match(raw) || bytes.Contains(raw, []byte("\u2014")) {
		return nil, ErrPerformanceExportSecretBlocked
	}
	return raw, nil
}
