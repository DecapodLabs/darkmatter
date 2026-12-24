package scene

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func createLogicalContractV1Schema(t *testing.T, dbPath string) *sql.DB {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatalf("mkdir db dir: %v", err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ddl := `
	CREATE TABLE repository_scope (
		repository_key TEXT PRIMARY KEY,
		version INTEGER NOT NULL DEFAULT 1,
		stable_id TEXT NOT NULL,
		provider TEXT NOT NULL DEFAULT 'local',
		owner_name TEXT NOT NULL DEFAULT '',
		owner_kind TEXT NOT NULL DEFAULT 'org',
		organization_id TEXT NOT NULL DEFAULT '',
		repository_name TEXT NOT NULL DEFAULT '',
		local_user TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE claims (
		id TEXT PRIMARY KEY,
		subject TEXT NOT NULL,
		kind TEXT NOT NULL,
		provenance TEXT,
		created_at TEXT NOT NULL
	);
	CREATE TABLE proof_events (
		event_id TEXT PRIMARY KEY,
		claim_id TEXT NOT NULL,
		ts TEXT NOT NULL,
		surface TEXT NOT NULL,
		result TEXT NOT NULL,
		sla_seconds INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE health_cache (
		claim_id TEXT PRIMARY KEY,
		computed_state TEXT NOT NULL,
		reason TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL
	);
	CREATE TABLE tasks (
		id TEXT PRIMARY KEY,
		hash TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		tags TEXT NOT NULL DEFAULT '',
		owner TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'open',
		created_at TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT '',
		parent_task_id TEXT NOT NULL DEFAULT '',
		priority TEXT NOT NULL DEFAULT 'medium',
		depends_on TEXT NOT NULL DEFAULT '',
		blocks TEXT NOT NULL DEFAULT '',
		component TEXT NOT NULL DEFAULT '',
		assigned_to TEXT NOT NULL DEFAULT '',
		lease_expires_at TEXT NOT NULL DEFAULT '',
		lease_generation INTEGER NOT NULL DEFAULT 0,
		lease_lifecycle TEXT NOT NULL DEFAULT '',
		intent_anchor TEXT NOT NULL DEFAULT '',
		revision INTEGER NOT NULL DEFAULT 1
	);
	CREATE TABLE task_dependencies (
		id TEXT PRIMARY KEY,
		task_id TEXT NOT NULL,
		depends_on_task_id TEXT NOT NULL,
		created_at TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE task_owners (
		id TEXT PRIMARY KEY,
		task_id TEXT NOT NULL,
		agent_id TEXT NOT NULL,
		claimed_at TEXT NOT NULL DEFAULT '',
		claim_type TEXT NOT NULL DEFAULT 'secondary'
	);
	CREATE TABLE task_verification (
		todo_id TEXT PRIMARY KEY,
		proof_plan TEXT NOT NULL DEFAULT '[]',
		verification_artifacts TEXT NOT NULL DEFAULT '[]',
		last_verified_at TEXT NOT NULL DEFAULT '',
		last_verified_status TEXT NOT NULL DEFAULT '',
		last_verified_notes TEXT NOT NULL DEFAULT '',
		verification_policy_days INTEGER NOT NULL DEFAULT 7,
		updated_at TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE authoring_bindings (
		worktree_id TEXT PRIMARY KEY,
		task_id TEXT NOT NULL,
		agent_id TEXT NOT NULL,
		lease_generation INTEGER NOT NULL DEFAULT 0,
		branch TEXT NOT NULL,
		repository_id TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT '',
		ownership_kind TEXT NOT NULL DEFAULT 'decapod_managed',
		external_ref TEXT
	);
	CREATE TABLE sessions (
		id TEXT PRIMARY KEY,
		tree_id TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'active',
		federation_node_id TEXT,
		created_at TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT '',
		completed_at TEXT,
		dir_path TEXT NOT NULL DEFAULT '',
		scope TEXT NOT NULL DEFAULT '',
		actor TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE decisions (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		question_id TEXT NOT NULL DEFAULT '',
		tree_id TEXT NOT NULL DEFAULT '',
		question_text TEXT NOT NULL DEFAULT '',
		chosen_value TEXT NOT NULL DEFAULT '',
		chosen_label TEXT NOT NULL DEFAULT '',
		rationale TEXT NOT NULL DEFAULT '',
		user_note TEXT NOT NULL DEFAULT '',
		federation_node_id TEXT,
		created_at TEXT NOT NULL DEFAULT '',
		actor TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE approvals (
		approval_id TEXT PRIMARY KEY,
		action_fingerprint TEXT NOT NULL,
		actor TEXT NOT NULL,
		ts TEXT NOT NULL,
		scope TEXT NOT NULL,
		expires_at TEXT
	);
	CREATE TABLE obligations (
		id TEXT PRIMARY KEY,
		intent_ref TEXT NOT NULL DEFAULT '',
		risk_tier TEXT NOT NULL DEFAULT 'medium',
		required_proofs TEXT NOT NULL DEFAULT '[]',
		state_commit_root TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'open',
		created_at TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT '',
		metadata TEXT NOT NULL DEFAULT '{}'
	);
	CREATE TABLE obligation_edges (
		edge_id TEXT PRIMARY KEY,
		from_id TEXT NOT NULL,
		to_id TEXT NOT NULL,
		kind TEXT NOT NULL DEFAULT 'depends_on',
		created_at TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE agents (
		agent_id TEXT PRIMARY KEY,
		trust_level TEXT NOT NULL DEFAULT 'basic',
		trust_granted_at TEXT,
		trust_granted_by TEXT NOT NULL DEFAULT 'system',
		last_seen TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		expertise_json TEXT NOT NULL DEFAULT '[]',
		category_claims_json TEXT NOT NULL DEFAULT '[]',
		updated_at TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE risk_zones (
		id TEXT PRIMARY KEY,
		zone_name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		required_trust_level TEXT NOT NULL DEFAULT 'basic',
		requires_approval INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE nodes (
		id TEXT PRIMARY KEY,
		node_type TEXT NOT NULL DEFAULT 'knowledge',
		status TEXT NOT NULL DEFAULT 'active',
		priority TEXT NOT NULL DEFAULT 'normal',
		confidence TEXT NOT NULL DEFAULT 'medium',
		title TEXT NOT NULL DEFAULT '',
		body TEXT NOT NULL DEFAULT '',
		scope TEXT NOT NULL DEFAULT 'repo',
		tags TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT '',
		effective_from TEXT,
		effective_to TEXT,
		dir_path TEXT NOT NULL DEFAULT '',
		actor TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE node_edges (
		id TEXT PRIMARY KEY,
		source_id TEXT NOT NULL,
		target_id TEXT NOT NULL,
		edge_type TEXT NOT NULL DEFAULT 'relates_to',
		metadata TEXT NOT NULL DEFAULT '{}',
		created_at TEXT NOT NULL DEFAULT '',
		actor TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE knowledge (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		provenance TEXT NOT NULL DEFAULT '',
		claim_id TEXT,
		tags TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT '',
		dir_path TEXT NOT NULL DEFAULT '',
		scope TEXT NOT NULL DEFAULT 'repo',
		status TEXT NOT NULL DEFAULT 'active',
		merge_key TEXT,
		supersedes_id TEXT,
		ttl_policy TEXT,
		expires_ts TEXT
	);
	CREATE TABLE events (
		event_id TEXT PRIMARY KEY,
		ts TEXT NOT NULL,
		seq INTEGER NOT NULL,
		stream TEXT NOT NULL,
		subject_kind TEXT NOT NULL DEFAULT '',
		subject_id TEXT NOT NULL DEFAULT '',
		event_type TEXT NOT NULL,
		payload TEXT NOT NULL DEFAULT '{}',
		actor TEXT NOT NULL DEFAULT 'decapod'
	);
	CREATE TABLE request_dedupe (
		request_id TEXT PRIMARY KEY,
		payload_hash TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'committed',
		commit_marker TEXT,
		result_envelope TEXT NOT NULL DEFAULT '{}',
		retry_after_ms_hint INTEGER,
		created_at TEXT NOT NULL DEFAULT ''
	);
	`
	if _, err := db.Exec(ddl); err != nil {
		t.Fatalf("exec ddl: %v", err)
	}
	return db
}

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

func findEntity(s Scene, kind, id string) *SceneEntity {
	for i := range s.Entities {
		if s.Entities[i].Key.Kind == kind && s.Entities[i].Key.ID == id {
			return &s.Entities[i]
		}
	}
	return nil
}

func hasFinding(s Scene, kind string) bool {
	for _, f := range s.Findings {
		if f.Kind == kind {
			return true
		}
	}
	return false
}

func hasFlag(flags []string, target string) bool {
	for _, f := range flags {
		if f == target {
			return true
		}
	}
	return false
}

func TestAdversarial_ClaimsSchemaAndMissingLegacyProvenance(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, ".decapod", "data", "decapod.db")
	db := createLogicalContractV1Schema(t, dbPath)
	mustExec(t, db, `INSERT INTO claims(id, subject, kind, provenance, created_at) VALUES
		('C-1', 'Auth boundary enforced', 'security', 'spec:SECURITY.md', '2026-04-01T10:00:00Z'),
		('C-legacy', 'Legacy invariant without provenance', 'invariant', '', '2025-12-01T08:00:00Z')`)
	db.Close()

	adapter := NewAdapterV2(root)
	scene, err := adapter.ReadScene(context.Background(), ReadOptions{RepoScope: "repo-a", ObservedAt: time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("ReadScene failed: %v", err)
	}

	c1 := findEntity(scene, "claim", "C-1")
	if c1 == nil || c1.Provenance.LegacyMissingProv {
		t.Fatalf("expected C-1 with valid provenance, got %+v", c1)
	}
	cLeg := findEntity(scene, "claim", "C-legacy")
	if cLeg == nil || !cLeg.Provenance.LegacyMissingProv || !hasFlag(cLeg.EpistemicFlags, "missing_provenance") {
		t.Fatalf("expected C-legacy flagged missing_provenance, got %+v", cLeg)
	}
	if !hasFinding(scene, "missing_legacy_provenance") {
		t.Fatalf("expected missing_legacy_provenance finding")
	}
}

func TestAdversarial_OverlappingIDsAcrossReposAndKinds(t *testing.T) {
	now := time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC)

	rootA := t.TempDir()
	dbA := createLogicalContractV1Schema(t, filepath.Join(rootA, ".decapod", "data", "decapod.db"))
	mustExec(t, dbA, `INSERT INTO tasks(id, title, status, revision, lease_generation) VALUES ('shared-001', 'Alpha Task', 'open', 1, 1)`)
	mustExec(t, dbA, `INSERT INTO claims(id, subject, kind, provenance, created_at) VALUES ('shared-001', 'Alpha Claim', 'invariant', 'spec:A', '2026-04-01T00:00:00Z')`)
	mustExec(t, dbA, `INSERT INTO nodes(id, node_type, title) VALUES ('shared-001', 'knowledge', 'Alpha Node')`)
	dbA.Close()

	rootB := t.TempDir()
	dbB := createLogicalContractV1Schema(t, filepath.Join(rootB, ".decapod", "data", "decapod.db"))
	mustExec(t, dbB, `INSERT INTO tasks(id, title, status, revision, lease_generation) VALUES ('shared-001', 'Beta Task', 'open', 2, 1)`)
	mustExec(t, dbB, `INSERT INTO claims(id, subject, kind, provenance, created_at) VALUES ('shared-001', 'Beta Claim', 'invariant', 'spec:B', '2026-04-01T00:00:00Z')`)
	dbB.Close()

	sceneA, err := NewAdapterV2(rootA).ReadScene(context.Background(), ReadOptions{RepoScope: "repo-alpha", ObservedAt: now})
	if err != nil {
		t.Fatalf("read repo A: %v", err)
	}
	sceneB, err := NewAdapterV2(rootB).ReadScene(context.Background(), ReadOptions{RepoScope: "repo-beta", ObservedAt: now})
	if err != nil {
		t.Fatalf("read repo B: %v", err)
	}

	composed := ComposeScenes([]Scene{sceneA, sceneB}, now)
	seenCID := map[string]bool{}
	for _, e := range composed.Entities {
		if seenCID[e.CanonicalID] {
			t.Fatalf("duplicate canonical ID detected: %s", e.CanonicalID)
		}
		seenCID[e.CanonicalID] = true
	}
	wantCIDs := []string{
		"repo-alpha::task::shared-001",
		"repo-alpha::claim::shared-001",
		"repo-alpha::federation_node::shared-001",
		"repo-beta::task::shared-001",
		"repo-beta::claim::shared-001",
	}
	for _, w := range wantCIDs {
		if !seenCID[w] {
			t.Fatalf("missing expected canonical entity %s; present=%v", w, seenCID)
		}
	}
	if !composed.CoordinatePolicy.CrossRepoAutoLinkForbidden {
		t.Fatalf("expected CrossRepoAutoLinkForbidden=true")
	}
}

