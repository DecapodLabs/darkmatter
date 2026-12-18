package manifold

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"
)

func TestCounterfactual_EpistemicContractAndFailClosed(t *testing.T) {
	comps, edges := makeTestMesh(
		[]string{"a", "b", "c"},
		[][2]string{{"a", "b"}, {"b", "c"}, {"c", "a"}},
	)
	mesh := CodebaseMeshResponse{
		Repository: "test/repo",
		RepoScope:  "test/repo",
		Revision:   CodebaseRevisionMeta{SHA: "1111111111111111111111111111111111111111", TreeSHA: "2222222222222222222222222222222222222222"},
		Components: comps,
		Edges:      edges,
	}

	origComps, origEdges := deepCloneComponentsAndEdges(mesh.Components, mesh.Edges)

	for _, badOp := range []string{"add_synthetic_edge", "rewire_module", "delete_repo", ""} {
		_, err := EvaluateCounterfactual(mesh, CounterfactualPerturbation{Op: badOp, From: "a", To: "b"})
		if !errors.Is(err, ErrInvalidCounterfactualOp) {
			t.Fatalf("expected ErrInvalidCounterfactualOp for %q, got %v", badOp, err)
		}
	}

	if _, err := EvaluateCounterfactual(mesh, CounterfactualPerturbation{Op: "omit_edge", From: "a", To: "c"}); !errors.Is(err, ErrCounterfactualTargetMissing) {
		t.Fatalf("expected ErrCounterfactualTargetMissing for non-existent edge, got %v", err)
	}

	if _, err := EvaluateCounterfactual(mesh, CounterfactualPerturbation{Op: "isolate_module", ModuleID: "ghost"}); !errors.Is(err, ErrCounterfactualTargetMissing) {
		t.Fatalf("expected ErrCounterfactualTargetMissing for non-existent module, got %v", err)
	}

	if _, err := EvaluateCounterfactual(mesh, CounterfactualPerturbation{Op: "sever_cut_set", Edges: nil}); !errors.Is(err, ErrCounterfactualCutSetBounds) {
		t.Fatalf("expected ErrCounterfactualCutSetBounds for empty cut set, got %v", err)
	}
	nine := make([]CounterfactualEdgeRef, 9)
	for i := range nine {
		nine[i] = CounterfactualEdgeRef{From: "a", To: "b"}
	}
	if _, err := EvaluateCounterfactual(mesh, CounterfactualPerturbation{Op: "sever_cut_set", Edges: nine}); !errors.Is(err, ErrCounterfactualCutSetBounds) {
		t.Fatalf("expected ErrCounterfactualCutSetBounds for 9 edges, got %v", err)
	}

	res, err := EvaluateCounterfactual(mesh, CounterfactualPerturbation{Op: "omit_edge", From: "c", To: "a"})
	if err != nil {
		t.Fatalf("valid omit_edge failed: %v", err)
	}
	if res.EpistemicClass != CounterfactualEpistemicClass ||
		res.MutatesRepository ||
		res.ImpliesRuntimeCausality ||
		res.ImpliesFailureProbability ||
		res.GovernanceAuthority != CounterfactualGovernanceAuthority {
		t.Fatalf("epistemic contract violated: %+v", res)
	}
	if res.Delta.DeltaSCCCount != -1 || res.Delta.DeltaSCCNodes != -3 || len(res.Delta.SCCCollapsedIDs) != 3 {
		t.Fatalf("expected full 3-cycle SCC collapse, got delta=%+v", res.Delta)
	}
	if !reflect.DeepEqual(mesh.Components, origComps) || !reflect.DeepEqual(mesh.Edges, origEdges) {
		t.Fatalf("observed mesh was mutated by EvaluateCounterfactual")
	}
}

