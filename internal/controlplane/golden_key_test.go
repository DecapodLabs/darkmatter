package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGoldenKey_FullLifecycleAndHistoryImmutability(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	store := NewStore(StoreOptions{
		Now: func() time.Time {
			cur := now
			now = now.Add(5 * time.Second)
			return cur
		},
	})

	mkIn := func(role Role, aal AALLevel, airGap bool) BuildInput {
		return BuildInput{
			Caller: CallerContext{
				Principal:     "admin@example.invalid",
				Role:          role,
				AAL:           aal,
				OrgID:         "org-gk",
				RepoID:        "acme/service",
				RepositoryKey: "acme/service",
				Environment:   "prod",
				AllowedRepos:  []string{"acme/service"},
			},
			AirGapMode: airGap,
		}
	}

	// Initial readback is not_configured.
	initDetail, pe := store.BuildDomainDetail(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false))
	if pe != nil {
		t.Fatalf("BuildDomainDetail failed: %+v", pe)
	}
	initGK, ok := initDetail.Domain.EffectiveConfig["golden_key"].(GoldenKeyStatus)
	if !ok {
		t.Fatalf("expected GoldenKeyStatus in effective_config.golden_key, got %T", initDetail.Domain.EffectiveConfig["golden_key"])
	}
	if initGK.ProtectionState != GoldenKeyStateNotConfigured || initGK.ActiveEpoch != 0 || len(initGK.EpochHistory) != 0 || initGK.LastVerifiedAdmission != nil {
		t.Fatalf("unexpected initial golden key state: %+v", initGK)
	}

	// 1. Issue golden key (omitted sig_alg defaults to ed25519).
	issueRes, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  0,
			"idempotency_key": "idem-issue-1",
		},
	})
	if pe != nil {
		t.Fatalf("issue_golden_key failed: %+v", pe)
	}
	gk1 := issueRes.UpdatedDomain.EffectiveConfig["golden_key"].(GoldenKeyStatus)
	if gk1.ProtectionState != GoldenKeyStatePendingTargetVerification {
		t.Fatalf("issued key must enter pending_target_verification, never protected directly; got %q", gk1.ProtectionState)
	}
	if gk1.ActiveEpoch != 1 || gk1.SigAlg != GoldenKeySigAlgEd25519 {
		t.Fatalf("unexpected epoch/alg after issue: epoch=%d alg=%q", gk1.ActiveEpoch, gk1.SigAlg)
	}
	if !strings.HasPrefix(gk1.PublicKeyFingerprint, "sha256:") || len(gk1.PublicKeyFingerprint) != 7+64 || gk1.PublicKeyB64 == "" || gk1.KeyID == "" || gk1.ScopeID == "" {
		t.Fatalf("missing non-secret key readback fields: %+v", gk1)
	}
	if gk1.TargetVerifiedAt != "" || gk1.LastVerifiedAdmission != nil {
		t.Fatalf("unverified key must not carry target_verified_at or last_verified_admission: %+v", gk1)
	}
	if len(gk1.EpochHistory) != 1 || gk1.EpochHistory[0].Status != "active" || gk1.EpochHistory[0].Epoch != 1 {
		t.Fatalf("unexpected epoch_history after issue: %+v", gk1.EpochHistory)
	}

	// 2a. Negative-control failure refuses transition to protected.
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionVerifyGoldenKeyTarget,
		Parameters: map[string]any{
			"repository_key":                   "acme/service",
			"expected_epoch":                   1,
			"idempotency_key":                  "idem-verify-neg-fail",
			"unauthorized_candidates_rejected": false,
		},
	}); pe == nil || pe.HTTPStatus != http.StatusPreconditionFailed || pe.Code != ErrCodeTargetVerificationFailed {
		t.Fatalf("expected 412 TARGET_VERIFICATION_FAILED on negative-control failure, got %+v", pe)
	}
	if st := store.GetGoldenKeyStatus("org-gk", "acme/service"); st.ProtectionState != GoldenKeyStatePendingTargetVerification {
		t.Fatalf("state must remain pending_target_verification after negative-control failure, got %q", st.ProtectionState)
	}

	// 2b. Observed negative-control rejection transitions pending_target_verification -> protected.
	verifyRes, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionVerifyGoldenKeyTarget,
		Parameters: map[string]any{
			"repository_key":                   "acme/service",
			"expected_epoch":                   1,
			"idempotency_key":                  "idem-verify-ok",
			"unauthorized_candidates_rejected": true,
			"probe_ref":                        "probe-001",
			"target_ref":                       "refs/heads/main",
		},
	})
	if pe != nil {
		t.Fatalf("verify_golden_key_target failed: %+v", pe)
	}
	gkVerified := verifyRes.UpdatedDomain.EffectiveConfig["golden_key"].(GoldenKeyStatus)
	if gkVerified.ProtectionState != GoldenKeyStateProtected || gkVerified.TargetVerifiedAt == "" || gkVerified.LastVerifiedAdmission == nil {
		t.Fatalf("expected protected state + last_verified_admission after verify: %+v", gkVerified)
	}
	if !gkVerified.LastVerifiedAdmission.UnauthorizedCandidatesRejected || gkVerified.LastVerifiedAdmission.ProbeRef != "probe-001" {
		t.Fatalf("unexpected last_verified_admission: %+v", gkVerified.LastVerifiedAdmission)
	}

	// 3. Algorithm downgrade during rotate is refused (ed25519 -> ecdsa_p256_sha256).
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionRotateGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  1,
			"idempotency_key": "idem-rot-downgrade",
			"sig_alg":         GoldenKeySigAlgECDSAP256SHA256,
		},
	}); pe == nil || pe.HTTPStatus != http.StatusBadRequest || pe.Code != ErrCodeGoldenKeyAlgorithmDowngrade {
		t.Fatalf("expected 400 GOLDEN_KEY_ALGORITHM_DOWNGRADE, got %+v", pe)
	}

	// 4. Rotate with upgrade (ed25519 -> ed25519+ml-dsa-65) advances to epoch 2 and preserves superseded epoch 1.
	rotRes, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionRotateGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  1,
			"idempotency_key": "idem-rot-2",
			"sig_alg":         GoldenKeySigAlgEd25519MLDSA65,
		},
	})
	if pe != nil {
		t.Fatalf("rotate_golden_key failed: %+v", pe)
	}
	gk2 := rotRes.UpdatedDomain.EffectiveConfig["golden_key"].(GoldenKeyStatus)
	if gk2.ActiveEpoch != 2 || gk2.ProtectionState != GoldenKeyStateProtected || gk2.SigAlg != GoldenKeySigAlgEd25519MLDSA65 {
		t.Fatalf("unexpected state after rotate: %+v", gk2)
	}
	if gk2.KeyID == gk1.KeyID || gk2.PublicKeyFingerprint == gk1.PublicKeyFingerprint {
		t.Fatalf("rotated epoch must generate distinct key_id and public_key_fingerprint")
	}
	if len(gk2.EpochHistory) != 2 {
		t.Fatalf("expected 2 immutable epoch_history records, got %d", len(gk2.EpochHistory))
	}
	if gk2.EpochHistory[0].Epoch != 1 || gk2.EpochHistory[0].Status != "superseded" || gk2.EpochHistory[0].SupersededAt == "" || gk2.EpochHistory[0].KeyID != gk1.KeyID || gk2.EpochHistory[0].PublicKeyFingerprint != gk1.PublicKeyFingerprint {
		t.Fatalf("superseded epoch 1 was not preserved immutably: %+v", gk2.EpochHistory[0])
	}
	if gk2.EpochHistory[1].Epoch != 2 || gk2.EpochHistory[1].Status != "active" || gk2.EpochHistory[1].KeyID != gk2.KeyID {
		t.Fatalf("active epoch 2 record invalid: %+v", gk2.EpochHistory[1])
	}

	// 5. Revoke requires non-empty reason.
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionRevokeGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  2,
			"idempotency_key": "idem-rev-empty",
			"reason":          "   ",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusBadRequest || pe.Code != ErrCodeInvalidRequest {
		t.Fatalf("expected 400 on empty revoke reason, got %+v", pe)
	}

	// 6. Revoke succeeds and preserves both superseded epoch 1 and revoked epoch 2.
	revRes, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionRevokeGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  2,
			"idempotency_key": "idem-rev-2",
			"reason":          "key_compromise_drill",
		},
	})
	if pe != nil {
		t.Fatalf("revoke_golden_key failed: %+v", pe)
	}
	gkRev := revRes.UpdatedDomain.EffectiveConfig["golden_key"].(GoldenKeyStatus)
	if gkRev.ProtectionState != GoldenKeyStateRevoked || len(gkRev.EpochHistory) != 2 {
		t.Fatalf("unexpected state after revoke: %+v", gkRev)
	}
	if gkRev.EpochHistory[0].Status != "superseded" || gkRev.EpochHistory[1].Status != "revoked" || gkRev.EpochHistory[1].RevokeReason != "key_compromise_drill" || gkRev.EpochHistory[1].RevokedAt == "" {
		t.Fatalf("epoch_history did not preserve superseded + revoked records immutably: %+v", gkRev.EpochHistory)
	}

	// 7. Subsequent rotate after revoke is strictly forbidden.
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionRotateGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  2,
			"idempotency_key": "idem-rot-after-revoke",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusConflict || pe.Code != ErrCodeGoldenKeyRevoked {
		t.Fatalf("expected 409 GOLDEN_KEY_REVOKED on rotate after revoke, got %+v", pe)
	}

	// 8. Re-issue after revoke is also forbidden.
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  0,
			"idempotency_key": "idem-issue-after-revoke",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusConflict || pe.Code != ErrCodeGoldenKeyRevoked {
		t.Fatalf("expected 409 GOLDEN_KEY_REVOKED on re-issue after revoke, got %+v", pe)
	}

	// 9. Exact idempotent replay of the original issue returns the EXACT original receipt without mutating state.
	replayRes, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  0,
			"idempotency_key": "idem-issue-1",
		},
	})
	if pe != nil {
		t.Fatalf("exact idempotent replay failed: %+v", pe)
	}
	if replayRes.Receipt.ReceiptID != issueRes.Receipt.ReceiptID ||
		replayRes.Receipt.ReceiptSHA256 != issueRes.Receipt.ReceiptSHA256 ||
		replayRes.Receipt.Sequence != issueRes.Receipt.Sequence {
		t.Fatalf("idempotent replay did not return exact original receipt: got %+v want %+v", replayRes.Receipt, issueRes.Receipt)
	}

	// 10. Idempotency conflict on same key with differing payload.
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/service",
			"expected_epoch":  0,
			"idempotency_key": "idem-issue-1",
			"sig_alg":         GoldenKeySigAlgEd25519MLDSA65,
		},
	}); pe == nil || pe.HTTPStatus != http.StatusConflict || pe.Code != ErrCodeIdempotencyConflict {
		t.Fatalf("expected 409 idempotency_conflict on differing payload, got %+v", pe)
	}

	if !store.VerifyReceiptChain() {
		t.Fatalf("receipt hash chain verification failed")
	}

	raw, _ := json.Marshal(gkRev)
	rawStr := string(raw)
	for _, forbidden := range []string{"private_key", "kms_key_ref", "kms_arn", "signing_secret", "PRIVATE KEY", "\u2014"} {
		if strings.Contains(rawStr, forbidden) {
			t.Fatalf("golden_key status JSON leaked forbidden token %q: %s", forbidden, rawStr)
		}
	}
}

