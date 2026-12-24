package eval

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/server"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	_ "modernc.org/sqlite"
)

type EnvironmentProfile struct {
	GOOS         string `json:"goos"`
	GOARCH       string `json:"goarch"`
	GoVersion    string `json:"go_version"`
	NumCPU       int    `json:"num_cpu"`
	GOMAXPROCS   int    `json:"gomaxprocs"`
	RaceDetector bool   `json:"race_detector"`
	CapturedAt   string `json:"captured_at"`
}

func IsRaceDetectorEnabled() bool {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "-race" && s.Value == "true" {
				return true
			}
		}
	}
	return false
}

func CaptureEnvironment() EnvironmentProfile {
	return EnvironmentProfile{
		GOOS:         runtime.GOOS,
		GOARCH:       runtime.GOARCH,
		GoVersion:    runtime.Version(),
		NumCPU:       runtime.NumCPU(),
		GOMAXPROCS:   runtime.GOMAXPROCS(0),
		RaceDetector: IsRaceDetectorEnabled(),
		CapturedAt:   time.Now().UTC().Format(time.RFC3339),
	}
}

type ScaleFixtureSpec struct {
	Name       string `json:"name"`
	Agents     int    `json:"agents"`
	Workspaces int    `json:"workspaces"`
	Tasks      int    `json:"tasks"`
	Events     int    `json:"events"`
	Proofs     int    `json:"proofs"`
	Knowledge  int    `json:"knowledge"`
}

func DefaultScaleFixtureSpec() ScaleFixtureSpec {
	return ScaleFixtureSpec{
		Name:       "multi_agent_25k_ledger",
		Agents:     32,
		Workspaces: 32,
		Tasks:      1200,
		Events:     25000,
		Proofs:     240,
		Knowledge:  160,
	}
}

type ScaleFixture struct {
	Spec     ScaleFixtureSpec `json:"spec"`
	RepoRoot string           `json:"-"`
	DBPath   string           `json:"-"`
	DBBytes  int64            `json:"db_bytes"`
	WALBytes int64            `json:"wal_bytes"`
	BuildMs  float64          `json:"build_ms"`
}

type LatencySummary struct {
	Samples int     `json:"samples"`
	MinMs   float64 `json:"min_ms"`
	P50Ms   float64 `json:"p50_ms"`
	P95Ms   float64 `json:"p95_ms"`
	P99Ms   float64 `json:"p99_ms"`
	MaxMs   float64 `json:"max_ms"`
	MeanMs  float64 `json:"mean_ms"`
}