func TestAdversarial_CustodyDependenciesAndSessionIsolation(t *testing.T) {
	root := t.TempDir()
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	mustExec(t, db, `INSERT INTO tasks(id, title, owner, assigned_to, depends_on, status, revision, lease_generation) VALUES
		('T-1', 'Primary task', 'authored-owner-label', '', 'T-2,T-future-999', 'open', 1, 1),
		('T-2', 'Resolved target', 'alice', 'agent-primary', '', 'in_progress', 1, 1)`)
	mustExec(t, db, `INSERT INTO task_dependencies(id, task_id, depends_on_task_id) VALUES ('td-1', 'T-1', 'T-2')`)
	mustExec(t, db, `INSERT INTO task_owners(id, task_id, agent_id, claimed_at, claim_type) VALUES
		('to-1', 'T-1', 'agent-secondary', '2026-04-01T00:00:00Z', 'secondary')`)
	mustExec(t, db, `INSERT INTO sessions(id, tree_id, title, status, actor) VALUES ('S-1', 'arch-tree', 'Architecture Review Session', 'active', 'human-1')`)
	mustExec(t, db, `INSERT INTO authoring_bindings(worktree_id, task_id, agent_id, lease_generation, branch) VALUES ('WT-1', 'T-2', 'agent-primary', 1, 'agent/primary/t2')`)
	db.Close()

	scene, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{RepoScope: "repo-a"})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}

	t1 := findEntity(scene, "task", "T-1")
	if t1 == nil || t1.TaskCustody == nil {
		t.Fatalf("missing T-1 custody details")
	}
	if t1.TaskCustody.PrimaryCustody != "" {
		t.Fatalf("DEFECT 5 REGRESSION: secondary owner or authored owner leaked into PrimaryCustody: %q", t1.TaskCustody.PrimaryCustody)
	}
	if t1.TaskCustody.AuthoredOwner != "authored-owner-label" {
		t.Fatalf("expected AuthoredOwner='authored-owner-label', got %q", t1.TaskCustody.AuthoredOwner)
	}
	if len(t1.TaskCustody.SecondaryOwners) != 1 || t1.TaskCustody.SecondaryOwners[0].AgentID != "agent-secondary" {
		t.Fatalf("expected secondary owner preserved, got %+v", t1.TaskCustody.SecondaryOwners)
	}
	if !hasFinding(scene, "secondary_owner_not_primary") {
		t.Fatalf("expected secondary_owner_not_primary finding")
	}

	if len(t1.TaskCustody.ResolvedDependencies) != 1 || t1.TaskCustody.ResolvedDependencies[0] != "T-2" {
		t.Fatalf("expected ResolvedDependencies=[T-2], got %v", t1.TaskCustody.ResolvedDependencies)
	}
	if len(t1.TaskCustody.UnresolvedAuthoredDependencies) != 1 || t1.TaskCustody.UnresolvedAuthoredDependencies[0] != "T-future-999" {
		t.Fatalf("expected UnresolvedAuthoredDependencies=[T-future-999], got %v", t1.TaskCustody.UnresolvedAuthoredDependencies)
	}
	var sawResolvedFK, sawUnresolvedAssertion bool
	for _, ed := range scene.Edges {
		if ed.FromKey.ID == "T-1" && ed.ToKey.ID == "T-2" && ed.Basis == BasisExplicitFK && ed.Resolved {
			sawResolvedFK = true
		}
		if ed.FromKey.ID == "T-1" && ed.ToKey.ID == "T-future-999" && ed.Basis == BasisRecordedAssertion && !ed.Resolved {
			sawUnresolvedAssertion = true
		}
	}
	if !sawResolvedFK || !sawUnresolvedAssertion {
		t.Fatalf("expected both resolved FK edge (%v) and unresolved assertion edge (%v)", sawResolvedFK, sawUnresolvedAssertion)
	}
	unresolvedStub := findEntity(scene, "task", "T-future-999")
	if unresolvedStub == nil || unresolvedStub.Coverage != CoverageMissing || unresolvedStub.EpistemicState != "unresolved" {
		t.Fatalf("expected missing unresolved target stub for T-future-999, got %+v", unresolvedStub)
	}

	sess := findEntity(scene, "decision_session", "S-1")
	if sess == nil {
		t.Fatalf("expected decision_session S-1")
	}
	if wsSess := findEntity(scene, "authoring_binding", "S-1"); wsSess != nil {
		t.Fatalf("DEFECT 4 REGRESSION: session projected into authoring_binding")
	}
	if wsSess2 := findEntity(scene, "authoring_binding", "session:S-1"); wsSess2 != nil {
		t.Fatalf("DEFECT 4 REGRESSION: session:S-1 projected into authoring_binding")
	}
}

