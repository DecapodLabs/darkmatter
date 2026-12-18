package snapshot

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
)

func TestBuildWorkspaceExplorerAuthoritySeparation(t *testing.T) {
	repoDir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@decapodlabs.local",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@decapodlabs.local",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v (%s)", args, err, string(out))
		}
	}

	runGit("init", "-b", "main")
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod", "managed", "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "main.go"), []byte("package main\n\nfunc Hello() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, ".decapod", "managed", "specs", "ARCHITECTURE.md"), []byte("# Architecture\n\n## Explorer\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, ".decapod", "governance.json"), []byte(`{
		"sections": {
			"plan": {
				"title": "Workspace Explorer",
				"intent": "Bounded read-only workspace observation",
				"state": "APPROVED",
				"spec_reviews": [{"path": ".decapod/managed/specs/ARCHITECTURE.md", "disposition": "updated", "reason": "Added explorer section"}]
			},
			"trajectory": {
				"checks": [{"name": "go-test", "status": "passed"}],
				"active_boundaries": ["Read-only workspace observation"]
			},
			"artifacts": {
				"checkpoints": [{"id": "cp-1", "summary": "Initial explorer checkpoint", "candidate_sha": "abcdef1234567890abcdef1234567890abcdef12"}]
			}
		},
		"claims": {
			"claim-ro": {"status": "verified", "statement": "Zero repository mutation"}
		}
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", ".")
	runGit("commit", "-m", "Baseline commit")

	if err := os.WriteFile(filepath.Join(repoDir, "main.go"), []byte("package main\n\nfunc Hello() { println(\"live\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	snap := FixtureSnapshot()
	exp, err := BuildWorkspaceExplorer(context.Background(), localgit.ObserveWorkspaceOptions{
		RepoRoot:    repoDir,
		InspectPath: "main.go",
	}, &snap)
	if err != nil {
		t.Fatalf("BuildWorkspaceExplorer failed: %v", err)
	}

	if exp.SchemaVersion != WorkspaceExplorerSchema || !exp.ReadOnly {
		t.Fatalf("unexpected schema/read_only: %+v", exp)
	}
	if exp.RawSource.Authority != AuthorityRawObservedSource {
		t.Fatalf("expected raw_source authority=%q, got %q", AuthorityRawObservedSource, exp.RawSource.Authority)
	}
	for _, lf := range exp.RawSource.LiveChanges {
		if lf.Authority != AuthorityRawObservedSource {
			t.Fatalf("live file %s must have authority=%q, got %q", lf.Path, AuthorityRawObservedSource, lf.Authority)
		}
	}
	for _, sp := range exp.RawSource.Specs {
		if sp.Authority != AuthorityRawObservedSource {
			t.Fatalf("spec %s must have authority=%q, got %q", sp.Path, AuthorityRawObservedSource, sp.Authority)
		}
	}
	if exp.RawSource.GovernanceFile.Authority != AuthorityRawObservedSource || !exp.RawSource.GovernanceFile.Present {
		t.Fatalf("governance_file must be raw_observed_source and present")
	}
	for _, sym := range exp.RawSource.SymbolReferences {
		if sym.Authority != AuthorityRawObservedSource {
			t.Fatalf("symbol %s must have authority=%q, got %q", sym.Symbol, AuthorityRawObservedSource, sym.Authority)
		}
	}
	if exp.RawSource.FileAudit == nil || exp.RawSource.FileAudit.Authority != AuthorityRawObservedSource {
		t.Fatalf("file_audit must have authority=%q", AuthorityRawObservedSource)
	}

	if len(exp.Interpretations.SemanticOutcomes) == 0 {
		t.Fatalf("expected semantic outcomes from snapshot capsules")
	}
	for _, out := range exp.Interpretations.SemanticOutcomes {
		if out.Authority != AuthorityPresentationInterpretation {
			t.Fatalf("semantic outcome %s must have authority=%q, got %q", out.CapsuleID, AuthorityPresentationInterpretation, out.Authority)
		}
	}
	if len(exp.Interpretations.GovernanceClaims) < 4 {
		t.Fatalf("expected plan, spec_review, check, boundary, and claim in governance_claims, got %d", len(exp.Interpretations.GovernanceClaims))
	}
	for _, cl := range exp.Interpretations.GovernanceClaims {
		if cl.Authority != AuthorityAgentClaim {
			t.Fatalf("governance claim %s must have authority=%q, got %q", cl.ID, AuthorityAgentClaim, cl.Authority)
		}
	}
	if len(exp.Interpretations.ProofReceipts) == 0 {
		t.Fatalf("expected proof and checkpoint receipts")
	}
	for _, rc := range exp.Interpretations.ProofReceipts {
		if rc.Authority != AuthorityAgentClaim {
			t.Fatalf("proof receipt %s must have authority=%q, got %q", rc.ID, AuthorityAgentClaim, rc.Authority)
		}
	}
}
