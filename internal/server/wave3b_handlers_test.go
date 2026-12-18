package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/identity"
	"github.com/DecapodLabs/darkmatter/internal/lenses"
)

func TestWave3BEndpoints_ZeroSecretGateMethodsSchemasAndQueryValidation(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}})

	endpoints := []struct {
		path       string
		wantSchema string
	}{
		{"/api/v1/lenses/security", lenses.SecurityLensSchemaVersion},
		{"/api/v1/lenses/inquisition", lenses.InquisitionCockpitSchemaVersion},
		{"/api/v1/steering/overview", lenses.SteeringOverviewSchemaVersion},
		{"/api/v1/identity/cockpit", identity.CockpitSchemaVersion},
	}

	for _, ep := range endpoints {

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, ep.path, nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d (%s)", ep.path, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("GET %s expected X-Darkmatter-Secret-Gate=enforced, got %q", ep.path, rec.Header().Get("X-Darkmatter-Secret-Gate"))
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET %s expected Cache-Control=no-store, got %q", ep.path, rec.Header().Get("Cache-Control"))
		}
		var env struct {
			SchemaVersion   string `json:"schema_version"`
			ReadOnly        bool   `json:"read_only"`
			GrantsReadiness bool   `json:"grants_readiness"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode %s: %v", ep.path, err)
		}
		if env.SchemaVersion != ep.wantSchema || !env.ReadOnly || env.GrantsReadiness {
			t.Fatalf("unexpected envelope on %s: %+v", ep.path, env)
		}

		recHead := httptest.NewRecorder()
		reqHead := httptest.NewRequest(http.MethodHead, ep.path, nil)
		reqHead.Host = "127.0.0.1:3000"
		h.ServeHTTP(recHead, reqHead)
		if recHead.Code != http.StatusOK || recHead.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("HEAD %s expected 200+enforced, got %d hdr=%q", ep.path, recHead.Code, recHead.Header().Get("X-Darkmatter-Secret-Gate"))
		}

		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
			recMut := httptest.NewRecorder()
			reqMut := httptest.NewRequest(method, ep.path, nil)
			reqMut.Host = "127.0.0.1:3000"
			h.ServeHTTP(recMut, reqMut)
			if recMut.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s expected 405, got %d", method, ep.path, recMut.Code)
			}
		}
	}

	badQueries := []string{
		"/api/v1/lenses/security?purl=" + strings.Repeat("a", 300),
		"/api/v1/lenses/security?cve=bad%0Aline",
		"/api/v1/steering/overview?framework=INVALID_FW",
		"/api/v1/identity/cockpit?env=prod%20evil",
		"/api/v1/identity/cockpit?ou=../escape",
	}
	for _, bad := range badQueries {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, bad, nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("GET %q expected 400, got %d (%s)", bad, rec.Code, rec.Body.String())
		}
	}

	recSteer := httptest.NewRecorder()
	reqSteer := httptest.NewRequest(http.MethodGet, "/api/v1/steering/overview?framework=SOC2", nil)
	reqSteer.Host = "127.0.0.1:3000"
	h.ServeHTTP(recSteer, reqSteer)
	if recSteer.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/steering/overview?framework=SOC2 expected 200, got %d", recSteer.Code)
	}
	var steer lenses.SteeringOverviewResponse
	if err := json.Unmarshal(recSteer.Body.Bytes(), &steer); err != nil {
		t.Fatalf("decode steering: %v", err)
	}
	if !steer.ComplianceRoom.OfflineVerifiable || len(steer.ComplianceRoom.Controls) == 0 {
		t.Fatalf("expected offline-verifiable SOC2 compliance room, got %+v", steer.ComplianceRoom)
	}
	for _, ctrl := range steer.ComplianceRoom.Controls {
		if ctrl.Framework != "SOC2" {
			t.Fatalf("framework filter failed: got %s", ctrl.Framework)
		}
		if !lenses.VerifyComplianceMerkleProof(ctrl.MerkleLeafHash, ctrl.MerkleProofPath, steer.ComplianceRoom.MerkleRootSHA256) {
			t.Fatalf("HTTP compliance control %s failed Merkle proof verification", ctrl.ControlID)
		}
	}
}

func TestWave3BEndpoints_RemoteViewGuardsTenantIsolationAndZeroSecretCanaryBlock(t *testing.T) {
	rawToken := strings.Join([]string{"dm", "rv", "wave3b", "scoped", "fixture", "987654"}, "_")
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-acme",
		AllowedHosts:  []string{"darkmatter.acme.internal"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-w3b-1",
				Token:        rawToken,
				Principal:    "alice@acme.invalid",
				OrgID:        "org-acme",
				AllowedRepos: []string{"default"},
				ExpiresAt:    time.Now().UTC().Add(1 * time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatalf("NewRemoteViewAuthorizer: %v", err)
	}
	hRV := NewHandler(Options{
		Provider:           &FixtureProvider{},
		RemoteView:         rvAuth,
		SecretGateCanaries: []string{"DARKMATTER_SECRET_CANARY_W3B_BLOCK"},
	})

	for _, ep := range []string{
		"/api/v1/lenses/security",
		"/api/v1/lenses/inquisition",
		"/api/v1/steering/overview",
		"/api/v1/identity/cockpit",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		req.Host = "darkmatter.acme.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		hRV.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("remote GET %s expected 200, got %d (%s)", ep, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("remote GET %s missing X-Darkmatter-Secret-Gate=enforced", ep)
		}
		var ro struct {
			RemoteViewReadOnly bool `json:"remote_view_read_only"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &ro); err != nil || !ro.RemoteViewReadOnly {
			t.Fatalf("remote GET %s must set remote_view_read_only=true, got %s", ep, rec.Body.String())
		}

		recForb := httptest.NewRecorder()
		reqForb := httptest.NewRequest(http.MethodGet, ep+"?repo=unauthorized-other-repo", nil)
		reqForb.Host = "darkmatter.acme.internal"
		reqForb.Header.Set("Authorization", "Bearer "+rawToken)
		hRV.ServeHTTP(recForb, reqForb)
		if recForb.Code != http.StatusForbidden {
			t.Fatalf("remote GET %s?repo=unauthorized-other-repo expected 403, got %d", ep, recForb.Code)
		}
	}

	recSteer := httptest.NewRecorder()
	reqSteer := httptest.NewRequest(http.MethodGet, "/api/v1/steering/overview", nil)
	reqSteer.Host = "darkmatter.acme.internal"
	reqSteer.Header.Set("Authorization", "Bearer "+rawToken)
	hRV.ServeHTTP(recSteer, reqSteer)
	var steer lenses.SteeringOverviewResponse
	if err := json.Unmarshal(recSteer.Body.Bytes(), &steer); err != nil {
		t.Fatalf("decode remote steer: %v", err)
	}
	if steer.AmnionLoop.CanDispatchLocal {
		t.Fatalf("remote steering must NEVER allow can_dispatch_local=true")
	}

	recID := httptest.NewRecorder()
	reqID := httptest.NewRequest(http.MethodGet, "/api/v1/identity/cockpit", nil)
	reqID.Host = "darkmatter.acme.internal"
	reqID.Header.Set("Authorization", "Bearer "+rawToken)
	hRV.ServeHTTP(recID, reqID)
	var idResp identity.CockpitResponse
	if err := json.Unmarshal(recID.Body.Bytes(), &idResp); err != nil {
		t.Fatalf("decode remote identity: %v", err)
	}
	if !idResp.PerViewerScoped || !idResp.ZeroPlaintextCredentials || !idResp.JITLedger.RemoteViewReadOnly {
		t.Fatalf("remote identity cockpit violated #13/#257 guards: %+v", idResp)
	}

	recCanary := httptest.NewRecorder()
	reqCanary := httptest.NewRequest(http.MethodGet, "/api/v1/lenses/security?purl=DARKMATTER_SECRET_CANARY_W3B_BLOCK", nil)
	reqCanary.Host = "darkmatter.acme.internal"
	reqCanary.Header.Set("Authorization", "Bearer "+rawToken)
	hRV.ServeHTTP(recCanary, reqCanary)
	if recCanary.Code != http.StatusInternalServerError {
		t.Fatalf("ZeroSecretGate expected 500 on canary leak in Wave 3B route, got %d (%s)", recCanary.Code, recCanary.Body.String())
	}
	if !strings.Contains(recCanary.Body.String(), "secret_guard_blocked") || strings.Contains(recCanary.Body.String(), "DARKMATTER_SECRET_CANARY_W3B_BLOCK") {
		t.Fatalf("ZeroSecretGate must emit secret_guard_blocked without echoing canary, got: %s", recCanary.Body.String())
	}
}
