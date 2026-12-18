package delivery

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	dlvSHA1   = "1111111111111111111111111111111111111111"
	dlvPrev   = "2222222222222222222222222222222222222222"
	dlvSHA256 = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

func validProof(repoID, sha, alg string, now time.Time) *ValidationProofReceipt {
	return &ValidationProofReceipt{
		ReceiptID:        "val_rcpt_001",
		RepoID:           repoID,
		CommitSHA:        sha,
		HashAlg:          alg,
		PublicationReady: true,
		FailCount:        0,
		ValidatedAt:      now.Add(-5 * time.Minute).UTC().Format(time.RFC3339),
		ExpiresAt:        now.Add(2 * time.Hour).UTC().Format(time.RFC3339),
		ProofDigest:      "sha256:verified-digest",
		Source:           "decapod_validate",
	}
}

func TestObserveOnlyDefaultIsFailClosedAndAllowsDryRunPreview(t *testing.T) {
	now := time.Date(2026, 12, 15, 21, 0, 0, 0, time.UTC)
	var dispatched atomic.Int32
	plane := NewPlane(PlaneOptions{
		Now: func() time.Time { return now },
		Dispatcher: func(_ context.Context, _ string, call AdapterCall) (AdapterResult, error) {
			if call.Action == ActionExecute || call.Action == ActionRollback {
				dispatched.Add(1)
			}
			return AdapterResult{Outcome: "dry_run", ReadbackVerdict: "not_applicable", PlanDigest: "sha256:dry", Summary: "ok"}, nil
		},
	})

	pol := plane.GetPolicy("repo-a", "prod")
	if pol.EffectiveMode != ModeObserveOnly || pol.MutationsAllowed || pol.HooksAllowed || pol.GrantsReadiness {
		t.Fatalf("unexpected default policy: %+v", pol)
	}

	target := TargetRef{RepoID: "repo-a", Environment: "prod", CommitSHA: dlvSHA1, HashAlg: "sha1", Branch: "main"}
	proof := validProof("repo-a", dlvSHA1, "sha1", now)

	prevRec, pe := plane.Preview(context.Background(), DeliveryRequest{
		Target:    target,
		AdapterID: "argocd",
		Operator:  OperatorAuth{Principal: "alice@example.com"},
	})
	if pe != nil {
		t.Fatalf("preview failed in observe_only: %v", pe)
	}
	if prevRec.Outcome != "dry_run" || prevRec.GrantsReadiness {
		t.Fatalf("unexpected preview receipt: %+v", prevRec)
	}

	execRec, execErr := plane.Execute(context.Background(), DeliveryRequest{
		Target:    target,
		AdapterID: "argocd",
		Proof:     proof,
		Operator:  OperatorAuth{Principal: "alice@example.com", Role: "release-operator"},
	})
	if execErr == nil || execErr.HTTPStatus != http.StatusForbidden || execErr.Code != ErrCodeDeliveryExecutionDisabled {
		t.Fatalf("execute in observe_only expected 403 DELIVERY_EXECUTION_DISABLED, got %+v", execErr)
	}
	if execRec.Decision != "denied" || execRec.ErrorCode != ErrCodeDeliveryExecutionDisabled || execRec.GrantsReadiness {
		t.Fatalf("unexpected denied receipt: %+v", execRec)
	}

	_, rbErr := plane.Rollback(context.Background(), DeliveryRequest{
		Target:      target,
		AdapterID:   "argocd",
		PreviousSHA: dlvPrev,
		Proof:       proof,
		Operator:    OperatorAuth{Principal: "alice@example.com"},
	})
	if rbErr == nil || rbErr.HTTPStatus != http.StatusForbidden || rbErr.Code != ErrCodeDeliveryExecutionDisabled {
		t.Fatalf("rollback in observe_only expected 403 DELIVERY_EXECUTION_DISABLED, got %+v", rbErr)
	}

	_, hkErr := plane.EmitHook(context.Background(), HookRequest{
		Target:    target,
		AdapterID: "argocd",
		Trigger:   TriggerOnVerifiedMerge,
		Proof:     proof,
	})
	if hkErr == nil || hkErr.HTTPStatus != http.StatusForbidden || hkErr.Code != ErrCodeDeliveryExecutionDisabled {
		t.Fatalf("hook in observe_only expected 403 DELIVERY_EXECUTION_DISABLED, got %+v", hkErr)
	}

	if dispatched.Load() != 0 {
		t.Fatalf("mutating adapter was dispatched %d times in observe_only!", dispatched.Load())
	}
	if !plane.VerifyReceiptChain() {
		t.Fatalf("receipt hash chain failed verification")
	}
}

