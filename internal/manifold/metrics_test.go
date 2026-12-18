package manifold

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func makeToyMesh(nodes []CodebaseComponentNode, edges []CodebaseDependencyEdge) CodebaseMeshResponse {
	return CodebaseMeshResponse{
		SchemaVersion:    CodebaseMeshSchemaVersion,
		ExtractorVersion: CodebaseExtractorVersion,
		ReadOnly:         true,
		Repository:       "test/toy",
		RepoScope:        "test/toy",
		Revision: CodebaseRevisionMeta{
			SHA:      "aaaa1111aaaa1111aaaa1111aaaa1111aaaa1111",
			ShortSHA: "aaaa1111",
			TreeSHA:  "tttt1111",
			IsHead:   true,
		},
		Components: nodes,
		Edges:      edges,
		Coverage: CodebaseCoverageDisclosure{
			TotalTreeEntries:    len(nodes) * 2,
			AnalyzedSourceFiles: len(nodes) * 2,
			SupportedLanguages:  []string{"go"},
			EdgeStatus:          "recorded",
			Disclosure:          "Toy analytical fixture.",
		},
	}
}

func assertNear(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %.6f, want %.6f (tol %.6f)", label, got, want, tol)
	}
}

func TestQuantitativeMetricsToyGraphsAnalytical(t *testing.T) {

	triNodes := []CodebaseComponentNode{
		{ID: "a", CanonicalID: "test::a", Layer: "domain", SourceBytes: 100},
		{ID: "b", CanonicalID: "test::b", Layer: "domain", SourceBytes: 100},
		{ID: "c", CanonicalID: "test::c", Layer: "domain", SourceBytes: 100},
	}
	transEdges := []CodebaseDependencyEdge{
		{From: "a", To: "b", EdgeKind: "import", Weight: 1},
		{From: "b", To: "c", EdgeKind: "import", Weight: 1},
		{From: "a", To: "c", EdgeKind: "import", Weight: 1},
	}
	mTrans := ComputeQuantitativeMetrics(makeToyMesh(triNodes, transEdges), nil, nil)
	cg := mTrans.CodeGraph
	if cg.V != 3 || cg.EDir != 3 || cg.EUndir != 3 || cg.Beta0 != 1 || cg.Beta1 != 1 {
		t.Fatalf("transitive triangle invariants mismatch: %+v", cg)
	}
	if cg.TrianglesTotal != 1 || cg.TrianglesTransitive != 1 || cg.TrianglesCyclic != 0 || cg.EulerChi != 1 {
		t.Fatalf("transitive triangle motifs mismatch: total=%d trans=%d cyc=%d chi=%d", cg.TrianglesTotal, cg.TrianglesTransitive, cg.TrianglesCyclic, cg.EulerChi)
	}
	if len(cg.SCCs) != 0 {
		t.Fatalf("transitive triangle must have 0 SCCs, got %+v", cg.SCCs)
	}

	cycEdges := []CodebaseDependencyEdge{
		{From: "a", To: "b", EdgeKind: "import", Weight: 1},
		{From: "b", To: "c", EdgeKind: "import", Weight: 1},
		{From: "c", To: "a", EdgeKind: "import", Weight: 1},
	}
	mCyc := ComputeQuantitativeMetrics(makeToyMesh(triNodes, cycEdges), nil, nil)
	if mCyc.CodeGraph.TrianglesTotal != 1 || mCyc.CodeGraph.TrianglesCyclic != 1 || mCyc.CodeGraph.TrianglesTransitive != 0 {
		t.Fatalf("directed 3-cycle motifs mismatch: %+v", mCyc.CodeGraph)
	}
	if len(mCyc.CodeGraph.SCCs) != 1 || len(mCyc.CodeGraph.SCCs[0]) != 3 {
		t.Fatalf("directed 3-cycle expected single 3-node SCC, got %+v", mCyc.CodeGraph.SCCs)
	}
	for _, mod := range mCyc.CodeGraph.Modules {
		if !mod.InSCC {
			t.Fatalf("expected %s to have in_scc=true", mod.ID)
		}
		assertNear(t, "3-cycle cb_dir "+mod.ID, mod.CBDir, 0.5, 1e-5)
		assertNear(t, "3-cycle instability "+mod.ID, *mod.Instability, 0.5, 1e-5)
	}

	starNodes := []CodebaseComponentNode{
		{ID: "hub", CanonicalID: "test::hub", Layer: "core", SourceBytes: 500},
		{ID: "l1", CanonicalID: "test::l1", Layer: "surface", SourceBytes: 100},
		{ID: "l2", CanonicalID: "test::l2", Layer: "surface", SourceBytes: 100},
		{ID: "l3", CanonicalID: "test::l3", Layer: "surface", SourceBytes: 100},
		{ID: "l4", CanonicalID: "test::l4", Layer: "surface", SourceBytes: 100},
	}
	starEdges := []CodebaseDependencyEdge{
		{From: "l1", To: "hub", EdgeKind: "import", Weight: 2},
		{From: "l2", To: "hub", EdgeKind: "import", Weight: 2},
		{From: "l3", To: "hub", EdgeKind: "import", Weight: 2},
		{From: "l4", To: "hub", EdgeKind: "import", Weight: 2},
	}
	mStar := ComputeQuantitativeMetrics(makeToyMesh(starNodes, starEdges), nil, nil)
	if mStar.CodeGraph.Beta0 != 1 || mStar.CodeGraph.Beta1 != 0 || mStar.CodeGraph.TrianglesTotal != 0 {
		t.Fatalf("star graph invariants mismatch: %+v", mStar.CodeGraph)
	}
	assertNear(t, "star HHI_in", *mStar.CodeGraph.HHIIn, 1.0, 1e-6)
	assertNear(t, "star N_eff_in", *mStar.CodeGraph.NEffIn, 1.0, 1e-6)
	for _, mod := range mStar.CodeGraph.Modules {
		if mod.ID == "hub" {
			assertNear(t, "star hub cb_undir", mod.CBUndir, 1.0, 1e-6)
			assertNear(t, "star hub cb_dir", mod.CBDir, 0.0, 1e-6)
			assertNear(t, "star hub instability", *mod.Instability, 0.0, 1e-6)
		} else {
			assertNear(t, "star leaf cb_undir", mod.CBUndir, 0.0, 1e-6)
			assertNear(t, "star leaf instability", *mod.Instability, 1.0, 1e-6)
		}
	}
	if len(mStar.CodeGraph.SDPViolations) != 0 {
		t.Fatalf("star graph pointing from I=1 to I=0 must have 0 SDP violations, got %+v", mStar.CodeGraph.SDPViolations)
	}

	chainNodes := []CodebaseComponentNode{
		{ID: "n1", CanonicalID: "test::n1", Layer: "a", SourceBytes: 100},
		{ID: "n2", CanonicalID: "test::n2", Layer: "a", SourceBytes: 100},
		{ID: "n3", CanonicalID: "test::n3", Layer: "b", SourceBytes: 100},
		{ID: "n4", CanonicalID: "test::n4", Layer: "b", SourceBytes: 100},
	}

	chainEdges := []CodebaseDependencyEdge{
		{From: "n1", To: "n2", EdgeKind: "import", Weight: 1},
		{From: "n2", To: "n3", EdgeKind: "import", Weight: 1},
		{From: "n3", To: "n4", EdgeKind: "import", Weight: 1},
	}
	mChain := ComputeQuantitativeMetrics(makeToyMesh(chainNodes, chainEdges), nil, nil)

	for _, mod := range mChain.CodeGraph.Modules {
		if mod.ID == "n2" || mod.ID == "n3" {
			assertNear(t, "chain cb_dir "+mod.ID, mod.CBDir, 1.0/3.0, 1e-5)
		}
	}

	sdpNodes := []CodebaseComponentNode{
		{ID: "p1", Layer: "surface", SourceBytes: 100},
		{ID: "p2", Layer: "surface", SourceBytes: 100},
		{ID: "core", Layer: "domain", SourceBytes: 100},
		{ID: "util", Layer: "domain", SourceBytes: 100},
		{ID: "s1", Layer: "data", SourceBytes: 100},
		{ID: "s2", Layer: "data", SourceBytes: 100},
	}
	sdpEdges := []CodebaseDependencyEdge{
		{From: "p1", To: "core", EdgeKind: "import", Weight: 1},
		{From: "p2", To: "core", EdgeKind: "import", Weight: 1},
		{From: "core", To: "util", EdgeKind: "import", Weight: 1},
		{From: "util", To: "s1", EdgeKind: "import", Weight: 1},
		{From: "util", To: "s2", EdgeKind: "import", Weight: 1},
	}
	mSDP := ComputeQuantitativeMetrics(makeToyMesh(sdpNodes, sdpEdges), nil, nil)
	if len(mSDP.CodeGraph.SDPViolations) != 1 {
		t.Fatalf("expected 1 SDP violation (core->util), got %+v", mSDP.CodeGraph.SDPViolations)
	}
	v0 := mSDP.CodeGraph.SDPViolations[0]
	if v0.From != "core" || v0.To != "util" {
		t.Fatalf("unexpected SDP violation edge: %+v", v0)
	}
	assertNear(t, "SDP delta_i", v0.DeltaI, 1.0/3.0, 1e-5)

	twoCliqueNodes := []CodebaseComponentNode{
		{ID: "a1", Layer: "c1", SourceBytes: 100},
		{ID: "a2", Layer: "c1", SourceBytes: 100},
		{ID: "a3", Layer: "c1", SourceBytes: 100},
		{ID: "b1", Layer: "c2", SourceBytes: 100},
		{ID: "b2", Layer: "c2", SourceBytes: 100},
		{ID: "b3", Layer: "c2", SourceBytes: 100},
	}
	twoCliqueEdges := []CodebaseDependencyEdge{
		{From: "a1", To: "a2", EdgeKind: "import", Weight: 1},
		{From: "a2", To: "a3", EdgeKind: "import", Weight: 1},
		{From: "a1", To: "a3", EdgeKind: "import", Weight: 1},
		{From: "b1", To: "b2", EdgeKind: "import", Weight: 1},
		{From: "b2", To: "b3", EdgeKind: "import", Weight: 1},
		{From: "b1", To: "b3", EdgeKind: "import", Weight: 1},
	}
	mTwo := ComputeQuantitativeMetrics(makeToyMesh(twoCliqueNodes, twoCliqueEdges), nil, nil)
	if mTwo.CodeGraph.Beta0 != 2 || mTwo.CodeGraph.Beta1 != 2 || mTwo.CodeGraph.TrianglesTotal != 2 {
		t.Fatalf("2-clique invariants mismatch: %+v", mTwo.CodeGraph)
	}
	assertNear(t, "2-clique Q_layer", *mTwo.CodeGraph.QLayer, 0.5, 1e-6)
	assertNear(t, "2-clique Q_opt", *mTwo.CodeGraph.QOpt, 0.5, 1e-6)
	assertNear(t, "2-clique conductance c1", *mTwo.CodeGraph.ConductanceByLayer["c1"], 0.0, 1e-6)

	mEmpty := ComputeQuantitativeMetrics(makeToyMesh(nil, nil), nil, nil)
	if mEmpty.CodeGraph.HDeg != nil || mEmpty.CodeGraph.HStruct != nil || mEmpty.CodeGraph.QLayer != nil || mEmpty.CodeGraph.QOpt != nil || mEmpty.CodeGraph.HHIIn != nil || mEmpty.CodeGraph.NEffIn != nil {
		t.Fatalf("empty graph must emit nil for zero-denominator metrics, got %+v", mEmpty.CodeGraph)
	}

	mIso := ComputeQuantitativeMetrics(makeToyMesh([]CodebaseComponentNode{{ID: "solo", Layer: "domain", SourceBytes: 10}}, nil), nil, nil)
	if mIso.CodeGraph.Modules[0].Instability != nil {
		t.Fatalf("isolated node must have nil instability, got %v", *mIso.CodeGraph.Modules[0].Instability)
	}
}

