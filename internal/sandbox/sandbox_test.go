package sandbox

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

func TestBuildOverviewAndSimulate_DeterministicEpistemicHonesty(t *testing.T) {
	ctx := context.Background()
	mesh := &manifold.CodebaseMeshResponse{
		Components: []manifold.CodebaseComponentNode{
			{ID: "api/gateway"},
			{ID: "core/billing"},
			{ID: "core/ledger"},
			{ID: "db/migrations"},
		},
		Edges: []manifold.CodebaseDependencyEdge{
			{From: "api/gateway", To: "core/billing"},
			{From: "core/billing", To: "core/ledger"},
			{From: "core/ledger", To: "db/migrations"},
		},
	}
	in := Input{
		RepoID: "acme-core",
		Anchor: sdlc.Anchor{
			RepoID:    "acme-core",
			CommitSHA: "9cda9842b32463a9757f9eb05dfa9ed67929783c",
			HashAlg:   "sha1",
			Branch:    "main",
		},
		Mesh:             mesh,
		CanSimulateLocal: true,
	}

	ov := BuildOverview(ctx, in)
	if ov.SchemaVersion != OverviewSchemaVersion {
		t.Fatalf("unexpected overview schema: %q", ov.SchemaVersion)
	}
	if ov.Authoritative || ov.GrantsReadiness || ov.BypassesDecapodValidate || !ov.ZeroRepoWrites {
		t.Fatalf("overview violated non-authoritative/zero-write contract: %+v", ov)
	}
	if ov.EpistemicLabel != EpistemicLabel || len(ov.Presets) < 4 {
		t.Fatalf("overview missing epistemic label or presets: label=%q presets=%d", ov.EpistemicLabel, len(ov.Presets))
	}

	req := SimulationRequest{
		RepoID: "acme-core",
		Title:  "Combined Breaking SQL + IAM Drift + PQ Check",
		Mutations: []CandidateMutation{
			{
				Kind:        MutationSQLMigration,
				Operation:   "migrate_drop_column",
				Path:        "db/migrations/20261216_drop.sql",
				ComponentID: "core/ledger",
				SQLSnippet:  "ALTER TABLE ledger_events DROP COLUMN legacy_state;",
			},
			{
				Kind:        MutationSecretPolicyChange,
				Operation:   "expand_iam",
				Path:        "infra/terraform/iam.tf",
				ComponentID: "core/billing",
				SlotName:    "LEDGER_HMAC_KEY_REF",
				Principal:   "role/shared-ci",
				Environment: "production",
			},
			{
				Kind:          MutationFileEdit,
				Operation:     "upgrade_pq",
				Path:          "internal/tls/handshake.go",
				ComponentID:   "api/gateway",
				AlgorithmFrom: "RSA-2048",
				AlgorithmTo:   "X25519MLKEM768+ML-DSA-65",
			},
		},
	}

	rep1, err := Simulate(ctx, in, req)
	if err != nil {
		t.Fatalf("Simulate failed: %v", err)
	}
	rep2, err := Simulate(ctx, in, req)
	if err != nil {
		t.Fatalf("Simulate repeat failed: %v", err)
	}
	if rep1.SimulationDigestSHA256 == "" || rep1.SimulationDigestSHA256 != rep2.SimulationDigestSHA256 {
		t.Fatalf("simulation digest not deterministic: %q vs %q", rep1.SimulationDigestSHA256, rep2.SimulationDigestSHA256)
	}
	if rep1.SchemaVersion != ReportSchemaVersion || rep1.Authoritative || rep1.GrantsReadiness || rep1.BypassesDecapodValidate || !rep1.ZeroRepoWrites || rep1.MutatesRepository {
		t.Fatalf("report violated strict epistemic/safety guarantees: %+v", rep1)
	}
	if rep1.BlastRadius.DirectCount < 3 || rep1.BlastRadius.TransitiveCount < 1 {
		t.Fatalf("expected direct + transitive blast radius, got %+v", rep1.BlastRadius)
	}
	if rep1.MigrationImpact.BreakingLockCount != 1 || rep1.MigrationImpact.OverallLockRisk != "high" {
		t.Fatalf("expected high SQL lock risk, got %+v", rep1.MigrationImpact)
	}
	if !rep1.SecretIAMDelta.ZeroSecretValues || rep1.SecretIAMDelta.DriftClassification != "expanded_blast_radius" {
		t.Fatalf("expected expanded_blast_radius with zero secret values, got %+v", rep1.SecretIAMDelta)
	}
	if rep1.PQCBOMDelta.DeltaDirection != "improved" || len(rep1.PQCBOMDelta.TargetFIPSStandards) < 2 {
		t.Fatalf("expected improved PQ-CBOM delta with FIPS-203/204, got %+v", rep1.PQCBOMDelta)
	}
	if rep1.HistoricalPriors.PriorBasis != "unobserved" || rep1.HistoricalPriors.EstimatedLatencyMs != nil {
		t.Fatalf("non-fixture live simulation must leave historical priors unobserved, got %+v", rep1.HistoricalPriors)
	}
	if len(rep1.RemediationDrafts) < 2 {
		t.Fatalf("expected remediation drafts for SQL + IAM findings, got %d", len(rep1.RemediationDrafts))
	}
}

func TestSimulate_RejectsPlaintextSecretsAndInvalidMutationsFailClosed(t *testing.T) {
	ctx := context.Background()
	in := Input{RepoID: "acme-core", Fixture: true}

	if _, err := Simulate(ctx, in, SimulationRequest{}); !errors.Is(err, ErrInvalidSimulationRequest) {
		t.Fatalf("expected ErrInvalidSimulationRequest for empty mutations, got %v", err)
	}
	if _, err := Simulate(ctx, in, SimulationRequest{
		Mutations: []CandidateMutation{{Kind: MutationKind("arbitrary_exec")}},
	}); !errors.Is(err, ErrInvalidSimulationRequest) {
		t.Fatalf("expected ErrInvalidSimulationRequest for unknown kind, got %v", err)
	}

	syntheticKey := strings.Join([]string{"AKIA", "IOSFODNN7", "EXAMPLE"}, "")
	_, err := Simulate(ctx, in, SimulationRequest{
		Mutations: []CandidateMutation{
			{
				Kind:    MutationFileEdit,
				Path:    "config.go",
				Summary: "leaked " + syntheticKey,
			},
		},
	})
	if !errors.Is(err, ErrSecretInputRejected) {
		t.Fatalf("expected ErrSecretInputRejected on plaintext secret, got %v", err)
	}
}
