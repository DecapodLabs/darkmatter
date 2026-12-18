package investigations

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

func floatPtr(v float64) *float64 { return &v }

func makeReasoningResult(repo, rev, tree, stratum string, ids []string, eDir, beta1, scc, sdp, verified, unproven, stale int) manifold.ReasoningResult {
	edges := make([]manifold.ReasoningInducedEdge, eDir)
	for i := 0; i < eDir; i++ {
		edges[i] = manifold.ReasoningInducedEdge{EdgeID: "e", EdgeKind: "import", Weight: 1}
	}
	return manifold.ReasoningResult{
		SchemaVersion:      manifold.ReasoningResultSchemaVersion,
		ReadOnly:           true,
		Repository:         repo,
		Rev:                rev,
		TreeSHA:            tree,
		Stratum:            stratum,
		ExprDigest:         strings.Repeat("a", 64),
		ResultIDs:          ids,
		ResultCount:        len(ids),
		TotalUniverseCount: 6,
		InducedEdges:       edges,
		InducedMetrics: manifold.ReasoningInducedMetrics{
			V:                  len(ids),
			EDir:               eDir,
			EUndir:             eDir,
			Beta0:              1,
			Beta1:              beta1,
			SCCsCount:          scc,
			SDPViolationsCount: sdp,
			MeanInstability:    floatPtr(0.5),
			HHIIn:              floatPtr(0.25),
		},
		FourRealityBreakdown: manifold.ReasoningFourRealityBreakdown{
			VerifiedCurrent:  verified,
			ObservedUnproven: unproven,
			ProvenStale:      stale,
		},
		AmnionInterpretation: manifold.ReasoningAmnionInterpretation{
			PlainEnglishQuestion: "Compare bounded spatial slice",
			SupportedSummary:     "Deterministic slice summary",
		},
	}
}