func TestAdversarial_MismatchedCandidateRevisionAndLeaseFence(t *testing.T) {
	root := t.TempDir()
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	mustExec(t, db, `INSERT INTO tasks(id, title, status, assigned_to, revision, lease_generation) VALUES
		('T-fence', 'Fenced task', 'in_progress', 'agent-1', 5, 3)`)
	mustExec(t, db, `INSERT INTO authoring_bindings(worktree_id, task_id, agent_id, lease_generation, branch) VALUES
		('WT-stale', 'T-fence', 'agent-1', 1, 'agent/1/stale-lease')`)
	artifactsJSON := `[{"candidate_sha":"1111111111111111","tree_sha":"2222222222222222","receipt_id":"rcpt-01","task_revision":3,"lease_generation":1}]`
	mustExec(t, db, `INSERT INTO task_verification(todo_id, verification_artifacts, last_verified_status, updated_at) VALUES
		('T-fence', ?, 'passed', '2026-04-02T00:00:00Z')`, artifactsJSON)
	db.Close()

	scene, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{
		RepoScope:       "repo-a",
		ObservedHeadSHA: "9999999999999999",
	})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}

	ver := findEntity(scene, "task_verification", "T-fence")
	if ver == nil || ver.CandidateBinding == nil {
		t.Fatalf("missing verification entity/binding")
	}
	if ver.EpistemicState == "verified" {
		t.Fatalf("mismatched candidate/revision/lease MUST NOT report verified!")
	}
	if !ver.CandidateBinding.RevisionMismatch || !ver.CandidateBinding.LeaseMismatch {
		t.Fatalf("expected RevisionMismatch & LeaseMismatch true, got %+v", ver.CandidateBinding)
	}
	if ver.CandidateBinding.MatchesHeadSHA == nil || *ver.CandidateBinding.MatchesHeadSHA {
		t.Fatalf("expected MatchesHeadSHA=false")
	}
	if !hasFinding(scene, "candidate_sha_mismatch") || !hasFinding(scene, "task_revision_mismatch") || !hasFinding(scene, "lease_fence_mismatch") {
		t.Fatalf("expected candidate, revision, and lease mismatch findings; got %+v", scene.Findings)
	}

	wt := findEntity(scene, "authoring_binding", "WT-stale")
	if wt == nil || wt.EpistemicState != "mismatched_fence" || !hasFlag(wt.EpistemicFlags, "lease_fence_mismatch") {
		t.Fatalf("expected WT-stale flagged lease_fence_mismatch, got %+v", wt)
	}
}

func TestAdversarial_StreamsClockSkewAndDeletedGappedRowIDs(t *testing.T) {
	root := t.TempDir()
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))

	mustExec(t, db, `INSERT INTO events(event_id, ts, seq, stream, event_type, actor) VALUES
		('ev-t1', '2026-04-01T12:00:00Z', 1, 'todo', 'task.created', 'a1'),
		('ev-del-1', '2026-04-01T12:01:00Z', 90, 'todo', 'noise', 'a1'),
		('ev-del-2', '2026-04-01T12:02:00Z', 91, 'todo', 'noise', 'a1'),
		('ev-del-3', '2026-04-01T12:03:00Z', 92, 'todo', 'noise', 'a1'),
		('ev-del-4', '2026-04-01T12:04:00Z', 93, 'todo', 'noise', 'a1'),
		('ev-t2', '2026-04-01T11:30:00Z', 2, 'todo', 'task.claimed', 'a1'),
		('ev-t3', '2026-04-01T12:10:00Z', 3, 'todo', 'task.updated', 'a1'),
		('ev-v1', '2026-04-01T10:00:00Z', 1, 'verification', 'verify.start', 'v1'),
		('ev-v2', '2026-04-01T10:05:00Z', 2, 'verification', 'verify.done', 'v1')`)
	mustExec(t, db, `DELETE FROM events WHERE event_id LIKE 'ev-del-%'`)
	db.Close()

	scene, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{RepoScope: "repo-a"})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}

	var evCol *CollectionCoverage
	for i := range scene.Collections {
		if scene.Collections[i].Table == "events" {
			evCol = &scene.Collections[i]
		}
	}
	if evCol == nil || evCol.TotalRows != 5 || evCol.ReturnedRows != 5 {
		t.Fatalf("DEFECT 2 REGRESSION: expected exact TotalRows=5 (not MAX(rowid)), got %+v", evCol)
	}
	if len(scene.EventStreams) != 2 {
		t.Fatalf("expected 2 independent streams, got %d", len(scene.EventStreams))
	}

	var todoMeta, verMeta *EventStreamMeta
	for i := range scene.EventStreams {
		if scene.EventStreams[i].Stream == "todo" {
			todoMeta = &scene.EventStreams[i]
		} else if scene.EventStreams[i].Stream == "verification" {
			verMeta = &scene.EventStreams[i]
		}
	}
	if todoMeta == nil || todoMeta.TotalEvents != 3 || todoMeta.MinSeq != 1 || todoMeta.MaxSeq != 3 || !todoMeta.OutOfOrderClocks || !todoMeta.GappedRowIDs {
		t.Fatalf("unexpected todo stream meta: %+v", todoMeta)
	}
	if verMeta == nil || verMeta.TotalEvents != 2 || verMeta.MinSeq != 1 || verMeta.MaxSeq != 2 {
		t.Fatalf("unexpected verification stream meta: %+v", verMeta)
	}
	if !hasFinding(scene, "clock_skew_detected") {
		t.Fatalf("expected clock_skew_detected finding for out-of-order wall clock in todo stream")
	}

	var todoSeqs []int64
	for _, ev := range scene.Events {
		if ev.Stream == "todo" {
			todoSeqs = append(todoSeqs, ev.Seq)
		}
	}
	if len(todoSeqs) != 3 || todoSeqs[0] != 1 || todoSeqs[1] != 2 || todoSeqs[2] != 3 {
		t.Fatalf("events in stream todo not ordered by seq: %v", todoSeqs)
	}
}

func TestAdversarial_PartialTruncatedPages(t *testing.T) {
	root := t.TempDir()
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	for i := 1; i <= 12; i++ {
		mustExec(t, db, `INSERT INTO tasks(id, title, status) VALUES (?, ?, 'open')`,
			"T-"+string(rune('A'+i-1)), "Task "+string(rune('A'+i-1)))
	}
	db.Close()

	adapter := NewAdapterV2(root)
	p1, err := adapter.ReadScene(context.Background(), ReadOptions{RepoScope: "repo-a", Limit: 5, Offset: 0})
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	if p1.Source.Coverage != CoverageTruncated {
		t.Fatalf("expected Source.Coverage=truncated, got %s", p1.Source.Coverage)
	}
	if !hasFinding(p1, "truncated_collection") {
		t.Fatalf("expected truncated_collection finding")
	}
	var taskCol *CollectionCoverage
	for i := range p1.Collections {
		if p1.Collections[i].Table == "tasks" {
			taskCol = &p1.Collections[i]
		}
	}
	if taskCol == nil || taskCol.TotalRows != 12 || taskCol.ReturnedRows != 5 || !taskCol.Truncated || taskCol.NextCursor != "offset:5" {
		t.Fatalf("unexpected page 1 coverage: %+v", taskCol)
	}

	p3, err := adapter.ReadScene(context.Background(), ReadOptions{RepoScope: "repo-a", Limit: 5, Offset: 10})
	if err != nil {
		t.Fatalf("page 3: %v", err)
	}
	for _, c := range p3.Collections {
		if c.Table == "tasks" {
			if c.ReturnedRows != 2 || c.Truncated || c.Coverage != CoverageObserved {
				t.Fatalf("expected final page observed with 2 rows, got %+v", c)
			}
		}
	}
}

func TestAdversarial_RealGraphCyclesPreserved(t *testing.T) {
	root := t.TempDir()
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	mustExec(t, db, `INSERT INTO tasks(id, title) VALUES ('T-A','A'),('T-B','B'),('T-C','C')`)
	mustExec(t, db, `INSERT INTO task_dependencies(id, task_id, depends_on_task_id) VALUES
		('d1','T-A','T-B'),('d2','T-B','T-C'),('d3','T-C','T-A')`)
	mustExec(t, db, `INSERT INTO obligations(id, intent_ref) VALUES ('OB-1','i1'),('OB-2','i2')`)
	mustExec(t, db, `INSERT INTO obligation_edges(edge_id, from_id, to_id, kind) VALUES
		('oe1','OB-1','OB-2','depends_on'),('oe2','OB-2','OB-1','depends_on')`)
	mustExec(t, db, `INSERT INTO nodes(id, title) VALUES ('N-1','Node 1'),('N-2','Node 2')`)
	mustExec(t, db, `INSERT INTO node_edges(id, source_id, target_id, edge_type) VALUES
		('ne1','N-1','N-2','relates_to'),('ne2','N-2','N-1','relates_to')`)
	db.Close()

	scene, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{RepoScope: "repo-a"})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}
	if len(scene.Cycles) != 3 {
		t.Fatalf("expected 3 preserved graph cycles (task, obligation, node), got %d: %+v", len(scene.Cycles), scene.Cycles)
	}
	for _, id := range []string{"T-A", "T-B", "T-C"} {
		ent := findEntity(scene, "task", id)
		if ent == nil || !ent.InCycle {
			t.Fatalf("expected %s marked InCycle=true", id)
		}
	}
	if !hasFinding(scene, "cycle_detected") {
		t.Fatalf("expected cycle_detected finding")
	}
}

