package snapshot

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func assertNoConfidentVerbs(t *testing.T, cap *CapsuleCaption) {
	t.Helper()
	if cap == nil {
		t.Fatal("expected non-nil caption")
	}
	if cap.Certainty.ConfidentVerbsAdmitted {
		t.Fatalf("expected confident_verbs_admitted=false for tier=%s", cap.Certainty.Tier)
	}
	fields := map[string]string{
		"short_text":        cap.ShortText,
		"long_text":         cap.LongText,
		"what_is_different": cap.Dimensions.WhatIsDifferent,
		"why":               cap.Dimensions.Why,
		"impact":            cap.Dimensions.Impact,
		"current_certainty": cap.Dimensions.CurrentCertainty,
		"remaining_work":    cap.Dimensions.RemainingWork,
	}
	for name, val := range fields {
		if word, bad := ContainsDisallowedConfidentVerb(val); bad {
			t.Errorf("tier=%s emitted disallowed confident verb %q in %s: %q", cap.Certainty.Tier, word, name, val)
		}
		if strings.ContainsRune(val, '\u2014') {
			t.Errorf("field %s contains forbidden U+2014 em-dash: %q", name, val)
		}
	}
}

func assertAllFiveDimensions(t *testing.T, cap *CapsuleCaption) {
	t.Helper()
	if cap == nil {
		t.Fatal("expected non-nil caption")
	}
	if cap.SchemaVersion != CapsuleCaptionSchema {
		t.Fatalf("unexpected schema_version %q, want %q", cap.SchemaVersion, CapsuleCaptionSchema)
	}
	if strings.TrimSpace(cap.ShortText) == "" || strings.Contains(cap.ShortText, "\n") {
		t.Fatalf("short_text must be non-empty single-line text, got %q", cap.ShortText)
	}
	if strings.TrimSpace(cap.LongText) == "" || !strings.Contains(cap.LongText, "\n") {
		t.Fatalf("long_text must be multi-line structured text, got %q", cap.LongText)
	}
	for name, val := range map[string]string{
		"what_is_different": cap.Dimensions.WhatIsDifferent,
		"why":               cap.Dimensions.Why,
		"impact":            cap.Dimensions.Impact,
		"current_certainty": cap.Dimensions.CurrentCertainty,
		"remaining_work":    cap.Dimensions.RemainingWork,
	} {
		if strings.TrimSpace(val) == "" {
			t.Errorf("dimension %s is empty", name)
		}
		if strings.ContainsRune(val, '\u2014') {
			t.Errorf("dimension %s contains forbidden U+2014 em-dash", name)
		}
	}
	for _, prefix := range []string{"What is different:", "Why:", "Impact:", "Current certainty:", "Remaining work:"} {
		if !strings.Contains(cap.LongText, prefix) {
			t.Errorf("long_text missing %q:\n%s", prefix, cap.LongText)
		}
	}
}