func TestDualStratumSpecsStarHubIsolation(t *testing.T) {
	nodes := []CodebaseComponentNode{
		{ID: ".decapod/managed/specs", CanonicalID: "repo::specs", Layer: "governance", SourceBytes: 2000},
		{ID: "src/core", CanonicalID: "repo::core", Layer: "domain", SourceBytes: 4000},
		{ID: "src/api", CanonicalID: "repo::api", Layer: "interface", SourceBytes: 3000},
		{ID: "src/cli", CanonicalID: "repo::cli", Layer: "surface", SourceBytes: 1500},
		{ID: "src/store", CanonicalID: "repo::store", Layer: "data", SourceBytes: 2500},
	}
	edges := []CodebaseDependencyEdge{

		{From: "src/cli", To: "src/api", EdgeKind: "import", Weight: 1},
		{From: "src/api", To: "src/core", EdgeKind: "import", Weight: 2},
		{From: "src/core", To: "src/store", EdgeKind: "import", Weight: 1},

		{From: ".decapod/managed/specs", To: "src/core", EdgeKind: "spec_ref", Weight: 1},
		{From: ".decapod/managed/specs", To: "src/api", EdgeKind: "spec_ref", Weight: 1},
		{From: ".decapod/managed/specs", To: "src/cli", EdgeKind: "spec_ref", Weight: 1},
		{From: ".decapod/managed/specs", To: "src/store", EdgeKind: "spec_ref", Weight: 1},
	}

	resp := ComputeQuantitativeMetrics(makeToyMesh(nodes, edges), nil, nil)
	if resp.CodeGraph.EUndir != 3 || resp.FullGraph.EUndir != 7 {
		t.Fatalf("expected code_graph e_undir=3 and full_graph e_undir=7, got %d and %d", resp.CodeGraph.EUndir, resp.FullGraph.EUndir)
	}
	if resp.CodeGraph.Beta1 != 0 {
		t.Fatalf("code_graph tree must have beta_1=0, got %d", resp.CodeGraph.Beta1)
	}
	if resp.FullGraph.Beta1 != 3 {
		t.Fatalf("full_graph with spec star-hub must have beta_1=3, got %d", resp.FullGraph.Beta1)
	}

	var codeSpecsCB, fullSpecsCB float64
	for _, m := range resp.CodeGraph.Modules {
		if m.ID == ".decapod/managed/specs" {
			codeSpecsCB = m.CBUndir
		}
	}
	for _, m := range resp.FullGraph.Modules {
		if m.ID == ".decapod/managed/specs" {
			fullSpecsCB = m.CBUndir
		}
	}
	if codeSpecsCB != 0 {
		t.Fatalf("expected specs cb_undir=0 in code_graph, got %.6f", codeSpecsCB)
	}
	if fullSpecsCB <= 0.25 {
		t.Fatalf("expected specs star-hub cb_undir > 0.25 in full_graph, got %.6f", fullSpecsCB)
	}
}

