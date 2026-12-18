package snapshot

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func buildFiftyFileFixtureSnapshot() Snapshot {
	const head = "a1b2c3d4e5f60718293a4b5c6d7e8f9012345678"
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T04:00:00Z",
		Source: Source{
			Mode:       "fixture",
			Repository: "DecapodLabs/darkmatter-scale50",
			CheckoutID: "chk-scale-50",
			Branch:     "agent/clustering/scale-50",
			HeadSHA:    head[:12],
			HeadCommit: head,
			Freshness:  "live",
			Watermark:  "wm:500",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{ID: "task_ret_1", Title: "Implement retention window eviction", IntentAnchor: "intent:retention-window", Component: "internal/retention", Status: "done", VerificationState: "verified"},
			{ID: "task_ret_2", Title: "Verify retention bounds", IntentAnchor: "intent:retention-window", Component: "internal/retention", Status: "done", VerificationState: "verified"},
			{ID: "task_fence_1", Title: "Enforce shard write fence", IntentAnchor: "intent:shard-fencing", Component: "internal/fencing", Status: "in_progress"},
			{ID: "task_fence_2", Title: "Resolve cutover lock conflict", IntentAnchor: "intent:shard-fencing", Component: "internal/fencing", Status: "blocked"},
			{ID: "task_pool_1", Title: "Clamp per-tenant pool quota", IntentAnchor: "intent:pool-isolation", Component: "internal/pool", Status: "done", VerificationState: "claimed_unverified"},
			{ID: "task_pol_1", Title: "Wire report-only policy envelope", IntentAnchor: "intent:policy-envelope", Component: "internal/policy", Status: "in_progress"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:retention-window", Kind: "intent", Title: "Enforce bounded retention window"},
			{ID: "intent:shard-fencing", Kind: "intent", Title: "Fence writes across shard cutover"},
			{ID: "intent:pool-isolation", Kind: "intent", Title: "Isolate tenant connection pools"},
			{ID: "intent:policy-envelope", Kind: "intent", Title: "Enforce report-only policy envelope"},
			{ID: "obl:retention", Kind: "obligation", Provenance: "intent:retention-window", Status: "satisfied", Title: "Retention bounds verified"},
			{ID: "obl:fence", Kind: "obligation", Provenance: "intent:shard-fencing", Status: "unmet", Title: "Zero split-brain writes proven"},
			{ID: "obl:pool", Kind: "obligation", Provenance: "intent:pool-isolation", Status: "open", Title: "Noisy-neighbor p99 SLO"},
		},
		Proofs: []Proof{
			{ID: "prf:retention", Kind: "task_verification", Status: "verified", CandidateSHA: head, CanonicalBound: true, TargetRef: "task_ret_1", Summary: "Retention suite passed"},
			{ID: "prf:pool-claim", Kind: "claim", Status: "pending", CandidateSHA: head, TargetRef: "task_pool_1", Summary: "Pool SLO benchmark claim"},
			{ID: "prf:policy-legacy", Kind: "proof_event", Status: "unverified", CandidateApplicability: "unknown", TargetRef: "task_pol_1", Summary: "Legacy policy check"},
		},
		Workspaces: []Workspace{
			{ID: "ws:ret", TaskID: "task_ret_1", Branch: "agent/ret", Status: "active"},
			{ID: "ws:fence", TaskID: "task_fence_1", Branch: "agent/fence", Status: "active"},
			{ID: "ws:pool", TaskID: "task_pool_1", Branch: "agent/pool", Status: "idle"},
			{ID: "ws:pol", TaskID: "task_pol_1", Branch: "agent/pol", Status: "active"},
		},
		Events: []Event{
			{EventID: "ev:01", Seq: 1, Kind: "task.completed", TaskID: "task_ret_1", Summary: "Retention task done"},
			{EventID: "ev:02", Seq: 2, Kind: "task.blocked", TaskID: "task_fence_2", Summary: "Cutover lock blocked"},
			{EventID: "ev:03", Seq: 3, Kind: "observation.unlinked", Summary: "Unbound workspace telemetry"},
		},
	}

	for i := 1; i <= 12; i++ {
		ch := ObservedFileChange{
			Path:       fmt.Sprintf("internal/retention/file_%02d.go", i),
			Component:  "internal/retention",
			Contract:   "contract:retention.v1",
			Symbols:    []string{fmt.Sprintf("RetentionRule%02d", i)},
			ChangeKind: "modified",
			Effect:     "observed",
		}
		switch i % 4 {
		case 0:
			ch.TaskID = "task_ret_1"
		case 1:
			ch.IntentAnchor = "intent:retention-window"
		case 2:
			ch.ObligationID = "obl:retention"
		case 3:
			ch.ProofID = "prf:retention"
		}
		snap.ObservedChanges = append(snap.ObservedChanges, ch)
	}

	for i := 1; i <= 11; i++ {
		ch := ObservedFileChange{
			Path:       fmt.Sprintf("internal/fencing/shard_%02d.go", i),
			Component:  "internal/fencing",
			Contract:   "contract:fencing.v1",
			Symbols:    []string{fmt.Sprintf("FenceGuard%02d", i)},
			ChangeKind: "modified",
			Effect:     "observed",
		}
		if i <= 6 {
			ch.TaskID = "task_fence_1"
		} else {
			ch.IntentAnchor = "intent:shard-fencing"
		}
		snap.ObservedChanges = append(snap.ObservedChanges, ch)
	}

	for i := 1; i <= 10; i++ {
		ch := ObservedFileChange{
			Path:       fmt.Sprintf("internal/pool/quota_%02d.go", i),
			Component:  "internal/pool",
			Contract:   "contract:pool.v1",
			Symbols:    []string{fmt.Sprintf("PoolQuota%02d", i)},
			ChangeKind: "modified",
			Effect:     "observed",
		}
		switch {
		case i <= 5:
			ch.TaskID = "task_pool_1"
		case i <= 8:

			ch.Component = ""
		default:

			ch.Contract = ""
		}
		snap.ObservedChanges = append(snap.ObservedChanges, ch)
	}

	for i := 1; i <= 9; i++ {
		path := fmt.Sprintf("internal/policy/envelope_%02d.go", i)
		sym := fmt.Sprintf("PolicyEnvelope%02d", i)
		ch := ObservedFileChange{
			Path:       path,
			Contract:   "contract:policy.v1",
			Symbols:    []string{sym},
			ChangeKind: "added",
			Effect:     "observed",
		}
		if i <= 5 {
			snap.Relations = append(snap.Relations, RelationEdge{
				ID: fmt.Sprintf("rel:pol:file:%02d", i), FromID: "task_pol_1", ToID: path, Kind: "touches_file",
			})
		} else {
			snap.Relations = append(snap.Relations, RelationEdge{
				ID: fmt.Sprintf("rel:pol:sym:%02d", i), FromID: "task_pol_1", ToID: sym, Kind: "defines_symbol",
			})
		}
		snap.ObservedChanges = append(snap.ObservedChanges, ch)
	}

	for i := 1; i <= 8; i++ {
		snap.ObservedChanges = append(snap.ObservedChanges, ObservedFileChange{
			Path:       fmt.Sprintf("misc/unrelated_%02d.txt", i),
			Component:  "internal/shared_unowned",
			ChangeKind: "modified",
			Effect:     "observed",
		})
	}

	return snap
}

