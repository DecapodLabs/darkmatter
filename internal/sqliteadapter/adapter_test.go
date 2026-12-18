package sqliteadapter

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"modernc.org/sqlite"
)

func TestObserveExplicitLocalRepositorySetup(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	assertState := func(path string, expected snapshot.LocalSourceState) {
		t.Helper()
		got, err := New(path).ReadSnapshot(ctx)
		if err != nil || got.Source.LocalState != expected {
			t.Fatalf("local setup state = %q, want %q (%v)", got.Source.LocalState, expected, err)
		}
		if expected != snapshot.LocalSourceReady && (got.Source.Freshness != "disconnected" || len(got.Tasks) != 0) {
			t.Fatalf("unavailable checkout exposed activity: %+v", got.Source)
		}
	}
	assertState(filepath.Join(root, "missing"), snapshot.LocalSourceMissing)
	file := filepath.Join(root, "ordinary-file")
	if err := os.WriteFile(file, []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	assertState(file, snapshot.LocalSourceNotDirectory)
	assertState(root, snapshot.LocalSourceNotGit)
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	assertState(root, snapshot.LocalSourceWithoutStore)
	if _, err := os.Stat(filepath.Join(root, ".decapod")); !os.IsNotExist(err) {
		t.Fatalf("read-only discovery created a local store: %v", err)
	}
	stateDir := filepath.Join(root, ".decapod")
	dataDir := filepath.Join(stateDir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "config.toml"), []byte("backend = \"cloud\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	assertState(root, snapshot.LocalSourceConfigured)
	if HasExistingIntentStore(ctx, root) {
		t.Fatal("configuration without a local store satisfied the local runtime prerequisite")
	}
	dbPath := filepath.Join(dataDir, "decapod.db")
	if err := os.Mkdir(dbPath, 0o755); err != nil {
		t.Fatal(err)
	}
	assertState(root, snapshot.LocalSourceStoreUnreadable)
	if err := os.Remove(dbPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "config.toml"), []byte("backend = \"local\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT);
		INSERT INTO tasks VALUES ('task_1', 'Existing governed work')`)
	_ = db.Close()
	if err != nil {
		t.Fatal(err)
	}
	assertState(root, snapshot.LocalSourceReady)
	if !HasExistingIntentStore(ctx, root) {
		t.Fatal("the existing local task store did not satisfy the runtime prerequisite")
	}
}

func TestCheckoutObservationScopesSQLiteStoreAndSidecars(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	reader := New(root)
	if err := os.MkdirAll(filepath.Dir(reader.DBPath), 0o755); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	localDB := filepath.Join(root, "local.db")
	externalDB := filepath.Join(outside, "external.db")
	for _, path := range []string{localDB, externalDB} {
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT);
			INSERT INTO tasks VALUES ('task_1', 'A recorded task')`)
		closeErr := db.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("create store: %v, close: %v", err, closeErr)
		}
	}
	assertDisconnected := func() {
		t.Helper()
		snap, _ := reader.ReadSnapshot(ctx)
		if snap.Source.LocalState != snapshot.LocalSourceStoreUnreadable || len(snap.Tasks) != 0 {
			t.Fatalf("scoped snapshot = %+v, tasks = %d", snap.Source, len(snap.Tasks))
		}
		summary := reader.ReadQuickSummary(ctx, "", "")
		if summary.Freshness != "disconnected" || reader.Watermark(ctx) != "disconnected" || HasExistingIntentStore(ctx, root) {
			t.Fatalf("unavailable store provided local readiness: %+v", summary)
		}
	}
	if err := os.Symlink(externalDB, reader.DBPath); err != nil {
		t.Fatal(err)
	}
	assertDisconnected()
	if err := os.Remove(reader.DBPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(localDB, reader.DBPath); err != nil {
		t.Fatal(err)
	}
	snap, err := reader.ReadSnapshot(ctx)
	if err != nil || snap.Source.LocalState != snapshot.LocalSourceReady || !HasExistingIntentStore(ctx, root) {
		t.Fatalf("in-checkout alias unavailable: %+v, %v", snap.Source, err)
	}
	if err := os.Symlink(externalDB, localDB+"-wal"); err != nil {
		t.Fatal(err)
	}
	assertDisconnected()
}

func TestRepositoryNameOnlyReadsBoundedCheckoutConfig(t *testing.T) {
	root := t.TempDir()
	gitDir := filepath.Join(root, ".git")
	if err := os.Mkdir(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(gitDir, "config")
	outside := filepath.Join(t.TempDir(), "config")
	content := []byte("[remote \"origin\"]\n\turl = https://example.test/project/repo.git\n")
	if err := os.WriteFile(outside, content, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, config); err != nil {
		t.Fatal(err)
	}
	if name := detectRepoName(root); name != filepath.Base(root) {
		t.Fatalf("repository name came from outside the checkout: %q", name)
	}
	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, append(slices.Clone(content), make([]byte, 64*1024)...), 0o600); err != nil {
		t.Fatal(err)
	}
	if name := detectRepoName(root); name != filepath.Base(root) {
		t.Fatalf("repository name came from oversized config: %q", name)
	}
	if err := os.WriteFile(config, content, 0o600); err != nil {
		t.Fatal(err)
	}
	if name := detectRepoName(root); name != "project/repo" {
		t.Fatalf("valid repository name = %q", name)
	}
}

func TestQuickSummaryExactAggregatesBeyondLegacyCapsAndRealSchema(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(statement string) {
		t.Helper()
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	exec(`
		CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT);
		CREATE TABLE obligations(id INTEGER PRIMARY KEY, status TEXT);
		CREATE TABLE nodes(id INTEGER PRIMARY KEY, node_type TEXT);
		CREATE TABLE claims(id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT);
		CREATE TABLE proof_events(event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT, sla_seconds INTEGER);
		CREATE TABLE task_verification(todo_id TEXT PRIMARY KEY, last_verified_status TEXT, candidate_sha TEXT);

		WITH RECURSIVE t_ids(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM t_ids WHERE n < 2150)
		  INSERT INTO tasks SELECT 'task_' || n, 'Task ' || n, CASE WHEN n <= 10 THEN 'blocked' ELSE 'open' END FROM t_ids;
		WITH RECURSIVE o_ids(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM o_ids WHERE n < 240)
		  INSERT INTO obligations SELECT n, 'open' FROM o_ids;
		WITH RECURSIVE n_ids(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM n_ids WHERE n < 235)
		  INSERT INTO nodes SELECT n, CASE WHEN n % 2 = 0 THEN 'commitment' ELSE 'decision' END FROM n_ids;
		INSERT INTO claims VALUES ('claim_1', 'Subject', 'gate', 'prov', '2026-12-07T00:00:00Z');
		WITH RECURSIVE p_ids(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM p_ids WHERE n < 125)
		  INSERT INTO proof_events SELECT 'pe_' || n, 'claim_1', '2026-12-07T00:00:00Z', 'validate', 'failed', 60 FROM p_ids;
		WITH RECURSIVE tv_ids(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM tv_ids WHERE n < 15)
		  INSERT INTO task_verification SELECT 'task_' || n, 'error', '' FROM tv_ids;
	`)

	reader := NewWithDBPath(root, path)
	got := reader.ReadQuickSummary(context.Background(), "fixture", "Fixture")
	if got.Freshness != "live" {
		t.Fatalf("expected live exact aggregates beyond legacy 2000/200/100 caps, got freshness=%q prov=%+v", got.Freshness, got.AggregateProvenance)
	}
	if got.TasksOpen != 2140 || got.TasksBlocked != 10 {
		t.Fatalf("expected exact 2140 open + 10 blocked tasks (2150 total), got open=%d blocked=%d", got.TasksOpen, got.TasksBlocked)
	}

	if got.GravityMass != 2625 || got.GravityMassIsLowerBound {
		t.Fatalf("expected exact GravityMass=2625 (not capped), got %d (lowerBound=%t)", got.GravityMass, got.GravityMassIsLowerBound)
	}

	if got.HumanAttentionCount != 390 || got.AttentionCount != 390 || got.AttentionCountIsLowerBound {
		t.Fatalf("expected exact HumanAttentionCount=390 AttentionCount=390, got human=%d total=%d lowerBound=%t",
			got.HumanAttentionCount, got.AttentionCount, got.AttentionCountIsLowerBound)
	}
	if got.AttentionBreakdown == nil ||
		got.AttentionBreakdown.BlockedTasks != 10 ||
		got.AttentionBreakdown.OpenObligations != 240 ||
		got.AttentionBreakdown.HumanDecisions != 250 ||
		got.AttentionBreakdown.FailedProofs != 140 {
		t.Fatalf("unexpected AttentionBreakdown: %+v", got.AttentionBreakdown)
	}
	if got.AggregateProvenance == nil ||
		!got.AggregateProvenance.TasksExact ||
		!got.AggregateProvenance.ObligationsExact ||
		!got.AggregateProvenance.CommitmentsExact ||
		!got.AggregateProvenance.FailedProofsExact ||
		slices.Contains(got.AggregateProvenance.FailedProofSources, "claims.status") ||
		!slices.Contains(got.AggregateProvenance.FailedProofSources, "proof_events.result") ||
		!slices.Contains(got.AggregateProvenance.FailedProofSources, "task_verification.last_verified_status") {
		t.Fatalf("unexpected AggregateProvenance: %+v", got.AggregateProvenance)
	}
	if got.Posture != "attention_required" || got.Dimensions == nil || got.Dimensions.Attention != "human_required" {
		t.Fatalf("expected attention_required posture and human_required dimension, got posture=%q dims=%+v", got.Posture, got.Dimensions)
	}
}

func TestQuickSummaryLegacyClaimsStatusAndQueryDegradation(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(statement string) {
		t.Helper()
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	exec(`
		CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT);
		CREATE TABLE obligations(id INTEGER PRIMARY KEY, status TEXT);
		CREATE TABLE nodes(id INTEGER PRIMARY KEY, node_type TEXT);
		CREATE TABLE claims(id INTEGER PRIMARY KEY, status TEXT);
		INSERT INTO tasks VALUES ('task_1', 'Open task', 'open');
		WITH RECURSIVE ids(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM ids WHERE n < 205)
		  INSERT INTO obligations SELECT n, 'open' FROM ids;
		INSERT INTO nodes SELECT id, 'commitment' FROM obligations;
		INSERT INTO claims SELECT id, 'failed' FROM obligations WHERE id <= 115;
	`)
	reader := NewWithDBPath(root, path)
	got := reader.ReadQuickSummary(context.Background(), "fixture", "Fixture")

	if got.Freshness != "live" || got.AttentionCount != 320 || got.GravityMass != 411 ||
		got.AttentionCountIsLowerBound || got.GravityMassIsLowerBound {
		t.Fatalf("expected exact counts beyond 200/100 for legacy claims.status schema, got: %+v", got)
	}
	if got.AggregateProvenance == nil || !slices.Contains(got.AggregateProvenance.FailedProofSources, "claims.status") {
		t.Fatalf("expected claims.status recorded in FailedProofSources when column exists: %+v", got.AggregateProvenance)
	}

	exec(`DROP TABLE tasks;`)
	degraded := reader.ReadQuickSummary(context.Background(), "fixture", "Fixture")
	if degraded.Freshness != "degraded" || degraded.Posture != "observation_incomplete" ||
		!degraded.GravityMassIsLowerBound || !degraded.AttentionCountIsLowerBound ||
		degraded.AggregateProvenance == nil || degraded.AggregateProvenance.TasksExact ||
		!slices.Contains(degraded.AggregateProvenance.DegradedReasons, "tasks_table_missing") {
		t.Fatalf("missing tasks table was not explicitly disclosed as degraded: %+v prov=%+v", degraded, degraded.AggregateProvenance)
	}
}

func TestUnsupportedSQLiteLayoutRecoversToSupportedEmptyObservation(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	run := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	run(`CREATE TABLE private_schema_canary(value TEXT);
		INSERT INTO private_schema_canary VALUES ('private_value_canary');`)

	reader := NewWithDBPath(root, path)
	ctx := context.Background()
	observe := func() (snapshot.Snapshot, snapshot.RepositorySummary) {
		t.Helper()
		observed, err := reader.ReadSnapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return observed, reader.ReadQuickSummary(ctx, "test", "Test")
	}
	unsupported, summary := observe()
	if unsupported.Source.LocalState != snapshot.LocalSourceStoreUnsupported || unsupported.Source.Freshness != "disconnected" ||
		!strings.Contains(unsupported.Source.Notice, "no supported observation tables") ||
		strings.Contains(unsupported.Source.Notice, "canary") || summary.Freshness != "disconnected" {
		t.Fatalf("unknown layout reported an observation or leaked its contents: %+v %+v", unsupported.Source, summary)
	}

	run(`CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT);`)
	empty, summary := observe()
	if empty.Source.LocalState != snapshot.LocalSourceReady || empty.Source.Freshness != "live" ||
		len(empty.Tasks) != 0 || summary.Freshness != "live" {
		t.Fatalf("valid empty schema did not recover: %+v %+v", empty.Source, summary)
	}

	run(`INSERT INTO tasks VALUES ('task_1', 'Recorded work', 'open');`)
	current, summary := observe()
	if current.Source.Freshness != "live" || len(current.Tasks) != 1 ||
		current.Tasks[0].Title != "Recorded work" || summary.Freshness != "live" || summary.TasksOpen != 1 {
		t.Fatalf("supported schema did not show current work: %+v %+v", current, summary)
	}
}

func TestIncompleteTasksPreserveReadableRowsAndReportRecovery(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	run := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	reader := NewWithDBPath(root, path)
	ctx := context.Background()
	observe := func() snapshot.Snapshot {
		t.Helper()
		snap, err := reader.ReadSnapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return snap
	}

	run(`CREATE TABLE events(event_id TEXT PRIMARY KEY, seq INTEGER, event_type TEXT, ts TEXT, stream TEXT);
		INSERT INTO events VALUES ('event-1', 1, 'todo.updated', '2026-12-04T00:00:00Z', 'todo');`)
	missing := observe()
	if missing.Source.Freshness != "degraded" || len(missing.Events) != 1 ||
		snapshot.ClassifyRepositoryPosture(reader.ReadQuickSummary(ctx, "test", "Test")) != "observation_incomplete" {
		t.Fatalf("missing task schema looked complete: %+v", missing.Source)
	}
	run(`CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT, revision INTEGER);
		CREATE TABLE task_owners(private_canary TEXT);
		INSERT INTO tasks VALUES
			('good', 'Readable observed task', 'done', 1),
			('unknown', 'Task with unsupported status', 'unrecognized', 2),
			('bad', 'Unreadable revision', 'open', 'not an integer');`)
	partial := observe()
	if partial.Source.Freshness != "degraded" || !strings.Contains(partial.Source.Notice, "task records or relationships") ||
		strings.Contains(partial.Source.Notice, "private_canary") || len(partial.Tasks) != 2 ||
		partial.Tasks[0].Status != "unknown" || partial.Tasks[1].ID != "good" ||
		partial.Summary.TasksOpen != 0 || partial.Summary.TasksDone != 1 {
		t.Fatalf("partial task read lost valid records or asserted an unknown status: %+v %+v", partial.Source, partial.Tasks)
	}

	run(`DELETE FROM tasks WHERE id IN ('unknown', 'bad');
		DROP TABLE task_owners;
		CREATE TABLE task_owners(task_id TEXT, agent_id TEXT, claimed_at TEXT);
		INSERT INTO task_owners VALUES ('good', 'observer', '2026-12-04T00:00:00Z');`)
	current := observe()
	if current.Source.Freshness != "live" || len(current.Tasks) != 1 || current.Tasks[0].Owner != "observer" {
		t.Fatalf("corrected task schema did not recover: %+v %+v", current.Source, current.Tasks)
	}

	run(`WITH RECURSIVE counter(n) AS (
		VALUES(1) UNION ALL SELECT n+1 FROM counter WHERE n < 2001
	)
	INSERT INTO tasks SELECT 'sample-' || n, 'Sampled task', 'open', n FROM counter;`)
	bounded := observe()
	if bounded.Source.Freshness != "degraded" || len(bounded.Tasks) != defaultMaxTasks ||
		!bounded.Summary.TasksSampleBounded || bounded.Summary.TasksTotalExact != 2002 ||
		!strings.Contains(bounded.Source.Notice, "task sample is capped") {
		t.Fatalf("task sampling did not preserve bounded sample + exact total provenance: %+v summary=%+v rows=%d", bounded.Source, bounded.Summary, len(bounded.Tasks))
	}
	summary := reader.ReadQuickSummary(ctx, "test", "Test")
	if summary.Freshness != "live" || summary.TasksOpen+summary.TasksDone != 2002 ||
		summary.AggregateProvenance == nil || !summary.AggregateProvenance.TasksExact {
		t.Fatalf("quick summary did not compute exact SQL task totals beyond 2000 rows: %+v", summary)
	}
}

func TestPartialObligationObservationKeepsReadableRecords(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	run := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	reader := NewWithDBPath(root, path)
	run(`CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT, intent_anchor TEXT);
		INSERT INTO tasks VALUES ('work', 'Recorded work', 'open', 'intent:a');
		CREATE TABLE obligations(id TEXT, intent_ref TEXT, risk_tier TEXT, required_proofs TEXT, status TEXT, updated_at TEXT, created_at TEXT);
		INSERT INTO obligations VALUES
		  (NULL, 'intent:bad', 'high', '[]', 'open', '2026-12-04T01:00:00Z', ''),
		  ('obl-a', 'intent:a', 'high', '["claim-a"]', 'open', '2026-12-04T00:00:00Z', '');
		CREATE TABLE obligation_edges(private_canary TEXT);`)

	snap, err := reader.ReadSnapshot(context.Background())
	if err != nil || snap.Source.Freshness != "degraded" || !strings.Contains(snap.Source.Notice, "obligation relationships") ||
		strings.Contains(snap.Source.Notice, "private_canary") || len(snap.Knowledge) != 1 || snap.Knowledge[0].ID != "obl-a" ||
		snap.Knowledge[0].RequiredProofs == nil || !slices.Equal(*snap.Knowledge[0].RequiredProofs, []string{"claim-a"}) {
		t.Fatalf("partial context did not preserve known obligations: %v %+v %+v", err, snap.Source, snap.Knowledge)
	}
	if snap.Capsules == nil || len(snap.Capsules.Items) != 1 || !slices.Contains(snap.Capsules.Items[0].ObligationIDs, "obl-a") {
		t.Fatal("partial context lost the recorded obligation-to-capsule link")
	}

	run(`DELETE FROM obligations WHERE id IS NULL;
		DROP TABLE obligation_edges;
		CREATE TABLE obligation_edges(edge_id TEXT, from_id TEXT, to_id TEXT, kind TEXT);
		INSERT INTO obligation_edges VALUES ('edge-a', 'obl-a', 'work', 'depends_on');`)
	snap, err = reader.ReadSnapshot(context.Background())
	if err != nil || snap.Source.Freshness != "live" || len(snap.Knowledge) != 1 ||
		!slices.ContainsFunc(snap.Relations, func(edge snapshot.RelationEdge) bool {
			return edge.FromID == "obl-a" && edge.ToID == "work" && edge.Kind == "depends_on"
		}) {
		t.Fatalf("valid observation did not recover: %v %+v %+v", err, snap.Source, snap.Relations)
	}
}

func TestSQLiteSnapshotKeepsTasksAndEventWindowOnOneWALGeneration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decapod.db")
	writer, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.Exec(`
		PRAGMA journal_mode = WAL;
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, revision INTEGER);
		CREATE TABLE events (event_id TEXT PRIMARY KEY, seq INTEGER, ts TEXT, stream TEXT, event_type TEXT);
		INSERT INTO tasks VALUES ('task_anchor', 'In-flight work', 1);
		INSERT INTO events VALUES ('event_1', 1, '2026-12-07T08:00:00Z', 'work', 'task.completed');
	`); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	written := make(chan error, 1)
	go func() {
		for generation := 2; generation <= 120; generation++ {
			tx, err := writer.BeginTx(ctx, nil)
			if err == nil {
				_, err = tx.ExecContext(ctx, `UPDATE tasks SET revision = ?`, generation)
				if err == nil {
					_, err = tx.ExecContext(ctx, `INSERT INTO events VALUES (?, ?, '2026-12-07T08:00:00Z', 'work', 'task.completed')`, fmt.Sprintf("event_%d", generation), generation)
				}
				if err == nil {
					err = tx.Commit()
				}
				if err != nil {
					tx.Rollback()
				}
			}
			if err != nil {
				written <- err
				return
			}
			time.Sleep(time.Millisecond)
		}
		written <- nil
	}()
	reader := NewWithDBPath(filepath.Dir(path), path)
	seen := make(map[int]bool)
	for i := 0; i < 40; i++ {
		snap, err := reader.ReadSnapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(snap.Tasks) != 1 || snap.Window == nil {
			t.Fatalf("incomplete snapshot: %d tasks, window %v", len(snap.Tasks), snap.Window)
		}
		revision := snap.Tasks[0].Revision
		sequence := fmt.Sprintf("seq:%d", revision)
		watermark := snap.Source.Watermark
		if snap.Window.TotalEvents != revision || snap.Window.MaxSeq != int64(revision) ||
			(watermark != sequence && !strings.HasPrefix(watermark, sequence+":")) {
			t.Fatalf("mixed observations: task revision %d, window %+v, watermark %q", revision, snap.Window, snap.Source.Watermark)
		}
		seen[revision] = true
		time.Sleep(time.Millisecond)
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
	if len(seen) < 2 {
		t.Fatalf("reader failed to observe overlapping writer generations: %v", seen)
	}
}

func TestLinkedWorktreeHeadKeepsTheExactSharedRef(t *testing.T) {
	root := t.TempDir()
	common := filepath.Join(root, "main", ".git")
	gitDir := filepath.Join(common, "worktrees", "checkout")
	checkout := filepath.Join(root, "checkout")
	for _, dir := range []string{gitDir, filepath.Join(common, "refs", "heads"), checkout} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	original := strings.Repeat("1", 40)
	next := strings.Repeat("1", 12) + strings.Repeat("2", 28)
	for path, content := range map[string]string{
		filepath.Join(checkout, ".git"):      "gitdir: ../main/.git/worktrees/checkout\n",
		filepath.Join(gitDir, "HEAD"):        "ref: refs/heads/work\n",
		filepath.Join(gitDir, "commondir"):   "../..\n",
		filepath.Join(common, "packed-refs"): original + " refs/heads/work\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if branch, sha := localgit.ReadHead(checkout); branch != "" || sha != "" {
		t.Fatal("linked metadata without a checkout backlink supplied an observation")
	}
	if err := os.WriteFile(filepath.Join(gitDir, "gitdir"), []byte(filepath.Join(checkout, ".git")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if branch, sha := localgit.ReadHead(checkout); branch != "work" || sha != original {
		t.Fatalf("packed worktree ref resolved to %q at %q", branch, sha)
	}
	if err := os.WriteFile(filepath.Join(common, "refs", "heads", "work"), []byte(next+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if branch, sha := localgit.ReadHead(checkout); branch != "work" || sha != next {
		t.Fatalf("moved loose worktree ref resolved to %q at %q", branch, sha)
	}
}

func TestLinkedWorktreeRebaseRejectsAnEarlierCheckoutAnchor(t *testing.T) {
	parent := t.TempDir()
	repo, checkout := filepath.Join(parent, "origin"), filepath.Join(parent, "work")
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgSign=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid",
			"GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(parent, "init", "-b", "main", repo)
	git(repo, "commit", "--allow-empty", "-m", "Accepted baseline")
	git(repo, "worktree", "add", "-b", "topic", checkout, "main")
	if err := os.WriteFile(filepath.Join(checkout, "work.txt"), []byte("in-flight work\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(checkout, "add", "work.txt")
	git(checkout, "commit", "-m", "Observed worktree change")
	old := git(checkout, "rev-parse", "HEAD")

	dbPath := filepath.Join(parent, "observation.db")
	writer, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, revision INTEGER);
		INSERT INTO tasks VALUES ('task_anchor', 'Observation before rebase', 1);`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	reader := NewWithDBPath(checkout, dbPath)
	before, err := reader.ReadSnapshot(ctx)
	if err != nil || before.Source.Branch != "topic" || before.Source.HeadCommit != old || len(before.Tasks) != 1 || before.Tasks[0].Revision != 1 {
		t.Fatalf("unexpected pre-rebase observation: %+v, %v", before.Source, err)
	}
	git(repo, "commit", "--allow-empty", "-m", "Advance the accepted baseline")
	git(checkout, "rebase", "main")
	moved := git(checkout, "rev-parse", "HEAD")
	if moved == old {
		t.Fatal("fixture rebase did not move the checkout HEAD")
	}
	if _, err := writer.Exec(`UPDATE tasks SET title = 'Observation after rebase', revision = 2`); err != nil {
		t.Fatal(err)
	}

	inFlight, err := reader.readWithCheckoutAnchor(ctx, before.Source.Branch, before.Source.HeadCommit)
	if err != nil || inFlight.Source.Mode != "disconnected" || !strings.Contains(inFlight.Source.Notice, "HEAD changed") ||
		inFlight.Source.HeadSHA != "" || len(inFlight.Tasks) != 0 {
		t.Fatalf("stale anchor combined with rebased observation: %+v, %v", inFlight.Source, err)
	}
	after, err := reader.ReadSnapshot(ctx)
	if err != nil || after.Source.HeadCommit != moved || len(after.Tasks) != 1 || after.Tasks[0].Revision != 2 {
		t.Fatalf("fresh read failed to recover at rebased HEAD: %+v, %v", after.Source, err)
	}
	if before.Source.HeadCommit != old || before.Tasks[0].Revision != 1 {
		t.Fatal("new capture changed the older observation")
	}
}

func TestReadGitHeadPreservesObjectIDInPackedAndLinkedCheckouts(t *testing.T) {
	root := t.TempDir()
	object := strings.Repeat("ab", 20)
	write := func(name, value string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("repo/.git/HEAD", "ref: refs/heads/main\n")
	write("repo/.git/packed-refs", "# pack-refs with: peeled fully-peeled sorted\n"+object+" refs/heads/main\n")
	write("linked/.git", "gitdir: ../repo/.git/worktrees/linked\n")
	write("repo/.git/worktrees/linked/commondir", "../..\n")
	write("repo/.git/worktrees/linked/gitdir", "../../../../linked/.git\n")
	write("repo/.git/worktrees/linked/HEAD", "ref: refs/heads/work\n")
	write("repo/.git/refs/heads/work", object+"\n")
	for checkout, wantBranch := range map[string]string{"repo": "main", "linked": "work"} {
		branch, head := localgit.ReadHead(filepath.Join(root, checkout))
		if branch != wantBranch || head != object {
			t.Fatalf("%s returned branch %q and object %q", checkout, branch, head)
		}
	}
}

func TestReadGitHeadDeclinesOutOfScopeMetadata(t *testing.T) {
	root := t.TempDir()
	gitDir := filepath.Join(root, ".git")
	if err := os.MkdirAll(filepath.Join(gitDir, "refs", "heads"), 0o755); err != nil {
		t.Fatal(err)
	}
	externalRef := filepath.Join(t.TempDir(), "main")
	if err := os.WriteFile(externalRef, []byte(strings.Repeat("ab", 20)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(externalRef, filepath.Join(gitDir, "refs", "heads", "main")); err != nil {
		t.Fatal(err)
	}
	if branch, object := localgit.ReadHead(root); branch != "main" || object != "" {
		t.Fatalf("out-of-scope metadata established HEAD: %q %q", branch, object)
	}
}

func TestSQLiteAdapterFullSchemaReadOnlyAndZeroMutation(t *testing.T) {
	tmp := t.TempDir()
	dataDir := filepath.Join(tmp, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "decapod.db")

	gitDir := filepath.Join(tmp, ".git")
	if err := os.Mkdir(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	headFile := filepath.Join(gitDir, "HEAD")
	headA, headB := strings.Repeat("a", 40), strings.Repeat("b", 40)
	if err := os.WriteFile(headFile, []byte(headA+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	futureLease := now.Add(20 * time.Minute).Format(time.RFC3339)
	recentTS := now.Add(-30 * time.Second).Format(time.RFC3339)

	ddl := `
		PRAGMA journal_mode = WAL;
		CREATE TABLE tasks (
			id TEXT PRIMARY KEY, hash TEXT, title TEXT, description TEXT, tags TEXT,
			owner TEXT, due TEXT, ref TEXT, status TEXT, created_at TEXT, updated_at TEXT,
			completed_at TEXT, closed_at TEXT, dir_path TEXT, scope TEXT, parent_task_id TEXT,
			priority TEXT, depends_on TEXT, blocks TEXT, category TEXT, component TEXT,
			assigned_to TEXT, assigned_at TEXT, one_shot INTEGER, lease_expires_at TEXT,
			lease_generation INTEGER, lease_lifecycle TEXT, intent_anchor TEXT, revision INTEGER
		);
		CREATE TABLE task_dependencies (id TEXT PRIMARY KEY, task_id TEXT, depends_on_task_id TEXT, created_at TEXT);
		CREATE TABLE task_owners (id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, claimed_at TEXT, claim_type TEXT);
		CREATE TABLE task_tags (task_id TEXT, tag TEXT, PRIMARY KEY(task_id, tag));
		CREATE TABLE events (event_id TEXT PRIMARY KEY, ts TEXT, seq INTEGER, stream TEXT, subject_kind TEXT, subject_id TEXT, event_type TEXT, payload TEXT, actor TEXT);
		CREATE TABLE agents (agent_id TEXT PRIMARY KEY, trust_level TEXT, trust_granted_at TEXT, trust_granted_by TEXT, last_seen TEXT, status TEXT, expertise_json TEXT, category_claims_json TEXT, updated_at TEXT);
		CREATE TABLE sessions (id TEXT PRIMARY KEY, tree_id TEXT, title TEXT, description TEXT, status TEXT, federation_node_id TEXT, created_at TEXT, updated_at TEXT, completed_at TEXT, dir_path TEXT, scope TEXT, actor TEXT);
		CREATE TABLE authoring_bindings (worktree_id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, lease_generation INTEGER, branch TEXT, repository_id TEXT, updated_at TEXT);
		CREATE TABLE claims (id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT);
		CREATE TABLE proof_events (event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT, sla_seconds INTEGER);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, proof_plan TEXT, verification_artifacts TEXT, last_verified_at TEXT, last_verified_status TEXT, last_verified_notes TEXT, verification_policy_days INTEGER, updated_at TEXT);
		CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, action_fingerprint TEXT, actor TEXT, ts TEXT, scope TEXT, expires_at TEXT);
		CREATE TABLE health_cache (claim_id TEXT PRIMARY KEY, computed_state TEXT, reason TEXT, updated_at TEXT);
		CREATE TABLE knowledge (id TEXT PRIMARY KEY, title TEXT, content TEXT, provenance TEXT, claim_id TEXT, tags TEXT, created_at TEXT, updated_at TEXT, dir_path TEXT, scope TEXT, status TEXT);
		CREATE TABLE decisions (id TEXT PRIMARY KEY, session_id TEXT, question_id TEXT, tree_id TEXT, question_text TEXT, chosen_value TEXT, chosen_label TEXT, rationale TEXT, user_note TEXT, federation_node_id TEXT, created_at TEXT, actor TEXT);
		CREATE TABLE obligations (id TEXT PRIMARY KEY, intent_ref TEXT, risk_tier TEXT, required_proofs TEXT, state_commit_root TEXT, status TEXT, created_at TEXT, updated_at TEXT, metadata TEXT);
		CREATE TABLE obligation_edges (edge_id TEXT PRIMARY KEY, from_id TEXT, to_id TEXT, kind TEXT, created_at TEXT);
		CREATE TABLE risk_zones (id TEXT PRIMARY KEY, zone_name TEXT, description TEXT, required_trust_level TEXT, requires_approval BOOLEAN, created_at TEXT);
		CREATE TABLE nodes (id TEXT PRIMARY KEY, node_type TEXT, status TEXT, priority TEXT, confidence TEXT, title TEXT, body TEXT, scope TEXT, tags TEXT, created_at TEXT, updated_at TEXT, dir_path TEXT, actor TEXT);
		CREATE TABLE node_edges (id TEXT PRIMARY KEY, source_id TEXT, target_id TEXT, edge_type TEXT, metadata TEXT, created_at TEXT, actor TEXT);
		CREATE TABLE reflexes (id TEXT PRIMARY KEY, name TEXT, description TEXT, trigger_type TEXT, trigger_config TEXT, action_type TEXT, action_config TEXT, status TEXT, created_at TEXT, updated_at TEXT);
		CREATE TABLE summaries (summary_hash TEXT PRIMARY KEY, ts TEXT, scope TEXT, original_hashes TEXT, summary_text TEXT, token_estimate INTEGER);
	`
	if _, err := rw.Exec(ddl); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	if _, err := rw.Exec(`
		INSERT INTO tasks VALUES
			('task_01', 'h1', 'Build read-only cockpit', 'Desc 1', 'ui', 'agent-1', NULL, '', 'open', ?, ?, NULL, NULL, '.', 'repo', NULL, 'high', '', '', 'code', 'cockpit', 'agent-1', ?, 0, ?, 2, 'claimed', 'intent:cockpit', 3),
			('task_02', 'h2', 'Done foundation', 'Desc 2', 'core', 'agent-2', NULL, '', 'done', ?, ?, ?, NULL, '.', 'repo', NULL, 'medium', '', '', 'arch', 'core', 'agent-2', ?, 0, NULL, 1, '', 'intent:core', 1);
		INSERT INTO task_dependencies VALUES ('dep_1', 'task_01', 'task_02', ?);
		INSERT INTO task_owners VALUES ('own_1', 'task_01', 'agent-1', ?, 'primary');
		INSERT INTO task_tags VALUES ('task_01', 'readonly');
		INSERT INTO events VALUES ('ev_1', '1796380084Z', 42, 'work', 'task', 'task_01', 'task.claimed', '{"summary":"Agent claimed cockpit task","caller_agent_id":"agent-1"}', 'decapod');
		INSERT INTO agents VALUES ('agent-1', 'verified', ?, 'system', ?, 'active', '[]', '[]', ?);
		INSERT INTO sessions VALUES ('sess_1', 'tree_1', 'Design Session', 'Notes', 'active', NULL, ?, ?, NULL, '.', 'repo', 'agent-1');
		INSERT INTO authoring_bindings VALUES ('wt_1', 'task_01', 'agent-1', 2, 'agent/agent-1/task_01', 'repo1', ?);
		INSERT INTO claims VALUES ('claim_1', 'Zero mutating verbs', 'security', 'server.go', ?);
		INSERT INTO proof_events VALUES ('pe_1', 'claim_1', ?, 'go_test_race', 'pass', 3600);
		INSERT INTO task_verification VALUES ('task_02', '["go test"]', '{}', ?, 'pass', 'all tests green', 90, ?);
		INSERT INTO approvals VALUES ('app_1', 'fp_abc', 'maintainer', ?, 'release', NULL);
		INSERT INTO health_cache VALUES ('claim_1', 'verified', 'fresh', ?);
		INSERT INTO knowledge VALUES ('knw_1', 'SQLite WAL read-only', 'Never set immutable=1 on active WAL DBs', 'empirical', 'claim_1', 'sqlite', ?, ?, '.', 'repo', 'active');
		INSERT INTO decisions VALUES ('dec_1', 'sess_1', 'q1', 't1', 'SQLite driver?', 'modernc', 'Pure-Go modernc.org/sqlite', 'Zero CGO for Homebrew builds', '', NULL, ?, 'agent-1');
		INSERT INTO obligations VALUES ('obl_1', 'intent:cockpit', 'high', '["claim_1"]', 'root1', 'open', ?, ?, '{}');
		INSERT INTO obligation_edges VALUES ('oe_1', 'obl_1', 'dec_1', 'depends_on', ?);
		INSERT INTO risk_zones VALUES ('rz_1', 'read_only_boundary', 'Never mutate decapod.db', 'verified', 1, ?);
		INSERT INTO nodes VALUES ('node_1', 'knowledge', 'active', 'high', 'verified', 'Graph Node 1', 'Body text', 'repo', 'graph', ?, ?, '.', 'agent-1');
		INSERT INTO node_edges VALUES ('ne_1', 'node_1', 'knw_1', 'supports', '{}', ?, 'agent-1');
		INSERT INTO reflexes VALUES ('ref_1', 'drift_guard', 'Detect schema drift', 'on_commit', '{}', 'warn', '{}', 'active', ?, ?);
		INSERT INTO summaries VALUES ('sumhash1234567890', ?, 'repo', '[]', 'Org summary snapshot', 120);
	`, recentTS, recentTS, recentTS, futureLease,
		recentTS, recentTS, recentTS, recentTS,
		recentTS, recentTS,
		recentTS, recentTS, recentTS,
		recentTS, recentTS, recentTS,
		recentTS, recentTS, recentTS, recentTS, recentTS, recentTS,
		recentTS, recentTS, recentTS, recentTS, recentTS, recentTS, recentTS,
		recentTS, recentTS, recentTS, recentTS, recentTS, recentTS,
	); err != nil {
		t.Fatalf("seed rows: %v", err)
	}
	rw.Close()

	beforeInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	reader := New(tmp)
	snap, err := reader.ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("ReadSnapshot failed: %v", err)
	}
	if err := snap.Validate(); err != nil {
		t.Fatalf("snapshot invalid: %v", err)
	}
	if snap.Source.Mode != "local_sqlite" || snap.Source.Freshness != "live" || !snap.Source.ReadOnly || snap.Source.HeadSHA != headA[:12] {
		t.Fatalf("unexpected source metadata: %+v", snap.Source)
	}
	if snap.Summary.TasksTotal != 2 || snap.Summary.TasksInProgress != 1 || snap.Summary.TasksDone != 1 {
		t.Fatalf("unexpected task summary: %+v", snap.Summary)
	}
	if len(snap.Events) != 1 || snap.Events[0].Seq != 42 || snap.Events[0].Actor != "agent-1" {
		t.Fatalf("unexpected events: %+v", snap.Events)
	}
	if snap.Summary.ActiveAgents < 1 || len(snap.Workspaces) < 2 {
		t.Fatalf("expected active agents and workspaces (authoring_bindings + sessions): agents=%+v workspaces=%+v", snap.Agents, snap.Workspaces)
	}
	if len(snap.Proofs) != 4 {
		t.Fatalf("expected 4 proofs from all proof tables, got %d: %+v", len(snap.Proofs), snap.Proofs)
	}
	if err := os.WriteFile(headFile, []byte(headB+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	afterMove, err := reader.ReadSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if afterMove.Source.HeadSHA != headB[:12] {
		t.Fatalf("observed HEAD = %q after moving HEAD", afterMove.Source.HeadSHA)
	}
	wantRecorded := map[string]string{
		"pe_1": "pass", "claim:claim_1": "verified", "verify:task_02": "pass", "approval:app_1": "approved",
	}
	for _, observed := range []snapshot.Snapshot{snap, afterMove} {
		if observed.Summary.TasksVerifiedDone != 0 || observed.Summary.TasksClaimedDone != 1 {
			t.Fatalf("unbound task affected verified totals: %+v", observed.Summary)
		}
		if len(observed.Proofs) != len(wantRecorded) {
			t.Fatalf("records missing after observing HEAD %s: %+v", observed.Source.HeadSHA, observed.Proofs)
		}
		for _, proof := range observed.Proofs {
			want, exists := wantRecorded[proof.ID]
			if !exists || proof.RecordedStatus != want || proof.Status != "unverified" || proof.CandidateSHA != "" || proof.CandidateApplicability != "unknown" {
				t.Errorf("record %+v must retain its source status and unknown candidate applicability", proof)
			}
		}
	}
	quick := reader.ReadQuickSummary(context.Background(), "test", "Test")
	if quick.TasksVerifiedDone != 0 || quick.TasksClaimedDone != 1 {
		t.Fatalf("unbound task affected verified repository totals: %+v", quick)
	}
	if len(snap.Knowledge) != 7 {
		t.Fatalf("expected 7 knowledge/org items across all tables, got %d: %+v", len(snap.Knowledge), snap.Knowledge)
	}
	for _, item := range snap.Knowledge {
		if item.ID == "obl_1" && (item.RequiredProofs == nil || len(*item.RequiredProofs) != 1 || (*item.RequiredProofs)[0] != "claim_1") {
			t.Fatalf("obligation declarations were lost: %+v", item)
		}
	}
	if len(snap.Relations) != 3 {
		t.Fatalf("expected 3 relation edges, got %d: %+v", len(snap.Relations), snap.Relations)
	}

	roDB, err := openReadOnlySQLite(dbPath)
	if err != nil {
		t.Fatalf("openReadOnlySQLite: %v", err)
	}
	if _, writeErr := roDB.Exec(`INSERT INTO tasks(id, title, status) VALUES ('forbidden_write', 'nope', 'open')`); writeErr == nil {
		roDB.Close()
		t.Fatalf("read-only SQLite connection MUST fail closed on INSERT")
	}
	roDB.Close()

	afterInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if !afterInfo.ModTime().Equal(beforeInfo.ModTime()) || afterInfo.Size() != beforeInfo.Size() {
		t.Fatalf("read-only adapter mutated DB metadata: before=(%v,%d) after=(%v,%d)",
			beforeInfo.ModTime(), beforeInfo.Size(), afterInfo.ModTime(), afterInfo.Size())
	}
}

func TestObservedRequiredProofsDistinguishesEmptyFromUnavailable(t *testing.T) {
	if got := observedRequiredProofs("[]"); got == nil || len(*got) != 0 {
		t.Fatalf("declared empty proof list was not preserved: %v", got)
	}
	for _, raw := range []string{"", "null", "(private-canary)", `[42]`, `[""]`} {
		if got := observedRequiredProofs(raw); got != nil {
			t.Fatalf("invalid declaration became usable: %q", raw)
		}
	}
}

func TestSQLiteAdapterMissingDBReturnsDisconnectedWithoutCreatingFiles(t *testing.T) {
	tmp := t.TempDir()
	reader := New(tmp)
	snap, err := reader.ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("missing DB should return clean disconnected snapshot without error: %v", err)
	}
	if snap.Source.Mode != "disconnected" || snap.Source.Freshness != "disconnected" {
		t.Fatalf("expected disconnected snapshot, got %+v", snap.Source)
	}
	if _, statErr := os.Stat(filepath.Join(tmp, ".decapod")); !os.IsNotExist(statErr) {
		t.Fatalf("read-only adapter must NEVER create .decapod directory!")
	}
}

func TestSQLiteAdapterPartialSchemaDegradesGracefully(t *testing.T) {
	tmp := t.TempDir()
	dataDir := filepath.Join(tmp, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "decapod.db")
	rw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := rw.Exec(`
		CREATE TABLE tasks (
			id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT,
			owner TEXT, assigned_to TEXT, tags TEXT, depends_on TEXT, blocks TEXT,
			parent_task_id TEXT, component TEXT, lease_expires_at TEXT, lease_generation INTEGER,
			intent_anchor TEXT, revision INTEGER, created_at TEXT, updated_at TEXT, completed_at TEXT,
			lease_lifecycle TEXT
		);
		INSERT INTO tasks(id, title, status, priority) VALUES ('t1', 'Minimal task', 'open', 'low');
	`); err != nil {
		t.Fatal(err)
	}
	rw.Close()

	snap, err := New(tmp).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("partial schema failed: %v", err)
	}
	if snap.Source.Freshness != "live" || len(snap.Tasks) != 1 {
		t.Fatalf("expected clean live partial snapshot with 1 task, got %+v", snap)
	}

	rw, err = sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer rw.Close()
	if _, err := rw.Exec(`
		CREATE TABLE task_verification (legacy_id TEXT, last_verified_status TEXT);
		INSERT INTO task_verification VALUES ('t1', 'pass');
		CREATE TABLE proof_events (event_id TEXT, claim_id TEXT, ts TEXT, surface TEXT, result TEXT);
		INSERT INTO proof_events VALUES ('p1', 't1', '2026-12-05T12:00:00Z', 'go_test', 'failed');
	`); err != nil {
		t.Fatal(err)
	}
	snap, err = New(tmp).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snap.Source.Freshness != "degraded" || !strings.Contains(snap.Source.Notice, "proofs") ||
		len(snap.Proofs) != 1 || snap.Proofs[0].ID != "p1" || snap.Proofs[0].RecordedStatus != "failed" {
		t.Fatalf("an incompatible evidence table must degrade the source while preserving other records: %+v, %+v", snap.Source, snap.Proofs)
	}
}

type observationBarrier struct {
	ctx     context.Context
	reached chan struct{}
	resume  chan struct{}
	used    atomic.Bool
}

var registerObservationBarrier sync.Once
var activeObservationBarrier atomic.Pointer[observationBarrier]

func TestSQLiteAdapterKeepsOneCommittedViewWhileWALWriterAdvances(t *testing.T) {
	registerObservationBarrier.Do(func() {
		sqlite.MustRegisterDeterministicScalarFunction("darkmatter_test_observation_barrier", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			barrier := activeObservationBarrier.Load()
			if barrier != nil && barrier.used.CompareAndSwap(false, true) {
				close(barrier.reached)
				select {
				case <-barrier.resume:
				case <-barrier.ctx.Done():
					return nil, barrier.ctx.Err()
				}
			}
			return args[0], nil
		})
	})
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	root := t.TempDir()
	path := filepath.Join(root, "decapod.db")
	writer, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.ExecContext(ctx, `
		PRAGMA journal_mode=WAL;
		CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT);
		CREATE TABLE events(
			event_id TEXT PRIMARY KEY, seq INTEGER, event_type TEXT, stream TEXT,
			ts TEXT GENERATED ALWAYS AS (darkmatter_test_observation_barrier('2026-12-04T00:00:00Z')) VIRTUAL
		);
		INSERT INTO tasks VALUES ('task-a','Before commit','open');
		INSERT INTO events(event_id,seq,event_type,stream) VALUES ('event-a',1,'before.commit','governance');
	`); err != nil {
		t.Fatal(err)
	}

	barrier := &observationBarrier{ctx: ctx, reached: make(chan struct{}), resume: make(chan struct{})}
	activeObservationBarrier.Store(barrier)
	defer activeObservationBarrier.Store(nil)
	reader := NewWithDBPath(root, path)
	type result struct {
		snapshot snapshot.Snapshot
		err      error
	}
	observed := make(chan result, 1)
	go func() {
		snap, err := reader.ReadSnapshot(ctx)
		observed <- result{snap, err}
	}()

	select {
	case <-barrier.reached:
	case <-ctx.Done():
		t.Fatal("reader did not reach the events query")
	}
	tx, err := writer.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		UPDATE tasks SET title = 'After commit';
		UPDATE events SET seq = 2, event_type = 'after.commit';
	`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	close(barrier.resume)
	var first result
	select {
	case first = <-observed:
	case <-ctx.Done():
		t.Fatal("reader did not finish")
	}
	if first.err != nil {
		t.Fatal(first.err)
	}
	snap := first.snapshot
	if len(snap.Tasks) != 1 || snap.Tasks[0].Title != "Before commit" || len(snap.Events) != 1 || snap.Events[0].Kind != "before.commit" {
		t.Fatalf("mixed SQLite generations: tasks=%+v events=%+v", snap.Tasks, snap.Events)
	}
	if snap.Source.Freshness != "stale" || snap.Source.Watermark != "seq:1" {
		t.Fatalf("concurrent commit was assigned to the earlier observation: %+v", snap.Source)
	}
	latest, err := reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if latest.Source.Freshness != "live" || !strings.HasPrefix(latest.Source.Watermark, "seq:2:") ||
		len(latest.Tasks) != 1 || latest.Tasks[0].Title != "After commit" ||
		len(latest.Events) != 1 || latest.Events[0].Kind != "after.commit" {
		t.Fatalf("refresh failed to observe the new generation: %+v", latest)
	}
}

func TestSQLiteLegacyProofKeepsRecordedStatusWithoutBorrowingGitHead(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		flags := []string{"-C", root, "-c", "user.name=Snapshot Test", "-c", "user.email=snapshot@example.com", "-c", "commit.gpgsign=false"}
		output, err := exec.Command("git", append(flags, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	git("init", "-b", "main")
	git("commit", "--allow-empty", "-m", "First observation")
	git("pack-refs", "--all")
	path := filepath.Join(root, "decapod.db")
	writer, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.Exec(`
		CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT);
		CREATE TABLE task_verification(todo_id TEXT PRIMARY KEY, last_verified_status TEXT);
		CREATE TABLE proof_events(event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT);
		INSERT INTO tasks VALUES ('task-a','Original task','done');
		INSERT INTO task_verification VALUES ('task-a','pass');
		INSERT INTO proof_events VALUES ('proof-a','claim-a','2026-12-04T00:00:00Z','go-test','pass');
	`); err != nil {
		t.Fatal(err)
	}
	reader := NewWithDBPath(root, path)
	check := func() string {
		t.Helper()
		snap, err := reader.ReadSnapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		head := git("rev-parse", "HEAD")
		if snap.Source.HeadCommit != head || snap.Source.HeadSHA != head[:12] {
			t.Fatalf("missing actual checkout provenance: %+v", snap.Source)
		}
		if len(snap.Proofs) != 2 || len(snap.Tasks) != 1 || snap.Summary.TasksVerifiedDone != 0 ||
			snap.Tasks[0].VerificationState != "claimed_unverified" || snap.Tasks[0].RecordedVerificationStatus != "pass" {
			t.Fatalf("unexpected legacy evidence: tasks=%+v proofs=%+v", snap.Tasks, snap.Proofs)
		}
		for _, proof := range snap.Proofs {
			if proof.CandidateSHA != "" || proof.RecordedStatus != "pass" || proof.Status != "unverified" || proof.CandidateApplicability != "unknown" {
				t.Fatalf("unbound proof promoted to candidate assurance: %+v", proof)
			}
		}
		return snap.Source.HeadCommit
	}
	before := check()
	git("commit", "--allow-empty", "-m", "Move checkout baseline")
	if after := check(); before == after {
		t.Fatal("baseline did not advance")
	}
	if _, err := writer.Exec("ALTER TABLE task_verification DROP COLUMN last_verified_status"); err != nil {
		t.Fatal(err)
	}
	partial, err := reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if partial.Source.Freshness != "degraded" || !strings.Contains(partial.Source.Notice, "task verification") ||
		len(partial.Tasks) != 1 || len(partial.Proofs) != 1 {
		t.Fatalf("unreadable verification was shown as live or hid usable records: %+v", partial)
	}
}

func BenchmarkSQLiteLargeObservation(b *testing.B) {
	ctx := context.Background()
	root := b.TempDir()
	path := filepath.Join(root, "decapod.db")
	writer, err := sql.Open("sqlite", path)
	if err != nil {
		b.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.Exec(`
		PRAGMA journal_mode=WAL;
		CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT);
		CREATE TABLE events(event_id TEXT PRIMARY KEY, seq INTEGER, event_type TEXT, ts TEXT, stream TEXT DEFAULT 'governance');
		WITH RECURSIVE counter(n) AS (
			VALUES(1) UNION ALL SELECT n+1 FROM counter WHERE n < 1000000
		)
		INSERT INTO events(event_id, seq, event_type, ts) SELECT 'event-' || n, n, 'todo.updated', '2026-12-04T00:00:00Z' FROM counter;
		INSERT INTO tasks VALUES ('task-a','Observed task','open');
	`); err != nil {
		b.Fatal(err)
	}
	reader := NewWithDBPath(root, path)
	b.Run("snapshot", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			snap, err := reader.ReadSnapshot(ctx)
			if err != nil || snap.Summary.EventCount != eventCountProbeLimit || !snap.Summary.EventCountIsLowerBound || len(snap.Events) != defaultMaxEvents {
				b.Fatalf("snapshot lost bounded coverage: count=%d observed=%d err=%v", snap.Summary.EventCount, len(snap.Events), err)
			}
		}
	})
	b.Run("repository-summary", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sum := reader.ReadQuickSummary(ctx, "fixture", "Fixture")
			if sum.EventCount != eventCountProbeLimit || !sum.EventCountIsLowerBound || sum.TasksOpen != 1 {
				b.Fatalf("incomplete repository summary: %+v", sum)
			}
		}
	})
}

func TestSQLiteAdapterRealServiceDecapodDBReadOnlySmoke(t *testing.T) {
	serviceRoot := "testdata/checkouts/service"
	dbPath := filepath.Join(serviceRoot, ".decapod", "data", "decapod.db")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("real service decapod.db not present on this host")
	}

	snap, err := New(serviceRoot).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("read real service decapod.db failed: %v", err)
	}
	if err := snap.Validate(); err != nil {
		t.Fatalf("real snapshot failed validation: %v", err)
	}
	if snap.Source.Mode != "local_sqlite" || !snap.Source.ReadOnly {
		t.Fatalf("unexpected source on real DB: %+v", snap.Source)
	}
	if snap.Summary.TasksTotal == 0 || len(snap.Events) == 0 || len(snap.Agents) == 0 {
		t.Fatalf("expected non-empty live engineering state from real decapod.db: %+v", snap.Summary)
	}

	t.Logf("Real read-only smoke test against %s PASSED: tasks=%d events=%d(shown=%d) agents=%d(active=%d) workspaces=%d proofs=%d knowledge=%d relations=%d",
		dbPath, snap.Summary.TasksTotal, snap.Summary.EventCount, len(snap.Events), len(snap.Agents), snap.Summary.ActiveAgents,
		len(snap.Workspaces), len(snap.Proofs), len(snap.Knowledge), len(snap.Relations))
}

func TestProofApplicabilityNeverBackfillsHeadOrPromotesUnboundEvidence(t *testing.T) {
	repoDir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repoDir, "a.txt"), []byte("commit A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "a.txt")
	runGit("commit", "-m", "commit A")
	shaA := runGit("rev-parse", "HEAD")

	dataDir := filepath.Join(repoDir, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, updated_at TEXT);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, last_verified_status TEXT, last_verified_at TEXT, last_verified_notes TEXT, proof_plan TEXT, candidate_sha TEXT);
		CREATE TABLE proof_events (event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT, candidate_sha TEXT);
		CREATE TABLE claims (id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT);
		CREATE TABLE health_cache (claim_id TEXT PRIMARY KEY, computed_state TEXT);
		CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, action_fingerprint TEXT, actor TEXT, ts TEXT, scope TEXT);

		INSERT INTO tasks VALUES ('t_bound', 'Bound verified task', 'done', 'high', '2026-12-05T00:00:00Z');
		INSERT INTO tasks VALUES ('t_unbound', 'Unbound pass task', 'done', 'high', '2026-12-05T00:00:00Z');
		INSERT INTO task_verification VALUES ('t_bound', 'pass', '2026-12-05T00:00:00Z', 'bound to A', '[]', ?);
		INSERT INTO task_verification VALUES ('t_unbound', 'pass', '2026-12-05T00:00:00Z', 'missing sha', '[]', '');
		INSERT INTO proof_events VALUES ('pe_bound', 'c1', '2026-12-05T00:00:00Z', 'cargo_test', 'pass', ?);
		INSERT INTO proof_events VALUES ('pe_unbound', 'c2', '2026-12-05T00:00:00Z', 'cargo_test', 'pass', '');
		INSERT INTO claims VALUES ('c_hc', 'Claim with health cache only', 'invariant', 'src/lib.rs', '2026-12-05T00:00:00Z');
		INSERT INTO health_cache VALUES ('c_hc', 'verified');
		INSERT INTO approvals VALUES ('app_1', 'fp_deploy', 'maintainer', '2026-12-05T00:00:00Z', 'deploy');
	`, shaA, shaA); err != nil {
		t.Fatal(err)
	}
	db.Close()

	snapA, err := New(repoDir).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("ReadSnapshot at A: %v", err)
	}
	if snapA.Summary.TasksVerifiedDone != 1 || snapA.Summary.TasksClaimedDone != 1 {
		t.Fatalf("at A expected 1 verified done + 1 claimed done, got %+v", snapA.Summary)
	}
	proofByID := map[string]struct{ Status, Recorded, Cand, Obs, App string; Bound bool }{}
	for _, p := range snapA.Proofs {
		proofByID[p.ID] = struct{ Status, Recorded, Cand, Obs, App string; Bound bool }{p.Status, p.RecordedStatus, p.CandidateSHA, p.ObservationHeadSHA, p.Applicability, p.CanonicalBound}
	}
	if got := proofByID["pe_bound"]; got.Status != "verified" || got.Cand != shaA || got.App != "current_verified" || !got.Bound {
		t.Fatalf("pe_bound at A unexpected: %+v", got)
	}
	if got := proofByID["pe_unbound"]; got.Status == "verified" || got.Cand != "" || got.Obs != shaA || got.App != "unknown_binding" || got.Bound {
		t.Fatalf("pe_unbound must NEVER backfill headSHA or claim verified: %+v", got)
	}
	if got := proofByID["verify:t_unbound"]; got.Status == "verified" || got.Cand != "" || got.App != "unknown_binding" {
		t.Fatalf("verify:t_unbound must NEVER backfill headSHA or claim verified: %+v", got)
	}
	if got := proofByID["claim:c_hc"]; got.Status == "verified" || got.Cand != "" || got.App != "health_cache_only" {
		t.Fatalf("health_cache claim must NEVER be promoted to verified: %+v", got)
	}
	if got := proofByID["approval:app_1"]; got.Status == "verified" || got.Recorded != "approved" || got.App != "approval_only" || got.Cand != "" {
		t.Fatalf("approval must NEVER be marked verified or backfilled with headSHA: %+v", got)
	}

	if err := os.WriteFile(filepath.Join(repoDir, "a.txt"), []byte("commit B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "a.txt")
	runGit("commit", "-m", "commit B")
	shaB := runGit("rev-parse", "HEAD")

	snapB, err := New(repoDir).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("ReadSnapshot at B: %v", err)
	}
	if snapB.Summary.TasksVerifiedDone != 0 || snapB.Summary.TasksClaimedDone != 2 {
		t.Fatalf("at B expected 0 verified done + 2 claimed/stale done, got %+v", snapB.Summary)
	}
	for _, p := range snapB.Proofs {
		if p.ID == "pe_bound" || p.ID == "verify:t_bound" {
			if p.Status != "stale" || p.Applicability != "historical_stale_head" || p.CandidateSHA != shaA || p.ObservationHeadSHA != shaB || p.CanonicalBound {
				t.Fatalf("%s after HEAD moved A->B must be historical_stale_head preserving shaA: %+v", p.ID, p)
			}
		}
	}
}

func TestIssue55AdversarialCandidateApplicabilityMatrix(t *testing.T) {
	repoDir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repoDir, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "main.go")
	runGit("commit", "-m", "initial")
	headSHA := runGit("rev-parse", "HEAD")
	treeSHA := runGit("rev-parse", "HEAD^{tree}")
	wrongTreeSHA := strings.Repeat("9", 40)
	baseSHA := strings.Repeat("5", 40)
	wrongBaseSHA := strings.Repeat("6", 40)
	repoName := filepath.Base(repoDir)

	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	govDoc := fmt.Sprintf(`{"base_sha":%q,"policy_revision":"pol-2026-v2","validation":{"task_id":"t_gov_contra","status":"failed"}}`, baseSHA)
	if err := os.WriteFile(filepath.Join(repoDir, ".decapod", "governance.json"), []byte(govDoc), 0o644); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(repoDir, ".decapod", "data", "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, revision INTEGER, lease_generation INTEGER, lease_expires_at TEXT, updated_at TEXT);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, verification_artifacts TEXT, last_verified_status TEXT, last_verified_at TEXT, last_verified_notes TEXT);
		CREATE TABLE proof_events (event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT, candidate_sha TEXT, receipt_id TEXT);
		CREATE TABLE claims (id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT);
		CREATE TABLE health_cache (claim_id TEXT PRIMARY KEY, computed_state TEXT, updated_at TEXT);
		CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, action_fingerprint TEXT, actor TEXT, ts TEXT, scope TEXT, expires_at TEXT);
		CREATE TABLE events (event_id TEXT PRIMARY KEY, seq INTEGER, ts TEXT, stream TEXT, subject_kind TEXT, subject_id TEXT, event_type TEXT, actor TEXT, payload TEXT);
	`); err != nil {
		t.Fatal(err)
	}

	insertTask := func(id string, rev, lg int) {
		if _, err := db.Exec(`INSERT INTO tasks VALUES (?, ?, 'done', 'high', ?, ?, '', '2026-12-11T00:00:00Z')`, id, id, rev, lg); err != nil {
			t.Fatal(err)
		}
	}
	insertVer := func(id, artifacts, status string) {
		if _, err := db.Exec(`INSERT INTO task_verification VALUES (?, ?, ?, '2026-12-11T00:00:00Z', ?)`, id, artifacts, status, "notes "+id); err != nil {
			t.Fatal(err)
		}
	}

	insertTask("t_valid", 3, 2)
	insertVer("t_valid", fmt.Sprintf(`[{"candidate_sha":%q,"tree_sha":%q,"base_sha":%q,"policy_revision":"pol-2026-v2","repo_scope":%q,"task_id":"t_valid","task_revision":3,"lease_generation":2,"receipt_id":"rcpt_real_01","custody_state":"active"}]`, headSHA, treeSHA, baseSHA, repoName), "pass")

	insertTask("t_tree", 1, 1)
	insertVer("t_tree", fmt.Sprintf(`[{"candidate_sha":%q,"tree_sha":%q,"receipt_id":"rcpt_tree"}]`, headSHA, wrongTreeSHA), "pass")

	insertTask("t_base", 1, 1)
	insertVer("t_base", fmt.Sprintf(`[{"candidate_sha":%q,"base_sha":%q,"receipt_id":"rcpt_base"}]`, headSHA, wrongBaseSHA), "pass")

	insertTask("t_policy", 1, 1)
	insertVer("t_policy", fmt.Sprintf(`[{"candidate_sha":%q,"policy_revision":"pol-old","receipt_id":"rcpt_pol"}]`, headSHA), "pass")

	insertTask("t_repo", 1, 1)
	insertVer("t_repo", fmt.Sprintf(`[{"candidate_sha":%q,"repo_scope":"DecapodLabs/foreign-repo","receipt_id":"rcpt_repo"}]`, headSHA), "pass")

	insertTask("t_wrong_task", 1, 1)
	insertVer("t_wrong_task", fmt.Sprintf(`[{"candidate_sha":%q,"task_id":"t_other","receipt_id":"rcpt_wt"}]`, headSHA), "pass")

	insertTask("t_rev_drift", 5, 1)
	insertVer("t_rev_drift", fmt.Sprintf(`[{"candidate_sha":%q,"task_revision":4,"receipt_id":"rcpt_rev"}]`, headSHA), "pass")

	insertTask("t_custody", 1, 2)
	insertVer("t_custody", fmt.Sprintf(`[{"candidate_sha":%q,"lease_generation":1,"custody_grant_id":"grant_old","receipt_id":"rcpt_cust"}]`, headSHA), "pass")

	insertTask("t_synth", 1, 1)
	insertVer("t_synth", fmt.Sprintf(`[{"candidate_sha":%q,"receipt_id":"synthetic_fake_001"}]`, headSHA), "pass")

	insertTask("t_gov_contra", 1, 1)
	insertVer("t_gov_contra", fmt.Sprintf(`[{"candidate_sha":%q,"receipt_id":"rcpt_gc"}]`, headSHA), "pass")

	insertTask("t_malformed", 1, 1)
	insertVer("t_malformed", `[{"candidate_sha":broken`, "pass")

	insertTask("t_failed", 1, 1)
	insertVer("t_failed", fmt.Sprintf(`[{"candidate_sha":%q,"receipt_id":"rcpt_fail"}]`, headSHA), "failed")

	if _, err := db.Exec(`
		INSERT INTO claims VALUES ('c_contra', 'Claim with pass+fail', 'check', 't_valid', '2026-12-11T00:00:00Z');
		INSERT INTO proof_events VALUES ('pe_pass', 'c_contra', '2026-12-11T00:01:00Z', 'ci', 'pass', ?, 'rcpt_pe_1');
		INSERT INTO proof_events VALUES ('pe_fail', 'c_contra', '2026-12-11T00:02:00Z', 'ci', 'fail', ?, 'rcpt_pe_2');
		INSERT INTO health_cache VALUES ('c_contra', 'healthy', '2026-12-11T00:01:30Z');
		INSERT INTO approvals VALUES ('app_expired', 'fp_1', 'human', '2026-12-01T00:00:00Z', 'deploy', '2026-12-02T00:00:00Z');
		INSERT INTO approvals VALUES ('app_revoked', 'fp_2', 'human', '2026-12-10T00:00:00Z', 'deploy', '2030-01-01T00:00:00Z');
		INSERT INTO events VALUES ('ev_rev', 1, '2026-12-11T00:00:00Z', 'policy', 'approval', 'app_revoked', 'approval.revoked', 'human', '{"approval_id":"app_revoked"}');
	`, headSHA, headSHA); err != nil {
		t.Fatal(err)
	}
	db.Close()

	snap, err := New(repoDir).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("ReadSnapshot: %v", err)
	}
	if snap.Source.HeadTreeSHA != treeSHA {
		t.Fatalf("expected observed head_tree_sha=%q, got %q", treeSHA, snap.Source.HeadTreeSHA)
	}
	if snap.Summary.TasksVerifiedDone != 1 {
		t.Fatalf("ONLY t_valid should count as TasksVerifiedDone, got %d (summary=%+v)", snap.Summary.TasksVerifiedDone, snap.Summary)
	}
	if snap.Summary.ProofsCurrentVerifiedCount != 1 {
		t.Fatalf("ONLY verify:t_valid should count as ProofsCurrentVerifiedCount, got %d (summary=%+v)", snap.Summary.ProofsCurrentVerifiedCount, snap.Summary)
	}

	proofByID := map[string]snapshot.Proof{}
	for _, p := range snap.Proofs {
		proofByID[p.ID] = p
	}
	if p := proofByID["verify:t_valid"]; !p.IsCurrentVerified() || p.TreeSHA != treeSHA || p.BaseSHA != baseSHA || p.PolicyRevision != "pol-2026-v2" || p.ReceiptID != "rcpt_real_01" || p.ObservedAt == "" {
		t.Fatalf("verify:t_valid unexpected: %+v", p)
	}
	wantApps := map[string]string{
		"verify:t_tree":        "mismatched_tree",
		"verify:t_base":        "mismatched_base",
		"verify:t_policy":      "mismatched_policy",
		"verify:t_repo":        "mismatched_repo",
		"verify:t_wrong_task":  "mismatched_task",
		"verify:t_rev_drift":   "mismatched_task",
		"verify:t_custody":     "custody_retired",
		"verify:t_synth":       "synthetic_receipt",
		"verify:t_gov_contra":  "contradictory",
		"verify:t_malformed":   "persistence_failed",
		"verify:t_failed":      "failed",
		"pe_pass":              "contradictory",
		"pe_fail":              "contradictory",
		"claim:c_contra":       "health_cache_only",
		"approval:app_expired": "approval_only",
		"approval:app_revoked": "approval_only",
	}
	for id, wantApp := range wantApps {
		p, ok := proofByID[id]
		if !ok {
			t.Fatalf("missing proof %s", id)
		}
		if p.Applicability != wantApp || p.CanonicalBound || p.IsCurrentVerified() {
			t.Fatalf("%s: expected applicability=%q canonical_bound=false, got %+v", id, wantApp, p)
		}
	}
	if p := proofByID["claim:c_contra"]; p.Disposition != "contradictory" || p.Status != "contradictory" {
		t.Fatalf("contradictory health_cache claim must preserve disposition=contradictory: %+v", p)
	}
	if p := proofByID["approval:app_expired"]; p.CustodyState != "expired" || p.Status != "stale" {
		t.Fatalf("expired approval must preserve custody_state=expired: %+v", p)
	}
	if p := proofByID["approval:app_revoked"]; p.CustodyState != "revoked" || p.Status != "denied" {
		t.Fatalf("revoked approval must preserve custody_state=revoked: %+v", p)
	}

	quick := New(repoDir).ReadQuickSummary(context.Background(), "repo", "Repo")
	if quick.ProofsFailedCount == 0 || quick.ProofsContradictoryCount == 0 || quick.HumanAttentionCount == 0 {
		t.Fatalf("ReadQuickSummary must count real failed/contradictory proofs without claims.status: %+v", quick)
	}
	if quick.Posture != "attention_required" {
		t.Fatalf("ReadQuickSummary with failed/contradictory proofs must be attention_required, got %q", quick.Posture)
	}

	if err := os.WriteFile(filepath.Join(repoDir, ".decapod", "governance.json"), []byte("{corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapCorrupt, err := New(repoDir).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("ReadSnapshot with corrupt governance.json: %v", err)
	}
	if snapCorrupt.Source.Freshness != "degraded" || !strings.Contains(snapCorrupt.Source.Notice, "governance.json") {
		t.Fatalf("corrupt governance.json must produce degraded freshness with notice: %+v", snapCorrupt.Source)
	}
}

