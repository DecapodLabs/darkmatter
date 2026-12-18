package snapshot

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestEvolutionMapGroupsMultiFileDevelopmentWhileKeepingRisksVisible(t *testing.T) {
	headSHA := strings.Repeat("b", 40)
	baseSHA := strings.Repeat("a", 40)
	staleSHA := strings.Repeat("c", 40)

	snap := Snapshot{
		GeneratedAt: "2026-12-11T06:00:00Z",
		Source: Source{
			Mode:       "fixture",
			Repository: "DecapodLabs/darkmatter",
			CheckoutID: "checkout-1",
			Branch:     "agent/feature-map",
			HeadSHA:    headSHA,
			HeadCommit: headSHA,
			Watermark:  "wm-42",
			Freshness:  "live",
			ReadOnly:   true,
			FixtureBaseline: &FixtureBaseline{
				Ref:    "origin/main",
				Commit: baseSHA,
			},
		},
		Tasks: []Task{
			{
				ID:                "task-api",
				Title:             "Expose read-only evolution map handler",
				Status:            "done",
				IntentAnchor:      "intent:evolution-maps",
				Component:         "internal/server",
				AssignedTo:        "agent-alpha",
				LeaseState:        "active",
				VerificationState: "verified",
			},
			{
				ID:                "task-ui",
				Title:             "Render spatial SVG evolution map",
				Status:            "in_progress",
				IntentAnchor:      "intent:evolution-maps",
				Component:         "web/darkmatter-ui.js",
				AssignedTo:        "agent-alpha",
				DependsOn:         []string{"task-api"},
				LeaseState:        "active",
				VerificationState: "unverified",
			},
			{
				ID:           "task-regression",
				Title:        "Fix zoom keyboard focus regression",
				Status:       "blocked",
				IntentAnchor: "intent:evolution-maps",
				Component:    "web/darkmatter-ui.js",
				Tags:         []string{"regression"},
				AssignedTo:   "agent-beta",
				LeaseState:   "stale",
			},
		},
		Events: []Event{
			{
				EventID: "ev-files-1",
				Seq:     10,
				TaskID:  "task-api",
				Kind:    "file_modified",
				Summary: "Updated server and snapshot map files",
				Payload: map[string]any{
					"files": []any{
						"internal/snapshot/evolution_map.go",
						"internal/server/evolution_map_handlers.go",
						".decapod/managed/specs/INTERFACES.md",
					},
				},
			},
			{
				EventID: "ev-reg-1",
				Seq:     11,
				TaskID:  "task-regression",
				Kind:    "test_regression",
				Summary: "Keyboard escape focus regression observed",
				Payload: map[string]any{
					"file": "web/darkmatter-ui.js",
				},
			},
		},
		Knowledge: []KnowledgeItem{
			{
				ID:         "intent:evolution-maps",
				Kind:       "intent",
				Title:      "Evolution Maps spatial understanding",
				Provenance: ".decapod/managed/specs/ARCHITECTURE.md",
				Status:     "active",
			},
			{
				ID:         "obl-a11y",
				Kind:       "obligation",
				Title:      "Accessible text equivalent required",
				Provenance: "intent:evolution-maps",
				Status:     "open",
			},
			{
				ID:         "obl-unlinked",
				Kind:       "obligation",
				Title:      "Unlinked security audit obligation",
				Provenance: "intent:other-security",
				Status:     "unmet",
			},
		},
		Proofs: []Proof{
			{
				ID:            "proof-current",
				Kind:          "task_verification",
				TargetRef:     "task-api",
				Status:        "verified",
				CandidateSHA:  headSHA,
				BaseSHA:       baseSHA,
				ReceiptID:     "rcpt-001",
				Applicability: "current_verified",
				Summary:       "API verification passed",
			},
			{
				ID:            "proof-stale",
				Kind:          "proof_event",
				TargetRef:     "task-ui",
				Status:        "stale",
				CandidateSHA:  staleSHA,
				Applicability: "historical_stale_head",
				Summary:       "Previous UI proof on older commit",
			},
			{
				ID:            "proof-failed",
				Kind:          "proof_event",
				TargetRef:     "task-regression",
				Status:        "failed",
				CandidateSHA:  headSHA,
				Applicability: "failed",
				Summary:       "Keyboard navigation regression test failed",
			},
		},
		Workspaces: []Workspace{
			{ID: "ws-1", TaskID: "task-ui", Branch: "agent/feature-map", Owner: "agent-alpha", Status: "active"},
		},
		Agents: []Agent{
			{AgentID: "agent-alpha", Status: "active", CurrentTaskID: "task-ui"},
			{AgentID: "agent-beta", Status: "stale", CurrentTaskID: "task-regression"},
		},
	}

	snap.RecomputeSummary(20)
	m := snap.EvolutionMap
	if m == nil {
		t.Fatal("expected snapshot.EvolutionMap to be populated")
	}
	if err := ValidateEvolutionMap(m); err != nil {
		t.Fatalf("evolution map violated zero-unsupported-inference invariant: %v", err)
	}
	if m.SchemaVersion != EvolutionMapSchema || !m.ReadOnly {
		t.Fatalf("unexpected header: schema=%q read_only=%v", m.SchemaVersion, m.ReadOnly)
	}
	if m.Baseline.Availability != "pinned" || !m.Baseline.BaselineDrift || m.Baseline.Commit != baseSHA || m.Baseline.LiveHead != headSHA {
		t.Fatalf("expected pinned baseline drift, got %+v", m.Baseline)
	}

	if len(m.Capsules) != 1 {
		t.Fatalf("expected 1 grouped capsule for multi-file development, got %d", len(m.Capsules))
	}
	cap := m.Capsules[0]
	if len(cap.TaskIDs) != 3 {
		t.Fatalf("expected 3 tasks grouped in capsule, got %v", cap.TaskIDs)
	}
	if len(cap.Files) < 4 {
		t.Fatalf("expected multi-file list (>=4 files) grouped in capsule, got %v", cap.Files)
	}
	if !slices.Contains(cap.Files, "internal/snapshot/evolution_map.go") || !slices.Contains(cap.Files, "web/darkmatter-ui.js") {
		t.Fatalf("missing expected source files in capsule: %v", cap.Files)
	}

	if cap.RegressionCount < 3 {
		t.Fatalf("expected blocked task + regression task + regression event + failed proof visible, got %d (%+v)", cap.RegressionCount, cap.Regressions)
	}
	if cap.OpenObligationCount != 1 {
		t.Fatalf("expected 1 capsule open obligation visible, got %d", cap.OpenObligationCount)
	}
	if cap.StaleEvidenceCount < 2 {
		t.Fatalf("expected stale proof + stale lease visible, got %d (%+v)", cap.StaleEvidenceCount, cap.StaleEvidence)
	}

	if !slices.ContainsFunc(m.VisibleRisks, func(r EvolutionMapRisk) bool { return r.ID == "risk:open_obligation:obl-unlinked" }) {
		t.Fatalf("unlinked open obligation was hidden: %+v", m.VisibleRisks)
	}

	for _, rk := range ValidEvolutionMapRelationKinds {
		if m.Summary.EdgesByRelationKind[rk] == 0 {
			t.Fatalf("expected at least one grounded edge for relation_kind=%q, got summary=%+v", rk, m.Summary.EdgesByRelationKind)
		}
	}

	if m.TextEquivalent.Summary == "" || len(m.TextEquivalent.CapsuleSummaries) != 1 || len(m.TextEquivalent.RiskLines) == 0 || len(m.TextEquivalent.EdgeLines) == 0 {
		t.Fatalf("incomplete text equivalent: %+v", m.TextEquivalent)
	}

	first := cloneEvolutionMap(m)
	slices.Reverse(snap.Tasks)
	slices.Reverse(snap.Events)
	slices.Reverse(snap.Knowledge)
	slices.Reverse(snap.Proofs)
	slices.Reverse(snap.Agents)
	snap.BuildEvolutionCapsules()
	snap.BuildEvolutionMap()
	if !reflect.DeepEqual(snap.EvolutionMap, first) {
		t.Fatal("reordering snapshot records changed evolution map output or layout coordinates")
	}
}

