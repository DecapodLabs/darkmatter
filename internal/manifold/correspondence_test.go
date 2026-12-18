package manifold

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSemanticCorrespondenceNegativeControls(t *testing.T) {
	dir := t.TempDir()
	runGitTest(t, dir, "init", "-b", "main")

	writeTestFile(t, dir, "go.mod", "module example.com/neg\n\ngo 1.24\n")
	writeTestFile(t, dir, "internal/billing/legacy.go", "package billing\n\nfunc CalculateLegacyInvoice(x int) int { return x }\n")
	writeTestFile(t, dir, "internal/alpha/a.go", "package alpha\n\nfunc AlphaRoutine() string { return \"a\" }\n")
	writeTestFile(t, dir, "internal/beta/b.go", "package beta\n\nfunc BetaRoutine() string { return \"b\" }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "chore: initial baseline")

	if err := os.Remove(filepath.Join(dir, "internal/billing/legacy.go")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "internal/billing_v2/display.go", "package billing_v2\n\nfunc RenderUnrelatedBanner() string { return \"banner\" }\n")
	writeTestFile(t, dir, "internal/alpha/a.go", "package alpha\n\nfunc AlphaRoutine() string { return \"a2\" }\n")
	writeTestFile(t, dir, "internal/beta/b.go", "package beta\n\nfunc BetaRoutine() string { return \"b2\" }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "chore: coincident edits and similar-named module without shared symbols")

	writeTestFile(t, dir, "internal/gamma/g.go", "package gamma\n\nfunc GammaIndependent() int { return 7 }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "chore: temporally adjacent unrelated component")

	eng := NewEngine()
	mf, err := eng.BuildManifold(context.Background(), ManifoldOptions{RepoRoot: dir, Limit: 20})
	if err != nil {
		t.Fatalf("BuildManifold failed: %v", err)
	}

	if len(mf.Correspondences) != 0 {
		t.Fatalf("NEGATIVE CONTROL VIOLATION: name similarity, geometric proximity, or temporal coincidence falsely produced correspondences: %+v", mf.Correspondences)
	}
}

func TestSemanticCorrespondenceSplitMergeShiftAndAmbiguity(t *testing.T) {
	dir := t.TempDir()
	runGitTest(t, dir, "init", "-b", "main")

	writeTestFile(t, dir, "go.mod", "module example.com/corr\n\ngo 1.24\n")
	writeTestFile(t, dir, "internal/monolith/core.go", "package monolith\n\nfunc VerifyLeaseToken(id string) bool { return id != \"\" }\nfunc CalculateUsageQuota(n int) int { return n * 2 }\n")
	writeTestFile(t, dir, "internal/contracts/api.go", "package contracts\n\nfunc LegacyAuthCheck(tok string) bool { return tok != \"\" }\n")
	writeTestFile(t, dir, "internal/legacyrouter/router.go", "package legacyrouter\n\nfunc RouteTenantShard(org string) string { return org }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "feat: initial monolith, contracts, and legacy router")

	if err := os.Remove(filepath.Join(dir, "internal/monolith/core.go")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "internal/auth/lease.go", "package auth\n\nfunc VerifyLeaseToken(id string) bool { return id != \"\" }\n")
	writeTestFile(t, dir, "internal/billing/quota.go", "package billing\n\nfunc CalculateUsageQuota(n int) int { return n * 2 }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "refactor: split monolith into auth and billing")

	if err := os.Remove(filepath.Join(dir, "internal/auth/lease.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "internal/billing/quota.go")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "internal/unified/engine.go", "package unified\n\nfunc VerifyLeaseToken(id string) bool { return id != \"\" }\nfunc CalculateUsageQuota(n int) int { return n * 2 }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "refactor: merge auth and billing into unified engine")

	writeTestFile(t, dir, "internal/contracts/api.go", "package contracts\n\nfunc ZeroTrustDpopGate(jwk string) bool { return jwk != \"\" }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "refactor(contracts): replace LegacyAuthCheck with ZeroTrustDpopGate")

	if err := os.Remove(filepath.Join(dir, "internal/legacyrouter/router.go")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "internal/edge_a/router.go", "package edge_a\n\nfunc RouteTenantShard(org string) string { return \"a:\" + org }\n")
	writeTestFile(t, dir, "internal/edge_b/router.go", "package edge_b\n\nfunc RouteTenantShard(org string) string { return \"b:\" + org }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "refactor: introduce competing edge routers")

	eng := NewEngine()
	mf, err := eng.BuildManifold(context.Background(), ManifoldOptions{RepoRoot: dir, Limit: 20})
	if err != nil {
		t.Fatalf("BuildManifold failed: %v", err)
	}

	var gotSplit, gotMerge, gotShift, gotAmbig bool
	for _, c := range mf.Correspondences {
		switch c.Kind {
		case "split_1_to_n":
			if c.Status == "established" && len(c.PredecessorComponents) == 1 && c.PredecessorComponents[0] == "internal/monolith" && len(c.SuccessorComponents) == 2 {
				gotSplit = true
			}
		case "merge_n_to_1":
			if c.Status == "established" && len(c.PredecessorComponents) == 2 && len(c.SuccessorComponents) == 1 && c.SuccessorComponents[0] == "internal/unified" {
				gotMerge = true
			}
		case "same_path_responsibility_shift":
			if c.Status == "established" && len(c.PredecessorComponents) == 1 && c.PredecessorComponents[0] == "internal/contracts" {
				gotShift = true
			}
		case "ambiguous":
			if c.Status == "ambiguous" && len(c.PredecessorComponents) == 1 && c.PredecessorComponents[0] == "internal/legacyrouter" && len(c.CompetingCandidates) == 2 {
				gotAmbig = true
			}
		}
	}

	if !gotSplit {
		t.Fatalf("expected established split_1_to_n for internal/monolith -> [internal/auth, internal/billing], got %+v", mf.Correspondences)
	}
	if !gotMerge {
		t.Fatalf("expected established merge_n_to_1 for [internal/auth, internal/billing] -> internal/unified, got %+v", mf.Correspondences)
	}
	if !gotShift {
		t.Fatalf("expected established same_path_responsibility_shift for internal/contracts, got %+v", mf.Correspondences)
	}
	if !gotAmbig {
		t.Fatalf("expected explicit ambiguous correspondence with 2 competing candidates for internal/legacyrouter, got %+v", mf.Correspondences)
	}
}

func TestSemanticCorrespondenceAmbiguousPredecessorNeverAlsoEstablished(t *testing.T) {
	dir := t.TempDir()
	runGitTest(t, dir, "init", "-b", "main")

	writeTestFile(t, dir, "go.mod", "module example.com/ambigguard\n\ngo 1.24\n")
	writeTestFile(t, dir, "internal/mixed/mixed.go", "package mixed\n\nfunc ConflictingRouterEntry(x string) string { return x }\nfunc UniqueAlphaHelper(x int) int { return x + 1 }\nfunc UniqueBetaHelper(x int) int { return x + 2 }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "feat: initial mixed component")

	if err := os.Remove(filepath.Join(dir, "internal/mixed/mixed.go")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "internal/succ_a/a.go", "package succ_a\n\nfunc ConflictingRouterEntry(x string) string { return \"a:\" + x }\nfunc UniqueAlphaHelper(x int) int { return x + 1 }\n")
	writeTestFile(t, dir, "internal/succ_b/b.go", "package succ_b\n\nfunc ConflictingRouterEntry(x string) string { return \"b:\" + x }\nfunc UniqueBetaHelper(x int) int { return x + 2 }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "refactor: conflicting and disjoint symbols from same predecessor")

	eng := NewEngine()
	mf, err := eng.BuildManifold(context.Background(), ManifoldOptions{RepoRoot: dir, Limit: 20})
	if err != nil {
		t.Fatalf("BuildManifold failed: %v", err)
	}

	var sawAmbig bool
	for _, c := range mf.Correspondences {
		hasMixedPred := false
		for _, p := range c.PredecessorComponents {
			if p == "internal/mixed" {
				hasMixedPred = true
				break
			}
		}
		if !hasMixedPred {
			continue
		}
		if c.Status == "ambiguous" {
			sawAmbig = true
		} else if c.Status == "established" {
			t.Fatalf("BUG-13 regression: ambiguous predecessor internal/mixed also emitted established correspondence: %+v", c)
		}
	}
	if !sawAmbig {
		t.Fatalf("expected ambiguous correspondence for internal/mixed, got %+v", mf.Correspondences)
	}
}
