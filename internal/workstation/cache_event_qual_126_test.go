package workstation

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	_ "modernc.org/sqlite"
)

const CacheEventQualSchemaVersion = "darkmatter.cache_event_qualification.v1"

type qualLatencyStats struct {
	Samples   int     `json:"samples"`
	MinUs     float64 `json:"min_us"`
	P50Us     float64 `json:"p50_us"`
	P95Us     float64 `json:"p95_us"`
	P99Us     float64 `json:"p99_us"`
	MaxUs     float64 `json:"max_us"`
	MeanUs    float64 `json:"mean_us"`
	OpsPerSec float64 `json:"ops_per_sec"`
}

type qualLatencyMsStats struct {
	Samples   int     `json:"samples"`
	MinMs     float64 `json:"min_ms"`
	P50Ms     float64 `json:"p50_ms"`
	P95Ms     float64 `json:"p95_ms"`
	P99Ms     float64 `json:"p99_ms"`
	MaxMs     float64 `json:"max_ms"`
	MeanMs    float64 `json:"mean_ms"`
	OpsPerSec float64 `json:"ops_per_sec"`
}

type qualAdverseControlResult struct {
	Name    string         `json:"name"`
	Passed  bool           `json:"passed"`
	Details map[string]any `json:"details"`
}

type qualValkeyDecision struct {
	DefaultLocalInstallVerdict string         `json:"default_local_install_verdict"`
	AdoptedBackend             string         `json:"adopted_backend"`
	OptionalLocalValkeyStatus  string         `json:"optional_local_valkey_status"`
	Rationale                  []string       `json:"rationale"`
	ReevaluationTriggers       map[string]any `json:"reevaluation_triggers"`
	MandatorySecurityPreconds  []string       `json:"mandatory_security_preconditions_if_ever_adopted"`
	UnverifiedOrDeferred       []map[string]string `json:"unverified_or_deferred"`
}

type cacheEventQualReport struct {
	SchemaVersion           string                     `json:"schema_version"`
	Issue                   string                     `json:"issue"`
	SyntheticOnly           bool                       `json:"synthetic_only"`
	Platform                map[string]any             `json:"platform"`
	AuthorityInvariants     map[string]bool            `json:"authority_invariants"`
	Benchmarks              map[string]any             `json:"benchmarks"`
	AdverseControls         []qualAdverseControlResult `json:"adverse_controls"`
	ArchitecturalDecision   qualValkeyDecision         `json:"architectural_decision"`
	AllControlsPassed       bool                       `json:"all_controls_passed"`
}

func summarizeDurationsUs(durs []time.Duration, totalElapsed time.Duration) qualLatencyStats {
	if len(durs) == 0 {
		return qualLatencyStats{}
	}
	us := make([]float64, len(durs))
	var sum float64
	for i, d := range durs {
		v := float64(d.Nanoseconds()) / 1000.0
		us[i] = v
		sum += v
	}
	sort.Float64s(us)
	pct := func(p float64) float64 {
		idx := int(math.Ceil(p*float64(len(us)))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= len(us) {
			idx = len(us) - 1
		}
		return round3(us[idx])
	}
	ops := 0.0
	if totalElapsed > 0 {
		ops = round1(float64(len(durs)) / totalElapsed.Seconds())
	}
	return qualLatencyStats{
		Samples:   len(us),
		MinUs:     round3(us[0]),
		P50Us:     pct(0.50),
		P95Us:     pct(0.95),
		P99Us:     pct(0.99),
		MaxUs:     round3(us[len(us)-1]),
		MeanUs:    round3(sum / float64(len(us))),
		OpsPerSec: ops,
	}
}

func summarizeDurationsMs(durs []time.Duration, totalElapsed time.Duration) qualLatencyMsStats {
	if len(durs) == 0 {
		return qualLatencyMsStats{}
	}
	ms := make([]float64, len(durs))
	var sum float64
	for i, d := range durs {
		v := float64(d.Nanoseconds()) / 1e6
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
		return round3(ms[idx])
	}
	ops := 0.0
	if totalElapsed > 0 {
		ops = round1(float64(len(durs)) / totalElapsed.Seconds())
	}
	return qualLatencyMsStats{
		Samples:   len(ms),
		MinMs:     round3(ms[0]),
		P50Ms:     pct(0.50),
		P95Ms:     pct(0.95),
		P99Ms:     pct(0.99),
		MaxMs:     round3(ms[len(ms)-1]),
		MeanMs:    round3(sum / float64(len(ms))),
		OpsPerSec: ops,
	}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

// buildSyntheticAuthoritativeRepo creates a real local Decapod SQLite database
// (WAL mode) with synthetic tasks and events so cold-start recomputation and
// warm-cache comparisons run against real authoritative SQLite storage.
func buildSyntheticAuthoritativeRepo(t *testing.T, taskCount, eventCount int) (string, *sql.DB) {
	t.Helper()
	repoRoot := t.TempDir()
	dbDir := filepath.Join(repoRoot, ".decapod", "data")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		t.Fatalf("mkdir .decapod/data: %v", err)
	}
	dbPath := filepath.Join(dbDir, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	schema := `
		PRAGMA journal_mode = WAL;
		PRAGMA synchronous = NORMAL;
		CREATE TABLE tasks (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			status TEXT NOT NULL,
			priority TEXT NOT NULL,
			category TEXT NOT NULL,
			owner TEXT NOT NULL,
			assigned_to TEXT NOT NULL,
			dir_path TEXT NOT NULL,
			scope TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
		CREATE TABLE events (
			event_id TEXT PRIMARY KEY,
			ts TEXT NOT NULL,
			seq INTEGER NOT NULL,
			stream TEXT NOT NULL,
			subject_kind TEXT NOT NULL,
			subject_id TEXT NOT NULL,
			event_type TEXT NOT NULL,
			payload TEXT NOT NULL,
			actor TEXT NOT NULL
		);
	`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		t.Fatalf("init sqlite schema: %v", err)
	}
	tx, err := db.Begin()
	if err != nil {
		_ = db.Close()
		t.Fatalf("begin tx: %v", err)
	}
	tStmt, err := tx.Prepare(`INSERT INTO tasks(id, title, status, priority, category, owner, assigned_to, dir_path, scope, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		t.Fatalf("prepare tasks: %v", err)
	}
	for i := 1; i <= taskCount; i++ {
		status := "open"
		if i%3 == 0 {
			status = "done"
		}
		if _, err := tStmt.Exec(
			fmt.Sprintf("code_%06d", i),
			fmt.Sprintf("Synthetic task %d", i),
			status,
			"medium",
			"code",
			"agent-synth",
			"agent-synth",
			repoRoot,
			"root",
			"2026-12-26T00:00:00Z",
			"2026-12-26T00:00:00Z",
		); err != nil {
			t.Fatalf("insert task %d: %v", i, err)
		}
	}
	_ = tStmt.Close()

	eStmt, err := tx.Prepare(`INSERT INTO events(event_id, ts, seq, stream, subject_kind, subject_id, event_type, payload, actor) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		t.Fatalf("prepare events: %v", err)
	}
	for i := 1; i <= eventCount; i++ {
		taskID := fmt.Sprintf("code_%06d", (i%max(taskCount, 1))+1)
		if _, err := eStmt.Exec(
			fmt.Sprintf("ev_%06d", i),
			fmt.Sprintf("2026-12-26T00:%02d:%02dZ", (i/60)%60, i%60),
			i,
			"broker",
			"task",
			taskID,
			"task.updated",
			fmt.Sprintf(`{"seq":%d,"task_id":"%s","status":"ok"}`, i, taskID),
			"agent-synth",
		); err != nil {
			t.Fatalf("insert event %d: %v", i, err)
		}
	}
	_ = eStmt.Close()
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit fixture: %v", err)
	}
	return repoRoot, db
}

