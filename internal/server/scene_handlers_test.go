package server

import (
	"bytes"
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	_ "modernc.org/sqlite"
)

func createTestSceneRepo(t *testing.T, repoName string) (string, *sql.DB) {
	t.Helper()
	root := filepath.Join(t.TempDir(), repoName)
	dbPath := filepath.Join(root, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ddl := `
	CREATE TABLE tasks (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'open',
		owner TEXT NOT NULL DEFAULT '',
		assigned_to TEXT NOT NULL DEFAULT '',
		depends_on TEXT NOT NULL DEFAULT '',
		revision INTEGER NOT NULL DEFAULT 1,
		lease_generation INTEGER NOT NULL DEFAULT 1
	);
	CREATE TABLE task_verification (
		todo_id TEXT PRIMARY KEY,
		proof_plan TEXT NOT NULL DEFAULT '[]',
		verification_artifacts TEXT NOT NULL DEFAULT '[]',
		last_verified_at TEXT NOT NULL DEFAULT '',
		last_verified_status TEXT NOT NULL DEFAULT '',
		last_verified_notes TEXT NOT NULL DEFAULT '',
		verification_policy_days INTEGER NOT NULL DEFAULT 7,
		updated_at TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE events (
		event_id TEXT PRIMARY KEY,
		ts TEXT NOT NULL,
		seq INTEGER NOT NULL,
		stream TEXT NOT NULL,
		subject_kind TEXT NOT NULL DEFAULT '',
		subject_id TEXT NOT NULL DEFAULT '',
		event_type TEXT NOT NULL,
		payload TEXT NOT NULL DEFAULT '{}',
		actor TEXT NOT NULL DEFAULT 'decapod'
	);
	INSERT INTO tasks(id, title, status, assigned_to, revision, lease_generation)
	VALUES ('T-1', 'Initial task', 'in_progress', 'agent-1', 1, 1);
	INSERT INTO events(event_id, ts, seq, stream, subject_kind, subject_id, event_type, actor)
	VALUES ('ev-1', '2026-12-09T00:00:00Z', 1, 'todo', 'task', 'T-1', 'task.created', 'agent-1');
	`
	if _, err := db.Exec(ddl); err != nil {
		t.Fatalf("exec ddl: %v", err)
	}
	return root, db
}

func TestSceneEndpoints_ReadOnlySupervisoryAndInterventionPreview(t *testing.T) {
	root, db := createTestSceneRepo(t, "repo-live")
	defer db.Close()

	hUnavail := NewHandler(Options{
		Provider: &SQLiteProvider{Reader: sqliteadapter.New(root)},
	})

	for _, ep := range []string{"/api/scene/v1", "/api/scene/v1/reentry-delta", "/api/scene/v1/supervisory", "/api/scene/v1/intervention-preview"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, ep, nil)
		req.Host = "127.0.0.1:3000"
		hUnavail.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST %s expected 405, got %d", ep, rec.Code)
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
		req.Host = "evil.example.com"
		hUnavail.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("non-loopback Host expected 403, got %d", rec.Code)
		}
	}

	var firstScene scene.Scene
	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
		req.Host = "127.0.0.1:3000"
		hUnavail.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET /api/scene/v1 expected 200 no-store, got %d", rec.Code)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &firstScene); err != nil {
			t.Fatalf("decode scene: %v", err)
		}
		if firstScene.SchemaVersion != scene.SceneSchemaVersion || firstScene.Source.SnapshotID == "" || !firstScene.Source.ReadOnly {
			t.Fatalf("unexpected scene header: %+v", firstScene.Source)
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1/reentry-delta?baseline_ref=HEAD~1", nil)
		req.Host = "127.0.0.1:3000"
		hUnavail.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET reentry-delta expected 200, got %d", rec.Code)
		}
		var env supervisoryResponsePayload
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode supervisory envelope: %v", err)
		}
		if env.ContractVersion != scene.SupervisorySchemaVersion || env.Availability != "unavailable" || env.Projection.Baseline.Completeness != scene.HistoryUnavailable || !env.Projection.Baseline.IsObservationBaselineOnly {
			t.Fatalf("expected explicit unavailable decapod.observe-supervisory.v1 envelope, got %+v", env)
		}
		if env.DisplayPosture.Posture != "incomplete_observation" {
			t.Fatalf("expected incomplete_observation posture, got %+v", env.DisplayPosture)
		}
	}

	oldBin := filepath.Join(t.TempDir(), "decapod-legacy")
	if err := os.WriteFile(oldBin, []byte("#!/bin/sh\necho \"error: unrecognized subcommand 'observe'\" >&2\nexit 2\n"), 0o755); err != nil {
		t.Fatalf("write old bin: %v", err)
	}
	hOld := NewHandler(Options{
		Provider:      &SQLiteProvider{Reader: sqliteadapter.New(root)},
		DecapodBinary: oldBin,
	})
	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1/supervisory?baseline_ref=HEAD~1", nil)
		req.Host = "127.0.0.1:3000"
		hOld.ServeHTTP(rec, req)
		var env supervisoryResponsePayload
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode unsupported env: %v", err)
		}
		if env.Availability != "unsupported_decapod_release" || env.Projection.Baseline.Completeness != scene.HistoryUnavailable {
			t.Fatalf("expected unsupported_decapod_release degradation, got %+v", env)
		}
	}

	kernelProj := scene.SupervisoryReentryProjection{
		SchemaVersion:           scene.ObserveSchemaVersion,
		ProjectionSchemaVersion: scene.SupervisorySchemaVersion,
		ReadOnly:                true,
		Authoritative:           false,
		NoFabricatedCausalLinks: true,
		NoHumanCLIInstructions:  true,
		Baseline: scene.BaselineObservationRef{
			BaselineRef:               "HEAD~1",
			IsObservationBaselineOnly: true,
			ResolutionStatus:          scene.BaselineResolved,
			Completeness:              scene.HistoryComplete,
		},
		MaterialDecisions: []scene.MaterialDecisionDelta{},
		ActionableHumanDependencies: []scene.ActionableHumanDependency{
			{
				DependencyID:          "dep:kernel:t1",
				Class:                 scene.WorkRequiredHumanDecision,
				SubjectKind:           "task",
				SubjectID:             "T-1",
				SubjectRevision:       "rev:1",
				Scope:                 "repo-live",
				DecisionQuestion:      "Confirm scope expansion for T-1?",
				WhyAgentCannotSettle:  "Scope expansion requires human intent authority.",
				RequiredAuthority:     "repository_maintainer",
				Freshness:             "current",
				PermittedContinuation: "Continue non-conflicting verification.",
				AdmissibleDependency:  true,
				EpistemicClass:        scene.EpistemicObservedRecordedFact,
			},
		},
	}
	rawKernel, _ := json.Marshal(kernelProj)
	payloadFile := filepath.Join(t.TempDir(), "kernel_supervisory.json")
	if err := os.WriteFile(payloadFile, rawKernel, 0o644); err != nil {
		t.Fatalf("write kernel json: %v", err)
	}
	goodBin := filepath.Join(t.TempDir(), "decapod-modern")
	if err := os.WriteFile(goodBin, []byte("#!/bin/sh\nwhile IFS= read -r line || [ -n \"$line\" ]; do printf '%s\\n' \"$line\"; done < \""+payloadFile+"\"\n"), 0o755); err != nil {
		t.Fatalf("write good bin: %v", err)
	}
	hLive := NewHandler(Options{
		Provider:      &SQLiteProvider{Reader: sqliteadapter.New(root)},
		DecapodBinary: goodBin,
	})
	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1/reentry-delta?baseline_ref=HEAD~1", nil)
		req.Host = "127.0.0.1:3000"
		hLive.ServeHTTP(rec, req)
		var env supervisoryResponsePayload
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode live supervisory env: %v", err)
		}
		if env.Availability != "available" || env.DisplayPosture.Posture != "actionable_exception" || len(env.SpecimenMarkers) != 1 || env.Projection.SchemaVersion != scene.ObserveSchemaVersion || env.Projection.ProjectionSchemaVersion != scene.SupervisorySchemaVersion {
			t.Fatalf("expected available/actionable_exception with 1 projected spatial marker and PR #2320 wire versions, got %+v", env)
		}
	}

	{
		targetCID := firstScene.Source.RepoScope + "::task::T-1"
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1/intervention-preview?canonical_id="+url.QueryEscape(targetCID), nil)
		req.Host = "127.0.0.1:3000"
		hLive.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET intervention-preview expected 200, got %d", rec.Code)
		}
		body := rec.Body.String()
		for _, forbidden := range []string{"decapod ", "DECAPOD_", "--approval-id", "--decision-id", "urgency_score"} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("P0 violation: forbidden token %q in intervention-preview response", forbidden)
			}
		}
		var prev scene.InterventionPreview
		if err := json.Unmarshal([]byte(body), &prev); err != nil {
			t.Fatalf("decode preview: %v", err)
		}
		if !prev.SubjectFound || !prev.SelectionIsContextOnly || prev.MutatingActionExecuted || !prev.ZeroCLICommands {
			t.Fatalf("unexpected preview invariants: %+v", prev)
		}
		if prev.KernelHumanDependency == nil || prev.KernelHumanDependency.DependencyID != "dep:kernel:t1" {
			t.Fatalf("expected kernel ActionableHumanDependency bound into preview, got %+v", prev.KernelHumanDependency)
		}
	}
}

