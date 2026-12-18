package manifold

import (
	"context"
	"strings"
	"testing"
)

func TestCodebaseOverlayMissingRevisionCannotReturnCurrent(t *testing.T) {
	dir := initTempGitRepo(t)
	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, ".decapod/governance.json", `{"sections":{"plan":{"intent":"Observe alpha"}}}`)
	writeAnchorTestFile(t, dir, "alpha/engine.go", "package alpha\n")
	head := commitAll(t, dir, "Observed source")
	absent := strings.Repeat("e", 40)

	for _, selected := range []struct{ revision, pinned string }{
		{revision: absent, pinned: head},
		{revision: "HEAD", pinned: absent},
	} {
		observation, err := BuildCodebaseGovernanceOverlay(context.Background(), dir, selected.revision, selected.pinned)
		if err != nil {
			t.Fatal(err)
		}
		if observation.Status != "unavailable" || observation.IsCurrentHead || len(observation.Bindings) != 0 {
			t.Fatalf("unavailable revision %q with pin %q produced %s at %s with %d bindings",
				selected.revision, selected.pinned, observation.Status, observation.RevisionSHA, len(observation.Bindings))
		}
	}
}

func TestCodebaseOverlayOnlyLinksChangedRecordedTaskToItsChangedPaths(t *testing.T) {
	dir := initTempGitRepo(t)
	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, "alpha/engine.go", "package alpha\n")
	writeAnchorTestFile(t, dir, "beta/engine.go", "package beta\n")
	commitAll(t, dir, "Baseline components")

	governancePath := ".decapod/governance.json"
	writeAnchorTestFile(t, dir, governancePath, `{
		"sections":{"plan":{"intent":"Observe alpha","linked_tasks":["unrelated-task"]},
		"trajectory":{"task_id":"task-alpha","modified_files":["alpha/engine.go"],"inspected_files":["beta/engine.go"]}}
	}`)
	writeAnchorTestFile(t, dir, "alpha/engine.go", "package alpha\nconst Version = 1\n")
	writeAnchorTestFile(t, dir, "beta/engine.go", "package beta\nconst Version = 1\n")
	a := commitAll(t, dir, "Record alpha change and separately change beta")
	writeAnchorTestFile(t, dir, "beta/engine.go", "package beta\nconst Version = 2\n")
	b := commitAll(t, dir, "Unrelated change with unchanged governance")
	writeAnchorTestFile(t, dir, governancePath, `{
		"sections":{"plan":{"intent":"Change planning text alone"},
		"trajectory":{"task_id":"task-alpha","modified_files":["alpha/engine.go"],"inspected_files":["beta/engine.go"]}}
	}`)
	writeAnchorTestFile(t, dir, "alpha/engine.go", "package alpha\nconst Version = 2\n")
	c := commitAll(t, dir, "Change source and plan while inheriting the old trajectory")

	ctx := context.Background()
	observed, err := BuildCodebaseGovernanceOverlay(ctx, dir, a, c)
	if err != nil {
		t.Fatal(err)
	}
	if observed.RevisionSHA != a || observed.Status != "historical" || observed.IsCurrentHead {
		t.Fatalf("historical observation changed identity: %+v", observed)
	}
	if len(observed.Bindings) != 1 || observed.Bindings[0].ComponentID != "alpha" ||
		len(observed.Bindings[0].LinkedTasks) != 1 || observed.Bindings[0].LinkedTasks[0] != "task-alpha" ||
		observed.Bindings[0].ProofStatus != "unverified" || len(observed.Bindings[0].RecordedSourceLinks) != 1 ||
		observed.Bindings[0].RecordedSourceLinks[0] != (CodebaseSourceTaskLink{Path: "alpha/engine.go", TaskID: "task-alpha"}) {
		t.Fatalf("expected only the changed same-record relationship to alpha, got %+v", observed.Bindings)
	}

	for _, rev := range []string{b, c} {
		observed, err := BuildCodebaseGovernanceOverlay(ctx, dir, rev, c)
		if err != nil {
			t.Fatal(err)
		}
		if observed.RevisionSHA != rev || len(observed.Bindings) != 0 {
			t.Fatalf("revision %s inherited an old relationship: %+v", rev, observed)
		}
	}
}

