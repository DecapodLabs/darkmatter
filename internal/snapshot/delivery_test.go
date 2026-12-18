package snapshot

import (
	"reflect"
	"slices"
	"testing"
)

func baseDeliveryTestSnapshot() Snapshot {
	missingProof := []string{"prf_missing_audit"}
	s := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-10T12:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			CheckoutID: "checkout-dm-20",
			Branch:     "agent/dm-20/todo_delivery",
			HeadSHA:    "111111111111",
			HeadCommit: "1111111111111111111111111111111111111111",
			Freshness:  "live",
			Watermark:  "wm-20",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{
				ID:           "task_delivery_model",
				Title:        "Build prospective delivery projection",
				Status:       "done",
				Component:    "internal/snapshot",
				IntentAnchor: "intent:delivery-narrative",
			},
			{
				ID:           "task_delivery_ui",
				Title:        "Render capsule-first PR preview",
				Status:       "in_progress",
				Component:    "web",
				IntentAnchor: "intent:delivery-ui",
			},
		},
		Knowledge: []KnowledgeItem{
			{
				ID:    "intent:delivery-narrative",
				Kind:  "intent",
				Title: "Capsule-first prospective PR narrative",
			},
			{
				ID:             "obl_plan_separation",
				Kind:           "obligation",
				Title:          "Keep recorded PR plan separate from actual published PR",
				Status:         "open",
				Provenance:     "intent:delivery-narrative",
				RequiredProofs: &missingProof,
			},
		},
		Workspaces: []Workspace{
			{
				ID:     "ws_dm_20",
				Branch: "agent/dm-20/todo_delivery",
				Owner:  "agent-dm",
				Status: "active",
				TaskID: "task_delivery_model",
			},
		},
		Events: []Event{
			{EventID: "evt_1", Seq: 1, TaskID: "task_delivery_model", Kind: "task.updated", Summary: "Updated delivery model"},
			{EventID: "evt_orphan", Seq: 2, Kind: "system.note", Summary: "Unclassified workspace note"},
		},
		Proofs: []Proof{
			{
				ID:           "prf_unit_snapshot",
				Kind:         "task_verification",
				Status:       "verified",
				CandidateSHA: "1111111111111111111111111111111111111111",
				BaseSHA:      "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				TargetRef:    "task_delivery_model",
				Summary:      "Snapshot delivery unit tests passed",
				RecordedAt:   "2026-12-10T11:55:00Z",
			},
			{
				ID:                     "prf_legacy_unknown",
				Kind:                   "proof_event",
				Status:                 "unverified",
				RecordedStatus:         "pass",
				CandidateApplicability: "unknown",
				TargetRef:              "unrelated_target",
				Summary:                "Legacy proof without candidate binding",
				RecordedAt:             "2026-12-10T11:50:00Z",
			},
		},
	}
	s.RecomputeSummary(len(s.Events))
	return s
}

func hasExceptionCode(excs []DeliveryException, code string) bool {
	for _, e := range excs {
		if e.Code == code {
			return true
		}
	}
	return false
}