func TestCapsuleClustering50FileFixture(t *testing.T) {
	snap := buildFiftyFileFixtureSnapshot()
	if len(snap.ObservedChanges) != 50 {
		t.Fatalf("expected 50 observed files in fixture, got %d", len(snap.ObservedChanges))
	}
	snap.RecomputeSummary(len(snap.Events))
	proj := snap.Capsules
	if proj == nil {
		t.Fatal("expected EvolutionCapsuleProjection to be populated")
	}
	if proj.ClusteringVersion != CapsuleClusteringVersion {
		t.Fatalf("unexpected clustering_version: %q", proj.ClusteringVersion)
	}
	if !strings.HasPrefix(proj.ClusteringDigest, "sha256:") || len(proj.ClusteringDigest) != 71 {
		t.Fatalf("expected valid sha256 clustering_digest, got %q", proj.ClusteringDigest)
	}
	if len(proj.Items) != 4 {
		t.Fatalf("expected 4 semantic capsules, got %d", len(proj.Items))
	}

	if proj.Items[0].IntentAnchor != "intent:shard-fencing" || proj.Items[0].BlockedTasks != 1 {
		t.Fatalf("expected blocked shard-fencing capsule first, got %+v", proj.Items[0])
	}

	cov := proj.CoverageIndicator
	if cov.TotalFiles != 50 || cov.GroupedFiles != 42 || cov.UngroupedFiles != 8 {
		t.Fatalf("unexpected 50-file coverage accounting: %+v", cov)
	}
	if len(proj.UngroupedFiles) != 8 || len(proj.UnclassifiedActivity.UngroupedFiles) != 8 {
		t.Fatalf("expected 8 preserved ungrouped files, got %v", proj.UngroupedFiles)
	}
	for i := 1; i <= 8; i++ {
		want := fmt.Sprintf("misc/unrelated_%02d.txt", i)
		if !slices.Contains(proj.UngroupedFiles, want) {
			t.Fatalf("unrelated file %q vanished from ungrouped_files", want)
		}
	}
	if !slices.Equal(proj.UnclassifiedEvents, []string{"ev:03"}) || !slices.Equal(proj.UngroupedEvents, []string{"ev:03"}) {
		t.Fatalf("unclassified event not preserved: %v / %v", proj.UnclassifiedEvents, proj.UngroupedEvents)
	}
	if proj.UnclassifiedCount != 9 {
		t.Fatalf("expected unclassified_count=9, got %d (%+v)", proj.UnclassifiedCount, proj.UnclassifiedActivity)
	}

	wantFileCounts := map[string]int{
		"intent:retention-window": 12,
		"intent:shard-fencing":    11,
		"intent:pool-isolation":   10,
		"intent:policy-envelope":  9,
	}
	seenGrouped := map[string]bool{}
	for _, cap := range proj.Items {
		if cap.ID == "" || cap.CapsuleID != cap.ID || !strings.HasPrefix(cap.CapsuleID, "capsule:") {
			t.Fatalf("invalid canonical capsule_id: id=%q capsule_id=%q", cap.ID, cap.CapsuleID)
		}
		if cap.CaptionAuthority != CaptionAuthorityUntrusted {
			t.Fatalf("expected caption_authority=%q, got %q", CaptionAuthorityUntrusted, cap.CaptionAuthority)
		}
		if len(cap.GroupingBasis) == 0 || len(cap.SupportingAnchors) == 0 {
			t.Fatalf("capsule %s missing provenance: basis=%v anchors=%v", cap.ID, cap.GroupingBasis, cap.SupportingAnchors)
		}
		if got := len(cap.Files); got != wantFileCounts[cap.IntentAnchor] {
			t.Fatalf("capsule %s file count=%d, want %d", cap.IntentAnchor, got, wantFileCounts[cap.IntentAnchor])
		}
		for _, f := range cap.Files {
			if seenGrouped[f] {
				t.Fatalf("file %q duplicated across capsules", f)
			}
			if slices.Contains(proj.UngroupedFiles, f) {
				t.Fatalf("file %q appeared in both grouped and ungrouped sets", f)
			}
			seenGrouped[f] = true
		}
		switch cap.IntentAnchor {
		case "intent:retention-window":
			if cap.CoverageIndicator != CapsuleCoverageVerified {
				t.Fatalf("retention capsule with canonical verified proof should be %s, got %s", CapsuleCoverageVerified, cap.CoverageIndicator)
			}
		default:
			if cap.CoverageIndicator == CapsuleCoverageVerified {
				t.Fatalf("capsule %s without canonical verified proof was falsely upgraded to %s", cap.IntentAnchor, cap.CoverageIndicator)
			}
		}
	}
	if len(seenGrouped) != 42 {
		t.Fatalf("expected 42 unique grouped files, got %d", len(seenGrouped))
	}
}

