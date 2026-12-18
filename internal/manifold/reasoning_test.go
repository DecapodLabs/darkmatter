package manifold

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func buildReasoningTestFixture() (CodebaseMeshResponse, QuantitativeMetricsResponse, *CodebaseOverlayResponse) {
	mesh := CodebaseMeshResponse{
		SchemaVersion: CodebaseMeshSchemaVersion,
		ReadOnly:      true,
		Repository:    "dactyl-fixture",
		RepoScope:     "local/dactyl-fixture",
		Revision: CodebaseRevisionMeta{
			SHA:      "abcdef1234567890abcdef1234567890abcdef12",
			ShortSHA: "abcdef12",
			TreeSHA:  "1111222233334444555566667777888899990000",
			IsHead:   true,
		},
		CompareRevision: &CodebaseRevisionMeta{
			SHA:      "0000111122223333444455556666777788889999",
			ShortSHA: "00001111",
		},
		Components: []CodebaseComponentNode{
			{CanonicalID: "dactyl::src/core", ID: "src/core", Path: "src/core", Name: "core", Layer: "domain", Language: "rust", SourceBytes: 18000, ChangeKind: "modified"},
			{CanonicalID: "dactyl::src/adapter", ID: "src/adapter", Path: "src/adapter", Name: "adapter", Layer: "interface", Language: "rust", SourceBytes: 11000, ChangeKind: "added"},
			{CanonicalID: "dactyl::src/error", ID: "src/error", Path: "src/error", Name: "error", Layer: "domain", Language: "rust", SourceBytes: 6400, ChangeKind: "unchanged"},
			{CanonicalID: "dactyl::src/cli", ID: "src/cli", Path: "src/cli", Name: "cli", Layer: "surface", Language: "rust", SourceBytes: 9200, ChangeKind: "unchanged"},
			{CanonicalID: "dactyl::src/cycle_a", ID: "src/cycle_a", Path: "src/cycle_a", Name: "cycle_a", Layer: "runtime", Language: "rust", SourceBytes: 4200, ChangeKind: "modified"},
			{CanonicalID: "dactyl::src/cycle_b", ID: "src/cycle_b", Path: "src/cycle_b", Name: "cycle_b", Layer: "runtime", Language: "rust", SourceBytes: 3800, ChangeKind: "unchanged"},
			{CanonicalID: "dactyl::src/solo", ID: "src/solo", Path: "src/solo", Name: "solo", Layer: "surface", Language: "go", SourceBytes: 1500, ChangeKind: "unchanged"},
			{CanonicalID: "dactyl::docs/spec", ID: "docs/spec", Path: "docs/spec", Name: "spec", Layer: "governance", Language: "markdown", SourceBytes: 2200, ChangeKind: "unchanged"},
			{CanonicalID: "dactyl::src/retired", ID: "src/retired", Path: "src/retired", Name: "retired", Layer: "surface", Language: "rust", SourceBytes: 900, ChangeKind: "removed"},
		},
		Edges: []CodebaseDependencyEdge{

			{EdgeID: "e1", FromCanonicalID: "dactyl::src/adapter", ToCanonicalID: "dactyl::src/core", From: "src/adapter", To: "src/core", EdgeKind: "import", Weight: 3, ChangeKind: "unchanged"},
			{EdgeID: "e2", FromCanonicalID: "dactyl::src/cli", ToCanonicalID: "dactyl::src/adapter", From: "src/cli", To: "src/adapter", EdgeKind: "import", Weight: 2, ChangeKind: "added"},
			{EdgeID: "e3", FromCanonicalID: "dactyl::src/cli", ToCanonicalID: "dactyl::src/core", From: "src/cli", To: "src/core", EdgeKind: "import", Weight: 1, ChangeKind: "unchanged"},
			{EdgeID: "e4", FromCanonicalID: "dactyl::src/core", ToCanonicalID: "dactyl::src/error", From: "src/core", To: "src/error", EdgeKind: "import", Weight: 2, ChangeKind: "unchanged"},

			{EdgeID: "e5", FromCanonicalID: "dactyl::src/cycle_a", ToCanonicalID: "dactyl::src/cycle_b", From: "src/cycle_a", To: "src/cycle_b", EdgeKind: "import", Weight: 1, ChangeKind: "unchanged"},
			{EdgeID: "e6", FromCanonicalID: "dactyl::src/cycle_b", ToCanonicalID: "dactyl::src/cycle_a", From: "src/cycle_b", To: "src/cycle_a", EdgeKind: "import", Weight: 1, ChangeKind: "unchanged"},
			{EdgeID: "e7", FromCanonicalID: "dactyl::src/cycle_a", ToCanonicalID: "dactyl::src/core", From: "src/cycle_a", To: "src/core", EdgeKind: "import", Weight: 1, ChangeKind: "unchanged"},

			{EdgeID: "e_spec", FromCanonicalID: "dactyl::docs/spec", ToCanonicalID: "dactyl::src/core", From: "docs/spec", To: "src/core", EdgeKind: "spec_ref", Weight: 1, ChangeKind: "unchanged"},
		},
		Coverage: CodebaseCoverageDisclosure{
			SupportedLanguages: []string{"rust", "go"},
			EdgeStatus:         "recorded",
		},
	}

	overlay := &CodebaseOverlayResponse{
		SchemaVersion: CodebaseOverlaySchemaVersion,
		Repository:    mesh.Repository,
		RevisionSHA:   mesh.Revision.SHA,
		IsCurrentHead: true,
		Status:        "current",
		Bindings: []CodebaseGovernanceBinding{
			{
				ComponentID:   "src/core",
				Status:        "current",
				RevisionSHA:   mesh.Revision.SHA,
				IntentSummary: "Core kernel invariant proof",
				ProofStatus:   "verified",
				ClaimsCount:   2,
				LinkedSpecs:   []string{".decapod/managed/specs/ARCHITECTURE.md"},
				LinkedTasks:   []string{"todo_core_kernel"},
			},
			{
				ComponentID:   "src/error",
				Status:        "stale",
				RevisionSHA:   "0000111122223333444455556666777788889999",
				IntentSummary: "Error taxonomy proof from baseline",
				ProofStatus:   "verified",
				ClaimsCount:   1,
				LinkedTasks:   []string{"todo_error_stale"},
			},
		},
	}

	metrics := ComputeQuantitativeMetrics(mesh, nil, overlay)
	return mesh, metrics, overlay
}