func TestProspectiveDeliveryAllSevenDriftCasesAndUncommittedOmission(t *testing.T) {
	const (
		baseA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		baseB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		head1 = "1111111111111111111111111111111111111111"
		head2 = "2222222222222222222222222222222222222222"
	)

	t.Run("1_no_pr", func(t *testing.T) {
		s := baseDeliveryTestSnapshot()
		s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
			TargetBaseRef:   "origin/main",
			AcceptedBaseSHA: baseA,
			RecordedBaseSHA: baseA,
			MergeBaseSHA:    baseA,
			HeadSHA:         head1,
			CommittedFiles: []DeliveryAuditFile{
				{Path: "internal/snapshot/delivery.go", Status: "added", Component: "internal/snapshot"},
				{Path: "scripts/scratch.sh", Status: "added", Component: "scripts"},
			},
			CommittedCommits: []DeliveryAuditCommit{
				{SHA: head1, Subject: "feat: implement task_delivery_model"},
				{SHA: "3333333333333333333333333333333333333333", Subject: "chore: misc tweak"},
			},
		})
		d := s.ProspectiveDelivery
		if d.DeliveryStatus != DeliveryStatusNoPR {
			t.Fatalf("expected %s, got %s", DeliveryStatusNoPR, d.DeliveryStatus)
		}
		if d.RecordedPRPlan != nil || d.PublishedPR != nil {
			t.Fatalf("no_pr must not invent plan or published PR: plan=%+v pr=%+v", d.RecordedPRPlan, d.PublishedPR)
		}
		if !hasExceptionCode(d.Exceptions, DeliveryStatusNoPR) {
			t.Fatalf("expected traceable no_pr exception, got %+v", d.Exceptions)
		}
		if len(d.CapsuleSequence) != 2 {
			t.Fatalf("expected 2 evolution capsules, got %d", len(d.CapsuleSequence))
		}
		if len(d.UnclassifiedChanges.Files) != 1 || d.UnclassifiedChanges.Files[0].Path != "scripts/scratch.sh" {
			t.Fatalf("expected unclassified file scripts/scratch.sh, got %+v", d.UnclassifiedChanges.Files)
		}
		if len(d.UnclassifiedChanges.Commits) != 1 || d.UnclassifiedChanges.Commits[0].ShortSHA != "333333333333" {
			t.Fatalf("expected unclassified commit 333333333333, got %+v", d.UnclassifiedChanges.Commits)
		}
		if !slices.Contains(d.UnclassifiedChanges.EventIDs, "evt_orphan") || !slices.Contains(d.UnclassifiedChanges.ProofIDs, "prf_legacy_unknown") {
			t.Fatalf("expected unclassified event and proof IDs preserved, got %+v", d.UnclassifiedChanges)
		}
	})

	t.Run("2_plan_only_strict_separation", func(t *testing.T) {
		s := baseDeliveryTestSnapshot()
		s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
			TargetBaseRef:   "origin/main",
			AcceptedBaseSHA: baseA,
			RecordedBaseSHA: baseA,
			MergeBaseSHA:    baseA,
			HeadSHA:         head1,
			RecordedPRPlan: &RecordedPRPlan{
				PlanID:            "plan:dm-20",
				Title:             "Prospective delivery narrative (#20)",
				Intent:            "Separate recorded PR plan from actual published PR",
				State:             "APPROVED",
				TargetBaseRef:     "origin/main",
				PlannedBaseSHA:    baseA,
				PlannedScopePaths: []string{"internal/snapshot/delivery.go"},
				TodoIDs:           []string{"task_delivery_model"},
				ProofHooks:        []string{"go test -race ./..."},
				IsPublished:       true,
			},
			PublishedPR: nil,
		})
		d := s.ProspectiveDelivery
		if d.DeliveryStatus != DeliveryStatusPlanOnly {
			t.Fatalf("expected %s, got %s", DeliveryStatusPlanOnly, d.DeliveryStatus)
		}
		if d.PublishedPR != nil {
			t.Fatalf("plan_only MUST leave published_pr nil, got %+v", d.PublishedPR)
		}
		if d.RecordedPRPlan == nil || d.RecordedPRPlan.IsPublished || d.RecordedPRPlan.Authority != "authored_plan" {
			t.Fatalf("recorded plan must remain unpublished authored_plan: %+v", d.RecordedPRPlan)
		}
		if !hasExceptionCode(d.Exceptions, DeliveryStatusPlanOnly) {
			t.Fatalf("expected traceable plan_only exception")
		}
	})

	t.Run("3_pr_opened_aligned", func(t *testing.T) {
		s := baseDeliveryTestSnapshot()
		s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
			TargetBaseRef:   "origin/main",
			AcceptedBaseSHA: baseA,
			RecordedBaseSHA: baseA,
			MergeBaseSHA:    baseA,
			HeadSHA:         head1,
			RecordedPRPlan: &RecordedPRPlan{
				PlanID:            "plan:dm-20",
				Title:             "Prospective delivery narrative (#20)",
				State:             "APPROVED",
				TargetBaseRef:     "origin/main",
				PlannedBaseSHA:    baseA,
				PlannedScopePaths: []string{"internal/snapshot/delivery.go"},
				ProofHooks:        []string{"decapod validate"},
			},
			PublishedPR: &PublishedPR{
				Number:          149,
				URL:             "https://github.com/example/project/pull/149",
				Title:           "feat: prospective delivery narrative (#20)",
				State:           "open",
				HeadRef:         "agent/dm-20/todo_delivery",
				HeadSHA:         head1,
				BaseRef:         "main",
				BaseSHA:         baseA,
				IncludedFiles:   []string{"internal/snapshot/delivery.go"},
				IncludedCommits: []string{head1},
				ObservedAt:      "2026-12-10T12:00:00Z",
				Provenance:      "observed:github_pr",
			},
			Validation: &DeliveryValidationState{
				ReceiptID:    "val_01",
				Status:       "passed",
				CandidateSHA: head1,
				BaseSHA:      baseA,
				Provenance:   ".decapod/governance.json#/validation",
			},
			CommittedFiles: []DeliveryAuditFile{
				{Path: "internal/snapshot/delivery.go", Status: "added", Component: "internal/snapshot"},
			},
		})
		d := s.ProspectiveDelivery
		if d.DeliveryStatus != DeliveryStatusPROpened {
			t.Fatalf("expected %s, got %s (drift=%v)", DeliveryStatusPROpened, d.DeliveryStatus, d.DriftFlags)
		}
		if len(d.DriftFlags) != 0 || d.UncommittedWorkOmitted {
			t.Fatalf("aligned pr_opened must have zero drift flags, got %v", d.DriftFlags)
		}
		if d.PublishedPR == nil || d.PublishedPR.Number != 149 || d.PublishedPR.Authority != "observed_publication" {
			t.Fatalf("unexpected published_pr: %+v", d.PublishedPR)
		}
		if d.RecordedPRPlan == nil || d.RecordedPRPlan.Authority != "authored_plan" || d.RecordedPRPlan.IsPublished {
			t.Fatalf("recorded_pr_plan must stay distinct from published_pr: %+v", d.RecordedPRPlan)
		}
		if d.Validation == nil || !d.Validation.ApplicableToObservedHead || !d.Validation.ApplicableToPublishedPR {
			t.Fatalf("expected validation applicable to both observed head and published PR: %+v", d.Validation)
		}
	})

	t.Run("4_head_changed_after_validation", func(t *testing.T) {
		s := baseDeliveryTestSnapshot()
		s.Source.HeadCommit = head2
		s.Source.HeadSHA = head2[:12]
		s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
			TargetBaseRef:   "origin/main",
			AcceptedBaseSHA: baseA,
			RecordedBaseSHA: baseA,
			HeadSHA:         head2,
			RecordedPRPlan: &RecordedPRPlan{
				PlanID: "plan:dm-20",
				Title:  "Delivery plan",
				State:  "APPROVED",
			},
			PublishedPR: &PublishedPR{
				Number:  149,
				State:   "open",
				HeadRef: "agent/dm-20/todo_delivery",
				HeadSHA: head2,
				BaseRef: "main",
				BaseSHA: baseA,
			},
			Validation: &DeliveryValidationState{
				ReceiptID:    "val_old",
				Status:       "passed",
				CandidateSHA: head1,
				BaseSHA:      baseA,
				Provenance:   ".decapod/governance.json#/validation",
			},
		})
		d := s.ProspectiveDelivery
		if d.DeliveryStatus != DeliveryStatusHeadChangedAfterValidation {
			t.Fatalf("expected %s, got %s", DeliveryStatusHeadChangedAfterValidation, d.DeliveryStatus)
		}
		if !slices.Contains(d.DriftFlags, DeliveryStatusHeadChangedAfterValidation) {
			t.Fatalf("expected head_changed_after_validation in drift_flags, got %v", d.DriftFlags)
		}
		if d.Validation.ApplicableToObservedHead || d.Validation.ApplicableToPublishedPR {
			t.Fatalf("stale validation MUST NOT be marked applicable after head change: %+v", d.Validation)
		}
		if !hasExceptionCode(d.Exceptions, DeliveryStatusHeadChangedAfterValidation) {
			t.Fatalf("expected traceable head_changed_after_validation exception")
		}
	})

	t.Run("5_base_moved", func(t *testing.T) {
		s := baseDeliveryTestSnapshot()
		s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
			TargetBaseRef:   "origin/main",
			AcceptedBaseSHA: baseB,
			RecordedBaseSHA: baseA,
			MergeBaseSHA:    baseA,
			HeadSHA:         head1,
			PublishedPR: &PublishedPR{
				Number:  149,
				State:   "open",
				HeadRef: "agent/dm-20/todo_delivery",
				HeadSHA: head1,
				BaseRef: "main",
				BaseSHA: baseA,
			},
			Validation: &DeliveryValidationState{
				ReceiptID:    "val_base_a",
				Status:       "passed",
				CandidateSHA: head1,
				BaseSHA:      baseA,
				Provenance:   ".decapod/governance.json#/validation",
			},
		})
		d := s.ProspectiveDelivery
		if d.DeliveryStatus != DeliveryStatusBaseMoved {
			t.Fatalf("expected %s, got %s", DeliveryStatusBaseMoved, d.DeliveryStatus)
		}
		if !d.Baseline.BaseMoved || !slices.Contains(d.DriftFlags, DeliveryStatusBaseMoved) {
			t.Fatalf("expected base_moved detected: baseline=%+v drift=%v", d.Baseline, d.DriftFlags)
		}
		if d.Validation.ApplicableToObservedHead || d.Validation.ApplicableToPublishedPR {
			t.Fatalf("validation against old base MUST NOT remain applicable when base moved: %+v", d.Validation)
		}
		if !hasExceptionCode(d.Exceptions, DeliveryStatusBaseMoved) {
			t.Fatalf("expected traceable base_moved exception")
		}
	})

	t.Run("6_pr_superseded", func(t *testing.T) {
		s := baseDeliveryTestSnapshot()
		s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
			TargetBaseRef:   "origin/main",
			AcceptedBaseSHA: baseA,
			RecordedBaseSHA: baseA,
			HeadSHA:         head1,
			PublishedPR: &PublishedPR{
				Number:         148,
				State:          "superseded",
				HeadRef:        "agent/dm-20/old-attempt",
				HeadSHA:        head1,
				BaseRef:        "main",
				BaseSHA:        baseA,
				SupersededByPR: "#150",
			},
		})
		d := s.ProspectiveDelivery
		if d.DeliveryStatus != DeliveryStatusPRSuperseded {
			t.Fatalf("expected %s, got %s", DeliveryStatusPRSuperseded, d.DeliveryStatus)
		}
		if !slices.Contains(d.DriftFlags, DeliveryStatusPRSuperseded) || !hasExceptionCode(d.Exceptions, DeliveryStatusPRSuperseded) {
			t.Fatalf("expected pr_superseded drift flag and exception: drift=%v exc=%+v", d.DriftFlags, d.Exceptions)
		}
	})

	t.Run("7_scope_drift", func(t *testing.T) {
		s := baseDeliveryTestSnapshot()
		s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
			TargetBaseRef:   "origin/main",
			AcceptedBaseSHA: baseA,
			RecordedBaseSHA: baseA,
			HeadSHA:         head1,
			RecordedPRPlan: &RecordedPRPlan{
				PlanID:            "plan:dm-20",
				Title:             "Scoped plan",
				State:             "APPROVED",
				PlannedScopePaths: []string{"internal/snapshot/delivery.go", "web/darkmatter-ui.js"},
			},
			PublishedPR: &PublishedPR{
				Number:        149,
				State:         "open",
				HeadRef:       "agent/dm-20/todo_delivery",
				HeadSHA:       head1,
				BaseRef:       "main",
				BaseSHA:       baseA,
				IncludedFiles: []string{"internal/snapshot/delivery.go", "cmd/darkmatter/main.go"},
			},
			Validation: &DeliveryValidationState{
				ReceiptID:    "val_ok",
				Status:       "passed",
				CandidateSHA: head1,
				BaseSHA:      baseA,
			},
		})
		d := s.ProspectiveDelivery
		if d.DeliveryStatus != DeliveryStatusScopeDrift {
			t.Fatalf("expected %s, got %s", DeliveryStatusScopeDrift, d.DeliveryStatus)
		}
		if d.ScopeComparison == nil || !d.ScopeComparison.HasScopeDrift {
			t.Fatalf("expected scope comparison drift: %+v", d.ScopeComparison)
		}
		if !slices.Equal(d.ScopeComparison.AddedOutsidePlan, []string{"cmd/darkmatter/main.go"}) {
			t.Fatalf("unexpected AddedOutsidePlan: %v", d.ScopeComparison.AddedOutsidePlan)
		}
		if !slices.Equal(d.ScopeComparison.MissingFromPR, []string{"web/darkmatter-ui.js"}) {
			t.Fatalf("unexpected MissingFromPR: %v", d.ScopeComparison.MissingFromPR)
		}
		if !hasExceptionCode(d.Exceptions, DeliveryStatusScopeDrift) {
			t.Fatalf("expected traceable scope_drift exception")
		}
	})

	t.Run("8_uncommitted_work_omitted", func(t *testing.T) {
		s := baseDeliveryTestSnapshot()
		s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
			TargetBaseRef:   "origin/main",
			AcceptedBaseSHA: baseA,
			RecordedBaseSHA: baseA,
			HeadSHA:         head1,
			PublishedPR: &PublishedPR{
				Number:        149,
				State:         "open",
				HeadRef:       "agent/dm-20/todo_delivery",
				HeadSHA:       head1,
				BaseRef:       "main",
				BaseSHA:       baseA,
				IncludedFiles: []string{"internal/snapshot/delivery.go"},
			},
			Validation: &DeliveryValidationState{
				ReceiptID:    "val_ok",
				Status:       "passed",
				CandidateSHA: head1,
				BaseSHA:      baseA,
			},
			UncommittedFiles: []DeliveryAuditFile{
				{Path: "web/darkmatter-ui.js", Status: "unstaged"},
				{Path: "untracked/note.txt", Status: "untracked"},
			},
		})
		d := s.ProspectiveDelivery
		if !d.UncommittedWorkOmitted || !slices.Contains(d.DriftFlags, DriftFlagUncommittedWorkOmitted) {
			t.Fatalf("expected uncommitted_work_omitted flagged: omitted=%v flags=%v", d.UncommittedWorkOmitted, d.DriftFlags)
		}
		if d.Workspace.UncommittedCount != 2 || !hasExceptionCode(d.Exceptions, DriftFlagUncommittedWorkOmitted) {
			t.Fatalf("expected 2 uncommitted files and traceable exception: ws=%+v exc=%+v", d.Workspace, d.Exceptions)
		}
		if d.ScopeComparison == nil || !slices.Equal(d.ScopeComparison.OmittedUncommittedFiles, []string{"untracked/note.txt", "web/darkmatter-ui.js"}) {
			t.Fatalf("expected omitted uncommitted files in scope comparison: %+v", d.ScopeComparison)
		}
	})
}