func TestSceneEndpoints_FixtureAndMultiRepoCompose(t *testing.T) {
	hFix := NewHandler(Options{Provider: &FixtureProvider{}})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
	req.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("fixture scene expected 200, got %d", rec.Code)
	}
	var fix scene.Scene
	if err := json.Unmarshal(rec.Body.Bytes(), &fix); err != nil {
		t.Fatalf("decode fixture scene: %v", err)
	}
	if fix.Source.Mode != "fixture" || len(fix.Entities) == 0 {
		t.Fatalf("expected non-empty fixture scene, got %+v", fix.Source)
	}

	recSup := httptest.NewRecorder()
	reqSup := httptest.NewRequest(http.MethodGet, "/api/scene/v1/reentry-delta", nil)
	reqSup.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(recSup, reqSup)
	if recSup.Code != http.StatusOK {
		t.Fatalf("fixture supervisory expected 200, got %d", recSup.Code)
	}
	var fixEnv supervisoryResponsePayload
	if err := json.Unmarshal(recSup.Body.Bytes(), &fixEnv); err != nil {
		t.Fatalf("decode fixture supervisory: %v", err)
	}
	if fixEnv.ContractVersion != scene.SupervisorySchemaVersion || fixEnv.Availability != "fixture" || !fixEnv.Projection.Baseline.IsObservationBaselineOnly {
		t.Fatalf("unexpected fixture supervisory envelope: %+v", fixEnv)
	}

	rootA, dbA := createTestSceneRepo(t, "alpha")
	defer dbA.Close()
	rootB, dbB := createTestSceneRepo(t, "beta")
	defer dbB.Close()
	discovered, err := sqliteadapter.FromPaths([]string{rootA, rootB})
	if err != nil {
		t.Fatalf("FromPaths: %v", err)
	}
	hMulti := NewHandler(Options{Provider: &MultiSQLiteProvider{Repos: discovered}})
	recM := httptest.NewRecorder()
	reqM := httptest.NewRequest(http.MethodGet, "/api/scene/v1?compose=1", nil)
	reqM.Host = "127.0.0.1:3000"
	hMulti.ServeHTTP(recM, reqM)
	if recM.Code != http.StatusOK {
		t.Fatalf("compose scene expected 200, got %d", recM.Code)
	}
	var composed scene.Scene
	if err := json.Unmarshal(recM.Body.Bytes(), &composed); err != nil {
		t.Fatalf("decode composed scene: %v", err)
	}
	if composed.Source.Mode != "composed_multi_repo" || !composed.CoordinatePolicy.CrossRepoAutoLinkForbidden {
		t.Fatalf("unexpected composed scene metadata: %+v %+v", composed.Source, composed.CoordinatePolicy)
	}
}