func TestComparativeExperimentDeterministicReplayAndDiffDigests(t *testing.T) {
	rev1 := strings.Repeat("1", 40)
	tree1 := strings.Repeat("a", 40)

	spec := ComparativeExperimentSpec{
		Title: "Core coupling vs cycle reduction",
		Notes: "Deterministic 3-arm structural comparison",
		Arms: []ExperimentArmInput{
			{
				ArmID:      "baseline",
				Label:      "Observed core",
				Repository: "alpha",
				Rev:        rev1,
				Stratum:    "code_graph",
				Assumption: "Observed baseline slice",
				Expr:       manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/core", "src/api", "src/worker"}},
			},
			{
				ArmID:      "variant-pruned",
				Label:      "Without worker",
				Repository: "alpha",
				Rev:        rev1,
				Stratum:    "code_graph",
				Assumption: "Exclude worker boundary",
				Expr:       manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/core", "src/api"}},
			},
			{
				ArmID:      "variant-expanded",
				Label:      "With adapter",
				Repository: "alpha",
				Rev:        rev1,
				Stratum:    "code_graph",
				Assumption: "Include adapter coupling",
				Expr:       manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/core", "src/api", "src/worker", "src/adapter"}},
			},
		},
	}

	evalFn := func(arm ExperimentArmInput) (ArmEvalOutput, error) {
		switch arm.ArmID {
		case "baseline":
			return ArmEvalOutput{
				Result:         makeReasoningResult("alpha", rev1, tree1, "code_graph", []string{"alpha::src/core", "alpha::src/api", "alpha::src/worker"}, 4, 1, 1, 1, 1, 2, 0),
				CurrentHeadRev: rev1,
			}, nil
		case "variant-pruned":
			return ArmEvalOutput{
				Result:         makeReasoningResult("alpha", rev1, tree1, "code_graph", []string{"alpha::src/core", "alpha::src/api"}, 1, 0, 0, 0, 2, 0, 0),
				CurrentHeadRev: rev1,
			}, nil
		default:
			return ArmEvalOutput{
				Result:         makeReasoningResult("alpha", rev1, tree1, "code_graph", []string{"alpha::src/core", "alpha::src/api", "alpha::src/worker", "alpha::src/adapter"}, 7, 2, 1, 2, 1, 3, 0),
				CurrentHeadRev: rev1,
			}, nil
		}
	}

	runA, err := EvaluateComparativeExperiment(spec, evalFn)
	if err != nil {
		t.Fatalf("EvaluateComparativeExperiment runA: %v", err)
	}
	runB, err := EvaluateComparativeExperiment(spec, evalFn)
	if err != nil {
		t.Fatalf("EvaluateComparativeExperiment runB: %v", err)
	}

	rawA, _ := json.Marshal(runA)
	rawB, _ := json.Marshal(runB)
	if string(rawA) != string(rawB) {
		t.Fatalf("expected byte-identical deterministic replay:\nA=%s\nB=%s", string(rawA), string(rawB))
	}

	if runA.SchemaVersion != ComparativeExperimentSchemaVersion {
		t.Fatalf("unexpected schema_version %q", runA.SchemaVersion)
	}
	if !runA.ReadOnly || !runA.AtomicGlobalSnapshot || runA.CrossRepo || runA.AnyStaleAgainstHead {
		t.Fatalf("unexpected snapshot flags: readOnly=%v atomic=%v crossRepo=%v stale=%v", runA.ReadOnly, runA.AtomicGlobalSnapshot, runA.CrossRepo, runA.AnyStaleAgainstHead)
	}
	if len(runA.BaselineDigest) != 64 || len(runA.VariantDigest) != 64 || len(runA.DeltaDigest) != 64 || len(runA.ExperimentDigest) != 64 {
		t.Fatalf("expected 64-char SHA-256 digests, got base=%q var=%q delta=%q exp=%q", runA.BaselineDigest, runA.VariantDigest, runA.DeltaDigest, runA.ExperimentDigest)
	}
	if len(runA.Comparisons) != 2 {
		t.Fatalf("expected 2 comparisons, got %d", len(runA.Comparisons))
	}

	c0 := runA.Comparisons[0]
	if c0.OnlyBaselineCount+c0.SharedCount != runA.Arms[0].ResultCount {
		t.Fatalf("baseline constituent conservation violated: %d+%d != %d", c0.OnlyBaselineCount, c0.SharedCount, runA.Arms[0].ResultCount)
	}
	if c0.OnlyVariantCount+c0.SharedCount != runA.Arms[1].ResultCount {
		t.Fatalf("variant constituent conservation violated: %d+%d != %d", c0.OnlyVariantCount, c0.SharedCount, runA.Arms[1].ResultCount)
	}
	if c0.MetricDelta.DeltaEDir != -3 || c0.MetricDelta.DeltaBeta1 != -1 || c0.MetricDelta.DeltaSDPViolationsCount != -1 {
		t.Fatalf("unexpected metric delta on variant-pruned: %+v", c0.MetricDelta)
	}
	if !c0.ExplanatoryValue {
		t.Fatalf("expected explanatory_value=true on divergent variant")
	}

	if len(runA.ParetoFrontier) != 1 || runA.ParetoFrontier[0] != "variant-pruned" {
		t.Fatalf("expected Pareto frontier [variant-pruned], got %v", runA.ParetoFrontier)
	}
	if runA.Arms[1].ParetoRank != 1 || !runA.Arms[1].ParetoOptimal {
		t.Fatalf("expected variant-pruned ParetoRank=1 optimal, got %+v", runA.Arms[1])
	}
	if runA.Arms[0].ParetoRank != 2 || runA.Arms[2].ParetoRank != 3 {
		t.Fatalf("expected baseline rank 2 and expanded rank 3, got %d and %d", runA.Arms[0].ParetoRank, runA.Arms[2].ParetoRank)
	}
	if len(runA.SensitivityRanking) != 2 || runA.SensitivityRanking[0].Rank != 1 || runA.SensitivityRanking[1].Rank != 2 {
		t.Fatalf("unexpected sensitivity ranking: %+v", runA.SensitivityRanking)
	}
}

