package sqliteadapter

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func runCapsuleAdapterTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Test",
		"GIT_AUTHOR_EMAIL=test@decapodlabs.example",
		"GIT_COMMITTER_NAME=Darkmatter Test",
		"GIT_COMMITTER_EMAIL=test@decapodlabs.example",
		"GIT_TERMINAL_PROMPT=0",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

type fileFingerprint struct {
	Mode   fs.FileMode
	Size   int64
	SHA256 string
}

func snapshotDirFingerprints(t *testing.T, root string) map[string]fileFingerprint {
	t.Helper()
	out := map[string]fileFingerprint{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		fp := fileFingerprint{Mode: info.Mode(), Size: info.Size()}
		if info.Mode().IsRegular() {
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(raw)
			fp.SHA256 = hex.EncodeToString(sum[:])
		}
		out[filepath.ToSlash(rel)] = fp
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return out
}

func assertDirFingerprintsIdentical(t *testing.T, label string, before, after map[string]fileFingerprint) {
	t.Helper()
	if len(before) != len(after) {
		var added, removed []string
		for k := range after {
			if _, ok := before[k]; !ok {
				added = append(added, k)
			}
		}
		for k := range before {
			if _, ok := after[k]; !ok {
				removed = append(removed, k)
			}
		}
		t.Fatalf("%s mutated file set: added=%v removed=%v", label, added, removed)
	}
	for k, bv := range before {
		av, ok := after[k]
		if !ok {
			t.Fatalf("%s missing file after read: %s", label, k)
		}
		if bv != av {
			t.Fatalf("%s mutated %s: before=%+v after=%+v", label, k, bv, av)
		}
	}
}

func initFullDecapodSQLite(t *testing.T, dbPath, headCommit, headTree, baseCommit, branch, worktreeID string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	futureLease := time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339)
	nowTS := "2026-12-10T12:00:00Z"

	schema := `
		PRAGMA journal_mode = WAL;
		CREATE TABLE repository_scope (repository_key TEXT, organization_id TEXT, owner_name TEXT, repository_name TEXT);
		CREATE TABLE tasks (
			id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT,
			owner TEXT, assigned_to TEXT, tags TEXT, depends_on TEXT, blocks TEXT,
			parent_task_id TEXT, component TEXT, lease_expires_at TEXT, lease_generation INTEGER,
			intent_anchor TEXT, revision INTEGER, created_at TEXT, updated_at TEXT, completed_at TEXT, lease_lifecycle TEXT
		);
		CREATE TABLE task_dependencies (id TEXT, task_id TEXT, depends_on_task_id TEXT);
		CREATE TABLE task_tags (task_id TEXT, tag TEXT);
		CREATE TABLE task_owners (task_id TEXT, agent_id TEXT, claimed_at TEXT);
		CREATE TABLE task_verification (
			todo_id TEXT PRIMARY KEY, last_verified_status TEXT, last_verified_at TEXT,
			last_verified_notes TEXT, verification_artifacts TEXT
		);
		CREATE TABLE events (
			event_id TEXT PRIMARY KEY, seq INTEGER, ts TEXT, stream TEXT,
			subject_kind TEXT, subject_id TEXT, event_type TEXT, actor TEXT, payload TEXT
		);
		CREATE TABLE agents (agent_id TEXT PRIMARY KEY, trust_level TEXT, last_seen TEXT, status TEXT, updated_at TEXT);
		CREATE TABLE authoring_bindings (
			worktree_id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, branch TEXT, updated_at TEXT, lease_generation INTEGER
		);
		CREATE TABLE sessions (id TEXT PRIMARY KEY, title TEXT, actor TEXT, status TEXT, updated_at TEXT);
		CREATE TABLE claims (id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT, status TEXT);
		CREATE TABLE proof_events (event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT, candidate_sha TEXT, tree_sha TEXT);
		CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, action_fingerprint TEXT, actor TEXT, ts TEXT, scope TEXT);
		CREATE TABLE health_cache (claim_id TEXT PRIMARY KEY, computed_state TEXT);
		CREATE TABLE knowledge (id TEXT PRIMARY KEY, title TEXT, content TEXT, provenance TEXT, status TEXT, created_at TEXT, updated_at TEXT);
		CREATE TABLE decisions (id TEXT PRIMARY KEY, title TEXT, status TEXT, rationale TEXT, created_at TEXT, updated_at TEXT);
		CREATE TABLE obligations (id TEXT PRIMARY KEY, title TEXT, status TEXT, intent_ref TEXT, required_proofs TEXT, created_at TEXT, updated_at TEXT);
		CREATE TABLE obligation_edges (id TEXT, from_id TEXT, to_id TEXT);
		CREATE TABLE risk_zones (zone_id TEXT PRIMARY KEY, path_pattern TEXT, risk_level TEXT);
		CREATE TABLE nodes (id TEXT PRIMARY KEY, node_type TEXT, title TEXT, body TEXT, status TEXT, created_at TEXT, updated_at TEXT);
		CREATE TABLE node_edges (id TEXT, from_id TEXT, to_id TEXT, edge_type TEXT);
		CREATE TABLE reflexes (id TEXT PRIMARY KEY, name TEXT, trigger_pattern TEXT, description TEXT, status TEXT, updated_at TEXT);
		CREATE TABLE summaries (summary_hash TEXT PRIMARY KEY, scope TEXT, summary_text TEXT, ts TEXT);
		CREATE TABLE context_capsules (id TEXT PRIMARY KEY, topic TEXT, scope TEXT, summary TEXT, created_at TEXT);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	artifactsJSON := fmt.Sprintf(`[{"candidate_sha":%q,"tree_sha":%q,"base_sha":%q}]`, headCommit, headTree, baseCommit)
	inserts := []struct {
		q    string
		args []any
	}{
		{`INSERT INTO repository_scope VALUES ('decapodlabs/darkmatter', 'org_decapod', 'DecapodLabs', 'DecapodLabs/darkmatter')`, nil},
		{`INSERT INTO tasks VALUES ('todo_01', 'Build read-only adapter', 'Issue 9', 'in_progress', 'high', 'agent-9', 'agent-9', 'adapter', '', '', '', 'internal/sqliteadapter', ?, 3, 'intent:capsule-adapter', 4, ?, ?, '', 'claimed')`, []any{futureLease, nowTS, nowTS}},
		{`INSERT INTO tasks VALUES ('todo_00', 'Baseline foundation', 'Base', 'done', 'medium', 'agent-0', 'agent-0', '', '', '', '', 'internal/snapshot', '', 1, 'intent:capsule-adapter', 2, ?, ?, ?, 'released')`, []any{nowTS, nowTS, nowTS}},
		{`INSERT INTO task_dependencies VALUES ('dep_1', 'todo_01', 'todo_00')`, nil},
		{`INSERT INTO task_tags VALUES ('todo_01', 'readonly')`, nil},
		{`INSERT INTO task_owners VALUES ('todo_01', 'agent-9', ?)`, []any{nowTS}},
		{`INSERT INTO task_verification VALUES ('todo_01', 'passed', ?, 'Validated candidate on HEAD', ?)`, []any{nowTS, artifactsJSON}},
		{`INSERT INTO agents VALUES ('agent-9', 'verified', ?, 'active', ?)`, []any{nowTS, nowTS}},
		{`INSERT INTO authoring_bindings VALUES (?, 'todo_01', 'agent-9', ?, ?, 3)`, []any{worktreeID, branch, nowTS}},
		{`INSERT INTO sessions VALUES ('sess_1', 'Adapter Session', 'agent-9', 'active', ?)`, []any{nowTS}},
		{`INSERT INTO claims VALUES ('clm_1', 'Adapter performs zero SQLite writes', 'invariant', 'todo_01', ?, 'open')`, []any{nowTS}},
		{`INSERT INTO health_cache VALUES ('clm_1', 'passed')`, nil},
		{`INSERT INTO proof_events VALUES ('pe_stale', 'clm_1', ?, 'go-test', 'passed', ?, '')`, []any{nowTS, baseCommit}},
		{`INSERT INTO approvals VALUES ('appr_1', 'sha256:fp1', 'human-reviewer', ?, 'todo_01')`, []any{nowTS}},
		{`INSERT INTO knowledge VALUES ('kn_1', 'Adapter Contract', 'Read-only boundary notes', 'docs/architecture.md', 'active', ?, ?)`, []any{nowTS, nowTS}},
		{`INSERT INTO decisions VALUES ('dec_1', 'Keep adapter strictly read-only', 'accepted', 'No mutation path', ?, ?)`, []any{nowTS, nowTS}},
		{`INSERT INTO obligations VALUES ('obl_1', 'Zero write invariance', 'open', 'intent:capsule-adapter', '["clm_1"]', ?, ?)`, []any{nowTS, nowTS}},
		{`INSERT INTO risk_zones VALUES ('rz_1', 'internal/sqliteadapter/**', 'high')`, nil},
		{`INSERT INTO nodes VALUES ('intent:capsule-adapter', 'intent', 'Read-only Decapod Adapter', 'Deliver versioned read-only evidence', 'active', ?, ?)`, []any{nowTS, nowTS}},
		{`INSERT INTO summaries VALUES ('sumhash1234567890', 'repo', 'Context summary for issue #9', ?)`, []any{nowTS}},
		{`INSERT INTO context_capsules VALUES ('cap_1', 'interfaces', 'repo', 'Scoped interface context capsule', ?)`, []any{nowTS}},
		{`INSERT INTO events VALUES ('ev_1', 1, ?, 'context', 'task', 'todo_01', 'context.resolve', 'agent-9', '{"summary":"Resolved context for todo_01"}')`, []any{nowTS}},
		{`INSERT INTO events VALUES ('ev_2', 2, ?, 'governance', 'task', 'todo_01', 'artifacts.checkpoint', 'agent-9', '{"summary":"Checkpoint recorded"}')`, []any{nowTS}},
		{`INSERT INTO events VALUES ('ev_3', 3, ?, 'workspace_lifecycle', 'task', 'todo_00', 'authoring.release', 'agent-0', '{"worktree_id":"wt-old","branch":"agent/old/todo_00","lease_generation":1}')`, []any{nowTS}},
		{`INSERT INTO events VALUES ('ev_4', 4, ?, 'publication', 'task', 'todo_00', 'pr.published', 'agent-0', ?)`, []any{nowTS, fmt.Sprintf(`{"status":"merged","candidate_sha":%q,"target_ref":"origin/main","pr_url":"https://github.com/example/project/pull/154"}`, baseCommit)}},
	}
	for _, ins := range inserts {
		if _, err := db.Exec(ins.q, ins.args...); err != nil {
			t.Fatalf("insert %s failed: %v", ins.q, err)
		}
	}

	if _, err := db.Exec(`PRAGMA wal_checkpoint(PASSIVE)`); err != nil {
		t.Fatalf("wal check: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO task_tags VALUES ('todo_01', 'wal-active')`); err != nil {
		t.Fatalf("wal write: %v", err)
	}
}

