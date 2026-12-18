package manifold

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestProgramValidation_BoundsCyclesAndStaticTypes(t *testing.T) {

	if _, err := ValidateAndTypeCheckProgram(ReasoningProgram{Stages: nil}); !errors.Is(err, ErrInvalidProgram) {
		t.Fatalf("expected ErrInvalidProgram for empty stages, got %v", err)
	}
	nine := make([]ProgramStage, 9)
	for i := range nine {
		nine[i] = ProgramStage{ID: "step_" + string(rune('a'+i)), Kind: "expr", Expr: &ProgramExpr{Op: "entity", IDs: []string{"a"}}}
	}
	if _, err := ValidateAndTypeCheckProgram(ReasoningProgram{Stages: nine}); !errors.Is(err, ErrInvalidProgram) {
		t.Fatalf("expected ErrInvalidProgram for 9 stages, got %v", err)
	}

	badID := ReasoningProgram{Stages: []ProgramStage{
		{ID: "Bad-Stage", Kind: "expr", Expr: &ProgramExpr{Op: "entity", IDs: []string{"a"}}},
	}}
	if _, err := ValidateAndTypeCheckProgram(badID); !errors.Is(err, ErrInvalidProgram) {
		t.Fatalf("expected ErrInvalidProgram for invalid stage id, got %v", err)
	}

	cyclic := ReasoningProgram{Stages: []ProgramStage{
		{ID: "step_1", Kind: "expr", Expr: &ProgramExpr{Op: "stage_ref", StageID: "step_2"}},
		{ID: "step_2", Kind: "expr", Expr: &ProgramExpr{Op: "stage_ref", StageID: "step_1"}},
	}}
	if _, err := ValidateAndTypeCheckProgram(cyclic); !errors.Is(err, ErrProgramCycle) {
		t.Fatalf("expected ErrProgramCycle, got %v", err)
	}

	mixedStratum := ReasoningProgram{Stages: []ProgramStage{
		{ID: "step_1", Kind: "expr", Stratum: "code_graph", Expr: &ProgramExpr{Op: "entity", IDs: []string{"a"}}},
		{ID: "step_2", Kind: "expr", Stratum: "full_graph", Expr: &ProgramExpr{Op: "entity", IDs: []string{"b"}}},
		{ID: "step_3", Kind: "expr", Expr: &ProgramExpr{
			Op: "intersect",
			Children: []ProgramExpr{
				{Op: "stage_ref", StageID: "step_1"},
				{Op: "stage_ref", StageID: "step_2"},
			},
		}},
	}}
	if _, err := ValidateAndTypeCheckProgram(mixedStratum); !errors.Is(err, ErrProgramStratumMismatch) {
		t.Fatalf("expected ErrProgramStratumMismatch, got %v", err)
	}

	directCF := ReasoningProgram{Stages: []ProgramStage{
		{ID: "step_1", Kind: "counterfactual", Perturbation: &CounterfactualPerturbation{Op: "omit_edge", From: "a", To: "b"}},
		{ID: "step_2", Kind: "expr", Expr: &ProgramExpr{
			Op: "intersect",
			Children: []ProgramExpr{
				{Op: "stage_ref", StageID: "step_1"},
				{Op: "entity", IDs: []string{"a"}},
			},
		}},
	}}
	if _, err := ValidateAndTypeCheckProgram(directCF); !errors.Is(err, ErrProgramTypeMismatch) {
		t.Fatalf("expected ErrProgramTypeMismatch for direct CounterfactualDelta in intersect, got %v", err)
	}

	bigChildren := make([]ProgramExpr, 32)
	for i := range bigChildren {
		bigChildren[i] = ProgramExpr{Op: "entity", IDs: []string{"a"}}
	}
	overBudget := ReasoningProgram{Stages: []ProgramStage{
		{ID: "step_1", Kind: "expr", Expr: &ProgramExpr{Op: "union", Children: bigChildren}},
	}}
	if _, err := ValidateAndTypeCheckProgram(overBudget); !errors.Is(err, ErrInvalidProgram) {
		t.Fatalf("expected ErrInvalidProgram for >32 AST nodes, got %v", err)
	}
}