func TestComparativeExperimentParetoFrontPeelingAndObjectiveRelativity(t *testing.T) {
	rev1 := strings.Repeat("2", 40)
	tree1 := strings.Repeat("b", 40)

	makeSpec := func(objectives []string) ComparativeExperimentSpec {
		return ComparativeExperimentSpec{
			Title:      "Objective relativity check",
			Objectives: objectives,
			Arms: []ExperimentArmInput{
				{ArmID: "arm-a", Repository: "alpha", Rev: rev1, Stratum: "code_graph", Expr: manifold.ReasoningExpr{Op: "entity", IDs: []string{"a"}}},
				{ArmID: "arm-b", Repository: "alpha", Rev: rev1, Stratum: "code_graph", Expr: manifold.ReasoningExpr{Op: "entity", IDs: []string{"b"}}},
				{ArmID: "arm-c", Repository: "alpha", Rev: rev1, Stratum: "code_graph", Expr: manifold.ReasoningExpr{Op: "entity", IDs: []string{"c"}}},
			},
		}
	}

	evalFn := func(arm ExperimentArmInput) (ArmEvalOutput, error) {
		switch arm.ArmID {
		case "arm-a":

			return ArmEvalOutput{Result: makeReasoningResult("alpha", rev1, tree1, "code_graph", []string{"alpha::a"}, 1, 0, 0, 0, 0, 3, 0), CurrentHeadRev: rev1}, nil
		case "arm-b":

			return ArmEvalOutput{Result: makeReasoningResult("alpha", rev1, tree1, "code_graph", []string{"alpha::b"}, 4, 0, 0, 0, 1, 0, 0), CurrentHeadRev: rev1}, nil
		default:

			return ArmEvalOutput{Result: makeReasoningResult("alpha", rev1, tree1, "code_graph", []string{"alpha::c"}, 2, 0, 0, 0, 0, 3, 0), CurrentHeadRev: rev1}, nil
		}
	}

	resTwoObj, err := EvaluateComparativeExperiment(makeSpec([]string{"coupling_edges", "unproven_exposure"}), evalFn)
	if err != nil {
		t.Fatalf("two-objective eval: %v", err)
	}
	if strings.Join(resTwoObj.ParetoFrontier, ",") != "arm-a,arm-b" {
		t.Fatalf("expected Pareto frontier [arm-a,arm-b], got %v", resTwoObj.ParetoFrontier)
	}
	if resTwoObj.Arms[2].ParetoRank != 2 || strings.Join(resTwoObj.Arms[2].DominatedBy, ",") != "arm-a" {
		t.Fatalf("expected arm-c dominated by [arm-a], got rank=%d dom=%v", resTwoObj.Arms[2].ParetoRank, resTwoObj.Arms[2].DominatedBy)
	}

	resOneObj, err := EvaluateComparativeExperiment(makeSpec([]string{"coupling_edges"}), evalFn)
	if err != nil {
		t.Fatalf("one-objective eval: %v", err)
	}
	if strings.Join(resOneObj.ParetoFrontier, ",") != "arm-a" {
		t.Fatalf("expected Pareto frontier to shift to [arm-a] under coupling_edges only, got %v", resOneObj.ParetoFrontier)
	}
	if resOneObj.ExperimentDigest == resTwoObj.ExperimentDigest {
		t.Fatalf("changing objective vector must change experiment_digest")
	}
}