func TestStructuralDiffAndFourRealityTensor(t *testing.T) {
	baseNodes := []CodebaseComponentNode{
		{ID: "src/core", CanonicalID: "r::core", Layer: "domain", SourceBytes: 1000, ChangeKind: "baseline"},
		{ID: "src/api", CanonicalID: "r::api", Layer: "interface", SourceBytes: 800, ChangeKind: "baseline"},
	}
	baseEdges := []CodebaseDependencyEdge{
		{From: "src/api", To: "src/core", EdgeKind: "import", Weight: 1, ChangeKind: "baseline"},
	}
	baseMesh := makeToyMesh(baseNodes, baseEdges)

	targetNodes := []CodebaseComponentNode{
		{ID: "src/core", CanonicalID: "r::core", Layer: "domain", SourceBytes: 1400, ChangeKind: "modified"},
		{ID: "src/api", CanonicalID: "r::api", Layer: "interface", SourceBytes: 800, ChangeKind: "unchanged"},
		{ID: "src/worker", CanonicalID: "r::worker", Layer: "domain", SourceBytes: 600, ChangeKind: "added"},
	}
	targetEdges := []CodebaseDependencyEdge{
		{From: "src/api", To: "src/core", EdgeKind: "import", Weight: 1, ChangeKind: "unchanged"},
		{From: "src/core", To: "src/worker", EdgeKind: "import", Weight: 1, ChangeKind: "added"},
		{From: "src/worker", To: "src/core", EdgeKind: "import", Weight: 1, ChangeKind: "added"},
	}
	targetMesh := makeToyMesh(targetNodes, targetEdges)
	targetMesh.Revision.SHA = "bbbb2222bbbb2222bbbb2222bbbb2222bbbb2222"
	targetMesh.Coverage.UnsupportedLanguages = []string{"zig"}
	targetMesh.Coverage.ExcludedBinaryFiles = 2

	overlay := &CodebaseOverlayResponse{
		SchemaVersion: CodebaseOverlaySchemaVersion,
		Status:        "current",
		Bindings: []CodebaseGovernanceBinding{
			{ComponentID: "src/core", Status: "current", ProofStatus: "verified"},
			{ComponentID: "src/api", Status: "stale", ProofStatus: "verified"},
			{ComponentID: "src/planned_future", Status: "current", ProofStatus: "pending"},
		},
	}

	resp := ComputeQuantitativeMetrics(targetMesh, &baseMesh, overlay)
	if resp.StructuralDiff == nil {
		t.Fatalf("expected non-nil structural_diff")
	}
	d := resp.StructuralDiff
	if d.DeltaV != 1 || d.DeltaEUndir != 1 || len(d.AddedSCCs) != 1 {
		t.Fatalf("unexpected structural diff: %+v", d)
	}

	fr := resp.FourReality
	if fr.VerifiedCurrent.Count != 1 || fr.VerifiedCurrent.EntityIDs[0] != "r::core" {
		t.Fatalf("expected verified_current=[r::core], got %+v", fr.VerifiedCurrent)
	}
	if fr.ProvenStale.Count != 1 || fr.ProvenStale.EntityIDs[0] != "r::api" {
		t.Fatalf("expected proven_stale=[r::api], got %+v", fr.ProvenStale)
	}
	if fr.ObservedUnproven.Count != 1 || fr.ObservedUnproven.EntityIDs[0] != "r::worker" {
		t.Fatalf("expected observed_unproven=[r::worker], got %+v", fr.ObservedUnproven)
	}
	if fr.IntendedUnobserved.Count != 1 || fr.IntendedUnobserved.EntityIDs[0] != "src/planned_future" {
		t.Fatalf("expected intended_unobserved=[src/planned_future], got %+v", fr.IntendedUnobserved)
	}
	if fr.PotentialUntouched.Count != 1 || fr.PotentialUntouched.EntityIDs[0] != "r::api" {
		t.Fatalf("expected potential_untouched=[r::api], got %+v", fr.PotentialUntouched)
	}
	if fr.UnobservedKnowledgeBoundary.Count < 2 {
		t.Fatalf("expected unobserved_knowledge_boundary >= 2 (zig + binaries), got %+v", fr.UnobservedKnowledgeBoundary)
	}
}

