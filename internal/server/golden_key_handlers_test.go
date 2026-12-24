package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/controlplane"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
)

func TestControlPlaneGoldenKeyHTTP_LifecycleCASIdempotencyRBACZeroSecretAndAirGap(t *testing.T) {
	const validToken = "amnion-gk-loopback-token"

	cpStore := controlplane.NewStore(controlplane.StoreOptions{})
	h := NewHandler(Options{
		Provider:          &FixtureProvider{},
		DeliveryPlane:     delivery.NewPlane(delivery.PlaneOptions{}),
		ControlPlaneStore: cpStore,
		VerifyAmnionToken: func(tok string) bool { return tok == validToken },
	})

	postGK := func(role, aal string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/control-plane/domain/cloud_kms_pq", bytes.NewReader(raw))
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(amnionbridge.SessionTokenHeader, validToken)
		if role != "" {
			req.Header.Set("X-Darkmatter-Role", role)
		}
		if aal != "" {
			req.Header.Set("X-Darkmatter-AAL", aal)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	getGK := func(role, aal, repoKey string) *httptest.ResponseRecorder {
		path := "/api/v1/control-plane/domain/cloud_kms_pq?role=" + role + "&aal=" + aal
		if repoKey != "" {
			path += "&repository_key=" + repoKey
		}
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Host = "127.0.0.1:3000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. AAL1 refused with AAL2_STEP_UP_REQUIRED.
	if rec := postGK("org_admin", "aal1", map[string]any{
		"action": controlplane.ActionIssueGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  0,
			"idempotency_key": "http-aal1",
		},
	}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), controlplane.ErrCodeAAL2StepUpRequired) {
		t.Fatalf("org_admin aal1 expected 403 AAL2_STEP_UP_REQUIRED, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Contributor & Overseer refused on POST (403).
	if rec := postGK("contributor", "aal2", map[string]any{
		"action": controlplane.ActionIssueGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  0,
			"idempotency_key": "http-contrib",
		},
	}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), controlplane.ErrCodeOrgAdminRequired) {
		t.Fatalf("contributor POST expected 403 ORG_ADMIN_REQUIRED, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := postGK("overseer", "aal2", map[string]any{
		"action": controlplane.ActionIssueGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  0,
			"idempotency_key": "http-overseer",
		},
	}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), controlplane.ErrCodeControlPlaneReadOnly) {
		t.Fatalf("overseer POST expected 403 CONTROL_PLANE_READ_ONLY, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. ZeroSecretGate blocks request payloads containing private_key, kms_key_ref, kms_arn, signing_secret, or PEM private key blocks.
	secretPayloads := []struct {
		name   string
		params map[string]any
		needle string
	}{
		{
			name: "private_key",
			params: map[string]any{
				"repository_key":  "fixture",
				"expected_epoch":  0,
				"idempotency_key": "sec-1",
				"private_key":     "raw-ed25519-priv-bytes-001",
			},
			needle: "raw-ed25519-priv-bytes-001",
		},
		{
			name: "kms_key_ref",
			params: map[string]any{
				"repository_key":  "fixture",
				"expected_epoch":  0,
				"idempotency_key": "sec-2",
				"kms_key_ref":     "kms-handle-secret-002",
			},
			needle: "kms-handle-secret-002",
		},
		{
			name: "kms_arn",
			params: map[string]any{
				"repository_key":  "fixture",
				"expected_epoch":  0,
				"idempotency_key": "sec-3",
				"kms_arn":         "arn:aws:kms:us-east-1:111122223333:key/1234abcd",
			},
			needle: "111122223333",
		},
		{
			name: "signing_secret",
			params: map[string]any{
				"repository_key":  "fixture",
				"expected_epoch":  0,
				"idempotency_key": "sec-4",
				"signing_secret":  "hmac-signing-secret-004",
			},
			needle: "hmac-signing-secret-004",
		},
		{
			name: "pem_private_key_block",
			params: map[string]any{
				"repository_key":  "fixture",
				"expected_epoch":  0,
				"idempotency_key": "sec-5",
				"reason":          "-----BEGIN " + "PRIVATE KEY-----\nMC4CAQAwBQYDK2Vw",
			},
			needle: "MC4CAQAwBQYDK2Vw",
		},
	}
	for _, tc := range secretPayloads {
		rec := postGK("org_admin", "aal2", map[string]any{
			"action":     controlplane.ActionIssueGoldenKey,
			"parameters": tc.params,
		})
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), controlplane.ErrCodePlaintextSecretForbidden) {
			t.Fatalf("request secret %s expected 400 PLAINTEXT_SECRET_FORBIDDEN, got %d (%s)", tc.name, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), tc.needle) {
			t.Fatalf("request secret %s echoed secret value in response!", tc.name)
		}
	}

	// 4. Issue -> Verify Target -> Rotate -> Revoke -> Rotate refused.
	recIssue := postGK("org_admin", "aal2", map[string]any{
		"action": controlplane.ActionIssueGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  0,
			"idempotency_key": "http-issue-1",
			"sig_alg":         controlplane.GoldenKeySigAlgEd25519,
		},
	})
	if recIssue.Code != http.StatusOK || recIssue.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("issue_golden_key expected 200+enforced, got %d (%s)", recIssue.Code, recIssue.Body.String())
	}
	var issueResp controlplane.MutationResponse
	if err := json.Unmarshal(recIssue.Body.Bytes(), &issueResp); err != nil {
		t.Fatalf("decode issue response: %v", err)
	}
	gkMap := issueResp.UpdatedDomain.EffectiveConfig["golden_key"].(map[string]any)
	if gkMap["protection_state"] != controlplane.GoldenKeyStatePendingTargetVerification || gkMap["active_epoch"].(float64) != 1 {
		t.Fatalf("unexpected golden_key after issue: %+v", gkMap)
	}

	// Idempotent replay returns exact original receipt.
	recReplay := postGK("org_admin", "aal2", map[string]any{
		"action": controlplane.ActionIssueGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  0,
			"idempotency_key": "http-issue-1",
			"sig_alg":         controlplane.GoldenKeySigAlgEd25519,
		},
	})
	if recReplay.Code != http.StatusOK {
		t.Fatalf("idempotent replay expected 200, got %d (%s)", recReplay.Code, recReplay.Body.String())
	}
	var replayResp controlplane.MutationResponse
	_ = json.Unmarshal(recReplay.Body.Bytes(), &replayResp)
	if replayResp.Receipt.ReceiptID != issueResp.Receipt.ReceiptID || replayResp.Receipt.ReceiptSHA256 != issueResp.Receipt.ReceiptSHA256 {
		t.Fatalf("HTTP replay did not preserve exact original receipt")
	}

	// Idempotency conflict returns 409 idempotency_conflict.
	if recConflict := postGK("org_admin", "aal2", map[string]any{
		"action": controlplane.ActionIssueGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  0,
			"idempotency_key": "http-issue-1",
			"sig_alg":         controlplane.GoldenKeySigAlgEd25519MLDSA65,
		},
	}); recConflict.Code != http.StatusConflict || !strings.Contains(recConflict.Body.String(), controlplane.ErrCodeIdempotencyConflict) {
		t.Fatalf("idempotency conflict expected 409 idempotency_conflict, got %d (%s)", recConflict.Code, recConflict.Body.String())
	}

	// Verify target transitions pending_target_verification -> protected.
	recVerify := postGK("org_admin", "aal2", map[string]any{
		"action": controlplane.ActionVerifyGoldenKeyTarget,
		"parameters": map[string]any{
			"repository_key":                   "fixture",
			"expected_epoch":                   1,
			"idempotency_key":                  "http-verify-1",
			"unauthorized_candidates_rejected": true,
			"probe_ref":                        "http-probe-1",
		},
	})
	if recVerify.Code != http.StatusOK {
		t.Fatalf("verify target expected 200, got %d (%s)", recVerify.Code, recVerify.Body.String())
	}

	// Contributor and Overseer GET readback succeeds with non-secret status and zero actions.
	for _, role := range []string{"contributor", "overseer"} {
		recGet := getGK(role, "aal1", "fixture")
		if recGet.Code != http.StatusOK || recGet.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("%s GET expected 200+enforced, got %d", role, recGet.Code)
		}
		var det controlplane.DomainDetailResponse
		if err := json.Unmarshal(recGet.Body.Bytes(), &det); err != nil {
			t.Fatalf("decode %s GET: %v", role, err)
		}
		if len(det.Domain.Actions) != 0 {
			t.Fatalf("%s GET must expose zero mutating actions, got %d", role, len(det.Domain.Actions))
		}
		gk := det.Domain.EffectiveConfig["golden_key"].(map[string]any)
		if gk["protection_state"] != controlplane.GoldenKeyStateProtected || gk["active_epoch"].(float64) != 1 {
			t.Fatalf("%s GET unexpected golden_key readback: %+v", role, gk)
		}
	}

	// CAS mismatch on rotate returns 409 EPOCH_CONFLICT.
	if recCAS := postGK("org_admin", "aal2", map[string]any{
		"action": controlplane.ActionRotateGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  99,
			"idempotency_key": "http-cas-mismatch",
		},
	}); recCAS.Code != http.StatusConflict || !strings.Contains(recCAS.Body.String(), controlplane.ErrCodeEpochConflict) {
		t.Fatalf("CAS mismatch expected 409 EPOCH_CONFLICT, got %d (%s)", recCAS.Code, recCAS.Body.String())
	}

	// Rotate -> epoch 2.
	recRot := postGK("org_admin", "aal2", map[string]any{
		"action": controlplane.ActionRotateGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  1,
			"idempotency_key": "http-rot-2",
		},
	})
	if recRot.Code != http.StatusOK {
		t.Fatalf("rotate expected 200, got %d (%s)", recRot.Code, recRot.Body.String())
	}

	// Revoke -> revoked, then subsequent rotate refused with 409 GOLDEN_KEY_REVOKED.
	recRev := postGK("org_admin", "aal2", map[string]any{
		"action": controlplane.ActionRevokeGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  2,
			"idempotency_key": "http-rev-2",
			"reason":          "decommission_key",
		},
	})
	if recRev.Code != http.StatusOK {
		t.Fatalf("revoke expected 200, got %d (%s)", recRev.Code, recRev.Body.String())
	}
	if recRotAfterRev := postGK("org_admin", "aal2", map[string]any{
		"action": controlplane.ActionRotateGoldenKey,
		"parameters": map[string]any{
			"repository_key":  "fixture",
			"expected_epoch":  2,
			"idempotency_key": "http-rot-after-rev",
		},
	}); recRotAfterRev.Code != http.StatusConflict || !strings.Contains(recRotAfterRev.Body.String(), controlplane.ErrCodeGoldenKeyRevoked) {
		t.Fatalf("rotate after revoke expected 409 GOLDEN_KEY_REVOKED, got %d (%s)", recRotAfterRev.Code, recRotAfterRev.Body.String())
	}

	// 5. Air-gap mode fails closed (403 unsupported_in_air_gap) on remote mutations while preserving read-only GET.
	airGapH := NewHandler(Options{
		Provider:          &FixtureProvider{},
		DeliveryPlane:     delivery.NewPlane(delivery.PlaneOptions{}),
		ControlPlaneStore: controlplane.NewStore(controlplane.StoreOptions{}),
		AirGapMode:        true,
		VerifyAmnionToken: func(tok string) bool { return tok == validToken },
	})
	{
		recGet := httptest.NewRecorder()
		reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/control-plane/domain/cloud_kms_pq?role=org_admin&aal=aal2", nil)
		reqGet.Host = "127.0.0.1:3000"
		airGapH.ServeHTTP(recGet, reqGet)
		if recGet.Code != http.StatusOK || recGet.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("air-gap GET expected 200+enforced, got %d", recGet.Code)
		}
	}
	for _, action := range []string{
		controlplane.ActionIssueGoldenKey,
		controlplane.ActionVerifyGoldenKeyTarget,
		controlplane.ActionRotateGoldenKey,
		controlplane.ActionRevokeGoldenKey,
	} {
		raw, _ := json.Marshal(map[string]any{
			"action": action,
			"parameters": map[string]any{
				"repository_key":  "fixture",
				"expected_epoch":  0,
				"idempotency_key": "airgap-" + action,
				"reason":          "test",
			},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/control-plane/domain/cloud_kms_pq", bytes.NewReader(raw))
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(amnionbridge.SessionTokenHeader, validToken)
		req.Header.Set("X-Darkmatter-Role", "org_admin")
		req.Header.Set("X-Darkmatter-AAL", "aal2")
		rec := httptest.NewRecorder()
		airGapH.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden ||
			rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" ||
			!strings.Contains(rec.Body.String(), controlplane.ErrCodeUnsupportedInAirGap) {
			t.Fatalf("air-gap POST %s expected 403 unsupported_in_air_gap+enforced, got %d (%s)", action, rec.Code, rec.Body.String())
		}
	}
}

func TestZeroSecretGate_BlocksGoldenKeySecretLeakResponses(t *testing.T) {
	gate := NewZeroSecretGate(nil)
	cases := []struct {
		name   string
		body   string
		needle string
	}{
		{"private_key_field", `{"golden_key":{"private_key":"secret-bytes-99"}}`, "secret-bytes-99"},
		{"kms_key_ref_field", `{"golden_key":{"kms_key_ref":"kms-slot-pointer-99"}}`, "kms-slot-pointer-99"},
		{"kms_arn_field", `{"golden_key":{"kms_arn":"arn:aws:kms:us-west-2:123456789012:key/deadbeef"}}`, "deadbeef"},
		{"signing_secret_field", `{"golden_key":{"signing_secret":"hmac-key-99"}}`, "hmac-key-99"},
		{"pem_private_key_block", `{"note":"-----BEGIN ` + `PRIVATE KEY-----\nMIIEvQIBADANBg"}`, "MIIEvQIBADANBg"},
		{"kms_arn_in_text", `{"note":"arn:aws:kms:eu-west-1:999988887777:key/abcd-1234"}`, "999988887777"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/control-plane/domain/cloud_kms_pq", nil)
		gate.ServeGated(rec, req, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(tc.body))
		})
		if rec.Code != http.StatusInternalServerError ||
			rec.Header().Get("X-Darkmatter-Secret-Gate") != "blocked" ||
			!strings.Contains(rec.Body.String(), SecretGuardBlockedCode) ||
			strings.Contains(rec.Body.String(), tc.needle) {
			t.Fatalf("%s expected 500 secret_guard_blocked without echo, got code=%d gate=%q body=%s",
				tc.name, rec.Code, rec.Header().Get("X-Darkmatter-Secret-Gate"), rec.Body.String())
		}
	}
}