func TestMorphogenesisStaticAssets_EmbeddedAndStrictCSP(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}})
	cases := []struct {
		path string
		ct   string
	}{
		{"/morphogenesis", "text/html"},
		{"/morphogenesis/", "text/html"},
		{"/morphogenesis/morphogenesis.js", "application/javascript"},
		{"/morphogenesis/topology_layout.js", "application/javascript"},
		{"/morphogenesis/reasoning_program.js", "application/javascript"},
		{"/morphogenesis/design_space.js", "application/javascript"},
		{"/morphogenesis/split_comparator.js", "application/javascript"},
		{"/morphogenesis/webgl2_engine.js", "application/javascript"},
		{"/morphogenesis/superstructure_controller.js", "application/javascript"},
		{"/morphogenesis/preview_adapter.js", "application/javascript"},
		{"/morphogenesis/local_http_adapter.js", "application/javascript"},
		{"/morphogenesis/renderer.js", "application/javascript"},
		{"/morphogenesis/superstructure.css", "text/css"},
		{"/morphogenesis/style.css", "text/css"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Header().Get("Content-Type"), tc.ct) {
			t.Fatalf("GET %s expected Content-Type containing %q, got %q", tc.path, tc.ct, rec.Header().Get("Content-Type"))
		}
		if rec.Header().Get("Content-Security-Policy") != StrictCSP {
			t.Fatalf("GET %s missing StrictCSP header", tc.path)
		}
	}
}