func TestAdversarial_ContradictionsRevocationsStaleCacheAndOrphans(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)

	govDir := filepath.Join(root, ".decapod")
	if err := os.MkdirAll(filepath.Join(govDir, "managed", "specs"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	govJSON := `{"schema_version":"1.1.0","validation":{"task_id":"T-1","candidate_sha":"aaaa1111","tree_sha":"bbbb2222","status":"failed","receipt_id":"val-fail-1"}}`
	if err := os.WriteFile(filepath.Join(govDir, "governance.json"), []byte(govJSON), 0o644); err != nil {
		t.Fatalf("write governance.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(govDir, "managed", "specs", "INTENT.md"), []byte("# Intent\n"), 0o644); err != nil {
		t.Fatalf("write INTENT.md: %v", err)
	}

	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	mustExec(t, db, `INSERT INTO tasks(id, title, status, revision, lease_generation) VALUES ('T-1', 'Conflicted Task', 'done', 1, 1)`)
	mustExec(t, db, `INSERT INTO task_verification(todo_id, verification_artifacts, last_verified_status, updated_at) VALUES
		('T-1', '[{"candidate_sha":"aaaa1111","task_revision":1,"lease_generation":1}]', 'passed', '2026-04-10T10:00:00Z')`)
	mustExec(t, db, `INSERT INTO claims(id, subject, kind, provenance, created_at) VALUES ('C-1', 'Proof claim', 'check', 'spec:VAL', '2026-04-01T00:00:00Z')`)
	mustExec(t, db, `INSERT INTO proof_events(event_id, claim_id, ts, surface, result) VALUES
		('pe-1', 'C-1', '2026-04-10T09:00:00Z', 'unit', 'pass'),
		('pe-2', 'C-1', '2026-04-10T11:00:00Z', 'ci', 'fail')`)

	mustExec(t, db, `INSERT INTO health_cache(claim_id, computed_state, reason, updated_at) VALUES
		('C-1', 'healthy', 'cached earlier', '2026-04-10T09:05:00Z')`)

	mustExec(t, db, `INSERT INTO approvals(approval_id, action_fingerprint, actor, ts, scope, expires_at) VALUES
		('APP-rev', 'fp-1', 'human', '2026-04-09T00:00:00Z', 'deploy', '2026-04-15T00:00:00Z'),
		('APP-exp', 'fp-2', 'human', '2026-04-01T00:00:00Z', 'deploy', '2026-04-05T00:00:00Z')`)

	mustExec(t, db, `INSERT INTO sessions(id, title) VALUES ('S-1', 'Decision Session')`)
	mustExec(t, db, `INSERT INTO decisions(id, session_id, question_text, chosen_label, actor, created_at) VALUES
		('DEC-rev', 'S-1', 'Use cache?', 'Yes', 'human', '2026-04-08T00:00:00Z')`)

	mustExec(t, db, `INSERT INTO authoring_bindings(worktree_id, task_id, agent_id, lease_generation, branch) VALUES
		('WT-orphan', 'T-deleted', 'agent-1', 1, 'agent/1/old')`)
	mustExec(t, db, `INSERT INTO events(event_id, ts, seq, stream, subject_kind, subject_id, event_type, actor) VALUES
		('ev-1', '2026-04-10T10:30:00Z', 1, 'policy', 'approval', 'APP-rev', 'approval.revoked', 'human'),
		('ev-2', '2026-04-10T10:35:00Z', 2, 'policy', 'decision', 'DEC-rev', 'decision.revoked', 'human'),
		('ev-3', '2026-04-10T10:40:00Z', 1, 'workspace_lifecycle', 'worktree', 'WT-gone', 'workspace.authoring.release', 'agent-1')`)
	db.Close()

	scene, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{
		RepoScope:       "repo-a",
		ObservedHeadSHA: "aaaa1111",
		ObservedAt:      now,
	})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}

	c1 := findEntity(scene, "claim", "C-1")
	if c1 == nil || c1.EpistemicState != "contradictory" || !hasFlag(c1.EpistemicFlags, "contradictory") {
		t.Fatalf("expected claim C-1 contradictory, got %+v", c1)
	}
	tv1 := findEntity(scene, "task_verification", "T-1")
	if tv1 == nil || tv1.EpistemicState != "contradictory" {
		t.Fatalf("expected task_verification T-1 contradictory due to governance.json failure, got %+v", tv1)
	}

	hc := findEntity(scene, "health_cache", "C-1")
	if hc == nil || hc.Authority != AuthorityDerivedCache || hc.Coverage != CoverageStale || hc.EpistemicState != "stale" {
		t.Fatalf("expected stale derived health_cache, got %+v", hc)
	}

	if appRev := findEntity(scene, "approval", "APP-rev"); appRev == nil || appRev.EpistemicState != "revoked" {
		t.Fatalf("expected APP-rev revoked, got %+v", appRev)
	}
	if appExp := findEntity(scene, "approval", "APP-exp"); appExp == nil || appExp.EpistemicState != "expired" {
		t.Fatalf("expected APP-exp expired, got %+v", appExp)
	}
	if decRev := findEntity(scene, "decision", "DEC-rev"); decRev == nil || decRev.EpistemicState != "revoked" {
		t.Fatalf("expected DEC-rev revoked, got %+v", decRev)
	}

	if orphTask := findEntity(scene, "task", "T-deleted"); orphTask == nil || orphTask.Coverage != CoverageMissing || orphTask.EpistemicState != "orphaned" {
		t.Fatalf("expected orphaned stub for T-deleted, got %+v", orphTask)
	}
	if orphWT := findEntity(scene, "authoring_binding", "WT-gone"); orphWT == nil || orphWT.Coverage != CoverageMissing || orphWT.EpistemicState != "orphaned" {
		t.Fatalf("expected orphaned stub for WT-gone, got %+v", orphWT)
	}

	for _, fk := range []string{"contradictory_evidence", "stale_cache", "revoked_approval", "expired_approval", "revoked_decision", "orphaned_reference"} {
		if !hasFinding(scene, fk) {
			t.Fatalf("missing expected finding %q", fk)
		}
	}
	if len(scene.NonDBArtifacts) < 2 {
		t.Fatalf("expected governance.json + INTENT.md in NonDBArtifacts, got %d", len(scene.NonDBArtifacts))
	}
}

func TestAdversarial_CrossTenantIsolationAndDeterministicReadOnly(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, ".decapod", "data", "decapod.db")
	db := createLogicalContractV1Schema(t, dbPath)
	mustExec(t, db, `INSERT INTO repository_scope(repository_key, stable_id, organization_id, repository_name) VALUES
		('org-alpha/secret-repo', 'st-1', 'org-alpha', 'secret-repo')`)
	mustExec(t, db, `INSERT INTO tasks(id, title, status) VALUES ('T-secret', 'Sensitive Task', 'open')`)
	mustExec(t, db, `INSERT INTO events(event_id, ts, seq, stream, event_type) VALUES ('ev-1', '2026-04-10T00:00:00Z', 1, 'todo', 'task.created')`)
	db.Close()

	beforeStat, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat before: %v", err)
	}

	now := time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)
	adapter := NewAdapterV2(root)

	denied, err := adapter.ReadScene(context.Background(), ReadOptions{
		TenantScope: "org-beta",
		ObservedAt:  now,
	})
	if err != nil {
		t.Fatalf("ReadScene denied returned error: %v", err)
	}
	if denied.Source.Coverage != CoverageDenied || len(denied.Entities) != 0 || len(denied.Events) != 0 || !hasFinding(denied, "tenant_scope_denied") {
		t.Fatalf("CROSS-TENANT ISOLATION VIOLATION: got coverage=%s entities=%d events=%d findings=%+v",
			denied.Source.Coverage, len(denied.Entities), len(denied.Events), denied.Findings)
	}

	s1, err := adapter.ReadScene(context.Background(), ReadOptions{
		TenantScope:       "org-alpha",
		AllowedRepoScopes: []string{"org-alpha/secret-repo"},
		ObservedAt:        now,
	})
	if err != nil {
		t.Fatalf("authorized read 1: %v", err)
	}
	s2, err := adapter.ReadScene(context.Background(), ReadOptions{
		TenantScope:       "org-alpha",
		AllowedRepoScopes: []string{"org-alpha/secret-repo"},
		ObservedAt:        now,
	})
	if err != nil {
		t.Fatalf("authorized read 2: %v", err)
	}

	b1, _ := json.Marshal(s1)
	b2, _ := json.Marshal(s2)
	if string(b1) != string(b2) {
		t.Fatalf("non-deterministic scene JSON output across identical reads")
	}

	if len(s1.DerivedAggregates) == 0 {
		t.Fatalf("expected explicit derived aggregates")
	}
	for _, agg := range s1.DerivedAggregates {
		if !agg.IsDerivedAggregate || agg.Authority != AuthorityDerivedCache || agg.Disclaimer == "" {
			t.Fatalf("derived aggregate missing explicit derived marking: %+v", agg)
		}
	}
	for _, e := range s1.Entities {
		if e.Coordinates.LayoutVersion != LayoutVersion {
			t.Fatalf("missing layout version on %s", e.CanonicalID)
		}
		for _, v := range []float64{e.Coordinates.X, e.Coordinates.Y, e.Coordinates.Z, e.Coordinates.Radius} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("non-finite coordinate on %s: %+v", e.CanonicalID, e.Coordinates)
			}
		}
	}

	afterStat, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat after: %v", err)
	}
	if beforeStat.Size() != afterStat.Size() || !beforeStat.ModTime().Equal(afterStat.ModTime()) {
		t.Fatalf("read-only violation: DB file mutated during ReadScene")
	}
	if _, err := os.Stat(dbPath + "-wal"); err == nil {
		t.Fatalf("read-only violation: unexpected -wal created")
	}
}

