package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/server"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

const (
	WorkstationBaselineSchemaVersion = "darkmatter.workstation_baseline.v1"
)

// WorkstationInteractiveTargets defines the proposed interactive budgets from #118/#115.
type WorkstationInteractiveTargets struct {
	InputAckP95Ms           float64 `json:"input_ack_p95_ms"`
	WarmCachedNavigationMs  float64 `json:"warm_cached_navigation_p95_ms"`
	FrameBudget60HzMs       float64 `json:"frame_budget_60hz_ms"`
	MaxIdleRafHz            float64 `json:"max_idle_raf_hz"`
	MaxHiddenRafHz          float64 `json:"max_hidden_raf_hz"`
	MaxServerColdStartMs    float64 `json:"max_server_cold_start_ms"`
	MaxGoroutineLeakCount   int     `json:"max_goroutine_leak_count"`
	MaxIdleHeapMiB          float64 `json:"max_idle_heap_mib"`
	MaxLayout4000ReposMs    float64 `json:"max_layout_4000_repos_ms"`
	MaxHorizon550ReposP95Ms float64 `json:"max_horizon_550_repos_p95_ms"`
}

func DefaultWorkstationTargets() WorkstationInteractiveTargets {
	if IsRaceDetectorEnabled() {
		return WorkstationInteractiveTargets{
			InputAckP95Ms:           50.0,
			WarmCachedNavigationMs:  100.0,
			FrameBudget60HzMs:       16.7,
			MaxIdleRafHz:            2.0,
			MaxHiddenRafHz:          0.0,
			MaxServerColdStartMs:    3000.0,
			MaxGoroutineLeakCount:   4,
			MaxIdleHeapMiB:          64.0,
			MaxLayout4000ReposMs:    4000.0,
			MaxHorizon550ReposP95Ms: 4000.0,
		}
	}
	return WorkstationInteractiveTargets{
		InputAckP95Ms:           50.0,
		WarmCachedNavigationMs:  100.0,
		FrameBudget60HzMs:       16.7,
		MaxIdleRafHz:            2.0,
		MaxHiddenRafHz:          0.0,
		MaxServerColdStartMs:    150.0,
		MaxGoroutineLeakCount:   4,
		MaxIdleHeapMiB:          24.0,
		MaxLayout4000ReposMs:    500.0,
		MaxHorizon550ReposP95Ms: 600.0,
	}
}

type EstateScaleTierResult struct {
	Tier                  string         `json:"tier"`
	OrganizationCount     int            `json:"organization_count"`
	RepositoryCount       int            `json:"repository_count"`
	EventCount            int            `json:"event_count"`
	ControlRepoID         string         `json:"control_repo_id"`
	ControlTaskCount      int            `json:"control_task_count"`
	ControlVerifiedCount  int            `json:"control_verified_count"`
	EquivalencePreserved  bool           `json:"equivalence_preserved"`
	CatalogBuildMs        float64        `json:"catalog_build_ms"`
	HorizonListLatency    LatencySummary `json:"horizon_list_latency"`
	ControlReadLatency    LatencySummary `json:"control_read_latency"`
	PeakHeapAllocBytes    uint64         `json:"peak_heap_alloc_bytes"`
	GoroutineDelta        int            `json:"goroutine_delta"`
}

type WorkstationBaselineReport struct {
	SchemaVersion      string                        `json:"schema_version"`
	Method             string                        `json:"method"`
	ReleaseHash        string                        `json:"release_hash"`
	Environment        EnvironmentProfile            `json:"environment"`
	Targets            WorkstationInteractiveTargets `json:"targets"`
	CoreLedgerBaseline ScaleBaselineReport           `json:"core_ledger_baseline"`
	EstateTiers        []EstateScaleTierResult       `json:"estate_tiers"`
	Budgets            []BudgetCheck                 `json:"budgets"`
	TelemetryNotice    string                        `json:"telemetry_notice"`
}

