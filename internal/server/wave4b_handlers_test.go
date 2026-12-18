package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/diligence"
	"github.com/DecapodLabs/darkmatter/internal/formal"
	"github.com/DecapodLabs/darkmatter/internal/sandbox"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func TestWave4BEndpoints_ZeroSecretGateMethodsSandboxDiligenceFormal(t *testing.T) {
	const validToken = "amnion-wave4b-loopback-token"
	dir := t.TempDir()
	bundlePath := filepath.Join(dir, "dactyl-sync.json")
	bundleBytes := []byte(`{"schema_version":"dactyl.bundle_sync.v1","units":[{"id":"u1"}]}`)
	if err := os.WriteFile(bundlePath, bundleBytes, 0o600); err != nil {
		t.Fatalf("write offline bundle: %v", err)
	}
	bundleSum := sha256.Sum256(bundleBytes)
	bundleSHA := hex.EncodeToString(bundleSum[:])

	h := NewHandler(Options{
		Provider: &FixtureProvider{},
		VerifyAmnionToken: func(tok string) bool {
			return tok == validToken
		},
		SecretGateCanaries: []string{"DARKMATTER_SECRET_CANARY_W4B_HTTP"},
		AirGapMode:         true,
		AirGapBundlePath:   bundlePath,
		SovereignRegion:    "us-gov-airgap",
	})

	getRoutes := []struct {
		path       string
		wantSchema string
	}{
		{"/api/v1/sandbox/overview", sandbox.OverviewSchemaVersion},
		{"/api/v1/diligence/room", diligence.DiligenceRoomSchemaVersion},
		{"/api/v1/diligence/airgap?verify_digest=" + bundleSHA, diligence.AirGapStatusSchemaVersion},
		{"/api/v1/diligence/partner", diligence.PartnerViewSchemaVersion},
		{"/api/v1/formal/strata", formal.FormalProofSchemaVersion},
		{"/api/v1/formal/pq-graph", formal.CryptoAgilitySchemaVersion},
		{"/api/v1/formal/outcomes", formal.StrategicOutcomesSchemaVersion},
	}

	for _, ep := range getRoutes {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, ep.path, nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d (%s)", ep.path, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET %s missing ZeroSecretGate headers: gate=%q cc=%q", ep.path, rec.Header().Get("X-Darkmatter-Secret-Gate"), rec.Header().Get("Cache-Control"))
		}
		var env struct {
			SchemaVersion           string `json:"schema_version"`
			GrantsReadiness         bool   `json:"grants_readiness"`
			BypassesDecapodValidate bool   `json:"bypasses_decapod_validate"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode %s: %v", ep.path, err)
		}
		if env.SchemaVersion != ep.wantSchema || env.GrantsReadiness || env.BypassesDecapodValidate {
			t.Fatalf("GET %s unexpected envelope: %+v", ep.path, env)
		}

		recH := httptest.NewRecorder()
		reqH := httptest.NewRequest(http.MethodHead, ep.path, nil)
		reqH.Host = "127.0.0.1:3000"
		h.ServeHTTP(recH, reqH)
		if recH.Code != http.StatusOK || recH.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("HEAD %s expected 200+enforced, got %d", ep.path, recH.Code)
		}
	}

	for _, ro := range []string{
		"/api/v1/sandbox/overview",
		"/api/v1/diligence/room",
		"/api/v1/diligence/airgap",
		"/api/v1/diligence/partner",
		"/api/v1/formal/strata",
		"/api/v1/formal/pq-graph",
		"/api/v1/formal/outcomes",
	} {
		for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(m, ro, strings.NewReader("{}"))
			req.Host = "127.0.0.1:3000"
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s expected 405, got %d", m, ro, rec.Code)
			}
		}
	}
	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sandbox/simulate", nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("GET /api/v1/sandbox/simulate expected 405+enforced, got %d", rec.Code)
		}
	}

	{
		recCloud := httptest.NewRecorder()
		reqCloud := httptest.NewRequest(http.MethodGet, "/api/v1/cloud/status", nil)
		reqCloud.Host = "127.0.0.1:3000"
		h.ServeHTTP(recCloud, reqCloud)
		if recCloud.Code != http.StatusForbidden || !strings.Contains(recCloud.Body.String(), "unsupported_in_air_gap") {
			t.Fatalf("Air-Gap GET /api/v1/cloud/status expected 403 unsupported_in_air_gap, got %d (%s)", recCloud.Code, recCloud.Body.String())
		}

		recHealth := httptest.NewRecorder()
		reqHealth := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		reqHealth.Host = "127.0.0.1:3000"
		h.ServeHTTP(recHealth, reqHealth)
		var health map[string]any
		_ = json.Unmarshal(recHealth.Body.Bytes(), &health)
		if health["air_gap_enforced"] != true || health["cloud_connect_enabled"] != false {
			t.Fatalf("health missing air_gap_enforced=true / cloud_connect_enabled=false: %+v", health)
		}
	}

	postSim := func(token, origin string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sandbox/simulate", bytes.NewReader(raw))
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set(amnionbridge.SessionTokenHeader, token)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := postSim("", "", map[string]any{"mutations": []any{}}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /api/v1/sandbox/simulate without token expected 401, got %d", rec.Code)
	}
	if rec := postSim(validToken, "https://evil.example", map[string]any{"mutations": []any{}}); rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/v1/sandbox/simulate with foreign Origin expected 403, got %d", rec.Code)
	}

	syntheticKey := strings.Join([]string{"AKIA", "IOSFODNN7", "EXAMPLE"}, "")
	if rec := postSim(validToken, "", map[string]any{
		"mutations": []map[string]any{
			{"kind": "file_edit", "path": "a.go", "summary": "leaked " + syntheticKey},
		},
	}); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "secret_input_rejected") || strings.Contains(rec.Body.String(), syntheticKey) {
		t.Fatalf("expected 400 secret_input_rejected without echo, got %d (%s)", rec.Code, rec.Body.String())
	}

	recOK := postSim(validToken, "", map[string]any{
		"title": "SQL Drop Simulation",
		"mutations": []map[string]any{
			{
				"kind":         "sql_migration",
				"operation":    "migrate_drop_column",
				"path":         "db/migrations/001.sql",
				"component_id": "core/ledger",
				"sql_snippet":  "ALTER TABLE ledger DROP COLUMN old_col;",
			},
		},
	})
	if recOK.Code != http.StatusOK || recOK.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("valid POST /api/v1/sandbox/simulate expected 200+enforced, got %d (%s)", recOK.Code, recOK.Body.String())
	}
	var simRep sandbox.SimulationReport
	if err := json.Unmarshal(recOK.Body.Bytes(), &simRep); err != nil {
		t.Fatalf("decode sim report: %v", err)
	}
	if simRep.SchemaVersion != sandbox.ReportSchemaVersion || simRep.Authoritative || simRep.GrantsReadiness || simRep.BypassesDecapodValidate || !simRep.ZeroRepoWrites {
		t.Fatalf("sim report violated epistemic/safety invariants: %+v", simRep)
	}

	recMD := httptest.NewRecorder()
	reqMD := httptest.NewRequest(http.MethodGet, "/api/v1/diligence/room?format=markdown", nil)
	reqMD.Host = "127.0.0.1:3000"
	h.ServeHTTP(recMD, reqMD)
	if recMD.Code != http.StatusOK || recMD.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" || strings.Contains(recMD.Body.String(), "\u2014") {
		t.Fatalf("diligence markdown failed gate or em-dash check: code=%d", recMD.Code)
	}

	recBadSlice := httptest.NewRecorder()
	reqBadSlice := httptest.NewRequest(http.MethodGet, "/api/v1/diligence/partner?slices=source_code", nil)
	reqBadSlice.Host = "127.0.0.1:3000"
	h.ServeHTTP(recBadSlice, reqBadSlice)
	if recBadSlice.Code != http.StatusForbidden || !strings.Contains(recBadSlice.Body.String(), "forbidden_partner_slice") {
		t.Fatalf("partner forbidden slice expected 403 forbidden_partner_slice, got %d (%s)", recBadSlice.Code, recBadSlice.Body.String())
	}

	recCanary := httptest.NewRecorder()
	reqCanary := httptest.NewRequest(http.MethodGet, "/api/v1/diligence/partner?partner_id=DARKMATTER_SECRET_CANARY_W4B_HTTP", nil)
	reqCanary.Host = "127.0.0.1:3000"
	h.ServeHTTP(recCanary, reqCanary)
	if recCanary.Code != http.StatusInternalServerError || !strings.Contains(recCanary.Body.String(), SecretGuardBlockedCode) || strings.Contains(recCanary.Body.String(), "DARKMATTER_SECRET_CANARY_W4B_HTTP") {
		t.Fatalf("ZeroSecretGate expected 500 secret_guard_blocked without canary echo, got %d (%s)", recCanary.Code, recCanary.Body.String())
	}
}

func TestWave4BEndpoints_RemoteViewGuardsPartnerTenantIsolationAndZeroRepoWrites(t *testing.T) {
	rawToken := strings.Join([]string{"dm", "rv", "wave4b", "scoped", "token", "987654"}, "_")
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-acme",
		AllowedHosts:  []string{"darkmatter.acme.internal"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-w4b-1",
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
		Provider:   &FixtureProvider{},
		RemoteView: rvAuth,
		PartnerGrants: []diligence.PartnerGrant{
			{
				GrantID:       "grant_foreign",
				PartnerOrgID:  "org-rival",
				OwnerOrgID:    "org-other",
				AllowedRepos:  []string{"secret-repo"},
				AllowedSlices: []diligence.PartnerSlice{diligence.SliceMaturityTier},
				IssuedAt:      time.Now().UTC().Add(-1 * time.Hour),
				ExpiresAt:     time.Now().UTC().Add(1 * time.Hour),
			},
			{
				GrantID:       "grant_expired",
				PartnerOrgID:  "org-acme",
				OwnerOrgID:    "org-acme",
				AllowedRepos:  []string{"default"},
				AllowedSlices: []diligence.PartnerSlice{diligence.SliceMaturityTier},
				IssuedAt:      time.Now().UTC().Add(-2 * time.Hour),
				ExpiresAt:     time.Now().UTC().Add(-1 * time.Minute),
			},
		},
	})

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sandbox/simulate", strings.NewReader(`{"mutations":[]}`))
		req.Host = "darkmatter.acme.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		hRV.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("remote POST /api/v1/sandbox/simulate expected 405, got %d (%s)", rec.Code, rec.Body.String())
		}
	}

	for _, tc := range []struct {
		path     string
		wantCode string
	}{
		{"/api/v1/diligence/partner?partner_id=grant_foreign", "cross_tenant_denied"},
		{"/api/v1/diligence/partner?partner_id=grant_expired", "partner_view_expired"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Host = "darkmatter.acme.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		hRV.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), tc.wantCode) {
			t.Fatalf("remote GET %s expected 403 %s, got %d (%s)", tc.path, tc.wantCode, rec.Code, rec.Body.String())
		}
	}

	for _, p := range []string{
		"/api/v1/sandbox/overview",
		"/api/v1/diligence/room",
		"/api/v1/diligence/airgap",
		"/api/v1/formal/strata",
		"/api/v1/formal/pq-graph",
		"/api/v1/formal/outcomes",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Host = "darkmatter.acme.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		hRV.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("remote GET %s expected 200+enforced, got %d (%s)", p, rec.Code, rec.Body.String())
		}
		var env struct {
			RemoteViewReadOnly bool `json:"remote_view_read_only"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || !env.RemoteViewReadOnly {
			t.Fatalf("remote GET %s must set remote_view_read_only=true: %s", p, rec.Body.String())
		}
	}

	repoDir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Wave4B", "GIT_AUTHOR_EMAIL=wave4b@acme.invalid",
			"GIT_COMMITTER_NAME=Wave4B", "GIT_COMMITTER_EMAIL=wave4b@acme.invalid",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, string(out))
		}
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repoDir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repoDir, "proofs"), 0o755); err != nil {
		t.Fatalf("mkdir proofs: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "proofs", "StateMachine.tla"), []byte("---- MODULE StateMachine ----\n====\n"), 0o644); err != nil {
		t.Fatalf("write tla: %v", err)
	}
	runGit("add", ".")
	runGit("commit", "-m", "init repo")

	statusBefore, _ := exec.Command("git", "-C", repoDir, "status", "--porcelain=v1").CombinedOutput()
	headBefore, _ := exec.Command("git", "-C", repoDir, "rev-parse", "HEAD").CombinedOutput()

	discovered, err := sqliteadapter.FromPaths([]string{repoDir})
	if err != nil {
		t.Fatalf("FromPaths: %v", err)
	}
	const localTok = "local-w4b-token"
	hReal := NewHandler(Options{
		Provider:          &MultiSQLiteProvider{Repos: discovered, DefaultRepo: discovered[0].ID},
		VerifyAmnionToken: func(tok string) bool { return tok == localTok },
	})

	for _, p := range []string{
		"/api/v1/sandbox/overview?repo=" + discovered[0].ID,
		"/api/v1/diligence/room?repo=" + discovered[0].ID,
		"/api/v1/diligence/airgap",
		"/api/v1/diligence/partner?repo=" + discovered[0].ID,
		"/api/v1/formal/strata?repo=" + discovered[0].ID,
		"/api/v1/formal/pq-graph?repo=" + discovered[0].ID,
		"/api/v1/formal/outcomes?repo=" + discovered[0].ID,
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Host = "127.0.0.1:3000"
		hReal.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("real-repo GET %s expected 200, got %d (%s)", p, rec.Code, rec.Body.String())
		}
	}

	simBody, _ := json.Marshal(map[string]any{
		"repo_id": discovered[0].ID,
		"title":   "Real Repo Zero-Write Check",
		"mutations": []map[string]any{
			{"kind": "file_edit", "path": "main.go", "operation": "modify", "summary": "Hypothetical edit"},
		},
	})
	recSim := httptest.NewRecorder()
	reqSim := httptest.NewRequest(http.MethodPost, "/api/v1/sandbox/simulate", bytes.NewReader(simBody))
	reqSim.Host = "127.0.0.1:3000"
	reqSim.Header.Set("Content-Type", "application/json")
	reqSim.Header.Set(amnionbridge.SessionTokenHeader, localTok)
	hReal.ServeHTTP(recSim, reqSim)
	if recSim.Code != http.StatusOK {
		t.Fatalf("real-repo POST simulate expected 200, got %d (%s)", recSim.Code, recSim.Body.String())
	}

	statusAfter, _ := exec.Command("git", "-C", repoDir, "status", "--porcelain=v1").CombinedOutput()
	headAfter, _ := exec.Command("git", "-C", repoDir, "rev-parse", "HEAD").CombinedOutput()
	if string(statusBefore) != string(statusAfter) || string(headBefore) != string(headAfter) {
		t.Fatalf("Wave 4B endpoints mutated real Git repository! before=(%q,%q) after=(%q,%q)", statusBefore, headBefore, statusAfter, headAfter)
	}
}