func TestCapsuleCaptionAllSixEpistemicTiers(t *testing.T) {
	const headSHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	cases := []struct {
		name              string
		snap              Snapshot
		wantTier          EpistemicTier
		wantConfident     bool
		wantContradiction bool
		wantUnclassified  string
	}{
		{
			name: "planned open task with no events or proofs",
			snap: Snapshot{
				GeneratedAt: "2026-12-11T00:00:00Z",
				Source:      Source{Repository: "DecapodLabs/test", HeadCommit: headSHA, HeadSHA: headSHA[:12], Freshness: "live", Watermark: "1"},
				Tasks:       []Task{{ID: "task-plan", Title: "Draft schema migration", IntentAnchor: "intent:schema", Component: "internal/db", Status: "open"}},
				Knowledge:   []KnowledgeItem{{ID: "intent:schema", Kind: "intent", Title: "Add additive migration"}, {ID: "obl-1", Kind: "obligation", Provenance: "intent:schema", Status: "open"}},
			},
			wantTier:      TierPlanned,
			wantConfident: false,
		},
		{
			name: "claimed done task with adversarial confident title and no kernel proof",
			snap: Snapshot{
				GeneratedAt: "2026-12-11T00:00:00Z",
				Source:      Source{Repository: "DecapodLabs/test", HeadCommit: headSHA, HeadSHA: headSHA[:12], Freshness: "live", Watermark: "2"},
				Tasks:       []Task{{ID: "task-claim", Title: "Fixed auth bug and verified everything complete", IntentAnchor: "intent:auth", Component: "internal/auth", Status: "done", VerificationState: "claimed_unverified"}},
				Events:      []Event{{EventID: "ev-1", Seq: 1, Kind: "task.completed", TaskID: "task-claim", Summary: "Agent marked fixed"}},
				Knowledge:   []KnowledgeItem{{ID: "intent:auth", Kind: "intent", Title: "Fixed auth completely"}},
				Proofs:      []Proof{{ID: "claim-1", Kind: "claim", TargetRef: "task-claim", Status: "pending", CandidateSHA: headSHA}},
			},
			wantTier:      TierClaimed,
			wantConfident: false,
		},
		{
			name: "observed in-progress work with active workspace and events",
			snap: Snapshot{
				GeneratedAt: "2026-12-11T00:00:00Z",
				Source:      Source{Repository: "DecapodLabs/test", HeadCommit: headSHA, HeadSHA: headSHA[:12], Freshness: "live", Watermark: "3"},
				Tasks:       []Task{{ID: "task-obs", Title: "Implement rate limiter", IntentAnchor: "intent:ratelimit", Component: "internal/net", Status: "in_progress", Blocks: []string{"task-downstream"}}},
				Events:      []Event{{EventID: "ev-obs", Seq: 2, Kind: "proof.verified", TaskID: "task-obs", Summary: "Local run"}},
				Workspaces:  []Workspace{{ID: "ws-1", TaskID: "task-obs", Branch: "agent/net/rl", Status: "active"}},
			},
			wantTier:      TierObserved,
			wantConfident: false,
		},
		{
			name: "kernel_proven live observation with exact current-candidate proof and zero open obligations",
			snap: Snapshot{
				GeneratedAt: "2026-12-11T00:00:00Z",
				Source:      Source{Repository: "DecapodLabs/test", HeadCommit: headSHA, HeadSHA: headSHA[:12], Freshness: "live", Watermark: "4"},
				Tasks:       []Task{{ID: "task-ok", Title: "Harden header check", IntentAnchor: "intent:headers", Component: "internal/server", Status: "done", VerificationState: "verified"}},
				Events:      []Event{{EventID: "ev-ok", Seq: 3, Kind: "proof.verified", TaskID: "task-ok", Summary: "go test passed"}},
				Knowledge:   []KnowledgeItem{{ID: "intent:headers", Kind: "intent", Title: "Enforce security headers"}, {ID: "obl-ok", Kind: "obligation", Provenance: "intent:headers", Status: "met"}},
				Proofs:      []Proof{{ID: "prf-ok", Kind: "task_verification", TargetRef: "task-ok", Status: "verified", CandidateSHA: headSHA, Summary: "go test -race passed"}},
			},
			wantTier:      TierKernelProven,
			wantConfident: true,
		},
		{
			name: "contradicted due to conflicting pass and fail proofs",
			snap: Snapshot{
				GeneratedAt: "2026-12-11T00:00:00Z",
				Source:      Source{Repository: "DecapodLabs/test", HeadCommit: headSHA, HeadSHA: headSHA[:12], Freshness: "live", Watermark: "5"},
				Tasks:       []Task{{ID: "task-bad", Title: "Update parser", IntentAnchor: "intent:parser", Status: "done"}},
				Proofs: []Proof{
					{ID: "prf-pass", Kind: "task_verification", TargetRef: "task-bad", Status: "verified", CandidateSHA: headSHA},
					{ID: "prf-fail", Kind: "proof_event", TargetRef: "task-bad", Status: "failed", CandidateSHA: headSHA},
				},
			},
			wantTier:          TierContradicted,
			wantConfident:     false,
			wantContradiction: true,
			wantUnclassified:  "unclassified_component_scope",
		},
		{
			name: "unobserved when source is disconnected",
			snap: Snapshot{
				GeneratedAt: "2026-12-11T00:00:00Z",
				Source:      Source{Repository: "DecapodLabs/test", HeadCommit: "", Freshness: "disconnected", Watermark: ""},
				Tasks:       []Task{{ID: "task-disc", Title: "Pending work", Status: "open"}},
			},
			wantTier:         TierUnobserved,
			wantConfident:    false,
			wantUnclassified: "unclassified_intent_provenance",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.snap
			s.BuildEvolutionCapsules()
			if s.Capsules == nil || len(s.Capsules.Items) == 0 {
				t.Fatalf("expected at least one capsule")
			}
			cap := s.Capsules.Items[0].Caption
			assertAllFiveDimensions(t, cap)
			if cap.Certainty.Tier != tc.wantTier {
				t.Fatalf("got tier=%s, want %s (certainty=%+v)", cap.Certainty.Tier, tc.wantTier, cap.Certainty)
			}
			if cap.Certainty.ConfidentVerbsAdmitted != tc.wantConfident {
				t.Fatalf("got confident_verbs_admitted=%v, want %v", cap.Certainty.ConfidentVerbsAdmitted, tc.wantConfident)
			}
			if !tc.wantConfident {
				assertNoConfidentVerbs(t, cap)
				if strings.Contains(strings.ToLower(cap.Dimensions.RemainingWork), "zero remaining") {
					t.Errorf("non-kernel_proven tier %s claimed zero remaining work: %q", cap.Certainty.Tier, cap.Dimensions.RemainingWork)
				}
			} else {
				if !strings.Contains(strings.ToLower(cap.Dimensions.RemainingWork), "zero remaining") {
					t.Errorf("kernel_proven tier should report explicit zero remaining work, got %q", cap.Dimensions.RemainingWork)
				}
				if !cap.Certainty.CandidateMatched {
					t.Errorf("kernel_proven tier must have candidate_matched=true")
				}
			}
			if tc.wantContradiction && len(cap.Contradictions) == 0 {
				t.Errorf("expected contradictions to be populated")
			}
			if tc.wantUnclassified != "" {
				found := false
				for _, u := range cap.UnclassifiedOutcomes {
					if u.Label == tc.wantUnclassified {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected unclassified outcome %q, got %+v", tc.wantUnclassified, cap.UnclassifiedOutcomes)
				}
			}
			if len(cap.EvidenceLocators) == 0 {
				t.Errorf("expected non-empty evidence_locators")
			}
		})
	}
}