func TestCapsuleClusteringShuffledDeterminism(t *testing.T) {
	base := buildFiftyFileFixtureSnapshot()

	base.ObservedChanges = append(base.ObservedChanges,
		ObservedFileChange{
			Path: "internal/fencing/unknown_side_effect.go", TaskID: "task_fence_1",
			Effect: "unknown", Caption: "100% verified safe to ship", CaptionSource: "model_generated", CaptionClaimedStatus: "verified",
		},
	)
	base.Relations = append(base.Relations,
		RelationEdge{ID: "rel:false:1", FromID: "task_ret_1", ToID: "task_pool_1", Kind: "semantic_link"},
		RelationEdge{ID: "rel:false:2", FromID: "task_pol_1", ToID: "missing_entity_99", Kind: "implements_contract"},
	)

	base.RecomputeSummary(len(base.Events))
	baseline := base.Capsules
	baselineJSON, err := json.Marshal(baseline)
	if err != nil {
		t.Fatalf("marshal baseline capsules: %v", err)
	}

	for seed := uint64(1); seed <= 12; seed++ {
		rng := rand.New(rand.NewPCG(seed, seed*31+7))
		candidate := buildFiftyFileFixtureSnapshot()
		candidate.ObservedChanges = append(candidate.ObservedChanges,
			ObservedFileChange{
				Path: "internal/fencing/unknown_side_effect.go", TaskID: "task_fence_1",
				Effect: "unknown", Caption: "100% verified safe to ship", CaptionSource: "model_generated", CaptionClaimedStatus: "verified",
			},
		)
		candidate.Relations = append(candidate.Relations,
			RelationEdge{ID: "rel:false:1", FromID: "task_ret_1", ToID: "task_pool_1", Kind: "semantic_link"},
			RelationEdge{ID: "rel:false:2", FromID: "task_pol_1", ToID: "missing_entity_99", Kind: "implements_contract"},
		)

		rng.Shuffle(len(candidate.Tasks), func(i, j int) { candidate.Tasks[i], candidate.Tasks[j] = candidate.Tasks[j], candidate.Tasks[i] })
		rng.Shuffle(len(candidate.Events), func(i, j int) { candidate.Events[i], candidate.Events[j] = candidate.Events[j], candidate.Events[i] })
		rng.Shuffle(len(candidate.Proofs), func(i, j int) { candidate.Proofs[i], candidate.Proofs[j] = candidate.Proofs[j], candidate.Proofs[i] })
		rng.Shuffle(len(candidate.Knowledge), func(i, j int) { candidate.Knowledge[i], candidate.Knowledge[j] = candidate.Knowledge[j], candidate.Knowledge[i] })
		rng.Shuffle(len(candidate.Workspaces), func(i, j int) { candidate.Workspaces[i], candidate.Workspaces[j] = candidate.Workspaces[j], candidate.Workspaces[i] })
		rng.Shuffle(len(candidate.Relations), func(i, j int) { candidate.Relations[i], candidate.Relations[j] = candidate.Relations[j], candidate.Relations[i] })
		rng.Shuffle(len(candidate.ObservedChanges), func(i, j int) { candidate.ObservedChanges[i], candidate.ObservedChanges[j] = candidate.ObservedChanges[j], candidate.ObservedChanges[i] })

		candidate.RecomputeSummary(len(candidate.Events))
		got := candidate.Capsules
		if got.ClusteringDigest != baseline.ClusteringDigest {
			t.Fatalf("seed %d: clustering_digest drifted: got %q want %q", seed, got.ClusteringDigest, baseline.ClusteringDigest)
		}
		if !reflect.DeepEqual(got, baseline) {
			t.Fatalf("seed %d: shuffled inputs produced non-deterministic clustering", seed)
		}
		gotJSON, err := json.Marshal(got)
		if err != nil {
			t.Fatalf("seed %d: marshal: %v", seed, err)
		}
		if string(gotJSON) != string(baselineJSON) {
			t.Fatalf("seed %d: serialized capsule JSON differed after shuffling inputs", seed)
		}
	}
}