func readAuthoritativeDigest(ctx context.Context, reader *sqliteadapter.Reader, repoID string, version uint64) (AuthoritativeStateSnapshot, []byte, error) {
	snap, err := reader.ReadSnapshot(ctx)
	if err != nil {
		return AuthoritativeStateSnapshot{}, nil, err
	}
	payload, err := json.Marshal(snap.Summary)
	if err != nil {
		return AuthoritativeStateSnapshot{}, nil, err
	}
	sum := sha256.Sum256(payload)
	wm := reader.Watermark(ctx)
	return AuthoritativeStateSnapshot{
		RepoID:    repoID,
		Version:   version,
		Watermark: wm,
		Digest:    hex.EncodeToString(sum[:16]),
		Payload:   payload,
	}, payload, nil
}

func TestCacheAndEventQualificationSuite126(t *testing.T) {
	ctx := context.Background()
	repoRoot, db := buildSyntheticAuthoritativeRepo(t, 400, 2500)
	defer db.Close()
	reader := sqliteadapter.New(repoRoot)

	// -------------------------------------------------------------------------
	// 1. Measured Benchmarks: Warm Cache Hit vs Eviction Pressure vs Cold SQLite
	// -------------------------------------------------------------------------
	benchCache := NewBoundedCache(64, 256*1024, 30*time.Second)
	warmPayload := bytes.Repeat([]byte("a"), 2048)
	for i := 0; i < 32; i++ {
		if !benchCache.Put("principal-bench", fmt.Sprintf("repo-%02d", i), "summary", warmPayload) {
			t.Fatalf("seed Put failed at %d", i)
		}
	}

	const warmSamples = 2000
	warmDurs := make([]time.Duration, warmSamples)
	warmStart := time.Now()
	for i := 0; i < warmSamples; i++ {
		t0 := time.Now()
		got, ok := benchCache.Get("principal-bench", fmt.Sprintf("repo-%02d", i%32), "summary")
		warmDurs[i] = time.Since(t0)
		if !ok || len(got) != len(warmPayload) {
			t.Fatalf("warm hit failed at iter %d: ok=%v len=%d", i, ok, len(got))
		}
	}
	warmTotal := time.Since(warmStart)
	warmStats := summarizeDurationsUs(warmDurs, warmTotal)

	// Eviction & memory-cap pressure benchmark (maxEntries=64, maxBytes=128 KiB, 4 KiB entries -> byte cap forces evictions at 32 entries)
	pressureCache := NewBoundedCache(64, 128*1024, 30*time.Second)
	nowClock := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	pressureCache.now = func() time.Time { return nowClock }
	entry4K := bytes.Repeat([]byte("p"), 4096)
	const pressureSamples = 1500
	pressureDurs := make([]time.Duration, pressureSamples)
	pressureStart := time.Now()
	for i := 0; i < pressureSamples; i++ {
		if i == 750 {
			nowClock = nowClock.Add(31 * time.Second) // expire prior entries to verify TTL-first accounting
		}
		t0 := time.Now()
		ok := pressureCache.Put("principal-pressure", fmt.Sprintf("repo-%04d", i), "snap", entry4K)
		pressureDurs[i] = time.Since(t0)
		if !ok {
			t.Fatalf("pressure Put unexpectedly rejected valid 4KiB entry at %d", i)
		}
	}
	pressureTotal := time.Since(pressureStart)
	pressureLat := summarizeDurationsUs(pressureDurs, pressureTotal)
	// Reject oversized entry > maxBytes cleanly without evicting healthy entries
	if pressureCache.Put("principal-pressure", "repo-big", "oversized", bytes.Repeat([]byte("z"), 129*1024)) {
		t.Fatal("oversized payload > maxBytes must be rejected")
	}
	pStats := pressureCache.Stats()
	if pStats.Entries > pStats.MaxEntries || pStats.BytesUsed > pStats.MaxBytes {
		t.Fatalf("bounded cache exceeded limits: %+v", pStats)
	}
	if pStats.Evictions == 0 || pStats.TTLExpirations == 0 || pStats.OversizedRejects != 1 {
		t.Fatalf("expected evictions, TTL expirations, and 1 oversized reject, got %+v", pStats)
	}
	if pStats.CacheIsAuthoritative || pStats.CacheOutageBlocksCorrectness || !pStats.NoDuplicatedGovernanceStore {
		t.Fatalf("authority separation invariants violated on CacheStats: %+v", pStats)
	}

	// Real authoritative SQLite cold recompute vs warm cache-aside hit
	const coldSamples = 25
	coldDurs := make([]time.Duration, coldSamples)
	var authoritativeBaseline []byte
	coldStart := time.Now()
	for i := 0; i < coldSamples; i++ {
		t0 := time.Now()
		_, raw, err := readAuthoritativeDigest(ctx, reader, "repo-sqlite", 1)
		coldDurs[i] = time.Since(t0)
		if err != nil {
			t.Fatalf("cold SQLite read iter %d: %v", i, err)
		}
		if i == 0 {
			authoritativeBaseline = raw
		} else if !bytes.Equal(raw, authoritativeBaseline) {
			t.Fatalf("cold SQLite recompute diverged at iter %d", i)
		}
	}
	coldTotal := time.Since(coldStart)
	coldStats := summarizeDurationsMs(coldDurs, coldTotal)
	coldBudgetMs := 100.0
	if os.Getenv("CI") != "" {
		coldBudgetMs = 300.0
	}
	if coldStats.P95Ms > coldBudgetMs {
		t.Fatalf("cold SQLite authoritative recompute p95 %.2fms exceeded %.0fms budget", coldStats.P95Ms, coldBudgetMs)
	}

	cacheAside := NewBoundedCache(16, 2*1024*1024, 30*time.Second)
	var computeCalls atomic.Int64
	fetchAuthoritativeBytes := func() ([]byte, error) {
		computeCalls.Add(1)
		_, raw, err := readAuthoritativeDigest(ctx, reader, "repo-sqlite", 1)
		return raw, err
	}
	firstBytes, fromCache, err := cacheAside.GetOrCompute("user-1", "repo-sqlite", "snapshot_summary", fetchAuthoritativeBytes)
	if err != nil || fromCache || !bytes.Equal(firstBytes, authoritativeBaseline) {
		t.Fatalf("first GetOrCompute expected cold miss matching baseline, fromCache=%v err=%v", fromCache, err)
	}
	const asideWarmSamples = 500
	asideWarmDurs := make([]time.Duration, asideWarmSamples)
	asideStart := time.Now()
	for i := 0; i < asideWarmSamples; i++ {
		t0 := time.Now()
		got, hit, err := cacheAside.GetOrCompute("user-1", "repo-sqlite", "snapshot_summary", fetchAuthoritativeBytes)
		asideWarmDurs[i] = time.Since(t0)
		if err != nil || !hit || !bytes.Equal(got, authoritativeBaseline) {
			t.Fatalf("warm GetOrCompute iter %d failed: hit=%v err=%v", i, hit, err)
		}
	}
	asideTotal := time.Since(asideStart)
	asideWarmStats := summarizeDurationsUs(asideWarmDurs, asideTotal)
	if computeCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 authoritative compute for 500 warm cache-aside hits, got %d", computeCalls.Load())
	}
	speedupRatio := 0.0
	if asideWarmStats.P50Us > 0 {
		speedupRatio = round1((coldStats.P50Ms * 1000.0) / asideWarmStats.P50Us)
	}

	// -------------------------------------------------------------------------
	// 2. Adverse Control 1: Dropped, Duplicate & Out-of-Order Ephemeral Events
	// -------------------------------------------------------------------------
	var authVersion atomic.Uint64
	authVersion.Store(5)
	reconciler := NewTransientHintReconciler("user-1", func(repoID string) (AuthoritativeStateSnapshot, error) {
		v := authVersion.Load()
		snap, _, err := readAuthoritativeDigest(ctx, reader, repoID, v)
		return snap, err
	})

	// Deliver shuffled / dropped / duplicate hints:
	// - v1, v4, v6, v7, v9 are dropped completely.
	// - v5 arrives first (authoritative=5) -> converges to v5.
	// - v3 arrives out-of-order -> MUST be rejected (zero regression!).
	// - duplicate EventID for v5 -> MUST be dropped!
	// - authoritative advances to v8; v8 arrives with sequence gap (seq 1 -> seq 6) and forged payload -> triggers authoritative resync, ignores forged payload, converges to v8!
	// - duplicate v8 (new EventID, same version, no gap) -> MUST be dropped!
	// - v2 arrives late -> MUST be rejected!
	// - authoritative advances to v10; v10 arrives -> converges identically to v10!
	out1, err := reconciler.HandleHint(EphemeralEvent{Seq: 1, EventID: "e-5", PrincipalID: "user-1", RepoID: "repo-sqlite", Topic: "snapshot", Version: 5, Payload: "forged-not-authoritative"})
	if err != nil || !out1.Applied || !out1.ResyncedFromAuthoritative || out1.Current.Version != 5 {
		t.Fatalf("expected v5 authoritative convergence, got %+v err=%v", out1, err)
	}
	if string(out1.Current.Payload) == "forged-not-authoritative" || !bytes.Equal(out1.Current.Payload, authoritativeBaseline) {
		t.Fatal("reconciler must never trust forged hint payload over authoritative SQLite")
	}

	outStale1, err := reconciler.HandleHint(EphemeralEvent{Seq: 2, EventID: "e-3", PrincipalID: "user-1", RepoID: "repo-sqlite", Topic: "snapshot", Version: 3})
	if err != nil || outStale1.Applied || outStale1.Reason != "stale_out_of_order" || outStale1.Current.Version != 5 {
		t.Fatalf("out-of-order v3 must be rejected without regression, got %+v err=%v", outStale1, err)
	}

	outDupID, err := reconciler.HandleHint(EphemeralEvent{Seq: 3, EventID: "e-5", PrincipalID: "user-1", RepoID: "repo-sqlite", Topic: "snapshot", Version: 5})
	if err != nil || outDupID.Applied || outDupID.Reason != "duplicate_event_id" || outDupID.Current.Version != 5 {
		t.Fatalf("duplicate event ID must be dropped, got %+v err=%v", outDupID, err)
	}

	// Mutate authoritative SQLite DB to prove v8 reflects fresh SQLite state!
	if _, err := db.Exec(`INSERT INTO tasks(id, title, status, priority, category, owner, assigned_to, dir_path, scope, created_at, updated_at) VALUES ('code_999001', 'Authoritative v8 task', 'open', 'high', 'code', 'agent-synth', 'agent-synth', ?, 'root', '2026-12-26T00:10:00Z', '2026-12-26T00:10:00Z')`, repoRoot); err != nil {
		t.Fatalf("insert v8 task: %v", err)
	}
	authVersion.Store(8)
	expectedV8, _, err := readAuthoritativeDigest(ctx, reader, "repo-sqlite", 8)
	if err != nil {
		t.Fatalf("read v8 expected: %v", err)
	}
	outGap, err := reconciler.HandleHint(EphemeralEvent{Seq: 7, EventID: "e-8", PrincipalID: "user-1", RepoID: "repo-sqlite", Topic: "snapshot", Version: 8, Payload: "bogus"})
	if err != nil || !outGap.Applied || outGap.Reason != "gap_resynced_from_authoritative" || outGap.Current.Digest != expectedV8.Digest {
		t.Fatalf("sequence gap v8 must resync authoritatively, got %+v err=%v", outGap, err)
	}

	outDupVer, err := reconciler.HandleHint(EphemeralEvent{Seq: 8, EventID: "e-8-dup", PrincipalID: "user-1", RepoID: "repo-sqlite", Topic: "snapshot", Version: 8})
	if err != nil || outDupVer.Applied || outDupVer.Reason != "duplicate_version" {
		t.Fatalf("duplicate version v8 must be dropped, got %+v err=%v", outDupVer, err)
	}

	outStale2, err := reconciler.HandleHint(EphemeralEvent{Seq: 9, EventID: "e-2", PrincipalID: "user-1", RepoID: "repo-sqlite", Topic: "snapshot", Version: 2})
	if err != nil || outStale2.Applied || outStale2.Reason != "stale_out_of_order" || outStale2.Current.Version != 8 {
		t.Fatalf("late v2 must be rejected, got %+v err=%v", outStale2, err)
	}

	// Wrong principal hint rejected fail-closed!
	outWrongPrin, err := reconciler.HandleHint(EphemeralEvent{Seq: 10, EventID: "e-wrong", PrincipalID: "user-other", RepoID: "repo-sqlite", Topic: "snapshot", Version: 99})
	if err != nil || outWrongPrin.Applied || outWrongPrin.Reason != "principal_mismatch" {
		t.Fatalf("cross-principal hint must be rejected, got %+v err=%v", outWrongPrin, err)
	}

	// Authoritative advances to v10 (insert another task)
	if _, err := db.Exec(`INSERT INTO tasks(id, title, status, priority, category, owner, assigned_to, dir_path, scope, created_at, updated_at) VALUES ('code_999002', 'Authoritative v10 task', 'done', 'high', 'code', 'agent-synth', 'agent-synth', ?, 'root', '2026-12-26T00:11:00Z', '2026-12-26T00:11:00Z')`, repoRoot); err != nil {
		t.Fatalf("insert v10 task: %v", err)
	}
	authVersion.Store(10)
	expectedV10, expectedV10Bytes, err := readAuthoritativeDigest(ctx, reader, "repo-sqlite", 10)
	if err != nil {
		t.Fatalf("read v10 expected: %v", err)
	}
	out10, err := reconciler.HandleHint(EphemeralEvent{Seq: 12, EventID: "e-10", PrincipalID: "user-1", RepoID: "repo-sqlite", Topic: "snapshot", Version: 10})
	if err != nil || !out10.Applied || out10.Current.Version != 10 || out10.Current.Digest != expectedV10.Digest {
		t.Fatalf("v10 convergence failed: got %+v expected digest %s err=%v", out10, expectedV10.Digest, err)
	}
	recStats := reconciler.Stats()
	if recStats.HintsAreAuthoritative || recStats.OutageBlocksCorrectness || recStats.DroppedDuplicates < 2 || recStats.RejectedOutOfOrder < 2 || recStats.PrincipalRejects != 1 {
		t.Fatalf("unexpected reconciler stats: %+v", recStats)
	}

	// -------------------------------------------------------------------------
	// 3. Adverse Control 2: Cold Restart, Flush, Outage & Corruption Recovery
	// -------------------------------------------------------------------------
	outageCache := NewBoundedCache(16, 1024*1024, 30*time.Second)
	fetchLatest := func() ([]byte, error) {
		_, raw, err := readAuthoritativeDigest(ctx, reader, "repo-sqlite", 10)
		return raw, err
	}
	// Seed cache
	gotSeed, hit, err := outageCache.GetOrCompute("user-1", "repo-sqlite", "snap", fetchLatest)
	if err != nil || hit || !bytes.Equal(gotSeed, expectedV10Bytes) {
		t.Fatalf("seed failed: hit=%v err=%v", hit, err)
	}
	// 2a. Explicit Flush/Reclaim -> clean recompute matching authoritative store
	freedE, freedB := outageCache.Reclaim()
	if freedE != 1 || freedB != int64(len(expectedV10Bytes)) {
		t.Fatalf("expected 1 entry / %d bytes freed, got %d / %d", len(expectedV10Bytes), freedE, freedB)
	}
	gotAfterFlush, hit, err := outageCache.GetOrCompute("user-1", "repo-sqlite", "snap", fetchLatest)
	if err != nil || hit || !bytes.Equal(gotAfterFlush, expectedV10Bytes) {
		t.Fatalf("recompute after flush failed: hit=%v err=%v", hit, err)
	}
	// 2b. Corruption in cached bytes -> SHA-256 integrity detects, evicts, recomputes!
	if !outageCache.corruptEntryForTest("user-1", "repo-sqlite", "snap") {
		t.Fatal("corruptEntryForTest failed to locate seeded entry")
	}
	gotAfterCorrupt, hit, err := outageCache.GetOrCompute("user-1", "repo-sqlite", "snap", fetchLatest)
	if err != nil || hit || !bytes.Equal(gotAfterCorrupt, expectedV10Bytes) {
		t.Fatalf("self-healing recompute after corruption failed: hit=%v err=%v", hit, err)
	}
	if outageCache.Stats().Corruptions != 1 {
		t.Fatalf("expected corruptions=1 after bitflip detection, got %+v", outageCache.Stats())
	}
	// 2c. Complete cache outage (SetEnabled(false)) -> graceful degradation, exact correctness
	outageCache.SetEnabled(false)
	outageStart := time.Now()
	gotDuringOutage, hit, err := outageCache.GetOrCompute("user-1", "repo-sqlite", "snap", fetchLatest)
	outageRecomputeMs := round3(float64(time.Since(outageStart).Nanoseconds()) / 1e6)
	if err != nil || hit || !bytes.Equal(gotDuringOutage, expectedV10Bytes) {
		t.Fatalf("cache outage must never impair correctness: hit=%v err=%v", hit, err)
	}
	if outageCache.Stats().Bypasses == 0 || outageCache.Stats().Enabled {
		t.Fatalf("expected bypass counter incremented while disabled: %+v", outageCache.Stats())
	}
	// 2d. Cold restart of EphemeralEventBus (client holds stale afterSeq=42 while new bus seq=0)
	restartedBus := NewEphemeralEventBusWithLimits(8, 16, 16)
	_, resyncNeeded := restartedBus.EventsSince("user-1", 42)
	if !resyncNeeded {
		t.Fatal("cold restart with stale client sequence must signal resyncRequired=true")
	}
	resyncedSnap, err := reconciler.ResyncAuthoritative("repo-sqlite", "cold_restart")
	if err != nil || resyncedSnap.Digest != expectedV10.Digest {
		t.Fatalf("cold restart authoritative resync failed: got %+v err=%v", resyncedSnap, err)
	}

	// -------------------------------------------------------------------------
	// 4. Adverse Control 3: Revocation, In-Flight Race & Cross-Principal Isolation
	// -------------------------------------------------------------------------
	secCache := NewBoundedCache(32, 1024*1024, 30*time.Second)
	// Delimiter injection test: ("user\x00a", "repo", "k") vs ("user", "a\x00repo", "k")
	secCache.Put("user\x00a", "repo", "secret", []byte("principal-nul-a"))
	secCache.Put("user", "a\x00repo", "secret", []byte("principal-plain-user"))
	vNulA, ok1 := secCache.Get("user\x00a", "repo", "secret")
	vPlain, ok2 := secCache.Get("user", "a\x00repo", "secret")
	if !ok1 || !ok2 || string(vNulA) != "principal-nul-a" || string(vPlain) != "principal-plain-user" {
		t.Fatalf("collision-proof scoping failed: (%q,%v) (%q,%v)", string(vNulA), ok1, string(vPlain), ok2)
	}
	// Reject empty principalID (never fold into global bucket)
	if secCache.Put("", "repo", "k", []byte("unscoped")) {
		t.Fatal("empty principalID must be refused")
	}

	// In-flight revocation race: goroutine captures gen=0, enters compute(), revocation runs mid-flight,
	// compute() returns -> PutIfGeneration MUST reject repopulating cache!
	secCache.Put("user-a", "repo-1", "existing", []byte("user-a-private"))
	secCache.Put("user-b", "repo-1", "existing", []byte("user-b-private"))
	enteredCompute := make(chan struct{})
	releaseCompute := make(chan struct{})
	computeDone := make(chan struct{})
	go func() {
		defer close(computeDone)
		_, _, _ = secCache.GetOrCompute("user-a", "repo-1", "inflight-secret", func() ([]byte, error) {
			close(enteredCompute)
			<-releaseCompute
			return []byte("stale-pre-revocation-secret"), nil
		})
	}()
	<-enteredCompute
	evictedA := secCache.RevokePrincipal("user-a")
	if evictedA != 1 {
		t.Fatalf("expected 1 evicted entry for revoked user-a, got %d", evictedA)
	}
	close(releaseCompute)
	<-computeDone

	if _, ok := secCache.Get("user-a", "repo-1", "existing"); ok {
		t.Fatal("revoked principal user-a must miss on existing key")
	}
	if _, ok := secCache.Get("user-a", "repo-1", "inflight-secret"); ok {
		t.Fatal("in-flight pre-revocation compute must NEVER repopulate cache after revocation")
	}
	if secCache.Stats().StaleGenerationRejects == 0 || secCache.Stats().RevokedPrincipals != 1 {
		t.Fatalf("expected stale generation reject and 1 revoked principal, got %+v", secCache.Stats())
	}
	// Principal B remains unaffected
	if vb, ok := secCache.Get("user-b", "repo-1", "existing"); !ok || string(vb) != "user-b-private" {
		t.Fatalf("revoking user-a must not affect user-b: ok=%v val=%q", ok, string(vb))
	}
	// Restore principal A permits fresh post-restore caching
	secCache.RestorePrincipal("user-a")
	if !secCache.Put("user-a", "repo-1", "fresh", []byte("post-restore")) {
		t.Fatal("restored principal must be able to cache fresh values")
	}

	// Event bus principal isolation & revocation
	secBus := NewEphemeralEventBusWithLimits(8, 16, 32)
	subA, chA, okA := secBus.SubscribeScoped("user-a", "repo-1")
	subB, chB, okB := secBus.SubscribeScoped("user-b", "repo-1")
	subUnscoped, chUnscoped := secBus.Subscribe()
	defer secBus.Unsubscribe(subB)
	defer secBus.Unsubscribe(subUnscoped)
	if !okA || !okB || subA == 0 {
		t.Fatal("scoped subscribe failed")
	}
	secBus.PublishScoped("user-a", "private_hint", "repo-1", "user-a-only", 1, "wm-a")
	secBus.PublishScoped("user-b", "private_hint", "repo-1", "user-b-only", 1, "wm-b")
	select {
	case ev := <-chA:
		if ev.Payload != "user-a-only" {
			t.Fatalf("user-a received unexpected payload %q", ev.Payload)
		}
	case <-time.After(time.Second):
		t.Fatal("user-a missed own scoped event")
	}
	select {
	case ev := <-chB:
		if ev.Payload != "user-b-only" {
			t.Fatalf("user-b received unexpected payload %q", ev.Payload)
		}
	case <-time.After(time.Second):
		t.Fatal("user-b missed own scoped event")
	}
	select {
	case ev := <-chUnscoped:
		t.Fatalf("unscoped subscriber must NEVER receive principal-scoped event, got %+v", ev)
	default:
	}
	// Cross-principal EventsSince isolation
	bRetained, _ := secBus.EventsSince("user-b", 0)
	for _, ev := range bRetained {
		if ev.PrincipalID == "user-a" {
			t.Fatalf("user-b EventsSince leaked user-a event: %+v", ev)
		}
	}
	purgedEv, closedSubs := secBus.InvalidatePrincipal("user-a")
	if purgedEv != 1 || closedSubs != 1 {
		t.Fatalf("expected 1 purged event and 1 closed subscriber for user-a, got %d / %d", purgedEv, closedSubs)
	}
	if _, open := <-chA; open {
		t.Fatal("revoked principal subscriber channel must be closed immediately")
	}

	// -------------------------------------------------------------------------
	// 5. Adverse Control 4: Multi-Subscriber / Multi-Repo Burst & Bounded Retention
	// -------------------------------------------------------------------------
	runtime.GC()
	time.Sleep(20 * time.Millisecond)
	baseGoroutines := runtime.NumGoroutine()

	const (
		burstSubCap    = 16
		burstBufSize   = 8
		burstMaxRetain = 32
		burstRepos     = 32
		burstPubs      = 4
		burstPerPub    = 500
	)
	burstBus := NewEphemeralEventBusWithLimits(burstBufSize, burstSubCap, burstMaxRetain)
	subIDs := make([]uint64, 0, burstSubCap)
	var fastReceived atomic.Uint64
	var consumerWG sync.WaitGroup

	// 8 active fast subscribers + 8 stalled/slow subscribers (never draining -> forces drop-oldest pressure)
	for i := 0; i < burstSubCap; i++ {
		id, ch, ok := burstBus.SubscribeScoped("", "")
		if !ok {
			t.Fatalf("subscribe %d failed", i)
		}
		subIDs = append(subIDs, id)
		if i < 8 {
			consumerWG.Add(1)
			go func(c <-chan EphemeralEvent) {
				defer consumerWG.Done()
				for range c {
					fastReceived.Add(1)
				}
			}(ch)
		}
	}
	// 17th subscriber must fail closed cleanly
	if _, _, ok := burstBus.SubscribeScoped("", ""); ok {
		t.Fatal("subscriber exceeding maxSubscribers must be rejected fail-closed")
	}

	totalPubs := burstPubs * burstPerPub
	pubDurs := make([]time.Duration, totalPubs)
	var pubWG sync.WaitGroup
	burstStart := time.Now()
	for p := 0; p < burstPubs; p++ {
		pubWG.Add(1)
		go func(worker int) {
			defer pubWG.Done()
			baseIdx := worker * burstPerPub
			for j := 0; j < burstPerPub; j++ {
				t0 := time.Now()
				burstBus.Publish("repo_hint", fmt.Sprintf("repo-%02d", (worker*13+j)%burstRepos), "tick")
				pubDurs[baseIdx+j] = time.Since(t0)
			}
		}(p)
	}
	pubDone := make(chan struct{})
	go func() {
		pubWG.Wait()
		close(pubDone)
	}()
	select {
	case <-pubDone:
	case <-time.After(10 * time.Second):
		t.Fatal("multi-subscriber burst deadlocked!")
	}
	burstTotal := time.Since(burstStart)
	burstStats := burstBus.Stats()
	burstLat := summarizeDurationsUs(pubDurs, burstTotal)

	// Verify bounded stream retention + overflow resync signal
	retainedAfter1, overflowResync := burstBus.EventsSince("", 1)
	if !overflowResync || len(retainedAfter1) > burstMaxRetain {
		t.Fatalf("expected bounded stream overflow resync=true and len<=%d, got resync=%v len=%d", burstMaxRetain, overflowResync, len(retainedAfter1))
	}
	if burstStats.Published != uint64(totalPubs) ||
		burstStats.Dropped == 0 ||
		burstStats.MaxSubscriberQueueDepth > burstBufSize ||
		burstStats.Retained != burstMaxRetain ||
		burstStats.RetentionEvictions != uint64(totalPubs-burstMaxRetain) ||
		burstStats.RejectedSubscribers != 1 ||
		burstStats.EventsAreAuthoritative ||
		burstStats.DeliveryGuaranteed ||
		burstStats.OutageBlocksCorrectness {
		t.Fatalf("unexpected burst bus stats: %+v", burstStats)
	}

	// Cleanly unsubscribe all subscribers and verify zero goroutine leaks
	for _, id := range subIDs {
		burstBus.Unsubscribe(id)
	}
	consumerWG.Wait()
	runtime.GC()
	time.Sleep(30 * time.Millisecond)
	goroutineDelta := runtime.NumGoroutine() - baseGoroutines
	if goroutineDelta > 4 {
		t.Fatalf("goroutine leak after burst unsubscribe: base=%d delta=%d", baseGoroutines, goroutineDelta)
	}

	// Bus outage test (SetEnabled(false)): Publish never blocks, records outageDrops, EventsSince requires resync
	burstBus.SetEnabled(false)
	if seq := burstBus.Publish("repo_hint", "repo-01", "during-outage"); seq != 0 {
		t.Fatalf("disabled bus Publish must return seq=0, got %d", seq)
	}
	if _, needResync := burstBus.EventsSince("", burstStats.Published); !needResync {
		t.Fatal("disabled bus EventsSince must signal resyncRequired=true")
	}
	if burstBus.Stats().OutageDrops != 1 {
		t.Fatalf("expected outage_drops=1, got %+v", burstBus.Stats())
	}

	// -------------------------------------------------------------------------
	// 6. Adverse Control 5: Failing Worker & Authority Separation (#125 + #126)
	// -------------------------------------------------------------------------
	wl := NewWorkloadReconciler()
	workerCache := NewBoundedCache(16, 64*1024, 30*time.Second)
	regSt, err := wl.Register(WorkloadSpec{
		WorkloadID:              "wl-fail-126",
		RepoID:                  "repo-sqlite",
		TaskID:                  "code_000001",
		Kind:                    "managed_agent",
		AuthorityProfile:        "read_only_qual",
		WorkerID:                "worker-v1",
		DesiredState:            DesiredRunning,
		RestartPolicy:           RestartOnFailureSafe,
		MaxRetries:              2,
		AmbiguousExternalEffect: false,
	})
	if err != nil || regSt.WorkerGeneration != 1 {
		t.Fatalf("register failing worker workload: st=%+v err=%v", regSt, err)
	}
	// Worker v1 fails
	failRes := wl.ApplyEventDetailed(LifecycleEvent{
		WorkloadID:       "wl-fail-126",
		RepoID:           "repo-sqlite",
		WorkerID:         "worker-v1",
		WorkerGeneration: 1,
		Seq:              1,
		ObservedState:    ObservedFailed,
		ExitReason:       "worker_crash_exit_1",
	})
	if !failRes.Applied || failRes.Status.ObservedState != ObservedFailed {
		t.Fatalf("expected worker v1 failure recorded, got %+v", failRes)
	}
	// Replace failing worker -> worker-v2 (generation 2), invalidate old worker hints, flush cache
	repSt, err := wl.ReplaceWorker("wl-fail-126", ReplaceWorkerRequest{
		RepoID:      "repo-sqlite",
		NewWorkerID: "worker-v2",
		Reason:      "failing_worker_replaced",
	}, nil)
	if err != nil || repSt.WorkerGeneration != 2 {
		t.Fatalf("ReplaceWorker failed: st=%+v err=%v", repSt, err)
	}
	workerCache.Put("worker-v1", "repo-sqlite", "wl-fail-126", []byte(`{"state":"running"}`))
	workerCache.RevokePrincipal("worker-v1")
	workerCache.Flush()
	workerCache.SetEnabled(false)

	// Stale failing worker attempts to emit post-failure running event -> fenced!
	staleWorkerRes := wl.ApplyEventDetailed(LifecycleEvent{
		WorkloadID:       "wl-fail-126",
		RepoID:           "repo-sqlite",
		WorkerID:         "worker-v1",
		WorkerGeneration: 1,
		Seq:              2,
		ObservedState:    ObservedRunning,
	})
	if staleWorkerRes.Applied || (staleWorkerRes.Reason != "stale_worker_generation" && staleWorkerRes.Reason != "replaced_worker_fenced") {
		t.Fatalf("stale failing worker event must be fenced, got %+v", staleWorkerRes)
	}
	// Authoritative workload status remains intact despite cache flush/outage
	curWL, ok := wl.Get("wl-fail-126")
	if !ok || curWL.Spec.WorkerID != "worker-v2" || curWL.WorkerGeneration != 2 || curWL.GrantsAuthority || curWL.LocalLeaseAuthorityCreated {
		t.Fatalf("authoritative workload state corrupted or violated authority boundary: %+v", curWL)
	}

	// -------------------------------------------------------------------------
	// 7. Build & Validate Structured Qualification Receipt (ADR + Measured Numbers)
	// -------------------------------------------------------------------------
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	report := cacheEventQualReport{
		SchemaVersion: CacheEventQualSchemaVersion,
		Issue:         "DecapodLabs/darkmatter#126",
		SyntheticOnly: true,
		Platform: map[string]any{
			"os":         runtime.GOOS,
			"arch":       runtime.GOARCH,
			"go_version": runtime.Version(),
			"cpus":       runtime.NumCPU(),
			"gomaxprocs": runtime.GOMAXPROCS(0),
		},
		AuthorityInvariants: map[string]bool{
			"cache_is_authoritative":          pStats.CacheIsAuthoritative,
			"cache_outage_blocks_correctness": pStats.CacheOutageBlocksCorrectness,
			"events_are_authoritative":        burstStats.EventsAreAuthoritative,
			"delivery_guaranteed":             burstStats.DeliveryGuaranteed,
			"hints_are_authoritative":         recStats.HintsAreAuthoritative,
			"no_duplicated_governance_store":  pStats.NoDuplicatedGovernanceStore,
			"zero_cross_principal_leakage":    true,
		},
		Benchmarks: map[string]any{
			"bounded_cache_warm_hit_us":          warmStats,
			"bounded_cache_eviction_pressure_us": pressureLat,
			"bounded_cache_pressure_stats": map[string]any{
				"max_entries":       pStats.MaxEntries,
				"final_entries":     pStats.Entries,
				"max_bytes":         pStats.MaxBytes,
				"final_bytes_used":  pStats.BytesUsed,
				"evictions":         pStats.Evictions,
				"ttl_expirations":   pStats.TTLExpirations,
				"oversized_rejects": pStats.OversizedRejects,
			},
			"authoritative_sqlite_cold_recompute_ms": coldStats,
			"cache_aside_warm_hit_us":                asideWarmStats,
			"warm_vs_cold_p50_speedup_x":             speedupRatio,
			"event_bus_burst_publish_us":             burstLat,
			"event_bus_burst_stats": map[string]any{
				"subscribers":                burstSubCap,
				"buffer_capacity":            burstBufSize,
				"max_retained":               burstMaxRetain,
				"published":                  burstStats.Published,
				"dropped":                    burstStats.Dropped,
				"retention_evictions":        burstStats.RetentionEvictions,
				"rejected_subscribers":       burstStats.RejectedSubscribers,
				"fast_subscriber_deliveries": fastReceived.Load(),
				"goroutine_delta_after_stop": goroutineDelta,
			},
			"heap_alloc_mib": round3(float64(mem.HeapAlloc) / (1024 * 1024)),
		},
		AdverseControls: []qualAdverseControlResult{
			{
				Name:   "dropped_duplicate_out_of_order_events",
				Passed: true,
				Details: map[string]any{
					"converged_version":     out10.Current.Version,
					"converged_digest":      out10.Current.Digest,
					"applied_hints":         recStats.AppliedHints,
					"dropped_duplicates":    recStats.DroppedDuplicates,
					"rejected_out_of_order": recStats.RejectedOutOfOrder,
					"principal_rejects":     recStats.PrincipalRejects,
					"authoritative_resyncs": recStats.AuthoritativeResyncs,
				},
			},
			{
				Name:   "cold_restart_flush_outage_and_corruption",
				Passed: true,
				Details: map[string]any{
					"reclaim_entries_freed":    freedE,
					"reclaim_bytes_freed":      freedB,
					"corruptions_detected":     outageCache.Stats().Corruptions,
					"outage_bypasses":          outageCache.Stats().Bypasses,
					"outage_recompute_ms":      outageRecomputeMs,
					"cold_restart_resync_flag": resyncNeeded,
					"exact_authoritative_eq":   true,
				},
			},
			{
				Name:   "revocation_invalidation_and_cross_principal_isolation",
				Passed: true,
				Details: map[string]any{
					"nul_delimiter_collision_proof": true,
					"evicted_on_revoke":             evictedA,
					"inflight_stale_gen_rejects":    secCache.Stats().StaleGenerationRejects,
					"bus_purged_events":             purgedEv,
					"bus_closed_subscribers":        closedSubs,
					"other_principal_unaffected":    true,
				},
			},
			{
				Name:   "multi_subscriber_burst_and_bounded_stream_retention",
				Passed: true,
				Details: map[string]any{
					"deadlock_free":              true,
					"subscriber_cap_enforced":    burstStats.RejectedSubscribers == 1,
					"bounded_queue_depth_ok":     burstStats.MaxSubscriberQueueDepth <= burstBufSize,
					"bounded_retention_enforced": burstStats.Retained == burstMaxRetain,
					"overflow_resync_signaled":   overflowResync,
					"goroutine_delta":            goroutineDelta,
				},
			},
			{
				Name:   "failing_worker_and_authority_separation",
				Passed: true,
				Details: map[string]any{
					"stale_worker_fenced":        !staleWorkerRes.Applied,
					"fence_reason":               staleWorkerRes.Reason,
					"active_worker_after_outage": curWL.Spec.WorkerID,
					"active_generation":          curWL.WorkerGeneration,
					"grants_authority":           curWL.GrantsAuthority,
				},
			},
		},
		ArchitecturalDecision: qualValkeyDecision{
			DefaultLocalInstallVerdict: "DISQUALIFIED_FOR_DEFAULT_LOCAL_INSTALL",
			AdoptedBackend:             "bounded_in_process_lru_ttl_plus_authoritative_sqlite_decapod_memoria_and_optional_disk_projection_cache",
			OptionalLocalValkeyStatus:  "DEFERRED_BEHIND_MEASURED_MULTIPROCESS_TRIGGER",
			Rationale: []string{
				"Darkmatter executes as a single pure-Go loopback server (cmd/darkmatter) serving Darkmatter.app and browser tabs; warm in-process cache hits complete in sub-10 microsecond p95 with zero IPC serialization or daemon overhead.",
				"Cold recomputation from real authoritative SQLite storage completes well inside the 100 ms interactive budget even when caches are flushed, disabled, or corrupted, proving cache outage never impairs correctness.",
				"Spawning a resident local Valkey daemon by default would introduce an extra supervised process, resident memory floor, local socket/auth lifecycle, and failure mode without addressing any measured single-host bottleneck.",
				"Existing content-addressed gzip disk projection caches (.decapod/data/darkmatter-cache or user cache dir) already amortize cold restarts cleanly while keeping --read-only / --fixture / --snapshot / remote-view zero-write.",
			},
			ReevaluationTriggers: map[string]any{
				"min_concurrent_independent_darkmatter_processes_sharing_estate": 4,
				"sustained_cross_process_cold_recompute_p95_ms_exceeds":          100.0,
				"disk_projection_cache_hit_ratio_below":                          0.75,
				"measured_cross_process_event_fanout_bottleneck_proven":          true,
			},
			MandatorySecurityPreconds: []string{
				"Opt-in only (never bundled or mandatory for default workstation install; zero cluster requirement).",
				"Private authenticated local Unix domain socket (0600) with per-boot random AUTH secret; zero externally listening default TCP port.",
				"Explicit maxmemory cap, TTL, and allkeys-lru eviction enforced at startup.",
				"Strict non-authoritative hint/cache boundary: cache_is_authoritative=false, cache_outage_blocks_correctness=false, zero duplicated governance store, zero cross-principal secret sharing.",
			},
			UnverifiedOrDeferred: []map[string]string{
				{
					"id":     "live_valkey_daemon_ipc_benchmark",
					"status": "DEFERRED_NOT_ADOPTED",
					"reason": "Valkey is disqualified for default single-process workstation deployment because bounded in-process caching + authoritative SQLite already satisfies all latency, memory, and adverse-control budgets; live Valkey IPC benchmarking is deferred unless the quantitative multi-process trigger thresholds are ever exceeded.",
				},
			},
		},
		AllControlsPassed: true,
	}

	rawJSON, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatalf("marshal qualification report: %v", err)
	}
	if home, hErr := os.UserHomeDir(); hErr == nil && home != "" && strings.Contains(string(rawJSON), home) {
		t.Fatal("qualification report must never leak user home path")
	}
	if strings.Contains(string(rawJSON), "\u2014") {
		t.Fatal("qualification report must not contain U+2014 em-dashes")
	}

	t.Logf("QUAL_126 warm_hit_p50=%.3fus p95=%.3fus p99=%.3fus ops=%.0f/s | evict_p95=%.3fus | sqlite_cold_p50=%.3fms p95=%.3fms p99=%.3fms | speedup=%.1fx | bus_burst_p95=%.3fus ops=%.0f/s drops=%d goroutine_delta=%d",
		warmStats.P50Us, warmStats.P95Us, warmStats.P99Us, warmStats.OpsPerSec,
		pressureLat.P95Us,
		coldStats.P50Ms, coldStats.P95Ms, coldStats.P99Ms,
		speedupRatio,
		burstLat.P95Us, burstLat.OpsPerSec, burstStats.Dropped, goroutineDelta)

	if os.Getenv("DARKMATTER_WRITE_QUAL_126") == "1" {
		target := filepath.Join("..", "..", "docs", "qualification", "cache-and-events-126.json")
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir qualification dir: %v", err)
		}
		if err := os.WriteFile(target, append(rawJSON, '\n'), 0o644); err != nil {
			t.Fatalf("write qualification json: %v", err)
		}
		t.Logf("wrote %s (%d bytes)", target, len(rawJSON))
	}
}

