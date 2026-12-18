package manifold

import (
	"context"
	"os"
	"testing"
)

func makeTestMesh(nodes []string, dirEdges [][2]string) ([]CodebaseComponentNode, []CodebaseDependencyEdge) {
	comps := make([]CodebaseComponentNode, len(nodes))
	for i, id := range nodes {
		comps[i] = CodebaseComponentNode{
			CanonicalID: "mod::" + id,
			ID:          id,
			Path:        id,
			Name:        id,
			Layer:       "domain",
			Language:    "go",
			ChangeKind:  "unchanged",
		}
	}
	edges := make([]CodebaseDependencyEdge, len(dirEdges))
	for i, e := range dirEdges {
		edges[i] = CodebaseDependencyEdge{
			EdgeID:     e[0] + "->" + e[1],
			From:       e[0],
			To:         e[1],
			EdgeKind:   "import",
			Weight:     1,
			ChangeKind: "unchanged",
		}
	}
	return comps, edges
}

func TestSurgicalArticulationAndBridges_ToyGraphs(t *testing.T) {

	nodes := []string{"hub", "a", "b", "c", "d", "e", "f"}
	edges := [][2]string{
		{"a", "hub"}, {"b", "hub"}, {"c", "hub"},
		{"d", "hub"}, {"e", "hub"}, {"f", "hub"},
	}
	comps, depEdges := makeTestMesh(nodes, edges)
	g := BuildStratumGraph(comps, depEdges, "code_graph")
	res := ComputeArticulationAndBridges(g)

	if len(res.ArticulationPoints) != 1 {
		t.Fatalf("expected 1 articulation point, got %d: %+v", len(res.ArticulationPoints), res.ArticulationPoints)
	}
	ap := res.ArticulationPoints[0]
	if ap.ModuleID != "hub" {
		t.Fatalf("expected articulation point hub, got %q", ap.ModuleID)
	}
	if ap.CBDir != 0 {
		t.Fatalf("expected hub cb_dir == 0.0, got %v", ap.CBDir)
	}
	if ap.ExtraSplits != 5 {
		t.Fatalf("expected extra_splits == 5, got %d", ap.ExtraSplits)
	}
	if ap.BridgeCount != 6 || len(res.Bridges) != 6 {
		t.Fatalf("expected 6 bridges, got ap.BridgeCount=%d total=%d", ap.BridgeCount, len(res.Bridges))
	}

	dNodes := []string{"a1", "b1", "c1", "c2", "b2", "a2"}
	dEdges := [][2]string{
		{"a1", "b1"}, {"b1", "c1"}, {"c1", "a1"},
		{"c1", "c2"},
		{"c2", "b2"}, {"b2", "a2"}, {"a2", "c2"},
	}
	dc, de := makeTestMesh(dNodes, dEdges)
	dg := BuildStratumGraph(dc, de, "code_graph")
	dRes := ComputeArticulationAndBridges(dg)
	if len(dRes.Bridges) != 1 {
		t.Fatalf("expected 1 bridge in dumbbell, got %d", len(dRes.Bridges))
	}
	if dRes.Bridges[0].From != "c1" || dRes.Bridges[0].To != "c2" {
		t.Fatalf("expected bridge c1 <-> c2, got %s <-> %s", dRes.Bridges[0].From, dRes.Bridges[0].To)
	}
	if dRes.Bridges[0].ComponentSizes != [2]int{3, 3} {
		t.Fatalf("expected split sizes [3,3], got %v", dRes.Bridges[0].ComponentSizes)
	}
	if len(dRes.ArticulationPoints) != 2 {
		t.Fatalf("expected 2 articulation points (c1, c2), got %d", len(dRes.ArticulationPoints))
	}
}