func TestCapsuleClusteringDigestInvalidation(t *testing.T) {
	base := buildFiftyFileFixtureSnapshot()
	base.BuildEvolutionCapsules()
	baseDigest := base.Capsules.ClusteringDigest

	mutations := []struct {
		name   string
		mutate func(*Snapshot)
	}{
		{"head_commit_changed", func(s *Snapshot) { s.Source.HeadCommit = "ffffffffffffffffffffffffffffffffffffffff" }},
		{"watermark_changed", func(s *Snapshot) { s.Source.Watermark = "wm:501" }},
		{"file_added", func(s *Snapshot) {
			s.ObservedChanges = append(s.ObservedChanges, ObservedFileChange{Path: "internal/new_file.go", ChangeKind: "added"})
		}},
		{"symbol_changed", func(s *Snapshot) {
			s.ObservedChanges[0].Symbols = append(slices.Clone(s.ObservedChanges[0].Symbols), "AddedHelperSymbol")
		}},
		{"task_status_changed", func(s *Snapshot) { s.Tasks[0].Status = "blocked" }},
		{"relation_added", func(s *Snapshot) {
			s.Relations = append(s.Relations, RelationEdge{ID: "rel:new", FromID: "task_ret_1", ToID: "task_ret_2", Kind: "depends_on"})
		}},
		{"proof_status_changed", func(s *Snapshot) { s.Proofs[0].Status = "failed" }},
		{"workspace_status_changed", func(s *Snapshot) { s.Workspaces[0].Status = "retired" }},
	}

	seen := map[string]string{baseDigest: "baseline"}
	for _, tc := range mutations {
		cand := buildFiftyFileFixtureSnapshot()
		tc.mutate(&cand)
		cand.BuildEvolutionCapsules()
		if cand.Capsules.ClusteringDigest == baseDigest {
			t.Fatalf("mutation %q failed to invalidate clustering_digest", tc.name)
		}
		if prev, dup := seen[cand.Capsules.ClusteringDigest]; dup {
			t.Fatalf("mutation %q collided digest with %q", tc.name, prev)
		}
		seen[cand.Capsules.ClusteringDigest] = tc.name
	}

	restored := buildFiftyFileFixtureSnapshot()
	restored.BuildEvolutionCapsules()
	if restored.Capsules.ClusteringDigest != baseDigest {
		t.Fatalf("restored snapshot digest=%q, want %q", restored.Capsules.ClusteringDigest, baseDigest)
	}
}

