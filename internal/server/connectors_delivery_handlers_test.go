package server

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func TestConnectorsAndDeliveryPlaneHTTPEndpointsAuthRemoteViewAndZeroSecretGate(t *testing.T) {
	repoA := createMinimalTestGitRepo(t, "repo-a")
	repoB := createMinimalTestGitRepo(t, "repo-b")
	_, headSHA := localgit.ReadHead(repoA)
	hashAlg := sdlc.DetectHashAlg(headSHA)

	provider := &MultiSQLiteProvider{
		Repos: []sqliteadapter.DiscoveredRepo{
			{ID: "repo-a", Name: "repo-a", RepoRoot: repoA, Reader: sqliteadapter.New(repoA)},
			{ID: "repo-b", Name: "repo-b", RepoRoot: repoB, Reader: sqliteadapter.New(repoB)},
		},
		DefaultRepo: "repo-a",
	}

	mockUpstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/-/ready" {
			_, _ = w.Write([]byte(`{"status":"ready"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"alerts":[{"labels":{"alertname":"LatencyHigh","service":"api","commit_sha":"` + headSHA + `"},"annotations":{"summary":"p99 high"},"state":"firing"}]}}`))
	}))
	defer mockUpstream.Close()

	connReg := connectors.NewRegistry(connectors.RegistryOptions{
		UpstreamTransport:    mockUpstream.Client().Transport,
		AllowLoopbackForTest: true,
		ResolveSecret: func(slot sdlc.CredentialSlotConfig) (string, bool) {
			if slot.EnvVar == "PROM_TEST_TOK" {
				return "prom-wire-token-123456", true
			}
			return "", false
		},
	})
	if err := connReg.Configure(connectors.ConnectorConfig{
		ID:           "prometheus",
		Enabled:      true,
		Endpoint:     mockUpstream.URL,
		AllowedHosts: []string{"127.0.0.1"},
		CredentialSlots: map[string]sdlc.CredentialSlotConfig{
			"prometheus_token": {SlotName: "prometheus_token", Header: "Authorization", Prefix: "Bearer ", EnvVar: "PROM_TEST_TOK"},
		},
	}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	dlvPlane := delivery.NewPlane(delivery.PlaneOptions{
		Now: func() time.Time { return now },
	})

	const validAmnionTok = "amnion-loopback-session-token-w2a-123456"
	localHandler := NewHandler(Options{
		Provider:          provider,
		ConnectorRegistry: connReg,
		DeliveryPlane:     dlvPlane,
		VerifyAmnionToken: func(presented string) bool {
			return subtle.ConstantTimeCompare([]byte(presented), []byte(validAmnionTok)) == 1
		},
	})

	for _, p := range []string{
		"/api/sdlc/v1/connectors",
		"/api/sdlc/v1/connectors?repo=repo-a",
		"/api/sdlc/v1/connectors/prometheus/health?repo=repo-a",
		"/api/sdlc/v1/connectors/prometheus/observe?repo=repo-a",
		"/api/sdlc/v1/connectors/aws/health?repo=repo-a",
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			req := httptest.NewRequest(method, "http://127.0.0.1:3000"+p, nil)
			rr := httptest.NewRecorder()
			localHandler.ServeHTTP(rr, req)
			if rr.Code != http.StatusOK {
				t.Fatalf("%s %s: status=%d body=%s", method, p, rr.Code, rr.Body.String())
			}
			if rr.Header().Get("Cache-Control") != "no-store" || rr.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
				t.Fatalf("%s %s: missing ZeroSecretGate headers: %v", method, p, rr.Header())
			}
		}
		postReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000"+p, nil)
		postRR := httptest.NewRecorder()
		localHandler.ServeHTTP(postRR, postReq)
		if postRR.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST %s: expected 405, got %d", p, postRR.Code)
		}
	}

	uReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/sdlc/v1/connectors/does_not_exist/observe?repo=repo-a", nil)
	uRR := httptest.NewRecorder()
	localHandler.ServeHTTP(uRR, uReq)
	if uRR.Code != http.StatusNotFound || uRR.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("unknown connector: got %d hdr=%v", uRR.Code, uRR.Header())
	}

	for _, p := range []string{
		"/api/delivery/v1/policy?repo=repo-a&env=prod",
		"/api/delivery/v1/adapters",
		"/api/delivery/v1/hooks?repo=repo-a",
		"/api/delivery/v1/receipts?repo=repo-a",
	} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000"+p, nil)
		rr := httptest.NewRecorder()
		localHandler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK || rr.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("GET %s: status=%d hdr=%v body=%s", p, rr.Code, rr.Header(), rr.Body.String())
		}
	}

	postJSON := func(path string, token string, origin string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000"+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set(amnionbridge.SessionTokenHeader, token)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rr := httptest.NewRecorder()
		localHandler.ServeHTTP(rr, req)
		return rr
	}

	target := delivery.TargetRef{RepoID: "repo-a", Environment: "prod", CommitSHA: headSHA, HashAlg: hashAlg, Branch: "main"}
	proof := &delivery.ValidationProofReceipt{
		ReceiptID:        "val_http_001",
		RepoID:           "repo-a",
		CommitSHA:        headSHA,
		HashAlg:          hashAlg,
		PublicationReady: true,
		FailCount:        0,
		ValidatedAt:      now.Add(-time.Minute).Format(time.RFC3339),
		ExpiresAt:        now.Add(time.Hour).Format(time.RFC3339),
	}
	execBody := delivery.DeliveryRequest{
		Target:    target,
		AdapterID: "argocd",
		Proof:     proof,
		Operator:  delivery.OperatorAuth{Principal: "operator@example.com", Role: "release"},
	}

	if rr := postJSON("/api/delivery/v1/execute", "", "", execBody); rr.Code != http.StatusUnauthorized {
		t.Fatalf("POST /execute without token: got %d, want 401", rr.Code)
	}

	if rr := postJSON("/api/delivery/v1/execute", validAmnionTok, "https://evil.example.com", execBody); rr.Code != http.StatusForbidden {
		t.Fatalf("POST /execute evil origin: got %d, want 403", rr.Code)
	}

	rrDenied := postJSON("/api/delivery/v1/execute", validAmnionTok, "", execBody)
	if rrDenied.Code != http.StatusForbidden || !strings.Contains(rrDenied.Body.String(), delivery.ErrCodeDeliveryExecutionDisabled) {
		t.Fatalf("POST /execute in observe_only: got %d body=%s", rrDenied.Code, rrDenied.Body.String())
	}

	rrPrev := postJSON("/api/delivery/v1/preview", validAmnionTok, "", execBody)
	if rrPrev.Code != http.StatusOK || rrPrev.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("POST /preview: got %d body=%s", rrPrev.Code, rrPrev.Body.String())
	}

	rrPol := postJSON("/api/delivery/v1/policy", validAmnionTok, "", map[string]any{
		"actor": "admin@example.com",
		"policy": delivery.EnvironmentPolicy{
			RepoID:          "repo-a",
			Environment:     "prod",
			Mode:            delivery.ModeOperatorGovernedExecute,
			AllowedAdapters: []string{"argocd", "terraform"},
		},
	})
	if rrPol.Code != http.StatusOK {
		t.Fatalf("POST /policy: got %d body=%s", rrPol.Code, rrPol.Body.String())
	}
	rrExec := postJSON("/api/delivery/v1/execute", validAmnionTok, "", execBody)
	if rrExec.Code != http.StatusOK {
		t.Fatalf("POST /execute authorized: got %d body=%s", rrExec.Code, rrExec.Body.String())
	}
	rrRb := postJSON("/api/delivery/v1/rollback", validAmnionTok, "", execBody)
	if rrRb.Code != http.StatusOK {
		t.Fatalf("POST /rollback authorized: got %d body=%s", rrRb.Code, rrRb.Body.String())
	}

	rrPolHook := postJSON("/api/delivery/v1/policy", validAmnionTok, "", map[string]any{
		"actor": "admin@example.com",
		"policy": delivery.EnvironmentPolicy{
			RepoID:          "repo-a",
			Environment:     "prod",
			Mode:            delivery.ModeAutonomousHookDelivery,
			AllowedAdapters: []string{"argocd"},
		},
	})
	if rrPolHook.Code != http.StatusOK {
		t.Fatalf("POST /policy hook mode: got %d body=%s", rrPolHook.Code, rrPolHook.Body.String())
	}
	rrHook := postJSON("/api/delivery/v1/hooks", validAmnionTok, "", delivery.HookRequest{
		Target:    target,
		AdapterID: "argocd",
		Trigger:   delivery.TriggerOnVerifiedMerge,
		Proof:     proof,
	})
	if rrHook.Code != http.StatusOK || !strings.Contains(rrHook.Body.String(), delivery.HookEnvelopeSchemaVersion) {
		t.Fatalf("POST /hooks: got %d body=%s", rrHook.Code, rrHook.Body.String())
	}

	recReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/delivery/v1/receipts?repo=repo-a", nil)
	recRR := httptest.NewRecorder()
	localHandler.ServeHTTP(recRR, recReq)
	var recList delivery.ReceiptListResponse
	if err := json.Unmarshal(recRR.Body.Bytes(), &recList); err != nil || !recList.ChainValid || recList.Total < 5 {
		t.Fatalf("receipts verify failed: err=%v valid=%t total=%d", err, recList.ChainValid, recList.Total)
	}

	const remoteToken = "remote-view-token-scoped-repo-a-w2a-9988"
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-w2a",
		AllowedHosts:  []string{"dm.example.com"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-w2a",
				Token:        remoteToken,
				Principal:    "auditor@w2a",
				OrgID:        "org-w2a",
				AllowedRepos: []string{"repo-a"},
				ExpiresAt:    now.Add(time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	remoteHandler := NewHandler(Options{
		Provider:          provider,
		ConnectorRegistry: connReg,
		DeliveryPlane:     dlvPlane,
		RemoteView:        rvAuth,
	})

	for _, p := range []string{
		"/api/sdlc/v1/connectors?repo=repo-a",
		"/api/sdlc/v1/connectors/prometheus/observe?repo=repo-a",
		"/api/sdlc/v1/connectors/prometheus/health?repo=repo-a",
		"/api/delivery/v1/policy?repo=repo-a",
		"/api/delivery/v1/receipts?repo=repo-a",
		"/api/delivery/v1/hooks?repo=repo-a",
	} {
		req := httptest.NewRequest(http.MethodGet, "https://dm.example.com"+p, nil)
		req.Header.Set("Authorization", "Bearer "+remoteToken)
		rr := httptest.NewRecorder()
		remoteHandler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("remote view authorized GET %s: got %d (%s)", p, rr.Code, rr.Body.String())
		}
	}

	for _, p := range []string{
		"/api/sdlc/v1/connectors?repo=repo-b",
		"/api/sdlc/v1/connectors/prometheus/observe?repo=repo-b",
		"/api/sdlc/v1/connectors/prometheus/health?repo=repo-b",
		"/api/delivery/v1/policy?repo=repo-b",
		"/api/delivery/v1/receipts?repo=repo-b",
	} {
		req := httptest.NewRequest(http.MethodGet, "https://dm.example.com"+p, nil)
		req.Header.Set("Authorization", "Bearer "+remoteToken)
		rr := httptest.NewRecorder()
		remoteHandler.ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Fatalf("remote view unauthorized repo-b %s: expected 403, got %d", p, rr.Code)
		}
	}

	for _, p := range []string{"/api/delivery/v1/execute", "/api/delivery/v1/rollback", "/api/delivery/v1/preview"} {
		getReq := httptest.NewRequest(http.MethodGet, "https://dm.example.com"+p+"?repo=repo-a", nil)
		getReq.Header.Set("Authorization", "Bearer "+remoteToken)
		getRR := httptest.NewRecorder()
		remoteHandler.ServeHTTP(getRR, getReq)
		if getRR.Code != http.StatusForbidden {
			t.Fatalf("remote view GET %s expected 403, got %d", p, getRR.Code)
		}
		postReq := httptest.NewRequest(http.MethodPost, "https://dm.example.com"+p, bytes.NewReader([]byte(`{}`)))
		postReq.Header.Set("Authorization", "Bearer "+remoteToken)
		postRR := httptest.NewRecorder()
		remoteHandler.ServeHTTP(postRR, postReq)
		if postRR.Code != http.StatusMethodNotAllowed && postRR.Code != http.StatusForbidden {
			t.Fatalf("remote view POST %s expected 405/403, got %d", p, postRR.Code)
		}
	}

	canaryHandler := NewHandler(Options{
		Provider:           provider,
		ConnectorRegistry:  connReg,
		DeliveryPlane:      dlvPlane,
		SecretGateCanaries: []string{"LatencyHigh", "argocd-exec"},
	})
	for _, p := range []string{
		"/api/sdlc/v1/connectors/prometheus/observe?repo=repo-a",
		"/api/delivery/v1/receipts?repo=repo-a",
	} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000"+p, nil)
		rr := httptest.NewRecorder()
		canaryHandler.ServeHTTP(rr, req)
		if rr.Code != http.StatusInternalServerError || !strings.Contains(rr.Body.String(), SecretGuardBlockedCode) {
			t.Fatalf("ZeroSecretGate on %s expected 500 secret_guard_blocked, got %d (%s)", p, rr.Code, rr.Body.String())
		}
		if rr.Header().Get("Cache-Control") != "no-store" || rr.Header().Get("X-Darkmatter-Secret-Gate") != "blocked" {
			t.Fatalf("ZeroSecretGate headers on %s: %v", p, rr.Header())
		}
	}
}