func TestReasoningAllSevenAtomsAndStratumBoundary(t *testing.T) {
	mesh, metrics, overlay := buildReasoningTestFixture()

	resEnt, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:  "entity",
		IDs: []string{"src/core", "dactyl::src/cli"},
	}, "code_graph")
	if err != nil {
		t.Fatalf("entity eval failed: %v", err)
	}
	wantEnt := []string{"dactyl::src/cli", "dactyl::src/core"}
	if !reflect.DeepEqual(resEnt.ResultIDs, wantEnt) {
		t.Fatalf("entity ids=%v, want %v", resEnt.ResultIDs, wantEnt)
	}

	resReg, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:    "region",
		Layer: "domain",
	}, "code_graph")
	if err != nil {
		t.Fatalf("region eval failed: %v", err)
	}
	wantReg := []string{"dactyl::src/core", "dactyl::src/error"}
	if !reflect.DeepEqual(resReg.ResultIDs, wantReg) {
		t.Fatalf("region ids=%v, want %v", resReg.ResultIDs, wantReg)
	}

	resNbCode, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:        "neighborhood",
		SeedIDs:   []string{"src/core"},
		Direction: "downstream",
		Hops:      2,
		Stratum:   "code_graph",
	}, "code_graph")
	if err != nil {
		t.Fatalf("neighborhood code_graph failed: %v", err)
	}
	wantNbCode := []string{"dactyl::src/adapter", "dactyl::src/cli", "dactyl::src/core", "dactyl::src/cycle_a", "dactyl::src/cycle_b"}
	if !reflect.DeepEqual(resNbCode.ResultIDs, wantNbCode) {
		t.Fatalf("neighborhood code_graph ids=%v, want %v", resNbCode.ResultIDs, wantNbCode)
	}

	resNbFull, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:        "neighborhood",
		SeedIDs:   []string{"src/core"},
		Direction: "downstream",
		Hops:      1,
		Stratum:   "full_graph",
	}, "full_graph")
	if err != nil {
		t.Fatalf("neighborhood full_graph failed: %v", err)
	}
	foundSpec := false
	for _, id := range resNbFull.ResultIDs {
		if id == "dactyl::docs/spec" {
			foundSpec = true
		}
	}
	if !foundSpec {
		t.Fatalf("full_graph neighborhood should include dactyl::docs/spec via spec_ref, got %v", resNbFull.ResultIDs)
	}

	resGov, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:            "governed_by",
		GovernanceRef: "any_bound",
	}, "code_graph")
	if err != nil {
		t.Fatalf("governed_by failed: %v", err)
	}
	wantGov := []string{"dactyl::src/core", "dactyl::src/error"}
	if !reflect.DeepEqual(resGov.ResultIDs, wantGov) {
		t.Fatalf("governed_by ids=%v, want %v", resGov.ResultIDs, wantGov)
	}

	resFR, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:    "four_reality",
		State: "verified_current",
	}, "code_graph")
	if err != nil {
		t.Fatalf("four_reality failed: %v", err)
	}
	if !reflect.DeepEqual(resFR.ResultIDs, []string{"dactyl::src/core"}) {
		t.Fatalf("four_reality verified_current ids=%v, want [dactyl::src/core]", resFR.ResultIDs)
	}

	resDelta, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:          "revision_delta",
		ChangeKinds: []string{"added", "modified"},
	}, "code_graph")
	if err != nil {
		t.Fatalf("revision_delta failed: %v", err)
	}
	wantDelta := []string{"dactyl::src/adapter", "dactyl::src/core", "dactyl::src/cycle_a"}
	if !reflect.DeepEqual(resDelta.ResultIDs, wantDelta) {
		t.Fatalf("revision_delta ids=%v, want %v", resDelta.ResultIDs, wantDelta)
	}

	one := 1.0
	resSCC, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:     "metric_filter",
		Metric: "in_scc",
		Cmp:    "==",
		Value:  &one,
	}, "code_graph")
	if err != nil {
		t.Fatalf("metric_filter in_scc failed: %v", err)
	}
	wantSCC := []string{"dactyl::src/cycle_a", "dactyl::src/cycle_b"}
	if !reflect.DeepEqual(resSCC.ResultIDs, wantSCC) {
		t.Fatalf("metric_filter in_scc ids=%v, want %v", resSCC.ResultIDs, wantSCC)
	}

	half := 0.5
	resInst, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:     "metric_filter",
		Metric: "instability",
		Cmp:    "<=",
		Value:  &half,
	}, "code_graph")
	if err != nil {
		t.Fatalf("metric_filter instability failed: %v", err)
	}
	for _, id := range resInst.ResultIDs {
		if id == "dactyl::src/solo" {
			t.Fatalf("null-never-zero violated: isolated src/solo matched instability <= 0.5")
		}
	}
}