func TestQuantitativeMetricsDeterminismAndPerformance(t *testing.T) {

	const N = 72
	layers := []string{"surface", "interface", "domain", "data", "governance", "verification"}
	nodes := make([]CodebaseComponentNode, N)
	for i := 0; i < N; i++ {
		nodes[i] = CodebaseComponentNode{
			ID:          fmt.Sprintf("pkg/mod_%02d", i),
			CanonicalID: fmt.Sprintf("bench::pkg/mod_%02d", i),
			Layer:       layers[i%len(layers)],
			SourceBytes: int64(1000 + i*137),
			ChangeKind:  "unchanged",
		}
	}
	edges := make([]CodebaseDependencyEdge, 0, 320)
	for i := 0; i < N; i++ {
		edges = append(edges, CodebaseDependencyEdge{
			From:     nodes[i].ID,
			To:       nodes[(i+1)%N].ID,
			EdgeKind: "import",
			Weight:   1 + (i % 4),
		})
		edges = append(edges, CodebaseDependencyEdge{
			From:     nodes[i].ID,
			To:       nodes[(i*7+3)%N].ID,
			EdgeKind: "import",
			Weight:   1,
		})
		if i%2 == 0 {
			edges = append(edges, CodebaseDependencyEdge{
				From:     nodes[i].ID,
				To:       nodes[(i+5)%N].ID,
				EdgeKind: "contract",
				Weight:   2,
			})
		}
		if i%3 == 0 {
			edges = append(edges, CodebaseDependencyEdge{
				From:     nodes[0].ID,
				To:       nodes[i].ID,
				EdgeKind: "spec_ref",
				Weight:   1,
			})
		}
	}
	mesh := makeToyMesh(nodes, edges)

	var baseline []byte
	var totalElapsed time.Duration
	const runs = 10
	for r := 0; r < runs; r++ {
		t0 := time.Now()
		res := ComputeQuantitativeMetrics(mesh, nil, nil)
		totalElapsed += time.Since(t0)

		res.GeneratedAt = "2026-12-10T00:00:00Z"
		res.ComputeMs = 0
		raw, err := json.Marshal(res)
		if err != nil {
			t.Fatalf("marshal run %d: %v", r, err)
		}
		if r == 0 {
			baseline = raw
		} else if !bytes.Equal(baseline, raw) {
			t.Fatalf("non-deterministic output detected on run %d", r)
		}
	}

	avgMs := float64(totalElapsed.Microseconds()) / float64(runs) / 1000.0
	raceEnabled := false
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "-race" && s.Value == "true" {
				raceEnabled = true
				break
			}
		}
	}
	budgetMs := 5.0
	if raceEnabled {
		budgetMs = 25.0
	}
	t.Logf("72-node / %d-edge dual-stratum quantitative engine avg latency: %.3f ms (race=%v, budget=%.1f ms)", len(edges), avgMs, raceEnabled, budgetMs)
	if avgMs >= budgetMs {
		t.Fatalf("expected < %.1f ms average runtime on 72-node repo, got %.3f ms", budgetMs, avgMs)
	}
}