func TestOperatorGovernedExecuteEnforcesValidationProofAllowlistOperatorAndKillSwitch(t *testing.T) {
	now := time.Date(2026, 12, 15, 21, 0, 0, 0, time.UTC)
	plane := NewPlane(PlaneOptions{
		Now: func() time.Time { return now },
		Policies: []EnvironmentPolicy{
			{
				RepoID:              "repo-a",
				Environment:         "prod",
				Mode:                ModeOperatorGovernedExecute,
				AllowedAdapters:     []string{"argocd", "terraform", "cloudformation", "pulumi", "spinnaker", "jenkins", "buildkite", "github_actions"},
				AllowedOperators:    []string{"alice@example.com"},
				AllowedRoles:        []string{"release-operator"},
				MaxProofAgeSeconds:  3600,
				RequireDryRunDigest: true,
			},
		},
	})

	target := TargetRef{RepoID: "repo-a", Environment: "prod", CommitSHA: dlvSHA256, HashAlg: "sha256", Branch: "main"}
	prevRec, pe := plane.Preview(context.Background(), DeliveryRequest{
		Target:    target,
		AdapterID: "terraform",
		Operator:  OperatorAuth{Principal: "alice@example.com", Role: "release-operator"},
	})
	if pe != nil || prevRec.PlanDigest == "" {
		t.Fatalf("preview failed: %v", pe)
	}

	op := OperatorAuth{Principal: "alice@example.com", Role: "release-operator", DryRunDigest: prevRec.PlanDigest}

	if _, err := plane.Execute(context.Background(), DeliveryRequest{Target: target, AdapterID: "terraform", Operator: op}); err == nil || err.Code != ErrCodeValidationProofMissing {
		t.Fatalf("missing proof: got %+v", err)
	}

	notReady := validProof("repo-a", dlvSHA256, "sha256", now)
	notReady.PublicationReady = false
	if _, err := plane.Execute(context.Background(), DeliveryRequest{Target: target, AdapterID: "terraform", Proof: notReady, Operator: op}); err == nil || err.Code != ErrCodeValidationProofNotReady {
		t.Fatalf("not ready proof: got %+v", err)
	}

	wrongSHA := validProof("repo-a", dlvSHA1, "sha1", now)
	if _, err := plane.Execute(context.Background(), DeliveryRequest{Target: target, AdapterID: "terraform", Proof: wrongSHA, Operator: op}); err == nil || err.Code != ErrCodeValidationProofCommitMismatch {
		t.Fatalf("wrong SHA proof: got %+v", err)
	}

	expired := validProof("repo-a", dlvSHA256, "sha256", now.Add(-2*time.Hour))
	if _, err := plane.Execute(context.Background(), DeliveryRequest{Target: target, AdapterID: "terraform", Proof: expired, Operator: op}); err == nil || err.Code != ErrCodeValidationProofExpired {
		t.Fatalf("expired proof: got %+v", err)
	}

	if _, err := plane.Execute(context.Background(), DeliveryRequest{
		Target:    target,
		AdapterID: "terraform",
		Proof:     validProof("repo-a", dlvSHA256, "sha256", now),
		Operator:  OperatorAuth{Principal: "mallory@example.com", Role: "release-operator", DryRunDigest: prevRec.PlanDigest},
	}); err == nil || err.Code != ErrCodeOperatorUnauthorized {
		t.Fatalf("unauthorized operator: got %+v", err)
	}

	if _, err := plane.Execute(context.Background(), DeliveryRequest{
		Target:    target,
		AdapterID: "terraform",
		Proof:     validProof("repo-a", dlvSHA256, "sha256", now),
		Operator:  OperatorAuth{Principal: "alice@example.com", Role: "release-operator", DryRunDigest: "sha256:wrong"},
	}); err == nil || err.Code != ErrCodeInvalidRequest {
		t.Fatalf("wrong dry_run_digest: got %+v", err)
	}

	goodProof := validProof("repo-a", dlvSHA256, "sha256", now)
	rec, err := plane.Execute(context.Background(), DeliveryRequest{
		Target:    target,
		AdapterID: "terraform",
		Proof:     goodProof,
		Operator:  op,
	})
	if err != nil {
		t.Fatalf("authorized execute failed: %v", err)
	}
	if rec.Decision != "allowed" || rec.Outcome != "succeeded" || rec.ReadbackVerdict != "verified" || rec.GrantsReadiness {
		t.Fatalf("unexpected authorized receipt: %+v", rec)
	}

	ksPol, ksRec := plane.EngageKillSwitch("repo-a", "prod", "oncall@example.com", "canary error spike")
	if ksPol.EffectiveMode != ModeObserveOnly || !ksPol.Policy.KillSwitchActive || ksRec.Action != ActionKillSwitch {
		t.Fatalf("unexpected kill-switch state: %+v %+v", ksPol, ksRec)
	}
	if _, err := plane.Execute(context.Background(), DeliveryRequest{
		Target:    target,
		AdapterID: "terraform",
		Proof:     goodProof,
		Operator:  op,
	}); err == nil || err.HTTPStatus != http.StatusForbidden || err.Code != ErrCodeDeliveryExecutionDisabled {
		t.Fatalf("expected 403 DELIVERY_EXECUTION_DISABLED after kill-switch, got %+v", err)
	}
	if !plane.VerifyReceiptChain() {
		t.Fatalf("receipt hash chain broken")
	}
}