func TestCounterfactual_ReboundCascadeSuperLinearAndSCCSplit(t *testing.T) {

	reboundComps, reboundEdges := makeTestMesh(
		[]string{"u", "v", "p", "s", "x1", "x2", "x3", "x4", "y1", "y2", "y3"},
		[][2]string{
			{"x1", "u"}, {"x2", "u"}, {"x3", "u"}, {"x4", "u"},
			{"u", "v"},
			{"p", "v"}, {"p", "s"},
			{"y1", "p"}, {"y2", "p"}, {"y3", "p"},
			{"v", "s"},
		},
	)
	reboundMesh := CodebaseMeshResponse{
		Repository: "test/rebound",
		RepoScope:  "test/rebound",
		Revision:   CodebaseRevisionMeta{SHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", TreeSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		Components: reboundComps,
		Edges:      reboundEdges,
	}
	rebRes, err := EvaluateCounterfactual(reboundMesh, CounterfactualPerturbation{
		Op:   "omit_edge",
		From: "u",
		To:   "v",
	})
	if err != nil {
		t.Fatalf("rebound omit_edge failed: %v", err)
	}
	if rebRes.Delta.DeltaSDPNet != 0 || len(rebRes.Delta.SDPEliminated) != 1 || len(rebRes.Delta.SDPCreatedByCascade) != 1 {
		t.Fatalf("expected -1/+1 SDP rebound cascade, got delta_net=%d elim=%+v created=%+v",
			rebRes.Delta.DeltaSDPNet, rebRes.Delta.SDPEliminated, rebRes.Delta.SDPCreatedByCascade)
	}
	if rebRes.Delta.SDPCreatedByCascade[0].From != "p" || rebRes.Delta.SDPCreatedByCascade[0].To != "v" {
		t.Fatalf("expected cascade violation p->v, got %+v", rebRes.Delta.SDPCreatedByCascade)
	}

	superComps, superEdges := makeTestMesh(
		[]string{"a", "u", "v", "s1", "s2", "x1", "x2", "x3"},
		[][2]string{
			{"x1", "a"}, {"x2", "a"}, {"x3", "a"},
			{"a", "u"}, {"a", "s1"},
			{"u", "v"},
			{"v", "s1"}, {"v", "s2"},
		},
	)
	superMesh := CodebaseMeshResponse{
		Repository: "test/superlinear",
		RepoScope:  "test/superlinear",
		Revision:   CodebaseRevisionMeta{SHA: "cccccccccccccccccccccccccccccccccccccccc", TreeSHA: "dddddddddddddddddddddddddddddddddddddddd"},
		Components: superComps,
		Edges:      superEdges,
	}
	supRes, err := EvaluateCounterfactual(superMesh, CounterfactualPerturbation{
		Op:   "omit_edge",
		From: "u",
		To:   "v",
	})
	if err != nil {
		t.Fatalf("super-linear omit_edge failed: %v", err)
	}
	if supRes.Delta.DeltaSDPNet != -2 || len(supRes.Delta.SDPEliminated) != 2 || len(supRes.Delta.SDPCreatedByCascade) != 0 {
		t.Fatalf("expected -2/+0 super-linear SDP cascade, got delta_net=%d elim=%+v created=%+v",
			supRes.Delta.DeltaSDPNet, supRes.Delta.SDPEliminated, supRes.Delta.SDPCreatedByCascade)
	}
	if supRes.Delta.DeltaReachabilityPairs >= 0 {
		t.Fatalf("expected negative delta_reachability_pairs, got %d", supRes.Delta.DeltaReachabilityPairs)
	}

	splitComps, splitEdges := makeTestMesh(
		[]string{"h", "a1", "a2", "a3", "b1", "b2", "b3"},
		[][2]string{
			{"a1", "a2"}, {"a2", "a3"}, {"a3", "a1"},
			{"b1", "b2"}, {"b2", "b3"}, {"b3", "b1"},
			{"a1", "h"}, {"h", "b1"}, {"b1", "h"}, {"h", "a1"},
		},
	)
	splitMesh := CodebaseMeshResponse{
		Repository: "test/sccsplit",
		RepoScope:  "test/sccsplit",
		Revision:   CodebaseRevisionMeta{SHA: "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", TreeSHA: "ffffffffffffffffffffffffffffffffffffffff"},
		Components: splitComps,
		Edges:      splitEdges,
	}
	splRes, err := EvaluateCounterfactual(splitMesh, CounterfactualPerturbation{
		Op:       "isolate_module",
		ModuleID: "h",
	})
	if err != nil {
		t.Fatalf("isolate_module failed: %v", err)
	}
	if !splRes.Delta.SCCSplitDetected || splRes.Delta.DeltaSCCCount != 1 {
		t.Fatalf("expected scc_split_detected=true and delta_scc_count=+1, got %+v", splRes.Delta)
	}
	if len(splRes.Delta.SCCCollapsedIDs) != 1 || splRes.Delta.SCCCollapsedIDs[0] != "h" {
		t.Fatalf("expected only h collapsed from SCC, got %+v", splRes.Delta.SCCCollapsedIDs)
	}
	if splRes.Delta.ExtraComponentSplits != 1 {
		t.Fatalf("expected extra_component_splits == 1 (two disconnected lobes), got %d", splRes.Delta.ExtraComponentSplits)
	}
}

func TestCounterfactual_RealRepoSeverMFASCutSet(t *testing.T) {
	if _, err := os.Stat("testdata/checkouts/dactyl/.git"); err != nil {
		t.Skip("local testdata/checkouts/dactyl not present")
	}
	ctx := context.Background()
	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: "testdata/checkouts/dactyl", Rev: "HEAD"})
	if err != nil {
		t.Fatalf("dactyl mesh failed: %v", err)
	}
	surg := ComputeSurgicalTopology(mesh.Components, mesh.Edges, "code_graph", 4)
	if len(surg.MFASResult.SCCs) == 0 {
		t.Fatalf("expected at least 1 SCC in dactyl")
	}
	topSCC := surg.MFASResult.SCCs[0]
	cutRefs := make([]CounterfactualEdgeRef, len(topSCC.CutEdges))
	for i, ce := range topSCC.CutEdges {
		cutRefs[i] = CounterfactualEdgeRef{From: ce.From, To: ce.To}
	}
	res, err := EvaluateCounterfactual(mesh, CounterfactualPerturbation{
		Op:    "sever_cut_set",
		Edges: cutRefs,
	})
	if err != nil {
		t.Fatalf("sever_cut_set on dactyl MFAS failed: %v", err)
	}
	if res.Delta.DeltaSCCCount >= 0 || len(res.Delta.SCCCollapsedIDs) < topSCC.NodeCount {
		t.Fatalf("expected dactyl top SCC (%d nodes) to collapse, got delta=%+v", topSCC.NodeCount, res.Delta)
	}
	t.Logf("dactyl sever_cut_set(%d edges): delta_scc_count=%d delta_scc_nodes=%d delta_sdp_net=%d delta_reach=%d",
		len(cutRefs), res.Delta.DeltaSCCCount, res.Delta.DeltaSCCNodes, res.Delta.DeltaSDPNet, res.Delta.DeltaReachabilityPairs)
}