func TestReadAdapterEvidenceRealWorktreeCompleteAndByteIdenticalInvariance(t *testing.T) {
	ctx := context.Background()
	parentDir := t.TempDir()
	mainRepo := filepath.Join(parentDir, "repo")
	wtDir := filepath.Join(parentDir, "worktree-agent-9")

	if err := os.MkdirAll(mainRepo, 0o755); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, mainRepo, "init", "-b", "main")
	runCapsuleAdapterTestGit(t, mainRepo, "remote", "add", "origin", "https://github.com/DecapodLabs/darkmatter.git")
	if err := os.WriteFile(filepath.Join(mainRepo, "README.md"), []byte("# darkmatter\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, mainRepo, "add", "README.md")
	runCapsuleAdapterTestGit(t, mainRepo, "commit", "-m", "initial baseline")
	baseCommit := runCapsuleAdapterTestGit(t, mainRepo, "rev-parse", "HEAD")

	branch := "agent/agent-9/todo_01-capsule-evidence"
	runCapsuleAdapterTestGit(t, mainRepo, "worktree", "add", "-b", branch, wtDir, "main")

	specsDir := filepath.Join(wtDir, ".decapod", "managed", "specs")
	if err := os.MkdirAll(specsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(specsDir, "INTENT.md"), []byte("# Intent\n<!-- decapod:codebase-attestation:abc -->\nRead-only adapter.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(specsDir, "INTERFACES.md"), []byte("# Interfaces\nInitial spec.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgContent := `
[proof.required_profile]
id = "repo.pr-readiness.v1"

[[proof.commands]]
name = "go-test"
description = "Full Go unit and integration test suite"
required = true
`
	if err := os.WriteFile(filepath.Join(wtDir, ".decapod", "config.toml"), []byte(cfgContent), 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, wtDir, "add", ".decapod")
	runCapsuleAdapterTestGit(t, wtDir, "commit", "-m", "add decapod specs and config")

	headCommit := runCapsuleAdapterTestGit(t, wtDir, "rev-parse", "HEAD")
	headTree := runCapsuleAdapterTestGit(t, wtDir, "rev-parse", "HEAD^{tree}")

	govJSON := fmt.Sprintf(`{
  "schema_version": "1.0.0",
  "baseline": {
    "accepted_commit": %q,
    "unresolved": {
      "claim:zero-writes": {
        "statement": "Read-only adapter performs zero repository or SQLite mutations.",
        "falsifier": "Any file or SQLite/WAL byte changes after observation.",
        "status": "open"
      }
    }
  },
  "change": {
    "id": "change_issue9",
    "base_commit": %q,
    "target_base": "origin/main"
  },
  "intents": {
    "intent:capsule-adapter": {
      "id": "intent:capsule-adapter",
      "raw_intent": "Deliver Decapod read-only adapter (#9)",
      "refined_intent": "Expose typed versioned read-only workspace and capsule evidence.",
      "status": "refined",
      "boundaries": ["isolated worktree"],
      "constraints": ["read-only"],
      "instruction_origin": {"source_ref": "issue:9"}
    }
  },
  "sections": {
    "plan": {
      "title": "Read-only Decapod Adapter",
      "intent": "Expose typed versioned read-only workspace and capsule evidence.",
      "state": "APPROVED",
      "todo_ids": ["todo_01"],
      "proof_hooks": ["decapod validate"],
      "updated_at": "2026-12-10T12:00:00Z"
    },
    "trajectory": {
      "run_id": "run_issue9",
      "task_id": "todo_01",
      "intent_id": "intent:capsule-adapter",
      "destination": "pull request",
      "inspected_files": ["internal/sqliteadapter/adapter.go"],
      "modified_files": ["internal/sqliteadapter/capsule_adapter.go"],
      "checks": [{"name": "go-test", "status": "passed"}]
    },
    "validation": {
      "receipt_id": "val_head_match",
      "candidate_sha": %q,
      "tree_sha": %q,
      "base_sha": %q,
      "status": "passed",
      "validated_at": "2026-12-10T12:05:00Z"
    },
    "publication": {
      "status": "pending_pr",
      "candidate_sha": %q,
      "target_ref": "origin/main",
      "recorded_at": "2026-12-10T12:06:00Z"
    }
  }
}`, baseCommit, baseCommit, headCommit, headTree, baseCommit, headCommit)
	if err := os.WriteFile(filepath.Join(wtDir, ".decapod", "governance.json"), []byte(govJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(wtDir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	stagedBytes := []byte("package pkg\nconst Staged = true\n")
	if err := os.WriteFile(filepath.Join(wtDir, "pkg", "staged.go"), stagedBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, wtDir, "add", "pkg/staged.go")

	if err := os.WriteFile(filepath.Join(specsDir, "INTERFACES.md"), []byte("# Interfaces\nUpdated with /api/v1/adapter/evidence.\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	untrackedBytes := []byte("package pkg\nconst Untracked = true\n")
	if err := os.WriteFile(filepath.Join(wtDir, "pkg", "untracked.go"), untrackedBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(wtDir, ".decapod", "data", "decapod.db")
	initFullDecapodSQLite(t, dbPath, headCommit, headTree, baseCommit, branch, "wt_agent_9_01")

	beforeMain := snapshotDirFingerprints(t, mainRepo)
	beforeWT := snapshotDirFingerprints(t, wtDir)

	reader := New(wtDir)
	fixedNow := time.Date(2026, 12, 10, 12, 30, 0, 0, time.UTC)
	ev, err := reader.ReadAdapterEvidence(ctx, AdapterEvidenceOptions{ObservedAt: fixedNow})
	if err != nil {
		t.Fatalf("ReadAdapterEvidence failed: %v", err)
	}
	_ = reader.AdapterEvidenceWatermark(ctx)

	afterMain := snapshotDirFingerprints(t, mainRepo)
	afterWT := snapshotDirFingerprints(t, wtDir)
	assertDirFingerprintsIdentical(t, "mainRepo", beforeMain, afterMain)
	assertDirFingerprintsIdentical(t, "linkedWorktree", beforeWT, afterWT)

	if ev.SchemaVersion != snapshot.DecapodAdapterEvidenceSchema {
		t.Fatalf("schema = %q, want %q", ev.SchemaVersion, snapshot.DecapodAdapterEvidenceSchema)
	}
	if !ev.Authority.ReadOnly || ev.Authority.CanUpgradeClaimsToVerified || ev.Authority.CanInventMissingLinks || ev.Authority.LocalVsCloudAtomicityClaimed {
		t.Fatalf("authority boundary violated: %+v", ev.Authority)
	}

	if !ev.Source.IsLinkedWorktree || ev.Source.WorktreeID != "wt_agent_9_01" {
		t.Fatalf("expected linked worktree identity wt_agent_9_01, got linked=%v id=%q", ev.Source.IsLinkedWorktree, ev.Source.WorktreeID)
	}
	if ev.Source.Branch != branch || ev.Source.HeadCommit != headCommit || ev.Source.HeadTree != headTree {
		t.Fatalf("head binding mismatch: branch=%q head=%q tree=%q", ev.Source.Branch, ev.Source.HeadCommit, ev.Source.HeadTree)
	}
	if ev.Source.PinnedBaseline == nil || ev.Source.PinnedBaseline.CommitSHA != baseCommit || ev.Source.PinnedBaseline.Ref != "origin/main" || ev.Source.PinnedBaseline.MatchesHead {
		t.Fatalf("pinned baseline mismatch: %+v", ev.Source.PinnedBaseline)
	}
	if ev.Source.SchemaCompatibility != "compatible" || ev.Source.LatestEventSeq != 4 {
		t.Fatalf("expected compatible schema and seq=4, got compat=%q seq=%d", ev.Source.SchemaCompatibility, ev.Source.LatestEventSeq)
	}

	if !ev.Workspace.Available || !ev.Workspace.Dirty || ev.Workspace.StagedCount < 1 || ev.Workspace.UnstagedCount < 1 || ev.Workspace.UntrackedCount < 1 {
		t.Fatalf("live workspace state incomplete: %+v", ev.Workspace)
	}
	wantStagedSHA := sha256.Sum256(stagedBytes)
	wantUntrackedSHA := sha256.Sum256(untrackedBytes)
	foundStaged, foundUntracked, foundSpec := false, false, false
	for _, f := range ev.Workspace.Files {
		switch f.Path {
		case "pkg/staged.go":
			foundStaged = true
			if f.State != "staged" || f.SHA256 != hex.EncodeToString(wantStagedSHA[:]) || f.DigestStatus != "computed" {
				t.Fatalf("staged file digest mismatch: %+v", f)
			}
		case "pkg/untracked.go":
			foundUntracked = true
			if f.State != "untracked" || f.SHA256 != hex.EncodeToString(wantUntrackedSHA[:]) || f.DigestStatus != "computed" {
				t.Fatalf("untracked file digest mismatch: %+v", f)
			}
		case ".decapod/managed/specs/INTERFACES.md":
			foundSpec = true
			if f.State != "unstaged" || f.DigestStatus != "computed" {
				t.Fatalf("unstaged spec mismatch: %+v", f)
			}
		}
	}
	if !foundStaged || !foundUntracked || !foundSpec {
		t.Fatalf("missing expected live worktree files: staged=%v untracked=%v spec=%v", foundStaged, foundUntracked, foundSpec)
	}

	if len(ev.Inputs.HumanIntents) == 0 || len(ev.Inputs.LivingSpecs) < 2 || len(ev.Inputs.Objectives) < 3 ||
		len(ev.Inputs.ContextConsultations) < 4 || len(ev.Inputs.Custody) < 3 || len(ev.Inputs.RecordedChanges) < 2 ||
		len(ev.Inputs.CodeContractRefs) < 4 || len(ev.Inputs.ValidationPlans) < 2 || len(ev.Inputs.VerificationReceipts) < 5 ||
		len(ev.Inputs.PRPlans) == 0 || len(ev.Inputs.PublicationOutcomes) < 2 {
		t.Fatalf("incomplete canonical inputs: intents=%d specs=%d obj=%d ctx=%d custody=%d changes=%d refs=%d valplans=%d receipts=%d prplans=%d pubs=%d",
			len(ev.Inputs.HumanIntents), len(ev.Inputs.LivingSpecs), len(ev.Inputs.Objectives),
			len(ev.Inputs.ContextConsultations), len(ev.Inputs.Custody), len(ev.Inputs.RecordedChanges),
			len(ev.Inputs.CodeContractRefs), len(ev.Inputs.ValidationPlans), len(ev.Inputs.VerificationReceipts),
			len(ev.Inputs.PRPlans), len(ev.Inputs.PublicationOutcomes))
	}

	ci := ev.CapsuleInputs
	if len(ci.IntendedImpact) == 0 || len(ci.AffectedBehaviorContracts) < 3 || len(ci.RequirementLinks) < 2 ||
		len(ci.ImplementationLinks) < 3 || len(ci.Uncertainty) == 0 || len(ci.ProofJudgments) < 4 {
		t.Fatalf("incomplete capsule inputs: impact=%d contracts=%d req=%d impl=%d unc=%d judgments=%d",
			len(ci.IntendedImpact), len(ci.AffectedBehaviorContracts), len(ci.RequirementLinks),
			len(ci.ImplementationLinks), len(ci.Uncertainty), len(ci.ProofJudgments))
	}
	if ci.Provenance.AtomicAcrossSources || ci.Provenance.LocalCloudIdentityBinding == "" {
		t.Fatalf("unexpected provenance: %+v", ci.Provenance)
	}

	for _, j := range ci.ProofJudgments {
		if j.Verdict == "verified_current" || j.CanCertifyCurrentWorkspace {
			t.Fatalf("dirty worktree must never produce verified_current judgment: %+v", j)
		}
	}
}

func TestReadAdapterEvidenceZeroPromotionOfUnverifiedAndCleanVerifiedReceipt(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	runCapsuleAdapterTestGit(t, repo, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "app.go"), []byte("package app\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, repo, "add", "app.go")
	runCapsuleAdapterTestGit(t, repo, "commit", "-m", "baseline")
	baseCommit := runCapsuleAdapterTestGit(t, repo, "rev-parse", "HEAD")

	if err := os.WriteFile(filepath.Join(repo, "app.go"), []byte("package app\nconst V = 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, repo, "add", "app.go")
	runCapsuleAdapterTestGit(t, repo, "commit", "-m", "candidate")
	headCommit := runCapsuleAdapterTestGit(t, repo, "rev-parse", "HEAD")
	headTree := runCapsuleAdapterTestGit(t, repo, "rev-parse", "HEAD^{tree}")

	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte(".decapod/data/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, repo, "add", ".gitignore")
	runCapsuleAdapterTestGit(t, repo, "commit", "-m", "ignore runtime data")
	headCommit = runCapsuleAdapterTestGit(t, repo, "rev-parse", "HEAD")
	headTree = runCapsuleAdapterTestGit(t, repo, "rev-parse", "HEAD^{tree}")

	dbPath := filepath.Join(repo, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, last_verified_status TEXT, last_verified_at TEXT, verification_artifacts TEXT);
		CREATE TABLE claims (id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT, status TEXT);
		CREATE TABLE health_cache (claim_id TEXT PRIMARY KEY, computed_state TEXT);
		CREATE TABLE proof_events (event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT, candidate_sha TEXT, tree_sha TEXT);
		CREATE TABLE approvals (approval_id TEXT PRIMARY KEY, action_fingerprint TEXT, actor TEXT, ts TEXT, scope TEXT);

		INSERT INTO tasks VALUES ('task_verified', 'Clean verified task', 'done');
		INSERT INTO tasks VALUES ('task_unbound', 'Legacy unbound pass', 'done');
		INSERT INTO tasks VALUES ('task_no_proof', 'Task with zero receipts', 'in_progress');

		INSERT INTO task_verification VALUES ('task_verified', 'passed', '2026-12-10T12:00:00Z', ?);
		INSERT INTO task_verification VALUES ('task_unbound', 'passed', '2026-12-10T12:00:00Z', '[]');
		INSERT INTO claims VALUES ('claim_open', 'Unverified claim with green health cache', 'invariant', 'task_no_proof', '2026-12-10T12:00:00Z', 'open');
		INSERT INTO health_cache VALUES ('claim_open', 'passed');
		INSERT INTO approvals VALUES ('appr_1', 'fp_1', 'reviewer', '2026-12-10T12:00:00Z', 'task_no_proof');
		INSERT INTO proof_events VALUES ('pe_stale', 'claim_open', '2026-12-10T11:00:00Z', 'ci', 'passed', ?, '');
		INSERT INTO proof_events VALUES ('pe_failed', 'claim_open', '2026-12-10T12:01:00Z', 'ci', 'failed', ?, ?);
	`, fmt.Sprintf(`[{"candidate_sha":%q,"tree_sha":%q}]`, headCommit, headTree), baseCommit, headCommit, headTree)
	if closeErr := db.Close(); err != nil || closeErr != nil {
		t.Fatalf("db setup: %v / %v", err, closeErr)
	}

	ev, err := New(repo).ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
	if err != nil {
		t.Fatalf("ReadAdapterEvidence: %v", err)
	}
	if ev.Workspace.Dirty {
		t.Fatalf("expected clean worktree, got dirty files: %+v", ev.Workspace.Files)
	}

	byID := map[string]snapshot.ProofJudgment{}
	for _, j := range ev.CapsuleInputs.ProofJudgments {
		byID[j.JudgmentID] = j
	}

	if j, ok := byID["judgment:verify:task_verified"]; !ok || j.Verdict != "verified_current" || !j.CanCertifyCurrentWorkspace || j.HistoricalVsCurrent != "current" {
		t.Fatalf("expected verified_current for task_verified, got %+v", j)
	}

	if j, ok := byID["judgment:verify:task_unbound"]; !ok || j.Verdict != "unknown_binding" || j.CanCertifyCurrentWorkspace || j.CandidateSHA != "" {
		t.Fatalf("unbound receipt must not promote or fill HEAD: %+v", j)
	}

	if j, ok := byID["judgment:claim:claim_open"]; !ok || j.Verdict != "unverified_claim_only" || j.CanCertifyCurrentWorkspace {
		t.Fatalf("claim/health_cache must not promote: %+v", j)
	}

	if j, ok := byID["judgment:approval:appr_1"]; !ok || j.Verdict != "unverified_claim_only" || j.CanCertifyCurrentWorkspace {
		t.Fatalf("approval must not promote: %+v", j)
	}

	if j, ok := byID["judgment:pe_stale"]; !ok || j.Verdict != "historical_stale" || j.CanCertifyCurrentWorkspace || j.HistoricalVsCurrent != "historical" {
		t.Fatalf("stale proof_event must be historical_stale: %+v", j)
	}

	if j, ok := byID["judgment:pe_failed"]; !ok || j.Verdict != "failed" || j.CanCertifyCurrentWorkspace {
		t.Fatalf("failed proof_event must remain failed: %+v", j)
	}

	if j, ok := byID["judgment:missing:task_no_proof"]; !ok || j.Verdict != "missing_proof" || j.CanCertifyCurrentWorkspace {
		t.Fatalf("expected missing_proof for task_no_proof, got %+v", j)
	}
}

func TestReadAdapterEvidenceMissingPartialAndUnsupportedTablesGracefulDegradation(t *testing.T) {
	ctx := context.Background()

	t.Run("partial_legacy_tables_distinguish_missing_from_empty", func(t *testing.T) {
		repo := t.TempDir()
		runCapsuleAdapterTestGit(t, repo, "init", "-b", "main")
		dbPath := filepath.Join(repo, ".decapod", "data", "decapod.db")
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(`
			CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT);
			CREATE TABLE claims (id TEXT PRIMARY KEY, subject TEXT, kind TEXT, provenance TEXT, created_at TEXT);
			INSERT INTO tasks VALUES ('t1', 'Partial store task', 'open');
		`)
		_ = db.Close()
		if err != nil {
			t.Fatal(err)
		}

		ev, err := New(repo).ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
		if err != nil {
			t.Fatalf("ReadAdapterEvidence: %v", err)
		}
		if ev.Source.SchemaCompatibility != "partial_legacy" || ev.Source.SourceQuality != "partial" {
			t.Fatalf("expected partial_legacy/partial, got compat=%q quality=%q", ev.Source.SchemaCompatibility, ev.Source.SourceQuality)
		}
		cov := map[string]snapshot.TableCoverageStatus{}
		for _, c := range ev.Source.TableCoverage {
			cov[c.Table] = c
		}
		if cov["tasks"].Status != "observed" || cov["tasks"].RowCount != 1 {
			t.Fatalf("expected tasks observed row=1, got %+v", cov["tasks"])
		}
		if cov["claims"].Status != "observed" || cov["claims"].RowCount != 0 {
			t.Fatalf("expected empty claims observed row=0, got %+v", cov["claims"])
		}
		if cov["obligations"].Status != "missing" || cov["task_verification"].Status != "missing" {
			t.Fatalf("expected missing tables distinguished from empty: obl=%+v tv=%+v", cov["obligations"], cov["task_verification"])
		}
		if len(ev.Inputs.Objectives) != 1 || ev.Inputs.Objectives[0].ID != "t1" {
			t.Fatalf("expected surviving task t1, got %+v", ev.Inputs.Objectives)
		}
	})

	t.Run("unsupported_sqlite_schema_never_returns_silent_empty_complete", func(t *testing.T) {
		repo := t.TempDir()
		runCapsuleAdapterTestGit(t, repo, "init", "-b", "main")
		dbPath := filepath.Join(repo, ".decapod", "data", "decapod.db")
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(`CREATE TABLE unrelated_meta (k TEXT PRIMARY KEY, v TEXT); INSERT INTO unrelated_meta VALUES ('a','b');`)
		_ = db.Close()
		if err != nil {
			t.Fatal(err)
		}

		ev, err := New(repo).ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
		if err != nil {
			t.Fatalf("ReadAdapterEvidence: %v", err)
		}
		if ev.Source.SchemaCompatibility != "unsupported" || ev.Source.SourceQuality != "schema_unsupported" || ev.Source.Freshness != "disconnected" {
			t.Fatalf("unsupported schema not disclosed: compat=%q quality=%q freshness=%q", ev.Source.SchemaCompatibility, ev.Source.SourceQuality, ev.Source.Freshness)
		}
		foundErr := false
		for _, te := range ev.Source.TypedErrors {
			if te.Code == "SQLITE_SCHEMA_UNSUPPORTED" {
				foundErr = true
			}
		}
		if !foundErr {
			t.Fatalf("expected SQLITE_SCHEMA_UNSUPPORTED typed error, got %+v", ev.Source.TypedErrors)
		}
	})

	t.Run("query_error_on_skewed_table_preserves_surviving_tables", func(t *testing.T) {
		repo := t.TempDir()
		runCapsuleAdapterTestGit(t, repo, "init", "-b", "main")
		dbPath := filepath.Join(repo, ".decapod", "data", "decapod.db")
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatal(err)
		}

		_, err = db.Exec(`
			CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT);
			CREATE TABLE approvals (broken_col TEXT);
			INSERT INTO tasks VALUES ('t_ok', 'Surviving task', 'open');
		`)
		_ = db.Close()
		if err != nil {
			t.Fatal(err)
		}

		ev, err := New(repo).ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
		if err != nil {
			t.Fatalf("ReadAdapterEvidence: %v", err)
		}
		if ev.Source.Freshness != "degraded" || ev.Source.SourceQuality != "degraded" {
			t.Fatalf("expected degraded freshness/quality on table query error, got %q / %q", ev.Source.Freshness, ev.Source.SourceQuality)
		}
		if len(ev.Inputs.Objectives) != 1 || ev.Inputs.Objectives[0].ID != "t_ok" {
			t.Fatalf("surviving task lost after skewed table error: %+v", ev.Inputs.Objectives)
		}
		foundSkew := false
		for _, c := range ev.Source.TableCoverage {
			if c.Table == "approvals" && c.Status == "query_error" {
				foundSkew = true
			}
		}
		if !foundSkew {
			t.Fatalf("expected approvals query_error in table_coverage: %+v", ev.Source.TableCoverage)
		}
	})
}

func TestReadAdapterEvidencePathSecurityAndSymlinkEscapeRejection(t *testing.T) {
	ctx := context.Background()
	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secretFile, []byte("TOP_SECRET_OUTSIDE_REPO"), 0o600); err != nil {
		t.Fatal(err)
	}
	externalDB := filepath.Join(outside, "external.db")
	db, err := sql.Open("sqlite", externalDB)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT); INSERT INTO tasks VALUES ('leak', 'Should not leak', 'open');`)
	_ = db.Close()

	repo := t.TempDir()
	runCapsuleAdapterTestGit(t, repo, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "ok.txt"), []byte("ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, repo, "add", "ok.txt")
	runCapsuleAdapterTestGit(t, repo, "commit", "-m", "init")

	if err := os.Symlink(secretFile, filepath.Join(repo, "escape_link.txt")); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(repo, ".decapod", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(externalDB, filepath.Join(repo, ".decapod", "data", "decapod.db")); err != nil {
		t.Fatal(err)
	}

	ev, err := New(repo).ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
	if err != nil {
		t.Fatalf("ReadAdapterEvidence: %v", err)
	}
	if len(ev.Inputs.Objectives) != 0 {
		t.Fatalf("external symlinked SQLite leaked tasks: %+v", ev.Inputs.Objectives)
	}
	hasUnreadableErr := slices.ContainsFunc(ev.Source.TypedErrors, func(te snapshot.AdapterTypedError) bool {
		return te.Code == "SQLITE_STORE_UNREADABLE"
	})
	if !hasUnreadableErr {
		t.Fatalf("expected SQLITE_STORE_UNREADABLE for escaped DB symlink, got %+v", ev.Source.TypedErrors)
	}
	for _, f := range ev.Workspace.Files {
		if f.Path == "escape_link.txt" && (f.SHA256 != "" || f.DigestStatus != "non_regular") {
			t.Fatalf("symlink escape must not be hashed: %+v", f)
		}
	}
}

func TestReadAdapterEvidenceWatermarkInvalidationOnLiveEditsAndMovingBaseline(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	runCapsuleAdapterTestGit(t, repo, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("v1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, repo, "add", "a.txt")
	runCapsuleAdapterTestGit(t, repo, "commit", "-m", "v1")

	reader := New(repo)
	ev1, err := reader.ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wm1 := ev1.Source.Watermark

	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("v2-dirty\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ev2, err := reader.ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if ev2.Source.Watermark == wm1 || !ev2.Workspace.Dirty {
		t.Fatalf("unstaged edit failed to invalidate watermark: wm1=%q wm2=%q dirty=%v", wm1, ev2.Source.Watermark, ev2.Workspace.Dirty)
	}

	runCapsuleAdapterTestGit(t, repo, "add", "a.txt")
	runCapsuleAdapterTestGit(t, repo, "commit", "-m", "v2")
	ev3, err := reader.ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if ev3.Source.Watermark == ev2.Source.Watermark || ev3.Source.HeadCommit == ev1.Source.HeadCommit || ev3.Workspace.Dirty {
		t.Fatalf("moving HEAD failed to refresh evidence: wm2=%q wm3=%q head1=%q head3=%q",
			ev2.Source.Watermark, ev3.Source.Watermark, ev1.Source.HeadCommit, ev3.Source.HeadCommit)
	}
	if !strings.Contains(ev3.Source.Watermark, "head:") {
		t.Fatalf("expected head segment in watermark: %q", ev3.Source.Watermark)
	}
}

func TestReadAdapterEvidenceActiveWALUncheckpointedReadOnlyInvariance(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	runCapsuleAdapterTestGit(t, repo, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "f.txt"), []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runCapsuleAdapterTestGit(t, repo, "add", "f.txt")
	runCapsuleAdapterTestGit(t, repo, "commit", "-m", "init")

	dbPath := filepath.Join(repo, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	writer, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()

	if _, err := writer.Exec(`
		PRAGMA journal_mode = WAL;
		PRAGMA wal_autocheckpoint = 0;
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT);
		INSERT INTO tasks VALUES ('wal_task_1', 'Committed in active WAL', 'in_progress');
	`); err != nil {
		t.Fatal(err)
	}

	walPath := dbPath + "-wal"
	walInfo, err := os.Stat(walPath)
	if err != nil || walInfo.Size() == 0 {
		t.Fatalf("expected non-empty active WAL before read, err=%v info=%v", err, walInfo)
	}
	dbBefore, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	walBefore, err := os.ReadFile(walPath)
	if err != nil {
		t.Fatal(err)
	}
	dbBeforeSum := sha256.Sum256(dbBefore)
	walBeforeSum := sha256.Sum256(walBefore)

	ev, err := New(repo).ReadAdapterEvidence(ctx, AdapterEvidenceOptions{})
	if err != nil {
		t.Fatalf("ReadAdapterEvidence over active WAL: %v", err)
	}
	if len(ev.Inputs.Objectives) != 1 || ev.Inputs.Objectives[0].ID != "wal_task_1" {
		t.Fatalf("expected active WAL task wal_task_1, got %+v", ev.Inputs.Objectives)
	}

	dbAfter, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	walAfter, err := os.ReadFile(walPath)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(dbAfter) != dbBeforeSum {
		t.Fatalf("decapod.db bytes changed during read-only active-WAL inspection")
	}
	if sha256.Sum256(walAfter) != walBeforeSum {
		t.Fatalf("decapod.db-wal bytes changed (or checkpointed) during read-only active-WAL inspection")
	}
}
