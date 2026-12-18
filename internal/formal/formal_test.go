package formal

import (
	"context"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

func TestFormalStrata_FiveWayHonestyAndAutomaticDigestInvalidation(t *testing.T) {
	ctx := context.Background()
	headSHA := "9cda9842b32463a9757f9eb05dfa9ed67929783c"
	oldSHA := "5c8b2687567378e6e9ae02309d66317335411109"
	fileDigestOK := sha256Hex("file", "ok")
	fileDigestRecorded := sha256Hex("file", "recorded")
	fileDigestModified := sha256Hex("file", "modified_after_proof")

	obs := []ProofObligation{
		{
			ObligationID:    "ob_1_valid_discharged",
			Title:           "Valid discharged proof with matching commit and file digest",
			Prover:          ProverKani,
			ComponentID:     "internal/server",
			SpecPath:        "proofs/kani/gate.rs",
			RecordedVerdict: VerdictProofObligationDischarged,
			Anchor:          sdlc.Anchor{RepoID: "dm", CommitSHA: headSHA, HashAlg: "sha1"},
			GuardedFiles: []GuardedFileDigest{
				{Path: "internal/server/zero_secret_gate.go", RecordedSHA256: fileDigestOK},
			},
		},
		{
			ObligationID:    "ob_2_diverged_file_digest",
			Title:           "Previously discharged proof whose guarded file changed",
			Prover:          ProverVerus,
			ComponentID:     "internal/crypto",
			SpecPath:        "proofs/verus/kem.rs",
			RecordedVerdict: VerdictProofObligationDischarged,
			Anchor:          sdlc.Anchor{RepoID: "dm", CommitSHA: headSHA, HashAlg: "sha1"},
			GuardedFiles: []GuardedFileDigest{
				{Path: "internal/crypto/kem.go", RecordedSHA256: fileDigestRecorded},
			},
		},
		{
			ObligationID:    "ob_3_commit_drift",
			Title:           "Previously discharged proof anchored to stale commit SHA",
			Prover:          ProverLean,
			ComponentID:     "internal/warroom",
			SpecPath:        "proofs/lean/seq.lean",
			RecordedVerdict: VerdictProofObligationDischarged,
			Anchor:          sdlc.Anchor{RepoID: "dm", CommitSHA: oldSHA, HashAlg: "sha1"},
			GuardedFiles: []GuardedFileDigest{
				{Path: "internal/server/zero_secret_gate.go", RecordedSHA256: fileDigestOK},
			},
		},
		{
			ObligationID:    "ob_4_timeout",
			Title:           "Solver timed out before discharging invariant",
			Prover:          ProverTLAPlus,
			ComponentID:     "internal/delivery",
			SpecPath:        "proofs/tla/delivery.tla",
			RecordedVerdict: VerdictSolverTimeout,
			Anchor:          sdlc.Anchor{RepoID: "dm", CommitSHA: headSHA, HashAlg: "sha1"},
		},
		{
			ObligationID:    "ob_5_unavailable",
			Title:           "Symbolic solver binary not installed",
			Prover:          ProverPropertySymbolic,
			ComponentID:     "internal/manifold",
			SpecPath:        "proofs/sym/graph.spec",
			RecordedVerdict: VerdictSolverUnavailable,
			Anchor:          sdlc.Anchor{RepoID: "dm", CommitSHA: headSHA, HashAlg: "sha1"},
		},
		{
			ObligationID:    "ob_6_counterexample",
			Title:           "Concurrent lease race counterexample found",
			Prover:          ProverTLAPlus,
			ComponentID:     "internal/delivery",
			SpecPath:        "proofs/tla/lease.tla",
			RecordedVerdict: VerdictCounterexampleFound,
			Anchor:          sdlc.Anchor{RepoID: "dm", CommitSHA: headSHA, HashAlg: "sha1"},
			Counterexample: &CounterexampleTrace{
				InvariantViolated: "SingleOwner",
				Path:              "internal/delivery/policy.go",
				Line:              99,
				Steps:             []string{"Step 1", "Step 2"},
			},
		},
	}

	strata := BuildFormalStrata(ctx, StrataInput{
		RepoID:              "dm",
		Anchor:              sdlc.Anchor{RepoID: "dm", CommitSHA: headSHA, HashAlg: "sha1", Branch: "main"},
		RecordedObligations: obs,
		ObservedFileDigests: map[string]string{
			"internal/server/zero_secret_gate.go": fileDigestOK,
			"internal/crypto/kem.go":              fileDigestModified,
		},
	})

	if strata.SchemaVersion != FormalProofSchemaVersion || strata.GrantsReadiness || strata.BypassesDecapodValidate {
		t.Fatalf("unexpected strata envelope: %+v", strata)
	}
	if !strata.NeverConflateTimeoutOrUnavailable || !strata.AutoInvalidateOnDigestDivergence {
		t.Fatalf("missing honesty/invalidation contract flags")
	}
	if strata.Summary.TotalObligations == nil || *strata.Summary.TotalObligations != 6 {
		t.Fatalf("expected 6 obligations, got %+v", strata.Summary)
	}

	if *strata.Summary.DischargedCount != 1 {
		t.Fatalf("expected exactly 1 discharged proof (timeout/unavailable/drifted must NOT count), got %d", *strata.Summary.DischargedCount)
	}
	if *strata.Summary.UnprovenCount != 2 || strata.Summary.InvalidatedByDriftCount != 2 {
		t.Fatalf("expected 2 drift-invalidated unproven proofs, got unproven=%d drift=%d", *strata.Summary.UnprovenCount, strata.Summary.InvalidatedByDriftCount)
	}
	if *strata.Summary.SolverTimeoutCount != 1 || *strata.Summary.SolverUnavailableCount != 1 || *strata.Summary.CounterexampleCount != 1 {
		t.Fatalf("expected 1 timeout, 1 unavailable, 1 counterexample, got %+v", strata.Summary)
	}

	byID := map[string]ProofObligation{}
	for _, o := range strata.Obligations {
		byID[o.ObligationID] = o
	}
	if byID["ob_2_diverged_file_digest"].EffectiveVerdict != VerdictUnproven || byID["ob_2_diverged_file_digest"].InvalidationReason != "guarded_file_digest_mismatch" {
		t.Fatalf("ob_2 must invalidate on guarded_file_digest_mismatch, got %+v", byID["ob_2_diverged_file_digest"])
	}
	if byID["ob_3_commit_drift"].EffectiveVerdict != VerdictUnproven || byID["ob_3_commit_drift"].InvalidationReason != "commit_sha_drift" {
		t.Fatalf("ob_3 must invalidate on commit_sha_drift, got %+v", byID["ob_3_commit_drift"])
	}
	if byID["ob_4_timeout"].EffectiveVerdict != VerdictSolverTimeout {
		t.Fatalf("SolverTimeout must remain SolverTimeout, got %+v", byID["ob_4_timeout"])
	}
	if byID["ob_5_unavailable"].EffectiveVerdict != VerdictSolverUnavailable {
		t.Fatalf("SolverUnavailable must remain SolverUnavailable, got %+v", byID["ob_5_unavailable"])
	}
}

func TestPQAttestationGraphAndStrategicOutcomes(t *testing.T) {
	ctx := context.Background()
	pq := BuildPQAttestationGraph(ctx, PQGraphInput{
		RepoID:  "dm",
		Fixture: true,
	})
	if pq.SchemaVersion != CryptoAgilitySchemaVersion || pq.UpstreamSealSchema != FederatedAttestationSchemaVersion {
		t.Fatalf("unexpected PQ graph schema: %+v", pq)
	}
	if pq.GrantsReadiness || pq.BypassesDecapodValidate || pq.ArchivalHorizonYears != 30 {
		t.Fatalf("PQ graph violated authority/horizon contract: %+v", pq)
	}
	if pq.Summary.FIPS203MLKEMCount == nil || *pq.Summary.FIPS203MLKEMCount < 2 || *pq.Summary.FIPS205SLHDSACount < 1 || *pq.Summary.ClassicalWeakLinkCount < 1 {
		t.Fatalf("expected FIPS 203/204/205 seals and classical weak links, got %+v", pq.Summary)
	}

	outcomes := BuildStrategicOutcomes(ctx, OutcomesInput{
		RepoID:  "dm",
		Fixture: true,
	})
	if outcomes.SchemaVersion != StrategicOutcomesSchemaVersion {
		t.Fatalf("unexpected outcomes schema: %q", outcomes.SchemaVersion)
	}
	if outcomes.GrantsReadiness || outcomes.BypassesDecapodValidate || !outcomes.ZeroEmployeeSurveillance || !outcomes.ZeroSourceCodeClutter || !outcomes.NullNeverZero {
		t.Fatalf("outcomes violated non-surveillance/honesty contract: %+v", outcomes)
	}
	if outcomes.TotalMilestones == nil || *outcomes.TotalMilestones <= 0 || outcomes.TotalVerifiedMilestones == nil {
		t.Fatalf("expected exact integer milestone denominators in fixture mode, got %+v", outcomes)
	}
	if len(outcomes.Initiatives) < 3 || len(outcomes.AutonomousFleetWaves) < 2 {
		t.Fatalf("expected strategic initiatives and autonomous fleet waves, got %d / %d", len(outcomes.Initiatives), len(outcomes.AutonomousFleetWaves))
	}
}
