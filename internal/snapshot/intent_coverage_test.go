package snapshot

import (
	"slices"
	"testing"
)

func strPtrSlice(items ...string) *[]string {
	cp := append([]string{}, items...)
	return &cp
}

func TestIntentCoverage_PassingTestsWithUnimplementedRequirementRemainsUnproven(t *testing.T) {
	head := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T00:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			Branch:     "main",
			HeadSHA:    head[:12],
			HeadCommit: head,
			Freshness:  "live",
			Watermark:  "seq:50",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{
				ID:                "task_impl_a",
				Title:             "Implement requirement A",
				Status:            "done",
				VerificationState: "verified",
				IntentAnchor:      "intent:a",
				Component:         "internal/a",
			},
			{
				ID:                "task_open_b",
				Title:             "Requirement B not yet implemented",
				Status:            "open",
				VerificationState: "unverified",
				IntentAnchor:      "intent:b",
			},
		},
		Workspaces: []Workspace{
			{ID: "ws_a", Branch: "agent/a/task_impl_a", Status: "retired", TaskID: "task_impl_a"},
		},
		Proofs: []Proof{
			{ID: "claim:chk_a", Kind: "claim", TargetRef: "task_impl_a", Summary: "Check A"},
			{
				ID:                     "pe_a_pass",
				Kind:                   "proof_event",
				Status:                 "verified",
				RecordedStatus:         "pass",
				CandidateSHA:           head,
				CandidateApplicability: "current_verified",
				CanonicalBound:         true,
				TargetRef:              "chk_a",
				Summary:                "Check A passed",
			},

			{ID: "claim:chk_b", Kind: "claim", TargetRef: "task_open_b", Summary: "Check B"},
			{
				ID:                     "pe_b_pass_no_impl",
				Kind:                   "proof_event",
				Status:                 "verified",
				RecordedStatus:         "pass",
				CandidateSHA:           head,
				CandidateApplicability: "current_verified",
				CanonicalBound:         true,
				TargetRef:              "chk_b",
				Summary:                "Check B passed despite unimplemented task",
			},
			{
				ID:                     "pe_unrelated_pass",
				Kind:                   "proof_event",
				Status:                 "verified",
				RecordedStatus:         "pass",
				CandidateSHA:           head,
				CandidateApplicability: "current_verified",
				CanonicalBound:         true,
				TargetRef:              "unrelated_target",
				Summary:                "Unrelated passing suite",
			},
		},
		Knowledge: []KnowledgeItem{
			{
				ID:             "obl_a",
				Kind:           "obligation",
				Title:          "[high] Requirement A",
				Provenance:     "intent:a",
				Status:         "met",
				RequiredProofs: strPtrSlice("chk_a"),
			},
			{
				ID:             "obl_b",
				Kind:           "obligation",
				Title:          "[high] Requirement B",
				Provenance:     "intent:b",
				Status:         "open",
				RequiredProofs: strPtrSlice("chk_b"),
			},
		},
	}

	snap.RecomputeSummary(0)
	cov := snap.IntentCoverage
	if cov == nil {
		t.Fatalf("expected IntentCoverage to be populated")
	}
	if cov.SchemaVersion != IntentCoverageSchema {
		t.Fatalf("unexpected schema version: %q", cov.SchemaVersion)
	}
	if cov.Summary.UsesFileCounts {
		t.Fatalf("UsesFileCounts must strictly be false")
	}
	if cov.Summary.RatioBasis != "authoritative_obligations_and_applicable_proof_verdicts" {
		t.Fatalf("unexpected ratio basis: %q", cov.Summary.RatioBasis)
	}
	if cov.Summary.RequiredObligations != 2 || cov.Summary.ProvenObligations != 1 || cov.Summary.UnprovenObligations != 1 {
		t.Fatalf("unexpected summary counts: %+v", cov.Summary)
	}
	if !cov.Summary.DenominatorKnown || cov.Summary.AuthoritativeRatio == nil || *cov.Summary.AuthoritativeRatio != 0.5 {
		t.Fatalf("expected exact authoritative ratio 0.5, got known=%v ratio=%v", cov.Summary.DenominatorKnown, cov.Summary.AuthoritativeRatio)
	}
	if cov.Summary.UnrelatedChecksIgnored != 1 {
		t.Fatalf("expected 1 unrelated passing check ignored, got %d", cov.Summary.UnrelatedChecksIgnored)
	}

	var rowA, rowB *ObligationCoverageRow
	for i := range cov.Obligations {
		switch cov.Obligations[i].ID {
		case "obl_a":
			rowA = &cov.Obligations[i]
		case "obl_b":
			rowB = &cov.Obligations[i]
		}
	}
	if rowA == nil || rowB == nil {
		t.Fatalf("expected both obl_a and obl_b in coverage rows")
	}
	if rowA.CoverageState != CoverageStateProven {
		t.Fatalf("expected obl_a to be proven, got %q (gaps=%v)", rowA.CoverageState, rowA.GapStates)
	}
	if rowB.CoverageState != CoverageStateMissingImpl {
		t.Fatalf("expected unimplemented obl_b to be missing_implementation, got %q (gaps=%v)", rowB.CoverageState, rowB.GapStates)
	}
	if rowB.ImplementationObserved {
		t.Fatalf("expected obl_b.ImplementationObserved to be false")
	}
	if !rowB.NeverCompress {
		t.Fatalf("expected unimplemented obl_b to have NeverCompress=true")
	}
}

