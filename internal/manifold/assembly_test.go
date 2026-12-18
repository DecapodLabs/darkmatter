package manifold

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssemblyAuthorizationBoundaryAndZeroLeakStubs(t *testing.T) {
	cliDir := t.TempDir()
	libDir := t.TempDir()

	runGitTest(t, cliDir, "init", "-b", "main")
	writeTestFile(t, cliDir, "Cargo.toml", "[package]\nname = \"decapod\"\nversion = \"0.171.0\"\n\n[dependencies]\ndactyl-db = { version = \"=0.23.0\" }\n")
	writeTestFile(t, cliDir, "Cargo.lock", "[[package]]\nname = \"dactyl-db\"\nversion = \"0.23.0\"\n")
	writeTestFile(t, cliDir, "src/main.rs", "fn main() { client.rpc(\"example_query_v1\"); }\n")
	runGitTest(t, cliDir, "add", "-A")
	runGitTest(t, cliDir, "commit", "-m", "feat: cli depending on dactyl-db 0.23.0")

	runGitTest(t, libDir, "init", "-b", "main")
	writeTestFile(t, libDir, "Cargo.toml", "[package]\nname = \"dactyl-db\"\nversion = \"0.25.0\"\n")
	writeTestFile(t, libDir, "src/lib.rs", "pub fn query() {}\n")
	runGitTest(t, libDir, "add", "-A")
	runGitTest(t, libDir, "commit", "-m", "feat: dactyl-db 0.25.0")

	eng := NewEngine()
	ctx := context.Background()

	asmAll, err := eng.BuildAssembly(ctx, AssemblyOptions{
		Targets: []AssemblyRepoTarget{
			{ID: "cli", RepoRoot: cliDir},
			{ID: "dactyl", RepoRoot: libDir},
		},
	})
	if err != nil {
		t.Fatalf("BuildAssembly(all) failed: %v", err)
	}
	if asmAll.AtomicGlobalSnapshot {
		t.Fatal("assembly MUST declare atomic_global_snapshot=false")
	}
	foundCargoDrift := false
	for _, ed := range asmAll.CrossRepoContracts {
		if ed.Kind == "cargo_dependency" && ed.FromRepo == "cli" && ed.ToRepo == "dactyl" {
			if ed.DeclaredConstraint == "=0.23.0" && ed.ResolvedVersion == "0.23.0" && ed.TargetHeadVersion == "0.25.0" && ed.VersionDrift && ed.TargetAuthorized {
				foundCargoDrift = true
			}
		}
	}
	if !foundCargoDrift {
		t.Fatalf("expected cargo_dependency cli->dactyl with declared=0.23.0 resolved=0.23.0 target=0.25.0 drift=true, got %+v", asmAll.CrossRepoContracts)
	}

	asmRestricted, err := eng.BuildAssembly(ctx, AssemblyOptions{
		Targets: []AssemblyRepoTarget{
			{ID: "cli", RepoRoot: cliDir},
			{ID: "dactyl", RepoRoot: libDir},
		},
		AllowedRepos: []string{"cli"},
	})
	if err != nil {
		t.Fatalf("BuildAssembly(restricted) failed: %v", err)
	}
	foundStub := false
	for _, m := range asmRestricted.ObservedRevisionSet {
		if m.RepoID == "dactyl" {
			t.Fatalf("AUTHORIZATION VIOLATION: unauthorized repo 'dactyl' appeared in observed_revision_set: %+v", m)
		}
		if m.Status == "external_or_unauthorized" && strings.Contains(m.RepoID, "dactyl-db") {
			if m.ComponentCount != 0 || m.EdgeCount != 0 || m.HeadSHA != "" || m.DefaultBranch != "" {
				t.Fatalf("BOUNDARY LEAK: external_or_unauthorized stub exposed internal data: %+v", m)
			}
			foundStub = true
		}
	}
	if !foundStub {
		t.Fatalf("expected explicit external_or_unauthorized boundary stub for dactyl-db, got %+v", asmRestricted.ObservedRevisionSet)
	}
}

