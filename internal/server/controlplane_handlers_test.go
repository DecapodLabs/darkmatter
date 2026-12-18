package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/controlplane"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func TestControlPlaneEndpoints_All12DomainsRolesAAL2SecretsAndCanary(t *testing.T) {
	const validToken = "amnion-cp294-loopback-token"
	canary := "DARKMATTER_SECRET_CANARY_CP294_HTTP"

	plane := delivery.NewPlane(delivery.PlaneOptions{})
	cpStore := controlplane.NewStore(controlplane.StoreOptions{})

	h := NewHandler(Options{
		Provider:           &FixtureProvider{},
		DeliveryPlane:      plane,
		ControlPlaneStore:  cpStore,
		SecretGateCanaries: []string{canary},
		VerifyAmnionToken: func(tok string) bool {
			return tok == validToken
		},
	})

	checkGatedGet := func(path string) []byte {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d (%s)", path, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET %s missing ZeroSecretGate headers: gate=%q cc=%q", path, rec.Header().Get("X-Darkmatter-Secret-Gate"), rec.Header().Get("Cache-Control"))
		}
		if strings.Contains(rec.Body.String(), "\u2014") {
			t.Fatalf("GET %s response must not contain U+2014 em-dash", path)
		}
		recH := httptest.NewRecorder()
		reqH := httptest.NewRequest(http.MethodHead, path, nil)
		reqH.Host = "127.0.0.1:3000"
		h.ServeHTTP(recH, reqH)
		if recH.Code != http.StatusOK || recH.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("HEAD %s expected 200+enforced, got %d", path, recH.Code)
		}
		return rec.Body.Bytes()
	}

	manifestRaw := checkGatedGet("/api/v1/control-plane/manifest?role=org_admin&aal=aal1")
	var manifest controlplane.ManifestResponse
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if manifest.SchemaVersion != controlplane.ManifestSchemaVersion || manifest.DomainCount != 12 || !manifest.AAL2StepUpRequired || manifest.GrantsReadiness || manifest.BypassesDecapodValidate {
		t.Fatalf("unexpected manifest envelope: %+v", manifest)
	}

	agentRaw := checkGatedGet("/api/v1/control-plane/agent-config?role=contributor")
	var agentCfg controlplane.AgentEffectiveConfigResponse
	if err := json.Unmarshal(agentRaw, &agentCfg); err != nil {
		t.Fatalf("decode agent-config: %v", err)
	}
	if agentCfg.SchemaVersion != controlplane.AgentEffectiveConfigSchemaVersion || !agentCfg.ReadOnly || !agentCfg.ZeroStaticKeys || !agentCfg.ZeroPlaintextSecrets || agentCfg.Principal.CLIRole != "contributor" {
		t.Fatalf("unexpected agent-config envelope: %+v", agentCfg)
	}

	for _, dom := range controlplane.AllDomainIDs {
		raw := checkGatedGet("/api/v1/control-plane/domain/" + string(dom) + "?role=org_admin&aal=aal2")
		var detail controlplane.DomainDetailResponse
		if err := json.Unmarshal(raw, &detail); err != nil {
			t.Fatalf("decode domain %s: %v", dom, err)
		}
		if detail.SchemaVersion != controlplane.DomainSchemaVersion || detail.Domain.DomainID != dom || detail.GrantsReadiness || detail.BypassesDecapodValidate {
			t.Fatalf("unexpected domain detail for %s: %+v", dom, detail)
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/control-plane/domain/nonexistent_domain", nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("unknown domain expected 404+enforced, got %d", rec.Code)
		}
	}

	for _, ro := range []string{"/api/v1/control-plane/manifest", "/api/v1/control-plane/agent-config"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, ro, strings.NewReader("{}"))
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("POST %s expected 405+enforced, got %d", ro, rec.Code)
		}
	}

	postDom := func(domain, token, origin, role, aal string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/control-plane/domain/"+domain, bytes.NewReader(raw))
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set(amnionbridge.SessionTokenHeader, token)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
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

	if rec := postDom("delivery_policy", "", "", "org_admin", "aal2", map[string]any{"action": "toggle_kill_switch"}); rec.Code != http.StatusUnauthorized || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("missing token expected 401+enforced, got %d", rec.Code)
	}
	if rec := postDom("delivery_policy", validToken, "https://evil.example", "org_admin", "aal2", map[string]any{"action": "toggle_kill_switch"}); rec.Code != http.StatusForbidden {
		t.Fatalf("foreign origin expected 403, got %d", rec.Code)
	}

	if rec := postDom("delivery_policy", validToken, "", "overseer", "aal2", map[string]any{"action": "toggle_kill_switch"}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), controlplane.ErrCodeControlPlaneReadOnly) {
		t.Fatalf("overseer expected 403 CONTROL_PLANE_READ_ONLY, got %d (%s)", rec.Code, rec.Body.String())
	}

	if rec := postDom("org_seats", validToken, "", "contributor", "aal2", map[string]any{
		"action":     "manage_seat_allocation",
		"parameters": map[string]any{"principal": "x@example.invalid", "target_role": "org_admin"},
	}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), controlplane.ErrCodeOrgAdminRequired) {
		t.Fatalf("contributor admin action expected 403 ORG_ADMIN_REQUIRED, got %d (%s)", rec.Code, rec.Body.String())
	}
	for _, tc := range []struct {
		domain string
		action string
		params map[string]any
	}{
		{"inbound_iam", "request_jit_elevation", map[string]any{"target_environment": "staging", "requested_role": "operator_execute", "ttl_minutes": 15}},
		{"outbound_broker", "revoke_own_session", map[string]any{"session_id": "dpop-01"}},
		{"outbound_broker", "request_personal_agent_lease", map[string]any{"agent_label": "agent-local", "ttl_seconds": 600}},
		{"notifications_bridge", "create_amnion_intent_draft", map[string]any{"title": "Investigate latency", "scope": "default"}},
		{"warroom_marketplace", "generate_marketplace_wizard_ref", map[string]any{"extension_id": "aws-oidc", "environment": "prod"}},
	} {
		rec := postDom(tc.domain, validToken, "", "contributor", "aal1", map[string]any{
			"action":     tc.action,
			"parameters": tc.params,
		})
		if rec.Code != http.StatusOK || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("contributor %s/%s expected 200+enforced, got %d (%s)", tc.domain, tc.action, rec.Code, rec.Body.String())
		}
	}

	if rec := postDom("delivery_policy", validToken, "", "org_admin", "aal1", map[string]any{
		"action":     "toggle_kill_switch",
		"parameters": map[string]any{"kill_switch_active": true},
	}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), controlplane.ErrCodeAAL2StepUpRequired) {
		t.Fatalf("org_admin aal1 expected 403 AAL2_STEP_UP_REQUIRED, got %d (%s)", rec.Code, rec.Body.String())
	}

	syntheticPAT := strings.Join([]string{"ghp", "1234567890abcdefghij123456"}, "_")
	if rec := postDom("sdlc_connectors", validToken, "", "org_admin", "aal2", map[string]any{
		"action":     "manage_webhook_slot",
		"parameters": map[string]any{"secret_ref_slot": syntheticPAT},
	}); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), controlplane.ErrCodePlaintextSecretForbidden) || strings.Contains(rec.Body.String(), syntheticPAT) {
		t.Fatalf("plaintext secret expected 400 PLAINTEXT_SECRET_FORBIDDEN without echo, got %d (%s)", rec.Code, rec.Body.String())
	}

	recOK := postDom("delivery_policy", validToken, "", "org_admin", "aal2", map[string]any{
		"action": "toggle_kill_switch",
		"reason": "incident freeze",
		"parameters": map[string]any{
			"kill_switch_active": true,
			"environment":        "prod",
		},
	})
	if recOK.Code != http.StatusOK || recOK.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("org_admin aal2 kill-switch expected 200+enforced, got %d (%s)", recOK.Code, recOK.Body.String())
	}
	var mutResp controlplane.MutationResponse
	if err := json.Unmarshal(recOK.Body.Bytes(), &mutResp); err != nil {
		t.Fatalf("decode mutation response: %v", err)
	}
	if mutResp.GrantsReadiness || mutResp.BypassesDecapodValidate || !mutResp.ZeroRepoWrites || mutResp.MutatesDecapodDir || mutResp.Receipt.ReceiptSHA256 == "" {
		t.Fatalf("mutation response violated invariants: %+v", mutResp)
	}
	if !cpStore.VerifyReceiptChain() {
		t.Fatalf("receipt hash chain verification failed")
	}

	recCanary := httptest.NewRecorder()
	reqCanary := httptest.NewRequest(http.MethodGet, "/api/v1/control-plane/manifest?principal="+canary, nil)
	reqCanary.Host = "127.0.0.1:3000"
	h.ServeHTTP(recCanary, reqCanary)
	if recCanary.Code != http.StatusInternalServerError ||
		recCanary.Header().Get("X-Darkmatter-Secret-Gate") != "blocked" ||
		!strings.Contains(recCanary.Body.String(), SecretGuardBlockedCode) ||
		strings.Contains(recCanary.Body.String(), canary) {
		t.Fatalf("ZeroSecretGate canary expected 500 secret_guard_blocked without echo, got code=%d gate=%q body=%s",
			recCanary.Code, recCanary.Header().Get("X-Darkmatter-Secret-Gate"), recCanary.Body.String())
	}
}