func TestEvolutionMapZeroUnsupportedArchitectureInference(t *testing.T) {

	unbacked := EvolutionMapEdge{
		ID:             "edge:speculative",
		FromID:         "arch:component:a",
		ToID:           "arch:component:b",
		RelationKind:   RelationDependency,
		Label:          "guessed_dependency",
		ProvenanceKind: ProvenanceDirectSource,
		SourceAnchors:  nil,
	}
	if _, rej, keep := EvaluateCandidateEdge(unbacked, false); keep || rej == nil || rej.Disposition != "rejected" {
		t.Fatalf("expected unbacked edge to be rejected, got keep=%v rej=%+v", keep, rej)
	}

	speculative := EvolutionMapEdge{
		ID:             "edge:inferred",
		FromID:         "arch:component:a",
		ToID:           "arch:component:b",
		RelationKind:   RelationArchitecture,
		Label:          "inferred_coupling",
		ProvenanceKind: "heuristic_guess",
		SourceAnchors:  []string{"heuristic:name_similarity"},
	}
	evalEdge, rej, keep := EvaluateCandidateEdge(speculative, true)
	if !keep || rej == nil || rej.Disposition != "downgraded_unverified_claim" {
		t.Fatalf("expected speculative edge downgrade, got keep=%v rej=%+v", keep, rej)
	}
	if evalEdge.AssertedAsFact || evalEdge.ProvenanceKind != ProvenanceUnverifiedClaim || evalEdge.Uncertainty.Status != UncertaintyUnverifiedClaim {
		t.Fatalf("downgraded edge was not properly marked unverified_claim: %+v", evalEdge)
	}

	badMap := &EvolutionMapProjection{
		SchemaVersion: EvolutionMapSchema,
		ReadOnly:      true,
		Edges: []EvolutionMapEdge{
			{
				ID:             "forged",
				FromID:         "a",
				ToID:           "b",
				RelationKind:   RelationDependency,
				AssertedAsFact: true,
				ProvenanceKind: ProvenanceDirectSource,
				SourceAnchors:  []string{},
				Uncertainty:    EvolutionMapUncertainty{Status: UncertaintyGrounded},
			},
		},
	}
	if err := ValidateEvolutionMap(badMap); err == nil {
		t.Fatal("ValidateEvolutionMap must fail when an asserted fact edge lacks source_anchors")
	}
}

