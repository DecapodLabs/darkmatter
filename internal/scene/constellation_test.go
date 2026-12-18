package scene

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	_ "modernc.org/sqlite"
)

func TestValidationConstellation_AdversarialSQLiteAndGovernanceArtifacts(t *testing.T) {
	dir := t.TempDir()
	decapodDir := filepath.Join(dir, ".decapod")
	dataDir := filepath.Join(decapodDir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}

	curHead := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	oldHead := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	treeSHA := "cccccccccccccccccccccccccccccccccccccccc"

	cfg := `schema_version = "1.0.0"

[[proof.commands]]
name = "build"
command = "go"
description = "Pure-Go static build proof"
required = true

[[proof.commands]]
name = "ui-test"
command = "node"
description = "UI test suite"
required = true
`
	if err := os.WriteFile(filepath.Join(decapodDir, "config.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	govJSON := `{
  "validation": {
    "candidate_sha": "` + oldHead + `",
    "tree_sha": "` + treeSHA + `",
    "base_sha": "` + oldHead + `",
    "status": "passed",
    "receipt_id": "rcpt_gov_old",
    "task_id": "t_contra"
  }
}`
	if err := os.WriteFile(filepath.Join(decapodDir, "governance.json"), []byte(govJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(dataDir, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	schema := `
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT, owner TEXT, assigned_to TEXT, depends_on TEXT, parent_task_id TEXT, component TEXT, lease_expires_at TEXT, lease_generation INTEGER, lease_lifecycle TEXT, intent_anchor TEXT, revision INTEGER, created_at TEXT, updated_at TEXT);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, proof_plan TEXT, verification_artifacts TEXT, last_verified_at TEXT, last_verified_status TEXT, last_verified_notes TEXT, verification_policy_days INTEGER, updated_at TEXT);
		CREATE TABLE authoring_bindings (worktree_id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, lease_generation INTEGER, branch TEXT, repository_id TEXT, updated_at TEXT);
		CREATE TABLE obligations (id TEXT PRIMARY KEY, intent_ref TEXT, risk_tier TEXT, required_proofs TEXT, state_commit_root TEXT, status TEXT, created_at TEXT, updated_at TEXT);
		CREATE TABLE claims (id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT);
		CREATE TABLE proof_events (event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT, sla_seconds INTEGER);
		CREATE TABLE health_cache (claim_id TEXT PRIMARY KEY, computed_state TEXT, reason TEXT, updated_at TEXT);
		CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, action_fingerprint TEXT, actor TEXT, ts TEXT, scope TEXT, expires_at TEXT);
		CREATE TABLE events (event_id TEXT PRIMARY KEY, seq INTEGER, ts TEXT, stream TEXT, subject_kind TEXT, subject_id TEXT, event_type TEXT, actor TEXT, payload TEXT);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}

	obsNow := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	artWrong := `[{"candidate_sha":"` + oldHead + `","receipt_id":"rcpt_wrong"}]`
	artExpired := `[{"candidate_sha":"` + curHead + `","receipt_id":"rcpt_exp","task_revision":1,"lease_generation":1}]`
	artRevDrift := `[{"candidate_sha":"` + curHead + `","receipt_id":"rcpt_rev","task_revision":1,"lease_generation":1}]`
	artValid := `[{"candidate_sha":"` + curHead + `","tree_sha":"` + treeSHA + `","base_sha":"` + oldHead + `","receipt_id":"rcpt_ok","task_revision":2,"lease_generation":2}]`

	stmts := []struct {
		q    string
		args []any
	}{
		{`INSERT INTO tasks VALUES ('t_wrong','Wrong SHA task','','done','high','a','a','','','core','',1,'claimed','intent:w',1,'2026-12-10T00:00:00Z','2026-12-10T00:00:00Z')`, nil},
		{`INSERT INTO tasks VALUES ('t_expired','Expired policy task','','done','high','a','a','','','core','',1,'claimed','intent:e',1,'2026-11-01T00:00:00Z','2026-11-01T00:00:00Z')`, nil},
		{`INSERT INTO tasks VALUES ('t_rev_drift','Revision drifted task','','done','high','a','a','','','core','',1,'claimed','intent:r',4,'2026-12-10T00:00:00Z','2026-12-10T00:00:00Z')`, nil},
		{`INSERT INTO tasks VALUES ('t_valid','Valid verified task','','done','high','a','a','','','core','',2,'claimed','intent:v',2,'2026-12-11T10:00:00Z','2026-12-11T10:00:00Z')`, nil},
		{`INSERT INTO authoring_bindings VALUES ('wt_valid','t_valid','a',2,'agent/a/t_valid','repo','2026-12-11T10:00:00Z')`, nil},
		{`INSERT INTO task_verification VALUES ('t_wrong','["go test"]',?,'2026-12-10T10:00:00Z','passed','old sha',30,'2026-12-10T10:00:00Z')`, []any{artWrong}},
		{`INSERT INTO task_verification VALUES ('t_expired','["go test"]',?,'2026-11-15T10:00:00Z','passed','expired window',7,'2026-11-15T10:00:00Z')`, []any{artExpired}},
		{`INSERT INTO task_verification VALUES ('t_rev_drift','["go test"]',?,'2026-12-11T10:00:00Z','passed','prior rev',30,'2026-12-11T10:00:00Z')`, []any{artRevDrift}},
		{`INSERT INTO task_verification VALUES ('t_valid','["go test"]',?,'2026-12-11T11:00:00Z','passed','verified current',30,'2026-12-11T11:00:00Z')`, []any{artValid}},
		{`INSERT INTO obligations VALUES ('obl_missing','intent:missing','high','["missing_check_id"]','` + curHead + `','open','2026-12-11T00:00:00Z','2026-12-11T00:00:00Z')`, nil},
		{`INSERT INTO claims VALUES ('c_contra','Contradicted invariant','security','t_valid','2026-12-11T00:00:00Z')`, nil},
		{`INSERT INTO claims VALUES ('c_skip','Skipped invariant','perf','t_valid','2026-12-11T00:00:00Z')`, nil},
		{`INSERT INTO proof_events VALUES ('pe_c_pass','c_contra','2026-12-11T09:00:00Z','go_test','passed',3600)`, nil},
		{`INSERT INTO proof_events VALUES ('pe_c_fail','c_contra','2026-12-11T10:00:00Z','go_test','failed',3600)`, nil},
		{`INSERT INTO proof_events VALUES ('pe_skip','c_skip','2026-12-11T10:00:00Z','bench','skipped',3600)`, nil},
		{`INSERT INTO proof_events VALUES ('pe_out_of_scope','unknown_claim_99','2026-12-11T10:00:00Z','ci','passed',3600)`, nil},
		{`INSERT INTO health_cache VALUES ('c_contra','healthy','cached before fail','2026-12-11T09:05:00Z')`, nil},
		{`INSERT INTO approvals VALUES ('app_revoked','fp_rev','human','2026-12-11T08:00:00Z','t_valid','2026-12-12T00:00:00Z')`, nil},
		{`INSERT INTO approvals VALUES ('app_only','fp_obl','human','2026-12-11T08:30:00Z','obl_missing','2026-12-12T00:00:00Z')`, nil},
		{`INSERT INTO events VALUES ('ev_rev_app',1,'2026-12-11T09:00:00Z','policy','approval','app_revoked','approval.revoked','human','{}')`, nil},
	}
	for _, st := range stmts {
		if _, err := db.Exec(st.q, st.args...); err != nil {
			t.Fatalf("exec %s: %v", st.q, err)
		}
	}
	db.Close()

	sc, err := NewAdapterV2(dir).ReadScene(context.Background(), ReadOptions{
		ObservedHeadSHA: curHead,
		ObservedAt:      obsNow,
	})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}
	if sc.ValidationConstellation == nil {
		t.Fatal("expected ValidationConstellation on Scene")
	}
	vc := sc.ValidationConstellation

	byID := map[string]snapshot.ProofBinding{}
	for _, b := range vc.Bindings {
		k := b.Evidence.EvidenceID
		if k == "" {
			k = b.ID
		}
		byID[k] = b
	}

	if got := byID["verify:t_valid"]; got.Applicability != snapshot.ApplicabilityApplicable || got.Stage != snapshot.StageProofBinding || got.Subject.WorktreeBranch != "agent/a/t_valid" {
		t.Fatalf("expected verify:t_valid applicable/proof_binding with worktree branch, got %+v", got)
	}
	if got := byID["verify:t_wrong"]; got.Applicability != snapshot.ApplicabilityWrongCandidate || !got.Candidate.HistoricalHead {
		t.Fatalf("wrong-SHA green task_verification must be wrong_candidate, got %+v", got)
	}
	if got := byID["verify:t_expired"]; got.Applicability != snapshot.ApplicabilityStale || !got.PolicyCustody.PolicyExpired {
		t.Fatalf("policy-expired task_verification must be stale with PolicyExpired=true, got %+v", got)
	}
	if got := byID["verify:t_rev_drift"]; got.Applicability != snapshot.ApplicabilityStale || !got.PolicyCustody.RevisionMismatch {
		t.Fatalf("revision-drifted task_verification must be stale with RevisionMismatch=true, got %+v", got)
	}
	if got := byID["pe_c_pass"]; got.Applicability != snapshot.ApplicabilityContradicted {
		t.Fatalf("contradicted claim pass event must be contradicted, got %+v", got)
	}
	if got := byID["pe_c_fail"]; got.Applicability != snapshot.ApplicabilityContradicted {
		t.Fatalf("contradicted claim fail event must be contradicted, got %+v", got)
	}
	if got := byID["pe_skip"]; got.Applicability != snapshot.ApplicabilitySkipped {
		t.Fatalf("skipped proof_event must be skipped, got %+v", got)
	}
	if got := byID["pe_out_of_scope"]; got.Applicability != snapshot.ApplicabilityUnrelated {
		t.Fatalf("out-of-scope proof_event must be unrelated, got %+v", got)
	}
	if got := byID["binding:missing:obl_missing:missing_check_id"]; got.Applicability != snapshot.ApplicabilityMissingBinding || got.Stage != snapshot.StageRequired {
		t.Fatalf("missing required proof must be missing_binding/required, got %+v", got)
	}

	foundContract := false
	for _, g := range vc.Groups {
		if g.ID == "repo_contract:pr-readiness" {
			foundContract = true
			if g.ConservativeState != snapshot.ApplicabilityWrongCandidate {
				t.Fatalf("expected repo_contract wrong_candidate for old governance.json SHA, got %s", g.ConservativeState)
			}
			if len(g.Bindings) < 3 {
				t.Fatalf("expected governance.json + 2 config.toml commands in repo_contract, got %d", len(g.Bindings))
			}
		}
		if g.ID == "obl_missing" {
			if g.Stages.Admission.State != "observed" || g.Stages.Effect.State != "missing" || g.Stages.IndependentProof.State != "missing" {
				t.Fatalf("approval without effect must keep admission observed and effect/proof missing, got %+v", g.Stages)
			}
		}
	}
	if !foundContract {
		t.Fatal("expected repo_contract:pr-readiness group from config.toml + governance.json")
	}

	if len(vc.Separated.Approvals) != 2 {
		t.Fatalf("expected 2 separated approvals, got %d", len(vc.Separated.Approvals))
	}
	revokedFound := false
	for _, a := range vc.Separated.Approvals {
		if a.ID == "app_revoked" && a.Revoked && a.Applicability == snapshot.ApplicabilityStale {
			revokedFound = true
		}
	}
	if !revokedFound {
		t.Fatalf("expected app_revoked flagged revoked/stale in Separated.Approvals: %+v", vc.Separated.Approvals)
	}
	if len(vc.Separated.HealthCache) != 1 || vc.Separated.HealthCache[0].Applicability != snapshot.ApplicabilityContradicted {
		t.Fatalf("expected stale disagreeing health_cache flagged contradicted: %+v", vc.Separated.HealthCache)
	}
	if len(vc.Separated.UnrelatedChecks) != 1 {
		t.Fatalf("expected 1 unrelated check in Separated.UnrelatedChecks, got %+v", vc.Separated.UnrelatedChecks)
	}
	if vc.Summary.ConservativeReadiness != "blocked_contradicted" {
		t.Fatalf("expected conservative readiness blocked_contradicted, got %s", vc.Summary.ConservativeReadiness)
	}
}