func SummarizeLatencies(durations []time.Duration) LatencySummary {
	if len(durations) == 0 {
		return LatencySummary{}
	}
	ms := make([]float64, len(durations))
	var sum float64
	for i, d := range durations {
		v := float64(d.Microseconds()) / 1000.0
		ms[i] = v
		sum += v
	}
	sort.Float64s(ms)
	pct := func(p float64) float64 {
		idx := int(math.Ceil(p*float64(len(ms)))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= len(ms) {
			idx = len(ms) - 1
		}
		return round2(ms[idx])
	}
	return LatencySummary{
		Samples: len(ms),
		MinMs:   round2(ms[0]),
		P50Ms:   pct(0.50),
		P95Ms:   pct(0.95),
		P99Ms:   pct(0.99),
		MaxMs:   round2(ms[len(ms)-1]),
		MeanMs:  round2(sum / float64(len(ms))),
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

type MemorySample struct {
	HeapAllocBytes  uint64 `json:"heap_alloc_bytes"`
	HeapInuseBytes  uint64 `json:"heap_inuse_bytes"`
	HeapObjects     uint64 `json:"heap_objects"`
	TotalAllocBytes uint64 `json:"total_alloc_bytes"`
	NumGC           uint32 `json:"num_gc"`
	Goroutines      int    `json:"goroutines"`
}

func CaptureMemorySample(runGC bool) MemorySample {
	if runGC {
		runtime.GC()
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return MemorySample{
		HeapAllocBytes:  m.HeapAlloc,
		HeapInuseBytes:  m.HeapInuse,
		HeapObjects:     m.HeapObjects,
		TotalAllocBytes: m.TotalAlloc,
		NumGC:           m.NumGC,
		Goroutines:      runtime.NumGoroutine(),
	}
}

type BudgetCheck struct {
	Name      string  `json:"name"`
	Metric    string  `json:"metric"`
	Measured  float64 `json:"measured"`
	Budget    float64 `json:"budget"`
	Unit      string  `json:"unit"`
	Passed    bool    `json:"passed"`
	Rationale string  `json:"rationale"`
}

type ScaleBudgetCeilings struct {
	MaxColdStartMs         float64
	MaxSnapshotP95Ms       float64
	MaxQuickSummaryP95Ms   float64
	MaxEventPageP95Ms      float64
	MaxSceneP95Ms          float64
	MaxRefreshLagP95Ms     float64
	MaxAllocPerSnapshotMiB float64
	MaxIdleHeapMiB         float64
	MaxGoroutineLeakCount  int
}

func EmpiricalBudgetCeilings() ScaleBudgetCeilings {
	if IsRaceDetectorEnabled() {
		return ScaleBudgetCeilings{
			MaxColdStartMs:         3000,
			MaxSnapshotP95Ms:       2500,
			MaxQuickSummaryP95Ms:   1200,
			MaxEventPageP95Ms:      1500,
			MaxSceneP95Ms:          3000,
			MaxRefreshLagP95Ms:     500,
			MaxAllocPerSnapshotMiB: 32,
			MaxIdleHeapMiB:         64,
			MaxGoroutineLeakCount:  4,
		}
	}
	return ScaleBudgetCeilings{
		MaxColdStartMs:         150,
		MaxSnapshotP95Ms:       100,
		MaxQuickSummaryP95Ms:   30,
		MaxEventPageP95Ms:      25,
		MaxSceneP95Ms:          120,
		MaxRefreshLagP95Ms:     150,
		MaxAllocPerSnapshotMiB: 24,
		MaxIdleHeapMiB:         16,
		MaxGoroutineLeakCount:  4,
	}
}

type ScaleBaselineReport struct {
	SchemaVersion         string             `json:"schema_version"`
	Environment           EnvironmentProfile `json:"environment"`
	Fixture               ScaleFixture       `json:"fixture"`
	ColdStartMs           float64            `json:"cold_start_ms"`
	SnapshotLatency       LatencySummary     `json:"snapshot_latency"`
	QuickSummaryLatency   LatencySummary     `json:"quick_summary_latency"`
	EventPageLatency      LatencySummary     `json:"event_page_latency"`
	SceneLatency          LatencySummary     `json:"scene_latency"`
	RefreshLag            LatencySummary     `json:"refresh_lag"`
	BeforeMemory          MemorySample       `json:"before_memory"`
	PeakHeapAllocBytes    uint64             `json:"peak_heap_alloc_bytes"`
	IdleMemory            MemorySample       `json:"idle_memory"`
	AllocPerSnapshotBytes uint64             `json:"alloc_per_snapshot_bytes"`
	GoroutineDelta        int                `json:"goroutine_delta"`
	Budgets               []BudgetCheck      `json:"budgets"`
}

func BuildScaleFixture(repoRoot string, spec ScaleFixtureSpec) (ScaleFixture, error) {
	start := time.Now()
	dbDir := filepath.Join(repoRoot, ".decapod", "data")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		return ScaleFixture{}, err
	}
	dbPath := filepath.Join(dbDir, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return ScaleFixture{}, err
	}
	defer db.Close()

	schema := `
		PRAGMA journal_mode = WAL;
		PRAGMA synchronous = OFF;

		CREATE TABLE tasks (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT,
			status TEXT NOT NULL,
			priority TEXT,
			owner TEXT,
			assigned_to TEXT,
			tags TEXT,
			depends_on TEXT,
			blocks TEXT,
			parent_task_id TEXT,
			component TEXT,
			lease_expires_at TEXT,
			lease_generation INTEGER DEFAULT 1,
			lease_lifecycle TEXT,
			intent_anchor TEXT,
			revision INTEGER DEFAULT 1,
			created_at TEXT,
			updated_at TEXT,
			completed_at TEXT
		);
		CREATE INDEX idx_tasks_updated ON tasks(updated_at DESC);

		CREATE TABLE task_dependencies (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			depends_on_task_id TEXT NOT NULL
		);

		CREATE TABLE task_tags (
			task_id TEXT NOT NULL,
			tag TEXT NOT NULL
		);

		CREATE TABLE task_owners (
			task_id TEXT NOT NULL,
			agent_id TEXT NOT NULL,
			claimed_at TEXT NOT NULL
		);

		CREATE TABLE task_verification (
			todo_id TEXT PRIMARY KEY,
			last_verified_status TEXT,
			last_verified_at TEXT,
			last_verified_notes TEXT,
			candidate_sha TEXT,
			verification_artifacts TEXT
		);

		CREATE TABLE events (
			event_id TEXT PRIMARY KEY,
			seq INTEGER NOT NULL,
			ts TEXT NOT NULL,
			stream TEXT NOT NULL,
			subject_kind TEXT,
			subject_id TEXT,
			event_type TEXT NOT NULL,
			actor TEXT,
			payload TEXT
		);
		CREATE INDEX idx_events_seq ON events(seq);
		CREATE INDEX idx_events_stream_seq ON events(stream, seq);

		CREATE TABLE agents (
			agent_id TEXT PRIMARY KEY,
			trust_level TEXT,
			last_seen TEXT,
			status TEXT,
			updated_at TEXT
		);

		CREATE TABLE authoring_bindings (
			id TEXT PRIMARY KEY,
			worktree_id TEXT,
			branch TEXT,
			owner TEXT,
			status TEXT,
			task_id TEXT,
			lease_generation INTEGER,
			lease_expires_at TEXT,
			updated_at TEXT
		);

		CREATE TABLE sessions (
			id TEXT PRIMARY KEY,
			title TEXT,
			status TEXT,
			agent_id TEXT,
			updated_at TEXT
		);

		CREATE TABLE claims (
			id TEXT PRIMARY KEY,
			subject TEXT,
			kind TEXT,
			provenance TEXT,
			status TEXT,
			created_at TEXT
		);

		CREATE TABLE proof_events (
			event_id TEXT PRIMARY KEY,
			claim_id TEXT,
			ts TEXT,
			surface TEXT,
			result TEXT,
			sla_seconds INTEGER DEFAULT 60,
			candidate_sha TEXT
		);

		CREATE TABLE approvals (
			approval_id TEXT PRIMARY KEY,
			action_fingerprint TEXT,
			actor TEXT,
			ts TEXT,
			scope TEXT
		);

		CREATE TABLE health_cache (
			claim_id TEXT PRIMARY KEY,
			computed_state TEXT
		);

		CREATE TABLE knowledge (
			id TEXT PRIMARY KEY,
			title TEXT,
			content TEXT,
			provenance TEXT,
			status TEXT,
			created_at TEXT,
			updated_at TEXT
		);

		CREATE TABLE decisions (
			id TEXT PRIMARY KEY,
			question_text TEXT,
			chosen_label TEXT,
			rationale TEXT,
			actor TEXT,
			created_at TEXT
		);

		CREATE TABLE obligations (
			id TEXT PRIMARY KEY,
			intent_ref TEXT,
			risk_tier TEXT,
			required_proofs TEXT,
			status TEXT,
			state_commit_root TEXT,
			created_at TEXT,
			updated_at TEXT
		);

		CREATE TABLE obligation_edges (
			edge_id TEXT PRIMARY KEY,
			from_id TEXT,
			to_id TEXT,
			kind TEXT
		);

		CREATE TABLE nodes (
			id TEXT PRIMARY KEY,
			node_type TEXT,
			title TEXT,
			body TEXT,
			actor TEXT,
			status TEXT,
			created_at TEXT,
			updated_at TEXT
		);

		CREATE TABLE node_edges (
			id TEXT PRIMARY KEY,
			source_id TEXT,
			target_id TEXT,
			edge_type TEXT
		);
	`
	if _, err := db.Exec(schema); err != nil {
		return ScaleFixture{}, fmt.Errorf("create scale schema: %w", err)
	}

	now := time.Now().UTC()
	ts := func(delta time.Duration) string {
		return now.Add(delta).Format(time.RFC3339)
	}

	tx, err := db.Begin()
	if err != nil {
		return ScaleFixture{}, err
	}
	defer tx.Rollback()

	agentStmt, err := tx.Prepare(`INSERT INTO agents (agent_id, trust_level, last_seen, status, updated_at) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	for i := 0; i < spec.Agents; i++ {
		st := "active"
		seen := ts(-time.Duration(i*10) * time.Second)
		if i%4 == 2 {
			st = "idle"
			seen = ts(-8 * time.Minute)
		} else if i%4 == 3 {
			st = "stale"
			seen = ts(-35 * time.Minute)
		}
		if _, err := agentStmt.Exec(fmt.Sprintf("agent-%02d", i), "verified", seen, st, seen); err != nil {
			return ScaleFixture{}, err
		}
	}
	agentStmt.Close()

	taskStmt, err := tx.Prepare(`
		INSERT INTO tasks (id, title, description, status, priority, owner, assigned_to, tags, depends_on, blocks, parent_task_id, component, lease_expires_at, lease_generation, lease_lifecycle, intent_anchor, revision, created_at, updated_at, completed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return ScaleFixture{}, err
	}
	depStmt, err := tx.Prepare(`INSERT INTO task_dependencies (id, task_id, depends_on_task_id) VALUES (?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	verStmt, err := tx.Prepare(`INSERT INTO task_verification (todo_id, last_verified_status, last_verified_at, last_verified_notes, candidate_sha, verification_artifacts) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	components := []string{"sqliteadapter", "server", "snapshot", "scene", "manifold", "web-ui", "eval", "bundle"}
	for i := 0; i < spec.Tasks; i++ {
		tid := fmt.Sprintf("task_%05d", i)
		aid := fmt.Sprintf("agent-%02d", i%max(spec.Agents, 1))
		comp := components[i%len(components)]
		status := "open"
		leaseExp := ""
		leaseLC := ""
		completedAt := ""
		switch i % 5 {
		case 0:
			status = "done"
			completedAt = ts(-time.Duration(i+1) * time.Minute)
		case 1:
			status = "in_progress"
			leaseExp = ts(30 * time.Minute)
			leaseLC = "claimed"
		case 2:
			status = "open"
			if i%10 == 2 {
				leaseExp = ts(-20 * time.Minute)
			}
		case 3:
			status = "blocked"
			leaseExp = ts(-15 * time.Minute)
		case 4:
			status = "done"
			completedAt = ts(-time.Duration(i+2) * time.Minute)
		}
		parentID := ""
		if i > 0 && i%6 != 0 {
			parentID = fmt.Sprintf("task_%05d", (i/6)*6)
		}
		upd := ts(-time.Duration(spec.Tasks-i) * time.Second)
		if _, err := taskStmt.Exec(
			tid,
			fmt.Sprintf("Scale workload task %05d (%s)", i, comp),
			fmt.Sprintf("Deterministic multi-agent scale test task %d in component %s", i, comp),
			status,
			"medium",
			aid,
			aid,
			"scale,"+comp,
			"",
			"",
			parentID,
			comp,
			leaseExp,
			1+(i%4),
			leaseLC,
			fmt.Sprintf("intent:scale-%02d", i%16),
			1+(i%7),
			ts(-time.Duration(spec.Tasks+i)*time.Second),
			upd,
			completedAt,
		); err != nil {
			return ScaleFixture{}, err
		}
		if i > 0 && i%4 == 0 {
			if _, err := depStmt.Exec(fmt.Sprintf("dep_%05d", i), tid, fmt.Sprintf("task_%05d", i-1)); err != nil {
				return ScaleFixture{}, err
			}
		}
		if status == "done" {
			verStatus := "pass"
			if i%10 == 4 {
				verStatus = "claimed"
			}
			if _, err := verStmt.Exec(tid, verStatus, completedAt, "Scale verification record", "", `{}`); err != nil {
				return ScaleFixture{}, err
			}
		}
	}
	taskStmt.Close()
	depStmt.Close()
	verStmt.Close()

	wsStmt, err := tx.Prepare(`INSERT INTO authoring_bindings (id, worktree_id, branch, owner, status, task_id, lease_generation, lease_expires_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	for i := 0; i < spec.Workspaces; i++ {
		st := "active"
		exp := ts(25 * time.Minute)
		if i%3 == 2 {
			st = "retired"
			exp = ""
		}
		if _, err := wsStmt.Exec(
			fmt.Sprintf("ws_%03d", i),
			fmt.Sprintf("wt_%03d", i),
			fmt.Sprintf("agent/agent-%02d/task_%05d-scale", i%max(spec.Agents, 1), i),
			fmt.Sprintf("agent-%02d", i%max(spec.Agents, 1)),
			st,
			fmt.Sprintf("task_%05d", i%max(spec.Tasks, 1)),
			1+(i%3),
			exp,
			ts(-time.Duration(i*30)*time.Second),
		); err != nil {
			return ScaleFixture{}, err
		}
	}
	wsStmt.Close()

	claimStmt, err := tx.Prepare(`INSERT INTO claims (id, subject, kind, provenance, status, created_at) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	peStmt, err := tx.Prepare(`INSERT INTO proof_events (event_id, claim_id, ts, surface, result, sla_seconds, candidate_sha) VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	hcStmt, err := tx.Prepare(`INSERT INTO health_cache (claim_id, computed_state) VALUES (?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	for i := 0; i < spec.Proofs; i++ {
		cid := fmt.Sprintf("clm_%04d", i)
		res := "pass"
		if i%17 == 0 {
			res = "fail"
		}
		tstr := ts(-time.Duration(i*15) * time.Second)
		if _, err := claimStmt.Exec(cid, fmt.Sprintf("Scale claim %04d", i), "scale_proof", fmt.Sprintf("task_%05d", i%max(spec.Tasks, 1)), res, tstr); err != nil {
			return ScaleFixture{}, err
		}
		if _, err := peStmt.Exec(fmt.Sprintf("pe_%04d", i), cid, tstr, "decapod.validate", res, 60, ""); err != nil {
			return ScaleFixture{}, err
		}
		if _, err := hcStmt.Exec(cid, res); err != nil {
			return ScaleFixture{}, err
		}
	}
	claimStmt.Close()
	peStmt.Close()
	hcStmt.Close()

	knStmt, err := tx.Prepare(`INSERT INTO knowledge (id, title, content, provenance, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	obStmt, err := tx.Prepare(`INSERT INTO obligations (id, intent_ref, risk_tier, required_proofs, status, state_commit_root, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	for i := 0; i < spec.Knowledge; i++ {
		tstr := ts(-time.Duration(i*45) * time.Second)
		if i%2 == 0 {
			if _, err := knStmt.Exec(fmt.Sprintf("knw_%04d", i), fmt.Sprintf("Knowledge item %04d", i), "Deterministic scale knowledge entry.", "scale-harness", "active", tstr, tstr); err != nil {
				return ScaleFixture{}, err
			}
		} else {
			if _, err := obStmt.Exec(fmt.Sprintf("obl_%04d", i), fmt.Sprintf("intent:scale-%02d", i%16), "medium", `["clm_0000"]`, "open", "", tstr, tstr); err != nil {
				return ScaleFixture{}, err
			}
		}
	}
	knStmt.Close()
	obStmt.Close()

	evStmt, err := tx.Prepare(`INSERT INTO events (event_id, seq, ts, stream, subject_kind, subject_id, event_type, actor, payload) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return ScaleFixture{}, err
	}
	for i := 1; i <= spec.Events; i++ {
		stream := "work"
		evType := "task.updated"
		switch i % 10 {
		case 0:
			stream = "proof"
			evType = "proof.verified"
		case 1, 2:
			stream = "work"
			evType = "task.lease.renewed"
		case 3, 4, 5:
			stream = "broker"
			evType = "policy.zone.get"
		case 6:
			stream = "governance"
			evType = "obligation.evaluated"
		}
		aid := fmt.Sprintf("agent-%02d", i%max(spec.Agents, 1))
		tid := fmt.Sprintf("task_%05d", i%max(spec.Tasks, 1))
		evTS := now.Add(-time.Duration(spec.Events-i) * time.Second).Format(time.RFC3339)
		payload := fmt.Sprintf(`{"summary":"Event %d (%s)","task_id":"%s","agent_id":"%s"}`, i, evType, tid, aid)
		if _, err := evStmt.Exec(
			fmt.Sprintf("evt_%07d", i),
			i,
			evTS,
			stream,
			"task",
			tid,
			evType,
			aid,
			payload,
		); err != nil {
			return ScaleFixture{}, err
		}
	}
	evStmt.Close()

	if err := tx.Commit(); err != nil {
		return ScaleFixture{}, err
	}

	var dbSize, walSize int64
	if fi, err := os.Stat(dbPath); err == nil {
		dbSize = fi.Size()
	}
	if wi, err := os.Stat(dbPath + "-wal"); err == nil {
		walSize = wi.Size()
	}
	return ScaleFixture{
		Spec:     spec,
		RepoRoot: repoRoot,
		DBPath:   dbPath,
		DBBytes:  dbSize,
		WALBytes: walSize,
		BuildMs:  round2(float64(time.Since(start).Microseconds()) / 1000.0),
	}, nil
}

func AppendSyntheticEvent(dbPath string, seq int64, summary string) error {

	dsn := url.URL{Scheme: "file", Path: dbPath, RawQuery: "_pragma=busy_timeout(100)"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`
		INSERT INTO events (event_id, seq, ts, stream, subject_kind, subject_id, event_type, actor, payload)
		VALUES (?, ?, ?, 'work', 'task', 'task_00001', 'task.updated', 'agent-00', ?)
	`,
		fmt.Sprintf("evt_%07d", seq),
		seq,
		time.Now().UTC().Format(time.RFC3339),
		fmt.Sprintf(`{"summary":%q,"task_id":"task_00001","agent_id":"agent-00"}`, summary),
	)
	return err
}

func RunScaleBaseline(ctx context.Context, fixture ScaleFixture, ceilings ScaleBudgetCeilings) (ScaleBaselineReport, error) {
	beforeMem := CaptureMemorySample(true)
	peakHeap := beforeMem.HeapAllocBytes
	trackPeak := func() {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		if m.HeapAlloc > peakHeap {
			peakHeap = m.HeapAlloc
		}
	}

	reader := sqliteadapter.New(fixture.RepoRoot)

	coldStart := time.Now()
	handler := server.NewHandler(server.Options{
		Provider:        &server.SQLiteProvider{Reader: reader},
		Version:         "4.4.1-scale-eval",
		SSEPollInterval: 20 * time.Millisecond,
	})
	ts := httptest.NewServer(handler)
	defer ts.Close()

	client := ts.Client()
	hResp, err := client.Get(ts.URL + "/api/v1/health")
	if err != nil {
		return ScaleBaselineReport{}, fmt.Errorf("cold start health: %w", err)
	}
	hResp.Body.Close()
	if hResp.StatusCode != http.StatusOK {
		return ScaleBaselineReport{}, fmt.Errorf("cold start health status %d", hResp.StatusCode)
	}

	sResp, err := client.Get(ts.URL + "/api/v1/snapshot")
	if err != nil {
		return ScaleBaselineReport{}, fmt.Errorf("cold start snapshot: %w", err)
	}
	var firstSnap snapshot.Snapshot
	if err := json.NewDecoder(sResp.Body).Decode(&firstSnap); err != nil {
		sResp.Body.Close()
		return ScaleBaselineReport{}, fmt.Errorf("decode cold start snapshot: %w", err)
	}
	sResp.Body.Close()
	if err := firstSnap.Validate(); err != nil {
		return ScaleBaselineReport{}, fmt.Errorf("cold start snapshot invalid: %w", err)
	}
	coldStartMs := round2(float64(time.Since(coldStart).Microseconds()) / 1000.0)
	trackPeak()

	snapIters := 20
	quickIters := 20
	pageIters := 20
	sceneIters := 8
	lagIters := 5
	if IsRaceDetectorEnabled() {
		snapIters = 6
		quickIters = 6
		pageIters = 6
		sceneIters = 3
		lagIters = 3
	}
	snapDurs := make([]time.Duration, 0, snapIters)
	var memBeforeSnaps, memAfterSnaps runtime.MemStats
	runtime.ReadMemStats(&memBeforeSnaps)
	for i := 0; i < snapIters; i++ {
		t0 := time.Now()
		resp, err := client.Get(ts.URL + "/api/v1/snapshot")
		if err != nil {
			return ScaleBaselineReport{}, fmt.Errorf("snapshot iter %d: %w", i, err)
		}
		var snap snapshot.Snapshot
		decErr := json.NewDecoder(resp.Body).Decode(&snap)
		resp.Body.Close()
		if decErr != nil {
			return ScaleBaselineReport{}, fmt.Errorf("snapshot decode iter %d: %w", i, decErr)
		}
		if err := snap.Validate(); err != nil {
			return ScaleBaselineReport{}, fmt.Errorf("snapshot validate iter %d: %w", i, err)
		}
		snapDurs = append(snapDurs, time.Since(t0))
		trackPeak()
	}
	runtime.ReadMemStats(&memAfterSnaps)
	allocPerSnap := (memAfterSnaps.TotalAlloc - memBeforeSnaps.TotalAlloc) / uint64(snapIters)

	quickDurs := make([]time.Duration, 0, quickIters)
	for i := 0; i < quickIters; i++ {
		t0 := time.Now()
		sum := reader.ReadQuickSummary(ctx, "scale-repo", "scale-repo")
		if sum.Freshness == "disconnected" {
			return ScaleBaselineReport{}, fmt.Errorf("quick summary disconnected at iter %d", i)
		}
		quickDurs = append(quickDurs, time.Since(t0))
		trackPeak()
	}

	pageDurs := make([]time.Duration, 0, pageIters)
	var prevCursor string
	seenEventIDs := make(map[string]bool, pageIters*100)
	for i := 0; i < pageIters; i++ {
		u := ts.URL + "/api/v1/events/page?limit=100"
		if prevCursor != "" {
			u += "&cursor=" + prevCursor
		}
		t0 := time.Now()
		resp, err := client.Get(u)
		if err != nil {
			return ScaleBaselineReport{}, fmt.Errorf("event page iter %d: %w", i, err)
		}
		var page sqliteadapter.EventPage
		decErr := json.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if decErr != nil {
			return ScaleBaselineReport{}, fmt.Errorf("event page decode iter %d: %w", i, decErr)
		}
		if resp.StatusCode != http.StatusOK || page.CursorReset || page.Returned == 0 {
			return ScaleBaselineReport{}, fmt.Errorf("event page unexpected iter %d: status=%d page=%+v", i, resp.StatusCode, page)
		}
		for _, ev := range page.Events {
			if seenEventIDs[ev.EventID] {
				return ScaleBaselineReport{}, fmt.Errorf("duplicate event %q encountered across cursor pagination", ev.EventID)
			}
			seenEventIDs[ev.EventID] = true
		}
		prevCursor = page.PrevCursor
		pageDurs = append(pageDurs, time.Since(t0))
		trackPeak()
	}

	sceneAdapter := scene.NewAdapterV2(fixture.RepoRoot)
	sceneDurs := make([]time.Duration, 0, sceneIters)
	for i := 0; i < sceneIters; i++ {
		t0 := time.Now()
		sc, err := sceneAdapter.ReadScene(ctx, scene.ReadOptions{Limit: 200, EventLimit: 200})
		if err != nil || sc.SchemaVersion == "" {
			return ScaleBaselineReport{}, fmt.Errorf("scene read iter %d: %w", i, err)
		}
		sceneDurs = append(sceneDurs, time.Since(t0))
		trackPeak()
	}

	lagDurs := make([]time.Duration, 0, lagIters)
	sseCtx, sseCancel := context.WithTimeout(ctx, 10*time.Second)
	defer sseCancel()
	sseReq, err := http.NewRequestWithContext(sseCtx, http.MethodGet, ts.URL+"/api/v1/events", nil)
	if err != nil {
		return ScaleBaselineReport{}, err
	}
	sseResp, err := client.Do(sseReq)
	if err != nil {
		return ScaleBaselineReport{}, fmt.Errorf("open SSE for refresh lag: %w", err)
	}
	scanner := bufio.NewScanner(sseResp.Body)
	waitForEvent := func(want string) error {
		for scanner.Scan() {
			if strings.TrimSpace(scanner.Text()) == "event: "+want {
				return nil
			}
		}
		if err := scanner.Err(); err != nil {
			return err
		}
		return fmt.Errorf("SSE stream closed before %q", want)
	}
	if err := waitForEvent("connected"); err != nil {
		sseResp.Body.Close()
		return ScaleBaselineReport{}, err
	}
	nextSeq := int64(fixture.Spec.Events + 1)
	for i := 0; i < lagIters; i++ {
		tWrite := time.Now()
		if err := AppendSyntheticEvent(fixture.DBPath, nextSeq, fmt.Sprintf("refresh-lag-probe-%d", i)); err != nil {
			sseResp.Body.Close()
			return ScaleBaselineReport{}, err
		}
		nextSeq++
		if err := waitForEvent("snapshot_changed"); err != nil {
			sseResp.Body.Close()
			return ScaleBaselineReport{}, err
		}
		lagDurs = append(lagDurs, time.Since(tWrite))
		trackPeak()
	}
	sseCancel()
	sseResp.Body.Close()
	ts.Close()

	time.Sleep(40 * time.Millisecond)
	idleMem := CaptureMemorySample(true)

	report := ScaleBaselineReport{
		SchemaVersion:         "darkmatter.scale_baseline.v1",
		Environment:           CaptureEnvironment(),
		Fixture:               fixture,
		ColdStartMs:           coldStartMs,
		SnapshotLatency:       SummarizeLatencies(snapDurs),
		QuickSummaryLatency:   SummarizeLatencies(quickDurs),
		EventPageLatency:      SummarizeLatencies(pageDurs),
		SceneLatency:          SummarizeLatencies(sceneDurs),
		RefreshLag:            SummarizeLatencies(lagDurs),
		BeforeMemory:          beforeMem,
		PeakHeapAllocBytes:    peakHeap,
		IdleMemory:            idleMem,
		AllocPerSnapshotBytes: allocPerSnap,
		GoroutineDelta:        idleMem.Goroutines - beforeMem.Goroutines,
	}
	report.Budgets = EvaluateScaleBudgets(report, ceilings)
	return report, nil
}

func EvaluateScaleBudgets(r ScaleBaselineReport, c ScaleBudgetCeilings) []BudgetCheck {
	allocMiB := round2(float64(r.AllocPerSnapshotBytes) / (1024 * 1024))
	idleMiB := round2(float64(r.IdleMemory.HeapAllocBytes) / (1024 * 1024))
	return []BudgetCheck{
		{
			Name:      "cold_start",
			Metric:    "handler_init_plus_health_and_first_snapshot",
			Measured:  r.ColdStartMs,
			Budget:    c.MaxColdStartMs,
			Unit:      "ms",
			Passed:    r.ColdStartMs <= c.MaxColdStartMs,
			Rationale: "Bounded startup over 25k-event SQLite store without full-ledger materialization",
		},
		{
			Name:      "snapshot_p95",
			Metric:    "GET /api/v1/snapshot p95",
			Measured:  r.SnapshotLatency.P95Ms,
			Budget:    c.MaxSnapshotP95Ms,
			Unit:      "ms",
			Passed:    r.SnapshotLatency.P95Ms <= c.MaxSnapshotP95Ms,
			Rationale: "Two-step bounded tail scan keeps snapshot latency predictable on 25k+ event ledgers",
		},
		{
			Name:      "quick_summary_p95",
			Metric:    "ReadQuickSummary p95",
			Measured:  r.QuickSummaryLatency.P95Ms,
			Budget:    c.MaxQuickSummaryP95Ms,
			Unit:      "ms",
			Passed:    r.QuickSummaryLatency.P95Ms <= c.MaxQuickSummaryP95Ms,
			Rationale: "Horizon portfolio discovery uses bounded row probes rather than full-table scans",
		},
		{
			Name:      "event_page_p95",
			Metric:    "GET /api/v1/events/page?limit=100 p95",
			Measured:  r.EventPageLatency.P95Ms,
			Budget:    c.MaxEventPageP95Ms,
			Unit:      "ms",
			Passed:    r.EventPageLatency.P95Ms <= c.MaxEventPageP95Ms,
			Rationale: "Keyset cursor pagination seeks by seq index without scanning full ledger",
		},
		{
			Name:      "scene_p95",
			Metric:    "scene.AdapterV2.ReadScene p95",
			Measured:  r.SceneLatency.P95Ms,
			Budget:    c.MaxSceneP95Ms,
			Unit:      "ms",
			Passed:    r.SceneLatency.P95Ms <= c.MaxSceneP95Ms,
			Rationale: "36-table schema-native scene projection stays bounded via explicit pagination",
		},
		{
			Name:      "refresh_lag_p95",
			Metric:    "WAL commit to SSE snapshot_changed p95",
			Measured:  r.RefreshLag.P95Ms,
			Budget:    c.MaxRefreshLagP95Ms,
			Unit:      "ms",
			Passed:    r.RefreshLag.P95Ms <= c.MaxRefreshLagP95Ms,
			Rationale: "Lightweight stat/WAL watermark polling delivers sub-second change invalidation",
		},
		{
			Name:      "alloc_per_snapshot",
			Metric:    "mean heap bytes allocated per snapshot request",
			Measured:  allocMiB,
			Budget:    c.MaxAllocPerSnapshotMiB,
			Unit:      "MiB",
			Passed:    allocMiB <= c.MaxAllocPerSnapshotMiB,
			Rationale: "Payload truncation and bounded collections cap per-request allocation",
		},
		{
			Name:      "idle_heap",
			Metric:    "post-GC steady-state idle HeapAlloc",
			Measured:  idleMiB,
			Budget:    c.MaxIdleHeapMiB,
			Unit:      "MiB",
			Passed:    idleMiB <= c.MaxIdleHeapMiB,
			Rationale: "No persistent analytical store or unbounded caches retained after requests close",
		},
		{
			Name:      "goroutine_leak",
			Metric:    "post-close goroutine delta",
			Measured:  float64(r.GoroutineDelta),
			Budget:    float64(c.MaxGoroutineLeakCount),
			Unit:      "goroutines",
			Passed:    r.GoroutineDelta <= c.MaxGoroutineLeakCount,
			Rationale: "Closed SSE streams and HTTP handlers release all background goroutines cleanly",
		},
	}
}

type crossHarness25kScaleObserver struct {
	spans []server.CrossHarnessRawSpan
}

func (o *crossHarness25kScaleObserver) ObserveCrossHarnessSessions(_ context.Context, req server.CrossHarnessObserveRequest) (server.CrossHarnessRawObservation, error) {
	return server.CrossHarnessRawObservation{
		Sessions: []server.CrossHarnessRawSession{
			{
				SessionID:        "scale_25k_session",
				Harness:          "codex",
				AdapterID:        "pincher.observation.v1",
				AdapterKind:      "pincher_observation",
				Provider:         "openai",
				Model:            "gpt-5.4",
				RepoID:           req.RepoID,
				ObservedRevision: req.SelectedRevision,
				Freshness:        "observed",
				CostBasis:        "included_subscription",
				ExternalOnly:     true,
				Spans:            o.spans,
			},
		},
	}, nil
}

type CrossHarnessScaleReport struct {
	SchemaVersion  string         `json:"schema_version"`
	TotalSpans     int            `json:"total_spans"`
	WindowSize     int            `json:"window_size"`
	Latency        LatencySummary `json:"latency"`
	MaxBodyBytes   int            `json:"max_body_bytes"`
	GoroutineDelta int            `json:"goroutine_delta"`
	Passed         bool           `json:"passed"`
}

func RunCrossHarness25kSliceBudget(ctx context.Context, ceilings ScaleBudgetCeilings) (CrossHarnessScaleReport, error) {
	const totalSpans = 25000
	const windowSize = 60

	dur := int64(15)
	tok := int64(32)
	spans := make([]server.CrossHarnessRawSpan, totalSpans)
	for i := 0; i < totalSpans; i++ {
		parent := ""
		if i > 0 && i%8 != 0 {
			parent = fmt.Sprintf("sp_%05d", (i/8)*8)
		}
		spans[i] = server.CrossHarnessRawSpan{
			SpanID:          fmt.Sprintf("sp_%05d", i),
			ParentSpanID:    parent,
			Kind:            "tool_call",
			Title:           fmt.Sprintf("Scale span %05d", i),
			StartedAt:       "2026-12-23T10:00:00Z",
			Seq:             int64(i + 1),
			Status:          "ok",
			DurationMs:      &dur,
			DurationQuality: "observed",
			InputTokens:     &tok,
			TokenQuality:    "observed",
		}
	}

	beforeMem := CaptureMemorySample(true)
	handler := server.NewHandler(server.Options{
		Provider:             &server.FixtureProvider{},
		CrossHarnessObserver: &crossHarness25kScaleObserver{spans: spans},
		Version:              "5.2.10-scale-130",
	})
	ts := httptest.NewServer(handler)
	client := ts.Client()

	iters := 8
	if IsRaceDetectorEnabled() {
		iters = 3
	}
	durs := make([]time.Duration, 0, iters)
	maxBytes := 0
	for i := 0; i < iters; i++ {
		offset := (i * 3000) % (totalSpans - windowSize)
		t0 := time.Now()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/api/v1/sessions/cross-harness?opt_in=true&limit=%d&offset=%d", ts.URL, windowSize, offset), nil)
		if err != nil {
			ts.Close()
			return CrossHarnessScaleReport{}, err
		}
		resp, err := client.Do(req)
		if err != nil {
			ts.Close()
			return CrossHarnessScaleReport{}, err
		}
		var parsed server.CrossHarnessResponse
		decErr := json.NewDecoder(resp.Body).Decode(&parsed)
		resp.Body.Close()
		if decErr != nil || resp.StatusCode != http.StatusOK {
			ts.Close()
			return CrossHarnessScaleReport{}, fmt.Errorf("cross-harness 25k request failed: status=%d err=%v", resp.StatusCode, decErr)
		}
		if len(parsed.Sessions) != 1 || parsed.Sessions[0].SpanTotal != totalSpans || parsed.Sessions[0].Window.Returned != windowSize {
			ts.Close()
			return CrossHarnessScaleReport{}, fmt.Errorf("unexpected 25k slice response: %+v", parsed.Sessions)
		}
		rawBytes, _ := json.Marshal(parsed)
		if len(rawBytes) > maxBytes {
			maxBytes = len(rawBytes)
		}
		durs = append(durs, time.Since(t0))
	}
	ts.Close()
	time.Sleep(25 * time.Millisecond)
	afterMem := CaptureMemorySample(true)

	lat := SummarizeLatencies(durs)
	budgetMs := ceilings.MaxSceneP95Ms * 4
	if IsRaceDetectorEnabled() {
		budgetMs = ceilings.MaxSceneP95Ms * 6
	}
	gDelta := afterMem.Goroutines - beforeMem.Goroutines
	passed := lat.P95Ms <= budgetMs && maxBytes <= 512*1024 && gDelta <= ceilings.MaxGoroutineLeakCount

	return CrossHarnessScaleReport{
		SchemaVersion:  "darkmatter.cross_harness_scale.v1",
		TotalSpans:     totalSpans,
		WindowSize:     windowSize,
		Latency:        lat,
		MaxBodyBytes:   maxBytes,
		GoroutineDelta: gDelta,
		Passed:         passed,
	}, nil
}
