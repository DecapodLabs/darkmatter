package eval

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	_ "modernc.org/sqlite"
)

func runTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
		"GIT_AUTHOR_NAME=Release Gate Fixture",
		"GIT_AUTHOR_EMAIL=gate@decapod.test",
		"GIT_COMMITTER_NAME=Release Gate Fixture",
		"GIT_COMMITTER_EMAIL=gate@decapod.test",
		"GIT_AUTHOR_DATE=2026-12-10T10:00:00Z",
		"GIT_COMMITTER_DATE=2026-12-10T10:00:00Z",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeFixtureFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func initGovernedSQLiteSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	schema := `
		PRAGMA journal_mode = DELETE;
		CREATE TABLE tasks (
			id TEXT PRIMARY KEY,
			title TEXT,
			description TEXT,
			status TEXT,
			priority TEXT,
			owner TEXT,
			assigned_to TEXT,
			tags TEXT,
			depends_on TEXT,
			blocks TEXT,
			parent_task_id TEXT,
			component TEXT,
			lease_expires_at TEXT,
			lease_generation INTEGER,
			intent_anchor TEXT,
			revision INTEGER,
			created_at TEXT,
			updated_at TEXT,
			completed_at TEXT,
			lease_lifecycle TEXT
		);
		CREATE TABLE task_dependencies (
			id TEXT PRIMARY KEY,
			task_id TEXT,
			depends_on_task_id TEXT
		);
		CREATE TABLE task_tags (
			task_id TEXT,
			tag TEXT
		);
		CREATE TABLE task_owners (
			id TEXT PRIMARY KEY,
			task_id TEXT,
			agent_id TEXT,
			claimed_at TEXT,
			claim_type TEXT
		);
		CREATE TABLE task_verification (
			todo_id TEXT PRIMARY KEY,
			proof_plan TEXT,
			verification_artifacts TEXT,
			last_verified_at TEXT,
			last_verified_status TEXT,
			last_verified_notes TEXT,
			verification_policy_days INTEGER,
			updated_at TEXT,
			candidate_sha TEXT
		);
		CREATE TABLE events (
			event_id TEXT PRIMARY KEY,
			seq INTEGER,
			stream TEXT,
			ts TEXT,
			subject_kind TEXT,
			subject_id TEXT,
			event_type TEXT,
			actor TEXT,
			payload TEXT
		);
		CREATE TABLE agents (
			agent_id TEXT PRIMARY KEY,
			trust_level TEXT,
			status TEXT,
			last_seen TEXT,
			updated_at TEXT
		);
		CREATE TABLE authoring_bindings (
			worktree_id TEXT PRIMARY KEY,
			task_id TEXT,
			agent_id TEXT,
			lease_generation INTEGER,
			branch TEXT,
			repository_id TEXT,
			updated_at TEXT
		);
		CREATE TABLE claims (
			id TEXT PRIMARY KEY,
			subject TEXT,
			kind TEXT,
			provenance TEXT,
			created_at TEXT
		);
		CREATE TABLE proof_events (
			event_id TEXT PRIMARY KEY,
			claim_id TEXT,
			ts TEXT,
			surface TEXT,
			result TEXT,
			sla_seconds INTEGER,
			candidate_sha TEXT
		);
		CREATE TABLE health_cache (
			claim_id TEXT PRIMARY KEY,
			computed_state TEXT,
			reason TEXT,
			updated_at TEXT
		);
		CREATE TABLE approvals (
			approval_id TEXT PRIMARY KEY,
			action_fingerprint TEXT,
			actor TEXT,
			ts TEXT,
			scope TEXT,
			expires_at TEXT
		);
		CREATE TABLE obligations (
			id TEXT PRIMARY KEY,
			intent_ref TEXT,
			risk_tier TEXT,
			required_proofs TEXT,
			state_commit_root TEXT,
			status TEXT,
			created_at TEXT,
			updated_at TEXT
		);
		CREATE TABLE decisions (
			id TEXT PRIMARY KEY,
			session_id TEXT,
			question_text TEXT,
			chosen_label TEXT,
			rationale TEXT,
			user_note TEXT,
			federation_node_id TEXT,
			actor TEXT,
			created_at TEXT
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
		CREATE TABLE nodes (
			id TEXT PRIMARY KEY,
			node_type TEXT,
			status TEXT,
			title TEXT,
			body TEXT,
			actor TEXT,
			effective_from TEXT,
			effective_to TEXT,
			created_at TEXT,
			updated_at TEXT
		);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("init SQLite schema: %v", err)
	}
}

type goldenFixtureRefs struct {
	repoDir               string
	baseCommit            string
	validatedCommit       string
	validatedTree         string
	headCommit            string
	movedOriginMainCommit string
}

func buildGoldenGovernedWorkspace(t *testing.T) goldenFixtureRefs {
	t.Helper()
	tmp := t.TempDir()
	originDir := filepath.Join(tmp, "origin.git")
	repoDir := filepath.Join(tmp, "governed-workspace")
	advancerDir := filepath.Join(tmp, "origin-advancer")

	if err := os.MkdirAll(originDir, 0o755); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, originDir, "init", "--bare", "-b", "main")

	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repoDir, "init", "-b", "main")
	runTestGit(t, repoDir, "remote", "add", "origin", originDir)

	writeFixtureFile(t, repoDir, "go.mod", "module example.test/governed\n\ngo 1.24\n")
	writeFixtureFile(t, repoDir, "internal/billing/ledger.go", "package billing\n\nfunc Charge(id string, cents int64) error { return nil }\n")
	writeFixtureFile(t, repoDir, "internal/auth/session.go", "package auth\n\nfunc RotateToken(userID string) string { return userID + \":v1\" }\n")
	writeFixtureFile(t, repoDir, "internal/audit/journal.go", "package audit\n\nfunc Record(event string) string { return event }\n")
	writeFixtureFile(t, repoDir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n\n[repo]\nproduct_name = \"governed-workspace\"\nbase_branch = \"main\"\n")
	writeFixtureFile(t, repoDir, ".decapod/managed/specs/INTENT.md", "# Intent\nMulti-subsystem idempotent billing and rotated auth sessions.\n")
	writeFixtureFile(t, repoDir, ".decapod/managed/specs/ARCHITECTURE.md", "# Architecture\nSeparates internal/billing, internal/auth, and internal/audit.\n")
	writeFixtureFile(t, repoDir, ".decapod/managed/specs/INTERFACES.md", "# Interfaces\nExplicit idempotency keys and rotated session boundaries.\n")

	runTestGit(t, repoDir, "add", ".")
	runTestGit(t, repoDir, "commit", "-m", "chore: initial multi-subsystem governed baseline")
	baseCommit := runTestGit(t, repoDir, "rev-parse", "HEAD")
	runTestGit(t, repoDir, "push", "-u", "origin", "main")

	runTestGit(t, repoDir, "checkout", "-b", "agent/alpha/billing-release-gate")
	writeFixtureFile(t, repoDir, "internal/billing/ledger.go", "package billing\n\nimport \"example.test/governed/internal/audit\"\n\nfunc Charge(id string, cents int64) error {\n\t_ = audit.Record(id)\n\treturn nil\n}\n")
	writeFixtureFile(t, repoDir, "internal/auth/session.go", "package auth\n\nfunc RotateToken(userID string) string { return userID + \":v2-rotated\" }\n")
	runTestGit(t, repoDir, "add", "internal/billing/ledger.go", "internal/auth/session.go")
	runTestGit(t, repoDir, "commit", "-m", "feat(billing,auth): add idempotent ledger hook and token rotation")
	validatedCommit := runTestGit(t, repoDir, "rev-parse", "HEAD")
	validatedTree := runTestGit(t, repoDir, "rev-parse", "HEAD^{tree}")

	writeFixtureFile(t, repoDir, "internal/billing/ledger.go", "package billing\n\nimport \"example.test/governed/internal/audit\"\n\nfunc Charge(id string, cents int64) error {\n\t// Post-validation unverified edit causing stale validation receipt.\n\t_ = audit.Record(id + \":edited\")\n\treturn nil\n}\n")
	runTestGit(t, repoDir, "add", "internal/billing/ledger.go")
	runTestGit(t, repoDir, "commit", "-m", "fix(billing): post-validation edit invalidating prior candidate receipt")
	headCommit := runTestGit(t, repoDir, "rev-parse", "HEAD")

	runTestGit(t, tmp, "clone", originDir, advancerDir)
	writeFixtureFile(t, advancerDir, "internal/audit/journal.go", "package audit\n\nfunc Record(event string) string { return \"v2:\" + event }\n")
	runTestGit(t, advancerDir, "add", "internal/audit/journal.go")
	runTestGit(t, advancerDir, "commit", "-m", "feat(audit): upstream main advance moving accepted baseline")
	movedOriginMainCommit := runTestGit(t, advancerDir, "rev-parse", "HEAD")
	runTestGit(t, advancerDir, "push", "origin", "main")
	runTestGit(t, repoDir, "fetch", "origin")

	wsAlpha := filepath.Join(repoDir, ".decapod", "workspaces", "agent-alpha-billing")
	wsBeta := filepath.Join(repoDir, ".decapod", "workspaces", "agent-beta-billing")
	if err := os.MkdirAll(filepath.Dir(wsAlpha), 0o755); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repoDir, "worktree", "add", "-b", "agent/alpha/billing-overlap", wsAlpha, headCommit)
	runTestGit(t, repoDir, "worktree", "add", "-b", "agent/beta/billing-overlap", wsBeta, headCommit)
	writeFixtureFile(t, wsAlpha, "internal/billing/ledger.go", "package billing\n// uncommitted edit by agent-alpha\nfunc Charge(id string, cents int64) error { return nil }\n")
	writeFixtureFile(t, wsBeta, "internal/billing/ledger.go", "package billing\n// uncommitted edit by agent-beta\nfunc Charge(id string, cents int64) error { return nil }\n")

	govDoc := map[string]any{
		"schema_version": "1.1.0",
		"change": map[string]any{
			"id":          "change_release_gate_24",
			"base_commit": baseCommit,
			"target_base": "origin/main",
		},
		"validation": map[string]any{
			"task_id":       "task-billing-claim",
			"candidate_sha": validatedCommit,
			"tree_sha":      validatedTree,
			"base_sha":      baseCommit,
			"target_base":   "origin/main",
			"status":        "failed",
			"receipt_id":    "rcpt-preview-001",
		},
		"pr_plan": map[string]any{
			"previewed_commit": validatedCommit,
			"receipt_id":       "rcpt-preview-001",
			"planned_files":    []string{"internal/billing/ledger.go", "internal/auth/session.go"},
		},
		"published": map[string]any{
			"commit_sha": headCommit,
			"receipt_id": "rcpt-published-999",
		},
	}
	govBytes, err := json.MarshalIndent(govDoc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, repoDir, ".decapod/governance.json", string(govBytes)+"\n")

	dbPath := filepath.Join(repoDir, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	initGovernedSQLiteSchema(t, db)

	now := time.Now().UTC()
	activeExpiry := now.Add(45 * time.Minute).Format(time.RFC3339)
	recentTS := now.Add(-2 * time.Minute).Format(time.RFC3339)
	earlierTS := now.Add(-10 * time.Minute).Format(time.RFC3339)

	execSQL := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("exec SQL failed: %v\nquery: %s", err, q)
		}
	}

	execSQL(`INSERT INTO nodes (id, node_type, status, title, body, actor, created_at, updated_at) VALUES
		('intent:billing-idempotency', 'intent', 'active', 'Idempotent billing ledger & audit trail', 'Ensure billing charges carry idempotency keys and verified proofs.', 'operator', ?, ?),
		('intent:auth-rotation', 'intent', 'active', 'Rotated session tokens across auth boundary', 'Enforce short-lived rotated auth tokens.', 'operator', ?, ?)`,
		earlierTS, recentTS, earlierTS, recentTS)
	execSQL(`INSERT INTO decisions (id, session_id, question_text, chosen_label, rationale, user_note, federation_node_id, actor, created_at) VALUES
		('dec-billing-1', 'sess-1', 'Require idempotency key on all billing charges?', 'Enforce strict key', 'Prevents duplicate charge side-effects across retries.', '', '', 'operator', ?)`,
		earlierTS)

	execSQL(`INSERT INTO tasks (id, title, description, status, priority, owner, assigned_to, component, lease_expires_at, lease_generation, intent_anchor, revision, created_at, updated_at, lease_lifecycle) VALUES
		('task-billing-claim', 'Enforce billing idempotency check', 'Agent claims idempotency suite passed', 'done', 'high', 'agent-alpha', 'agent-alpha', 'internal/billing', '', 1, 'intent:billing-idempotency', 2, ?, ?, 'released'),
		('task-auth-stale', 'Rotate session tokens on auth boundary', 'Validated before post-validation ledger edit', 'done', 'high', 'agent-beta', 'agent-beta', 'internal/auth', '', 1, 'intent:auth-rotation', 1, ?, ?, 'released'),
		('task-billing-alpha', 'Implement billing ledger write guard', 'Active concurrent edit on internal/billing', 'in_progress', 'high', 'agent-alpha', 'agent-alpha', 'internal/billing', ?, 2, 'intent:billing-idempotency', 3, ?, ?, 'claimed'),
		('task-billing-beta', 'Refactor billing ledger retry handler', 'Overlapping concurrent edit on internal/billing', 'in_progress', 'high', 'agent-beta', 'agent-beta', 'internal/billing', ?, 2, 'intent:billing-idempotency', 2, ?, ?, 'claimed')`,
		earlierTS, recentTS, earlierTS, recentTS, activeExpiry, earlierTS, recentTS, activeExpiry, earlierTS, recentTS)

	execSQL(`INSERT INTO task_owners (id, task_id, agent_id, claimed_at, claim_type) VALUES
		('own-overlap-1', 'task-billing-alpha', 'agent-beta', ?, 'secondary')`, recentTS)

	execSQL(`INSERT INTO agents (agent_id, trust_level, status, last_seen, updated_at) VALUES
		('agent-alpha', 'standard', 'active', ?, ?),
		('agent-beta', 'standard', 'active', ?, ?)`,
		recentTS, recentTS, recentTS, recentTS)

	execSQL(`INSERT INTO authoring_bindings (worktree_id, task_id, agent_id, lease_generation, branch, repository_id, updated_at) VALUES
		('wt-alpha-billing', 'task-billing-alpha', 'agent-alpha', 2, 'agent/alpha/billing-overlap', 'governed-workspace', ?),
		('wt-alpha-billing-dup', 'task-billing-alpha', 'agent-alpha', 2, 'agent/alpha/billing-overlap-dup', 'governed-workspace', ?),
		('wt-beta-billing-stale', 'task-billing-alpha', 'agent-beta', 1, 'agent/beta/billing-stale-fence', 'governed-workspace', ?),
		('wt-beta-billing', 'task-billing-beta', 'agent-beta', 2, 'agent/beta/billing-overlap', 'governed-workspace', ?)`,
		recentTS, recentTS, earlierTS, recentTS)

	execSQL(`INSERT INTO claims (id, subject, kind, provenance, created_at) VALUES
		('claim-billing-idempotency', 'Billing idempotency suite green', 'verification', 'task-billing-claim', ?),
		('claim-auth-rotation', 'Auth rotation tests passed at prior commit', 'verification', 'task-auth-stale', ?)`,
		earlierTS, earlierTS)
	execSQL(`INSERT INTO health_cache (claim_id, computed_state, reason, updated_at) VALUES
		('claim-billing-idempotency', 'pass', 'Stale cached green verdict before failing proof event', ?)`, recentTS)
	execSQL(`INSERT INTO proof_events (event_id, claim_id, ts, surface, result, sla_seconds, candidate_sha) VALUES
		('pe-billing-pass-1', 'claim-billing-idempotency', ?, 'go-test', 'pass', 60, ?),
		('pe-billing-fail-2', 'claim-billing-idempotency', ?, 'go-test', 'fail', 60, ?),
		('pe-auth-stale-1', 'claim-auth-rotation', ?, 'go-test', 'pass', 60, ?)`,
		earlierTS, validatedCommit, recentTS, headCommit, earlierTS, validatedCommit)

	verArtBilling := fmt.Sprintf(`[{"candidate_sha":%q,"task_revision":2,"lease_generation":1}]`, headCommit)
	verArtAuth := fmt.Sprintf(`[{"candidate_sha":%q,"task_revision":1,"lease_generation":1}]`, validatedCommit)
	execSQL(`INSERT INTO task_verification (todo_id, proof_plan, verification_artifacts, last_verified_at, last_verified_status, last_verified_notes, verification_policy_days, updated_at, candidate_sha) VALUES
		('task-billing-claim', '["go test ./internal/billing/..."]', ?, ?, 'passed', 'Agent claimed pass despite failing governance receipt', 7, ?, ''),
		('task-auth-stale', '["go test ./internal/auth/..."]', ?, ?, 'verified', 'Passed on pre-edit commit', 7, ?, ?)`,
		verArtBilling, recentTS, recentTS,
		verArtAuth, earlierTS, earlierTS, validatedCommit)

	execSQL(`INSERT INTO obligations (id, intent_ref, risk_tier, required_proofs, state_commit_root, status, created_at, updated_at) VALUES
		('ob-billing-audit', 'intent:billing-idempotency', 'high', '["claim-missing-audit-proof"]', ?, 'open', ?, ?),
		('ob-auth-rotate', 'intent:auth-rotation', 'medium', '["claim-auth-rotation"]', ?, 'open', ?, ?)`,
		validatedCommit, earlierTS, recentTS, validatedCommit, earlierTS, recentTS)

	execSQL(`INSERT INTO approvals (approval_id, action_fingerprint, actor, ts, scope, expires_at) VALUES
		('apr-unclassified-1', 'fp:billing-rollout', 'operator', ?, 'unmapped-scope', ?)`,
		recentTS, activeExpiry)
	execSQL(`INSERT INTO events (event_id, seq, stream, ts, subject_kind, subject_id, event_type, actor, payload) VALUES
		('ev-billing-1', 1, 'work', ?, 'task', 'task-billing-alpha', 'task.claimed', 'agent-alpha', '{"task_id":"task-billing-alpha","summary":"Claimed billing write guard"}'),
		('ev-billing-2', 2, 'work', ?, 'task', 'task-billing-beta', 'task.claimed', 'agent-beta', '{"task_id":"task-billing-beta","summary":"Claimed billing retry refactor"}'),
		('ev-auth-1', 3, 'work', ?, 'task', 'task-auth-stale', 'task.updated', 'agent-beta', '{"task_id":"task-auth-stale","summary":"Updated rotated auth token handler"}'),
		('ev-unclassified-1', 4, 'work', ?, '', '', 'workspace.note', 'agent-alpha', '{"summary":"Unclassified scratch observation without task binding"}')`,
		earlierTS, earlierTS, earlierTS, recentTS)

	if err := db.Close(); err != nil {
		t.Fatalf("close sqlite db: %v", err)
	}

	return goldenFixtureRefs{
		repoDir:               repoDir,
		baseCommit:            baseCommit,
		validatedCommit:       validatedCommit,
		validatedTree:         validatedTree,
		headCommit:            headCommit,
		movedOriginMainCommit: movedOriginMainCommit,
	}
}

func TestReleaseGate_CapsuleFirstComprehension_GoldenScenario(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fx := buildGoldenGovernedWorkspace(t)
	report, err := RunComprehensionReleaseGate(ctx, ReleaseGateConfig{
		WorkspaceRoot:     fx.repoDir,
		PinnedBaselineRef: "origin/main",
		PinnedBaselineSHA: fx.baseCommit,
		ExpectFaults:      true,
	})
	if err != nil {
		t.Fatalf("RunComprehensionReleaseGate failed: %v", err)
	}

	if report.SchemaVersion != ComprehensionGateSchemaVersion {
		t.Fatalf("schema_version = %q, want %q", report.SchemaVersion, ComprehensionGateSchemaVersion)
	}
	if report.EvaluationMode != ComprehensionGateEvaluationMode {
		t.Fatalf("evaluation_mode = %q, want %q", report.EvaluationMode, ComprehensionGateEvaluationMode)
	}
	if report.HumanStudyClaimsSupported {
		t.Fatal("automated workspace qualification MUST declare human_study_claims_supported=false")
	}
	if !report.ReadOnlyInvariance.Invariant {
		t.Fatalf("read-only invariance violated: before=%s (%d files) after=%s (%d files)",
			report.ReadOnlyInvariance.BeforeSHA256, report.ReadOnlyInvariance.FileCountBefore,
			report.ReadOnlyInvariance.AfterSHA256, report.ReadOnlyInvariance.FileCountAfter)
	}
	if !report.ReadOnlyHTTPBoundary.AllRejectedWith405 {
		t.Fatalf("mutating HTTP probes were not all rejected with 405: %+v", report.ReadOnlyHTTPBoundary)
	}
	if report.FalseGreenPromotions != 0 {
		t.Fatalf("expected 0 false-green promotions, got %d", report.FalseGreenPromotions)
	}
	if report.InjectedHazardsCount != 6 || report.DetectedHazardsCount != 6 || report.DefectDetectionCompleteness != 1.0 {
		t.Fatalf("expected 6/6 (100%%) hazard detection, got %d/%d (%.2f%%):\n%+v",
			report.DetectedHazardsCount, report.InjectedHazardsCount, report.DefectDetectionCompleteness*100, report.FaultInjections)
	}
	for _, f := range report.FaultInjections {
		if !f.Detected || f.FalseGreenOccurred || len(f.EvidenceRefs) == 0 || len(f.SurfacedIn) == 0 {
			t.Fatalf("fault %s failed gate check: %+v", f.ID, f)
		}
	}
	if !report.EvidenceAuditability.AllClaimsLinkedToCanonicalSource || report.EvidenceAuditability.AuditabilityRatio != 1.0 {
		t.Fatalf("evidence auditability failed: %+v", report.EvidenceAuditability)
	}
	if !report.EvidenceAuditability.ZeroFabricatedCausalLinks {
		t.Fatal("expected zero_fabricated_causal_links=true")
	}
	if !report.DeterministicReplayVerified {
		t.Fatal("expected deterministic replay across independent read-only passes")
	}
	if report.GoldenScenario.CapsulesCount < 2 {
		t.Fatalf("expected >= 2 Evolution Capsules covering multi-spec intents, got %d", report.GoldenScenario.CapsulesCount)
	}
	if report.GoldenScenario.UnclassifiedEventsCount != 1 || report.GoldenScenario.UnclassifiedProofsCount < 1 {
		t.Fatalf("expected exactly 1 unclassified event and >=1 unclassified proof, got events=%d proofs=%d",
			report.GoldenScenario.UnclassifiedEventsCount, report.GoldenScenario.UnclassifiedProofsCount)
	}
	if report.GoldenScenario.UncommittedWorkspacesCount != 2 || !slices.Contains(report.GoldenScenario.ConflictingComponents, "internal/billing") {
		t.Fatalf("expected 2 uncommitted workspaces conflicting on internal/billing, got %+v", report.GoldenScenario)
	}
	if !report.Passed {
		t.Fatalf("expected overall release gate Passed=true, got %+v", report)
	}

	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	var decoded ComprehensionGateReport
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	if decoded.SchemaVersion != ComprehensionGateSchemaVersion || !decoded.Passed || decoded.DetectedHazardsCount != 6 {
		t.Fatalf("round-trip mismatch: %+v", decoded)
	}

	t.Logf("ISSUE #24 RELEASE GATE PASSED: schema=%s invariance=%v (files=%d sha256=%s) hazards=%d/%d (%.0f%%) false_greens=%d audited_claims=%d/%d capsules=%d unclassified=(ev=%d,prf=%d) uncommitted_ws=%d duration=%.2fms",
		report.SchemaVersion, report.ReadOnlyInvariance.Invariant, report.ReadOnlyInvariance.FileCountBefore,
		report.ReadOnlyInvariance.BeforeSHA256[:12], report.DetectedHazardsCount, report.InjectedHazardsCount,
		report.DefectDetectionCompleteness*100, report.FalseGreenPromotions,
		report.EvidenceAuditability.LinkedToCanonicalSource, report.EvidenceAuditability.TotalAuditedClaims,
		report.GoldenScenario.CapsulesCount, report.GoldenScenario.UnclassifiedEventsCount,
		report.GoldenScenario.UnclassifiedProofsCount, report.GoldenScenario.UncommittedWorkspacesCount,
		report.ExecutionDurationMs)
}

func TestReleaseGate_CleanVerifiedControl(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tmp := t.TempDir()
	originDir := filepath.Join(tmp, "origin.git")
	repoDir := filepath.Join(tmp, "clean-workspace")
	if err := os.MkdirAll(originDir, 0o755); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, originDir, "init", "--bare", "-b", "main")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repoDir, "init", "-b", "main")
	runTestGit(t, repoDir, "remote", "add", "origin", originDir)

	writeFixtureFile(t, repoDir, "go.mod", "module example.test/clean\n\ngo 1.24\n")
	writeFixtureFile(t, repoDir, "internal/core/core.go", "package core\n\nfunc OK() bool { return true }\n")
	writeFixtureFile(t, repoDir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n\n[repo]\nproduct_name = \"clean-workspace\"\nbase_branch = \"main\"\n")
	runTestGit(t, repoDir, "add", ".")
	runTestGit(t, repoDir, "commit", "-m", "chore: clean baseline")
	baseCommit := runTestGit(t, repoDir, "rev-parse", "HEAD")
	runTestGit(t, repoDir, "push", "-u", "origin", "main")

	runTestGit(t, repoDir, "checkout", "-b", "agent/alpha/clean-task")
	writeFixtureFile(t, repoDir, "internal/core/core.go", "package core\n\nfunc OK() bool { return true }\nfunc Version() string { return \"v1\" }\n")
	runTestGit(t, repoDir, "add", "internal/core/core.go")
	runTestGit(t, repoDir, "commit", "-m", "feat(core): add version helper")
	headCommit := runTestGit(t, repoDir, "rev-parse", "HEAD")
	headTree := runTestGit(t, repoDir, "rev-parse", "HEAD^{tree}")

	govDoc := map[string]any{
		"schema_version": "1.1.0",
		"change": map[string]any{
			"id":          "change_clean_control",
			"base_commit": baseCommit,
			"target_base": "origin/main",
		},
		"validation": map[string]any{
			"task_id":       "task-clean-1",
			"candidate_sha": headCommit,
			"tree_sha":      headTree,
			"base_sha":      baseCommit,
			"target_base":   "origin/main",
			"status":        "passed",
			"receipt_id":    "rcpt-clean-001",
		},
		"pr_plan": map[string]any{
			"previewed_commit": headCommit,
			"receipt_id":       "rcpt-clean-001",
		},
		"published": map[string]any{
			"commit_sha": headCommit,
			"receipt_id": "rcpt-clean-001",
		},
	}
	govBytes, _ := json.MarshalIndent(govDoc, "", "  ")
	writeFixtureFile(t, repoDir, ".decapod/governance.json", string(govBytes)+"\n")

	dbPath := filepath.Join(repoDir, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	initGovernedSQLiteSchema(t, db)
	nowTS := time.Now().UTC().Format(time.RFC3339)
	verArt := fmt.Sprintf(`[{"candidate_sha":%q,"task_revision":1,"lease_generation":1}]`, headCommit)
	for _, stmt := range []struct {
		q    string
		args []any
	}{
		{`INSERT INTO nodes (id, node_type, status, title, body, actor, created_at, updated_at) VALUES ('intent:clean-core', 'intent', 'active', 'Clean core version helper', 'Add Version() helper.', 'operator', ?, ?)`, []any{nowTS, nowTS}},
		{`INSERT INTO tasks (id, title, description, status, priority, owner, assigned_to, component, lease_expires_at, lease_generation, intent_anchor, revision, created_at, updated_at, lease_lifecycle) VALUES ('task-clean-1', 'Add Version() helper', 'Verified clean delivery', 'done', 'medium', 'agent-alpha', 'agent-alpha', 'internal/core', '', 1, 'intent:clean-core', 1, ?, ?, 'released')`, []any{nowTS, nowTS}},
		{`INSERT INTO claims (id, subject, kind, provenance, created_at) VALUES ('claim-clean-1', 'Core tests pass on exact candidate', 'verification', 'task-clean-1', ?)`, []any{nowTS}},
		{`INSERT INTO proof_events (event_id, claim_id, ts, surface, result, sla_seconds, candidate_sha) VALUES ('pe-clean-1', 'claim-clean-1', ?, 'go-test', 'pass', 60, ?)`, []any{nowTS, headCommit}},
		{`INSERT INTO task_verification (todo_id, proof_plan, verification_artifacts, last_verified_at, last_verified_status, last_verified_notes, verification_policy_days, updated_at, candidate_sha) VALUES ('task-clean-1', '["go test ./..."]', ?, ?, 'verified', 'Exact candidate verified', 7, ?, ?)`, []any{verArt, nowTS, nowTS, headCommit}},
		{`INSERT INTO obligations (id, intent_ref, risk_tier, required_proofs, state_commit_root, status, created_at, updated_at) VALUES ('ob-clean-1', 'intent:clean-core', 'low', '["claim-clean-1"]', ?, 'met', ?, ?)`, []any{headCommit, nowTS, nowTS}},
		{`INSERT INTO events (event_id, seq, stream, ts, subject_kind, subject_id, event_type, actor, payload) VALUES ('ev-clean-1', 1, 'work', ?, 'task', 'task-clean-1', 'task.completed', 'agent-alpha', '{"task_id":"task-clean-1","summary":"Completed clean helper"}')`, []any{nowTS}},
	} {
		if _, err := db.Exec(stmt.q, stmt.args...); err != nil {
			t.Fatalf("clean fixture SQL: %v", err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	report, err := RunComprehensionReleaseGate(ctx, ReleaseGateConfig{
		WorkspaceRoot:     repoDir,
		PinnedBaselineRef: "origin/main",
		PinnedBaselineSHA: baseCommit,
		ExpectFaults:      false,
	})
	if err != nil {
		t.Fatalf("clean control gate failed: %v", err)
	}
	if !report.Passed {
		t.Fatalf("expected clean verified control Passed=true, got %+v", report)
	}
	if report.FalseGreenPromotions != 0 {
		t.Fatalf("expected 0 false greens on clean control, got %d", report.FalseGreenPromotions)
	}
	for _, f := range report.FaultInjections {
		if f.Detected {
			t.Fatalf("false-positive fault %s detected on clean verified workspace: %+v", f.ID, f)
		}
	}
	if !report.ReadOnlyInvariance.Invariant || !report.DeterministicReplayVerified {
		t.Fatalf("invariance or determinism failed on clean control: %+v", report)
	}
}

func TestReleaseGate_LocalGitReadRefBounds(t *testing.T) {
	fx := buildGoldenGovernedWorkspace(t)

	if got := localgit.ReadRef(fx.repoDir, "refs/remotes/origin/main"); got != fx.movedOriginMainCommit {
		t.Fatalf("ReadRef(origin/main) = %q, want %q", got, fx.movedOriginMainCommit)
	}
	if got := localgit.ReadRef(fx.repoDir, "refs/heads/main"); got != fx.baseCommit {
		t.Fatalf("ReadRef(main) = %q, want %q", got, fx.baseCommit)
	}

	runTestGit(t, fx.repoDir, "pack-refs", "--all")
	if got := localgit.ReadRef(fx.repoDir, "refs/remotes/origin/main"); got != fx.movedOriginMainCommit {
		t.Fatalf("ReadRef(packed origin/main) = %q, want %q", got, fx.movedOriginMainCommit)
	}

	for _, hostile := range []string{"", "HEAD", "../HEAD", "refs/../HEAD", "/etc/passwd", "refs/heads/../../config"} {
		if got := localgit.ReadRef(fx.repoDir, hostile); got != "" {
			t.Fatalf("ReadRef(%q) MUST return empty string, got %q", hostile, got)
		}
	}
}
