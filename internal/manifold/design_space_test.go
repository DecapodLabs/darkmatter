package manifold

import (
	"context"
	"errors"
	"math"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func makeSyntheticParetoCandidate(id string, scc, sdp, scope, cutEdges, beta1, deltaReach int, hhi *float64, maxCB float64) DesignSpaceCandidate {
	fam := CandidateObjectiveFamilies{
		Coupling: CouplingObjectives{
			DeltaReachabilityPairs: deltaReach,
			AfterEdges:             10 - cutEdges,
		},
		DependencyCycles: DependencyCycleObjectives{
			AfterSCCNodes: scc,
			AfterBeta1:    beta1,
		},
		StructuralConcentration: StructuralConcentrationObjectives{
			AfterHHIIn:    hhi,
			AfterMaxCBDir: maxCB,
		},
		InterfaceStability: InterfaceStabilityObjectives{
			AfterSDPViolations: sdp,
		},
		GovernedWorkScope: GovernedWorkScopeObjectives{
			AffectedModulesCount:  scope,
			AffectedUnprovenCount: scope,
			CutEdgesCount:         cutEdges,
			AffectedModuleIDs:     []string{},
		},
	}
	return DesignSpaceCandidate{
		CandidateID:     id,
		Label:           id,
		Objectives:      fam,
		ObjectiveVector: buildObjectiveVector(fam),
	}
}

func assertParetoOrderAndWitnessInvariants(t *testing.T, cands []DesignSpaceCandidate, frontierIDs []string, selected []string) {
	t.Helper()
	byID := make(map[string]DesignSpaceCandidate, len(cands))
	for _, c := range cands {
		byID[c.CandidateID] = c
	}

	for i := range cands {
		if dom, _ := StrictParetoDominates(cands[i], cands[i], selected); dom {
			t.Fatalf("irreflexivity violated: %s dominated itself", cands[i].CandidateID)
		}
		for j := range cands {
			if i == j {
				continue
			}
			ab, _ := StrictParetoDominates(cands[i], cands[j], selected)
			ba, _ := StrictParetoDominates(cands[j], cands[i], selected)
			if ab && ba {
				t.Fatalf("asymmetry violated: %s and %s mutually dominate each other", cands[i].CandidateID, cands[j].CandidateID)
			}
		}
	}

	for i := range cands {
		for j := range cands {
			if i == j {
				continue
			}
			ij, _ := StrictParetoDominates(cands[i], cands[j], selected)
			if !ij {
				continue
			}
			for k := range cands {
				if k == i || k == j {
					continue
				}
				jk, _ := StrictParetoDominates(cands[j], cands[k], selected)
				if !jk {
					continue
				}
				ik, _ := StrictParetoDominates(cands[i], cands[k], selected)
				if !ik {
					t.Fatalf("transitivity violated: %s dom %s and %s dom %s, but not %s dom %s",
						cands[i].CandidateID, cands[j].CandidateID, cands[j].CandidateID, cands[k].CandidateID, cands[i].CandidateID, cands[k].CandidateID)
				}
			}
		}
	}

	expectedFrontier := make([]string, 0)
	for _, c := range cands {
		if c.ParetoRank < 1 {
			t.Fatalf("candidate %s has invalid pareto_rank=%d", c.CandidateID, c.ParetoRank)
		}
		if c.IsParetoOptimal != (c.ParetoRank == 1) {
			t.Fatalf("candidate %s is_pareto_optimal=%v inconsistent with pareto_rank=%d", c.CandidateID, c.IsParetoOptimal, c.ParetoRank)
		}
		if c.ParetoRank == 1 {
			expectedFrontier = append(expectedFrontier, c.CandidateID)
			if len(c.DominatedBy) != 0 || len(c.DominanceWitnesses) != 0 {
				t.Fatalf("Rank-1 candidate %s must have zero dominators, got dominated_by=%v", c.CandidateID, c.DominatedBy)
			}
		} else if len(c.DominatedBy) == 0 || len(c.DominanceWitnesses) == 0 {
			t.Fatalf("Rank-%d candidate %s must have at least one dominator witness", c.ParetoRank, c.CandidateID)
		}
		if len(c.DominatedBy) != len(c.DominanceWitnesses) {
			t.Fatalf("candidate %s dominated_by count (%d) != dominance_witnesses count (%d)", c.CandidateID, len(c.DominatedBy), len(c.DominanceWitnesses))
		}
		for idx, w := range c.DominanceWitnesses {
			if c.DominatedBy[idx] != w.DominatorID {
				t.Fatalf("candidate %s dominated_by[%d]=%s != witness dominator %s", c.CandidateID, idx, c.DominatedBy[idx], w.DominatorID)
			}
			domCand, ok := byID[w.DominatorID]
			if !ok {
				t.Fatalf("witness references unknown dominator %s", w.DominatorID)
			}
			if domCand.ParetoRank >= c.ParetoRank {
				t.Fatalf("dominator %s (rank %d) must strictly precede dominated %s (rank %d)",
					domCand.CandidateID, domCand.ParetoRank, c.CandidateID, c.ParetoRank)
			}
			okDom, betterOn := StrictParetoDominates(domCand, c, selected)
			if !okDom {
				t.Fatalf("unsound witness: %s does not strictly dominate %s", domCand.CandidateID, c.CandidateID)
			}
			if !reflect.DeepEqual(w.StrictlyBetterOn, betterOn) {
				t.Fatalf("witness strictly_better_on mismatch: got %v want %v", w.StrictlyBetterOn, betterOn)
			}
			for _, obj := range w.StrictlyBetterOn {
				va, okA := candidateObjectiveValue(domCand, obj)
				vb, okB := candidateObjectiveValue(c, obj)
				if !okA || !okB || !(va < vb-ParetoFloatTolerance) {
					t.Fatalf("witness claims %s strictly beats %s on %s, but values are (%v,%v) vs (%v,%v)",
						domCand.CandidateID, c.CandidateID, obj, va, okA, vb, okB)
				}
			}
		}
	}
	if !reflect.DeepEqual(frontierIDs, expectedFrontier) {
		t.Fatalf("pareto_frontier_ids=%v does not match Rank-1 candidates=%v", frontierIDs, expectedFrontier)
	}
}

func TestParetoDominance_OrderPropertiesAndWitnessSoundness(t *testing.T) {
	selected := []string{"after_scc_nodes", "after_sdp_violations", "affected_modules_count"}
	cands := []DesignSpaceCandidate{

		makeSyntheticParetoCandidate("cand_a", 0, 2, 5, 2, 1, -6, floatPtr(0.25), 0.15),
		makeSyntheticParetoCandidate("cand_b", 4, 0, 2, 1, 2, -2, floatPtr(0.30), 0.20),
		makeSyntheticParetoCandidate("cand_b_tie", 4, 0, 2, 1, 2, -2, floatPtr(0.30), 0.20),

		makeSyntheticParetoCandidate("cand_c", 0, 3, 5, 2, 1, -4, floatPtr(0.28), 0.18),

		makeSyntheticParetoCandidate("cand_d", 4, 1, 3, 1, 2, -1, floatPtr(0.35), 0.22),

		makeSyntheticParetoCandidate("cand_e", 4, 2, 4, 1, 3, 0, floatPtr(0.40), 0.25),
	}

	ranked, frontierIDs, frontCount, err := ComputeParetoRanks(cands, selected)
	if err != nil {
		t.Fatalf("ComputeParetoRanks failed: %v", err)
	}
	if frontCount != 3 {
		t.Fatalf("expected 3 Pareto fronts, got %d", frontCount)
	}
	assertParetoOrderAndWitnessInvariants(t, ranked, frontierIDs, selected)

	rankOf := make(map[string]int, len(ranked))
	for _, c := range ranked {
		rankOf[c.CandidateID] = c.ParetoRank
	}
	if rankOf["cand_a"] != 1 || rankOf["cand_b"] != 1 || rankOf["cand_b_tie"] != 1 {
		t.Fatalf("expected A, B, B_tie on Rank 1, got %v", rankOf)
	}
	if rankOf["cand_c"] != 2 || rankOf["cand_d"] != 2 {
		t.Fatalf("expected C, D on Rank 2, got %v", rankOf)
	}
	if rankOf["cand_e"] != 3 {
		t.Fatalf("expected E on Rank 3, got %v", rankOf)
	}

	hhiObjs := []string{"after_scc_nodes", "after_hhi_in"}
	nullCands := []DesignSpaceCandidate{
		makeSyntheticParetoCandidate("cand_nil_hhi", 0, 0, 2, 1, 0, -1, nil, 0),
		makeSyntheticParetoCandidate("cand_val_hhi", 4, 2, 5, 1, 2, -1, floatPtr(0.5), 0.1),
	}
	nullRanked, nullFrontier, _, err := ComputeParetoRanks(nullCands, hhiObjs)
	if err != nil {
		t.Fatalf("ComputeParetoRanks null_never_zero failed: %v", err)
	}
	assertParetoOrderAndWitnessInvariants(t, nullRanked, nullFrontier, hhiObjs)
	if len(nullFrontier) != 2 {
		t.Fatalf("expected nil after_hhi_in to be incomparable (both Rank 1), got frontier=%v", nullFrontier)
	}

	badLists := [][]string{
		{},
		{"after_scc_nodes"},
		{"after_scc_nodes", "after_beta_1", "after_sdp_violations", "after_hhi_in", "after_max_cb_dir", "delta_reachability_pairs", "affected_modules_count"},
		{"after_scc_nodes", "fabricated_effort_hours"},
		{"after_scc_nodes", "after_scc_nodes"},
	}
	for _, bad := range badLists {
		if _, _, err := ValidateSelectedObjectives(bad); !errors.Is(err, ErrInvalidObjectives) {
			t.Fatalf("expected ErrInvalidObjectives for %v, got %v", bad, err)
		}
	}
}

func TestDesignSpace_MetricRelativityProof(t *testing.T) {

	comps, edges := makeTestMesh(
		[]string{"c1", "c2", "c3", "c4", "d1", "d2", "d3", "d4", "s", "u", "k1", "k2", "k3", "z1", "z2"},
		[][2]string{

			{"c1", "c2"}, {"c2", "c1"},
			{"c3", "c4"}, {"c4", "c3"},
			{"c2", "c3"}, {"c4", "c1"},

			{"d1", "c1"}, {"d2", "c1"}, {"d3", "c2"}, {"d4", "c2"},

			{"k1", "s"}, {"k2", "s"}, {"k3", "s"},
			{"s", "u"},
			{"u", "z1"}, {"u", "z2"},
		},
	)
	mesh := CodebaseMeshResponse{
		Repository: "test/metric-relativity",
		RepoScope:  "test/metric-relativity",
		Revision:   CodebaseRevisionMeta{SHA: "1111111111111111111111111111111111111111", TreeSHA: "2222222222222222222222222222222222222222"},
		Components: comps,
		Edges:      edges,
		Coverage:   CodebaseCoverageDisclosure{TotalTreeEntries: 15, AnalyzedSourceFiles: 15, SupportedLanguages: []string{"go"}, EdgeStatus: "recorded"},
	}

	origComps, origEdges := deepCloneComponentsAndEdges(mesh.Components, mesh.Edges)

	resCycleOnly, err := EvaluateArchitecturalDesignSpace(mesh, nil, CodebaseDesignSpaceOptions{
		Stratum:            "code_graph",
		SelectedObjectives: []string{"after_scc_nodes", "after_sdp_violations"},
	})
	if err != nil {
		t.Fatalf("Profile 1 failed: %v", err)
	}
	assertParetoOrderAndWitnessInvariants(t, resCycleOnly.Candidates, resCycleOnly.ParetoFrontierIDs, resCycleOnly.SelectedObjectives)

	resWithScope, err := EvaluateArchitecturalDesignSpace(mesh, nil, CodebaseDesignSpaceOptions{
		Stratum:            "code_graph",
		SelectedObjectives: []string{"after_scc_nodes", "after_sdp_violations", "affected_modules_count"},
	})
	if err != nil {
		t.Fatalf("Profile 2 failed: %v", err)
	}
	assertParetoOrderAndWitnessInvariants(t, resWithScope.Candidates, resWithScope.ParetoFrontierIDs, resWithScope.SelectedObjectives)

	resWithHHI, err := EvaluateArchitecturalDesignSpace(mesh, nil, CodebaseDesignSpaceOptions{
		Stratum:            "code_graph",
		SelectedObjectives: []string{"after_scc_nodes", "after_sdp_violations", "after_hhi_in"},
	})
	if err != nil {
		t.Fatalf("Profile 3 failed: %v", err)
	}
	assertParetoOrderAndWitnessInvariants(t, resWithHHI.Candidates, resWithHHI.ParetoFrontierIDs, resWithHHI.SelectedObjectives)

	f1 := append([]string(nil), resCycleOnly.ParetoFrontierIDs...)
	f2 := append([]string(nil), resWithScope.ParetoFrontierIDs...)
	f3 := append([]string(nil), resWithHHI.ParetoFrontierIDs...)
	sort.Strings(f1)
	sort.Strings(f2)
	sort.Strings(f3)
	if reflect.DeepEqual(f1, f2) {
		t.Fatalf("metric-relativity proof failed: adding affected_modules_count did not change pareto_frontier_ids (both=%v)", f1)
	}
	if reflect.DeepEqual(f1, f3) {
		t.Fatalf("metric-relativity proof failed: adding after_hhi_in did not change pareto_frontier_ids (both=%v)", f1)
	}

	f1Set := make(map[string]bool, len(f1))
	for _, id := range f1 {
		f1Set[id] = true
	}
	enteredFrontier := false
	for _, id := range f2 {
		if !f1Set[id] {
			enteredFrontier = true
			break
		}
	}
	if !enteredFrontier {
		t.Fatalf("expected at least one dominated candidate from Profile 1 (%v) to enter Rank 1 under Profile 2 (%v)", f1, f2)
	}
	t.Logf("Metric-Relativity proven: scc+sdp frontier=%d, +scope frontier=%d, +hhi frontier=%d",
		len(f1), len(f2), len(f3))

	ec := resWithScope.EpistemicContract
	if ec.EpistemicClass != DesignSpaceEpistemicClass ||
		ec.ParetoGuardrail != DesignSpaceParetoGuardrail ||
		ec.MutatesRepository ||
		ec.ImpliesRuntimeCausality ||
		ec.ImpliesFailureProbability ||
		ec.ImpliesGovernanceApproval ||
		len(ec.SelectedObjectives)+len(ec.OmittedObjectives) != len(AllowedDesignSpaceObjectives()) {
		t.Fatalf("epistemic contract violated: %+v", ec)
	}

	if len(resWithScope.AmnionBrief.PairwiseTradeoffs) == 0 {
		t.Fatalf("expected non-empty pairwise_tradeoffs when frontier has %d alternatives", len(resWithScope.ParetoFrontierIDs))
	}
	tpl := resWithScope.AmnionBrief.SuggestedGovernedIntentTemplate
	if tpl.ExecutesHypotheticals || tpl.ImpliesGovernanceApproval || !strings.Contains(tpl.TemplateMarkdown, "Non-Authority Notice") {
		t.Fatalf("unexpected suggested_governed_intent_template: %+v", tpl)
	}

	if !reflect.DeepEqual(mesh.Components, origComps) || !reflect.DeepEqual(mesh.Edges, origEdges) {
		t.Fatalf("observed mesh was mutated by EvaluateArchitecturalDesignSpace")
	}
}

func TestDesignSpace_GovernedWorkScopeExactHHIAndCustomFailClosed(t *testing.T) {
	comps, edges := makeTestMesh(
		[]string{"a", "b", "c", "dep1", "dep2"},
		[][2]string{
			{"a", "b"}, {"b", "c"}, {"c", "a"},
			{"dep1", "a"}, {"dep2", "b"},
		},
	)
	for i := range comps {
		comps[i].CanonicalID = "test/repo::codebase_component::" + comps[i].ID
	}
	mesh := CodebaseMeshResponse{
		Repository: "test/repo",
		RepoScope:  "test/repo",
		Revision:   CodebaseRevisionMeta{SHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", TreeSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		Components: comps,
		Edges:      edges,
	}
	overlay := &CodebaseOverlayResponse{
		SchemaVersion: CodebaseOverlaySchemaVersion,
		Repository:    "test/repo",
		RevisionSHA:   mesh.Revision.SHA,
		IsCurrentHead: true,
		Status:        "current",
		Bindings: []CodebaseGovernanceBinding{
			{
				ComponentID:     "a",
				Status:          "current",
				RevisionSHA:     mesh.Revision.SHA,
				ProofStatus:     "verified",
				ClaimsCount:     2,
				LinkedSpecs:     []string{".decapod/managed/specs/ARCHITECTURE.md"},
				LinkedTasks:     []string{"task-001"},
				ProvenanceNotes: "git:aaaaaaaa:.decapod/governance.json",
			},
			{
				ComponentID:     "b",
				Status:          "stale",
				RevisionSHA:     "0000000000000000000000000000000000000000",
				ProofStatus:     "verified",
				ClaimsCount:     1,
				LinkedSpecs:     []string{".decapod/managed/specs/INTENT.md"},
				LinkedTasks:     []string{"task-002"},
				ProvenanceNotes: "git:00000000:.decapod/governance.json",
			},
		},
	}

	res, err := EvaluateArchitecturalDesignSpace(mesh, overlay, CodebaseDesignSpaceOptions{
		Stratum: "code_graph",
		CustomCandidates: []CounterfactualPerturbation{
			{Op: "omit_edge", From: "a", To: "b"},
		},
	})
	if err != nil {
		t.Fatalf("EvaluateArchitecturalDesignSpace failed: %v", err)
	}
	if !reflect.DeepEqual(res.SelectedObjectives, DefaultDesignSpaceObjectives) {
		t.Fatalf("expected default objectives %v, got %v", DefaultDesignSpaceObjectives, res.SelectedObjectives)
	}

	var target *DesignSpaceCandidate
	for i := range res.Candidates {
		c := &res.Candidates[i]
		if c.Perturbation.Op == "omit_edge" && c.Perturbation.From == "a" && c.Perturbation.To == "b" {
			target = c
			break
		}
	}
	if target == nil {
		t.Fatalf("custom candidate omit_edge(a -> b) not found in candidates")
	}
	ws := target.Objectives.GovernedWorkScope
	if ws.AffectedModulesCount != 5 || len(ws.AffectedModuleIDs) != 5 {
		t.Fatalf("expected 5 affected modules {a,b,c,dep1,dep2}, got %d (%v)", ws.AffectedModulesCount, ws.AffectedModuleIDs)
	}
	if ws.AffectedUnprovenCount != 4 {
		t.Fatalf("expected 4 affected unproven/stale modules (b stale + c,dep1,dep2 unproven), got %d", ws.AffectedUnprovenCount)
	}
	if ws.CutEdgesCount != 1 {
		t.Fatalf("expected cut_edges_count=1, got %d", ws.CutEdgesCount)
	}
	if ws.TouchedGovernanceBindingsCount != 7 {
		t.Fatalf("expected touched_governance_bindings_count=7 (2 specs + 2 tasks + 3 claims), got %d (specs=%v tasks=%v)",
			ws.TouchedGovernanceBindingsCount, ws.TouchedGovernanceSpecs, ws.TouchedGovernanceTasks)
	}

	pertEdges := make([]CodebaseDependencyEdge, 0, len(edges)-1)
	for _, e := range edges {
		if e.From == "a" && e.To == "b" {
			continue
		}
		pertEdges = append(pertEdges, e)
	}
	fullAfter := computeStratumMetrics(comps, pertEdges, "code_graph", false)
	if fullAfter.HHIIn == nil || target.Objectives.StructuralConcentration.AfterHHIIn == nil ||
		math.Abs(*fullAfter.HHIIn-*target.Objectives.StructuralConcentration.AfterHHIIn) > 1e-12 {
		t.Fatalf("HHIIn mismatch: fast=%v full=%v", target.Objectives.StructuralConcentration.AfterHHIIn, fullAfter.HHIIn)
	}
	wantMaxCB := 0.0
	for _, m := range fullAfter.Modules {
		if m.CBDir > wantMaxCB {
			wantMaxCB = m.CBDir
		}
	}
	if math.Abs(wantMaxCB-target.Objectives.StructuralConcentration.AfterMaxCBDir) > 1e-12 {
		t.Fatalf("MaxCBDir mismatch: fast=%v full=%v", target.Objectives.StructuralConcentration.AfterMaxCBDir, wantMaxCB)
	}

	res2, err := EvaluateArchitecturalDesignSpace(mesh, overlay, CodebaseDesignSpaceOptions{
		Stratum: "code_graph",
		CustomCandidates: []CounterfactualPerturbation{
			{Op: "omit_edge", From: "a", To: "b"},
		},
	})
	if err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if !reflect.DeepEqual(res.ParetoFrontierIDs, res2.ParetoFrontierIDs) || !reflect.DeepEqual(res.Candidates, res2.Candidates) {
		t.Fatalf("design space output is non-deterministic")
	}

	if _, err := EvaluateArchitecturalDesignSpace(mesh, overlay, CodebaseDesignSpaceOptions{
		CustomCandidates: []CounterfactualPerturbation{{Op: "add_synthetic_edge", From: "dep1", To: "dep2"}},
	}); !errors.Is(err, ErrInvalidCounterfactualOp) {
		t.Fatalf("expected ErrInvalidCounterfactualOp for additive op, got %v", err)
	}
	if _, err := EvaluateArchitecturalDesignSpace(mesh, overlay, CodebaseDesignSpaceOptions{
		CustomCandidates: []CounterfactualPerturbation{{Op: "omit_edge", From: "dep1", To: "dep2"}},
	}); !errors.Is(err, ErrCounterfactualTargetMissing) {
		t.Fatalf("expected ErrCounterfactualTargetMissing for absent edge, got %v", err)
	}
	nine := make([]CounterfactualEdgeRef, 9)
	for i := range nine {
		nine[i] = CounterfactualEdgeRef{From: "a", To: "b"}
	}
	if _, err := EvaluateArchitecturalDesignSpace(mesh, overlay, CodebaseDesignSpaceOptions{
		CustomCandidates: []CounterfactualPerturbation{{Op: "sever_cut_set", Edges: nine}},
	}); !errors.Is(err, ErrCounterfactualCutSetBounds) {
		t.Fatalf("expected ErrCounterfactualCutSetBounds for > 8 cut edges, got %v", err)
	}
	if _, err := EvaluateArchitecturalDesignSpace(mesh, overlay, CodebaseDesignSpaceOptions{
		Stratum:          "code_graph",
		CustomCandidates: []CounterfactualPerturbation{{Op: "omit_edge", From: "a", To: "b", Stratum: "full_graph"}},
	}); !errors.Is(err, ErrInvalidDesignSpaceRequest) {
		t.Fatalf("expected ErrInvalidDesignSpaceRequest for stratum mismatch, got %v", err)
	}
}

func TestSensitivitySpectrum_ClassificationsAndBounds(t *testing.T) {

	rebComps, rebEdges := makeTestMesh(
		[]string{"u", "v", "p", "s", "x1", "x2", "x3", "x4", "y1", "y2", "y3"},
		[][2]string{
			{"x1", "u"}, {"x2", "u"}, {"x3", "u"}, {"x4", "u"},
			{"x1", "y1"},
			{"u", "v"},
			{"p", "v"}, {"p", "s"},
			{"y1", "p"}, {"y2", "p"}, {"y3", "p"},
			{"v", "s"},
		},
	)
	rebMesh := CodebaseMeshResponse{
		Repository: "test/rebound",
		RepoScope:  "test/rebound",
		Revision:   CodebaseRevisionMeta{SHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", TreeSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		Components: rebComps,
		Edges:      rebEdges,
	}
	origComps, origEdges := deepCloneComponentsAndEdges(rebMesh.Components, rebMesh.Edges)

	spec, err := EvaluateSensitivitySpectrum(rebMesh, "code_graph")
	if err != nil {
		t.Fatalf("EvaluateSensitivitySpectrum failed: %v", err)
	}
	if spec.SchemaVersion != SensitivitySpectrumSchemaVersion ||
		spec.EpistemicClass != DesignSpaceEpistemicClass ||
		spec.MutatesRepository ||
		spec.ImpliesRuntimeCausality ||
		spec.ImpliesFailureProbability ||
		spec.ImpliesGovernanceApproval ||
		!strings.Contains(spec.SensitivityMagnitudeDisclosure, "NOT a failure probability") {
		t.Fatalf("sensitivity epistemic metadata invalid: %+v", spec)
	}

	foundRebound := false
	foundFragility := false
	for _, e := range spec.EdgeSensitivities {
		if e.SensitivityMagnitude < 0 || e.SensitivityMagnitude > 1.0+1e-9 {
			t.Fatalf("sensitivity_magnitude out of [0,1]: %+v", e)
		}
		if e.From == "u" && e.To == "v" {
			foundRebound = true
			if e.Classification != SensitivityClassReboundTrap || e.ExtraSplits != 0 || e.SDPCreatedByCascade != 1 || e.SDPEliminated != 1 || e.DeltaSDPNet != 0 {
				t.Fatalf("expected u->v to be rebound_trap (-1/+1, extra_splits=0), got %+v", e)
			}
		}
		if e.From == "x2" && e.To == "u" {
			foundFragility = true
			if e.Classification != SensitivityClassFragilityCliff || e.ExtraSplits != 1 {
				t.Fatalf("expected bridge x2->u to be fragility_cliff (extra_splits=1), got %+v", e)
			}
		}
	}
	if !foundRebound || !foundFragility {
		t.Fatalf("missing expected sensitivity entries: foundRebound=%v foundFragility=%v", foundRebound, foundFragility)
	}

	for i := 1; i < len(spec.EdgeSensitivities); i++ {
		prev, cur := spec.EdgeSensitivities[i-1], spec.EdgeSensitivities[i]
		if prev.From > cur.From || (prev.From == cur.From && prev.To >= cur.To) {
			t.Fatalf("edge sensitivities not deterministically sorted at index %d: %s->%s vs %s->%s", i, prev.From, prev.To, cur.From, cur.To)
		}
	}
	for i := 1; i < len(spec.ModuleSensitivities); i++ {
		if spec.ModuleSensitivities[i-1].ModuleID >= spec.ModuleSensitivities[i].ModuleID {
			t.Fatalf("module sensitivities not deterministically sorted at index %d", i)
		}
	}

	boundedSpec, err := EvaluateSensitivitySpectrumWithBounds(rebMesh, "code_graph", 3, 2)
	if err != nil {
		t.Fatalf("bounded spectrum failed: %v", err)
	}
	if boundedSpec.EvaluatedEdgesCount != 3 || !boundedSpec.EdgesTruncated || boundedSpec.EvaluatedModulesCount != 2 || !boundedSpec.ModulesTruncated {
		t.Fatalf("unexpected bounded truncation metadata: %+v", boundedSpec)
	}

	supComps, supEdges := makeTestMesh(
		[]string{"a", "u", "v", "s1", "s2", "x1", "x2", "x3"},
		[][2]string{
			{"x1", "a"}, {"x2", "a"}, {"x3", "a"},
			{"a", "u"}, {"a", "s1"},
			{"u", "v"},
			{"v", "s1"}, {"v", "s2"},
		},
	)
	supMesh := CodebaseMeshResponse{
		Repository: "test/superlinear",
		RepoScope:  "test/superlinear",
		Revision:   CodebaseRevisionMeta{SHA: "cccccccccccccccccccccccccccccccccccccccc", TreeSHA: "dddddddddddddddddddddddddddddddddddddddd"},
		Components: supComps,
		Edges:      supEdges,
	}
	supSpec, err := EvaluateSensitivitySpectrum(supMesh, "code_graph")
	if err != nil {
		t.Fatalf("superlinear spectrum failed: %v", err)
	}
	foundSuperLinear := false
	for _, e := range supSpec.EdgeSensitivities {
		if e.From == "u" && e.To == "v" {
			foundSuperLinear = true
			if e.Classification != SensitivityClassSuperLinearLeverage || e.DeltaSDPNet != -2 {
				t.Fatalf("expected u->v to be super_linear_leverage (delta_sdp_net=-2), got %+v", e)
			}
		}
	}
	if !foundSuperLinear {
		t.Fatalf("did not find u->v in superlinear spectrum")
	}

	if got := classifySensitivity(0, 0, false, -1, 0); got != SensitivityClassImprovement {
		t.Fatalf("expected improvement, got %s", got)
	}
	if got := classifySensitivity(0, 0, false, 0, 0); got != SensitivityClassNeutralOrLocal {
		t.Fatalf("expected neutral_or_local, got %s", got)
	}
	if got := classifySensitivity(0, 0, true, 0, -1); got != SensitivityClassReboundTrap {
		t.Fatalf("expected scc_split_detected without extra_splits to classify as rebound_trap, got %s", got)
	}

	if !reflect.DeepEqual(rebMesh.Components, origComps) || !reflect.DeepEqual(rebMesh.Edges, origEdges) {
		t.Fatalf("observed mesh was mutated by EvaluateSensitivitySpectrum")
	}
}

func TestDesignSpaceAndSensitivity_RealRepos_DactylAndService(t *testing.T) {
	ctx := context.Background()

	t.Run("dactyl", func(t *testing.T) {
		if _, err := os.Stat("testdata/checkouts/dactyl/.git"); err != nil {
			t.Skip("local testdata/checkouts/dactyl not present")
		}
		mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: "testdata/checkouts/dactyl", Rev: "HEAD"})
		if err != nil {
			t.Fatalf("dactyl BuildCodebaseMesh failed: %v", err)
		}
		origComps, origEdges := deepCloneComponentsAndEdges(mesh.Components, mesh.Edges)

		spec, err := ComputeSensitivitySpectrum(ctx, CodebaseSensitivityOptions{
			RepoRoot: "testdata/checkouts/dactyl",
			Rev:      "HEAD",
			Stratum:  "code_graph",
		})
		if err != nil {
			t.Fatalf("dactyl ComputeSensitivitySpectrum failed: %v", err)
		}
		if spec.EvaluatedEdgesCount == 0 || spec.EvaluatedEdgesCount > MaxSensitivityEdges || spec.EvaluatedModulesCount > MaxSensitivityModules {
			t.Fatalf("dactyl sensitivity bounds invalid: edges=%d mods=%d", spec.EvaluatedEdgesCount, spec.EvaluatedModulesCount)
		}

		ds, err := BuildArchitecturalDesignSpace(ctx, CodebaseDesignSpaceOptions{
			RepoRoot: "testdata/checkouts/dactyl",
			Rev:      "HEAD",
			Stratum:  "code_graph",
		})
		if err != nil {
			t.Fatalf("dactyl BuildArchitecturalDesignSpace failed: %v", err)
		}
		if ds.CandidateCount == 0 || ds.CandidateCount > MaxDesignSpaceCandidates {
			t.Fatalf("dactyl candidate count out of bounds: %d", ds.CandidateCount)
		}
		assertParetoOrderAndWitnessInvariants(t, ds.Candidates, ds.ParetoFrontierIDs, ds.SelectedObjectives)

		foundMFASCollapse := false
		foundReboundCascade := false
		foundFragilityCliff := false
		for _, e := range spec.EdgeSensitivities {
			if e.SDPCreatedByCascade > 0 && e.Classification == SensitivityClassReboundTrap {
				foundReboundCascade = true
			}
			if e.ExtraSplits > 0 && e.Classification == SensitivityClassFragilityCliff {
				foundFragilityCliff = true
			}
		}
		for _, m := range spec.ModuleSensitivities {
			if m.SDPCreatedByCascade > 0 && m.Classification == SensitivityClassReboundTrap {
				foundReboundCascade = true
			}
			if m.ExtraSplits > 0 && m.Classification == SensitivityClassFragilityCliff {
				foundFragilityCliff = true
			}
		}
		for _, c := range ds.Candidates {
			if c.Perturbation.Op == "sever_cut_set" && c.Objectives.DependencyCycles.DeltaSCCNodes < 0 {
				foundMFASCollapse = true
			}
			if c.Objectives.InterfaceStability.SDPCreatedByCascadeCount > 0 {
				foundReboundCascade = true
			}
			if c.ExtraSplits > 0 {
				foundFragilityCliff = true
			}
		}
		if !foundMFASCollapse {
			t.Fatalf("expected at least one MFAS sever_cut_set candidate collapsing SCC nodes in dactyl")
		}
		if !foundReboundCascade {
			t.Fatalf("expected at least one rebound trap (sdp_created_by_cascade > 0) detected on dactyl")
		}
		if !foundFragilityCliff {
			t.Fatalf("expected at least one fragility cliff (extra_splits > 0) detected on dactyl")
		}

		if _, err := EvaluateArchitecturalDesignSpace(mesh, nil, CodebaseDesignSpaceOptions{Stratum: "code_graph", MaxCandidates: 6}); err != nil {
			t.Fatalf("dactyl pure EvaluateArchitecturalDesignSpace failed: %v", err)
		}
		if !reflect.DeepEqual(mesh.Components, origComps) || !reflect.DeepEqual(mesh.Edges, origEdges) {
			t.Fatalf("dactyl observed mesh mutated")
		}

		t.Logf("dactyl: V=%d E=%d SCC_nodes=%d SDP=%d | candidates=%d frontier=%d fronts=%d | edge_summary=%+v mod_summary=%+v hazards=%d",
			ds.Baseline.V, ds.Baseline.EDir, ds.Baseline.SCCNodes, ds.Baseline.SDPViolations,
			ds.CandidateCount, len(ds.ParetoFrontierIDs), ds.ParetoFrontCount,
			spec.EdgeSummary, spec.ModuleSummary, len(ds.AmnionBrief.HazardFlags))
	})

	t.Run("service", func(t *testing.T) {
		if _, err := os.Stat("testdata/checkouts/service/.git"); err != nil {
			t.Skip("local testdata/checkouts/service not present")
		}
		mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: "testdata/checkouts/service", Rev: "HEAD"})
		if err != nil {
			t.Fatalf("service BuildCodebaseMesh failed: %v", err)
		}
		origComps, origEdges := deepCloneComponentsAndEdges(mesh.Components, mesh.Edges)

		spec, err := ComputeSensitivitySpectrum(ctx, CodebaseSensitivityOptions{
			RepoRoot: "testdata/checkouts/service",
			Rev:      "HEAD",
			Stratum:  "code_graph",
		})
		if err != nil {
			t.Fatalf("service ComputeSensitivitySpectrum failed: %v", err)
		}
		if spec.EvaluatedEdgesCount > MaxSensitivityEdges || spec.EvaluatedModulesCount > MaxSensitivityModules {
			t.Fatalf("service sensitivity exceeded caps: edges=%d mods=%d", spec.EvaluatedEdgesCount, spec.EvaluatedModulesCount)
		}

		ds, err := BuildArchitecturalDesignSpace(ctx, CodebaseDesignSpaceOptions{
			RepoRoot: "testdata/checkouts/service",
			Rev:      "HEAD",
			Stratum:  "code_graph",
		})
		if err != nil {
			t.Fatalf("service BuildArchitecturalDesignSpace failed: %v", err)
		}
		if ds.CandidateCount > MaxDesignSpaceCandidates {
			t.Fatalf("service candidates exceeded cap: %d", ds.CandidateCount)
		}
		assertParetoOrderAndWitnessInvariants(t, ds.Candidates, ds.ParetoFrontierIDs, ds.SelectedObjectives)

		foundServiceMFAS := false
		foundServiceFragility := spec.EdgeSummary.FragilityCliff+spec.ModuleSummary.FragilityCliff > 0
		for _, c := range ds.Candidates {
			if c.Perturbation.Op == "sever_cut_set" && c.Objectives.DependencyCycles.DeltaSCCNodes < 0 {
				foundServiceMFAS = true
			}
			if c.ExtraSplits > 0 {
				foundServiceFragility = true
			}
		}
		if ds.Baseline.SCCNodes > 0 && !foundServiceMFAS {
			t.Fatalf("expected MFAS sever_cut_set collapsing SCC nodes in service (baseline SCC_nodes=%d)", ds.Baseline.SCCNodes)
		}
		if !foundServiceFragility {
			t.Fatalf("expected fragility cliffs detected in service")
		}

		if _, err := EvaluateArchitecturalDesignSpace(mesh, nil, CodebaseDesignSpaceOptions{Stratum: "code_graph", MaxCandidates: 6}); err != nil {
			t.Fatalf("service pure EvaluateArchitecturalDesignSpace failed: %v", err)
		}
		if !reflect.DeepEqual(mesh.Components, origComps) || !reflect.DeepEqual(mesh.Edges, origEdges) {
			t.Fatalf("service observed mesh mutated")
		}

		t.Logf("service: V=%d E=%d SCC_nodes=%d SDP=%d | candidates=%d frontier=%d fronts=%d | edge_summary=%+v mod_summary=%+v hazards=%d",
			ds.Baseline.V, ds.Baseline.EDir, ds.Baseline.SCCNodes, ds.Baseline.SDPViolations,
			ds.CandidateCount, len(ds.ParetoFrontierIDs), ds.ParetoFrontCount,
			spec.EdgeSummary, spec.ModuleSummary, len(ds.AmnionBrief.HazardFlags))
	})
}