func TestValidationConstellationEndpoints_ReadOnlyAndFiltered(t *testing.T) {

	hFix := NewHandler(Options{Provider: &FixtureProvider{}})
	for _, endpoint := range []string{"/api/v1/constellation", "/api/scene/v1/constellation"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, endpoint, nil)
		req.Host = "127.0.0.1:3000"
		hFix.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d (%s)", endpoint, rec.Code, rec.Body.String())
		}
		var vc snapshot.ValidationConstellation
		if err := json.Unmarshal(rec.Body.Bytes(), &vc); err != nil {
			t.Fatalf("decode %s: %v", endpoint, err)
		}
		if vc.SchemaVersion != snapshot.ValidationConstellationSchemaVersion || !vc.ReadOnly {
			t.Fatalf("unexpected constellation header from %s: %+v", endpoint, vc)
		}
		if len(vc.Groups) == 0 || len(vc.Bindings) == 0 {
			t.Fatalf("expected non-empty groups and bindings from %s", endpoint)
		}

		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
			mRec := httptest.NewRecorder()
			mReq := httptest.NewRequest(method, endpoint, nil)
			mReq.Host = "127.0.0.1:3000"
			hFix.ServeHTTP(mRec, mReq)
			if mRec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s expected 405, got %d", method, endpoint, mRec.Code)
			}
		}
	}

	recF := httptest.NewRecorder()
	reqF := httptest.NewRequest(http.MethodGet, "/api/v1/constellation?applicability=wrong_candidate", nil)
	reqF.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(recF, reqF)
	if recF.Code != http.StatusOK {
		t.Fatalf("filtered constellation expected 200, got %d", recF.Code)
	}
	var filtered snapshot.ValidationConstellation
	if err := json.Unmarshal(recF.Body.Bytes(), &filtered); err != nil {
		t.Fatalf("decode filtered constellation: %v", err)
	}
	if len(filtered.Bindings) == 0 {
		t.Fatalf("expected wrong_candidate bindings in fixture constellation")
	}
	for _, b := range filtered.Bindings {
		if b.Applicability != snapshot.ApplicabilityWrongCandidate {
			t.Fatalf("filter leaked non-wrong_candidate binding: %+v", b)
		}
	}

	recBadApp := httptest.NewRecorder()
	reqBadApp := httptest.NewRequest(http.MethodGet, "/api/v1/constellation?applicability=bogus", nil)
	reqBadApp.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(recBadApp, reqBadApp)
	if recBadApp.Code != http.StatusBadRequest {
		t.Fatalf("invalid applicability expected 400, got %d", recBadApp.Code)
	}

	recBadObl := httptest.NewRecorder()
	reqBadObl := httptest.NewRequest(http.MethodGet, "/api/v1/constellation?obligation=../escape", nil)
	reqBadObl.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(recBadObl, reqBadObl)
	if recBadObl.Code != http.StatusBadRequest {
		t.Fatalf("invalid obligation expected 400, got %d", recBadObl.Code)
	}

	repoDir, db := createTestSceneRepo(t, "repo-constellation")
	defer db.Close()
	hLive := NewHandler(Options{Provider: &SQLiteProvider{Reader: sqliteadapter.New(repoDir)}})

	recLive := httptest.NewRecorder()
	reqLive := httptest.NewRequest(http.MethodGet, "/api/v1/constellation", nil)
	reqLive.Host = "127.0.0.1:3000"
	hLive.ServeHTTP(recLive, reqLive)
	if recLive.Code != http.StatusOK {
		t.Fatalf("live GET /api/v1/constellation expected 200, got %d (%s)", recLive.Code, recLive.Body.String())
	}
	var liveVC snapshot.ValidationConstellation
	if err := json.Unmarshal(recLive.Body.Bytes(), &liveVC); err != nil {
		t.Fatalf("decode live constellation: %v", err)
	}
	if !liveVC.ReadOnly || liveVC.SchemaVersion != snapshot.ValidationConstellationSchemaVersion {
		t.Fatalf("unexpected live constellation header: %+v", liveVC)
	}
}

