package snapshot

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestFixtureAndDisconnectedSnapshotsValidate(t *testing.T) {
	fix := FixtureSnapshot()
	if err := fix.Validate(); err != nil {
		t.Fatalf("fixture snapshot invalid: %v", err)
	}
	if fix.Source.Mode != "fixture" || fix.Source.Freshness != "fixture" || !fix.Source.ReadOnly {
		t.Fatalf("fixture watermark missing: %+v", fix.Source)
	}
	if fix.Summary.TasksTotal != len(fix.Tasks) || fix.Summary.ActiveAgents == 0 || fix.Summary.ProofCount == 0 || fix.Summary.KnowledgeCount == 0 {
		t.Fatalf("unexpected fixture summary: %+v", fix.Summary)
	}

	raw, err := json.Marshal(fix)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	var roundTrip Snapshot
	if err := json.Unmarshal(raw, &roundTrip); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	if err := roundTrip.Validate(); err != nil {
		t.Fatalf("round-trip snapshot invalid: %v", err)
	}

	source := roundTrip.Source
	baseline := source.FixtureBaseline
	if baseline == nil || baseline.Ref != "refs/heads/main" || len(baseline.Commit) != 40 ||
		len(source.HeadCommit) != 40 || baseline.Commit == source.HeadCommit || source.CheckoutID == "" {
		t.Fatalf("fixture baseline and checkout did not survive readback: %+v", source)
	}
	if roundTrip.Capsules == nil || roundTrip.Capsules.Observation.ObservedHead != source.HeadCommit ||
		roundTrip.Capsules.Observation.Watermark != source.Watermark || roundTrip.Capsules.Observation.CheckoutID != source.CheckoutID {
		t.Fatal("fixture capsule provenance does not match the containing snapshot")
	}
	capsuleIndex := slices.IndexFunc(roundTrip.Capsules.Items, func(capsule EvolutionCapsule) bool {
		return capsule.IntentAnchor == "intent:bounded-reconciliation"
	})
	if capsuleIndex < 0 {
		t.Fatal("fixture capsule for bounded reconciliation is missing")
	}
	capsule := roundTrip.Capsules.Items[capsuleIndex]
	if !slices.Contains(capsule.TaskIDs, "code_01dm_reconc04") ||
		!slices.Contains(capsule.WorkspaceIDs, "ws_orion_reconc04") ||
		!slices.Contains(capsule.ObligationIDs, "obl_01dm_unknown_budget") ||
		!slices.Contains(capsule.ProofIDs, "prf_01dm_report_only") {
		t.Fatalf("fixture capsule lost evidence links: %+v", capsule)
	}
	obligation := slices.IndexFunc(roundTrip.Knowledge, func(item KnowledgeItem) bool {
		return item.ID == "obl_01dm_unknown_budget"
	})
	if obligation < 0 || roundTrip.Knowledge[obligation].RequiredProofs == nil ||
		len(*roundTrip.Knowledge[obligation].RequiredProofs) != 1 {
		t.Fatal("fixture must identify the missing validation receipt")
	}
	missing := (*roundTrip.Knowledge[obligation].RequiredProofs)[0]
	if missing == "" || slices.ContainsFunc(roundTrip.Proofs, func(proof Proof) bool { return proof.ID == missing }) {
		t.Fatal("the pending fixture validation must refer to an unavailable receipt")
	}

	disc := DisconnectedSnapshot("example/service", "")
	if err := disc.Validate(); err != nil {
		t.Fatalf("disconnected snapshot invalid: %v", err)
	}
	if disc.Source.Mode != "disconnected" || disc.Source.Freshness != "disconnected" || disc.Summary.TasksTotal != 0 {
		t.Fatalf("unexpected disconnected snapshot: %+v", disc)
	}

	bad := fix
	bad.Source.ReadOnly = false
	if err := bad.Validate(); err == nil {
		t.Fatal("expected read_only=false snapshot to fail validation")
	}
}