func TestMetricsCacheInvalidatesOnHeadAdvanceAndReset(t *testing.T) {
	ResetCodebaseCaches()
	dir := initTempGitRepo(t)
	ctx := context.Background()

	writeAnchorTestFile(t, dir, "go.mod", "module example.com/cachetest\n\ngo 1.24\n")
	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, ".decapod/governance.json", `{"change":{"id":"chg_1"},"sections":{"trajectory":{"original_intent":"Init core","checks":[{"name":"go_test","status":"passed"}]}}}`)
	writeAnchorTestFile(t, dir, "internal/core/core.go", "package core\n\nfunc V() int { return 1 }\n")
	shaA := commitAll(t, dir, "Genesis with core")

	mAtHead, err := BuildCodebaseMetrics(ctx, CodebaseMetricsOptions{
		RepoRoot: dir,
		Rev:      shaA,
	})
	if err != nil {
		t.Fatalf("BuildCodebaseMetrics at HEAD: %v", err)
	}
	if !mAtHead.Revision.IsHead || mAtHead.Revision.HistoricalReadOnly {
		t.Fatalf("expected shaA to be HEAD before advance, got %+v", mAtHead.Revision)
	}

	writeAnchorTestFile(t, dir, "internal/api/api.go", "package api\n\nimport \"example.com/cachetest/internal/core\"\n\nfunc Call() int { return core.V() }\n")
	_ = commitAll(t, dir, "Advance HEAD with api")

	mHistorical, err := BuildCodebaseMetrics(ctx, CodebaseMetricsOptions{
		RepoRoot: dir,
		Rev:      shaA,
	})
	if err != nil {
		t.Fatalf("BuildCodebaseMetrics historical shaA: %v", err)
	}
	if mHistorical.Revision.IsHead || !mHistorical.Revision.HistoricalReadOnly {
		t.Fatalf("BUG-4 regression: shaA received stale cached HEAD metadata after HEAD advanced: %+v", mHistorical.Revision)
	}
	if mHistorical.FourReality.VerifiedCurrent.Count != 0 {
		t.Fatalf("BUG-4 regression: historical shaA must not receive cached verified_current proof, got %+v", mHistorical.FourReality.VerifiedCurrent)
	}

	metricsCacheMu.RLock()
	beforeReset := len(metricsCacheMap)
	metricsCacheMu.RUnlock()
	if beforeReset == 0 {
		t.Fatalf("expected populated metricsCacheMap before reset")
	}
	ResetCodebaseCaches()
	metricsCacheMu.RLock()
	afterReset := len(metricsCacheMap)
	metricsCacheMu.RUnlock()
	if afterReset != 0 {
		t.Fatalf("expected ResetCodebaseCaches() to clear metricsCacheMap, got %d entries", afterReset)
	}
}