func TestSceneAtlasEndpoint_ReadOnlyScopeSwitchingAndAdversarialFixture(t *testing.T) {
	hFix := NewHandler(Options{Provider: &FixtureProvider{}})

	for _, ep := range []string{"/api/scene/v1/atlas", "/api/v1/atlas"} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(method, ep, nil)
			req.Host = "127.0.0.1:3000"
			hFix.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s expected 405, got %d", method, ep, rec.Code)
			}
			if rec.Header().Get("Allow") != "GET, HEAD" {
				t.Fatalf("%s %s expected Allow: GET, HEAD, got %q", method, ep, rec.Header().Get("Allow"))
			}
		}

		recH := httptest.NewRecorder()
		reqH := httptest.NewRequest(http.MethodHead, ep, nil)
		reqH.Host = "127.0.0.1:3000"
		hFix.ServeHTTP(recH, reqH)
		if recH.Code != http.StatusOK || recH.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("HEAD %s expected 200 no-store, got %d cc=%q", ep, recH.Code, recH.Header().Get("Cache-Control"))
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1/atlas", nil)
		req.Host = "remote.example.com"
		hFix.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("non-loopback Host expected 403, got %d", rec.Code)
		}
	}

	for _, bad := range []string{
		"/api/scene/v1/atlas?scope=unknown",
		"/api/scene/v1/atlas?scope=task&scope_id=../escape",
		"/api/scene/v1/atlas?retain_intent=../bad",
		"/api/scene/v1/atlas?retain_evidence=../bad",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, bad, nil)
		req.Host = "127.0.0.1:3000"
		hFix.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET %s expected 400 no-store, got %d cc=%q", bad, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1/atlas?scope=repository", nil)
		req.Host = "127.0.0.1:3000"
		hFix.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET fixture atlas expected 200 no-store, got %d", rec.Code)
		}
		var atlas scene.AtlasResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &atlas); err != nil {
			t.Fatalf("decode atlas: %v", err)
		}
		if atlas.SchemaVersion != scene.AtlasSchemaVersion || !atlas.ReadOnly || atlas.Summary.ProductivityInferred {
			t.Fatalf("unexpected atlas envelope: %+v %+v", atlas.SchemaVersion, atlas.Summary)
		}
		if atlas.Summary.ConcurrentComponents < 1 || atlas.Summary.ResourceContentions < 1 || atlas.Summary.CustodyConflicts < 1 {
			t.Fatalf("expected concurrent components, resource contentions, and custody conflicts in fixture: %+v", atlas.Summary)
		}
	}

	scopeChecks := []struct {
		scope   string
		scopeID string
	}{
		{"task", "T-router-auth"},
		{"agent", "agent-beta"},
		{"workspace", "wt-alpha-router"},
		{"prospective_pr", "pr:agent/agent-alpha/T-router-auth"},
	}
	for _, sc := range scopeChecks {
		u := "/api/v1/atlas?scope=" + url.QueryEscape(sc.scope) +
			"&scope_id=" + url.QueryEscape(sc.scopeID) +
			"&retain_intent=" + url.QueryEscape("intent:carried-origin") +
			"&retain_evidence=" + url.QueryEscape("darkmatter-fixture::task_verification::T-router-auth")
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, u, nil)
		req.Host = "127.0.0.1:3000"
		hFix.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET %s expected 200 no-store, got %d", u, rec.Code)
		}
		var atlas scene.AtlasResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &atlas); err != nil {
			t.Fatalf("decode scoped atlas %s: %v", sc.scope, err)
		}
		if !atlas.Scope.Matched || string(atlas.Scope.Kind) != sc.scope {
			t.Fatalf("scope %s not matched: %+v", sc.scope, atlas.Scope)
		}
		foundIntent := false
		for _, r := range atlas.Scope.RetainedIntentRefs {
			if r == "intent:carried-origin" {
				foundIntent = true
			}
		}
		foundEvidence := false
		for _, r := range atlas.Scope.RetainedEvidenceRefs {
			if r == "darkmatter-fixture::task_verification::T-router-auth" {
				foundEvidence = true
			}
		}
		if !foundIntent || !foundEvidence {
			t.Fatalf("scope %s dropped retained intent (%v) or evidence (%v): %+v", sc.scope, foundIntent, foundEvidence, atlas.Scope)
		}
	}

	root, db := createTestSceneRepo(t, "repo-atlas-live")
	defer db.Close()
	hLive := NewHandler(Options{Provider: &SQLiteProvider{Reader: sqliteadapter.New(root)}})
	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/scene/v1/atlas", nil)
		req.Host = "127.0.0.1:3000"
		hLive.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET live atlas expected 200 no-store, got %d", rec.Code)
		}
		var atlas scene.AtlasResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &atlas); err != nil {
			t.Fatalf("decode live atlas: %v", err)
		}
		if atlas.SchemaVersion != scene.AtlasSchemaVersion || !atlas.ReadOnly || len(atlas.Lanes) == 0 {
			t.Fatalf("unexpected live atlas response: %+v", atlas)
		}
	}
}