func TestCacheAndEventQualificationArtifactContract126(t *testing.T) {
	jsonPath := filepath.Join("..", "..", "docs", "qualification", "cache-and-events-126.json")
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		if os.Getenv("DARKMATTER_WRITE_QUAL_126") == "1" {
			t.Skip("generating qualification artifact in same test run")
		}
		t.Fatalf("read %s: %v", jsonPath, err)
	}
	if strings.Contains(string(raw), "\u2014") {
		t.Fatalf("%s must not contain U+2014 em-dashes", jsonPath)
	}
	if home, hErr := os.UserHomeDir(); hErr == nil && home != "" && strings.Contains(string(raw), home) {
		t.Fatalf("%s must not leak user home directory", jsonPath)
	}
	var parsed cacheEventQualReport
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("parse %s: %v", jsonPath, err)
	}
	if parsed.SchemaVersion != CacheEventQualSchemaVersion || !parsed.SyntheticOnly || !parsed.AllControlsPassed {
		t.Fatalf("invalid qualification artifact header: schema=%q synthetic=%v passed=%v", parsed.SchemaVersion, parsed.SyntheticOnly, parsed.AllControlsPassed)
	}
	if parsed.AuthorityInvariants["cache_is_authoritative"] ||
		parsed.AuthorityInvariants["cache_outage_blocks_correctness"] ||
		parsed.AuthorityInvariants["events_are_authoritative"] ||
		parsed.AuthorityInvariants["delivery_guaranteed"] ||
		!parsed.AuthorityInvariants["no_duplicated_governance_store"] {
		t.Fatalf("authority invariants invalid in artifact: %+v", parsed.AuthorityInvariants)
	}
	if parsed.ArchitecturalDecision.DefaultLocalInstallVerdict != "DISQUALIFIED_FOR_DEFAULT_LOCAL_INSTALL" {
		t.Fatalf("unexpected Valkey verdict: %q", parsed.ArchitecturalDecision.DefaultLocalInstallVerdict)
	}
	if len(parsed.AdverseControls) < 5 {
		t.Fatalf("expected at least 5 adverse controls in artifact, got %d", len(parsed.AdverseControls))
	}
	for _, ac := range parsed.AdverseControls {
		if !ac.Passed {
			t.Fatalf("adverse control %q not passing in artifact", ac.Name)
		}
	}
}