func TestMetricRegistryStructuredMetadataAndBrandesApplicability(t *testing.T) {
	reg := DefaultMetricRegistry()
	if len(reg) != 16 {
		t.Fatalf("expected 16 metric registry entries, got %d", len(reg))
	}
	byID := make(map[string]MetricRegistryEntry, len(reg))
	for _, entry := range reg {
		if len(entry.InputEdgeTypes) == 0 {
			t.Fatalf("metric %s missing input_edge_types", entry.ID)
		}
		if len(entry.InputEntityTypes) == 0 {
			t.Fatalf("metric %s missing input_entity_types", entry.ID)
		}
		if strings.TrimSpace(entry.Provenance) == "" {
			t.Fatalf("metric %s missing provenance", entry.ID)
		}
		if strings.TrimSpace(entry.Applicability) == "" {
			t.Fatalf("metric %s missing applicability", entry.ID)
		}
		byID[entry.ID] = entry
	}
	for _, id := range []string{"cb_dir", "cb_undir"} {
		e, ok := byID[id]
		if !ok {
			t.Fatalf("missing %s registry entry", id)
		}
		if !strings.Contains(e.Applicability, "|V| < 3") {
			t.Fatalf("metric %s applicability must document undefined for |V| < 3, got %q", id, e.Applicability)
		}
	}
}