func TestAutonomousHookDeliverySignedIdempotentAndPauseable(t *testing.T) {
	now := time.Date(2026, 12, 15, 21, 0, 0, 0, time.UTC)
	var dispatchCount atomic.Int32
	plane := NewPlane(PlaneOptions{
		Now:        func() time.Time { return now },
		SigningKey: []byte("test-host-only-hmac-signing-key-32b!"),
		KeyID:      "test-key-01",
		Dispatcher: func(_ context.Context, _ string, _ AdapterCall) (AdapterResult, error) {
			dispatchCount.Add(1)
			return AdapterResult{Outcome: "hook_emitted", ReadbackVerdict: "verified", ExternalRunID: "ext-1", Summary: "dispatched"}, nil
		},
		Policies: []EnvironmentPolicy{
			{
				RepoID:              "repo-a",
				Environment:         "staging",
				Mode:                ModeAutonomousHookDelivery,
				AllowedAdapters:     []string{"argocd", "buildkite"},
				AllowedHookTriggers: []HookTrigger{TriggerOnVerifiedMerge, TriggerOnCanaryRegressionRollback},
			},
		},
	})

	target := TargetRef{RepoID: "repo-a", Environment: "staging", CommitSHA: dlvSHA1, HashAlg: "sha1", Branch: "main"}
	proof := validProof("repo-a", dlvSHA1, "sha1", now)

	if _, err := plane.Execute(context.Background(), DeliveryRequest{
		Target: target, AdapterID: "argocd", Proof: proof, Operator: OperatorAuth{Principal: "alice"},
	}); err == nil || err.Code != ErrCodeExecutionModeMismatch {
		t.Fatalf("direct execute in Mode 3 expected EXECUTION_MODE_MISMATCH, got %+v", err)
	}

	req := HookRequest{
		Target:    target,
		AdapterID: "argocd",
		Trigger:   TriggerOnVerifiedMerge,
		Proof:     proof,
	}
	res1, err := plane.EmitHook(context.Background(), req)
	if err != nil {
		t.Fatalf("first EmitHook failed: %v", err)
	}
	if res1.Deduplicated || res1.Envelope.SchemaVersion != HookEnvelopeSchemaVersion || res1.Envelope.GrantsReadiness {
		t.Fatalf("unexpected first hook result: %+v", res1)
	}
	if !plane.VerifyHookSignature(res1.Envelope) {
		t.Fatalf("hook HMAC-SHA256 signature failed verification")
	}

	tampered := res1.Envelope
	tampered.Target.Environment = "prod"
	if plane.VerifyHookSignature(tampered) {
		t.Fatalf("tampered hook envelope verified unexpectedly!")
	}

	res2, err := plane.EmitHook(context.Background(), req)
	if err != nil {
		t.Fatalf("replayed EmitHook failed: %v", err)
	}
	if !res2.Deduplicated || res2.Envelope.EnvelopeID != res1.Envelope.EnvelopeID || res2.Envelope.IdempotencyKey != res1.Envelope.IdempotencyKey {
		t.Fatalf("expected deduplicated replay matching %s, got %+v", res1.Envelope.EnvelopeID, res2)
	}
	if dispatchCount.Load() != 1 {
		t.Fatalf("expected exactly 1 BYO dispatch across idempotent replay, got %d", dispatchCount.Load())
	}

	plane.PauseHooks("repo-a", "staging", "oncall", "maintenance window", true)
	if _, err := plane.EmitHook(context.Background(), HookRequest{
		Target: target, AdapterID: "buildkite", Trigger: TriggerOnCanaryRegressionRollback, PreviousSHA: dlvPrev, Proof: proof,
	}); err == nil || err.Code != ErrCodeHooksPaused {
		t.Fatalf("expected HOOKS_PAUSED, got %+v", err)
	}
}