func TestAdversarial_MultigraphWitnessesObligationsAndKnowledgeCycles(t *testing.T) {
	root := t.TempDir()
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	mustExec(t, db, `INSERT INTO agents(agent_id, trust_level, status) VALUES ('agent-1', 'verified', 'active')`)
	mustExec(t, db, `INSERT INTO tasks(id, title, assigned_to, status, revision, lease_generation) VALUES ('T-1', 'Core Engine', 'agent-1', 'in_progress', 2, 1)`)
	mustExec(t, db, `INSERT INTO task_owners(id, task_id, agent_id, claim_type) VALUES ('to-1', 'T-1', 'agent-1', 'secondary')`)
	mustExec(t, db, `INSERT INTO obligations(id, intent_ref, risk_tier, state_commit_root, status) VALUES ('OB-1', 'intent:58', 'high', 'deadbeef0001', 'open')`)
	mustExec(t, db, `INSERT INTO request_dedupe(request_id, status, result_envelope, created_at) VALUES
		('action_execution_witness:w1', 'committed', '{"task_id":"T-1","effect":"merge_guard"}', '2026-04-10T01:00:00Z')`)
	mustExec(t, db, `INSERT INTO knowledge(id, title, content, provenance, supersedes_id, created_at) VALUES
		('K-1', 'Note 1', 'Alpha', 'doc:1', 'K-2', '2026-04-01T00:00:00Z'),
		('K-2', 'Note 2', 'Beta', 'doc:2', 'K-1', '2026-04-02T00:00:00Z')`)
	db.Close()

	scene, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{
		RepoScope:       "repo-a",
		ObservedHeadSHA: "deadbeef0001",
		ObservedAt:      time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}

	pairCount := 0
	var sawWitness bool
	for _, ed := range scene.Edges {
		if ed.FromKey.Kind == "agent" && ed.FromKey.ID == "agent-1" && ed.ToKey.Kind == "task" && ed.ToKey.ID == "T-1" {
			pairCount++
		}
		if ed.Basis == BasisWitnessedEffect && ed.ToKey.ID == "T-1" {
			sawWitness = true
		}
	}
	if pairCount != 2 {
		t.Fatalf("expected 2 parallel multigraph edges between agent-1 and T-1, got %d", pairCount)
	}
	if !sawWitness {
		t.Fatalf("expected BasisWitnessedEffect edge from action_execution_witness to T-1")
	}

	ob := findEntity(scene, "obligation", "OB-1")
	if ob == nil || ob.CandidateBinding == nil || ob.CandidateBinding.BindingSource != "obligation.state_commit_root" || ob.CandidateBinding.MatchesHeadSHA == nil || !*ob.CandidateBinding.MatchesHeadSHA {
		t.Fatalf("expected obligation bound via state_commit_root matching HEAD, got %+v", ob)
	}

	if len(scene.Cycles) != 1 || scene.Cycles[0].Domain != "knowledge_supersession" {
		t.Fatalf("expected knowledge_supersession cycle preserved, got %+v", scene.Cycles)
	}
}

func TestActionWitnessVsRequestDedupeSeparation(t *testing.T) {
	root := t.TempDir()
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	mustExec(t, db, `INSERT INTO tasks(id, title, assigned_to, status, revision, lease_generation) VALUES ('T-14', 'Custody task', 'agent-1', 'in_progress', 1, 1)`)
	mustExec(t, db, `INSERT INTO request_dedupe(request_id, status, result_envelope, created_at) VALUES
		('action_execution_witness:w14', 'committed', '{"task_id":"T-14","action":"apply_patch"}', '2026-04-10T01:00:00Z'),
		('request_dedupe:ack14', 'acknowledged', '{"task_id":"T-14","action":"submit"}', '2026-04-10T01:01:00Z'),
		('action_reconcile_receipt:ack_only', 'acknowledged', '{"task_id":"T-14","acknowledgement_only":true}', '2026-04-10T01:02:00Z')`)
	db.Close()

	s, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{
		RepoScope:       "repo-14",
		ObservedHeadSHA: "deadbeef0014",
		ObservedAt:      time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}

	w := findEntity(s, "action_witness", "action_execution_witness:w14")
	if w == nil {
		t.Fatalf("expected authorized action_witness entity")
	}
	if got, _ := w.Fields["is_request_dedupe"].(bool); got {
		t.Fatalf("authorized action_witness must have is_request_dedupe=false")
	}

	ack1 := findEntity(s, "request_dedupe", "request_dedupe:ack14")
	if ack1 == nil {
		t.Fatalf("expected request_dedupe entity for request_dedupe:ack14")
	}
	if findEntity(s, "action_witness", "request_dedupe:ack14") != nil {
		t.Fatalf("request_dedupe:ack14 must NEVER be projected as action_witness")
	}
	if got, _ := ack1.Fields["is_request_dedupe"].(bool); !got {
		t.Fatalf("request_dedupe:ack14 must have is_request_dedupe=true")
	}

	ack2 := findEntity(s, "request_dedupe", "action_reconcile_receipt:ack_only")
	if ack2 == nil {
		t.Fatalf("expected acknowledgement_only row projected as request_dedupe")
	}
	if findEntity(s, "action_witness", "action_reconcile_receipt:ack_only") != nil {
		t.Fatalf("acknowledgement_only row must NEVER be projected as action_witness")
	}

	for _, ed := range s.Edges {
		if ed.FromKey.ID == "request_dedupe:ack14" || ed.FromKey.ID == "action_reconcile_receipt:ack_only" {
			t.Fatalf("request_dedupe acknowledgement must NOT emit witnessed_effect_on_task edge: %+v", ed)
		}
	}
}

func TestAdversarial_Explicit36TableCoverageAndExclusions(t *testing.T) {
	root := t.TempDir()
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	mustExec(t, db, `CREATE TABLE audit_log (id TEXT PRIMARY KEY, action TEXT)`)
	mustExec(t, db, `INSERT INTO audit_log(id, action) VALUES ('a1', 'check')`)
	db.Close()

	s, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{
		RepoScope:  "repo-36",
		ObservedAt: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}
	if len(LogicalStorageTableInventory) != 36 || s.LogicalContract.TableCount != 36 {
		t.Fatalf("expected 36 logical storage contract tables, got inventory=%d contract=%d", len(LogicalStorageTableInventory), s.LogicalContract.TableCount)
	}
	if len(s.Collections) < 36 {
		t.Fatalf("expected all 36 tables explicitly disclosed in Collections, got %d", len(s.Collections))
	}
	byTable := map[string]CollectionCoverage{}
	for _, c := range s.Collections {
		byTable[c.Table] = c
	}
	if c, ok := byTable["workspace_leases"]; !ok || c.Coverage != CoverageExcluded {
		t.Fatalf("expected workspace_leases explicitly excluded, got %+v", c)
	}
	if c, ok := byTable["audit_log"]; !ok || c.Coverage != CoverageObserved || c.TotalRows != 1 {
		t.Fatalf("expected metadata-observed audit_log with 1 row, got %+v", c)
	}
	if c, ok := byTable["policy_rules"]; !ok || c.Coverage != CoverageMissing {
		t.Fatalf("expected absent contract table policy_rules explicitly disclosed as missing, got %+v", c)
	}
}

