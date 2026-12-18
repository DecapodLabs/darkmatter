package sqliteadapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func runTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Test",
		"GIT_AUTHOR_EMAIL=test@decapod.local",
		"GIT_COMMITTER_NAME=Darkmatter Test",
		"GIT_COMMITTER_EMAIL=test@decapod.local",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func setupDeliveryGitSQLiteRepo(t *testing.T) (repoDir, baseSHA, branchHeadSHA string, db *sql.DB) {
	t.Helper()
	repoDir = t.TempDir()
	runTestGit(t, repoDir, "init", "-b", "main")
	if err := os.MkdirAll(filepath.Join(repoDir, "internal", "snapshot"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repoDir, "add", "README.md")
	runTestGit(t, repoDir, "commit", "-m", "chore: initial main commit")
	baseSHA = runTestGit(t, repoDir, "rev-parse", "HEAD")

	runTestGit(t, repoDir, "checkout", "-b", "agent/dm-20/todo_delivery")
	if err := os.WriteFile(filepath.Join(repoDir, "internal", "snapshot", "delivery.go"), []byte("package snapshot\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "unclassified.txt"), []byte("misc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repoDir, "add", "internal/snapshot/delivery.go", "unclassified.txt")
	runTestGit(t, repoDir, "commit", "-m", "feat(snapshot): implement task_delivery")
	branchHeadSHA = runTestGit(t, repoDir, "rev-parse", "HEAD")

	dbDir := filepath.Join(repoDir, ".decapod", "data")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dbDir, "decapod.db")
	var err error
	db, err = sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	schema := `
	CREATE TABLE tasks (
		id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT,
		priority TEXT, owner TEXT, assigned_to TEXT, component TEXT,
		intent_anchor TEXT, revision INTEGER, created_at TEXT, updated_at TEXT
	);
	CREATE TABLE events (
		event_id TEXT PRIMARY KEY, seq INTEGER, ts TEXT, stream TEXT,
		event_type TEXT, actor TEXT, subject_id TEXT, payload TEXT
	);
	CREATE TABLE obligations (
		id TEXT PRIMARY KEY, title TEXT, description TEXT, provenance TEXT,
		status TEXT, updated_at TEXT, required_proofs TEXT
	);
	INSERT INTO tasks (id, title, description, status, priority, owner, assigned_to, component, intent_anchor, revision, created_at, updated_at)
	VALUES ('task_delivery', 'Implement delivery narrative', 'Capsule PR preview', 'done', 'high', 'agent-dm', 'agent-dm', 'internal/snapshot', 'intent:dm-20', 2, '2026-12-10T10:00:00Z', '2026-12-10T11:00:00Z');
	INSERT INTO obligations (id, title, description, provenance, status, updated_at, required_proofs)
	VALUES ('obl_delivery', 'Separate plan from published PR', 'No invented metadata', 'intent:dm-20', 'open', '2026-12-10T11:00:00Z', '["prf_required_check"]');
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("seed sqlite: %v", err)
	}
	return repoDir, baseSHA, branchHeadSHA, db
}

func writeGovJSON(t *testing.T, repoDir string, doc map[string]any) {
	t.Helper()
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, ".decapod", "governance.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestObserveDeliveryWorkspaceAllCasesEndToEnd(t *testing.T) {
	ctx := context.Background()
	repoDir, baseSHA, head1, db := setupDeliveryGitSQLiteRepo(t)
	reader := New(repoDir)

	if err := os.WriteFile(filepath.Join(repoDir, "dirty_local.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap, err := reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatalf("ReadSnapshot no_pr: %v", err)
	}
	d := snap.ProspectiveDelivery
	if d == nil || d.DeliveryStatus != snapshot.DeliveryStatusNoPR {
		t.Fatalf("expected no_pr, got %+v", d)
	}
	if d.RecordedPRPlan != nil || d.PublishedPR != nil {
		t.Fatalf("no_pr must not invent plan or published_pr: plan=%+v pr=%+v", d.RecordedPRPlan, d.PublishedPR)
	}
	if !d.UncommittedWorkOmitted || !slices.Contains(d.DriftFlags, snapshot.DriftFlagUncommittedWorkOmitted) {
		t.Fatalf("expected uncommitted_work_omitted flagged, got omitted=%v flags=%v", d.UncommittedWorkOmitted, d.DriftFlags)
	}
	if len(d.UnclassifiedChanges.Files) == 0 {
		t.Fatalf("expected unclassified file visible, got %+v", d.UnclassifiedChanges)
	}
	if err := os.Remove(filepath.Join(repoDir, "dirty_local.go")); err != nil {
		t.Fatal(err)
	}

	writeGovJSON(t, repoDir, map[string]any{
		"change": map[string]any{
			"id":          "chg_dm20",
			"base_commit": baseSHA,
			"target_base": "main",
		},
		"sections": map[string]any{
			"plan": map[string]any{
				"title":               "Prospective delivery narrative (#20)",
				"intent":              "Capsule-first PR preview",
				"state":               "APPROVED",
				"planned_scope_paths": []string{"internal/snapshot/delivery.go"},
				"todo_ids":            []string{"task_delivery"},
				"proof_hooks":         []string{"decapod validate"},
			},
		},
	})
	snap, err = reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatalf("ReadSnapshot plan_only: %v", err)
	}
	d = snap.ProspectiveDelivery
	if d.DeliveryStatus != snapshot.DeliveryStatusPlanOnly || d.PublishedPR != nil || d.RecordedPRPlan == nil || d.RecordedPRPlan.IsPublished {
		t.Fatalf("expected strict plan_only with nil published_pr, got status=%s plan=%+v pr=%+v", d.DeliveryStatus, d.RecordedPRPlan, d.PublishedPR)
	}

	writeGovJSON(t, repoDir, map[string]any{
		"change": map[string]any{
			"id":          "chg_dm20",
			"base_commit": baseSHA,
			"target_base": "main",
		},
		"sections": map[string]any{
			"plan": map[string]any{
				"title":               "Prospective delivery narrative (#20)",
				"state":               "APPROVED",
				"planned_scope_paths": []string{"internal/snapshot/delivery.go"},
				"proof_hooks":         []string{"decapod validate"},
			},
		},
		"validation": map[string]any{
			"receipt_id":    "val_1",
			"status":        "passed",
			"candidate_sha": head1,
			"base_sha":      baseSHA,
		},
		"publication": map[string]any{
			"pull_request": map[string]any{
				"number":         150,
				"url":            "https://github.com/example/project/pull/150",
				"title":          "feat: prospective delivery narrative (#20)",
				"state":          "open",
				"head_ref":       "agent/dm-20/todo_delivery",
				"head_sha":       head1,
				"base_ref":       "main",
				"base_sha":       baseSHA,
				"included_files": []string{"internal/snapshot/delivery.go"},
			},
		},
	})

	runTestGit(t, repoDir, "add", ".decapod/governance.json")
	runTestGit(t, repoDir, "commit", "-m", "chore(governance): record validation and PR")
	headCommitted := runTestGit(t, repoDir, "rev-parse", "HEAD")

	writeGovJSON(t, repoDir, map[string]any{
		"change": map[string]any{
			"id":          "chg_dm20",
			"base_commit": baseSHA,
			"target_base": "main",
		},
		"sections": map[string]any{
			"plan": map[string]any{
				"title":               "Prospective delivery narrative (#20)",
				"state":               "APPROVED",
				"planned_scope_paths": []string{"internal/snapshot/delivery.go"},
				"proof_hooks":         []string{"decapod validate"},
			},
		},
		"validation": map[string]any{
			"receipt_id":    "val_aligned",
			"status":        "passed",
			"candidate_sha": headCommitted,
			"base_sha":      baseSHA,
		},
		"publication": map[string]any{
			"pull_request": map[string]any{
				"number":         150,
				"url":            "https://github.com/example/project/pull/150",
				"title":          "feat: prospective delivery narrative (#20)",
				"state":          "open",
				"head_ref":       "agent/dm-20/todo_delivery",
				"head_sha":       headCommitted,
				"base_ref":       "main",
				"base_sha":       baseSHA,
				"included_files": []string{"internal/snapshot/delivery.go"},
			},
		},
	})
	snap, err = reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatalf("ReadSnapshot pr_opened: %v", err)
	}
	d = snap.ProspectiveDelivery
	if d.DeliveryStatus != snapshot.DeliveryStatusPROpened || d.PublishedPR == nil || d.PublishedPR.Number != 150 {
		t.Fatalf("expected pr_opened #150, got status=%s drift=%v pr=%+v", d.DeliveryStatus, d.DriftFlags, d.PublishedPR)
	}

	writeGovJSON(t, repoDir, map[string]any{
		"change": map[string]any{"id": "chg_dm20", "base_commit": baseSHA, "target_base": "main"},
		"sections": map[string]any{
			"plan": map[string]any{
				"title":               "Prospective delivery narrative (#20)",
				"state":               "APPROVED",
				"planned_scope_paths": []string{"internal/snapshot/delivery.go"},
			},
		},
		"validation": map[string]any{
			"receipt_id":    "val_aligned",
			"status":        "passed",
			"candidate_sha": headCommitted,
			"base_sha":      baseSHA,
		},
		"publication": map[string]any{
			"pull_request": map[string]any{
				"number":         150,
				"state":          "open",
				"head_sha":       headCommitted,
				"base_sha":       baseSHA,
				"included_files": []string{"internal/snapshot/delivery.go", "cmd/extra.go"},
			},
		},
	})
	snap, err = reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if snap.ProspectiveDelivery.DeliveryStatus != snapshot.DeliveryStatusScopeDrift {
		t.Fatalf("expected scope_drift, got %s", snap.ProspectiveDelivery.DeliveryStatus)
	}

	if err := os.WriteFile(filepath.Join(repoDir, "internal", "snapshot", "delivery.go"), []byte("package snapshot\n// updated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repoDir, "add", "internal/snapshot/delivery.go")
	runTestGit(t, repoDir, "commit", "-m", "fix(snapshot): post-validation edit")
	snap, err = reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if snap.ProspectiveDelivery.DeliveryStatus != snapshot.DeliveryStatusHeadChangedAfterValidation {
		t.Fatalf("expected head_changed_after_validation, got %s", snap.ProspectiveDelivery.DeliveryStatus)
	}

	headAfter := runTestGit(t, repoDir, "rev-parse", "HEAD")
	runTestGit(t, repoDir, "checkout", "--", ".decapod/governance.json")
	runTestGit(t, repoDir, "checkout", "main")
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("# demo v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repoDir, "add", "README.md")
	runTestGit(t, repoDir, "commit", "-m", "chore: advance main base")
	runTestGit(t, repoDir, "checkout", "agent/dm-20/todo_delivery")
	writeGovJSON(t, repoDir, map[string]any{
		"change": map[string]any{"id": "chg_dm20", "base_commit": baseSHA, "target_base": "main"},
		"validation": map[string]any{
			"receipt_id":    "val_head_after",
			"status":        "passed",
			"candidate_sha": headAfter,
			"base_sha":      baseSHA,
		},
		"publication": map[string]any{
			"pull_request": map[string]any{
				"number":   150,
				"state":    "open",
				"head_sha": headAfter,
				"base_sha": baseSHA,
			},
		},
	})
	snap, err = reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if snap.ProspectiveDelivery.DeliveryStatus != snapshot.DeliveryStatusBaseMoved || !snap.ProspectiveDelivery.Baseline.BaseMoved {
		t.Fatalf("expected base_moved, got status=%s baseline=%+v", snap.ProspectiveDelivery.DeliveryStatus, snap.ProspectiveDelivery.Baseline)
	}

	if _, err := db.Exec(`INSERT INTO events (event_id, seq, ts, stream, event_type, actor, subject_id, payload)
		VALUES ('evt_sup_1', 10, '2026-12-10T12:10:00Z', 'delivery', 'pr.superseded', 'agent-dm', 'task_delivery', '{"number":150,"superseded_by_pr":"#151","reason":"rebased replacement"}')`); err != nil {
		t.Fatal(err)
	}

	writeGovJSON(t, repoDir, map[string]any{
		"change": map[string]any{"id": "chg_dm20", "base_commit": baseSHA, "target_base": "main"},
	})
	snap, err = reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if snap.ProspectiveDelivery.DeliveryStatus != snapshot.DeliveryStatusPRSuperseded {
		t.Fatalf("expected pr_superseded from SQLite event, got %s", snap.ProspectiveDelivery.DeliveryStatus)
	}
	for _, ev := range snap.Events {
		if len(ev.Payload) != 0 {
			t.Fatalf("raw event payload leaked into snapshot event %s: %+v", ev.EventID, ev.Payload)
		}
	}
}