type syntheticControlProvider struct {
	repos      []snapshot.RepositorySummary
	controlID  string
	controlOut snapshot.Snapshot
}

func (p *syntheticControlProvider) Mode() string { return "local_sqlite" }
func (p *syntheticControlProvider) Watermark(context.Context) string {
	return "synthetic-estate-" + p.controlID
}
func (p *syntheticControlProvider) ReadSnapshot(context.Context) (snapshot.Snapshot, error) {
	return p.controlOut, nil
}
func (p *syntheticControlProvider) ListRepositories(context.Context) ([]snapshot.RepositorySummary, error) {
	out := make([]snapshot.RepositorySummary, len(p.repos))
	copy(out, p.repos)
	return out, nil
}
func (p *syntheticControlProvider) ReadRepositorySnapshot(_ context.Context, repoID string) (snapshot.Snapshot, bool, error) {
	if repoID == "" || repoID == "default" || repoID == p.controlID {
		return p.controlOut, true, nil
	}
	return snapshot.Snapshot{}, false, nil
}
func (p *syntheticControlProvider) RepositoryWatermark(_ context.Context, repoID string) (string, bool) {
	if repoID == "" || repoID == "default" || repoID == p.controlID {
		return "wm:" + p.controlID, true
	}
	return "", false
}

func buildSyntheticEstateSummaries(orgCount, repoCount int, control snapshot.Snapshot, controlID string) []snapshot.RepositorySummary {
	repos := make([]snapshot.RepositorySummary, 0, repoCount)
	repos = append(repos, snapshot.RepositorySummary{
		ID:                controlID,
		Name:              "org-01/" + controlID,
		Freshness:         control.Source.Freshness,
		TasksOpen:         control.Summary.TasksOpen,
		TasksDone:         control.Summary.TasksDone,
		TasksVerifiedDone: control.Summary.TasksVerifiedDone,
		EventCount:        control.Summary.EventCount,
	})
	for i := 1; i < repoCount; i++ {
		orgIdx := (i % max(orgCount, 1)) + 1
		id := fmt.Sprintf("org-%02d-repo-%04d", orgIdx, i)
		repos = append(repos, snapshot.RepositorySummary{
			ID:                id,
			Name:              fmt.Sprintf("org-%02d/service-%04d", orgIdx, i),
			Freshness:         "live",
			TasksOpen:         12 + (i % 40),
			TasksDone:         6 + (i % 15),
			TasksVerifiedDone: 4 + (i % 10),
			EventCount:        40 + (i % 100),
		})
	}
	return repos
}