func TestIntentCoverage_CaptionsUnsupportedByReceiptsCannotAppearVerified(t *testing.T) {
	head := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T00:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			HeadSHA:    head[:12],
			HeadCommit: head,
			Freshness:  "live",
			Watermark:  "seq:10",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{ID: "t1", Title: "Done task without receipts", Status: "done", VerificationState: "claimed_unverified", IntentAnchor: "intent:cap"},
			{ID: "t2", Title: "Second task on same intent", Status: "done", VerificationState: "claimed_unverified", IntentAnchor: "intent:cap"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:cap", Kind: "intent", Title: "All checks passed and verified", Status: "accepted"},
			{ID: "intent:cap_alt", Kind: "intent", Title: "Fully tested ready to ship", Status: "accepted"},
			{
				ID:             "obl_caption",
				Kind:           "obligation",
				Title:          "Verified and ready to ship without receipts",
				Provenance:     "intent:cap",
				Status:         "met",
				RequiredProofs: strPtrSlice("claim_missing_receipt"),
			},
		},
		Proofs: []Proof{
			{ID: "claim:claim_missing_receipt", Kind: "claim", TargetRef: "t1", Summary: "Claim without execution receipt"},
			{ID: "app_1", Kind: "approval", Status: "verified", TargetRef: "obl_caption", Summary: "Human approval only"},
		},
	}

	snap.RecomputeSummary(0)
	cov := snap.IntentCoverage
	if cov == nil || len(cov.Obligations) != 1 {
		t.Fatalf("expected 1 obligation row, got %+v", cov)
	}
	row := cov.Obligations[0]
	if row.CoverageState == CoverageStateProven {
		t.Fatalf("obligation without qualifying receipt must NEVER be proven")
	}
	if !slices.Contains(row.GapStates, CoverageStateClaimedUnprov) {
		t.Fatalf("expected claimed_unproven gap state, got %v", row.GapStates)
	}
	if len(row.Captions) == 0 {
		t.Fatalf("expected unsupported captions to be recorded")
	}
	for _, capRef := range row.Captions {
		if capRef.SupportedByReceipt || capRef.VerifiedClaimAllowed {
			t.Fatalf("caption unsupported by receipt must NEVER have VerifiedClaimAllowed=true: %+v", capRef)
		}
	}
	if cov.Summary.UnsupportedCaptionsCount == 0 {
		t.Fatalf("expected UnsupportedCaptionsCount > 0")
	}
	if cov.Summary.ProvenObligations != 0 {
		t.Fatalf("expected 0 proven obligations, got %d", cov.Summary.ProvenObligations)
	}
}