func TestFilterEvolutionMapDisclosesHiddenCountsAndPreservesRisks(t *testing.T) {
	snap := Snapshot{
		GeneratedAt: "2026-12-11T06:00:00Z",
		Source:      Source{Repository: "DecapodLabs/darkmatter", HeadSHA: "1234", Watermark: "1", Freshness: "live"},
		Tasks: []Task{
			{ID: "t1", Title: "Alpha task", IntentAnchor: "intent:alpha", Component: "internal/alpha", Status: "done", AssignedTo: "ag1"},
			{ID: "t2", Title: "Beta task", IntentAnchor: "intent:beta", Component: "internal/beta", Status: "blocked", AssignedTo: "ag2"},
		},
		Proofs: []Proof{
			{ID: "p1", Kind: "task_verification", TargetRef: "t1", Status: "verified", CandidateSHA: "1234"},
		},
	}
	snap.RecomputeSummary(2)
	full := snap.EvolutionMap
	if len(full.Capsules) != 2 {
		t.Fatalf("expected 2 capsules, got %d", len(full.Capsules))
	}

	targetCap := full.Capsules[0].ID
	filtered, capOK, focusOK := FilterEvolutionMap(full, EvolutionMapFilter{
		CapsuleID:     targetCap,
		RelationKinds: []string{RelationArchitecture},
	})
	if !capOK || !focusOK || filtered == nil {
		t.Fatalf("expected valid filter result, got capOK=%v focusOK=%v", capOK, focusOK)
	}
	if len(filtered.Capsules) != 1 || filtered.Capsules[0].ID != targetCap {
		t.Fatalf("expected single filtered capsule %s, got %+v", targetCap, filtered.Capsules)
	}
	if !filtered.Layout.Truncated || filtered.Layout.HiddenNodeCount == 0 {
		t.Fatalf("expected explicit hidden node disclosure, got %+v", filtered.Layout)
	}

	if _, ok, _ := FilterEvolutionMap(full, EvolutionMapFilter{CapsuleID: "capsule:does-not-exist"}); ok {
		t.Fatal("expected unknown capsule to return capsuleFound=false")
	}
	if _, _, ok := FilterEvolutionMap(full, EvolutionMapFilter{FocusID: "node:does-not-exist"}); ok {
		t.Fatal("expected unknown focus to return focusFound=false")
	}
}