func TestStaleAndMismatchedEvidenceDowngradesConfidentPhrasing(t *testing.T) {
	const currentHead = "1111111111111111111111111111111111111111"
	const olderHead = "2222222222222222222222222222222222222222"

	base := func() Snapshot {
		return Snapshot{
			GeneratedAt: "2026-12-11T00:00:00Z",
			Source:      Source{Repository: "DecapodLabs/test", HeadCommit: currentHead, HeadSHA: currentHead[:12], Freshness: "live", Watermark: "10"},
			Tasks:       []Task{{ID: "t1", Title: "Ship parser", IntentAnchor: "intent:parse", Component: "internal/parse", Status: "done", VerificationState: "verified"}},
			Proofs:      []Proof{{ID: "p1", Kind: "task_verification", TargetRef: "t1", Status: "verified", CandidateSHA: currentHead}},
		}
	}

	live := base()
	live.BuildEvolutionCapsules()
	if live.Capsules.Items[0].Caption.Certainty.Tier != TierKernelProven {
		t.Fatalf("control failed: got %s, want kernel_proven", live.Capsules.Items[0].Caption.Certainty.Tier)
	}

	downgrades := []struct {
		name   string
		mutate func(*Snapshot)
	}{
		{
			name:   "mismatched candidate SHA",
			mutate: func(s *Snapshot) { s.Proofs[0].CandidateSHA = olderHead },
		},
		{
			name:   "unknown candidate applicability",
			mutate: func(s *Snapshot) { s.Proofs[0].CandidateApplicability = "unknown" },
		},
		{
			name:   "stale observation freshness",
			mutate: func(s *Snapshot) { s.Source.Freshness = "stale" },
		},
		{
			name:   "replayed historical capture",
			mutate: func(s *Snapshot) { s.Source.Replayed = true; s.Source.CapturedFreshness = "live" },
		},
		{
			name:   "fixture freshness",
			mutate: func(s *Snapshot) { s.Source.Freshness = "fixture" },
		},
		{
			name:   "stale proof status",
			mutate: func(s *Snapshot) { s.Proofs[0].Status = "stale" },
		},
		{
			name:   "approval only cannot prove execution",
			mutate: func(s *Snapshot) { s.Proofs[0].Kind = "approval" },
		},
		{
			name: "open obligation blocks kernel_proven",
			mutate: func(s *Snapshot) {
				s.Knowledge = append(s.Knowledge, KnowledgeItem{ID: "obl-open", Kind: "obligation", Provenance: "intent:parse", Status: "open"})
			},
		},
	}

	for _, tc := range downgrades {
		t.Run(tc.name, func(t *testing.T) {
			s := base()
			tc.mutate(&s)
			s.BuildEvolutionCapsules()
			cap := s.Capsules.Items[0].Caption
			if cap.Certainty.Tier == TierKernelProven {
				t.Fatalf("expected downgrade from kernel_proven for %s, got kernel_proven", tc.name)
			}
			assertAllFiveDimensions(t, cap)
			assertNoConfidentVerbs(t, cap)
			if len(cap.Certainty.DowngradeReasons) == 0 {
				t.Errorf("expected explicit downgrade_reasons for %s", tc.name)
			}
		})
	}
}

