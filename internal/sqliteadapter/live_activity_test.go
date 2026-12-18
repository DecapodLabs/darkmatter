package sqliteadapter

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func createLiveActivityFixtureDB(t *testing.T, base time.Time) (string, string) {
	t.Helper()
	repoRoot := t.TempDir()
	dataDir := filepath.Join(repoRoot, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("mkdir data dir: %v", err)
	}
	dbPath := filepath.Join(dataDir, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	ts := func(d time.Duration) string { return base.Add(d).UTC().Format(time.RFC3339) }

	schema := `
		CREATE TABLE tasks (
			id TEXT PRIMARY KEY,
			title TEXT,
			description TEXT,
			status TEXT,
			priority TEXT,
			owner TEXT,
			assigned_to TEXT,
			lease_expires_at TEXT,
			lease_generation INTEGER,
			lease_lifecycle TEXT,
			intent_anchor TEXT,
			revision INTEGER,
			created_at TEXT,
			updated_at TEXT,
			completed_at TEXT
		);
		CREATE TABLE authoring_bindings (
			worktree_id TEXT PRIMARY KEY,
			task_id TEXT,
			agent_id TEXT,
			branch TEXT,
			lease_generation INTEGER,
			updated_at TEXT
		);
		CREATE TABLE agents (
			agent_id TEXT PRIMARY KEY,
			trust_level TEXT,
			last_seen TEXT,
			status TEXT,
			updated_at TEXT
		);
		CREATE TABLE events (
			event_id TEXT,
			seq INTEGER,
			ts TEXT,
			stream TEXT,
			subject_kind TEXT,
			subject_id TEXT,
			event_type TEXT,
			actor TEXT,
			payload TEXT
		);
		CREATE TABLE request_dedupe (
			request_id TEXT PRIMARY KEY,
			status TEXT,
			result_envelope TEXT,
			created_at TEXT
		);
		CREATE TABLE proof_events (
			event_id TEXT PRIMARY KEY,
			claim_id TEXT,
			ts TEXT,
			surface TEXT,
			result TEXT
		);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	stmts := []struct {
		q    string
		args []any
	}{
		{
			`INSERT INTO tasks VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			[]any{"task_alpha", "Harden read-only event timeline", "Strict read-only activity", "in_progress", "high", "worker-a", "worker-a", ts(30 * time.Minute), 2, "claimed", "intent:live-activity", 3, ts(-40 * time.Minute), ts(-5 * time.Minute), ""},
		},
		{
			`INSERT INTO tasks VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			[]any{"task_beta", "Verify action ledger receipts", "Receipt replay proof", "blocked", "high", "worker-b", "worker-b", ts(20 * time.Minute), 1, "claimed", "intent:action-ledger", 2, ts(-35 * time.Minute), ts(-6 * time.Minute), ""},
		},
		{
			`INSERT INTO authoring_bindings VALUES (?,?,?,?,?,?)`,
			[]any{"wt_alpha", "task_alpha", "worker-a", "agent/worker-a/task_alpha", 2, ts(-5 * time.Minute)},
		},
		{
			`INSERT INTO authoring_bindings VALUES (?,?,?,?,?,?)`,
			[]any{"wt_beta", "task_beta", "worker-b", "agent/worker-b/task_beta", 1, ts(-6 * time.Minute)},
		},
		{
			`INSERT INTO agents VALUES (?,?,?,?,?)`,
			[]any{"worker-a", "verified", ts(-2 * time.Minute), "active", ts(-2 * time.Minute)},
		},
		{
			`INSERT INTO agents VALUES (?,?,?,?,?)`,
			[]any{"worker-b", "verified", ts(-3 * time.Minute), "active", ts(-3 * time.Minute)},
		},
		{

			`INSERT INTO agents VALUES (?,?,?,?,?)`,
			[]any{"worker-unrecorded", "basic", ts(-1 * time.Minute), "active", ts(-1 * time.Minute)},
		},
		{
			`INSERT INTO events VALUES (?,?,?,?,?,?,?,?,?)`,
			[]any{"evt_1", 1, ts(-20 * time.Minute), "governance", "task", "task_alpha", "consultation.recorded", "worker-a", `{"summary":"Consulted core/DECAPOD boundary"}`},
		},
		{

			`INSERT INTO events VALUES (?,?,?,?,?,?,?,?,?)`,
			[]any{"evt_2", 1, ts(-18 * time.Minute), "work", "task", "task_beta", "task.blocked", "worker-b", `{"summary":"Blocked waiting for receipt schema"}`},
		},
		{
			`INSERT INTO events VALUES (?,?,?,?,?,?,?,?,?)`,
			[]any{"evt_3", 3, ts(-12 * time.Minute), "work", "task", "task_alpha", "task.handoff", "worker-a", `{"summary":"Handed off timeline verification to worker-b","target_agent":"worker-b"}`},
		},
		{

			`INSERT INTO request_dedupe VALUES (?,?,?,?)`,
			[]any{"action_admission_decision:rcpt_denied", "denied", `{"seq":1,"actor":"worker-b","task_id":"task_beta","action_state":"denied","admission_state":"denied","effect_outcome":"denied","causal_parent_id":"evt_2","idempotency_key":"idem-denied-1","custody_identity":"worker-b@wt_beta:gen1","receipt_ref":"dactyl:denied:1","receipt_version":"dactyl.receipt.v1","summary":"Denied unsafe mutation"}`, ts(-10 * time.Minute)},
		},
		{

			`INSERT INTO request_dedupe VALUES (?,?,?,?)`,
			[]any{"action_execution_witness:rcpt_completed", "completed", `{"seq":2,"actor":"worker-a","task_id":"task_alpha","action_state":"completed","admission_state":"admitted","effect_outcome":"completed","causal_parent_id":"evt_1","idempotency_key":"idem-completed-2","custody_identity":"worker-a@wt_alpha:gen2","receipt_ref":"dactyl:completed:2","receipt_version":"dactyl.receipt.v1","summary":"Completed read-only index scan"}`, ts(-8 * time.Minute)},
		},
		{

			`INSERT INTO request_dedupe VALUES (?,?,?,?)`,
			[]any{"action_reconcile_receipt:rcpt_timeout", "timeout", `{"seq":3,"actor":"worker-b","task_id":"task_beta","action_state":"admitted","admission_state":"admitted","effect_outcome":"unknown","causal_parent_id":"evt_3","idempotency_key":"idem-timeout-3","custody_identity":"worker-b@wt_beta:gen1","receipt_ref":"dactyl:timeout:3","receipt_version":"dactyl.receipt.v1","delayed_ms":12000,"timed_out":true,"summary":"Timed out after admission; outcome unknown"}`, ts(-6 * time.Minute)},
		},
		{

			`INSERT INTO request_dedupe VALUES (?,?,?,?)`,
			[]any{"action_execution_witness:rcpt_ooo", "completed", `{"seq":4,"actor":"worker-a","task_id":"task_alpha","action_state":"completed","admission_state":"admitted","effect_outcome":"completed","causal_parent_id":"action_execution_witness:rcpt_completed","idempotency_key":"idem-ooo-4","custody_identity":"worker-a@wt_alpha:gen2","receipt_ref":"dactyl:ooo:4","receipt_version":"dactyl.receipt.v1","delayed_ms":3500,"delivered_out_of_order":true,"summary":"Out-of-order witness receipt"}`, ts(-9 * time.Minute)},
		},
		{
			`INSERT INTO proof_events VALUES (?,?,?,?,?)`,
			[]any{"prf_ev_1", "task_alpha", ts(-4 * time.Minute), "go_test_race", "pass"},
		},
	}
	for _, st := range stmts {
		if _, err := db.Exec(st.q, st.args...); err != nil {
			t.Fatalf("exec %s: %v", st.q, err)
		}
	}
	return repoRoot, dbPath
}

func TestReadLiveActivityMultiAgentRestartFreezeAndReadOnly(t *testing.T) {
	base := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	repoRoot, dbPath := createLiveActivityFixtureDB(t, base)

	beforeBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("read db bytes: %v", err)
	}

	reader1 := New(repoRoot)
	resp1, err := reader1.ReadLiveActivity(context.Background(), snapshot.ActivityQuery{Now: base, Limit: 100})
	if err != nil {
		t.Fatalf("ReadLiveActivity initial: %v", err)
	}

	afterBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("read db bytes after: %v", err)
	}
	if !bytes.Equal(beforeBytes, afterBytes) {
		t.Fatalf("ReadLiveActivity mutated SQLite database bytes")
	}

	var foundUnknown bool
	for _, obj := range resp1.Objectives {
		if obj.AgentID == "worker-unrecorded" {
			foundUnknown = true
			if obj.ObjectiveStatus != "unknown" || obj.Objective != "unknown" {
				t.Fatalf("expected unknown objective for worker-unrecorded, got %+v", obj)
			}
		}
	}
	if !foundUnknown {
		t.Fatalf("expected worker-unrecorded in objectives: %+v", resp1.Objectives)
	}

	if resp1.Coverage.GapCount < 1 {
		t.Fatalf("expected sequence gap on stream work (1..3), got coverage=%+v", resp1.Coverage)
	}
	var sawDenied, sawCompleted, sawTimeoutUnknown, sawOOO bool
	for _, ev := range resp1.Events {
		if ev.ActionLedger == nil {
			continue
		}
		switch ev.RecordID {
		case "action_admission_decision:rcpt_denied":
			sawDenied = ev.ActionLedger.ActionState == "denied" && ev.ActionLedger.EffectOutcome == "denied"
		case "action_execution_witness:rcpt_completed":
			sawCompleted = ev.ActionLedger.ActionState == "completed" && ev.ActionLedger.EffectOutcome == "completed"
		case "action_reconcile_receipt:rcpt_timeout":
			sawTimeoutUnknown = ev.ActionLedger.ActionState == "admitted" && ev.ActionLedger.EffectOutcome == "unknown" && ev.ActionLedger.Interrupted
		case "action_execution_witness:rcpt_ooo":
			sawOOO = ev.ActionLedger.OutOfOrder
		}
	}
	if !sawDenied || !sawCompleted || !sawTimeoutUnknown || !sawOOO {
		t.Fatalf("replay fixture incomplete: denied=%v completed=%v timeout=%v ooo=%v",
			sawDenied, sawCompleted, sawTimeoutUnknown, sawOOO)
	}

	reader2 := New(repoRoot)
	resp2, err := reader2.ReadLiveActivity(context.Background(), snapshot.ActivityQuery{Now: base, Limit: 100})
	if err != nil {
		t.Fatalf("ReadLiveActivity after restart: %v", err)
	}
	if resp2.Source.SourceIdentity != resp1.Source.SourceIdentity || resp2.Window.SnapshotDigest != resp1.Window.SnapshotDigest {
		t.Fatalf("restart changed identity/digest: (%q,%q) vs (%q,%q)",
			resp1.Source.SourceIdentity, resp1.Window.SnapshotDigest,
			resp2.Source.SourceIdentity, resp2.Window.SnapshotDigest)
	}

	freezeAt := base.Add(-3 * time.Minute)
	frozenBefore, err := reader2.ReadLiveActivity(context.Background(), snapshot.ActivityQuery{Now: base, FreezeAt: freezeAt, Limit: 100})
	if err != nil {
		t.Fatalf("frozenBefore: %v", err)
	}
	resumeCursor := resp2.Window.ResumeCursor

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("reopen writable sqlite for live event injection: %v", err)
	}
	_, err = db.Exec(`INSERT INTO events VALUES (?,?,?,?,?,?,?,?,?)`,
		"evt_live_after_freeze", 4, base.Add(-1*time.Minute).Format(time.RFC3339),
		"work", "task", "task_beta", "task.unblocked", "worker-b",
		`{"summary":"Unblocked after receipt verification"}`)
	if err != nil {
		db.Close()
		t.Fatalf("insert live event: %v", err)
	}
	db.Close()

	frozenAfter, err := reader2.ReadLiveActivity(context.Background(), snapshot.ActivityQuery{Now: base.Add(2 * time.Minute), FreezeAt: freezeAt, Limit: 100})
	if err != nil {
		t.Fatalf("frozenAfter: %v", err)
	}
	if frozenAfter.Window.SnapshotDigest != frozenBefore.Window.SnapshotDigest || len(frozenAfter.Events) != len(frozenBefore.Events) {
		t.Fatalf("live SQLite write mutated frozen view: before=(%s,%d) after=(%s,%d)",
			frozenBefore.Window.SnapshotDigest, len(frozenBefore.Events),
			frozenAfter.Window.SnapshotDigest, len(frozenAfter.Events))
	}

	delta, err := reader2.ReadLiveActivity(context.Background(), snapshot.ActivityQuery{Now: base, Cursor: resumeCursor, Limit: 100})
	if err != nil {
		t.Fatalf("delta resume: %v", err)
	}
	if len(delta.Events) != 1 || delta.Events[0].RecordID != "evt_live_after_freeze" || delta.Events[0].ActivityKind != "blocked_transition" {
		t.Fatalf("expected 1 new blocked_transition event after resume cursor, got %+v", delta.Events)
	}
}