func TestSupervisoryContract_CanonicalParseAndDisplayPosture(t *testing.T) {
	fix := FixtureScene()
	env := FixtureSupervisoryEnvelope(fix)

	raw, err := json.Marshal(env.Projection)
	if err != nil {
		t.Fatalf("marshal projection: %v", err)
	}
	parsed, err := ParseSupervisoryProjection(raw)
	if err != nil {
		t.Fatalf("ParseSupervisoryProjection(raw): %v", err)
	}
	if parsed.SchemaVersion != ObserveSchemaVersion || parsed.ProjectionSchemaVersion != SupervisorySchemaVersion || !parsed.ReadOnly || !parsed.Baseline.IsObservationBaselineOnly {
		t.Fatalf("unexpected parsed projection flags: schema=%q proj=%q baseline=%+v", parsed.SchemaVersion, parsed.ProjectionSchemaVersion, parsed.Baseline)
	}

	rpcWrapped := append([]byte(`{"status":"ok","result":`), append(raw, '}')...)
	parsedRPC, err := ParseSupervisoryProjection(rpcWrapped)
	if err != nil || parsedRPC.SchemaVersion != ObserveSchemaVersion || parsedRPC.ProjectionSchemaVersion != SupervisorySchemaVersion {
		t.Fatalf("ParseSupervisoryProjection(rpc): %v", err)
	}

	badJSON := strings.ReplaceAll(string(raw), `"is_observation_baseline_only":true`, `"is_observation_baseline_only":false`)
	if _, err := ParseSupervisoryProjection([]byte(badJSON)); err == nil {
		t.Fatalf("expected ParseSupervisoryProjection to reject is_observation_baseline_only=false")
	}

	postureExc := DeriveSupervisoryDisplayPosture(parsed)
	if postureExc.Posture != "actionable_exception" || postureExc.ActionableHumanCount != 1 || postureExc.InvalidatedProofCount != 1 {
		t.Fatalf("expected actionable_exception posture, got %+v", postureExc)
	}

	markers := ProjectSupervisoryOntoScene(fix, parsed)
	if len(markers) < 3 {
		t.Fatalf("expected spatial markers for human dep, proof, decision, and obligation; got %+v", markers)
	}
	var sawHumanDep bool
	for _, m := range markers {
		if m.MarkerKind == "actionable_human_dependency" && m.RequiresHuman && m.CanonicalID == fix.Source.RepoScope+"::task::T-scene" {
			sawHumanDep = true
		}
	}
	if !sawHumanDep {
		t.Fatalf("expected actionable_human_dependency marker projected onto T-scene, got %+v", markers)
	}

	quietProj := parsed
	quietProj.ActionableHumanDependencies = []ActionableHumanDependency{}
	quietProj.AssumptionProofDelta = AssumptionProofDelta{}
	quietProj.IntentConstraintDelta.ObligationsDelta = nil
	quietProj.EpistemicSummary.Unknowns = nil
	postureQuiet := DeriveSupervisoryDisplayPosture(quietProj)
	if postureQuiet.Posture != "quiet_verified_evolution" || postureQuiet.ActionableHumanCount != 0 {
		t.Fatalf("expected quiet_verified_evolution, got %+v", postureQuiet)
	}

	partialProj := quietProj
	partialProj.Baseline.Completeness = HistoryPartial
	if p := DeriveSupervisoryDisplayPosture(partialProj); p.Posture != "incomplete_observation" {
		t.Fatalf("expected incomplete_observation for partial baseline, got %+v", p)
	}

	unavailProj := quietProj
	unavailProj.Baseline.Completeness = HistoryUnavailable
	unavailProj.Baseline.ResolutionStatus = BaselineUnavailable
	if p := DeriveSupervisoryDisplayPosture(unavailProj); p.Posture != "incomplete_observation" {
		t.Fatalf("expected incomplete_observation for unavailable baseline, got %+v", p)
	}

	rawPosture, _ := json.Marshal(postureExc)
	if strings.Contains(strings.ToLower(string(rawPosture)+string(raw)), "urgency_score") {
		t.Fatalf("PROHIBITED urgency_score leaked into supervisory output")
	}
}

func TestSupervisoryConsumer_UnsupportedDecapodReleaseAndUnavailableDegradation(t *testing.T) {
	ctx := context.Background()
	repoRoot := t.TempDir()

	unavail := FetchSupervisoryProjection(ctx, "", repoRoot, "repo-a", SupervisoryReentryQuery{BaselineRef: "HEAD~1"})
	if unavail.Availability != "unavailable" || unavail.Projection.Baseline.Completeness != HistoryUnavailable || !unavail.Projection.Baseline.IsObservationBaselineOnly || len(unavail.Projection.EpistemicSummary.Unknowns) == 0 {
		t.Fatalf("expected explicit unavailable envelope, got %+v", unavail)
	}

	oldBin := filepath.Join(t.TempDir(), "decapod-old")
	if err := os.WriteFile(oldBin, []byte("#!/bin/sh\necho \"error: unrecognized subcommand 'observe'\" >&2\nexit 2\n"), 0o755); err != nil {
		t.Fatalf("write fake old decapod: %v", err)
	}
	unsup := FetchSupervisoryProjection(ctx, oldBin, repoRoot, "repo-a", SupervisoryReentryQuery{BaselineRef: "HEAD~1"})
	if unsup.Availability != "unsupported_decapod_release" || unsup.Projection.Baseline.Completeness != HistoryUnavailable || len(unsup.Projection.EpistemicSummary.Unknowns) == 0 {
		t.Fatalf("expected explicit unsupported_decapod_release envelope, got %+v", unsup)
	}

	fix := FixtureScene()
	fixEnv := FixtureSupervisoryEnvelope(fix)
	rawFix, _ := json.Marshal(fixEnv.Projection)
	payloadFile := filepath.Join(t.TempDir(), "supervisory.json")
	if err := os.WriteFile(payloadFile, rawFix, 0o644); err != nil {
		t.Fatalf("write payload: %v", err)
	}
	goodBin := filepath.Join(t.TempDir(), "decapod-new")
	if err := os.WriteFile(goodBin, []byte("#!/bin/sh\nwhile IFS= read -r line || [ -n \"$line\" ]; do printf '%s\\n' \"$line\"; done < \""+payloadFile+"\"\n"), 0o755); err != nil {
		t.Fatalf("write fake new decapod: %v", err)
	}
	okEnv := FetchSupervisoryProjection(ctx, goodBin, repoRoot, fix.Source.RepoScope, SupervisoryReentryQuery{BaselineRef: "11112222"})
	if okEnv.Availability != "available" || okEnv.Projection.SchemaVersion != ObserveSchemaVersion || okEnv.Projection.ProjectionSchemaVersion != SupervisorySchemaVersion || len(okEnv.Projection.ActionableHumanDependencies) != 1 {
		t.Fatalf("expected available canonical projection, got %+v", okEnv)
	}
}

