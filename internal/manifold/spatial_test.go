package manifold

import (
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestRustSingleCrateComponentSplittingAndQuotedPaths(t *testing.T) {
	cases := map[string]string{
		"src/runtime.rs":              "src/runtime",
		"src/provider.rs":             "src/provider",
		"src/kernel_adapter.rs":       "src/kernel_adapter",
		"src/lib.rs":                  "src/core",
		"src/main.rs":                 "src/core",
		"\"tests/fixtures/weird.rs\"": "tests/fixtures",
	}
	for in, want := range cases {
		if got := ComponentIDForPath(in); got != want {
			t.Fatalf("ComponentIDForPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestClassifyNodeKindAndTarjanCycles(t *testing.T) {
	if got := ClassifyNodeKind("internal/sqliteadapter", "data", nil); got != "storage" {
		t.Fatalf("expected storage node kind, got %q", got)
	}
	if got := ClassifyNodeKind(".decapod/managed/specs", "governance", nil); got != "governance" {
		t.Fatalf("expected governance node kind, got %q", got)
	}
	if got := ClassifyNodeKind("tests/acceptance", "verification", nil); got != "verification" {
		t.Fatalf("expected verification node kind, got %q", got)
	}
	if got := ClassifyNodeKind("src/host_contract", "interface", nil); got != "contract" {
		t.Fatalf("expected contract node kind, got %q", got)
	}

	nodes := []string{"a", "b", "c", "d"}
	adj := map[string][]string{
		"a": {"b"},
		"b": {"a"},
		"c": {"d"},
	}
	cycles := detectCycles(nodes, adj)
	if len(cycles) != 1 || len(cycles[0]) != 2 || cycles[0][0] != "a" || cycles[0][1] != "b" {
		t.Fatalf("expected single 2-node cycle [a b], got %#v", cycles)
	}
}

func TestSpatialGraphLayoutDeterministicAndHonestSparseCoverage(t *testing.T) {
	unionIDs := []string{"src/server", "src/runtime", "src/provider", "docs"}
	edges := []RelationshipEdge{
		{ID: "e1", From: "src/server", To: "src/runtime", Kind: "import", Recorded: true, EvidenceCount: 3},
		{ID: "e2", From: "src/runtime", To: "src/provider", Kind: "import", Recorded: true, EvidenceCount: 2},
	}
	peakMass := map[string]float64{"src/server": 10, "src/runtime": 12, "src/provider": 8, "docs": 4}
	coords1, meta1 := computeSpatialGraphLayout(unionIDs, edges, peakMass)
	coords2, meta2 := computeSpatialGraphLayout(unionIDs, edges, peakMass)
	if len(coords1) != len(unionIDs) || len(meta1.MatrixOrder) != len(unionIDs) {
		t.Fatalf("expected layout for all %d components, got coords=%d matrix=%d", len(unionIDs), len(coords1), len(meta1.MatrixOrder))
	}
	for _, id := range unionIDs {
		if coords1[id] != coords2[id] {
			t.Fatalf("layout non-deterministic for %s: %+v vs %+v", id, coords1[id], coords2[id])
		}
	}
	if len(meta1.Clusters) != len(meta2.Clusters) || len(meta1.Clusters) < 2 {
		t.Fatalf("expected stable clusters including isolated zone, got %#v", meta1.Clusters)
	}
	if coords1["docs"].ClusterID != "isolated" {
		t.Fatalf("expected disconnected component docs in isolated cluster, got %q", coords1["docs"].ClusterID)
	}
}

func TestHorizonPostureNeverMarksZeroProofActiveRepoAsVerified(t *testing.T) {
	r := snapshot.RepositorySummary{
		ID:                "pincher",
		Freshness:         "live",
		TasksActiveLeased: 2,
		TasksDone:         0,
		TasksVerifiedDone: 0,
	}
	if got := snapshot.ClassifyRepositoryPosture(r); got == "active_verified" {
		t.Fatalf("repo with 0 verified tasks must never classify as active_verified, got %q", got)
	}
	dims := snapshot.ClassifyRepositoryDimensions(r)
	if dims.Activity != "active" || dims.Assurance != "unproven" {
		t.Fatalf("expected orthogonal activity=active, assurance=unproven, got %+v", dims)
	}
}