func TestCodebaseOverlaySelectedSourceSurvivesCheckoutChange(t *testing.T) {
	dir := initTempGitRepo(t)
	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, "engine/old.go", "package engine\n")
	commitAll(t, dir, "Baseline")

	writeAnchorTestFile(t, dir, "engine/old.go", "package engine\nconst Original = 1\n")
	writeAnchorTestFile(t, dir, ".decapod/governance.json", `{
		"trajectories":{"x":{"task_id":"task-original","modified_files":["engine/old.go"]}}
	}`)
	a := commitAll(t, dir, "Record original source")
	writeAnchorTestFile(t, dir, "storage/.keep", "")
	runGitCmd(t, dir, "mv", "engine/old.go", "storage/new.go")
	writeAnchorTestFile(t, dir, "engine/old.go", "package engine\nconst Replacement = 2\n")
	writeAnchorTestFile(t, dir, "copies/source.go", "package engine\nconst Original = 1\n")
	b := commitAll(t, dir, "Move source, reuse path, and copy bytes")

	ctx := context.Background()
	original, err := BuildCodebaseGovernanceOverlay(ctx, dir, a, b)
	if err != nil {
		t.Fatal(err)
	}
	if original.RevisionSHA != a || len(original.Bindings) != 1 ||
		original.Bindings[0].ComponentID != "engine" || len(original.Bindings[0].LinkedTasks) != 1 ||
		original.Bindings[0].LinkedTasks[0] != "task-original" {
		t.Fatalf("lost the exact original record: %+v", original)
	}
	later, err := BuildCodebaseGovernanceOverlay(ctx, dir, b, b)
	if err != nil {
		t.Fatal(err)
	}
	if later.RevisionSHA != b || len(later.Bindings) != 0 {
		t.Fatalf("rename, reused path or equal bytes picked up a previous task: %+v", later)
	}
}

func TestOverlayGovernanceProofSummaryCandidateBinding(t *testing.T) {
	const headSHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const staleSHA = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

	cases := []struct {
		name        string
		payload     string
		wantProof   string
		wantIntent  string
		wantClaims  int
	}{
		{
			name:       "exact_head_verified",
			payload:    `{"sections":{"plan":{"title":"Plan A","intent":"Deliver spatial governance"},"artifacts":{"claims":[{"id":"c1"},{"id":"c2"}]}},"validation":{"candidate_sha":"` + headSHA + `","status":"passed","receipt_id":"val_exact_01"}}`,
			wantProof:  "verified",
			wantIntent: "Deliver spatial governance",
			wantClaims: 2,
		},
		{
			name:       "stale_candidate_mismatch",
			payload:    `{"sections":{"plan":{"title":"Plan B"}},"validation":{"candidate_sha":"` + staleSHA + `","status":"passed","receipt_id":"val_old_01"}}`,
			wantProof:  "stale",
			wantIntent: "Plan B",
			wantClaims: 0,
		},
		{
			name:       "failed_exact_head",
			payload:    `{"validation":{"candidate_sha":"` + headSHA + `","status":"failed","receipt_id":"val_fail_01"}}`,
			wantProof:  "failed",
			wantIntent: "",
			wantClaims: 0,
		},
		{
			name:       "synthetic_receipt_denied",
			payload:    `{"validation":{"candidate_sha":"` + headSHA + `","status":"passed","receipt_id":"synthetic-fake-receipt"}}`,
			wantProof:  "denied",
			wantIntent: "",
			wantClaims: 0,
		},
		{
			name:       "missing_validation_unverified",
			payload:    `{"sections":{"trajectory":{"derived_intent":"Track trajectory"}},"baseline":{"unresolved":{"claim:1":{"statement":"x"}}}}`,
			wantProof:  "unverified",
			wantIntent: "Track trajectory",
			wantClaims: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotProof, gotIntent, gotClaims := overlayGovernanceProofSummary([]byte(tc.payload), headSHA)
			if gotProof != tc.wantProof || gotIntent != tc.wantIntent || gotClaims != tc.wantClaims {
				t.Fatalf("got (%q, %q, %d), want (%q, %q, %d)", gotProof, gotIntent, gotClaims, tc.wantProof, tc.wantIntent, tc.wantClaims)
			}
		})
	}
}
