package snapshot

import (
	"testing"
)

func TestValidationConstellation_RejectsWrongSHAStaleSkippedMissingAndNonProof(t *testing.T) {
	head := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	prior := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	tree := "cccccccccccccccccccccccccccccccccccccccc"
	reqMissing := []string{"prf_missing_receipt"}
	reqWrong := []string{"prf_wrong_sha"}
	reqValid := []string{"prf_valid_current"}
	rev1 := int64(1)
	lg1 := int64(1)

	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T00:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			Branch:     "agent/test/constellation",
			HeadSHA:    head[:12],
			HeadCommit: head,
			Freshness:  "live",
			Watermark:  "seq:50",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{
				ID:              "task_valid",
				Title:           "Valid task",
				Status:          "done",
				AssignedTo:      "agent-a",
				Component:       "constellation",
				Revision:        2,
				LeaseGeneration: 2,
			},
			{
				ID:              "task_stale_rev",
				Title:           "Mutated task with stale verification revision",
				Status:          "done",
				AssignedTo:      "agent-b",
				Component:       "constellation",
				Revision:        4,
				LeaseGeneration: 3,
			},
			{
				ID:     "task_skipped",
				Title:  "Task with skipped check",
				Status: "done",
			},
			{
				ID:     "task_contradicted",
				Title:  "Task with contradictory checks",
				Status: "in_progress",
			},
			{
				ID:     "task_pending",
				Title:  "Task with running check",
				Status: "in_progress",
			},
		},
		Knowledge: []KnowledgeItem{
			{
				ID:             "obl_missing",
				Kind:           "obligation",
				Title:          "Require missing receipt",
				Provenance:     "intent:missing",
				Status:         "open",
				RequiredProofs: &reqMissing,
			},
			{
				ID:             "obl_wrong_sha",
				Kind:           "obligation",
				Title:          "Require current candidate proof",
				Provenance:     "intent:wrong-sha",
				Status:         "open",
				RequiredProofs: &reqWrong,
			},
			{
				ID:             "obl_valid",
				Kind:           "obligation",
				Title:          "Require canonical current proof",
				Provenance:     "intent:valid",
				Status:         "met",
				RequiredProofs: &reqValid,
			},
		},
		Proofs: []Proof{
			{
				ID:             "prf_valid_current",
				Kind:           "proof_event",
				Status:         "verified",
				RecordedStatus: "passed",
				CandidateSHA:   head,
				TreeSHA:        tree,
				BaseSHA:        prior,
				ReceiptID:      "rcpt_valid_1",
				ReceiptSource:  "sqlite:proof_events/prf_valid_current",
				CanonicalBound: true,
				Applicability:  "current_verified",
				Producer:       "go-test",
				Environment:    "darwin/arm64",
				CoverageScope:  "internal/snapshot",
				PolicyRevision: "policy:v1",
				TargetRef:      "obl_valid",
				Summary:        "Canonical bound proof for current HEAD",
				RecordedAt:     "2026-12-11T00:00:00Z",
				AssuranceClass: "measured_go_test",
			},
			{
				ID:             "prf_wrong_sha",
				Kind:           "proof_event",
				Status:         "verified",
				RecordedStatus: "passed",
				CandidateSHA:   prior,
				ReceiptID:      "rcpt_old_sha",
				CanonicalBound: true,
				TargetRef:      "obl_wrong_sha",
				Summary:        "Green check for prior SHA",
				RecordedAt:     "2026-12-10T23:00:00Z",
				AssuranceClass: "ci_green",
			},
			{
				ID:              "prf_stale_rev",
				Kind:            "task_verification",
				Status:          "verified",
				RecordedStatus:  "passed",
				CandidateSHA:    head,
				ReceiptID:       "rcpt_stale_rev",
				CanonicalBound:  true,
				TaskRevision:    &rev1,
				LeaseGeneration: &lg1,
				TargetRef:       "task_stale_rev",
				Summary:         "Verification from prior task revision",
				RecordedAt:      "2026-12-10T23:30:00Z",
				AssuranceClass:  "task_verification",
			},
			{
				ID:             "prf_skipped",
				Kind:           "proof_event",
				Status:         "pending",
				RecordedStatus: "skipped",
				CandidateSHA:   head,
				TargetRef:      "task_skipped",
				Summary:        "Check skipped by runner",
				RecordedAt:     "2026-12-11T00:00:00Z",
				AssuranceClass: "ci_check",
			},
			{
				ID:             "prf_contra_pass",
				Kind:           "proof_event",
				Status:         "verified",
				RecordedStatus: "passed",
				CandidateSHA:   head,
				ReceiptID:      "rcpt_cp",
				CanonicalBound: true,
				TargetRef:      "task_contradicted",
				Summary:        "Pass event for contradicted task",
				RecordedAt:     "2026-12-11T00:00:00Z",
				AssuranceClass: "ci_check",
			},
			{
				ID:             "prf_contra_fail",
				Kind:           "proof_event",
				Status:         "failed",
				RecordedStatus: "failed",
				CandidateSHA:   head,
				TargetRef:      "task_contradicted",
				Summary:        "Fail event for contradicted task",
				RecordedAt:     "2026-12-11T00:01:00Z",
				AssuranceClass: "ci_check",
			},
			{
				ID:             "prf_running",
				Kind:           "proof_event",
				Status:         "pending",
				RecordedStatus: "running",
				CandidateSHA:   head,
				TargetRef:      "task_pending",
				Summary:        "In-flight check",
				RecordedAt:     "2026-12-11T00:01:00Z",
				AssuranceClass: "ci_check",
			},
			{
				ID:             "prf_unrelated_green",
				Kind:           "proof_event",
				Status:         "verified",
				RecordedStatus: "passed",
				CandidateSHA:   head,
				ReceiptID:      "rcpt_unrel",
				CanonicalBound: true,
				TargetRef:      "unknown_out_of_scope_target",
				Summary:        "Green check targeting unrelated entity",
				RecordedAt:     "2026-12-11T00:00:00Z",
				AssuranceClass: "ci_check",
			},
			{
				ID:             "approval:app_1",
				Kind:           "approval",
				Status:         "approved",
				RecordedStatus: "approved",
				CandidateSHA:   head,
				TargetRef:      "obl_missing",
				Summary:        "Human approval for action",
				RecordedAt:     "2026-12-11T00:00:00Z",
				AssuranceClass: "human_approval",
			},
			{
				ID:               "claim:c_1",
				Kind:             "claim",
				Status:           "unverified",
				RecordedStatus:   "healthy",
				HealthCacheState: "healthy",
				Applicability:    "health_cache_only",
				TargetRef:        "task_valid",
				Summary:          "Falsifiable claim with derived health_cache",
				RecordedAt:       "2026-12-11T00:00:00Z",
				AssuranceClass:   "security",
			},
		},
	}

	snap.RecomputeSummary(0)
	vc := snap.ValidationConstellation
	if vc == nil {
		t.Fatal("expected ValidationConstellation to be built")
	}
	if vc.SchemaVersion != ValidationConstellationSchemaVersion || !vc.ReadOnly {
		t.Fatalf("unexpected constellation header: %+v", vc)
	}

	byEvidence := map[string]ProofBinding{}
	for _, b := range vc.Bindings {
		key := b.Evidence.EvidenceID
		if key == "" {
			key = b.ID
		}
		byEvidence[key] = b
	}

	valid := byEvidence["prf_valid_current"]
	if valid.Applicability != ApplicabilityApplicable || valid.Stage != StageProofBinding {
		t.Fatalf("expected prf_valid_current applicable/proof_binding, got %s/%s (%s)", valid.Applicability, valid.Stage, valid.ApplicabilityReason)
	}
	if len(valid.Progression) != 5 || valid.Progression[4].Status != "satisfied" {
		t.Fatalf("expected 5 progression steps ending satisfied, got %+v", valid.Progression)
	}

	wrong := byEvidence["prf_wrong_sha"]
	if wrong.Applicability != ApplicabilityWrongCandidate || !wrong.Candidate.HistoricalHead {
		t.Fatalf("wrong-SHA green check must be wrong_candidate with historical_head=true, got %+v", wrong)
	}

	stale := byEvidence["prf_stale_rev"]
	if stale.Applicability != ApplicabilityStale || !stale.PolicyCustody.RevisionMismatch || !stale.PolicyCustody.LeaseMismatch {
		t.Fatalf("revision/lease mismatched verification must be stale, got %+v", stale)
	}

	skipped := byEvidence["prf_skipped"]
	if skipped.Applicability != ApplicabilitySkipped {
		t.Fatalf("skipped check must be skipped, got %s", skipped.Applicability)
	}

	if byEvidence["prf_contra_pass"].Applicability != ApplicabilityContradicted || byEvidence["prf_contra_fail"].Applicability != ApplicabilityContradicted {
		t.Fatalf("contradicted checks must both be contradicted, got pass=%s fail=%s",
			byEvidence["prf_contra_pass"].Applicability, byEvidence["prf_contra_fail"].Applicability)
	}
	if len(vc.Contradictions) == 0 {
		t.Fatal("expected explicit pass_vs_fail contradiction entry")
	}

	running := byEvidence["prf_running"]
	if running.Applicability != ApplicabilityPending || running.Stage != StageRunning {
		t.Fatalf("running check must be pending/running, got %s/%s", running.Applicability, running.Stage)
	}

	missing := byEvidence["binding:missing:obl_missing:prf_missing_receipt"]
	if missing.Applicability != ApplicabilityMissingBinding || missing.Stage != StageRequired {
		t.Fatalf("missing required proof must be missing_binding/required, got %+v", missing)
	}

	if byEvidence["prf_unrelated_green"].Applicability != ApplicabilityUnrelated || len(vc.Separated.UnrelatedChecks) != 1 {
		t.Fatalf("out-of-scope green check must be unrelated, got %+v / %+v", byEvidence["prf_unrelated_green"], vc.Separated.UnrelatedChecks)
	}

	if len(vc.Separated.Approvals) != 1 || vc.Separated.Approvals[0].Applicability != ApplicabilityUnrelated {
		t.Fatalf("approval must remain separate non-proof record: %+v", vc.Separated.Approvals)
	}
	if len(vc.Separated.ClaimDefinitions) != 1 || len(vc.Separated.HealthCache) != 1 {
		t.Fatalf("claim definitions and derived health_cache must stay separate: claims=%d cache=%d",
			len(vc.Separated.ClaimDefinitions), len(vc.Separated.HealthCache))
	}

	if vc.Summary.ConservativeReadiness != "blocked_contradicted" {
		t.Fatalf("expected conservative readiness blocked_contradicted, got %s", vc.Summary.ConservativeReadiness)
	}

	filtered := vc.Filter("wrong_candidate", "obl_wrong_sha")
	if len(filtered.Groups) != 1 || len(filtered.Bindings) != 1 || filtered.Bindings[0].Evidence.EvidenceID != "prf_wrong_sha" {
		t.Fatalf("unexpected filtered constellation: %+v", filtered)
	}
}