func TestSupervisoryContract_LivePR2320WireEnvelope(t *testing.T) {
	pr2320RPC := `{
		"id": "01M9CGPJBB6R1JK1PE0R4G3VS4",
		"success": true,
		"receipt": { "op": "observe.supervisory" },
		"result": {
			"actionable_human_dependencies": [],
			"actionable_human_dependencies_pagination": { "has_more": false, "limit": 64, "offset": 0, "returned": 0, "total": 0 },
			"assumption_proof_delta": {},
			"authoritative": false,
			"baseline": {
				"baseline_ref": "3345bc449eb79cb4acc1a0053155733667813084",
				"completeness": "complete",
				"is_observation_baseline_only": true,
				"observed_max_event_seq": 3,
				"observed_min_event_seq": 1,
				"resolution_status": "resolved",
				"resolved_baseline_commit": "3345bc449eb79cb4acc1a0053155733667813084"
			},
			"epistemic_summary": {
				"observed_recorded_facts": [
					{
						"code": "baseline_git_resolved",
						"epistemic_class": "observed_recorded_fact",
						"relation_basis": "recorded_causal_or_contract",
						"source_ref": "git:3345bc449eb79cb4acc1a0053155733667813084",
						"summary": "Resolved prior observation baseline commit (observation baseline only; does not imply human approval)."
					}
				]
			},
			"intent_constraint_delta": {
				"baseline_instruction_revision": "intent_seq:3",
				"current_instruction_revision": "intent_seq:3",
				"current_refined_intent": "Add strictly read-only observe.supervisory projection",
				"intent_changed": true,
				"intent_id": "intent:run_01M9CSUPERVISORY2053",
				"originating_intent_immutable": "Advance Supervisory Re-entry",
				"originating_request_preserved": false
			},
			"material_decisions": [],
			"material_decisions_pagination": { "has_more": false, "limit": 64, "offset": 0, "returned": 0, "total": 0 },
			"no_fabricated_causal_links": true,
			"no_human_cli_instructions": true,
			"non_human_work_summary": {
				"autonomous_in_progress_count": 0,
				"autonomous_repair_possible_count": 0,
				"blocked_on_admitted_work_count": 0,
				"deduplicated_count": 0,
				"eligible_completion_count": 0,
				"external_effect_unknown_count": 0,
				"stale_or_failed_evidence_count": 0,
				"suppressed_routine_admin_count": 0,
				"verification_pending_count": 0
			},
			"projection_schema_version": "decapod.observe-supervisory.v1",
			"read_only": true,
			"schema_version": "decapod.observe.v1",
			"snapshot": {
				"schema_version": "decapod.observe.v1",
				"snapshot_id": "sha256:e42da5e553453f14efd92d15259ded8944ba3db29cfc3ead4a7f2436bf036a07",
				"observed_at": "1796790247Z",
				"read_only": true,
				"authoritative": false
			}
		}
	}`

	proj, err := ParseSupervisoryProjection([]byte(pr2320RPC))
	if err != nil {
		t.Fatalf("ParseSupervisoryProjection(PR #2320 RPC): %v", err)
	}
	if proj.SchemaVersion != ObserveSchemaVersion || proj.ProjectionSchemaVersion != SupervisorySchemaVersion {
		t.Fatalf("unexpected wire versions: schema=%q proj=%q", proj.SchemaVersion, proj.ProjectionSchemaVersion)
	}
	if !proj.Baseline.IsObservationBaselineOnly || proj.Baseline.Completeness != HistoryComplete || proj.Baseline.ResolutionStatus != BaselineResolved {
		t.Fatalf("unexpected baseline fields: %+v", proj.Baseline)
	}
	if proj.IntentConstraintDelta.IntentID != "intent:run_01M9CSUPERVISORY2053" || len(proj.EpistemicSummary.ObservedRecordedFacts) != 1 {
		t.Fatalf("unexpected decoded supervisory body: intent=%+v facts=%d", proj.IntentConstraintDelta, len(proj.EpistemicSummary.ObservedRecordedFacts))
	}
	if posture := DeriveSupervisoryDisplayPosture(proj); posture.Posture != "quiet_verified_evolution" {
		t.Fatalf("expected quiet_verified_evolution for PR #2320 baseline-resolved payload, got %+v", posture)
	}

	badProjVer := strings.ReplaceAll(pr2320RPC, `"decapod.observe-supervisory.v1"`, `"decapod.observe-other.v1"`)
	if _, err := ParseSupervisoryProjection([]byte(badProjVer)); err == nil {
		t.Fatalf("expected ParseSupervisoryProjection to reject mismatched projection_schema_version")
	}

	badSchemaVer := strings.ReplaceAll(pr2320RPC, `"schema_version": "decapod.observe.v1"`, `"schema_version": "decapod.observe.v999"`)
	if _, err := ParseSupervisoryProjection([]byte(badSchemaVer)); err == nil {
		t.Fatalf("expected ParseSupervisoryProjection to reject mismatched schema_version")
	}
}

func TestInterventionPreview_ContextAuthorityAndZeroCLILeakage(t *testing.T) {
	now := time.Date(2026, 12, 9, 3, 0, 0, 0, time.UTC)
	s := FixtureScene()
	s.Source.TenantScope = "org-alpha"
	fixSup := FixtureSupervisoryEnvelope(s).Projection

	targetCID := s.Source.RepoScope + "::task::T-scene"
	ref, ok := BuildSubjectRef(s, targetCID)
	if !ok || !ref.SelectionOnly || ref.EntityKind != "task" || ref.EntityID != "T-scene" {
		t.Fatalf("expected valid context-only SubjectRef, got ok=%v ref=%+v", ok, ref)
	}

	prev := BuildInterventionPreview(s, InterventionRequest{
		CanonicalID:       targetCID,
		RepoScope:         s.Source.RepoScope,
		TenantScope:       "org-alpha",
		EntityKind:        "task",
		EntityID:          "T-scene",
		ExpectedRevision:  ref.Revision,
		ProposedIntent:    "inspect",
		KernelSupervisory: &fixSup,
	}, now)
	if !prev.ReadOnly || !prev.SelectionIsContextOnly || prev.MutatingActionExecuted || !prev.ZeroCLICommands {
		t.Fatalf("preview violated strictly read-only context invariants: %+v", prev)
	}
	if !prev.SubjectFound || !prev.RevisionMatched || !prev.ApplicableAuthority.AuthorizedToPreview || !prev.ApplicableAuthority.FreshIntentRequired {
		t.Fatalf("expected authorized matched preview requiring fresh intent, got %+v", prev)
	}
	if prev.KernelHumanDependency == nil || prev.KernelHumanDependency.DependencyID != "dep:fixture:release-policy" {
		t.Fatalf("expected exact kernel ActionableHumanDependency projected into preview, got %+v", prev.KernelHumanDependency)
	}
	if len(prev.KnownConsequences) == 0 || len(prev.ConditionalConsequences) == 0 {
		t.Fatalf("expected both known and conditional consequences populated")
	}
	hasAutonomous := false
	for _, opt := range prev.Alternatives {
		if opt.OptionID == "autonomous_continuation" && opt.IsAutonomousNoAction && !opt.RequiresFreshIntent {
			hasAutonomous = true
		}
	}
	if !hasAutonomous {
		t.Fatalf("expected equally clear autonomous_continuation no-action option, got %+v", prev.Alternatives)
	}

	drifted := BuildInterventionPreview(s, InterventionRequest{
		CanonicalID:      targetCID,
		TenantScope:      "org-alpha",
		ExpectedRevision: "0000oldrev",
	}, now)
	if drifted.RevisionMatched || len(drifted.Uncertainty) == 0 {
		t.Fatalf("expected RevisionMatched=false with revision_drift uncertainty disclosure")
	}

	denied := BuildInterventionPreview(s, InterventionRequest{
		CanonicalID: targetCID,
		TenantScope: "org-intruder",
	}, now)
	if denied.ApplicableAuthority.AuthorizedToPreview || denied.SubjectFound || len(denied.Alternatives) != 0 {
		t.Fatalf("cross-tenant preview MUST fail closed, got %+v", denied)
	}

	wrongKind := BuildInterventionPreview(s, InterventionRequest{
		CanonicalID: targetCID,
		EntityKind:  "approval",
		EntityID:    "T-scene",
		TenantScope: "org-alpha",
	}, now)
	if wrongKind.SubjectFound || wrongKind.ApplicableAuthority.AuthorizedToPreview {
		t.Fatalf("wrong-subject kind MUST fail closed, got %+v", wrongKind)
	}

	rawPreview, err := json.Marshal(prev)
	if err != nil {
		t.Fatalf("marshal preview: %v", err)
	}
	payload := string(rawPreview)
	for _, tok := range []string{"decapod ", "DECAPOD_", "--approval-id", "--decision-id", "urgency_score", "export "} {
		if strings.Contains(payload, tok) {
			t.Fatalf("P0 INVARIANT VIOLATION: forbidden token %q leaked into InterventionPreview JSON: %s", tok, payload)
		}
	}
}

