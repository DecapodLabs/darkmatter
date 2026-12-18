package scene

import (
	"slices"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestSceneBuildEvolutionMapEnforcesZeroUnsupportedInference(t *testing.T) {
	sc := FixtureScene()
	if sc.EvolutionMap == nil {
		t.Fatal("FixtureScene must attach EvolutionMap")
	}
	if err := snapshot.ValidateEvolutionMap(sc.EvolutionMap); err != nil {
		t.Fatalf("FixtureScene EvolutionMap failed validation: %v", err)
	}
	if len(sc.EvolutionMap.Capsules) == 0 || len(sc.EvolutionMap.Nodes) == 0 {
		t.Fatalf("expected populated fixture evolution map, got capsules=%d nodes=%d",
			len(sc.EvolutionMap.Capsules), len(sc.EvolutionMap.Nodes))
	}

	if len(sc.EvolutionMap.VisibleRisks) == 0 {
		t.Fatal("expected fixture findings/stale items to remain surfaced in VisibleRisks")
	}

	rev := strings.Repeat("d", 40)
	mf := &manifold.ManifoldResponse{
		Repository:    sc.Source.RepositoryName,
		DefaultBranch: "main",
		SelectedRev:   rev,
		Components: []manifold.ComponentNode{
			{
				ID:            "internal/server",
				Label:         "server",
				Layer:         "interface",
				Language:      "go",
				FileCount:     4,
				PresentAtRev:  true,
				StatusAtRev:   "epicenter",
				TopFiles:      []string{"internal/server/server.go", "internal/server/evolution_map_handlers.go"},
				SpecCitations: []string{".decapod/managed/specs/INTERFACES.md"},
			},
			{
				ID:           "internal/snapshot",
				Label:        "snapshot",
				Layer:        "domain",
				Language:     "go",
				FileCount:    3,
				PresentAtRev: true,
				StatusAtRev:  "observed_git_tree",
				TopFiles:     []string{"internal/snapshot/evolution_map.go"},
			},
		},
		Edges: []manifold.RelationshipEdge{
			{From: "internal/server", To: "internal/snapshot", Kind: "import", Recorded: true, EvidenceCount: 3},
			{From: "internal/snapshot", To: "internal/server", Kind: "cochange", Recorded: false, EvidenceCount: 0},
		},
	}

	EnrichWithManifold(&sc, mf)
	em := sc.EvolutionMap
	if err := snapshot.ValidateEvolutionMap(em); err != nil {
		t.Fatalf("enriched Scene EvolutionMap failed validation: %v", err)
	}

	var foundDirect, foundUnverified bool
	for _, e := range em.Edges {
		if strings.Contains(e.FromID, "internal/server") && strings.Contains(e.ToID, "internal/snapshot") {
			if !e.AssertedAsFact || e.ProvenanceKind != snapshot.ProvenanceDirectSource || len(e.SourceAnchors) == 0 {
				t.Fatalf("expected recorded manifold edge as direct_source asserted fact, got %+v", e)
			}
			foundDirect = true
		}
		if strings.Contains(e.FromID, "internal/snapshot") && strings.Contains(e.ToID, "internal/server") {
			if e.AssertedAsFact || e.ProvenanceKind != snapshot.ProvenanceUnverifiedClaim || e.Uncertainty.Status != snapshot.UncertaintyUnverifiedClaim {
				t.Fatalf("unrecorded/inferred manifold edge MUST be downgraded to unverified_claim, got %+v", e)
			}
			foundUnverified = true
		}
	}
	if !foundDirect || !foundUnverified {
		t.Fatalf("expected both direct_source (%v) and downgraded unverified_claim (%v) edges", foundDirect, foundUnverified)
	}
	if len(em.RejectedRelations) == 0 {
		t.Fatal("expected downgraded inferred edge to be logged in RejectedRelations")
	}
}

func TestEnrichSnapshotEvolutionMapWithManifoldPreservesScopeAndProvenance(t *testing.T) {
	rev := strings.Repeat("e", 40)
	snap := snapshot.Snapshot{
		GeneratedAt: "2026-12-11T06:30:00Z",
		Source: snapshot.Source{
			Repository: "DecapodLabs/darkmatter",
			HeadSHA:    rev,
			Watermark:  "wm-7",
			Freshness:  "live",
		},
		Tasks: []snapshot.Task{
			{ID: "t-map", Title: "Add Evolution Map", IntentAnchor: "intent:map", Component: "internal/snapshot", Status: "in_progress"},
		},
	}
	snap.RecomputeSummary(1)

	mf := &manifold.ManifoldResponse{
		Repository:  "DecapodLabs/darkmatter",
		SelectedRev: rev,
		Components: []manifold.ComponentNode{
			{ID: "internal/snapshot", Label: "snapshot", Layer: "domain", Language: "go", FileCount: 4, PresentAtRev: true, TopFiles: []string{"internal/snapshot/evolution_map.go"}},
			{ID: "internal/server", Label: "server", Layer: "interface", Language: "go", FileCount: 5, PresentAtRev: true, TopFiles: []string{"internal/server/server.go"}},
		},
		Edges: []manifold.RelationshipEdge{
			{From: "internal/server", To: "internal/snapshot", Kind: "import", Recorded: true, EvidenceCount: 2},
			{From: "internal/snapshot", To: "internal/server", Kind: "speculative", Recorded: false, EvidenceCount: 0},
		},
	}

	EnrichSnapshotEvolutionMapWithManifold(snap.EvolutionMap, mf)
	if err := snapshot.ValidateEvolutionMap(snap.EvolutionMap); err != nil {
		t.Fatalf("enriched snapshot EvolutionMap failed validation: %v", err)
	}
	if !slices.Contains(snap.EvolutionMap.Capsules[0].Files, "internal/snapshot/evolution_map.go") {
		t.Fatalf("expected matched manifold TopFiles in capsule files, got %v", snap.EvolutionMap.Capsules[0].Files)
	}
	if snap.EvolutionMap.Summary.UnverifiedClaimEdges < 1 || snap.EvolutionMap.Summary.AssertedFactEdges < 1 {
		t.Fatalf("expected both asserted facts and unverified claims counted, got %+v", snap.EvolutionMap.Summary)
	}
}
