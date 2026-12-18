package server

import (
	"bytes"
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
	"github.com/DecapodLabs/darkmatter/internal/marketplace"
	"github.com/DecapodLabs/darkmatter/internal/scorecards"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	"github.com/DecapodLabs/darkmatter/internal/warroom"
)

func TestWave4AEndpoints_ZeroSecretGateMethodsWarRoomScorecardsMarketplace(t *testing.T) {
	const validToken = "amnion-wave4a-loopback-token"
	h := NewHandler(Options{
		Provider: &FixtureProvider{},
		VerifyAmnionToken: func(tok string) bool {
			return tok == validToken
		},
		SecretGateCanaries: []string{"DARKMATTER_SECRET_CANARY_W4A_HTTP"},
	})

	getRoutes := []struct {
		path       string
		wantSchema string
	}{
		{"/api/v1/warroom/sessions", warroom.SessionsListSchemaVersion},
		{"/api/v1/scorecards/overview", scorecards.OverviewSchemaVersion},
		{"/api/v1/scorecards/briefing", scorecards.BriefingSchemaVersion},
		{"/api/v1/marketplace/catalog", marketplace.CatalogSchemaVersion},
		{"/api/v1/marketplace/wizard/hashicorp-vault", marketplace.WizardSchemaVersion},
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
		"/api/v1/scorecards/overview",
		"/api/v1/scorecards/briefing",
		"/api/v1/marketplace/catalog",
		"/api/v1/marketplace/wizard/aws",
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

	postJSON := func(path, token, origin string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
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

	if rec := postJSON("/api/v1/warroom/sessions", "", "", map[string]any{"title": "Unauth"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /api/v1/warroom/sessions without token expected 401, got %d", rec.Code)
	}
	if rec := postJSON("/api/v1/warroom/sessions", validToken, "https://evil.example", map[string]any{"title": "CSRF"}); rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/v1/warroom/sessions with foreign Origin expected 403, got %d", rec.Code)
	}

	recCreate := postJSON("/api/v1/warroom/sessions", validToken, "", map[string]any{
		"title":    "P0 Checkout Latency Review",
		"mode":     "incident",
		"severity": "P0",
		"actor_id": "ic@acme.invalid",
	})
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/warroom/sessions expected 201, got %d (%s)", recCreate.Code, recCreate.Body.String())
	}
	var created warroom.Session
	if err := json.Unmarshal(recCreate.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created session: %v", err)
	}
	if created.SessionID == "" || !created.ZeroRepoWrites || created.GrantsReadiness {
		t.Fatalf("invalid created session: %+v", created)
	}

	syntheticAWSKey := strings.Join([]string{"AKIA", "IOSFODNN7", "EXAMPLE"}, "")
	recBadSec := postJSON("/api/v1/warroom/sessions/"+created.SessionID+"/events", validToken, "", map[string]any{
		"kind":    "annotation_added",
		"summary": "Found " + syntheticAWSKey + " in logs",
	})
	if recBadSec.Code != http.StatusBadRequest || !strings.Contains(recBadSec.Body.String(), "secret_input_rejected") || strings.Contains(recBadSec.Body.String(), syntheticAWSKey) {
		t.Fatalf("expected 400 secret_input_rejected without echo, got %d (%s)", recBadSec.Code, recBadSec.Body.String())
	}

	recEv := postJSON("/api/v1/warroom/sessions/"+created.SessionID+"/events", validToken, "", map[string]any{
		"kind":            "annotation_added",
		"annotation_kind": "decision",
		"summary":         "Hold rollout pending verified canary rollback receipt.",
		"path":            "internal/gateway/router.go",
		"line":            44,
	})
	if recEv.Code != http.StatusOK {
		t.Fatalf("POST event expected 200, got %d (%s)", recEv.Code, recEv.Body.String())
	}

	recSSE := httptest.NewRecorder()
	reqSSE := httptest.NewRequest(http.MethodGet, "/api/v1/warroom/sessions/"+created.SessionID+"?stream=1", nil)
	reqSSE.Host = "127.0.0.1:3000"
	h.ServeHTTP(recSSE, reqSSE)
	if recSSE.Code != http.StatusOK || !strings.Contains(recSSE.Header().Get("Content-Type"), "text/event-stream") || recSSE.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("SSE stream expected 200 text/event-stream + enforced gate, got %d ct=%q gate=%q", recSSE.Code, recSSE.Header().Get("Content-Type"), recSSE.Header().Get("X-Darkmatter-Secret-Gate"))
	}
	if !strings.Contains(recSSE.Body.String(), "event: warroom_event") {
		t.Fatalf("SSE body missing warroom_event frame: %s", recSSE.Body.String())
	}

	recPM := httptest.NewRecorder()
	reqPM := httptest.NewRequest(http.MethodGet, "/api/v1/warroom/sessions/"+created.SessionID+"/postmortem", nil)
	reqPM.Host = "127.0.0.1:3000"
	h.ServeHTTP(recPM, reqPM)
	if recPM.Code != http.StatusOK {
		t.Fatalf("GET postmortem expected 200, got %d", recPM.Code)
	}
	var pm warroom.PostmortemBundle
	if err := json.Unmarshal(recPM.Body.Bytes(), &pm); err != nil || pm.SchemaVersion != warroom.PostmortemSchemaVersion || !pm.ZeroTranscript || pm.BundleDigestSHA256 == "" {
		t.Fatalf("invalid postmortem bundle: %+v err=%v", pm, err)
	}

	for _, fmtName := range []string{"markdown", "html"} {
		recB := httptest.NewRecorder()
		reqB := httptest.NewRequest(http.MethodGet, "/api/v1/scorecards/briefing?format="+fmtName, nil)
		reqB.Host = "127.0.0.1:3000"
		h.ServeHTTP(recB, reqB)
		if recB.Code != http.StatusOK || recB.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("briefing format=%s expected 200+enforced, got %d", fmtName, recB.Code)
		}
		if strings.Contains(recB.Body.String(), "\u2014") {
			t.Fatalf("briefing format=%s emitted forbidden U+2014 em-dash", fmtName)
		}
	}

	for _, badWizard := range []string{
		"/api/v1/marketplace/wizard/aws?api_key=should_reject",
		"/api/v1/marketplace/wizard/hashicorp-vault?org=" + syntheticAWSKey,
		"/api/v1/marketplace/wizard/linear?note=DARKMATTER_SECRET_CANARY_W4A_HTTP",
	} {
		recW := httptest.NewRecorder()
		reqW := httptest.NewRequest(http.MethodGet, badWizard, nil)
		reqW.Host = "127.0.0.1:3000"
		h.ServeHTTP(recW, reqW)
		if recW.Code != http.StatusBadRequest || !strings.Contains(recW.Body.String(), "plaintext_secret_rejected") {
			t.Fatalf("GET %s expected 400 plaintext_secret_rejected, got %d (%s)", badWizard, recW.Code, recW.Body.String())
		}
		if strings.Contains(recW.Body.String(), syntheticAWSKey) || strings.Contains(recW.Body.String(), "DARKMATTER_SECRET_CANARY_W4A_HTTP") {
			t.Fatalf("wizard echoed secret value in error response: %s", recW.Body.String())
		}
	}

	recCanary := httptest.NewRecorder()
	reqCanary := httptest.NewRequest(http.MethodGet, "/api/v1/scorecards/briefing?title=DARKMATTER_SECRET_CANARY_W4A_HTTP", nil)
	reqCanary.Host = "127.0.0.1:3000"
	h.ServeHTTP(recCanary, reqCanary)
	if recCanary.Code != http.StatusInternalServerError || !strings.Contains(recCanary.Body.String(), SecretGuardBlockedCode) || strings.Contains(recCanary.Body.String(), "DARKMATTER_SECRET_CANARY_W4A_HTTP") {
		t.Fatalf("ZeroSecretGate expected 500 secret_guard_blocked without canary echo, got %d (%s)", recCanary.Code, recCanary.Body.String())
	}
}