func TestIssue55SceneCandidateBindingMismatchesAndMalformedArtifacts(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 12, 11, 4, 0, 0, 0, time.UTC)
	headSHA := "aaaa1111aaaa1111aaaa1111aaaa1111aaaa1111"
	baseSHA := "bbbb2222bbbb2222bbbb2222bbbb2222bbbb2222"

	if err := os.MkdirAll(filepath.Join(root, ".decapod", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	govJSON := fmt.Sprintf(`{"base_sha":%q,"policy_revision":"pol-v3","validation":{"candidate_sha":%q,"receipt_id":"rcpt_gov_1","status":"passed"}}`, baseSHA, headSHA)
	if err := os.WriteFile(filepath.Join(root, ".decapod", "governance.json"), []byte(govJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	mustExec(t, db, `INSERT INTO tasks(id, title, status, revision, lease_generation) VALUES
		('T-ok', 'Valid task', 'done', 2, 1),
		('T-base', 'Base mismatch', 'done', 1, 1),
		('T-pol', 'Policy mismatch', 'done', 1, 1),
		('T-repo', 'Repo mismatch', 'done', 1, 1),
		('T-task', 'Task mismatch', 'done', 1, 1),
		('T-synth', 'Synthetic receipt', 'done', 1, 1),
		('T-cust', 'Retired custody', 'done', 1, 1),
		('T-badjson', 'Malformed artifact', 'done', 1, 1)`)
	mustExec(t, db, `INSERT INTO task_verification(todo_id, verification_artifacts, last_verified_status, updated_at) VALUES
		('T-ok', '[{"candidate_sha":"`+headSHA+`","base_sha":"`+baseSHA+`","policy_revision":"pol-v3","repo_scope":"repo-55","task_id":"T-ok","task_revision":2,"lease_generation":1,"receipt_id":"rcpt_real_55","custody_state":"active"}]', 'passed', '2026-12-11T04:00:00Z'),
		('T-base', '[{"candidate_sha":"`+headSHA+`","base_sha":"cccc3333cccc3333cccc3333cccc3333cccc3333","receipt_id":"rcpt_b"}]', 'passed', '2026-12-11T04:00:00Z'),
		('T-pol', '[{"candidate_sha":"`+headSHA+`","policy_revision":"pol-old","receipt_id":"rcpt_p"}]', 'passed', '2026-12-11T04:00:00Z'),
		('T-repo', '[{"candidate_sha":"`+headSHA+`","repo_scope":"other-repo","receipt_id":"rcpt_r"}]', 'passed', '2026-12-11T04:00:00Z'),
		('T-task', '[{"candidate_sha":"`+headSHA+`","task_id":"T-foreign","receipt_id":"rcpt_t"}]', 'passed', '2026-12-11T04:00:00Z'),
		('T-synth', '[{"candidate_sha":"`+headSHA+`","receipt_id":"synthetic_rcpt_99"}]', 'passed', '2026-12-11T04:00:00Z'),
		('T-cust', '[{"candidate_sha":"`+headSHA+`","custody_state":"released","receipt_id":"rcpt_c"}]', 'passed', '2026-12-11T04:00:00Z'),
		('T-badjson', '[{"candidate_sha":invalid', 'passed', '2026-12-11T04:00:00Z')`)
	mustExec(t, db, `INSERT INTO claims(id, subject, kind, provenance, created_at) VALUES ('C-u', 'Unbound claim', 'check', 'spec', '2026-12-11T00:00:00Z')`)
	mustExec(t, db, `INSERT INTO proof_events(event_id, claim_id, ts, surface, result) VALUES ('pe-unbound', 'C-u', '2026-12-11T04:00:00Z', 'unit', 'pass')`)
	db.Close()

	sc, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{
		RepoScope:       "repo-55",
		ObservedHeadSHA: headSHA,
		ObservedAt:      now,
	})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}

	okEnt := findEntity(sc, "task_verification", "T-ok")
	if okEnt == nil || okEnt.EpistemicState != "verified" || okEnt.CandidateBinding == nil || okEnt.CandidateBinding.Disposition != "current_verified" {
		t.Fatalf("expected T-ok verified, got %+v", okEnt)
	}
	wantStates := map[string]struct{ state, flag string }{
		"T-base":    {"stale", "base_sha_mismatch"},
		"T-pol":     {"stale", "policy_revision_mismatch"},
		"T-repo":    {"stale", "repo_scope_mismatch"},
		"T-task":    {"stale", "task_mismatch"},
		"T-synth":   {"denied", "synthetic_receipt"},
		"T-cust":    {"stale", "custody_retired"},
		"T-badjson": {"persistence_failed", "persistence_failed"},
	}
	for id, want := range wantStates {
		ent := findEntity(sc, "task_verification", id)
		if ent == nil || ent.EpistemicState != want.state || !hasFlag(ent.EpistemicFlags, want.flag) {
			t.Fatalf("task_verification %s: expected state=%q flag=%q, got %+v", id, want.state, want.flag, ent)
		}
	}
	pe := findEntity(sc, "proof_event", "pe-unbound")
	if pe == nil || pe.EpistemicState == "verified" || !hasFlag(pe.EpistemicFlags, "unbound_candidate") {
		t.Fatalf("unbound proof_event must never be promoted to verified: %+v", pe)
	}

	if err := os.WriteFile(filepath.Join(root, ".decapod", "governance.json"), []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	scCorrupt, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{
		RepoScope:       "repo-55",
		ObservedHeadSHA: headSHA,
		ObservedAt:      now,
	})
	if err != nil {
		t.Fatalf("ReadScene corrupt governance.json: %v", err)
	}
	if scCorrupt.Source.Coverage != CoveragePartial {
		t.Fatalf("corrupt governance.json must degrade scene coverage to partial, got %q", scCorrupt.Source.Coverage)
	}
	foundPersist := false
	for _, f := range scCorrupt.Findings {
		if f.Kind == "persistence_failed" && strings.Contains(f.FindingID, "governance.json") {
			foundPersist = true
		}
	}
	if !foundPersist {
		t.Fatalf("expected persistence_failed finding for corrupt governance.json, got %+v", scCorrupt.Findings)
	}
}

func TestGovernanceJournalProofContractAndLivingSpecStaleness(t *testing.T) {
	root := t.TempDir()
	mustMkdir := func(rel string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustMkdir(".decapod/managed/specs")
	db := createLogicalContractV1Schema(t, filepath.Join(root, ".decapod", "data", "decapod.db"))
	db.Close()

	mustWrite(".decapod/config.toml", `
[project]
name = "demo"

[proof.required_profile]
id = "local_full"

[proof.repository_contract]
reviewed_commands_digest = "abc123"

[[proof.repository_contract.source_coverage]]
path = "internal/scene"

[[proof.commands]]
name = "go-test"
command = "go test ./..."
description = "Run Go test suite"
required = true
`)

	mustWrite(".decapod/governance.json", `{
  "schema_version": "1.0",
  "sections": {
    "plan": {
      "title": "Spatial Governance Chasm Closure",
      "state": "APPROVED",
      "intent": "Surface plans, claims, proofs, trajectories, decisions, and leases",
      "todo_ids": ["todo_1"],
      "proof_hooks": ["go test ./..."],
      "unknowns": ["verify remote read-only mode"]
    },
    "artifacts": {
      "claims": [
        {
          "id": "claim_1",
          "statement": "Proof denominator is candidate-bound",
          "falsifier": "Mismatched SHA renders green",
          "status": "verified",
          "proof_refs": ["val_receipt_01"]
        }
      ]
    },
    "trajectory": {
      "run_id": "run_w2b_1",
      "task_id": "todo_1",
      "original_intent": "Close chasm",
      "derived_intent": "Close v5 governance chasm",
      "proof_status": "passed",
      "current_phase": "verification",
      "inspected_files": ["internal/scene/adapter.go"],
      "modified_files": ["web/morphogenesis/workspace_shell.js"],
      "checks": [{"name": "go-test", "status": "passed"}],
      "loops": [{"loop_id": "l1", "loop_type": "verification", "attempt": 1, "status": "passed"}],
      "unresolved_assumptions": ["check CPU budget"],
      "shortcut_risk_signals": []
    }
  }
}`)

	specContent := "# Intent\n\nLive authored prose.\n"
	mustWrite(".decapod/managed/specs/INTENT.md", specContent)
	mustWrite(".decapod/managed/specs/SECURITY.md", "# Security\n\nModified after manifest.\n")

	mustWrite(".decapod/managed/.manifest.json", `{
  "repo_signal_fingerprint": "deadbeef",
  "files": [
    {"path": ".decapod/managed/specs/INTENT.md", "content_hash": "0000000000000000000000000000000000000000000000000000000000000000"},
    {"path": ".decapod/managed/specs/SECURITY.md", "content_hash": "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"}
  ]
}`)

	sc, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{
		RepoScope:  "repo-w2b",
		ObservedAt: time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("ReadScene failed: %v", err)
	}

	govEnt := findEntity(sc, "governance_artifact", "governance.json")
	if govEnt == nil {
		t.Fatalf("missing governance.json entity")
	}
	planObj, ok := govEnt.Fields["plan"].(map[string]any)
	if !ok || planObj["state"] != "APPROVED" || planObj["title"] != "Spatial Governance Chasm Closure" {
		t.Fatalf("expected projected plan on governance.json, got %#v", govEnt.Fields["plan"])
	}
	claimsArr, ok := govEnt.Fields["claims"].([]map[string]any)
	if !ok || len(claimsArr) != 1 || claimsArr[0]["id"] != "claim_1" {
		t.Fatalf("expected projected claims on governance.json, got %#v", govEnt.Fields["claims"])
	}
	trajObj, ok := govEnt.Fields["trajectory"].(map[string]any)
	if !ok || trajObj["run_id"] != "run_w2b_1" || trajObj["proof_status"] != "passed" {
		t.Fatalf("expected projected trajectory on governance.json, got %#v", govEnt.Fields["trajectory"])
	}

	cfgEnt := findEntity(sc, "governance_artifact", "config.toml")
	if cfgEnt == nil {
		t.Fatalf("missing config.toml entity")
	}
	contractObj, ok := cfgEnt.Fields["proof_contract"].(map[string]any)
	if !ok || contractObj["required_profile_id"] != "local_full" {
		t.Fatalf("expected projected proof_contract on config.toml, got %#v", cfgEnt.Fields["proof_contract"])
	}

	secSpec := findEntity(sc, "living_spec", "SECURITY.md")
	if secSpec == nil {
		t.Fatalf("missing SECURITY.md living_spec entity")
	}
	if stale, _ := secSpec.Fields["stale"].(bool); !stale {
		t.Fatalf("expected SECURITY.md marked stale on manifest content_hash mismatch, got %#v", secSpec.Fields)
	}
	if h, _ := secSpec.Fields["spec_material_hash"].(string); len(h) != 64 {
		t.Fatalf("expected 64-hex SHA-256 spec_material_hash on living_spec, got %q", h)
	}
}