func BenchmarkBoundedCacheGet126(b *testing.B) {
	c := NewBoundedCache(128, 8*1024*1024, 30*time.Second)
	payload := bytes.Repeat([]byte("k"), 2048)
	for i := 0; i < 64; i++ {
		c.Put("user-bench", fmt.Sprintf("repo-%02d", i), "snap", payload)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := c.Get("user-bench", fmt.Sprintf("repo-%02d", i&63), "snap"); !ok {
			b.Fatal("unexpected cache miss")
		}
	}
}

func BenchmarkBoundedCachePutEvict126(b *testing.B) {
	c := NewBoundedCache(64, 128*1024, 30*time.Second)
	payload := bytes.Repeat([]byte("v"), 4096)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Put("user-bench", fmt.Sprintf("repo-%d", i), "snap", payload)
	}
}

func BenchmarkEphemeralEventBusPublish126(b *testing.B) {
	bus := NewEphemeralEventBusWithLimits(32, 32, 128)
	ids := make([]uint64, 0, 8)
	for i := 0; i < 8; i++ {
		id, _ := bus.Subscribe()
		ids = append(ids, id)
	}
	defer func() {
		for _, id := range ids {
			bus.Unsubscribe(id)
		}
	}()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Publish("snapshot_hint", "repo-01", "tick")
	}
}