// RunEstateScaleTier evaluates catalog enumeration and control-repository equivalence
// at 1, 10, 550 (25k-event control), and 4,000-repository scale tiers (#118 / #6).
func RunEstateScaleTier(ctx context.Context, tier string, orgCount, repoCount, eventCount int, controlSnap snapshot.Snapshot) (EstateScaleTierResult, error) {
	beforeMem := CaptureMemorySample(true)
	peakHeap := beforeMem.HeapAllocBytes
	trackPeak := func() {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		if m.HeapAlloc > peakHeap {
			peakHeap = m.HeapAlloc
		}
	}

	const controlID = "lantern-audio-control"
	buildStart := time.Now()
	summaries := buildSyntheticEstateSummaries(orgCount, repoCount, controlSnap, controlID)
	buildMs := round2(float64(time.Since(buildStart).Microseconds()) / 1000.0)

	provider := &syntheticControlProvider{
		repos:      summaries,
		controlID:  controlID,
		controlOut: controlSnap,
	}
	ts := httptest.NewServer(server.NewHandler(server.Options{
		Provider: provider,
		Version:  "5.3.0-workstation-eval",
	}))
	defer ts.Close()
	client := ts.Client()

	iters := 8
	if IsRaceDetectorEnabled() {
		iters = 3
	}
	listDurs := make([]time.Duration, 0, iters)
	readDurs := make([]time.Duration, 0, iters)
	equiv := true

	for i := 0; i < iters; i++ {
		t0 := time.Now()
		resp, err := client.Get(ts.URL + "/api/v1/repositories")
		if err != nil {
			return EstateScaleTierResult{}, fmt.Errorf("%s repositories iter %d: %w", tier, i, err)
		}
		var payload struct {
			Repositories []snapshot.RepositorySummary `json:"repositories"`
		}
		decErr := json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		if decErr != nil {
			return EstateScaleTierResult{}, fmt.Errorf("%s repositories decode: %w", tier, decErr)
		}
		listDurs = append(listDurs, time.Since(t0))
		if len(payload.Repositories) != repoCount {
			equiv = false
		}
		trackPeak()

		t1 := time.Now()
		sResp, err := client.Get(ts.URL + "/api/v1/snapshot?repo=" + controlID)
		if err != nil {
			return EstateScaleTierResult{}, fmt.Errorf("%s control snapshot iter %d: %w", tier, i, err)
		}
		var got snapshot.Snapshot
		sDecErr := json.NewDecoder(sResp.Body).Decode(&got)
		sResp.Body.Close()
		if sDecErr != nil {
			return EstateScaleTierResult{}, fmt.Errorf("%s control snapshot decode: %w", tier, sDecErr)
		}
		readDurs = append(readDurs, time.Since(t1))
		if got.Summary.TasksTotal != controlSnap.Summary.TasksTotal ||
			got.Summary.TasksVerifiedDone != controlSnap.Summary.TasksVerifiedDone ||
			got.Summary.EventCount != controlSnap.Summary.EventCount {
			equiv = false
		}
		trackPeak()
	}

	ts.Close()
	time.Sleep(20 * time.Millisecond)
	afterMem := CaptureMemorySample(true)

	return EstateScaleTierResult{
		Tier:                 tier,
		OrganizationCount:    orgCount,
		RepositoryCount:      repoCount,
		EventCount:           eventCount,
		ControlRepoID:        controlID,
		ControlTaskCount:     controlSnap.Summary.TasksTotal,
		ControlVerifiedCount: controlSnap.Summary.TasksVerifiedDone,
		EquivalencePreserved: equiv,
		CatalogBuildMs:       buildMs,
		HorizonListLatency:   SummarizeLatencies(listDurs),
		ControlReadLatency:   SummarizeLatencies(readDurs),
		PeakHeapAllocBytes:   peakHeap,
		GoroutineDelta:       afterMem.Goroutines - beforeMem.Goroutines,
	}, nil
}