func TestSurgicalBoundedMFAS_ExactAndFallback(t *testing.T) {

	k3Nodes := []string{"n1", "n2", "n3"}
	k3Edges := [][2]string{
		{"n1", "n2"}, {"n2", "n1"},
		{"n2", "n3"}, {"n3", "n2"},
		{"n3", "n1"}, {"n1", "n3"},
	}
	c3, e3 := makeTestMesh(k3Nodes, k3Edges)
	mfas3 := ComputeBoundedMFAS(BuildStratumGraph(c3, e3, "code_graph"), 4)
	if mfas3.SCCCount != 1 || !mfas3.AllExact {
		t.Fatalf("expected 1 exact SCC on K3, got %+v", mfas3)
	}
	if mfas3.SCCs[0].CutSize != 3 || mfas3.SCCs[0].SolverProof != MFASProofExactMinimal || !mfas3.SCCs[0].VerifiedAcyclic {
		t.Fatalf("expected exact MFAS k=3 on K3, got %+v", mfas3.SCCs[0])
	}

	k5Nodes := []string{"v0", "v1", "v2", "v3", "v4"}
	var k5Edges [][2]string
	for i := range k5Nodes {
		for j := range k5Nodes {
			if i != j {
				k5Edges = append(k5Edges, [2]string{k5Nodes[i], k5Nodes[j]})
			}
		}
	}
	c5, e5 := makeTestMesh(k5Nodes, k5Edges)
	mfas5 := ComputeBoundedMFAS(BuildStratumGraph(c5, e5, "code_graph"), 4)
	if mfas5.SCCCount != 1 || mfas5.AllExact {
		t.Fatalf("expected non-exact bounded upper bound on K5, got %+v", mfas5)
	}
	s5 := mfas5.SCCs[0]
	if s5.SolverProof != MFASProofBoundedUpperBound || s5.ExactLowerBound != 5 || !s5.VerifiedAcyclic || s5.CutSize != 10 {
		t.Fatalf("unexpected K5 MFAS result: %+v", s5)
	}

	k6Nodes := []string{"v0", "v1", "v2", "v3", "v4", "v5"}
	var k6Edges [][2]string
	for i := range k6Nodes {
		for j := range k6Nodes {
			if i != j {
				k6Edges = append(k6Edges, [2]string{k6Nodes[i], k6Nodes[j]})
			}
		}
	}
	c6, e6 := makeTestMesh(k6Nodes, k6Edges)
	mfas6 := ComputeBoundedMFAS(BuildStratumGraph(c6, e6, "code_graph"), 4)
	if mfas6.SCCCount != 1 || mfas6.AllExact {
		t.Fatalf("expected greedy fallback on K6 (>24 edges), got %+v", mfas6)
	}
	if mfas6.SCCs[0].SolverProof != MFASProofBoundedUpperBound || !mfas6.SCCs[0].VerifiedAcyclic || mfas6.SCCs[0].CutSize != 15 {
		t.Fatalf("unexpected K6 MFAS result: %+v", mfas6.SCCs[0])
	}
}

func TestSurgicalRealRepos_DactylAndDecapod(t *testing.T) {
	ctx := context.Background()

	if _, err := os.Stat("testdata/checkouts/dactyl/.git"); err == nil {
		mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: "testdata/checkouts/dactyl", Rev: "HEAD"})
		if err != nil {
			t.Fatalf("dactyl BuildCodebaseMesh failed: %v", err)
		}
		surg := ComputeSurgicalTopology(mesh.Components, mesh.Edges, "code_graph", 4)
		if surg.MFASResult.SCCCount == 0 {
			t.Fatalf("expected non-zero SCCs in dactyl")
		}
		for _, scc := range surg.MFASResult.SCCs {
			if !scc.VerifiedAcyclic {
				t.Fatalf("dactyl SCC %d cut did not yield DAG: %+v", scc.SCCIndex, scc)
			}
			if scc.InternalEdges <= SurgicalMFASExactEdgeLimit && scc.CutSize <= 4 && scc.SolverProof != MFASProofExactMinimal {
				t.Fatalf("expected exact_minimal proof for dactyl SCC %d, got %q", scc.SCCIndex, scc.SolverProof)
			}
			t.Logf("dactyl SCC[%d]: |V|=%d |E|=%d MFAS k=%d proof=%s cut=%+v", scc.SCCIndex, scc.NodeCount, scc.InternalEdges, scc.CutSize, scc.SolverProof, scc.CutEdges)
		}
	}

	if _, err := os.Stat("testdata/checkouts/decapod/.git"); err == nil {
		mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: "testdata/checkouts/decapod", Rev: "HEAD"})
		if err != nil {
			t.Fatalf("decapod BuildCodebaseMesh failed: %v", err)
		}
		surg := ComputeSurgicalTopology(mesh.Components, mesh.Edges, "code_graph", 4)
		foundCore := false
		for _, ap := range surg.ArticulationResult.ArticulationPoints {
			t.Logf("decapod AP: %s extra_splits=%d bridges=%d cb_dir=%v", ap.ModuleID, ap.ExtraSplits, ap.BridgeCount, ap.CBDir)
			if ap.ModuleID == "src/core" {
				foundCore = true
				if ap.CBDir != 0 {
					t.Errorf("expected decapod src/core cb_dir == 0, got %v", ap.CBDir)
				}
				if ap.BridgeCount == 0 || ap.ExtraSplits == 0 {
					t.Errorf("expected decapod src/core to have bridges and extra splits, got %+v", ap)
				}
			}
		}
		if !foundCore {
			t.Fatalf("expected src/core articulation point in decapod, got %+v", surg.ArticulationResult.ArticulationPoints)
		}
		if len(surg.ArticulationResult.Bridges) == 0 {
			t.Fatalf("expected undirected bridges in decapod")
		}
	}
}
