package manifold

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func initTemporalDriftFixtureRepo(t *testing.T) (repoDir, rev1, rev2 string) {
	t.Helper()
	dir := t.TempDir()
	writeFile := func(rel, body string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	removeFile := func(rel string) {
		_ = os.Remove(filepath.Join(dir, rel))
	}
	runGit := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
		return string(bytes.TrimSpace(out))
	}

	writeFile("go.mod", "module example.com/temporal\n\ngo 1.24\n")

	writeFile("pkg/a/a.go", "package a\nimport (\n\t_ \"example.com/temporal/pkg/b\"\n\t_ \"example.com/temporal/pkg/leaf\"\n)\nfunc A() {}\n")
	writeFile("pkg/b/b.go", "package b\nimport (\n\t_ \"example.com/temporal/pkg/a\"\n\t_ \"example.com/temporal/pkg/leaf\"\n)\nfunc B() {}\n")
	writeFile("pkg/leaf/leaf.go", "package leaf\nfunc Leaf() {}\n")
	writeFile("pkg/legacy1/l1.go", "package legacy1\nimport _ \"example.com/temporal/pkg/legacy2\"\nfunc L1() {}\n")
	writeFile("pkg/legacy2/l2.go", "package legacy2\nimport _ \"example.com/temporal/pkg/legacy1\"\nfunc L2() {}\n")

	runGit("init", "-b", "main")
	runGit("add", ".")
	runGit("commit", "-m", "rev1: dual cycles plus redundant paths to leaf")
	rev1 = runGit("rev-parse", "HEAD")

	writeFile("pkg/b/b.go", "package b\nimport _ \"example.com/temporal/pkg/a\"\nfunc B() {}\n")
	removeFile("pkg/legacy1/l1.go")
	removeFile("pkg/legacy2/l2.go")
	writeFile("pkg/x/x.go", "package x\nimport _ \"example.com/temporal/pkg/y\"\nfunc X() {}\n")
	writeFile("pkg/y/y.go", "package y\nimport _ \"example.com/temporal/pkg/z\"\nfunc Y() {}\n")
	writeFile("pkg/z/z.go", "package z\nimport (\n\t_ \"example.com/temporal/pkg/x\"\n\t_ \"example.com/temporal/pkg/a\"\n)\nfunc Z() {}\n")

	runGit("add", "-A")
	runGit("commit", "-m", "rev2: leaf bridge cliff emerges, legacy cycle removed, x-y-z cycle added")
	rev2 = runGit("rev-parse", "HEAD")
	return dir, rev1, rev2
}