func TestProspectiveDeliveryDeterminismAndFixtureContract(t *testing.T) {
	s1 := baseDeliveryTestSnapshot()
	obs := &DeliveryWorkspaceObservation{
		TargetBaseRef:   "origin/main",
		AcceptedBaseSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		RecordedBaseSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		HeadSHA:         s1.Source.HeadCommit,
		RecordedPRPlan: &RecordedPRPlan{
			PlanID:            "plan:det",
			Title:             "Deterministic plan",
			State:             "APPROVED",
			PlannedScopePaths: []string{"web/darkmatter-ui.js", "internal/snapshot/delivery.go"},
			ProofHooks:        []string{"decapod validate", "go test -race ./..."},
		},
		CommittedFiles: []DeliveryAuditFile{
			{Path: "web/darkmatter-ui.js", Status: "modified"},
			{Path: "internal/snapshot/delivery.go", Status: "added"},
			{Path: "misc/unmapped.txt", Status: "added"},
		},
	}
	s1.BuildProspectiveDelivery(obs)

	s2 := baseDeliveryTestSnapshot()
	slices.Reverse(s2.Tasks)
	slices.Reverse(s2.Proofs)
	slices.Reverse(s2.Knowledge)
	slices.Reverse(s2.Events)
	s2.RecomputeSummary(len(s2.Events))
	obsRev := *obs
	obsRev.CommittedFiles = slices.Clone(obs.CommittedFiles)
	slices.Reverse(obsRev.CommittedFiles)
	s2.BuildProspectiveDelivery(&obsRev)

	if !reflect.DeepEqual(s1.ProspectiveDelivery, s2.ProspectiveDelivery) {
		t.Fatalf("prospective delivery projection changed when input ordering changed")
	}

	fix := FixtureSnapshot()
	if fix.ProspectiveDelivery == nil {
		t.Fatal("FixtureSnapshot must include prospective_delivery")
	}
	fd := fix.ProspectiveDelivery
	if fd.SchemaVersion != ProspectiveDeliverySchema || fd.DeliveryStatus != DeliveryStatusPlanOnly {
		t.Fatalf("expected fixture plan_only delivery, got schema=%s status=%s", fd.SchemaVersion, fd.DeliveryStatus)
	}
	if fd.PublishedPR != nil {
		t.Fatalf("fixture must not invent published_pr: %+v", fd.PublishedPR)
	}
	if fd.RecordedPRPlan == nil || fd.RecordedPRPlan.IsPublished {
		t.Fatalf("fixture must keep recorded_pr_plan unpublished: %+v", fd.RecordedPRPlan)
	}
	if !fd.UncommittedWorkOmitted || fd.UnclassifiedChanges.TotalCount == 0 || len(fd.RemainingObligations) == 0 {
		t.Fatalf("fixture must exercise uncommitted omission, unclassified changes, and remaining obligations: %+v", fd)
	}
}