func TestSceneReturnToWorkBriefingEndpointRemoteScopeAndZeroSecretGate139(t *testing.T) {
	// 1. Fixture loopback briefing obeys ZeroSecretGate and pinned cursor parameters
	hFix := NewHandler(Options{Provider: &FixtureProvider{}})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/scene/v1/return-to-work-briefing?since_seq=10&since_revision=11112222&baseline_ref=baseline:fix&window_id=win-fix-01", nil)
	req.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET briefing fixture expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("expected X-Darkmatter-Secret-Gate=enforced, got %q", rec.Header().Get("X-Darkmatter-Secret-Gate"))
	}
	var b scene.ReturnToWorkBriefing
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("decode fixture briefing: %v", err)
	}
	if b.SchemaVersion != scene.ReturnToWorkBriefingSchemaVersion || b.GrantsAuthority || b.DerivedFromConversationSummary ||
		b.Cursor.WindowID != "win-fix-01" || b.Cursor.SinceSeq == nil || *b.Cursor.SinceSeq != 10 {
		t.Fatalf("unexpected fixture briefing payload: %+v", b)
	}
	if b.Deduplication.DuplicatesSuppressed < 1 {
		t.Fatalf("expected fixture duplicate notification collapsed, got %+v", b.Deduplication)
	}

	// 2. POST rejected 405 (strictly read-only)
	postRec := httptest.NewRecorder()
	postReq := httptest.NewRequest(http.MethodPost, "/api/scene/v1/return-to-work-briefing", nil)
	postReq.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST briefing expected 405, got %d", postRec.Code)
	}

	// 3. Remote view enforces RemoteViewPrincipal scope, wrong-repo 403, and revoked token 401
	rootA, dbA := createTestSceneRepo(t, "repo-alpha")
	defer dbA.Close()
	rootB, dbB := createTestSceneRepo(t, "repo-beta")
	defer dbB.Close()
	multi := &MultiSQLiteProvider{
		Repos: []sqliteadapter.DiscoveredRepo{
			{ID: "repo-alpha", Name: "repo-alpha", RepoRoot: rootA, Reader: sqliteadapter.New(rootA)},
			{ID: "repo-beta", Name: "repo-beta", RepoRoot: rootB, Reader: sqliteadapter.New(rootB)},
		},
		DefaultRepo: "repo-alpha",
	}
	rawTok := "dm_remote_briefing_token_0123456789abcdef"
	authz, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-briefing",
		AllowedHosts:  []string{"briefing.example.invalid"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-brief-1",
				Token:        rawTok,
				Principal:    "alice@example.invalid",
				OrgID:        "org-briefing",
				AllowedRepos: []string{"repo-alpha"},
				ExpiresAt:    time.Now().UTC().Add(24 * time.Hour),
			},
		},
		Now: time.Now,
	})
	if err != nil {
		t.Fatalf("NewRemoteViewAuthorizer: %v", err)
	}
	hRemote := NewHandler(Options{
		Provider:   multi,
		RemoteView: authz,
	})

	// Authorized repo-alpha succeeds with ZeroSecretGate enforced
	okRec := httptest.NewRecorder()
	okReq := httptest.NewRequest(http.MethodGet, "/api/scene/v1/return-to-work-briefing?repo=repo-alpha&window_id=win-remote", nil)
	okReq.Host = "briefing.example.invalid"
	okReq.Header.Set("Authorization", "Bearer "+rawTok)
	hRemote.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK || okRec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("authorized remote briefing expected 200+secret-gate, got %d hdr=%q body=%s", okRec.Code, okRec.Header().Get("X-Darkmatter-Secret-Gate"), okRec.Body.String())
	}

	// Out-of-scope repo-beta MUST fail 403
	forbRec := httptest.NewRecorder()
	forbReq := httptest.NewRequest(http.MethodGet, "/api/scene/v1/return-to-work-briefing?repo=repo-beta", nil)
	forbReq.Host = "briefing.example.invalid"
	forbReq.Header.Set("Authorization", "Bearer "+rawTok)
	hRemote.ServeHTTP(forbRec, forbReq)
	if forbRec.Code != http.StatusForbidden {
		t.Fatalf("out-of-scope repo-beta expected 403, got %d", forbRec.Code)
	}

	// Live token revocation MUST immediately return 401
	authz.RevokeToken("tok-brief-1")
	revRec := httptest.NewRecorder()
	revReq := httptest.NewRequest(http.MethodGet, "/api/scene/v1/return-to-work-briefing?repo=repo-alpha", nil)
	revReq.Host = "briefing.example.invalid"
	revReq.Header.Set("Authorization", "Bearer "+rawTok)
	hRemote.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token expected 401, got %d", revRec.Code)
	}
}