func TestComparativeExperimentStaleAgainstHeadCrossRepoAndExplanatoryValue(t *testing.T) {
	revOld := strings.Repeat("1", 40)
	revHead := strings.Repeat("9", 40)
	treeOld := strings.Repeat("a", 40)

	spec := ComparativeExperimentSpec{
		Title: "Stale historical vs live cross-repo experiment",
		Arms: []ExperimentArmInput{
			{
				ArmID:      "hist-alpha",
				Repository: "alpha",
				Rev:        revOld,
				Stratum:    "code_graph",
				Expr:       manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/core"}},
			},
			{
				ArmID:      "same-alpha",
				Repository: "alpha",
				Rev:        revOld,
				Stratum:    "code_graph",
				Expr:       manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/core"}},
			},
			{
				ArmID:      "live-beta",
				Repository: "beta",
				Rev:        revHead,
				Stratum:    "code_graph",
				Expr:       manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/core"}},
			},
		},
	}

	evalFn := func(arm ExperimentArmInput) (ArmEvalOutput, error) {
		if arm.Repository == "alpha" {
			return ArmEvalOutput{
				Result:         makeReasoningResult("alpha", revOld, treeOld, "code_graph", []string{"alpha::src/core"}, 2, 0, 0, 0, 1, 0, 0),
				CurrentHeadRev: revHead,
			}, nil
		}
		return ArmEvalOutput{
			Result:         makeReasoningResult("beta", revHead, strings.Repeat("c", 40), "code_graph", []string{"beta::src/core"}, 2, 0, 0, 0, 1, 0, 0),
			CurrentHeadRev: revHead,
		}, nil
	}

	res, err := EvaluateComparativeExperiment(spec, evalFn)
	if err != nil {
		t.Fatalf("EvaluateComparativeExperiment: %v", err)
	}
	if !res.CrossRepo || res.AtomicGlobalSnapshot {
		t.Fatalf("expected CrossRepo=true and AtomicGlobalSnapshot=false, got cross=%v atomic=%v", res.CrossRepo, res.AtomicGlobalSnapshot)
	}
	if !res.AnyStaleAgainstHead || strings.Join(res.StaleArmIDs, ",") != "hist-alpha,same-alpha" {
		t.Fatalf("expected stale arms [hist-alpha,same-alpha], got any=%v ids=%v", res.AnyStaleAgainstHead, res.StaleArmIDs)
	}
	if res.Arms[0].Rev != revOld || res.Arms[0].FreshnessStatus != "stale_against_head" || !res.Arms[0].StaleAgainstHead {
		t.Fatalf("expected arm 0 to retain pinned revOld with stale_against_head, got %+v", res.Arms[0])
	}
	if res.Arms[2].FreshnessStatus != "current_at_head" || res.Arms[2].StaleAgainstHead {
		t.Fatalf("expected arm 2 current_at_head, got %+v", res.Arms[2])
	}
	if res.Comparisons[0].ExplanatoryValue {
		t.Fatalf("expected identical variant same-alpha to report explanatory_value=false")
	}

	foundKinds := map[string]bool{}
	for _, b := range res.EpistemicBoundaries {
		foundKinds[b.Kind] = true
	}
	for _, required := range []string{"metric_relativity", "non_causal_boundary", "stale_against_head", "non_atomic_snapshot", "no_explanatory_delta"} {
		if !foundKinds[required] {
			t.Fatalf("expected epistemic boundary %q, got %+v", required, res.EpistemicBoundaries)
		}
	}
}