func TestControlPlaneEndpoints_RemoteViewGuardsAndZeroRepoWrites(t *testing.T) {

	repoDir := t.TempDir()
	decapodDir := filepath.Join(repoDir, ".decapod")
	if err := os.MkdirAll(decapodDir, 0o755); err != nil {
		t.Fatalf("mkdir .decapod: %v", err)
	}
	cfgPath := filepath.Join(decapodDir, "config.toml")
	origCfg := "schema_version = \"1.0.0\"\n[repo]\nproduct_name = \"remote-test\"\nbase_branch = \"main\"\n"
	if err := os.WriteFile(cfgPath, []byte(origCfg), 0o600); err != nil {
		t.Fatalf("write config.toml: %v", err)
	}
	origStat, err := os.Stat(cfgPath)
	if err != nil {
		t.Fatalf("stat config.toml: %v", err)
	}

	rawToken := strings.Join([]string{"dm", "rv", "cp294", "scoped", "observer", "774411"}, "_")
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-remote",
		AllowedHosts:  []string{"darkmatter.remote.internal"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-cp294-1",
				Token:        rawToken,
				Principal:    "auditor@remote.invalid",
				OrgID:        "org-remote",
				AllowedRepos: []string{"default"},
				ExpiresAt:    time.Now().UTC().Add(1 * time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatalf("NewRemoteViewAuthorizer: %v", err)
	}

	provider := &SQLiteProvider{
		Reader: &sqliteadapter.Reader{RepoRoot: repoDir},
	}
	h := NewHandler(Options{
		Provider:   provider,
		RemoteView: rvAuth,
	})

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/control-plane/manifest", nil)
		req.Host = "darkmatter.remote.internal"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("remote missing token expected 401, got %d", rec.Code)
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/control-plane/manifest?repo=other-tenant-repo", nil)
		req.Host = "darkmatter.remote.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "repository_forbidden") {
			t.Fatalf("remote unauthorized repo expected 403 repository_forbidden, got %d (%s)", rec.Code, rec.Body.String())
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/control-plane/manifest?role=org_admin&aal=aal2", nil)
		req.Host = "darkmatter.remote.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		req.Header.Set("X-Darkmatter-Role", "org_admin")
		req.Header.Set("X-Darkmatter-AAL", "aal2")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("remote GET manifest expected 200+enforced, got %d (%s)", rec.Code, rec.Body.String())
		}
		var m controlplane.ManifestResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatalf("decode remote manifest: %v", err)
		}
		if !m.ReadOnly || !m.RemoteViewReadOnly || !m.SourceFree || m.Principal.Role != controlplane.RoleOverseer || !m.Principal.ReadOnlyLocked {
			t.Fatalf("remote manifest failed read-only overseer lock: %+v", m)
		}
		for _, d := range m.Domains {
			if len(d.Actions) != 0 || !d.ReadOnly || !d.SourceFree {
				t.Fatalf("remote domain %s exposed mutating action or non-source-free posture: %+v", d.DomainID, d)
			}
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/control-plane/domain/delivery_policy", strings.NewReader(`{"action":"toggle_kill_switch"}`))
		req.Host = "darkmatter.remote.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden ||
			rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" ||
			!strings.Contains(rec.Body.String(), controlplane.ErrCodeControlPlaneReadOnly) {
			t.Fatalf("remote POST expected 403 CONTROL_PLANE_READ_ONLY+enforced, got %d gate=%q body=%s",
				rec.Code, rec.Header().Get("X-Darkmatter-Secret-Gate"), rec.Body.String())
		}
		foundDeny := false
		for _, a := range rvAuth.AuditEntries() {
			if a.Method == http.MethodPost && a.Reason == "control_plane_read_only" && a.Decision == "deny" {
				foundDeny = true
				break
			}
		}
		if !foundDeny {
			t.Fatalf("expected denied control_plane_read_only audit entry in RemoteViewAuthorizer")
		}
	}

	afterCfg, err := os.ReadFile(cfgPath)
	if err != nil || string(afterCfg) != origCfg {
		t.Fatalf(".decapod/config.toml was mutated or unreadable: err=%v", err)
	}
	afterStat, err := os.Stat(cfgPath)
	if err != nil || !afterStat.ModTime().Equal(origStat.ModTime()) {
		t.Fatalf(".decapod/config.toml mtime changed unexpectedly")
	}
}