func TestValidationConstellation_LiveAllApplicableReachesVerifiedCurrent(t *testing.T) {
	head := "1111111111111111111111111111111111111111"
	req := []string{"prf_current"}
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T00:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			Branch:     "agent/test/clean",
			HeadSHA:    head[:12],
			HeadCommit: head,
			Freshness:  "live",
			Watermark:  "seq:10",
			ReadOnly:   true,
		},
		Knowledge: []KnowledgeItem{
			{
				ID:             "obl_clean",
				Kind:           "obligation",
				Title:          "All checks pass on HEAD",
				Provenance:     "intent:clean",
				Status:         "met",
				RequiredProofs: &req,
			},
		},
		Proofs: []Proof{
			{
				ID:             "prf_current",
				Kind:           "proof_event",
				Status:         "verified",
				RecordedStatus: "passed",
				CandidateSHA:   head,
				ReceiptID:      "rcpt_100",
				CanonicalBound: true,
				TargetRef:      "obl_clean",
				Summary:        "Full test suite passed",
				RecordedAt:     "2026-12-11T00:00:00Z",
				AssuranceClass: "go_test_race",
			},
		},
	}
	snap.RecomputeSummary(0)
	vc := snap.ValidationConstellation
	if vc.Summary.ConservativeReadiness != "verified_current" {
		t.Fatalf("expected verified_current for complete live canonical proof, got %s (%v)",
			vc.Summary.ConservativeReadiness, vc.Summary.ReadinessReasons)
	}
	if len(vc.Groups) != 1 || vc.Groups[0].Stages.IndependentProof.State != "verified_current" {
		t.Fatalf("expected verified_current independent proof stage, got %+v", vc.Groups[0].Stages)
	}
}