func TestComparativeExperimentFailClosedValidation(t *testing.T) {
	validExpr := manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/core"}}
	validArm := func(id, repo, stratum string, expr manifold.ReasoningExpr) ExperimentArmInput {
		return ExperimentArmInput{ArmID: id, Repository: repo, Rev: "HEAD", Stratum: stratum, Expr: expr}
	}

	deep := validExpr
	for i := 0; i < manifold.ReasoningMaxDepth+2; i++ {
		c := deep
		deep = manifold.ReasoningExpr{Op: "decompose", Axis: "layer", Child: &c}
	}

	tooMany := make([]ExperimentArmInput, MaxExperimentArms+1)
	for i := range tooMany {
		tooMany[i] = validArm("arm-"+string(rune('a'+i)), "alpha", "code_graph", validExpr)
	}

	cases := []struct {
		name    string
		spec    ComparativeExperimentSpec
		wantErr error
	}{
		{
			name: "fewer_than_two_arms",
			spec: ComparativeExperimentSpec{
				Title: "Single arm",
				Arms:  []ExperimentArmInput{validArm("a", "alpha", "code_graph", validExpr)},
			},
			wantErr: ErrInvalidExperiment,
		},
		{
			name: "more_than_max_arms",
			spec: ComparativeExperimentSpec{
				Title: "Nine arms",
				Arms:  tooMany,
			},
			wantErr: ErrInvalidExperiment,
		},
		{
			name: "duplicate_arm_id",
			spec: ComparativeExperimentSpec{
				Title: "Dup arm",
				Arms: []ExperimentArmInput{
					validArm("dup", "alpha", "code_graph", validExpr),
					validArm("dup", "alpha", "code_graph", validExpr),
				},
			},
			wantErr: ErrInvalidExperiment,
		},
		{
			name: "disallowed_operator",
			spec: ComparativeExperimentSpec{
				Title: "Shell op",
				Arms: []ExperimentArmInput{
					validArm("base", "alpha", "code_graph", validExpr),
					validArm("bad", "alpha", "code_graph", manifold.ReasoningExpr{Op: "exec_shell"}),
				},
			},
			wantErr: ErrInvalidExperiment,
		},
		{
			name: "unbounded_ast_depth",
			spec: ComparativeExperimentSpec{
				Title: "Too deep",
				Arms: []ExperimentArmInput{
					validArm("base", "alpha", "code_graph", validExpr),
					validArm("deep", "alpha", "code_graph", deep),
				},
			},
			wantErr: ErrInvalidExperiment,
		},
		{
			name: "incompatible_strata",
			spec: ComparativeExperimentSpec{
				Title: "Mixed strata",
				Arms: []ExperimentArmInput{
					validArm("base", "alpha", "code_graph", validExpr),
					validArm("full", "alpha", "full_graph", validExpr),
				},
			},
			wantErr: ErrIncompatibleComparison,
		},
		{
			name: "out_of_scope_repo_path",
			spec: ComparativeExperimentSpec{
				Title: "Path traversal repo",
				Arms: []ExperimentArmInput{
					validArm("base", "alpha", "code_graph", validExpr),
					validArm("escape", "../../etc/passwd", "code_graph", validExpr),
				},
			},
			wantErr: ErrInvalidExperiment,
		},
		{
			name: "unknown_objective",
			spec: ComparativeExperimentSpec{
				Title:      "Unknown objective",
				Objectives: []string{"speculative_runtime_failure_risk"},
				Arms: []ExperimentArmInput{
					validArm("base", "alpha", "code_graph", validExpr),
					validArm("var", "alpha", "code_graph", validExpr),
				},
			},
			wantErr: ErrInvalidExperiment,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.spec
			err := ValidateExperimentSpec(&s)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("case %s: expected %v, got %v", tc.name, tc.wantErr, err)
			}
		})
	}
}