func TestUnclassifiedCaptionAndEvidenceLocatorsAndDeterminism(t *testing.T) {
	const headSHA = "abcdef1234567890abcdef1234567890abcdef12"
	s := Snapshot{
		GeneratedAt: "2026-12-11T01:00:00Z",
		Source:      Source{Repository: "DecapodLabs/test", HeadCommit: headSHA, HeadSHA: headSHA[:12], Freshness: "live", Watermark: "20"},
		Tasks: []Task{
			{ID: "t-a", Title: "Task A", IntentAnchor: "intent:x", Component: "internal/a", Status: "done"},
			{ID: "t-b", Title: "Task B", IntentAnchor: "intent:x", Component: "internal/b", Status: "blocked", Blocks: []string{"t-c"}},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:x", Kind: "intent", Title: "Caption Alpha"},
			{ID: "intent:x", Kind: "commitment", Title: "Caption Beta"},
			{ID: "obl-x", Kind: "obligation", Provenance: "intent:x", Title: "Obligation X", Status: "open"},
			{ID: "dec-x", Kind: "decision", Title: "Decision X", Status: "accepted"},
			{ID: "rz-x", Kind: "risk_zone", Title: "Risk Zone X", Status: "enforced"},
		},
		Relations: []RelationEdge{
			{ID: "r1", FromID: "obl-x", ToID: "dec-x", Kind: "governed_by"},
			{ID: "r2", FromID: "t-a", ToID: "rz-x", Kind: "touches"},
		},
		Events: []Event{
			{EventID: "ev-bound", Seq: 1, Kind: "task.updated", TaskID: "t-a", Summary: "Bound event"},
			{EventID: "ev-orphan", Seq: 2, Kind: "observation", Summary: "Orphaned event"},
		},
		Proofs: []Proof{
			{ID: "prf-orphan", Kind: "proof_event", TargetRef: "unknown-target", Status: "failed", Summary: "Orphan failed proof"},
		},
	}

	s.BuildEvolutionCapsules()
	first := s.Capsules
	if first.UnclassifiedCaption == nil {
		t.Fatal("expected non-nil UnclassifiedCaption when unclassified events/proofs exist")
	}
	assertAllFiveDimensions(t, first.UnclassifiedCaption)
	assertNoConfidentVerbs(t, first.UnclassifiedCaption)
	if first.UnclassifiedCaption.Certainty.Tier != TierContradicted {
		t.Fatalf("failed unclassified proof should yield contradicted tier, got %s", first.UnclassifiedCaption.Certainty.Tier)
	}

	cap := first.Items[0].Caption
	if cap.Certainty.Tier != TierContradicted {
		t.Fatalf("competing captions should yield contradicted tier, got %s", cap.Certainty.Tier)
	}
	assertNoConfidentVerbs(t, cap)

	locatorKinds := map[string]bool{}
	for _, loc := range cap.EvidenceLocators {
		locatorKinds[loc.Kind] = true
	}
	for _, reqKind := range []string{"task", "obligation", "decision", "risk_zone", "component", "event", "intent"} {
		if !locatorKinds[reqKind] {
			t.Errorf("missing expected evidence locator kind %q in %+v", reqKind, cap.EvidenceLocators)
		}
	}

	slices.Reverse(s.Tasks)
	slices.Reverse(s.Knowledge)
	slices.Reverse(s.Relations)
	slices.Reverse(s.Events)
	slices.Reverse(s.Proofs)
	s.BuildEvolutionCapsules()
	if !reflect.DeepEqual(s.Capsules, first) {
		t.Fatal("reordering snapshot records changed generated captions")
	}
}

func TestFixtureSnapshotCaptionsWithholdConfidentVerbs(t *testing.T) {
	fix := FixtureSnapshot()
	if fix.Capsules == nil || len(fix.Capsules.Items) == 0 {
		t.Fatal("expected fixture capsules")
	}
	for _, item := range fix.Capsules.Items {
		assertAllFiveDimensions(t, item.Caption)

		if item.Caption.Certainty.Tier == TierKernelProven {
			t.Errorf("fixture capsule %s must not claim kernel_proven", item.ID)
		}
		assertNoConfidentVerbs(t, item.Caption)
	}
}