func TestTaskVerificationMapCapDegradesFreshnessIssue55(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT);
		CREATE TABLE task_verification(todo_id TEXT PRIMARY KEY, last_verified_status TEXT, verification_artifacts TEXT);
		INSERT INTO tasks VALUES ('t_1', 'Task 1', 'done');
		WITH RECURSIVE ids(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM ids WHERE n <= 2001)
		  INSERT INTO task_verification SELECT 'tv_' || n, 'pass', '[]' FROM ids;
	`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	quick := NewWithDBPath(root, dbPath).ReadQuickSummary(context.Background(), "cap", "Cap")
	if quick.Freshness != "degraded" {
		t.Fatalf("exceeding 2000 task_verification rows must degrade Freshness instead of silently truncating, got %+v", quick)
	}
}

func TestSQLiteAdapter_ValidationConstellationCanonicalProjection(t *testing.T) {
	repoDir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repoDir, "seed.txt"), []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "seed.txt")
	runGit("commit", "-m", "v1")
	shaOld := runGit("rev-parse", "HEAD")

	if err := os.WriteFile(filepath.Join(repoDir, "seed.txt"), []byte("v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "seed.txt")
	runGit("commit", "-m", "v2")
	shaHead := runGit("rev-parse", "HEAD")
	treeHead := runGit("rev-parse", "HEAD^{tree}")

	dataDir := filepath.Join(repoDir, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	verArtValid := `[{"candidate_sha":"` + shaHead + `","tree_sha":"` + treeHead + `","base_sha":"` + shaOld + `","receipt_id":"rcpt_v2","task_revision":2,"lease_generation":1,"policy_revision":"policy:v1","producer":"go-test","environment":"darwin/arm64","coverage_scope":"internal/snapshot"}]`
	verArtStaleRev := `[{"candidate_sha":"` + shaHead + `","receipt_id":"rcpt_stale_rev","task_revision":1,"lease_generation":1}]`
	if _, err := db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, revision INTEGER, lease_generation INTEGER, updated_at TEXT);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, last_verified_status TEXT, last_verified_at TEXT, last_verified_notes TEXT, verification_artifacts TEXT);
		CREATE TABLE obligations (id TEXT PRIMARY KEY, intent_ref TEXT, risk_tier TEXT, required_proofs TEXT, status TEXT, created_at TEXT, updated_at TEXT);
		CREATE TABLE claims (id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT);
		CREATE TABLE proof_events (event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT, candidate_sha TEXT, receipt_id TEXT);
		CREATE TABLE health_cache (claim_id TEXT PRIMARY KEY, computed_state TEXT);
		CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, action_fingerprint TEXT, actor TEXT, ts TEXT, scope TEXT);

		INSERT INTO tasks VALUES ('t_ok', 'Current bound task', 'done', 'high', 2, 1, '2026-12-11T00:00:00Z');
		INSERT INTO tasks VALUES ('t_rev', 'Mutated task', 'done', 'high', 5, 1, '2026-12-11T00:00:00Z');
		INSERT INTO obligations VALUES ('obl_1', 'intent:v2', 'high', '["pe_wrong_sha","pe_missing"]', 'open', '2026-12-11T00:00:00Z', '2026-12-11T00:00:00Z');
		INSERT INTO claims VALUES ('c_skip', 'Skipped claim check', 'invariant', 't_ok', '2026-12-11T00:00:00Z');
		INSERT INTO health_cache VALUES ('c_skip', 'healthy');
		INSERT INTO approvals VALUES ('app_only', 'fp_1', 'human-lead', '2026-12-11T00:00:00Z', 'obl_1');
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO task_verification VALUES ('t_ok', 'passed', '2026-12-11T00:00:00Z', 'verified v2', ?)`, verArtValid); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO task_verification VALUES ('t_rev', 'passed', '2026-12-11T00:00:00Z', 'old rev', ?)`, verArtStaleRev); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO proof_events VALUES ('pe_wrong_sha', 'obl_1', '2026-12-11T00:00:00Z', 'ci', 'passed', ?, 'rcpt_old')`, shaOld); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO proof_events VALUES ('pe_skipped', 'c_skip', '2026-12-11T00:00:00Z', 'ci', 'skipped', ?, 'rcpt_skip')`, shaHead); err != nil {
		t.Fatal(err)
	}
	db.Close()

	snap, err := New(repoDir).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatalf("ReadSnapshot: %v", err)
	}
	vc := snap.ValidationConstellation
	if vc == nil {
		t.Fatal("expected ValidationConstellation from SQLite snapshot")
	}

	byEvidence := map[string]snapshot.ProofBinding{}
	for _, b := range vc.Bindings {
		k := b.Evidence.EvidenceID
		if k == "" {
			k = b.ID
		}
		byEvidence[k] = b
	}

	if got := byEvidence["verify:t_ok"]; got.Applicability != snapshot.ApplicabilityApplicable || got.Candidate.TreeSHA == "" || got.Evidence.ReceiptID != "rcpt_v2" {
		t.Fatalf("expected verify:t_ok applicable with tree_sha and receipt_id, got %+v", got)
	}
	if got := byEvidence["verify:t_rev"]; got.Applicability != snapshot.ApplicabilityStale || !got.PolicyCustody.RevisionMismatch {
		t.Fatalf("expected verify:t_rev stale due to task_revision mismatch, got %+v", got)
	}
	if got := byEvidence["pe_wrong_sha"]; got.Applicability != snapshot.ApplicabilityWrongCandidate {
		t.Fatalf("expected pe_wrong_sha wrong_candidate, got %+v", got)
	}
	if got := byEvidence["pe_skipped"]; got.Applicability != snapshot.ApplicabilitySkipped {
		t.Fatalf("expected pe_skipped skipped, got %+v", got)
	}
	if got := byEvidence["binding:missing:obl_1:pe_missing"]; got.Applicability != snapshot.ApplicabilityMissingBinding {
		t.Fatalf("expected pe_missing missing_binding, got %+v", got)
	}
	if len(vc.Separated.Approvals) != 1 || len(vc.Separated.HealthCache) != 1 || len(vc.Separated.ClaimDefinitions) != 1 {
		t.Fatalf("expected separated approvals/health_cache/claims, got %+v", vc.Separated)
	}
	if vc.Summary.ConservativeReadiness == "verified_current" {
		t.Fatalf("must never claim verified_current with wrong-SHA, missing, skipped, and stale bindings: %+v", vc.Summary)
	}
}