func TestTemporalDesignSpaceDrift_MultiCommitGitFixture(t *testing.T) {
	ResetCodebaseCaches()
	repoDir, rev1, rev2 := initTemporalDriftFixtureRepo(t)
	ctx := context.Background()

	report, err := EvaluateTemporalDesignSpaceDrift(ctx, repoDir, TemporalDesignSpaceRequest{
		FromRev:       rev1,
		ToRev:         rev2,
		Stratum:       "code_graph",
		MaxCandidates: 16,
	})
	if err != nil {
		t.Fatalf("EvaluateTemporalDesignSpaceDrift failed: %v", err)
	}

	if report.SchemaVersion != TemporalDesignSpaceSchemaVersion {
		t.Fatalf("unexpected schema_version: %q", report.SchemaVersion)
	}
	if report.Kind != "hypothetical_structural_perturbation_copy" {
		t.Fatalf("unexpected kind: %q", report.Kind)
	}
	if report.MutatesRepository || report.ProvesRuntimeBehavior || report.ImpliesRuntimeCausality || report.ImpliesFailureProbability || report.ImpliesGovernanceApproval {
		t.Fatalf("epistemic boundary booleans must all be false: %+v", report)
	}
	if report.GovernanceAuthority != "none" || !report.ReadOnly {
		t.Fatalf("expected read_only=true and governance_authority=none")
	}
	if !strings.Contains(strings.ToLower(report.ParetoMetricRelativityDisclosure), "selected structural metrics") {
		t.Fatalf("missing Pareto metric-relativity disclosure: %q", report.ParetoMetricRelativityDisclosure)
	}

	if len(report.EnteredParetoFrontier) == 0 {
		t.Fatalf("expected >=1 entered_pareto_frontier alternatives from newly introduced x-y-z cycle, got %+v", report.Summary)
	}
	if len(report.ExitedParetoFrontier) == 0 {
		t.Fatalf("expected >=1 exited_pareto_frontier alternatives from removed legacy cycle, got %+v", report.Summary)
	}

	foundLeafCliff := false
	for _, cliff := range report.EmergedFragilityCliffs {
		if cliff.CanonicalAlternativeID == "omit_edge:pkg/a->pkg/leaf" {
			foundLeafCliff = true
			if cliff.ExtraSplitsFrom != 0 || cliff.ExtraSplitsTo <= 0 {
				t.Fatalf("expected pkg/a->pkg/leaf extra_splits 0 -> >0, got %+v", cliff)
			}
			if cliff.PreviousState == "absent" || cliff.PreviousState == SensitivityClassFragilityCliff {
				t.Fatalf("expected pkg/a->pkg/leaf previous_state to be non-cliff observed state, got %q", cliff.PreviousState)
			}
		}
	}
	if !foundLeafCliff {
		t.Fatalf("expected emerged fragility cliff omit_edge:pkg/a->pkg/leaf, got cliffs=%+v", report.EmergedFragilityCliffs)
	}

	seenAvailability := map[string]int{}
	for _, alt := range report.Alternatives {
		seenAvailability[alt.Availability]++
		switch alt.Availability {
		case "matched_both":
			if alt.RankFrom == nil || alt.RankTo == nil || alt.DeltaRank == nil {
				t.Fatalf("matched_both alternative missing rank_from/rank_to/delta_rank: %+v", alt)
			}
			if alt.DeltaCoupling == nil || alt.DeltaCycles == nil || alt.DeltaInterfaceStability == nil || alt.DeltaGovernedWorkScope == nil {
				t.Fatalf("matched_both alternative missing core family deltas: %+v", alt)
			}
		case "only_at_from":
			if alt.RankFrom == nil || alt.RankTo != nil || alt.DeltaCycles != nil {
				t.Fatalf("only_at_from alternative must fail closed on to/delta fields: %+v", alt)
			}
		case "only_at_to":
			if alt.RankFrom != nil || alt.RankTo == nil || alt.DeltaCycles != nil {
				t.Fatalf("only_at_to alternative must fail closed on from/delta fields: %+v", alt)
			}
		default:
			t.Fatalf("unexpected availability %q", alt.Availability)
		}
	}
	if seenAvailability["matched_both"] == 0 || seenAvailability["only_at_from"] == 0 || seenAvailability["only_at_to"] == 0 {
		t.Fatalf("expected all 3 availability categories (matched_both/only_at_from/only_at_to), got %+v", seenAvailability)
	}

	report2, err := EvaluateTemporalDesignSpaceDrift(ctx, repoDir, TemporalDesignSpaceRequest{
		FromRev:       rev1,
		ToRev:         rev2,
		Stratum:       "code_graph",
		MaxCandidates: 16,
	})
	if err != nil {
		t.Fatalf("second EvaluateTemporalDesignSpaceDrift failed: %v", err)
	}
	if !reflect.DeepEqual(report.PersistedParetoOptimal, report2.PersistedParetoOptimal) ||
		!reflect.DeepEqual(report.EnteredParetoFrontier, report2.EnteredParetoFrontier) ||
		!reflect.DeepEqual(report.ExitedParetoFrontier, report2.ExitedParetoFrontier) ||
		!reflect.DeepEqual(report.EmergedFragilityCliffs, report2.EmergedFragilityCliffs) ||
		!reflect.DeepEqual(report.EmergedReboundTraps, report2.EmergedReboundTraps) ||
		!reflect.DeepEqual(report.Alternatives, report2.Alternatives) {
		t.Fatalf("temporal design-space drift report is not deterministic across runs")
	}

	autoRep, err := EvaluateTemporalDesignSpaceDrift(ctx, repoDir, TemporalDesignSpaceRequest{
		ToRev: "HEAD",
	})
	if err != nil {
		t.Fatalf("auto from_rev EvaluateTemporalDesignSpaceDrift failed: %v", err)
	}
	if !autoRep.AutoSelectedFromRev || autoRep.FromRev.SHA != rev1 || autoRep.ToRev.SHA != rev2 {
		t.Fatalf("expected auto_selected_from_rev=%s -> %s, got auto=%v from=%s to=%s",
			rev1, rev2, autoRep.AutoSelectedFromRev, autoRep.FromRev.SHA, autoRep.ToRev.SHA)
	}

	scopedRep, err := EvaluateTemporalDesignSpaceDrift(ctx, repoDir, TemporalDesignSpaceRequest{
		FromRev:        rev1,
		ToRev:          rev2,
		ScopeModuleIDs: []string{"pkg/x", "pkg/y", "pkg/z"},
	})
	if err != nil {
		t.Fatalf("scoped EvaluateTemporalDesignSpaceDrift failed: %v", err)
	}
	if len(scopedRep.ToDesignSpace.Candidates) == 0 {
		t.Fatalf("expected scoped candidates touching pkg/x,pkg/y,pkg/z")
	}
	for _, c := range scopedRep.ToDesignSpace.Candidates {
		if !perturbationTouchesScope(c.Perturbation, map[string]bool{"pkg/x": true, "pkg/y": true, "pkg/z": true}) {
			t.Fatalf("candidate %s escaped scope_module_ids: %+v", c.CandidateID, c.Perturbation)
		}
	}

	briefBlob := report.Brief.Headline + "\n" + report.Brief.Summary + "\n" +
		strings.Join(report.Brief.FrontierShifts, "\n") + "\n" +
		strings.Join(report.Brief.HazardEmergence, "\n") + "\n" +
		strings.Join(report.Brief.ExplicitLimits, "\n")
	if strings.Contains(briefBlob, "\u2014") {
		t.Fatalf("TemporalDesignSpaceBrief must contain zero U+2014 em-dashes")
	}
}