func TestIntentCoverage_MissingRequirementsNeverDisappearUnderCompression(t *testing.T) {
	head := "cccccccccccccccccccccccccccccccccccccccc"
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T00:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			HeadSHA:    head[:12],
			HeadCommit: head,
			Freshness:  "live",
			Watermark:  "seq:99",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{ID: "t1", Status: "done", VerificationState: "verified", IntentAnchor: "intent:p1"},
			{ID: "t2", Status: "done", VerificationState: "verified", IntentAnchor: "intent:p2"},
			{ID: "t3", Status: "done", VerificationState: "verified", IntentAnchor: "intent:p3"},
			{ID: "t4", Status: "done", VerificationState: "verified", IntentAnchor: "intent:p4"},
		},
		Proofs: []Proof{
			{ID: "claim:c1", Kind: "claim"},
			{ID: "p1", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c1"},
			{ID: "claim:c2", Kind: "claim"},
			{ID: "p2", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c2"},
			{ID: "claim:c3", Kind: "claim"},
			{ID: "p3", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c3"},
			{ID: "claim:c4", Kind: "claim"},
			{ID: "p4", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c4"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "obl_p1", Kind: "obligation", Title: "Proven 1", Provenance: "intent:p1", Status: "met", RequiredProofs: strPtrSlice("c1")},
			{ID: "obl_p2", Kind: "obligation", Title: "Proven 2", Provenance: "intent:p2", Status: "met", RequiredProofs: strPtrSlice("c2")},
			{ID: "obl_p3", Kind: "obligation", Title: "Proven 3", Provenance: "intent:p3", Status: "met", RequiredProofs: strPtrSlice("c3")},
			{ID: "obl_p4", Kind: "obligation", Title: "Proven 4", Provenance: "intent:p4", Status: "met", RequiredProofs: strPtrSlice("c4")},
			{ID: "obl_missing_1", Kind: "obligation", Title: "Missing req 1", Provenance: "intent:m1", Status: "open", RequiredProofs: strPtrSlice("c_missing_1")},
			{ID: "obl_missing_2", Kind: "obligation", Title: "Missing req 2", Provenance: "intent:m2", Status: "open", RequiredProofs: strPtrSlice("c_missing_2")},
		},
	}

	snap.RecomputeSummary(0)
	compressed := snap.IntentCoverage.Compress(1)
	if compressed.Compression == nil || !compressed.Compression.Compressed || !compressed.Compression.MissingRequirementsPreserved {
		t.Fatalf("expected active compression with MissingRequirementsPreserved=true, got %+v", compressed.Compression)
	}
	if compressed.Compression.OmittedProvenCount != 4 {
		t.Fatalf("expected all 4 proven obligations to be folded under maxRows=1 when 2 missing exist, got %d", compressed.Compression.OmittedProvenCount)
	}
	keptIDs := make([]string, 0, len(compressed.Obligations))
	for _, o := range compressed.Obligations {
		keptIDs = append(keptIDs, o.ID)
	}
	if !slices.Contains(keptIDs, "obl_missing_1") || !slices.Contains(keptIDs, "obl_missing_2") {
		t.Fatalf("missing requirements MUST survive compression; kept=%v", keptIDs)
	}
}

func TestIntentCoverage_MultiRootCycleSafeAndAllGapStates(t *testing.T) {
	head := "dddddddddddddddddddddddddddddddddddddddd"
	oldSHA := "1111111111111111111111111111111111111111"
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T00:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			HeadSHA:    head[:12],
			HeadCommit: head,
			Freshness:  "live",
			Watermark:  "seq:77",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{ID: "t_ov", Status: "done", VerificationState: "verified", IntentAnchor: "intent:overlap"},
			{ID: "t_contra", Status: "done", VerificationState: "claimed_unverified", IntentAnchor: "intent:contra"},
			{ID: "t_stale", Status: "done", VerificationState: "claimed_unverified", IntentAnchor: "intent:stale"},
			{ID: "t_cyc1", Status: "in_progress", IntentAnchor: "intent:root1"},
			{ID: "t_cyc2", Status: "in_progress", IntentAnchor: "intent:root2"},
		},
		Proofs: []Proof{

			{ID: "claim:c_ov", Kind: "claim"},
			{ID: "pe_ov", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c_ov"},
			{ID: "pe_ov", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c_ov"},

			{ID: "claim:c_contra", Kind: "claim"},
			{ID: "pe_c_pass", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c_contra"},
			{ID: "pe_c_fail", Kind: "proof_event", Status: "failed", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c_contra"},

			{ID: "claim:c_stale", Kind: "claim"},
			{ID: "pe_stale", Kind: "proof_event", Status: "verified", CandidateSHA: oldSHA, CandidateApplicability: "historical_stale_head", TargetRef: "c_stale"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:orig", Kind: "intent", Title: "Original requested intent", Status: "original"},
			{ID: "intent:root1", Kind: "intent", Title: "Accepted intent root 1", Status: "accepted"},
			{ID: "intent:root2", Kind: "intent", Title: "Accepted intent root 2", Status: "accepted"},
			{ID: "intent:old", Kind: "intent", Title: "Superseded intent v0", Status: "superseded"},
			{ID: "dec_revoked", Kind: "decision", Title: "Revoked caching shortcut", Status: "revoked", Provenance: "session:1"},
			{ID: "rz_1", Kind: "risk_zone", Title: "Immutable migrations", Status: "enforced"},

			{ID: "obl_ov_1", Kind: "obligation", Title: "Overlap 1", Provenance: "intent:overlap", Status: "met", RequiredProofs: strPtrSlice("c_ov")},
			{ID: "obl_ov_2", Kind: "obligation", Title: "Overlap 2", Provenance: "intent:overlap", Status: "met", RequiredProofs: strPtrSlice("c_ov")},

			{ID: "obl_contra", Kind: "obligation", Title: "Contradicted obligation", Provenance: "intent:contra", Status: "met", RequiredProofs: strPtrSlice("c_contra")},

			{ID: "obl_stale", Kind: "obligation", Title: "Stale obligation", Provenance: "intent:stale", Status: "open", RequiredProofs: strPtrSlice("c_stale")},

			{ID: "obl_orphan", Kind: "obligation", Title: "Orphan obligation", Provenance: "", Status: "open", RequiredProofs: strPtrSlice()},

			{ID: "obl_cyc_1", Kind: "obligation", Title: "Cycle node 1", Provenance: "intent:root1", Status: "open", RequiredProofs: strPtrSlice("missing_claim_ref")},
			{ID: "obl_cyc_2", Kind: "obligation", Title: "Cycle node 2", Provenance: "intent:root2", Status: "open", RequiredProofs: strPtrSlice()},

			{ID: "obl_adv", Kind: "obligation", Title: "[advisory] Optional telemetry note", Provenance: "intent:root1", Status: "open", RequiredProofs: strPtrSlice()},
		},
		Relations: []RelationEdge{
			{ID: "e1", FromID: "obl_cyc_1", ToID: "obl_cyc_2", Kind: "depends_on"},
			{ID: "e2", FromID: "obl_cyc_2", ToID: "obl_cyc_1", Kind: "depends_on"},
			{ID: "e3", FromID: "obl_cyc_1", ToID: "dangling_target_99", Kind: "depends_on"},
			{ID: "e4", FromID: "obl_contra", ToID: "dec_revoked", Kind: "governed_by"},
		},
	}

	snap.RecomputeSummary(0)
	cov := snap.IntentCoverage
	if cov == nil {
		t.Fatalf("expected non-nil IntentCoverage")
	}
	if cov.IntentProvenance.OriginInferredFromTask {
		t.Fatalf("OriginInferredFromTask must always be false")
	}
	if cov.IntentProvenance.OriginalIntent != "Original requested intent" {
		t.Fatalf("expected explicit original intent, got %q", cov.IntentProvenance.OriginalIntent)
	}
	if len(cov.IntentProvenance.SupersededIntents) != 1 {
		t.Fatalf("expected 1 superseded intent, got %d", len(cov.IntentProvenance.SupersededIntents))
	}
	if len(cov.Graph.Roots) < 2 {
		t.Fatalf("expected multi-root graph with >=2 roots, got %v", cov.Graph.Roots)
	}
	if len(cov.Graph.Cycles) == 0 {
		t.Fatalf("expected cycle detection to preserve obl_cyc_1 <-> obl_cyc_2 cycle")
	}
	if cov.Summary.DuplicateReceiptsIgnored < 1 {
		t.Fatalf("expected duplicate receipts to be ignored and counted, got %d", cov.Summary.DuplicateReceiptsIgnored)
	}
	if cov.Summary.AdvisoryObligations != 1 {
		t.Fatalf("expected 1 advisory obligation excluded from required count, got %d", cov.Summary.AdvisoryObligations)
	}

	byID := map[string]ObligationCoverageRow{}
	for _, r := range cov.Obligations {
		byID[r.ID] = r
	}
	if !slices.Contains(byID["obl_ov_1"].GapStates, CoverageStateOverlapping) || !slices.Contains(byID["obl_ov_2"].GapStates, CoverageStateOverlapping) {
		t.Fatalf("expected overlapping gap on obl_ov_1 and obl_ov_2: %v / %v", byID["obl_ov_1"].GapStates, byID["obl_ov_2"].GapStates)
	}
	if byID["obl_contra"].CoverageState != CoverageStateContradicted {
		t.Fatalf("expected contradicted on obl_contra, got %q", byID["obl_contra"].CoverageState)
	}
	if !slices.Contains(byID["obl_stale"].GapStates, CoverageStateStale) {
		t.Fatalf("expected stale on obl_stale, got %v", byID["obl_stale"].GapStates)
	}
	if !slices.Contains(byID["obl_orphan"].GapStates, CoverageStateOrphaned) {
		t.Fatalf("expected orphaned on obl_orphan, got %v", byID["obl_orphan"].GapStates)
	}
	if !slices.Contains(byID["obl_cyc_1"].GapStates, CoverageStateUnresolvedRef) || !byID["obl_cyc_1"].InCycle || !byID["obl_cyc_2"].InCycle {
		t.Fatalf("expected unresolved_reference and InCycle on cycle pair: %+v / %+v", byID["obl_cyc_1"], byID["obl_cyc_2"])
	}
}

func TestIntentCoverage_BoundedWindowDisclosesIncompleteDenominator(t *testing.T) {
	snap := FixtureSnapshot()
	snap.Summary.EventCountIsLowerBound = true
	snap.RecomputeSummary(99999)
	cov := snap.IntentCoverage
	if cov == nil {
		t.Fatalf("expected IntentCoverage on FixtureSnapshot")
	}
	if !cov.Observation.WindowBounded || !cov.Observation.IncompleteDenominators {
		t.Fatalf("expected bounded window & incomplete denominator disclosure")
	}
	if cov.Summary.DenominatorKnown || cov.Summary.AuthoritativeRatio != nil || cov.Summary.DenominatorStatus != "incomplete_window" {
		t.Fatalf("bounded window must disclose incomplete denominator and never emit synthetic ratio: %+v", cov.Summary)
	}
}