func TestWave4AEndpoints_RemoteViewGuardsAndZeroRepoWrites(t *testing.T) {
	rawToken := strings.Join([]string{"dm", "rv", "wave4a", "scoped", "token", "654321"}, "_")
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-acme",
		AllowedHosts:  []string{"darkmatter.acme.internal"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-w4a-1",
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

	wrStore := warroom.NewStore(nil)
	otherSes, err := wrStore.CreateSession(warroom.CreateSessionRequest{
		SessionID: "wr_other_repo",
		Title:     "Unauthorized Repo Session",
		RepoID:    "secret-other-repo",
		OrgID:     "org-acme",
	})
	if err != nil {
		t.Fatalf("seed other repo session: %v", err)
	}

	hRV := NewHandler(Options{
		Provider:     &FixtureProvider{},
		RemoteView:   rvAuth,
		WarRoomStore: wrStore,
	})

	for _, postPath := range []string{"/api/v1/warroom/sessions", "/api/v1/warroom/sessions/" + otherSes.SessionID + "/events"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, postPath, strings.NewReader(`{"title":"blocked"}`))
		req.Host = "darkmatter.acme.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		hRV.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("remote POST %s expected 405, got %d (%s)", postPath, rec.Code, rec.Body.String())
		}
	}

	recForb := httptest.NewRecorder()
	reqForb := httptest.NewRequest(http.MethodGet, "/api/v1/warroom/sessions/"+otherSes.SessionID, nil)
	reqForb.Host = "darkmatter.acme.internal"
	reqForb.Header.Set("Authorization", "Bearer "+rawToken)
	hRV.ServeHTTP(recForb, reqForb)
	if recForb.Code != http.StatusForbidden {
		t.Fatalf("remote GET unauthorized warroom session expected 403, got %d (%s)", recForb.Code, recForb.Body.String())
	}

	for _, p := range []string{
		"/api/v1/warroom/sessions",
		"/api/v1/scorecards/overview",
		"/api/v1/scorecards/briefing",
		"/api/v1/marketplace/catalog",
		"/api/v1/marketplace/wizard/aws",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Host = "darkmatter.acme.internal"
		req.Header.Set("Authorization", "Bearer "+rawToken)
		hRV.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("remote GET %s expected 200+enforced, got %d (%s)", p, rec.Code, rec.Body.String())
		}
		var ro struct {
			RemoteViewReadOnly bool `json:"remote_view_read_only"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &ro); err != nil || !ro.RemoteViewReadOnly {
			t.Fatalf("remote GET %s must set remote_view_read_only=true, got %s", p, rec.Body.String())
		}
	}

	tmpRepo := t.TempDir()
	runGit := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = tmpRepo
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v (%s)", args, err, out)
		}
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(tmpRepo, "README.md"), []byte("# Wave 4A Repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "README.md")
	runGit("commit", "-m", "init")

	reader := &sqliteadapter.Reader{RepoRoot: tmpRepo}
	hRepo := NewHandler(Options{
		Provider: &SQLiteProvider{Reader: reader},
		VerifyAmnionToken: func(tok string) bool {
			return tok == "local-tok"
		},
	})
	for _, p := range []string{
		"/api/v1/warroom/sessions",
		"/api/v1/scorecards/overview",
		"/api/v1/scorecards/briefing",
		"/api/v1/marketplace/catalog",
		"/api/v1/marketplace/wizard/hashicorp-vault",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Host = "127.0.0.1:3000"
		hRepo.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("repo GET %s expected 200, got %d (%s)", p, rec.Code, rec.Body.String())
		}
	}

	statusOut, err := exec.Command("git", "-C", tmpRepo, "status", "--porcelain").CombinedOutput()
	if err != nil {
		t.Fatalf("git status failed: %v", err)
	}
	if strings.TrimSpace(string(statusOut)) != "" {
		t.Fatalf("Wave 4A routes mutated observed Git repository! git status:\n%s", statusOut)
	}
}