func TestTemporalDesignSpaceDrift_PureCorrespondenceAndReboundTrap(t *testing.T) {

	fromMesh := CodebaseMeshResponse{
		Repository: "test/rebound",
		RepoScope:  "test/rebound",
		Revision:   CodebaseRevisionMeta{SHA: "1111111111111111111111111111111111111111", TreeSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	}

	fromMesh.Components, fromMesh.Edges = makeTestMesh(
		[]string{"u", "v", "w", "p", "q"},
		[][2]string{{"u", "v"}, {"v", "w"}, {"p", "q"}},
	)
	toMesh := CodebaseMeshResponse{
		Repository: "test/rebound",
		RepoScope:  "test/rebound",
		Revision:   CodebaseRevisionMeta{SHA: "2222222222222222222222222222222222222222", TreeSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
	}

	toMesh.Components, toMesh.Edges = makeTestMesh(
		[]string{"u", "v", "w", "z", "a1", "a2"},
		[][2]string{{"u", "v"}, {"v", "w"}, {"z", "v"}, {"a1", "z"}, {"a2", "z"}},
	)

	fromDS, err := EvaluateArchitecturalDesignSpace(fromMesh, nil, CodebaseDesignSpaceOptions{Stratum: "code_graph", MaxCandidates: 16})
	if err != nil {
		t.Fatalf("fromDS failed: %v", err)
	}
	toDS, err := EvaluateArchitecturalDesignSpace(toMesh, nil, CodebaseDesignSpaceOptions{Stratum: "code_graph", MaxCandidates: 16})
	if err != nil {
		t.Fatalf("toDS failed: %v", err)
	}
	fromSens, err := EvaluateSensitivitySpectrum(fromMesh, "code_graph")
	if err != nil {
		t.Fatalf("fromSens failed: %v", err)
	}
	toSens, err := EvaluateSensitivitySpectrum(toMesh, "code_graph")
	if err != nil {
		t.Fatalf("toSens failed: %v", err)
	}

	rep := ComputeTemporalDesignSpaceDrift(fromDS, toDS, &fromSens, &toSens)
	foundRebound := false
	for _, tr := range rep.EmergedReboundTraps {
		if tr.CanonicalAlternativeID == "omit_edge:u->v" {
			foundRebound = true
			if tr.SDPCascadeTo <= 0 || tr.DeltaSDPNetTo < 0 {
				t.Fatalf("expected omit_edge:u->v cascade SDP rebound trap, got %+v", tr)
			}
		}
	}
	if !foundRebound {
		t.Fatalf("expected emerged_rebound_trap for omit_edge:u->v, got traps=%+v", rep.EmergedReboundTraps)
	}
}

func TestTemporalDesignSpaceDrift_FailClosedInvalidInputs(t *testing.T) {
	repoDir, rev1, _ := initTemporalDriftFixtureRepo(t)
	ctx := context.Background()

	cases := []struct {
		name    string
		req     TemporalDesignSpaceRequest
		wantErr error
	}{
		{
			name:    "nonexistent_from_rev_sha",
			req:     TemporalDesignSpaceRequest{FromRev: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef", ToRev: "HEAD"},
			wantErr: ErrInvalidTemporalRevision,
		},
		{
			name:    "nonexistent_to_rev_sha",
			req:     TemporalDesignSpaceRequest{FromRev: rev1, ToRev: "cafebabecafebabecafebabecafebabecafebabe"},
			wantErr: ErrInvalidTemporalRevision,
		},
		{
			name:    "flag_injection_from_rev",
			req:     TemporalDesignSpaceRequest{FromRev: "--exec=evil", ToRev: "HEAD"},
			wantErr: ErrInvalidTemporalRevision,
		},
		{
			name:    "shell_chars_to_rev",
			req:     TemporalDesignSpaceRequest{FromRev: rev1, ToRev: "HEAD;id"},
			wantErr: ErrInvalidTemporalRevision,
		},
		{
			name:    "invalid_empty_objectives",
			req:     TemporalDesignSpaceRequest{FromRev: rev1, ToRev: "HEAD", Objectives: []string{}},
			wantErr: ErrInvalidObjectives,
		},
		{
			name:    "invalid_single_objective",
			req:     TemporalDesignSpaceRequest{FromRev: rev1, ToRev: "HEAD", Objectives: []string{"after_scc_nodes"}},
			wantErr: ErrInvalidObjectives,
		},
		{
			name:    "invalid_max_candidates_over_cap",
			req:     TemporalDesignSpaceRequest{FromRev: rev1, ToRev: "HEAD", MaxCandidates: 25},
			wantErr: ErrInvalidDesignSpaceRequest,
		},
		{
			name:    "invalid_stratum",
			req:     TemporalDesignSpaceRequest{FromRev: rev1, ToRev: "HEAD", Stratum: "invented_graph"},
			wantErr: ErrInvalidDesignSpaceRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := EvaluateTemporalDesignSpaceDrift(ctx, repoDir, tc.req)
			if err == nil {
				t.Fatalf("expected error %v for %s, got nil", tc.wantErr, tc.name)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error wrapping %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestTemporalDesignSpaceDrift_RealRepos_DactylAndService(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		name string
		path string
	}{
		{name: "dactyl", path: "testdata/checkouts/dactyl"},
		{name: "service", path: "testdata/checkouts/service"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := os.Stat(filepath.Join(tc.path, ".git")); err != nil {
				t.Skipf("local %s not present", tc.path)
			}

			coldRep, err := EvaluateTemporalDesignSpaceDrift(ctx, tc.path, TemporalDesignSpaceRequest{
				ToRev:         "HEAD",
				Stratum:       "code_graph",
				MaxCandidates: 16,
			})
			if err != nil {
				t.Fatalf("%s EvaluateTemporalDesignSpaceDrift (cold) failed: %v", tc.name, err)
			}
			rep, err := EvaluateTemporalDesignSpaceDrift(ctx, tc.path, TemporalDesignSpaceRequest{
				ToRev:         "HEAD",
				Stratum:       "code_graph",
				MaxCandidates: 16,
			})
			if err != nil {
				t.Fatalf("%s EvaluateTemporalDesignSpaceDrift (warm) failed: %v", tc.name, err)
			}
			if rep.Kind != TemporalEpistemicKind || rep.MutatesRepository || rep.ProvesRuntimeBehavior {
				t.Fatalf("%s epistemic guardrails violated: %+v", tc.name, rep)
			}
			if rep.FromRev.SHA == "" || rep.ToRev.SHA == "" {
				t.Fatalf("%s missing resolved from/to revisions", tc.name)
			}
			if rep.ComputeMs > 500.0 {
				t.Fatalf("%s temporal design-space drift exceeded 500ms budget: %.2f ms (cold=%.2f ms)", tc.name, rep.ComputeMs, coldRep.ComputeMs)
			}
			t.Logf("%s temporal drift: %s -> %s | cold=%.2fms warm=%.2fms | persisted=%d entered=%d exited=%d cliffs=%d traps=%d | deltaV=%+d deltaE=%+d deltaSCC=%+d deltaSDP=%+d",
				tc.name,
				rep.FromRev.ShortSHA, rep.ToRev.ShortSHA,
				coldRep.ComputeMs, rep.ComputeMs,
				rep.Summary.PersistedParetoOptimalCount,
				rep.Summary.EnteredParetoFrontierCount,
				rep.Summary.ExitedParetoFrontierCount,
				rep.Summary.EmergedFragilityCliffCount,
				rep.Summary.EmergedReboundTrapCount,
				rep.BaselineDelta.DeltaV,
				rep.BaselineDelta.DeltaEDir,
				rep.BaselineDelta.DeltaSCCNodes,
				rep.BaselineDelta.DeltaSDPViolations,
			)
		})
	}
}
