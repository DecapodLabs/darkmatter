package sqliteadapter

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestWorkspaceCustodyReadbackAcrossHandoff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	future := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	past := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	_, err = db.Exec(`
		CREATE TABLE tasks(id TEXT PRIMARY KEY, title TEXT, status TEXT, owner TEXT, assigned_to TEXT,
			lease_generation INTEGER, lease_lifecycle TEXT, lease_expires_at TEXT);
		CREATE TABLE authoring_bindings(worktree_id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, branch TEXT,
			lease_generation INTEGER, updated_at TEXT);
		CREATE TABLE events(event_id TEXT PRIMARY KEY, seq INTEGER, ts TEXT, stream TEXT, subject_kind TEXT,
			subject_id TEXT, event_type TEXT, actor TEXT, payload TEXT);
		CREATE TABLE sessions(id TEXT PRIMARY KEY, title TEXT, actor TEXT, status TEXT, updated_at TEXT);
		INSERT INTO tasks VALUES
			('task_main','Main intent','in_progress','alpha','beta',2,'reclaimed',?),
			('task_unowned','Fallback owner only','in_progress','fallback','',3,'claimed',?),
			('task_expired','Expired','in_progress','old','old',1,'claimed',?),
			('task_conflict','Conflicting bindings','open','ambiguous','ambiguous',3,'extended',?),
			('task_legacy','Legacy lifecycle','in_progress','legacy','legacy',2,'',?);
		INSERT INTO authoring_bindings VALUES
			('wt_reused','task_main','beta','agent/beta/main',2,?),
			('wt_prior','task_main','alpha','agent/alpha/main',1,?),
			('wt_fallback','task_unowned','fallback','agent/fallback/task',3,?),
			('wt_expired','task_expired','old','agent/old/task',1,?),
			('wt_duplicate_a','task_conflict','ambiguous','agent/ambiguous/a',3,?),
			('wt_duplicate_b','task_conflict','ambiguous','agent/ambiguous/b',3,?),
			('wt_legacy','task_legacy','legacy','agent/legacy/task',2,?);
		INSERT INTO events VALUES
			('release-old',1,?,'workspace_lifecycle','task','task_main','authoring.release','operator',
			 '{"payload":{"worktree_id":"wt_reused","branch":"agent/alpha/main","lease_generation":1}}'),
			('not-a-custody-receipt',1,?,'policy','task','task_main','authoring.release','other',
			 '{"worktree_id":"wt_reused","lease_generation":2}');
		INSERT INTO sessions VALUES ('s1','Choose architecture','beta','active',?);
	`, future, future, past, future, future, future, past, past, past, past, past, past, past, past, future)
	if err != nil {
		t.Fatal(err)
	}
	reader := NewWithDBPath(filepath.Dir(path), path)
	read := func() (snapshot.Snapshot, map[string]snapshot.Workspace) {
		t.Helper()
		snap, err := reader.ReadSnapshot(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if snap.Source.Freshness != "live" {
			t.Fatalf("unexpectedly degraded snapshot: %+v", snap.Source)
		}
		index := make(map[string]snapshot.Workspace)
		for _, workspace := range snap.Workspaces {
			index[workspace.ID] = workspace
		}
		return snap, index
	}
	snap, workspaces := read()
	expected := map[string]string{
		"wt_reused": "matching_lease", "wt_prior": "superseded", "wt_fallback": "unconfirmed",
		"wt_expired": "expired", "wt_duplicate_a": "conflicting_bindings", "wt_duplicate_b": "conflicting_bindings",
		"wt_legacy": "unconfirmed", "session:s1": "session_only", "release:release-old": "released",
	}
	for id, state := range expected {
		if workspace := workspaces[id]; workspace.CustodyState != state {
			t.Errorf("%s: got %+v, want %s", id, workspace, state)
		}
	}
	if snap.Summary.ActiveWorkspaces != 1 || len(workspaces) != len(expected) {
		t.Fatalf("incorrect binding or receipt counts: %+v; workspaces=%+v", snap.Summary, workspaces)
	}
	if current := workspaces["wt_reused"]; current.LeaseGeneration != 2 || current.TaskLeaseGeneration != 2 || current.Owner != "beta" {
		t.Fatalf("current match lost recorded fence: %+v", current)
	}
	if old := workspaces["wt_prior"]; old.TaskLeaseAssignee != "beta" || old.LeaseExpiresAt != "" {
		t.Fatalf("superseded binding borrowed the new lease: %+v", old)
	}
	if release := workspaces["release:release-old"]; release.WorktreeID != "wt_reused" ||
		release.LeaseGeneration != 1 || release.Owner != "" || release.ReleaseActor != "operator" {
		t.Fatalf("historical release confused with a current owner: %+v", release)
	}
	agentBranches := make(map[string]string)
	for _, agent := range snap.Agents {
		agentBranches[agent.AgentID] = agent.WorkspaceBranch
	}
	if agentBranches["beta"] != "agent/beta/main" || agentBranches["fallback"] != "" || agentBranches["ambiguous"] != "" {
		t.Fatalf("agent branch joined to an unqualified binding: %+v", agentBranches)
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE tasks SET assigned_to='gamma', lease_generation=3 WHERE id='task_main';
		UPDATE authoring_bindings SET agent_id='gamma', lease_generation=3, branch='agent/gamma/main' WHERE worktree_id='wt_reused';`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	_, workspaces = read()
	if current := workspaces["wt_reused"]; current.CustodyState != "matching_lease" || current.Owner != "gamma" || current.LeaseGeneration != 3 {
		t.Fatalf("new binding after fenced handoff is incorrect: %+v", current)
	}
	if old := workspaces["release:release-old"]; old.LeaseGeneration != 1 || old.WorktreeID != "wt_reused" {
		t.Fatalf("historical receipt changed after handoff: %+v", old)
	}
}

func TestLegacyBindingWithoutFenceRemainsObservable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	date := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	if _, err := db.Exec(`
		CREATE TABLE tasks(id TEXT PRIMARY KEY, status TEXT, assigned_to TEXT, lease_expires_at TEXT);
		CREATE TABLE authoring_bindings(worktree_id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, branch TEXT, updated_at TEXT);
		INSERT INTO tasks VALUES ('task_old','in_progress','legacy',?);
		INSERT INTO authoring_bindings VALUES ('w_old','task_old','legacy','agent/legacy/work',?);
	`, date, date); err != nil {
		t.Fatal(err)
	}
	snap, err := NewWithDBPath(filepath.Dir(path), path).ReadSnapshot(context.Background())
	if err != nil || len(snap.Workspaces) != 1 || snap.Workspaces[0].CustodyState != "unconfirmed" || snap.Summary.ActiveWorkspaces != 0 {
		t.Fatalf("legacy binding should be present with unknown custody: err=%v workspaces=%+v", err, snap.Workspaces)
	}
}
