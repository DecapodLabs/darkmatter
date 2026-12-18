package manifold

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func initFusionTestGitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
	runGit := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	runGit("init", "-b", "main")
	runGit("add", ".")
	runGit("commit", "-m", "initial commit")
	return dir
}

func TestFusion_ExclusionsAndSyntheticManifestDrift(t *testing.T) {
	for _, excluded := range []string{
		".decapod/managed/specs/ARCHITECTURE.md",
		"internal/manifold/assembly.go",
		"internal/manifold/fusion.go",
		"internal/server/foo_test.go",
		"web/morphogenesis/app.test.mjs",
		"docs/design.md",
	} {
		if !IsFusionExcludedSourcePath(excluded) {
			t.Fatalf("expected %q to be excluded from fusion source scanning", excluded)
		}
	}
	for _, allowed := range []string{
		"internal/client/rpc.go",
		"sql/migrations/001_rpc.sql",
		"src/storage/db.rs",
	} {
		if IsFusionExcludedSourcePath(allowed) {
			t.Fatalf("expected %q to be allowed for fusion source scanning", allowed)
		}
	}

	providerRepo := initFusionTestGitRepo(t, map[string]string{
		"Cargo.toml": "[package]\nname = \"alpha-db\"\nversion = \"0.21.0\"\n",
		"migrations/001.sql": "CREATE OR REPLACE FUNCTION public.alpha_query_v1(p text) RETURNS text AS $$ SELECT p; $$ LANGUAGE sql;\n",
	})
	consumerRepo := initFusionTestGitRepo(t, map[string]string{
		"Cargo.toml": "[package]\nname = \"beta-cli\"\nversion = \"1.0.0\"\n\n[dependencies]\nalpha-db = \"=0.16.1\"\n",
		"Cargo.lock": "[[package]]\nname = \"alpha-db\"\nversion = \"0.16.1\"\n",
		"src/client.rs": "pub fn run() { client.rpc(\"alpha_query_v1\"); }\n",
	})
	scannerRepo := initFusionTestGitRepo(t, map[string]string{
		"go.mod": "module github.com/example/scanner\n\ngo 1.24\n",

		"internal/manifold/assembly.go": "package manifold\nvar knownRPC = []string{\"alpha_query_v1\"}\n",
		".decapod/managed/specs/INTERFACES.md": "Calls `.rpc(\"alpha_query_v1\")`\n",
		"src/client_test.go": "package src\nvar s = `.rpc(\"alpha_query_v1\")`\n",
	})

	resp, err := BuildCrossRepoFusion(context.Background(), []FusionRepoInput{
		{RepoID: "alpha", Name: "alpha", RepoRoot: providerRepo},
		{RepoID: "beta", Name: "beta", RepoRoot: consumerRepo},
		{RepoID: "scanner", Name: "scanner", RepoRoot: scannerRepo},
	})
	if err != nil {
		t.Fatalf("BuildCrossRepoFusion failed: %v", err)
	}
	if resp.SchemaVersion != CrossRepoFusionSchemaVersion || resp.AtomicGlobalSnapshot || !resp.ReadOnly {
		t.Fatalf("invalid fusion header: %+v", resp)
	}
	if len(resp.Watermarks) != 3 {
		t.Fatalf("expected 3 independent watermarks, got %d", len(resp.Watermarks))
	}

	foundCargoDrift := false
	foundVerifiedRPC := false
	for _, e := range resp.Edges {
		if e.FromRepoID == "scanner" {
			t.Fatalf("scanner repo must NEVER emit false cross-repo edge: %+v", e)
		}
		if e.Kind == "cargo_manifest" && e.FromRepoID == "beta" && e.ToRepoID == "alpha" && e.ContractName == "alpha-db" {
			foundCargoDrift = true
			if !e.VersionDrift || e.LockedVersion != "0.16.1" || e.TargetHeadVersion != "0.21.0" {
				t.Fatalf("expected cargo drift 0.16.1 vs 0.21.0, got %+v", e)
			}
			if e.ConsumerProvenance.File != "Cargo.toml" || e.ConsumerProvenance.Line != 6 || e.LockfileProvenance == nil {
				t.Fatalf("expected exact file/line/lockfile provenance, got %+v", e)
			}
		}
		if e.Kind == "verified_sql_rpc" && e.FromRepoID == "beta" && e.ToRepoID == "alpha" && e.ContractName == "alpha_query_v1" {
			foundVerifiedRPC = true
		}
	}
	if !foundCargoDrift {
		t.Fatalf("expected cargo_manifest drift edge beta -> alpha, got %+v", resp.Edges)
	}
	if !foundVerifiedRPC {
		t.Fatalf("expected verified_sql_rpc edge beta -> alpha, got %+v", resp.Edges)
	}
}

func TestFusion_RealFourReposNoFalseDarkmatterServiceLink(t *testing.T) {
	roots := []FusionRepoInput{
		{RepoID: "dactyl", Name: "dactyl", RepoRoot: "testdata/checkouts/dactyl"},
		{RepoID: "decapod", Name: "decapod", RepoRoot: "testdata/checkouts/decapod"},
		{RepoID: "service", Name: "service", RepoRoot: "testdata/checkouts/service"},
	}
	for _, r := range roots {
		if _, err := os.Stat(filepath.Join(r.RepoRoot, ".git")); err != nil {
			t.Skipf("local repo %s not available", r.RepoRoot)
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	dmRoot := filepath.Clean(filepath.Join(wd, "..", ".."))
	roots = append(roots, FusionRepoInput{RepoID: "darkmatter", Name: "darkmatter", RepoRoot: dmRoot})

	resp, err := BuildCrossRepoFusion(context.Background(), roots)
	if err != nil {
		t.Fatalf("BuildCrossRepoFusion failed: %v", err)
	}
	if resp.AtomicGlobalSnapshot {
		t.Fatalf("atomic_global_snapshot must ALWAYS be false")
	}
	if len(resp.Watermarks) != 4 {
		t.Fatalf("expected 4 independent repo watermarks, got %d", len(resp.Watermarks))
	}
	for _, wm := range resp.Watermarks {
		if wm.Status != "observed" || len(wm.HeadSHA) != 40 || len(wm.TreeSHA) != 40 || len(wm.ManifestSHA256) != 64 {
			t.Fatalf("incomplete watermark for %s: %+v", wm.RepoID, wm)
		}
		t.Logf("watermark %s: branch=%s head=%s ts=%s manifest=%s", wm.RepoID, wm.Branch, wm.HeadShortSHA, wm.CommitTimestamp, wm.ManifestSHA256[:12])
	}

	foundDecapodDactyl := false
	for _, e := range resp.Edges {
		t.Logf("fusion edge: %s (%s) %s -> %s contract=%s decl=%q locked=%q head=%q drift=%v (%s:%d)",
			e.EdgeID, e.Kind, e.FromRepoID, e.ToRepoID, e.ContractName,
			e.DeclaredConstraint, e.LockedVersion, e.TargetHeadVersion, e.VersionDrift,
			e.ConsumerProvenance.File, e.ConsumerProvenance.Line)
		if e.FromRepoID == "darkmatter" && e.ToRepoID == "service" {
			t.Fatalf("FALSE POSITIVE darkmatter -> service edge detected: %+v", e)
		}
		if e.FromRepoID == "decapod" && e.ToRepoID == "dactyl" && e.ContractName == "dactyl-db" {
			foundDecapodDactyl = true
		}
	}
	if !foundDecapodDactyl {
		t.Fatalf("expected decapod -> dactyl dactyl-db manifest edge, got %+v", resp.Edges)
	}
}
