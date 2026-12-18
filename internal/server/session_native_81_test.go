package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
)

func TestIssue81SessionNativeAutonomousEndToEndQualification(t *testing.T) {
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	head := "db31c7676e64b00c5872429389fd28320f239c32"

	h := NewHandler(Options{Provider: &FixtureProvider{}, Version: "5.2.0"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health = %d, want 200", rec.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["governance_model"] != "session_native_autonomous" || health["mandatory_approval_ui"] != false {
		t.Fatalf("health must advertise session_native_autonomous with mandatory_approval_ui=false, got %+v", health)
	}

	for _, path := range []string{"/api/v1/inbox", "/api/amnion/v1/runs/run_81/decisions", "/api/amnion/v1/intents"} {
		mut := httptest.NewRecorder()
		h.ServeHTTP(mut, localRequest(http.MethodPost, path, strings.NewReader(`{}`)))
		if mut.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST %s in read-only mode = %d, want 405", path, mut.Code)
		}
	}

	transition := amnionbridge.ClassifyRunGovernanceState(map[string]any{
		"run_id":             "run_e2e_81",
		"repo_id":            "darkmatter",
		"status":             "needs_decision",
		"commit_sha":         head,
		"webauthn_challenge": "touchid-legacy",
		"passkey_prompt":     true,
		"pending_decision": map[string]any{
			"decision_id":     "dec_e2e_81",
			"scope":           "repo.pr-readiness.v1",
			"consent_channel": "local",
		},
	}, now)
	if transition.State != amnionbridge.StateAutonomousRemediation || transition.MandatoryApprovalRequired || !transition.CeremonySuppressed {
		t.Fatalf("in-scope transition must resolve autonomously with ceremony suppressed, got %+v", transition)
	}

	verified := amnionbridge.ClassifyRunGovernanceState(map[string]any{
		"run_id":     "run_e2e_81",
		"repo_id":    "darkmatter",
		"status":     "verified_completion",
		"commit_sha": head,
		"validation_receipt": map[string]any{
			"source_type":       "decapod",
			"verified":          true,
			"publication_ready": true,
			"receipt_id":        "val_e2e_81",
			"candidate_sha":     head,
			"repo_id":           "darkmatter",
			"expires_at":        now.Add(time.Hour).Format(time.RFC3339),
		},
	}, now)
	if verified.State != amnionbridge.StateVerifiedCompletion || !verified.ReceiptVerified {
		t.Fatalf("exact canonical receipt must promote to verified_completion, got %+v", verified)
	}

	unverified := amnionbridge.ClassifyRunGovernanceState(map[string]any{
		"run_id":     "run_e2e_81",
		"repo_id":    "darkmatter",
		"status":     "verified_completion",
		"commit_sha": head,
		"validation_receipt": map[string]any{
			"source_type":       "agent",
			"verified":          true,
			"publication_ready": true,
			"receipt_id":        "val_fake_81",
			"candidate_sha":     head,
		},
	}, now)
	if unverified.State == amnionbridge.StateVerifiedCompletion || unverified.ReceiptVerified {
		t.Fatalf("non-decapod receipt must never promote to verified_completion, got %+v", unverified)
	}
}