func TestSceneEndpointsZeroSecretGateAndGzipEnforcement139(t *testing.T) {
	// 1. All scene endpoints enforce X-Darkmatter-Secret-Gate: enforced
	hFix := NewHandler(Options{Provider: &FixtureProvider{}})
	for _, path := range []string{
		"/api/scene/v1",
		"/api/scene/v1/reentry-delta",
		"/api/scene/v1/supervisory",
		"/api/scene/v1/return-to-work-briefing",
		"/api/scene/v1/intervention-preview",
	} {
		if !isZeroSecretGatedPath(path) {
			t.Fatalf("expected isZeroSecretGatedPath(%q) == true", path)
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Host = "127.0.0.1:3000"
		hFix.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d: %s", path, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("GET %s missing X-Darkmatter-Secret-Gate=enforced, got %q", path, rec.Header().Get("X-Darkmatter-Secret-Gate"))
		}
	}

	// 2. ZeroSecretGate MUST block secret canaries even when response is Content-Encoding: gzip!
	canary := strings.Join([]string{"DARKMATTER", "SECRET", "CANARY", "GZIP", "987654321"}, "_")
	gate := NewZeroSecretGate([]string{canary})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	gate.ServeGated(rec, req, func(w http.ResponseWriter, _ *http.Request) {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		_, _ = gz.Write([]byte(`{"scene":"ok","note":"` + canary + `"}`))
		_ = gz.Close()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	})
	if rec.Code != http.StatusInternalServerError || rec.Header().Get("X-Darkmatter-Secret-Gate") != "blocked" {
		t.Fatalf("gzipped secret canary MUST fail closed 500 blocked, got %d hdr=%q body=%s",
			rec.Code, rec.Header().Get("X-Darkmatter-Secret-Gate"), rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), canary) {
		t.Fatal("blocked ZeroSecretGate response echoed gzipped canary")
	}

	// 3. Clean gzipped scene response passes with gzip preserved and enforced header
	cleanRec := httptest.NewRecorder()
	cleanReq := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
	cleanReq.Header.Set("Accept-Encoding", "gzip")
	gate.ServeGated(cleanRec, cleanReq, func(w http.ResponseWriter, _ *http.Request) {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		_, _ = gz.Write([]byte(`{"scene":"clean"}`))
		_ = gz.Close()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	})
	if cleanRec.Code != http.StatusOK || cleanRec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" || cleanRec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("clean gzipped response expected 200+enforced+gzip, got %d hdr=%v", cleanRec.Code, cleanRec.Header())
	}

	// 4. Live SQLite scene repo containing a secret canary in knowledge content is blocked on /api/scene/v1
	rootS, dbS := createTestSceneRepo(t, "repo-secret-scene")
	defer dbS.Close()
	if _, err := dbS.Exec(`CREATE TABLE IF NOT EXISTS knowledge (id TEXT PRIMARY KEY, title TEXT, content TEXT, provenance TEXT, status TEXT, created_at TEXT)`); err != nil {
		t.Fatalf("create knowledge table: %v", err)
	}
	if _, err := dbS.Exec(`INSERT INTO knowledge (id, title, content, provenance, status, created_at) VALUES ('K-leak', 'Leaky note', ?, 'test', 'active', '2026-12-25T00:00:00Z')`, "token="+canary); err != nil {
		t.Fatalf("insert canary knowledge: %v", err)
	}
	hLive := NewHandler(Options{
		Provider:           &SQLiteProvider{RepoRoot: rootS, Reader: sqliteadapter.New(rootS)},
		SecretGateCanaries: []string{canary},
	})
	liveRec := httptest.NewRecorder()
	liveReq := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
	liveReq.Host = "127.0.0.1:3000"
	liveReq.Header.Set("Accept-Encoding", "gzip")
	hLive.ServeHTTP(liveRec, liveReq)
	if liveRec.Code != http.StatusInternalServerError || liveRec.Header().Get("X-Darkmatter-Secret-Gate") != "blocked" {
		t.Fatalf("live /api/scene/v1 containing canary MUST fail closed 500 blocked, got %d hdr=%q body=%s",
			liveRec.Code, liveRec.Header().Get("X-Darkmatter-Secret-Gate"), liveRec.Body.String())
	}
	if strings.Contains(liveRec.Body.String(), canary) {
		t.Fatal("live /api/scene/v1 blocked response echoed secret canary")
	}
}