func TestStoreSaveGetListDeleteExperimentsAndIsolation(t *testing.T) {
	base := t.TempDir()
	stateDir := filepath.Join(base, "dm-state", "investigations")
	observedRepo := filepath.Join(base, "observed-repo")
	if err := os.MkdirAll(filepath.Join(observedRepo, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir observed repo: %v", err)
	}

	store, err := NewStore(stateDir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	rev1 := strings.Repeat("1", 40)
	tree1 := strings.Repeat("a", 40)
	spec := ComparativeExperimentSpec{
		ExperimentID: "exp-roundtrip-01",
		Title:        "Saved experiment roundtrip",
		Arms: []ExperimentArmInput{
			{ArmID: "base", Repository: "alpha", Rev: rev1, Stratum: "code_graph", Expr: manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/core"}}},
			{ArmID: "var", Repository: "alpha", Rev: rev1, Stratum: "code_graph", Expr: manifold.ReasoningExpr{Op: "entity", IDs: []string{"src/api"}}},
		},
	}
	res, err := EvaluateComparativeExperiment(spec, func(arm ExperimentArmInput) (ArmEvalOutput, error) {
		if arm.ArmID == "base" {
			return ArmEvalOutput{Result: makeReasoningResult("alpha", rev1, tree1, "code_graph", []string{"alpha::src/core"}, 1, 0, 0, 0, 1, 0, 0), CurrentHeadRev: rev1}, nil
		}
		return ArmEvalOutput{Result: makeReasoningResult("alpha", rev1, tree1, "code_graph", []string{"alpha::src/api"}, 2, 1, 1, 0, 0, 1, 0), CurrentHeadRev: rev1}, nil
	})
	if err != nil {
		t.Fatalf("EvaluateComparativeExperiment: %v", err)
	}

	saved, created, err := store.SaveExperiment(SavedExperiment{
		ExperimentID: "exp-roundtrip-01",
		Spec:         spec,
		Result:       res,
	})
	if err != nil || !created || saved.Version != 1 {
		t.Fatalf("SaveExperiment v1: created=%v ver=%d err=%v", created, saved.Version, err)
	}

	saved2, created2, err := store.SaveExperiment(SavedExperiment{
		ExperimentID: "exp-roundtrip-01",
		Spec:         spec,
		Result:       res,
	})
	if err != nil || created2 || saved2.Version != 2 || saved2.CreatedAt != saved.CreatedAt {
		t.Fatalf("SaveExperiment v2: created=%v ver=%d createdAt=%q vs %q err=%v", created2, saved2.Version, saved2.CreatedAt, saved.CreatedAt, err)
	}

	expDirInfo, err := os.Stat(filepath.Join(stateDir, "experiments"))
	if err != nil || expDirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("expected experiments dir perm 0700, got info=%v err=%v", expDirInfo, err)
	}
	expFileInfo, err := os.Stat(filepath.Join(stateDir, "experiments", "exp-roundtrip-01.json"))
	if err != nil || expFileInfo.Mode().Perm() != 0o600 {
		t.Fatalf("expected experiment file perm 0600, got info=%v err=%v", expFileInfo, err)
	}
	if invList, err := store.List(""); err != nil || len(invList) != 0 {
		t.Fatalf("experiments must not leak into investigations List(): len=%d err=%v", len(invList), err)
	}

	got, err := store.GetExperiment("exp-roundtrip-01")
	if err != nil || got.RecordedDelta != res.DeltaDigest {
		t.Fatalf("GetExperiment mismatch: got=%+v err=%v", got, err)
	}
	listAlpha, err := store.ListExperiments("alpha")
	if err != nil || len(listAlpha) != 1 {
		t.Fatalf("ListExperiments(alpha): len=%d err=%v", len(listAlpha), err)
	}
	listOther, err := store.ListExperiments("other")
	if err != nil || len(listOther) != 0 {
		t.Fatalf("ListExperiments(other): len=%d err=%v", len(listOther), err)
	}

	if _, err := store.GetExperiment("../escape"); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("expected ErrInvalidID on traversal, got %v", err)
	}
	if err := store.DeleteExperiment("exp-roundtrip-01"); err != nil {
		t.Fatalf("DeleteExperiment: %v", err)
	}
	if _, err := store.GetExperiment("exp-roundtrip-01"); !errors.Is(err, ErrExperimentNotFound) {
		t.Fatalf("expected ErrExperimentNotFound after delete, got %v", err)
	}

	entries, err := os.ReadDir(observedRepo)
	if err != nil || len(entries) != 1 || entries[0].Name() != ".git" {
		t.Fatalf("observed repo mutated: entries=%v err=%v", entries, err)
	}
}