func TestValidationConstellation_FailedThenRepairedRecovery(t *testing.T) {
	dir := t.TempDir()
	decapodDir := filepath.Join(dir, ".decapod")
	dataDir := filepath.Join(decapodDir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	head := "dddddddddddddddddddddddddddddddddddddddd"
	govFail := `{"validation":{"candidate_sha":"` + head + `","status":"failed","receipt_id":"rcpt_fail"}}`
	if err := os.WriteFile(filepath.Join(decapodDir, "governance.json"), []byte(govFail), 0o644); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, revision INTEGER, lease_generation INTEGER);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, proof_plan TEXT, verification_artifacts TEXT, last_verified_at TEXT, last_verified_status TEXT, last_verified_notes TEXT, verification_policy_days INTEGER, updated_at TEXT);
		INSERT INTO tasks VALUES ('t1','Task 1','done',1,1);
		INSERT INTO task_verification VALUES ('t1','["go test"]','[{"candidate_sha":"` + head + `","receipt_id":"rcpt_1","task_revision":1,"lease_generation":1}]','2026-12-11T11:00:00Z','passed','ok',30,'2026-12-11T11:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	scFail, err := NewAdapterV2(dir).ReadScene(context.Background(), ReadOptions{ObservedHeadSHA: head, ObservedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if scFail.ValidationConstellation.Summary.ConservativeReadiness != "blocked_contradicted" {
		t.Fatalf("expected failed governance receipt to block readiness, got %s", scFail.ValidationConstellation.Summary.ConservativeReadiness)
	}

	govPass := `{"validation":{"candidate_sha":"` + head + `","status":"passed","receipt_id":"rcpt_pass"}}`
	if err := os.WriteFile(filepath.Join(decapodDir, "governance.json"), []byte(govPass), 0o644); err != nil {
		t.Fatal(err)
	}
	scPass, err := NewAdapterV2(dir).ReadScene(context.Background(), ReadOptions{ObservedHeadSHA: head, ObservedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if scPass.ValidationConstellation.Summary.ConservativeReadiness != "verified_current" {
		t.Fatalf("expected repaired canonical receipt to reach verified_current, got %s (%v)",
			scPass.ValidationConstellation.Summary.ConservativeReadiness, scPass.ValidationConstellation.Summary.ReadinessReasons)
	}
}