func TestGoldenKey_CASRaceRBACAAL2AirGapSuspendedAndAlgorithmAllowlist(t *testing.T) {
	ctx := context.Background()
	store := NewStore(StoreOptions{
		Now: func() time.Time { return time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC) },
	})

	mkIn := func(role Role, aal AALLevel, airGap, remote bool) BuildInput {
		return BuildInput{
			Caller: CallerContext{
				Principal:          "user@example.invalid",
				Role:               role,
				AAL:                aal,
				OrgID:              "org-race",
				RepoID:             "acme/race",
				RepositoryKey:      "acme/race",
				Environment:        "prod",
				AllowedRepos:       []string{"acme/race"},
				RemoteViewReadOnly: remote,
			},
			AirGapMode: airGap,
		}
	}

	// Unsupported algorithm refused on issue.
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/race",
			"expected_epoch":  0,
			"idempotency_key": "idem-bad-alg",
			"sig_alg":         "rsa1024",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusBadRequest || pe.Code != ErrCodeGoldenKeyAlgorithmDowngrade {
		t.Fatalf("expected 400 GOLDEN_KEY_ALGORITHM_DOWNGRADE for rsa1024, got %+v", pe)
	}

	// CAS mismatch on issue (expected_epoch != 0).
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/race",
			"expected_epoch":  3,
			"idempotency_key": "idem-bad-epoch",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusConflict || pe.Code != ErrCodeEpochConflict {
		t.Fatalf("expected 409 EPOCH_CONFLICT for expected_epoch=3 on unconfigured repo, got %+v", pe)
	}

	// RBAC: Contributor & Overseer & RemoteView refused, Org Admin AAL1 requires step-up.
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleContributor, AAL2, false, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/race",
			"expected_epoch":  0,
			"idempotency_key": "idem-contrib",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeOrgAdminRequired {
		t.Fatalf("contributor expected 403 ORG_ADMIN_REQUIRED, got %+v", pe)
	}

	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOverseer, AAL2, false, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/race",
			"expected_epoch":  0,
			"idempotency_key": "idem-overseer",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeControlPlaneReadOnly {
		t.Fatalf("overseer expected 403 CONTROL_PLANE_READ_ONLY, got %+v", pe)
	}

	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false, true), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/race",
			"expected_epoch":  0,
			"idempotency_key": "idem-remote",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeControlPlaneReadOnly {
		t.Fatalf("remote view expected 403 CONTROL_PLANE_READ_ONLY, got %+v", pe)
	}

	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL1, false, false), MutationRequest{
		Action: ActionIssueGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/race",
			"expected_epoch":  0,
			"idempotency_key": "idem-aal1",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeAAL2StepUpRequired || !pe.StepUpRequired {
		t.Fatalf("org_admin aal1 expected 403 AAL2_STEP_UP_REQUIRED, got %+v", pe)
	}

	// Air-gap fail-closed blocks remote mutations even for Org Admin AAL2.
	for _, action := range []string{ActionIssueGoldenKey, ActionVerifyGoldenKeyTarget, ActionRotateGoldenKey, ActionRevokeGoldenKey} {
		if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, true, false), MutationRequest{
			Action: action,
			Parameters: map[string]any{
				"repository_key":  "acme/race",
				"expected_epoch":  0,
				"idempotency_key": "idem-airgap-" + action,
				"reason":          "test",
			},
		}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeUnsupportedInAirGap {
			t.Fatalf("air-gap %s expected 403 unsupported_in_air_gap, got %+v", action, pe)
		}
	}

	// Concurrent CAS race: 8 goroutines attempt issue_golden_key at expected_epoch=0; exactly 1 wins, 7 get EPOCH_CONFLICT.
	const workers = 8
	var wg sync.WaitGroup
	results := make(chan string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false, false), MutationRequest{
				Action: ActionIssueGoldenKey,
				Parameters: map[string]any{
					"repository_key":  "acme/race",
					"expected_epoch":  0,
					"idempotency_key": fmt.Sprintf("idem-race-%d", idx),
					"sig_alg":         GoldenKeySigAlgECDSAP256SHA256,
				},
			})
			if pe == nil {
				results <- "ok"
			} else {
				results <- pe.Code
			}
		}(i)
	}
	wg.Wait()
	close(results)
	wins := 0
	conflicts := 0
	for code := range results {
		switch code {
		case "ok":
			wins++
		case ErrCodeEpochConflict:
			conflicts++
		default:
			t.Fatalf("unexpected concurrent CAS result: %q", code)
		}
	}
	if wins != 1 || conflicts != workers-1 {
		t.Fatalf("expected 1 win and %d EPOCH_CONFLICT, got wins=%d conflicts=%d", workers-1, wins, conflicts)
	}

	// Contributor and Overseer receive read-only non-secret status with zero mutating actions.
	for _, role := range []Role{RoleContributor, RoleOverseer} {
		det, pe := store.BuildDomainDetail(ctx, DomainCloudKMSPQ, mkIn(role, AAL1, false, false))
		if pe != nil {
			t.Fatalf("readback for %s failed: %+v", role, pe)
		}
		if len(det.Domain.Actions) != 0 || !det.Domain.ReadOnly {
			t.Fatalf("role %s must receive read-only cloud_kms_pq view, got actions=%d ro=%v", role, len(det.Domain.Actions), det.Domain.ReadOnly)
		}
		gk, ok := det.Domain.EffectiveConfig["golden_key"].(GoldenKeyStatus)
		if !ok || gk.ActiveEpoch != 1 || gk.ProtectionState != GoldenKeyStatePendingTargetVerification || !strings.HasPrefix(gk.PublicKeyFingerprint, "sha256:") {
			t.Fatalf("role %s missing non-secret golden_key readback: %+v", role, det.Domain.EffectiveConfig["golden_key"])
		}
	}

	// Suspended state blocks rotation.
	if pe := store.SuspendGoldenKey("org-race", "acme/race", "policy_hold"); pe != nil {
		t.Fatalf("SuspendGoldenKey failed: %+v", pe)
	}
	if _, pe := store.ExecuteMutation(ctx, DomainCloudKMSPQ, mkIn(RoleOrgAdmin, AAL2, false, false), MutationRequest{
		Action: ActionRotateGoldenKey,
		Parameters: map[string]any{
			"repository_key":  "acme/race",
			"expected_epoch":  1,
			"idempotency_key": "idem-rot-suspended",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusConflict || pe.Code != ErrCodeGoldenKeySuspended {
		t.Fatalf("expected 409 GOLDEN_KEY_SUSPENDED when suspended, got %+v", pe)
	}
}
