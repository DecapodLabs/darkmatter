package manifold

import (
	"maps"
	"slices"
	"testing"
)

func TestNetworkLayoutGroupsRecordedNeighborsWithStableGeometry(t *testing.T) {
	ids := []string{"internal/a", "internal/b", "internal/c", "internal/z", "internal/zz", "cmd/tool"}
	edges := []RelationshipEdge{
		{From: "internal/a", To: "internal/z", Recorded: true, EvidenceCount: 3},
		{From: "internal/a", To: "internal/zz", Recorded: true, EvidenceCount: 1},
		{From: "internal/z", To: "cmd/tool", Recorded: true, EvidenceCount: 2},
	}
	layout := computeNetworkLayout(ids, edges)
	if len(layout) != len(ids) {
		t.Fatalf("layout positions = %d, want %d", len(layout), len(ids))
	}
	a, b, z := layout["internal/a"], layout["internal/b"], layout["internal/z"]
	if z.Rank != a.Rank+1 || a.Y != z.Y || z.X <= a.X || z.X >= b.X {
		t.Fatalf("recorded neighbors did not precede disconnected components: %+v", layout)
	}
	slices.Reverse(ids)
	slices.Reverse(edges)
	edges = append(edges, RelationshipEdge{From: "internal/b", To: "internal/c", Recorded: false, EvidenceCount: 50})
	edges = append(edges, RelationshipEdge{From: "internal/b", To: "unknown", Recorded: true, EvidenceCount: 50})
	if equivalent := computeNetworkLayout(ids, edges); !maps.Equal(layout, equivalent) {
		t.Fatalf("placement changed for reordered input or unsupported endpoints: %+v versus %+v", layout, equivalent)
	}
	for from, p := range layout {
		for to, q := range layout {
			if from != to && p.X < q.X+162 && q.X < p.X+162 && p.Y < q.Y+76 && q.Y < p.Y+76 {
				t.Fatalf("Network nodes %q and %q overlap", from, to)
			}
		}
	}
}