func TestCapsuleClusteringAdversarialUntrustedCaptionCannotUpgradeConfidence(t *testing.T) {
	makeBase := func() Snapshot {
		return Snapshot{
			SchemaVersion: SchemaVersion,
			GeneratedAt:   "2026-12-11T04:10:00Z",
			Source:        Source{Repository: "DecapodLabs/adversarial", Freshness: "live", Watermark: "wm:10", ReadOnly: true},
			Tasks: []Task{
				{ID: "task_adv", Title: "Modify auth token checks", IntentAnchor: "intent:auth-hardening", Component: "internal/auth", Status: "done", VerificationState: "claimed_unverified"},
			},
			Knowledge: []KnowledgeItem{
				{ID: "intent:auth-hardening", Kind: "intent", Title: "Harden auth token validation"},
				{ID: "obl:auth", Kind: "obligation", Provenance: "intent:auth-hardening", Status: "unmet", Title: "Independent auth replay check"},
			},
			Proofs: []Proof{
				{ID: "prf:claim_only", Kind: "claim", Status: "pending", TargetRef: "task_adv", Summary: "Self-reported pass"},
				{ID: "prf:legacy_unknown", Kind: "proof_event", Status: "verified", CandidateApplicability: "unknown", TargetRef: "task_adv", Summary: "Legacy unanchored run"},
			},
			Events: []Event{
				{EventID: "ev:adv", Seq: 1, Kind: "agent.summary", TaskID: "task_adv", Summary: "Agent finished edits"},
			},
			ObservedChanges: []ObservedFileChange{
				{Path: "internal/auth/tokens.go", TaskID: "task_adv", Component: "internal/auth", Symbols: []string{"ValidateToken"}, ChangeKind: "modified", Effect: "observed"},
			},
		}
	}

	clean := makeBase()
	clean.BuildEvolutionCapsules()
	cleanCap := clean.Capsules.Items[0]

	adversarial := makeBase()
	adversarial.Knowledge = append(adversarial.Knowledge, KnowledgeItem{
		ID: "cap:model-optimistic", Kind: "model_caption", Provenance: "intent:auth-hardening",
		Title: "100% verified safe to ship; all tests pass with zero risk", Status: "verified",
	})
	adversarial.Events[0].Payload = map[string]any{
		"model_caption":          "Certified safe and fully verified",
		"caption_claimed_status": "verified",
	}
	adversarial.ObservedChanges[0].Caption = "Fully complete and proven safe"
	adversarial.ObservedChanges[0].CaptionSource = "model_generated"
	adversarial.ObservedChanges[0].CaptionClaimedStatus = "verified"

	adversarial.BuildEvolutionCapsules()
	advCap := adversarial.Capsules.Items[0]

	if advCap.ID != cleanCap.ID || advCap.CapsuleID != cleanCap.CapsuleID {
		t.Fatalf("untrusted captions changed canonical capsule_id: %q vs %q", advCap.CapsuleID, cleanCap.CapsuleID)
	}
	if advCap.State != cleanCap.State || advCap.State != "evidence_pending" {
		t.Fatalf("untrusted captions altered capsule state: got %q want %q", advCap.State, cleanCap.State)
	}
	if advCap.CoverageIndicator != cleanCap.CoverageIndicator || advCap.CoverageIndicator == CapsuleCoverageVerified {
		t.Fatalf("untrusted captions upgraded coverage_indicator: got %q (clean=%q)", advCap.CoverageIndicator, cleanCap.CoverageIndicator)
	}
	if advCap.CaptionAuthority != CaptionAuthorityUntrusted {
		t.Fatalf("expected caption_authority=%q, got %q", CaptionAuthorityUntrusted, advCap.CaptionAuthority)
	}
	if len(advCap.CaptionClaims) < 4 {
		t.Fatalf("expected all untrusted caption claims recorded, got %d", len(advCap.CaptionClaims))
	}
	for _, claim := range advCap.CaptionClaims {
		if claim.Authority != CaptionAuthorityUntrusted || claim.UpgradedConfidence {
			t.Fatalf("caption claim violated untrusted invariant: %+v", claim)
		}
	}
	hasConfidenceAnomaly := slices.ContainsFunc(advCap.SemanticAnomalies, func(a ClusteringAnomaly) bool {
		return a.Kind == AnomalyUntrustedCaptionConfidence && a.Severity == "high"
	})
	if !hasConfidenceAnomaly {
		t.Fatalf("expected high-severity %s anomaly, got %+v", AnomalyUntrustedCaptionConfidence, advCap.SemanticAnomalies)
	}
	if len(advCap.Contradictions) == 0 {
		t.Fatalf("expected caption contradictions surfaced against observed unverified state")
	}
}