func TestReasoningAllSixOperatorsAndSetAlgebraLaws(t *testing.T) {
	mesh, metrics, overlay := buildReasoningTestFixture()

	exprA := ReasoningExpr{Op: "region", Layer: "domain"}
	exprB := ReasoningExpr{Op: "revision_delta", ChangeKinds: []string{"added", "modified"}}
	exprC := ReasoningExpr{Op: "region", Layer: "runtime"}

	uAB, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{Op: "union", Children: []ReasoningExpr{exprA, exprB}}, "code_graph")
	if err != nil {
		t.Fatalf("union AB: %v", err)
	}
	uBA, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{Op: "union", Children: []ReasoningExpr{exprB, exprA}}, "code_graph")
	if err != nil {
		t.Fatalf("union BA: %v", err)
	}
	if !reflect.DeepEqual(uAB.ResultIDs, uBA.ResultIDs) {
		t.Fatalf("union commutativity failed: %v vs %v", uAB.ResultIDs, uBA.ResultIDs)
	}

	iAB, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{Op: "intersect", Children: []ReasoningExpr{exprA, exprB}}, "code_graph")
	if err != nil {
		t.Fatalf("intersect AB: %v", err)
	}
	iBA, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{Op: "intersect", Children: []ReasoningExpr{exprB, exprA}}, "code_graph")
	if err != nil {
		t.Fatalf("intersect BA: %v", err)
	}
	if !reflect.DeepEqual(iAB.ResultIDs, iBA.ResultIDs) || !reflect.DeepEqual(iAB.ResultIDs, []string{"dactyl::src/core"}) {
		t.Fatalf("intersect commutativity failed: %v vs %v", iAB.ResultIDs, iBA.ResultIDs)
	}

	assocL, _ := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op: "union",
		Children: []ReasoningExpr{
			{Op: "union", Children: []ReasoningExpr{exprA, exprB}},
			exprC,
		},
	}, "code_graph")
	assocR, _ := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op: "union",
		Children: []ReasoningExpr{
			exprA,
			{Op: "union", Children: []ReasoningExpr{exprB, exprC}},
		},
	}, "code_graph")
	if !reflect.DeepEqual(assocL.ResultIDs, assocR.ResultIDs) {
		t.Fatalf("union associativity failed: %v vs %v", assocL.ResultIDs, assocR.ResultIDs)
	}

	absorb, _ := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op: "intersect",
		Children: []ReasoningExpr{
			exprA,
			{Op: "union", Children: []ReasoningExpr{exprA, exprB}},
		},
	}, "code_graph")
	baseA, _ := EvaluateReasoningExpr(mesh, metrics, overlay, exprA, "code_graph")
	if !reflect.DeepEqual(absorb.ResultIDs, baseA.ResultIDs) {
		t.Fatalf("absorption law failed: %v vs %v", absorb.ResultIDs, baseA.ResultIDs)
	}

	univ := ReasoningExpr{Op: "metric_filter", Metric: "bytes", Cmp: ">=", Value: floatPtr(0)}
	dmLeft, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:       "difference",
		Children: []ReasoningExpr{univ, {Op: "union", Children: []ReasoningExpr{exprA, exprB}}},
	}, "code_graph")
	if err != nil {
		t.Fatalf("De Morgan left: %v", err)
	}
	dmRight, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op: "intersect",
		Children: []ReasoningExpr{
			{Op: "difference", Children: []ReasoningExpr{univ, exprA}},
			{Op: "difference", Children: []ReasoningExpr{univ, exprB}},
		},
	}, "code_graph")
	if err != nil {
		t.Fatalf("De Morgan right: %v", err)
	}
	if !reflect.DeepEqual(dmLeft.ResultIDs, dmRight.ResultIDs) {
		t.Fatalf("De Morgan law failed: %v vs %v", dmLeft.ResultIDs, dmRight.ResultIDs)
	}

	cmpRes, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:       "compare",
		Children: []ReasoningExpr{exprA, exprB},
	}, "code_graph")
	if err != nil {
		t.Fatalf("compare failed: %v", err)
	}
	if cmpRes.Venn == nil || cmpRes.Venn.Diff == nil {
		t.Fatalf("compare must emit venn and induced subgraph diff")
	}
	if !reflect.DeepEqual(cmpRes.Venn.OnlyLeft, []string{"dactyl::src/error"}) {
		t.Fatalf("compare only_left=%v", cmpRes.Venn.OnlyLeft)
	}
	if !reflect.DeepEqual(cmpRes.Venn.Both, []string{"dactyl::src/core"}) {
		t.Fatalf("compare both=%v", cmpRes.Venn.Both)
	}
	if !reflect.DeepEqual(cmpRes.Venn.OnlyRight, []string{"dactyl::src/adapter", "dactyl::src/cycle_a"}) {
		t.Fatalf("compare only_right=%v", cmpRes.Venn.OnlyRight)
	}

	projRes, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:       "project",
		Target:   "governance",
		Children: []ReasoningExpr{{Op: "entity", IDs: []string{"src/core", "src/adapter", "src/error"}}},
	}, "code_graph")
	if err != nil {
		t.Fatalf("project failed: %v", err)
	}
	if projRes.Projection == nil {
		t.Fatalf("project must return projection payload")
	}
	if len(projRes.Projection.ProjectionEdges) < 3 {
		t.Fatalf("expected >= 3 verified governance projection edges, got %d", len(projRes.Projection.ProjectionEdges))
	}
	if !reflect.DeepEqual(projRes.Projection.UnprojectedIDs, []string{"dactyl::src/adapter"}) {
		t.Fatalf("unprojected_ids=%v, want [dactyl::src/adapter]", projRes.Projection.UnprojectedIDs)
	}

	axes := []string{"layer", "scc_vs_acyclic", "four_reality", "instability_band", "language"}
	for _, axis := range axes {
		decRes, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
			Op:       "decompose",
			Axis:     axis,
			Children: []ReasoningExpr{univ},
		}, "code_graph")
		if err != nil {
			t.Fatalf("decompose axis %s failed: %v", axis, err)
		}
		seen := make(map[string]bool)
		sumLen := 0
		for _, p := range decRes.Partitions {
			sumLen += len(p.IDs)
			if p.Count != len(p.IDs) {
				t.Fatalf("axis %s partition %s count mismatch: %d vs %d", axis, p.Key, p.Count, len(p.IDs))
			}
			for _, id := range p.IDs {
				if seen[id] {
					t.Fatalf("axis %s duplicated constituent %s", axis, id)
				}
				seen[id] = true
			}
		}
		if sumLen != len(decRes.ResultIDs) {
			t.Fatalf("axis %s conservation violated: sum=%d != len(result_ids)=%d", axis, sumLen, len(decRes.ResultIDs))
		}
	}
}