func TestProgramEvaluation_MultiStageDAGAmnionAndDrift(t *testing.T) {
	comps, edges := makeTestMesh(
		[]string{"a", "b", "c", "d"},
		[][2]string{{"a", "b"}, {"b", "c"}, {"c", "a"}, {"c", "d"}},
	)
	mesh1 := CodebaseMeshResponse{
		Repository: "test/dag",
		RepoScope:  "test/dag",
		Revision:   CodebaseRevisionMeta{SHA: "1111111111111111111111111111111111111111", TreeSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Components: comps,
		Edges:      edges,
		Coverage:   CodebaseCoverageDisclosure{TotalTreeEntries: 10, AnalyzedSourceFiles: 8},
	}
	metrics1 := ComputeQuantitativeMetrics(mesh1, nil, nil)

	prog := ReasoningProgram{
		Title:   "4-Stage MFAS Counterfactual Narrowing",
		Stratum: "code_graph",
		Stages: []ProgramStage{
			{
				ID:       "step_1",
				Label:    "Find exact MFAS endpoints",
				Kind:     "surgical",
				Surgical: &ProgramSurgicalSpec{Mode: "mfas", MaxK: 4},
			},
			{
				ID:           "step_2",
				Label:        "Omit back-edge c -> a on copy",
				Kind:         "counterfactual",
				Perturbation: &CounterfactualPerturbation{Op: "omit_edge", From: "c", To: "a"},
			},
			{
				ID:     "step_3",
				Label:  "Explicitly narrow freed_from_scc",
				Kind:   "narrow",
				Narrow: &ProgramNarrowSpec{StageID: "step_2", Field: "freed_from_scc"},
			},
			{
				ID:    "step_4",
				Label: "Intersect freed modules with observed_unproven",
				Kind:  "expr",
				Expr: &ProgramExpr{
					Op: "intersect",
					Children: []ProgramExpr{
						{Op: "stage_ref", StageID: "step_3"},
						{Op: "four_reality", State: "observed_unproven"},
					},
				},
			},
		},
	}

	res1, err := EvaluateReasoningProgram(mesh1, metrics1, nil, prog, nil)
	if err != nil {
		t.Fatalf("EvaluateReasoningProgram failed: %v", err)
	}
	res1Again, err := EvaluateReasoningProgram(mesh1, metrics1, nil, prog, nil)
	if err != nil {
		t.Fatalf("second EvaluateReasoningProgram failed: %v", err)
	}
	if res1.ProgramDigest != res1Again.ProgramDigest {
		t.Fatalf("program_digest not deterministic: %s vs %s", res1.ProgramDigest, res1Again.ProgramDigest)
	}
	if res1.StageCount != 4 || !res1.HasCounterfactual || res1.MutatesRepository {
		t.Fatalf("unexpected program metadata: %+v", res1)
	}

	s1, s2, s3, s4 := res1.Stages[0], res1.Stages[1], res1.Stages[2], res1.Stages[3]
	if s1.HypotheticalDerived || s1.EpistemicTag != "observed_committed" {
		t.Fatalf("step_1 should be observed_committed, got %+v", s1)
	}
	if s2.ValueType.Kind != ProgramStageTypeCounterfactual || s2.EpistemicTag != CounterfactualEpistemicClass {
		t.Fatalf("step_2 should be CounterfactualDelta, got %+v", s2)
	}
	if !s3.HypotheticalDerived || s3.EpistemicTag != "hypothetical_derived" || s3.ResultCount != 3 {
		t.Fatalf("step_3 should narrow 3 freed_from_scc modules as hypothetical_derived, got %+v", s3)
	}
	if !s4.HypotheticalDerived || s4.EpistemicTag != "hypothetical_derived" || s4.ResultCount != 3 {
		t.Fatalf("step_4 should inherit hypothetical_derived and yield 3 unproven modules, got %+v", s4)
	}
	for _, st := range res1.Stages {
		if len(st.StageResultDigest) != 64 {
			t.Fatalf("stage %s missing sha256 stage_result_digest: %q", st.ID, st.StageResultDigest)
		}
	}

	brief := res1.AmnionBrief
	if len(brief.StageLineageNarrative) != 4 {
		t.Fatalf("expected 4 narrative items, got %d", len(brief.StageLineageNarrative))
	}
	if len(brief.ObservedVsCounterfactualLedger) != 1 {
		t.Fatalf("expected 1 counterfactual ledger row, got %d", len(brief.ObservedVsCounterfactualLedger))
	}
	if brief.SuggestedIntent.ExecutesHypotheticals || brief.SuggestedIntent.SavedProgramIsApproval {
		t.Fatalf("suggested intent must never execute hypotheticals or claim approval: %+v", brief.SuggestedIntent)
	}
	if strings.Contains(brief.Headline+brief.UnprovenBottleneckAndMFAS.Summary+brief.SuggestedIntent.SummaryText, "\u2014") {
		t.Fatalf("Amnion brief must contain zero U+2014 em-dashes")
	}

	comps2, edges2 := makeTestMesh(
		[]string{"a", "b", "c", "d", "e"},
		[][2]string{{"a", "b"}, {"b", "c"}, {"c", "a"}, {"c", "d"}, {"a", "e"}, {"e", "a"}},
	)
	mesh2 := CodebaseMeshResponse{
		Repository: "test/dag",
		RepoScope:  "test/dag",
		Revision:   CodebaseRevisionMeta{SHA: "2222222222222222222222222222222222222222", TreeSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		Components: comps2,
		Edges:      edges2,
	}
	metrics2 := ComputeQuantitativeMetrics(mesh2, nil, nil)
	res2, err := EvaluateReasoningProgram(mesh2, metrics2, nil, prog, nil)
	if err != nil {
		t.Fatalf("EvaluateReasoningProgram on mesh2 failed: %v", err)
	}
	diffs, anyDrifted := ComputeStageDriftDiffs(res1, res2)
	if !anyDrifted || len(diffs) != 4 {
		t.Fatalf("expected drift across 4 stages, got anyDrifted=%v diffs=%+v", anyDrifted, diffs)
	}
	for _, d := range diffs {
		if !d.DeliberateReevaluation {
			t.Fatalf("stage drift diff must set deliberate_reevaluation=true: %+v", d)
		}
	}

	if _, err := ReevaluateProgramAtRev(context.Background(), "/nonexistent", prog, res1, "HEAD", ""); !errors.Is(err, ErrInvalidProgram) {
		t.Fatalf("expected ErrInvalidProgram rejecting HEAD in ReevaluateProgramAtRev, got %v", err)
	}
}

func TestProgramRealRepo_DecapodFourStageArticulationDAG(t *testing.T) {
	if _, err := os.Stat("testdata/checkouts/decapod/.git"); err != nil {
		t.Skip("local testdata/checkouts/decapod not present")
	}
	ctx := context.Background()
	prog := ReasoningProgram{
		Title:   "Decapod Articulation Fulcrum Investigation",
		Stratum: "code_graph",
		Stages: []ProgramStage{
			{
				ID:       "step_1",
				Label:    "Exact articulation points",
				Kind:     "surgical",
				Surgical: &ProgramSurgicalSpec{Mode: "articulation_points"},
			},
			{
				ID:           "step_2",
				Label:        "Isolate src/core on copy",
				Kind:         "counterfactual",
				Perturbation: &CounterfactualPerturbation{Op: "isolate_module", ModuleID: "src/core"},
			},
			{
				ID:     "step_3",
				Label:  "Narrow affected_modules",
				Kind:   "narrow",
				Narrow: &ProgramNarrowSpec{StageID: "step_2", Field: "affected_modules"},
			},
			{
				ID:    "step_4",
				Label: "Decompose affected modules by 4-Reality",
				Kind:  "expr",
				Expr: &ProgramExpr{
					Op:       "decompose",
					Axis:     "four_reality",
					Children: []ProgramExpr{{Op: "stage_ref", StageID: "step_3"}},
				},
			},
		},
	}
	res, err := BuildCodebaseProgram(ctx, CodebaseProgramOptions{
		RepoRoot: "testdata/checkouts/decapod",
		Rev:      "HEAD",
		Program:  prog,
	})
	if err != nil {
		t.Fatalf("BuildCodebaseProgram on decapod failed: %v", err)
	}
	if res.StageCount != 4 || !res.HasCounterfactual {
		t.Fatalf("unexpected decapod program result: %+v", res)
	}
	if len(res.AmnionBrief.UnprovenBottleneckAndMFAS.ZeroCBDirArticulationIDs) == 0 {
		t.Fatalf("expected zero-cb_dir articulation point (src/core) in decapod Amnion brief")
	}
	t.Logf("decapod 4-stage program digest=%s zero_cb_aps=%v step_2_extra_splits=%d",
		res.ProgramDigest[:12],
		res.AmnionBrief.UnprovenBottleneckAndMFAS.ZeroCBDirArticulationIDs,
		res.Stages[1].Counterfactual.Delta.ExtraComponentSplits)
}

func TestProgramDesignSpaceEval_CompositionTaintBoundsAndRevDrift(t *testing.T) {
	ResetCodebaseCaches()
	repoDir, rev1, rev2 := initTemporalDriftFixtureRepo(t)
	ctx := context.Background()

	badInputType := ReasoningProgram{
		Stratum: "code_graph",
		Stages: []ProgramStage{
			{ID: "step_1", Kind: "expr", Expr: &ProgramExpr{Op: "decompose", Axis: "layer", Children: []ProgramExpr{{Op: "entity", IDs: []string{"pkg/a"}}}}},
			{ID: "step_2", Kind: "design_space_eval", DesignSpaceEval: &ProgramDesignSpaceEvalSpec{StageID: "step_1"}},
		},
	}
	if _, err := ValidateAndTypeCheckProgram(badInputType); !errors.Is(err, ErrProgramTypeMismatch) {
		t.Fatalf("expected ErrProgramTypeMismatch feeding PartitionMap into design_space_eval, got %v", err)
	}

	badDirectUse := ReasoningProgram{
		Stratum: "code_graph",
		Stages: []ProgramStage{
			{ID: "step_1", Kind: "surgical", Surgical: &ProgramSurgicalSpec{Mode: "scc_core"}},
			{ID: "step_2", Kind: "design_space_eval", DesignSpaceEval: &ProgramDesignSpaceEvalSpec{StageID: "step_1"}},
			{ID: "step_3", Kind: "expr", Expr: &ProgramExpr{
				Op: "intersect",
				Children: []ProgramExpr{
					{Op: "stage_ref", StageID: "step_2"},
					{Op: "entity", IDs: []string{"pkg/a"}},
				},
			}},
		},
	}
	if _, err := ValidateAndTypeCheckProgram(badDirectUse); !errors.Is(err, ErrProgramTypeMismatch) {
		t.Fatalf("expected ErrProgramTypeMismatch using design_space_result directly in intersect, got %v", err)
	}

	badStratum := ReasoningProgram{
		Stratum: "code_graph",
		Stages: []ProgramStage{
			{ID: "step_1", Kind: "surgical", Stratum: "full_graph", Surgical: &ProgramSurgicalSpec{Mode: "scc_core"}},
			{ID: "step_2", Kind: "design_space_eval", Stratum: "code_graph", DesignSpaceEval: &ProgramDesignSpaceEvalSpec{StageID: "step_1"}},
		},
	}
	if _, err := ValidateAndTypeCheckProgram(badStratum); !errors.Is(err, ErrProgramStratumMismatch) {
		t.Fatalf("expected ErrProgramStratumMismatch mixing full_graph -> code_graph in design_space_eval, got %v", err)
	}

	badObjectives := ReasoningProgram{
		Stratum: "code_graph",
		Stages: []ProgramStage{
			{ID: "step_1", Kind: "expr", Expr: &ProgramExpr{Op: "scc_core"}},
			{ID: "step_2", Kind: "design_space_eval", DesignSpaceEval: &ProgramDesignSpaceEvalSpec{
				StageID:    "step_1",
				Objectives: []string{"after_scc_nodes"},
			}},
		},
	}
	if _, err := ValidateAndTypeCheckProgram(badObjectives); !errors.Is(err, ErrInvalidProgram) {
		t.Fatalf("expected ErrInvalidProgram for <2 objectives in design_space_eval, got %v", err)
	}

	prog := ReasoningProgram{
		Title:   "SCC Core Scoped Design-Space DAG",
		Stratum: "code_graph",
		Stages: []ProgramStage{
			{
				ID:    "step_1",
				Label: "Select SCC core modules",
				Kind:  "expr",
				Expr:  &ProgramExpr{Op: "filter_metric", Metric: "in_scc", Cmp: "=="},
			},
			{
				ID:    "step_2",
				Label: "Evaluate scoped Pareto design space",
				Kind:  "design_space_eval",
				DesignSpaceEval: &ProgramDesignSpaceEvalSpec{
					StageID:       "step_1",
					Objectives:    []string{"after_scc_nodes", "after_sdp_violations", "affected_modules_count"},
					MaxCandidates: 12,
				},
			},
			{
				ID:     "step_3",
				Label:  "Narrow frontier affected modules",
				Kind:   "narrow",
				Narrow: &ProgramNarrowSpec{StageID: "step_2", Field: "affected_modules"},
			},
			{
				ID:    "step_4",
				Label: "Intersect frontier affected modules with observed_unproven",
				Kind:  "expr",
				Expr: &ProgramExpr{
					Op: "intersect",
					Children: []ProgramExpr{
						{Op: "stage_ref", StageID: "step_3"},
						{Op: "four_reality", State: "observed_unproven"},
					},
				},
			},
		},
	}

	baseRes, err := BuildCodebaseProgram(ctx, CodebaseProgramOptions{
		RepoRoot: repoDir,
		Rev:      rev1,
		Program:  prog,
	})
	if err != nil {
		t.Fatalf("BuildCodebaseProgram at rev1 failed: %v", err)
	}
	if baseRes.StageCount != 4 || !baseRes.HasCounterfactual || baseRes.MutatesRepository {
		t.Fatalf("unexpected program result metadata: %+v", baseRes)
	}
	st1, st2, st3, st4 := baseRes.Stages[0], baseRes.Stages[1], baseRes.Stages[2], baseRes.Stages[3]
	if st1.HypotheticalDerived || st1.ResultCount < 4 {
		t.Fatalf("step_1 should be observed SCC core with >=4 modules at rev1, got %+v", st1)
	}
	if st2.ValueType.Kind != ProgramStageTypeDesignSpace || !st2.HypotheticalDerived || !st2.ValueType.HypotheticalDerived {
		t.Fatalf("step_2 must emit kind=design_space_result with hypothetical_derived=true, got %+v", st2.ValueType)
	}
	if st2.EpistemicTag != CounterfactualEpistemicClass || st2.DesignSpace == nil || st2.DesignSpace.CandidateCount == 0 || st2.ResultCount == 0 {
		t.Fatalf("step_2 missing evaluated design space or Rank-1 canonical result IDs: %+v", st2)
	}
	if !st3.HypotheticalDerived || st3.EpistemicTag != "hypothetical_derived" || st3.ResultCount == 0 {
		t.Fatalf("step_3 must propagate hypothetical_derived taint from design_space_eval, got %+v", st3)
	}
	if !st4.HypotheticalDerived || st4.EpistemicTag != "hypothetical_derived" || st4.ResultCount == 0 {
		t.Fatalf("step_4 must inherit hypothetical_derived taint, got %+v", st4)
	}
	if !strings.Contains(strings.Join(baseRes.AmnionBrief.ExplicitProofAndCoverageLimits, "\n"), "selected structural metrics") {
		t.Fatalf("program Amnion brief must disclose Pareto metric relativity when design_space_eval is present")
	}

	pinnedAgain, err := BuildCodebaseProgram(ctx, CodebaseProgramOptions{
		RepoRoot: repoDir,
		Rev:      rev1,
		Program:  prog,
	})
	if err != nil {
		t.Fatalf("second BuildCodebaseProgram at rev1 failed: %v", err)
	}
	_, pinnedDrifted := ComputeStageDriftDiffs(baseRes, pinnedAgain)
	if pinnedDrifted || baseRes.ProgramDigest != pinnedAgain.ProgramDigest {
		t.Fatalf("pinned replay at rev1 unexpectedly drifted")
	}

	reeval, err := ReevaluateProgramAtRev(ctx, repoDir, prog, baseRes, rev2, "")
	if err != nil {
		t.Fatalf("ReevaluateProgramAtRev at rev2 failed: %v", err)
	}
	if !reeval.DeliberateReevaluation || !reeval.AnyStageDrifted {
		t.Fatalf("expected deliberate reevaluation drift at rev2, got %+v", reeval)
	}
	var dsDiff StageDriftDiff
	foundDSDiff := false
	for _, d := range reeval.StageDiffs {
		if d.StageID == "step_2" {
			dsDiff = d
			foundDSDiff = true
		}
	}
	if !foundDSDiff || !dsDiff.Changed || len(dsDiff.AddedIDs) == 0 || len(dsDiff.RemovedIDs) == 0 {
		t.Fatalf("expected step_2 design_space_eval frontier drift (added & removed Rank-1 IDs) at rev2, got %+v", dsDiff)
	}
}