func TestEvolutionModelGravityWellsAttentionAndWindowBounds(t *testing.T) {
	fix := FixtureSnapshot()
	if fix.Window == nil {
		t.Fatal("expected WindowBounds to be populated on fixture snapshot")
	}
	if fix.Window.ObservedEvents != len(fix.Events) || fix.Window.TotalEvents != len(fix.Events) || fix.Window.Bounded {
		t.Fatalf("unexpected fixture WindowBounds: %+v", fix.Window)
	}
	if len(fix.GravityWells) == 0 {
		t.Fatal("expected non-empty GravityWells on fixture snapshot")
	}
	if len(fix.Attention) == 0 {
		t.Fatal("expected non-empty Attention items on fixture snapshot")
	}
	hasBlockedAtt := false
	hasStaleLeaseAtt := false
	for _, a := range fix.Attention {
		if a.Category == "blocked_chain" && a.RequiresHumanAction {
			hasBlockedAtt = true
		}
		if a.Category == "stale_lease" && !a.RequiresHumanAction && a.AutonomousRepairPossible {
			hasStaleLeaseAtt = true
		}
	}
	if !hasBlockedAtt || !hasStaleLeaseAtt {
		t.Fatalf("expected both blocked_chain (human) and stale_lease (autonomous) attention items, got %+v", fix.Attention)
	}

	fix.RecomputeSummary(1011672)
	if !fix.Window.Bounded || fix.Window.TotalEvents != 1011672 || fix.Window.ObservedEvents != len(fix.Events) {
		t.Fatalf("expected bounded window for 1M total events, got %+v", fix.Window)
	}

	unproven := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-04T00:00:00Z",
		Source:        Source{Mode: "local_sqlite", Repository: "synthetic/unproven", Freshness: "live", ReadOnly: true},
		Tasks: []Task{
			{ID: "t1", Title: "Unverified done", Status: "done", VerificationState: "claimed_unverified", UpdatedAt: "2026-12-04T00:00:00Z"},
			{ID: "t2", Title: "Another done without proof", Status: "done", VerificationState: "unverified", UpdatedAt: "2026-12-04T00:00:00Z"},
		},
	}
	unproven.RecomputeSummary(2)
	if unproven.Summary.TasksVerifiedDone != 0 || unproven.Summary.TasksClaimedDone != 2 {
		t.Fatalf("expected 0 verified / 2 claimed-only done, got %+v", unproven.Summary)
	}
	foundGap := false
	for _, a := range unproven.Attention {
		if a.Category == "claimed_unverified_gap" && a.RequiresHumanAction {
			foundGap = true
		}
	}
	if !foundGap {
		t.Fatalf("expected claimed_unverified_gap attention item, got %+v", unproven.Attention)
	}
	if len(unproven.GravityWells) == 0 || unproven.GravityWells[0].VerificationPhase != "claimed_unverified" {
		t.Fatalf("expected claimed_unverified well phase, got %+v", unproven.GravityWells)
	}
}

func TestEvolutionKeepsKnowledgeStatusSeparateFromProofPhase(t *testing.T) {
	s := Snapshot{
		Tasks: []Task{{ID: "verified-task", Status: "done", VerificationState: "verified"}},
		Knowledge: []KnowledgeItem{
			{ID: "recorded-obligation", Kind: "obligation", Status: "met"},
			{ID: "recorded-commitment", Kind: "commitment", Status: "verified"},
		},
	}
	s.BuildEvolutionModel()
	if len(s.GravityWells) != 3 || s.GravityWells[0].VerificationPhase != "verified" {
		t.Fatalf("expected the verified task and two knowledge wells, got %+v", s.GravityWells)
	}
	for _, well := range s.GravityWells[1:] {
		wantStatus := "met"
		if well.Kind == "commitment" {
			wantStatus = "verified"
		}
		if well.Status != wantStatus || well.VerificationPhase != "unverified" || len(well.ProofIDs) != 0 {
			t.Errorf("recorded %s changed or supplied verification: %+v", well.Kind, well)
		}
	}
}