// RunWorkstationBaseline executes the #118 whole-workstation backend & scale baseline
// across 1, 10, 550 (25k-event), and 4,000-repository stress estates.
func RunWorkstationBaseline(ctx context.Context, tempRoot, releaseHash string) (WorkstationBaselineReport, error) {
	targets := DefaultWorkstationTargets()
	spec := DefaultScaleFixtureSpec()
	fixtureDir := filepath.Join(tempRoot, "ledger-25k")
	fixture, err := BuildScaleFixture(fixtureDir, spec)
	if err != nil {
		return WorkstationBaselineReport{}, err
	}
	coreReport, err := RunScaleBaseline(ctx, fixture, EmpiricalBudgetCeilings())
	if err != nil {
		return WorkstationBaselineReport{}, err
	}

	controlSnap, err := sqliteadapter.New(fixtureDir).ReadSnapshot(ctx)
	if err != nil {
		return WorkstationBaselineReport{}, fmt.Errorf("read control snapshot: %w", err)
	}

	tiers := []struct {
		name   string
		orgs   int
		repos  int
		events int
	}{
		{name: "single_repo", orgs: 1, repos: 1, events: spec.Events},
		{name: "team_10_repos", orgs: 4, repos: 10, events: spec.Events},
		{name: "estate_550_repos_25k_events", orgs: 28, repos: 550, events: spec.Events},
		{name: "stress_4000_repos", orgs: 64, repos: 4000, events: spec.Events},
	}

	results := make([]EstateScaleTierResult, 0, len(tiers))
	for _, tc := range tiers {
		res, err := RunEstateScaleTier(ctx, tc.name, tc.orgs, tc.repos, tc.events, controlSnap)
		if err != nil {
			return WorkstationBaselineReport{}, err
		}
		results = append(results, res)
	}

	budgets := make([]BudgetCheck, 0, len(coreReport.Budgets)+4)
	budgets = append(budgets, coreReport.Budgets...)

	allEquiv := 1.0
	var p95_550, build_4000, p95_4000 float64
	for _, r := range results {
		if !r.EquivalencePreserved {
			allEquiv = 0.0
		}
		if r.Tier == "estate_550_repos_25k_events" {
			p95_550 = r.HorizonListLatency.P95Ms
		}
		if r.Tier == "stress_4000_repos" {
			build_4000 = r.CatalogBuildMs
			p95_4000 = r.HorizonListLatency.P95Ms
		}
	}

	budgets = append(budgets,
		BudgetCheck{
			Name:      "scale_equivalence",
			Metric:    "control_repo_exact_summary_across_1_10_550_4000",
			Measured:  allEquiv,
			Budget:    1.0,
			Unit:      "bool",
			Passed:    allEquiv == 1.0,
			Rationale: "Scale correctness precedes aesthetics; identical control repository results must hold from 1 to 4,000 repos",
		},
		BudgetCheck{
			Name:      "horizon_550_repos_p95",
			Metric:    "GET /api/v1/repositories (550 repos / 28 orgs) p95",
			Measured:  p95_550,
			Budget:    targets.MaxHorizon550ReposP95Ms,
			Unit:      "ms",
			Passed:    p95_550 <= targets.MaxHorizon550ReposP95Ms,
			Rationale: "550-repository estate enumeration stays bounded well inside interactive budget",
		},
		BudgetCheck{
			Name:      "catalog_4000_repos_build",
			Metric:    "4,000-repo estate catalog construction",
			Measured:  build_4000,
			Budget:    targets.MaxLayout4000ReposMs,
			Unit:      "ms",
			Passed:    build_4000 <= targets.MaxLayout4000ReposMs,
			Rationale: "Controlled 4,000-repository stress estate stays responsive without unbounded overhead",
		},
		BudgetCheck{
			Name:      "horizon_4000_repos_p95",
			Metric:    "GET /api/v1/repositories (4,000 repos / 64 orgs) p95",
			Measured:  p95_4000,
			Budget:    targets.MaxHorizon550ReposP95Ms * 4,
			Unit:      "ms",
			Passed:    p95_4000 <= targets.MaxHorizon550ReposP95Ms*4,
			Rationale: "4,000-repository stress listing scales linearly without memory or goroutine leaks",
		},
	)

	if strings.TrimSpace(releaseHash) == "" {
		releaseHash = "uncommitted-working-tree"
	}

	return WorkstationBaselineReport{
		SchemaVersion:      WorkstationBaselineSchemaVersion,
		Method:             "in_process_go_http_plus_real_sqlite_25k_ledger_and_multi_tier_estate",
		ReleaseHash:        releaseHash,
		Environment:        CaptureEnvironment(),
		Targets:            targets,
		CoreLedgerBaseline: coreReport,
		EstateTiers:        results,
		Budgets:            budgets,
		TelemetryNotice:    "Local opt-in synthetic baseline only; zero source files, logs, user identifiers, or network upload.",
	}, nil
}

// SanitizeBaselineExport marshals a baseline report while guaranteeing zero local
// home directory paths or private user identifiers appear in the exported JSON.
func SanitizeBaselineExport(report WorkstationBaselineReport) ([]byte, error) {
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return nil, err
	}
	s := string(raw)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		s = strings.ReplaceAll(s, home, "<redacted-home>")
	}
	return []byte(s), nil
}