func TestReasoningFailClosedBoundsAndDigestDeterminism(t *testing.T) {
	mesh, metrics, overlay := buildReasoningTestFixture()

	if _, _, err := ValidateReasoningExpr(ReasoningExpr{Op: "shell_exec"}); err == nil {
		t.Fatalf("expected fail-closed error for unknown op")
	}

	deep := ReasoningExpr{Op: "entity", IDs: []string{"src/core"}}
	for i := 0; i < 8; i++ {
		deep = ReasoningExpr{Op: "decompose", Axis: "layer", Children: []ReasoningExpr{deep}}
	}
	if _, _, err := ValidateReasoningExpr(deep); err == nil {
		t.Fatalf("expected fail-closed error for AST depth 9 > 8")
	}

	kids := make([]ReasoningExpr, 16)
	for i := range kids {
		kids[i] = ReasoningExpr{Op: "entity", IDs: []string{"src/core"}}
	}
	tooWide := ReasoningExpr{Op: "union", Children: kids}
	if _, _, err := ValidateReasoningExpr(tooWide); err == nil {
		t.Fatalf("expected fail-closed error for 17 AST nodes > 16")
	}

	if _, _, err := ValidateReasoningExpr(ReasoningExpr{Op: "neighborhood", SeedIDs: []string{"src/core"}, Hops: 4}); err == nil {
		t.Fatalf("expected fail-closed error for hops=4 > 3")
	}

	var parsed ReasoningExpr
	raw := []byte(`{"type":"metric_filter","metric":"cb_dir","op":">=","value":0.01,"stratum":"code_graph"}`)
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal shorthand metric_filter: %v", err)
	}
	if parsed.Op != "metric_filter" || parsed.Cmp != ">=" {
		t.Fatalf("unexpected parsed metric_filter: %+v", parsed)
	}

	e1 := ReasoningExpr{
		Op: "intersect",
		Children: []ReasoningExpr{
			{Op: "entity", IDs: []string{"src/cli", "src/core"}},
			{Op: "four_reality", State: "verified_current"},
		},
	}
	e2 := ReasoningExpr{
		Op: "intersect",
		Children: []ReasoningExpr{
			{Op: "entity", IDs: []string{"src/core", "src/cli"}},
			{Op: "four_reality", State: "verified_current"},
		},
	}
	r1, err := EvaluateReasoningExpr(mesh, metrics, overlay, e1, "code_graph")
	if err != nil {
		t.Fatalf("eval e1: %v", err)
	}
	r2, err := EvaluateReasoningExpr(mesh, metrics, overlay, e2, "code_graph")
	if err != nil {
		t.Fatalf("eval e2: %v", err)
	}
	if r1.ExprDigest != r2.ExprDigest || len(r1.ExprDigest) != 64 {
		t.Fatalf("expr_digest determinism failed: %q vs %q", r1.ExprDigest, r2.ExprDigest)
	}
	if r1.SchemaVersion != ReasoningResultSchemaVersion || !r1.ReadOnly {
		t.Fatalf("unexpected schema/read_only: %s / %v", r1.SchemaVersion, r1.ReadOnly)
	}
	if r1.AmnionInterpretation.PlainEnglishQuestion == "" || r1.AmnionInterpretation.SuggestedGovernedIntent.ExprDigest != r1.ExprDigest {
		t.Fatalf("amnion interpretation missing digest/question: %+v", r1.AmnionInterpretation)
	}

	t0 := time.Now()
	for i := 0; i < 20; i++ {
		if _, err := EvaluateReasoningExpr(mesh, metrics, overlay, e1, "code_graph"); err != nil {
			t.Fatalf("bench eval failed: %v", err)
		}
	}
	avg := time.Since(t0) / 20
	if avg > 5*time.Millisecond {
		t.Fatalf("average evaluation latency %v exceeded 5ms budget", avg)
	}
}