func TestAll8BYOAdaptersUnknownOutcomeSecretScrubbingAndRaceSafety(t *testing.T) {
	now := time.Date(2026, 12, 15, 21, 0, 0, 0, time.UTC)
	expectedAdapters := []string{"argocd", "buildkite", "cloudformation", "github_actions", "jenkins", "pulumi", "spinnaker", "terraform"}

	plane := NewPlane(PlaneOptions{
		Now: func() time.Time { return now },
		Policies: []EnvironmentPolicy{
			{
				RepoID:          "repo-all",
				Environment:     "staging",
				Mode:            ModeOperatorGovernedExecute,
				AllowedAdapters: expectedAdapters,
			},
		},
	})

	list := plane.ListAdapters()
	if list.Total != 8 || len(list.Adapters) != 8 {
		t.Fatalf("expected 8 BYO adapters, got %d", list.Total)
	}
	for i, want := range expectedAdapters {
		if list.Adapters[i].ID != want || list.Adapters[i].ExecutorSchema != ExecutorSchemaVersion || !list.Adapters[i].ZeroLockIn {
			t.Fatalf("adapter[%d] = %+v, want %q", i, list.Adapters[i], want)
		}
	}

	synthCanary := "DARKMATTER_SECRET" + "_CANARY_DLV_77"
	target := TargetRef{RepoID: "repo-all", Environment: "staging", CommitSHA: dlvSHA1, HashAlg: "sha1"}
	proof := validProof("repo-all", dlvSHA1, "sha1", now)
	op := OperatorAuth{Principal: "release-bot@example.com", Role: "operator"}

	var wg sync.WaitGroup
	for _, id := range expectedAdapters {
		wg.Add(1)
		go func(adapterID string) {
			defer wg.Done()
			req := DeliveryRequest{
				Target:      target,
				AdapterID:   adapterID,
				PreviousSHA: dlvPrev,
				Parameters:  map[string]string{"cluster": "us-east", "secret_token": synthCanary},
				Proof:       proof,
				Operator:    op,
			}
			if _, err := plane.Preview(context.Background(), req); err != nil {
				t.Errorf("%s preview: %v", adapterID, err)
			}
			rec, err := plane.Execute(context.Background(), req)
			if err != nil {
				t.Errorf("%s execute: %v", adapterID, err)
			}
			if strings.Contains(rec.Summary, synthCanary) || rec.Metadata["param_secret_token"] != "" {
				t.Errorf("%s leaked secret param in receipt: %+v", adapterID, rec)
			}
			if _, err := plane.Rollback(context.Background(), req); err != nil {
				t.Errorf("%s rollback: %v", adapterID, err)
			}
		}(id)
	}
	wg.Wait()

	if !plane.VerifyReceiptChain() {
		t.Fatalf("receipt hash chain failed after concurrent 8-adapter executions")
	}

	ambigPlane := NewPlane(PlaneOptions{
		Now: func() time.Time { return now },
		Dispatcher: func(_ context.Context, _ string, _ AdapterCall) (AdapterResult, error) {
			return AdapterResult{}, ErrAmbiguousTransport
		},
		Policies: []EnvironmentPolicy{
			{RepoID: "repo-all", Environment: "staging", Mode: ModeOperatorGovernedExecute, AllowedAdapters: []string{"argocd"}},
		},
	})
	ambigRec, err := ambigPlane.Execute(context.Background(), DeliveryRequest{
		Target: target, AdapterID: "argocd", Proof: proof, Operator: op,
	})
	if err != nil {
		t.Fatalf("ambiguous execute returned policy error: %v", err)
	}
	if ambigRec.Decision != "unknown_outcome" || ambigRec.Outcome != "unknown_outcome" || ambigRec.ReadbackVerdict != "unknown_outcome" {
		t.Fatalf("expected unknown_outcome on ambiguous transport, got %+v", ambigRec)
	}
}