func TestClassifyRepositoryPostureTruthfulness(t *testing.T) {
	cases := []struct {
		name string
		in   RepositorySummary
		want string
	}{
		{
			name: "quiet verified repo",
			in:   RepositorySummary{Freshness: "live", TasksDone: 38, TasksVerifiedDone: 38, TasksClaimedDone: 0},
			want: "quiet_verified",
		},
		{
			name: "active verified repo",
			in:   RepositorySummary{Freshness: "live", TasksDone: 112, TasksVerifiedDone: 112, TasksActiveLeased: 4, ActiveAgents: 2},
			want: "active_verified",
		},
		{
			name: "active repo with zero completed or verified work",
			in:   RepositorySummary{Freshness: "live", TasksInProgress: 1, TasksActiveLeased: 1},
			want: "busy_unproven",
		},
		{
			name: "stale counts cannot establish current verified posture",
			in:   RepositorySummary{Freshness: "stale", TasksDone: 2, TasksVerifiedDone: 2, ActiveAgents: 1},
			want: "observation_incomplete",
		},
		{
			name: "missing freshness cannot establish current verified posture",
			in:   RepositorySummary{TasksDone: 2, TasksVerifiedDone: 2},
			want: "observation_incomplete",
		},
		{
			name: "contradictory completion counts cannot establish verified posture",
			in:   RepositorySummary{Freshness: "live", TasksDone: 2, TasksVerifiedDone: 2, TasksClaimedDone: 1, ActiveAgents: 1},
			want: "busy_unproven",
		},
		{
			name: "busy unproven repo (claimed-only done, zero verified)",
			in:   RepositorySummary{Freshness: "live", TasksDone: 94, TasksVerifiedDone: 0, TasksClaimedDone: 94, TasksStaleLeased: 206},
			want: "busy_unproven",
		},
		{
			name: "attention required (blocked or human attention)",
			in:   RepositorySummary{Freshness: "live", TasksBlocked: 2, TasksVerifiedDone: 10},
			want: "attention_required",
		},
		{
			name: "idle unproven (empty/new repo)",
			in:   RepositorySummary{Freshness: "live", TasksOpen: 3},
			want: "idle_unproven",
		},
		{
			name: "disconnected repo",
			in:   RepositorySummary{Freshness: "disconnected"},
			want: "disconnected",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyRepositoryPosture(tc.in); got != tc.want {
				t.Fatalf("ClassifyRepositoryPosture(%+v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestNormalizeProofRecordAndDenominatorsIssue55(t *testing.T) {
	headA := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	headB := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	treeA := "1111111111111111111111111111111111111111"
	treeB := "2222222222222222222222222222222222222222"
	baseA := "3333333333333333333333333333333333333333"
	baseB := "4444444444444444444444444444444444444444"

	proofs := []Proof{

		NormalizeProofRecord(Proof{
			ID: "p_valid", Kind: "task_verification", RecordedStatus: "pass",
			CandidateSHA: headA, TreeSHA: treeA, BaseSHA: baseA,
			PolicyRevision: "pol-v2", RepoScope: "DecapodLabs/darkmatter",
			ReceiptID: "rcpt_real_01", CustodyState: "active", TargetRef: "t_ok",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_absent", Kind: "proof_event", RecordedStatus: "pass", TargetRef: "t_absent",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_stale_head", Kind: "task_verification", RecordedStatus: "pass",
			CandidateSHA: headB, TargetRef: "t_stale",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_diff_tree", Kind: "task_verification", RecordedStatus: "pass",
			CandidateSHA: headA, TreeSHA: treeB, TargetRef: "t_tree",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_diff_base", Kind: "task_verification", RecordedStatus: "pass",
			CandidateSHA: headA, BaseSHA: baseB, TargetRef: "t_base",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_diff_policy", Kind: "task_verification", RecordedStatus: "pass",
			CandidateSHA: headA, PolicyRevision: "pol-v1", TargetRef: "t_pol",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_diff_repo", Kind: "task_verification", RecordedStatus: "pass",
			CandidateSHA: headA, RepoScope: "DecapodLabs/other-repo", TargetRef: "t_repo",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_synth", Kind: "task_verification", RecordedStatus: "pass",
			CandidateSHA: headA, ReceiptID: "synthetic_rcpt_99", TargetRef: "t_synth",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_retired", Kind: "task_verification", RecordedStatus: "pass",
			CandidateSHA: headA, CustodyState: "released", TargetRef: "t_ret",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "p_failed", Kind: "proof_event", RecordedStatus: "failed", CandidateSHA: headA, TargetRef: "t_fail",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),
		NormalizeProofRecord(Proof{
			ID: "p_denied", Kind: "proof_event", RecordedStatus: "denied", CandidateSHA: headA, TargetRef: "t_deny",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),
		NormalizeProofRecord(Proof{
			ID: "p_contra", Kind: "proof_event", RecordedStatus: "contradictory", CandidateSHA: headA, TargetRef: "t_contra",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),
		NormalizeProofRecord(Proof{
			ID: "p_persist", Kind: "task_verification", RecordedStatus: "persistence_failed", CandidateSHA: headA, TargetRef: "t_persist",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),

		NormalizeProofRecord(Proof{
			ID: "approval:a1", Kind: "approval", Status: "verified", CandidateSHA: headA, TargetRef: "t_app_only",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),
		NormalizeProofRecord(Proof{
			ID: "claim:c1", Kind: "claim", Status: "verified", TargetRef: "t_claim",
		}, headA, treeA, baseA, "pol-v2", "DecapodLabs/darkmatter"),
	}

	byID := map[string]Proof{}
	for _, p := range proofs {
		byID[p.ID] = p
	}
	if !byID["p_valid"].IsCurrentVerified() {
		t.Fatalf("expected p_valid to be current_verified, got %+v", byID["p_valid"])
	}
	if byID["p_absent"].CandidateSHA != "" || byID["p_absent"].Applicability != "unknown_binding" || byID["p_absent"].IsCurrentVerified() {
		t.Fatalf("p_absent must never backfill HEAD: %+v", byID["p_absent"])
	}
	for id, wantApp := range map[string]string{
		"p_stale_head":  "historical_stale_head",
		"p_diff_tree":   "mismatched_tree",
		"p_diff_base":   "mismatched_base",
		"p_diff_policy": "mismatched_policy",
		"p_diff_repo":   "mismatched_repo",
		"p_synth":       "synthetic_receipt",
		"p_retired":     "custody_retired",
		"p_failed":      "failed",
		"p_denied":      "denied",
		"p_contra":      "contradictory",
		"p_persist":     "persistence_failed",
		"approval:a1":   "approval_only",
		"claim:c1":      "claim_only",
	} {
		if got := byID[id]; got.Applicability != wantApp || got.IsCurrentVerified() || got.CanonicalBound {
			t.Fatalf("%s: expected applicability=%q canonical_bound=false, got %+v", id, wantApp, got)
		}
	}

	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T00:00:00Z",
		Source:        Source{Mode: "local_sqlite", Repository: "DecapodLabs/darkmatter", Freshness: "live", ReadOnly: true, HeadCommit: headA},
		Tasks: []Task{
			{ID: "t_ok", Title: "Verified task", Status: "done", VerificationState: "verified"},
			{ID: "t_app_only", Title: "Approved but unexecuted", Status: "done", VerificationState: "unverified"},
			{ID: "t_contra", Title: "Contradictory task", Status: "done", VerificationState: "verified"},
		},
		Proofs: proofs,
	}
	snap.RecomputeSummary(0)

	if snap.Summary.ProofsNonProofRecordsCount != 2 ||
		snap.Summary.ProofsUnknownBindingCount != 1 ||
		snap.Summary.ProofsApplicableCount != 12 ||
		snap.Summary.ProofsCurrentVerifiedCount != 1 ||
		snap.Summary.ProofsStaleCount != 6 ||
		snap.Summary.ProofsFailedCount != 4 ||
		snap.Summary.ProofsContradictoryCount != 1 {
		t.Fatalf("unexpected proof denominators: %+v", snap.Summary)
	}

	wellByID := map[string]GravityWell{}
	for _, w := range snap.GravityWells {
		wellByID[w.ID] = w
	}
	if wellByID["t_app_only"].VerificationPhase == "verified" {
		t.Fatalf("approval must never promote well to verified: %+v", wellByID["t_app_only"])
	}
	if wellByID["t_contra"].VerificationPhase != "contradictory" {
		t.Fatalf("contradictory proof must prevent well from showing verified: %+v", wellByID["t_contra"])
	}

	degradedRepo := RepositorySummary{Freshness: "degraded", TasksDone: 2, TasksVerifiedDone: 2}
	if dims := ClassifyRepositoryDimensions(degradedRepo); dims.Assurance == "verified" {
		t.Fatalf("degraded repo must never classify assurance=verified: %+v", dims)
	}
	failedProofRepo := RepositorySummary{Freshness: "live", TasksDone: 2, TasksVerifiedDone: 2, ProofsFailedCount: 1}
	if dims := ClassifyRepositoryDimensions(failedProofRepo); dims.Assurance == "verified" || dims.Attention != "human_required" {
		t.Fatalf("repo with failed proof must never classify assurance=verified: %+v", dims)
	}
	if posture := ClassifyRepositoryPosture(failedProofRepo); posture != "attention_required" {
		t.Fatalf("repo with failed proof must classify posture=attention_required, got %q", posture)
	}
}

func TestClassifyRepositoryDimensionsOrthogonality(t *testing.T) {
	cases := []struct {
		name        string
		in          RepositorySummary
		wantPosture string
		wantDims    RepositoryDimensions
		wantHuman   int
	}{
		{
			name: "active repo with zero completed tasks is never verified",
			in: RepositorySummary{
				Freshness:         "live",
				TasksInProgress:   2,
				TasksActiveLeased: 2,
				TasksDone:         0,
				TasksVerifiedDone: 0,
			},
			wantPosture: "busy_unproven",
			wantDims: RepositoryDimensions{
				Activity:         "active",
				WorkActivity:     "active",
				Assurance:        "unproven",
				EvidenceCoverage: "unproven",
				Attention:        "clear",
				Freshness:        "live",
			},
			wantHuman: 0,
		},
		{
			name: "verified repo with blocked task keeps assurance verified and attention human_required orthogonal",
			in: RepositorySummary{
				Freshness:           "live",
				TasksActiveLeased:   1,
				TasksDone:           10,
				TasksVerifiedDone:   10,
				TasksClaimedDone:    0,
				TasksBlocked:        2,
				HumanAttentionCount: 3,
			},
			wantPosture: "attention_required",
			wantDims: RepositoryDimensions{
				Activity:         "active",
				WorkActivity:     "active",
				Assurance:        "verified",
				EvidenceCoverage: "verified",
				Attention:        "human_required",
				Freshness:        "live",
			},
			wantHuman: 3,
		},
		{
			name: "mixed verified and claimed-only completions produce mixed assurance and hygiene attention",
			in: RepositorySummary{
				Freshness:         "live",
				TasksDone:         5,
				TasksVerifiedDone: 3,
				TasksClaimedDone:  2,
			},
			wantPosture: "busy_unproven",
			wantDims: RepositoryDimensions{
				Activity:         "quiet",
				WorkActivity:     "quiet",
				Assurance:        "mixed",
				EvidenceCoverage: "mixed",
				Attention:        "hygiene",
				Freshness:        "live",
			},
			wantHuman: 0,
		},
		{
			name: "stale observation cannot claim verified assurance",
			in: RepositorySummary{
				Freshness:         "stale",
				TasksDone:         4,
				TasksVerifiedDone: 4,
				ActiveAgents:      1,
			},
			wantPosture: "observation_incomplete",
			wantDims: RepositoryDimensions{
				Activity:         "active",
				WorkActivity:     "active",
				Assurance:        "unknown",
				EvidenceCoverage: "unknown",
				Attention:        "clear",
				Freshness:        "stale",
			},
			wantHuman: 0,
		},
		{
			name: "missing freshness reports unknown freshness and unknown assurance",
			in: RepositorySummary{
				TasksDone:         2,
				TasksVerifiedDone: 2,
			},
			wantPosture: "observation_incomplete",
			wantDims: RepositoryDimensions{
				Activity:         "quiet",
				WorkActivity:     "quiet",
				Assurance:        "unknown",
				EvidenceCoverage: "unknown",
				Attention:        "clear",
				Freshness:        "unknown",
			},
			wantHuman: 0,
		},
		{
			name: "disconnected repository reports unknown activity assurance and attention",
			in: RepositorySummary{
				Freshness:         "disconnected",
				TasksDone:         5,
				TasksVerifiedDone: 5,
				TasksBlocked:      2,
			},
			wantPosture: "disconnected",
			wantDims: RepositoryDimensions{
				Activity:         "unknown",
				WorkActivity:     "unknown",
				Assurance:        "unknown",
				EvidenceCoverage: "unknown",
				Attention:        "unknown",
				Freshness:        "disconnected",
			},
			wantHuman: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyRepositoryPosture(tc.in); got != tc.wantPosture {
				t.Fatalf("posture = %q, want %q", got, tc.wantPosture)
			}
			if got := ClassifyRepositoryDimensions(tc.in); got != tc.wantDims {
				t.Fatalf("dimensions = %+v, want %+v", got, tc.wantDims)
			}
			if got := tc.in.EffectiveHumanAttention(); got != tc.wantHuman {
				t.Fatalf("EffectiveHumanAttention() = %d, want %d", got, tc.wantHuman)
			}
		})
	}
}

func TestNormalizeProofRecordAssuranceStates134(t *testing.T) {
	headA := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	headOld := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	treeA := "1111111111111111111111111111111111111111"
	baseA := "3333333333333333333333333333333333333333"
	pol := "pol-134"
	repo := "org/synth-assurance-134"

	cases := []struct {
		name           string
		in             Proof
		wantStatus     string
		wantApp        string
		wantVerified   bool
		wantCanonBound bool
	}{
		{
			name: "known_good exact revision match",
			in: Proof{
				ID: "p_known_good", Kind: "proof_event", RecordedStatus: "passed",
				CandidateSHA: headA, TreeSHA: treeA, BaseSHA: baseA,
				PolicyRevision: pol, RepoScope: repo, ReceiptID: "rcpt_134_good",
				AssuranceClass: "verified_gate", TargetRef: "t_good",
			},
			wantStatus: "verified", wantApp: "current_verified", wantVerified: true, wantCanonBound: true,
		},
		{
			name: "bounded_observed never elevated to universal verified",
			in: Proof{
				ID: "p_bounded", Kind: "proof_event", RecordedStatus: "passed",
				CandidateSHA: headA, TreeSHA: treeA, BaseSHA: baseA,
				PolicyRevision: pol, RepoScope: repo, ReceiptID: "rcpt_134_bounded",
				AssuranceClass: "bounded_observed", CoverageScope: "100 synthetic traces", TargetRef: "t_bounded",
			},
			wantStatus: "bounded_observed", wantApp: "bounded_observed", wantVerified: false, wantCanonBound: false,
		},
		{
			name: "conditional preserves assumption boundary and never elevates to universal verified",
			in: Proof{
				ID: "p_conditional", Kind: "proof_event", RecordedStatus: "conditional",
				CandidateSHA: headA, TreeSHA: treeA, BaseSHA: baseA,
				PolicyRevision: pol, RepoScope: repo, ReceiptID: "rcpt_134_cond",
				AssuranceClass: "conditional", TargetRef: "t_cond",
			},
			wantStatus: "conditional", wantApp: "conditional", wantVerified: false, wantCanonBound: false,
		},
		{
			name: "failed stays failed",
			in: Proof{
				ID: "p_failed", Kind: "proof_event", RecordedStatus: "failed",
				CandidateSHA: headA, TargetRef: "t_fail",
			},
			wantStatus: "failed", wantApp: "failed", wantVerified: false, wantCanonBound: false,
		},
		{
			name: "revoked passing receipt fails closed",
			in: Proof{
				ID: "p_revoked", Kind: "proof_event", RecordedStatus: "passed",
				CandidateSHA: headA, TreeSHA: treeA, BaseSHA: baseA,
				PolicyRevision: pol, RepoScope: repo, ReceiptID: "rcpt_134_revoked",
				Revoked: true, RevokedByEventID: "ev_revoke_1", TargetRef: "t_revoked",
			},
			wantStatus: "failed", wantApp: "revoked", wantVerified: false, wantCanonBound: false,
		},
		{
			name: "missing evidence stays missing",
			in: Proof{
				ID: "p_missing", Kind: "proof_event", RecordedStatus: "missing",
				CandidateSHA: headA, TargetRef: "t_missing",
			},
			wantStatus: "missing", wantApp: "missing", wantVerified: false, wantCanonBound: false,
		},
		{
			name: "stale revision mismatch never verified",
			in: Proof{
				ID: "p_stale", Kind: "proof_event", RecordedStatus: "passed",
				CandidateSHA: headOld, ReceiptID: "rcpt_134_stale", TargetRef: "t_stale",
			},
			wantStatus: "stale", wantApp: "historical_stale_head", wantVerified: false, wantCanonBound: false,
		},
		{
			name: "not_executed distinct from pass and fail",
			in: Proof{
				ID: "p_not_exec", Kind: "proof_event", RecordedStatus: "not_executed",
				CandidateSHA: headA, TargetRef: "t_not_exec",
			},
			wantStatus: "not_executed", wantApp: "not_executed", wantVerified: false, wantCanonBound: false,
		},
		{
			name: "unsupported stays unsupported",
			in: Proof{
				ID: "p_unsupported", Kind: "proof_event", RecordedStatus: "unsupported",
				CandidateSHA: headA, TargetRef: "t_unsupported",
			},
			wantStatus: "unsupported", wantApp: "unsupported", wantVerified: false, wantCanonBound: false,
		},
		{
			name: "incomplete stays partial and never verified",
			in: Proof{
				ID: "p_incomplete", Kind: "proof_event", RecordedStatus: "incomplete",
				CandidateSHA: headA, TargetRef: "t_incomplete",
			},
			wantStatus: "partial", wantApp: "partial", wantVerified: false, wantCanonBound: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeProofRecord(tc.in, headA, treeA, baseA, pol, repo)
			if got.Status != tc.wantStatus || got.Applicability != tc.wantApp {
				t.Fatalf("got status=%q applicability=%q, want status=%q applicability=%q", got.Status, got.Applicability, tc.wantStatus, tc.wantApp)
			}
			if got.IsCurrentVerified() != tc.wantVerified {
				t.Fatalf("IsCurrentVerified()=%v, want %v (%+v)", got.IsCurrentVerified(), tc.wantVerified, got)
			}
			if got.CanonicalBound != tc.wantCanonBound {
				t.Fatalf("CanonicalBound=%v, want %v (%+v)", got.CanonicalBound, tc.wantCanonBound, got)
			}
		})
	}
}