func TestReasoningMultiCompareRevDigestAndRemovedGhosts(t *testing.T) {

	deltaExpr := ReasoningExpr{Op: "revision_delta", ChangeKinds: []string{"added"}}
	dA := ComputeReasoningExprDigest(deltaExpr, "local/demo", "cccc3333", "code_graph", "aaaa1111")
	dB := ComputeReasoningExprDigest(deltaExpr, "local/demo", "cccc3333", "code_graph", "bbbb2222")
	if dA == dB {
		t.Fatalf("BUG-7 regression: ComputeReasoningExprDigest ignored compare_rev (%s == %s)", dA, dB)
	}

	ResetCodebaseCaches()
	dir := initTempGitRepo(t)
	ctx := context.Background()

	writeAnchorTestFile(t, dir, "go.mod", "module example.com/rdelta\n\ngo 1.24\n")
	writeAnchorTestFile(t, dir, ".decapod/config.toml", "schema_version = \"1.0.0\"\n")
	writeAnchorTestFile(t, dir, "internal/alpha/a.go", "package alpha\nfunc A() {}\n")
	writeAnchorTestFile(t, dir, "internal/legacy/l.go", "package legacy\nfunc L() {}\n")
	sha1 := commitAll(t, dir, "Commit 1: alpha and legacy")

	writeAnchorTestFile(t, dir, "internal/beta/b.go", "package beta\nfunc B() {}\n")
	if err := os.RemoveAll(filepath.Join(dir, "internal/legacy")); err != nil {
		t.Fatal(err)
	}
	sha2 := commitAll(t, dir, "Commit 2: add beta, remove legacy")

	writeAnchorTestFile(t, dir, "internal/gamma/g.go", "package gamma\nfunc G() {}\n")
	if err := os.RemoveAll(filepath.Join(dir, "internal/beta")); err != nil {
		t.Fatal(err)
	}
	sha3 := commitAll(t, dir, "Commit 3: add gamma, remove beta")

	resVs1, err := BuildCodebaseReasoning(ctx, CodebaseReasoningOptions{
		RepoRoot:   dir,
		Rev:        sha3,
		CompareRev: sha1,
		Expr:       ReasoningExpr{Op: "revision_delta", ChangeKinds: []string{"added"}},
	})
	if err != nil {
		t.Fatalf("BuildCodebaseReasoning vs sha1: %v", err)
	}
	resVs2, err := BuildCodebaseReasoning(ctx, CodebaseReasoningOptions{
		RepoRoot:   dir,
		Rev:        sha3,
		CompareRev: sha2,
		Expr:       ReasoningExpr{Op: "revision_delta", ChangeKinds: []string{"added"}},
	})
	if err != nil {
		t.Fatalf("BuildCodebaseReasoning vs sha2: %v", err)
	}
	if resVs1.ExprDigest == resVs2.ExprDigest {
		t.Fatalf("BUG-7 regression: distinct opts.CompareRev produced identical ExprDigest %s", resVs1.ExprDigest)
	}

	multiExpr := ReasoningExpr{
		Op: "compare",
		Children: []ReasoningExpr{
			{Op: "revision_delta", CompareRev: sha1, ChangeKinds: []string{"removed"}},
			{Op: "revision_delta", CompareRev: sha2, ChangeKinds: []string{"removed"}},
		},
	}
	multiRes, err := BuildCodebaseReasoning(ctx, CodebaseReasoningOptions{
		RepoRoot:   dir,
		Rev:        sha3,
		CompareRev: sha2,
		Expr:       multiExpr,
	})
	if err != nil {
		t.Fatalf("BuildCodebaseReasoning multi compare_rev: %v", err)
	}
	if multiRes.Venn == nil {
		t.Fatalf("expected Venn partition for compare")
	}
	if len(multiRes.Venn.OnlyLeft) != 1 || len(multiRes.Venn.OnlyRight) != 1 || len(multiRes.Venn.Both) != 0 {
		t.Fatalf("BUG-7 regression: explicit atom compare_rev was overwritten by opts.CompareRev: left=%v right=%v both=%v",
			multiRes.Venn.LeftIDs, multiRes.Venn.RightIDs, multiRes.Venn.Both)
	}

	remOnly, err := BuildCodebaseReasoning(ctx, CodebaseReasoningOptions{
		RepoRoot: dir,
		Rev:      sha3,
		Expr:     ReasoningExpr{Op: "revision_delta", ChangeKinds: []string{"removed"}},
	})
	if err != nil {
		t.Fatalf("BuildCodebaseReasoning removed with empty CompareRev: %v", err)
	}
	if len(remOnly.ResultIDs) != 1 {
		t.Fatalf("BUG-7 regression: expected removed ghost internal/beta from parent diff when CompareRev is empty, got %v", remOnly.ResultIDs)
	}
}