func TestRealFourRepoAssemblyQualification(t *testing.T) {
	home, configured := os.LookupEnv("DARKMATTER_TEST_HOME")
	if !configured || !filepath.IsAbs(home) {
		t.Skip("DARKMATTER_TEST_HOME must point to an absolute test directory")
	}
	var targets []AssemblyRepoTarget
	for _, name := range []string{"decapod", "dactyl", "service", "darkmatter"} {
		root := filepath.Join(home, "src", name)
		if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
			targets = append(targets, AssemblyRepoTarget{ID: name, RepoRoot: root})
		}
	}
	if len(targets) < 4 {
		t.Skipf("requires all 4 repos under test root (found %d)", len(targets))
	}

	eng := NewEngine()
	asm, err := eng.BuildAssembly(context.Background(), AssemblyOptions{Targets: targets})
	if err != nil {
		t.Fatalf("BuildAssembly on 4 real repos failed: %v", err)
	}
	if asm.AtomicGlobalSnapshot {
		t.Fatal("assembly must explicitly set atomic_global_snapshot=false")
	}

	var gotCargo, gotDactylRPC, gotDecapodService, gotProjection bool
	for _, ed := range asm.CrossRepoContracts {
		t.Logf("ASSEMBLY CONTRACT: %s -> %s [%s] contract=%q declared=%q resolved=%q target_head=%q drift=%v authorized=%v",
			ed.FromRepo, ed.ToRepo, ed.Kind, ed.ContractName, ed.DeclaredConstraint, ed.ResolvedVersion, ed.TargetHeadVersion, ed.VersionDrift, ed.TargetAuthorized)
		if ed.Kind == "cargo_dependency" && ed.FromRepo == "decapod" && ed.ToRepo == "dactyl" && ed.ContractName == "dactyl-db" {
			gotCargo = true
		}
		if ed.Kind == "rpc_contract" && ed.FromRepo == "dactyl" && ed.ToRepo == "service" {
			gotDactylRPC = true
		}
		if (ed.Kind == "rpc_contract" || ed.Kind == "edge_http_contract") && ed.FromRepo == "decapod" && ed.ToRepo == "service" {
			gotDecapodService = true
		}
		if ed.Kind == "projection_contract" && ed.FromRepo == "service" && ed.ToRepo == "darkmatter" {
			gotProjection = true
		}
	}
	if !gotCargo || !gotDactylRPC || !gotDecapodService || !gotProjection {
		t.Fatalf("expected all 4 real cross-repo contract families (cargo=%v dactyl_rpc=%v decapod_service=%v projection=%v)",
			gotCargo, gotDactylRPC, gotDecapodService, gotProjection)
	}

	for _, m := range asm.ObservedRevisionSet {
		t.Logf("ASSEMBLY MEMBER: id=%-12s repo=%-26s status=%-10s ref=%s@%s comps=%2d edges=%3d",
			m.RepoID, m.Repository, m.Status, m.DefaultBranch, m.ShortSHA, m.ComponentCount, m.EdgeCount)
	}
	t.Logf("REAL 4-REPO ASSEMBLY QUALIFICATION PASS: members=%d contracts=%d compute=%.1fms atomic_global_snapshot=%v",
		len(asm.ObservedRevisionSet), len(asm.CrossRepoContracts), asm.ComputeMs, asm.AtomicGlobalSnapshot)
}


func TestRPCReferencesRequireCallEvidence(t *testing.T) {
	for _, input := range []string{`client.rpc("example_query_v1", payload)`, `client.call_rpc('example_query_v1')`, `"/rest/v1/rpc/example_query_v1"`} {
		m := rpcReferenceRE.FindStringSubmatch(input)
		if len(m) != 2 || m[1] != "example_query_v1" {
			t.Fatalf("missing explicit RPC reference in %q", input)
		}
	}
	for _, input := range []string{`const unrelated = "example_query_v1"`, `client.rpc("example_query_v1_extra")`} {
		if rpcReferenceRE.MatchString(input) {
			t.Fatalf("unexpected RPC reference in %q", input)
		}
	}
}