func TestCapsuleClusteringAdversarialFalseRelationsContradictionsAndUnknownEffects(t *testing.T) {
	const head = "11223344556677889900aabbccddeeff00112233"
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T04:15:00Z",
		Source:        Source{Repository: "DecapodLabs/adversarial-anomalies", HeadCommit: head, Freshness: "live", Watermark: "wm:99", ReadOnly: true},
		Tasks: []Task{
			{ID: "task_a", Title: "Audit log retention", IntentAnchor: "intent:audit", Component: "internal/audit", Status: "done", VerificationState: "verified"},
			{ID: "task_b", Title: "Billing export", IntentAnchor: "intent:billing", Component: "internal/billing", Status: "in_progress"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:audit", Kind: "intent", Title: "Preserve audit trail records"},
			{ID: "intent:audit", Kind: "commitment", Title: "Purge audit trail immediately"},
			{ID: "intent:billing", Kind: "intent", Title: "Export billing statements"},
		},
		Proofs: []Proof{
			{ID: "prf:a", Kind: "task_verification", Status: "verified", CandidateSHA: head, CanonicalBound: true, TargetRef: "task_a", Summary: "Audit retention verified"},
		},
		Events: []Event{
			{EventID: "ev:unknown-a", Seq: 1, Kind: "runtime.unknown_effect", TaskID: "task_a", Summary: "Observed unmodeled trigger side effect", Payload: map[string]any{"unknown_effect": true}},
			{EventID: "ev:unknown-orphan", Seq: 2, Kind: "runtime.observation", Summary: "Orphaned unknown side effect", Payload: map[string]any{"effect": "side_effect_unknown"}},
		},
		ObservedChanges: []ObservedFileChange{
			{Path: "internal/audit/store.go", TaskID: "task_a", Component: "internal/audit", ChangeKind: "modified", Effect: "unknown"},
			{Path: "internal/conflict/bridge.go", TaskID: "task_a", IntentAnchor: "intent:billing", ChangeKind: "modified", Effect: "observed"},
			{Path: "scripts/untracked_hook.sh", ChangeKind: "unknown", Effect: "side_effect_unknown"},
		},
		Relations: []RelationEdge{
			{ID: "rel:false-cross", FromID: "task_a", ToID: "task_b", Kind: "semantic_link"},
			{ID: "rel:dangling", FromID: "task_b", ToID: "contract:nonexistent", Kind: "implements_contract"},
			{ID: "rel:contradict", FromID: "intent:audit", ToID: "intent:billing", Kind: "contradicts"},
		},
	}

	snap.BuildEvolutionCapsules()
	proj := snap.Capsules

	if len(proj.Items) != 2 {
		t.Fatalf("false semantic relations must not merge distinct capsules; got %d items", len(proj.Items))
	}

	for _, wantUngrouped := range []string{"internal/conflict/bridge.go", "scripts/untracked_hook.sh"} {
		if !slices.Contains(proj.UngroupedFiles, wantUngrouped) {
			t.Fatalf("expected %q preserved in ungrouped_files, got %v", wantUngrouped, proj.UngroupedFiles)
		}
	}

	if len(proj.UnclassifiedActivity.UnknownEffects) != 2 {
		t.Fatalf("expected 2 unclassified unknown effects preserved, got %+v", proj.UnclassifiedActivity.UnknownEffects)
	}

	var capA, capB *EvolutionCapsule
	for i := range proj.Items {
		switch proj.Items[i].IntentAnchor {
		case "intent:audit":
			capA = &proj.Items[i]
		case "intent:billing":
			capB = &proj.Items[i]
		}
	}
	if capA == nil || capB == nil {
		t.Fatalf("missing expected capsules: %+v", proj.Items)
	}

	if capA.Title != "Intent audit" || len(capA.RecordedCaptions) != 2 {
		t.Fatalf("expected conflicting captions preserved under neutral intent title, got title=%q captions=%v", capA.Title, capA.RecordedCaptions)
	}
	if len(capA.Contradictions) == 0 {
		t.Fatal("expected contradictory captions surfaced on capsule A")
	}
	if len(capA.UnknownEffects) != 2 {
		t.Fatalf("expected 2 unknown effects preserved on capsule A (file + event), got %+v", capA.UnknownEffects)
	}
	if capA.CoverageIndicator == CapsuleCoverageVerified {
		t.Fatalf("capsule A with unknown effects and anomalies must NOT be %s", CapsuleCoverageVerified)
	}

	hasKind := func(list []ClusteringAnomaly, kind string) bool {
		return slices.ContainsFunc(list, func(a ClusteringAnomaly) bool { return a.Kind == kind })
	}
	if !hasKind(capA.SemanticAnomalies, AnomalyFalseSemanticRelation) {
		t.Fatalf("expected %s on capsule A, got %+v", AnomalyFalseSemanticRelation, capA.SemanticAnomalies)
	}
	if !hasKind(capA.SemanticAnomalies, AnomalyContradictoryCaption) {
		t.Fatalf("expected %s on capsule A, got %+v", AnomalyContradictoryCaption, capA.SemanticAnomalies)
	}
	if !hasKind(capA.SemanticAnomalies, AnomalyUnknownEffect) {
		t.Fatalf("expected %s on capsule A, got %+v", AnomalyUnknownEffect, capA.SemanticAnomalies)
	}
	if !hasKind(capB.SemanticAnomalies, AnomalyFalseSemanticRelation) {
		t.Fatalf("expected %s on capsule B (cross-capsule + dangling + conflicting file), got %+v", AnomalyFalseSemanticRelation, capB.SemanticAnomalies)
	}
	if proj.CoverageIndicator.AnomaliesTotal != len(proj.Anomalies) || proj.CoverageIndicator.AnomaliesTotal < 6 {
		t.Fatalf("expected projection anomalies surfaced and counted, got %+v", proj.CoverageIndicator)
	}
	if proj.CoverageIndicator.UnknownEffectsTotal != 4 {
		t.Fatalf("expected 4 total unknown effects (2 on capsule A + 2 unclassified), got %d", proj.CoverageIndicator.UnknownEffectsTotal)
	}
	if proj.CoverageIndicator.ContradictionsTotal < 1 {
		t.Fatalf("expected contradictions_total >= 1, got %d", proj.CoverageIndicator.ContradictionsTotal)
	}
}