func TestReasoningRejectsNonFiniteFilterValuesBeforeNormalize(t *testing.T) {
	mesh, metrics, overlay := buildReasoningTestFixture()
	nonFinite := []float64{math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, val := range nonFinite {
		v := val
		expr := ReasoningExpr{
			Op:     "metric_filter",
			Metric: "instability",
			Cmp:    ">=",
			Value:  &v,
		}
		if _, _, err := ValidateReasoningExpr(expr); err == nil {
			t.Fatalf("BUG-8 regression: ValidateReasoningExpr accepted non-finite value %v", val)
		}
		if _, err := EvaluateReasoningExpr(mesh, metrics, overlay, expr, "code_graph"); err == nil {
			t.Fatalf("BUG-8 regression: EvaluateReasoningExpr accepted non-finite value %v", val)
		}
		nested := ReasoningExpr{
			Op:       "decompose",
			Axis:     "layer",
			Children: []ReasoningExpr{expr},
		}
		if _, _, err := ValidateReasoningExpr(nested); err == nil {
			t.Fatalf("BUG-8 regression: nested ValidateReasoningExpr accepted non-finite value %v", val)
		}
	}
}

func TestReasoningFourRealityDecomposeAndNullNeverZeroFixes(t *testing.T) {
	mesh, _, overlay := buildReasoningTestFixture()

	overlay.Bindings = append(overlay.Bindings, CodebaseGovernanceBinding{
		ComponentID:   "src/planned_future",
		Status:        "current",
		RevisionSHA:   mesh.Revision.SHA,
		IntentSummary: "Planned component not yet committed",
		ProofStatus:   "pending",
	})
	metrics := ComputeQuantitativeMetrics(mesh, nil, overlay)

	decFR, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:   "decompose",
		Axis: "four_reality",
		Children: []ReasoningExpr{
			{Op: "four_reality", State: "intended_unobserved"},
		},
	}, "code_graph")
	if err != nil {
		t.Fatalf("decompose four_reality intended_unobserved failed: %v", err)
	}
	if len(decFR.Partitions) != 1 || decFR.Partitions[0].Key != "intended_unobserved" {
		t.Fatalf("BUG-9 regression: expected single intended_unobserved partition, got %+v", decFR.Partitions)
	}

	decSCC, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:   "decompose",
		Axis: "scc_vs_acyclic",
		Children: []ReasoningExpr{
			{Op: "four_reality", State: "intended_unobserved"},
		},
	}, "code_graph")
	if err != nil {
		t.Fatalf("decompose scc_vs_acyclic intended_unobserved failed: %v", err)
	}
	if len(decSCC.Partitions) != 1 || decSCC.Partitions[0].Key != "not_in_graph" || decSCC.Partitions[0].Label != "Not in Graph" {
		t.Fatalf("BUG-9 regression: expected not_in_graph partition for non-present entity, got %+v", decSCC.Partitions)
	}

	regSingle, err := EvaluateReasoningExpr(mesh, metrics, overlay, ReasoningExpr{
		Op:       "region",
		RegionID: "region:domain",
	}, "code_graph")
	if err != nil {
		t.Fatalf("region:domain failed: %v", err)
	}
	wantDom := []string{"dactyl::src/core", "dactyl::src/error"}
	if !reflect.DeepEqual(regSingle.ResultIDs, wantDom) {
		t.Fatalf("BUG-9 regression: region:domain expected %v, got %v", wantDom, regSingle.ResultIDs)
	}

	metricsMissing := metrics
	filteredMods := make([]ModuleQuantitativeMetrics, 0, len(metrics.CodeGraph.Modules))
	for _, m := range metrics.CodeGraph.Modules {
		if m.ID != "src/solo" {
			filteredMods = append(filteredMods, m)
		}
	}
	metricsMissing.CodeGraph.Modules = filteredMods
	zero := 0.0
	for _, metricName := range []string{"in_scc", "sdp_violating"} {
		res, err := EvaluateReasoningExpr(mesh, metricsMissing, overlay, ReasoningExpr{
			Op:     "metric_filter",
			Metric: metricName,
			Cmp:    "==",
			Value:  &zero,
		}, "code_graph")
		if err != nil {
			t.Fatalf("metric_filter %s == 0 failed: %v", metricName, err)
		}
		for _, id := range res.ResultIDs {
			if id == "dactyl::src/solo" {
				t.Fatalf("BUG-9 regression: missing module metric %s coerced to 0 for dactyl::src/solo", metricName)
			}
		}
	}
}
