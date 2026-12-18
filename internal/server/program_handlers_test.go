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

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/programs"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func initServerProgramTestGitRepo(t *testing.T) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	writeFile := func(rel, body string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	runGit := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
		return string(bytes.TrimSpace(out))
	}

	writeFile("go.mod", "module example.com/testprog\n\ngo 1.24\n")
	writeFile("pkg/a/a.go", "package a\nimport _ \"example.com/testprog/pkg/b\"\nfunc A() {}\n")
	writeFile("pkg/b/b.go", "package b\nimport _ \"example.com/testprog/pkg/a\"\nfunc B() {}\n")
	writeFile("pkg/c/c.go", "package c\nimport _ \"example.com/testprog/pkg/a\"\nfunc C() {}\n")
	runGit("init", "-b", "main")
	runGit("add", ".")
	runGit("commit", "-m", "rev1: cyclic a<->b with c->a")
	rev1 := runGit("rev-parse", "HEAD")

	writeFile("pkg/d/d.go", "package d\nimport _ \"example.com/testprog/pkg/b\"\nfunc D() {}\n")
	runGit("add", ".")
	runGit("commit", "-m", "rev2: add d->b")
	rev2 := runGit("rev-parse", "HEAD")
	return dir, rev1, rev2
}

func makeLoopbackJSONReq(method, target string, body any) *http.Request {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, target, &buf)
	req.RemoteAddr = "127.0.0.1:43210"
	req.Host = "127.0.0.1:4410"
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func TestProgramHandlers_ContentTypeLoopbackAndEndpoints(t *testing.T) {
	repoDir, rev1, rev2 := initServerProgramTestGitRepo(t)
	discovered, err := sqliteadapter.FromPaths([]string{repoDir})
	if err != nil || len(discovered) == 0 {
		t.Fatalf("FromPaths failed: %v", err)
	}
	provider := &MultiSQLiteProvider{
		Repos:       discovered,
		DefaultRepo: discovered[0].ID,
	}
	progStore, err := programs.NewStore(filepath.Join(t.TempDir(), "programs"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	handler := NewHandler(Options{
		Provider:     provider,
		ProgramStore: progStore,
		Version:      "4.5.0-frontier",
	})

	for _, path := range []string{"/api/codebase/v1/program", "/api/codebase/v1/counterfactual", "/api/programs/v1"} {
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(`{}`))
		req.RemoteAddr = "127.0.0.1:43210"
		req.Host = "127.0.0.1:4410"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("POST %s without Content-Type expected 415, got %d", path, rec.Code)
		}
	}

	nonLocal := makeLoopbackJSONReq(http.MethodGet, "/api/codebase/v1/fusion", nil)
	nonLocal.Host = "evil.example:4410"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, nonLocal)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback Host expected 403, got %d", rec.Code)
	}
	crossOrigin := makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/program", map[string]any{})
	crossOrigin.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, crossOrigin)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin Origin expected 403, got %d", rec.Code)
	}

	badCF := makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/counterfactual", map[string]any{
		"rev": rev1,
		"perturbation": map[string]any{
			"op": "add_synthetic_edge", "from": "pkg/a", "to": "pkg/c",
		},
	})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, badCF)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("additive counterfactual expected 400, got %d: %s", rec.Code, rec.Body.String())
	}

	goodCF := makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/counterfactual", map[string]any{
		"rev": rev1,
		"perturbation": map[string]any{
			"op": "omit_edge", "from": "pkg/b", "to": "pkg/a",
		},
	})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, goodCF)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid counterfactual expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var cfResp manifold.CounterfactualResult
	if err := json.Unmarshal(rec.Body.Bytes(), &cfResp); err != nil {
		t.Fatalf("decode counterfactual: %v", err)
	}
	if cfResp.EpistemicClass != manifold.CounterfactualEpistemicClass || cfResp.MutatesRepository || cfResp.Delta.DeltaSCCCount != -1 {
		t.Fatalf("unexpected counterfactual response: %+v", cfResp)
	}

	dag := manifold.ReasoningProgram{
		Title:   "Cycle Cut DAG",
		Stratum: "code_graph",
		Stages: []manifold.ProgramStage{
			{ID: "step_1", Kind: "surgical", Surgical: &manifold.ProgramSurgicalSpec{Mode: "mfas", MaxK: 4}},
			{ID: "step_2", Kind: "counterfactual", Perturbation: &manifold.CounterfactualPerturbation{Op: "omit_edge", From: "pkg/b", To: "pkg/a"}},
			{ID: "step_3", Kind: "narrow", Narrow: &manifold.ProgramNarrowSpec{StageID: "step_2", Field: "freed_from_scc"}},
			{ID: "step_4", Kind: "expr", Expr: &manifold.ProgramExpr{Op: "four_reality", State: "observed_unproven"}},
		},
	}
	progReq := makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/program", map[string]any{
		"rev":     rev1,
		"program": dag,
	})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, progReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/codebase/v1/program expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var progResp manifold.ProgramResult
	if err := json.Unmarshal(rec.Body.Bytes(), &progResp); err != nil {
		t.Fatalf("decode program result: %v", err)
	}
	if progResp.StageCount != 4 || !progResp.HasCounterfactual || len(progResp.ProgramDigest) != 64 {
		t.Fatalf("unexpected program result: %+v", progResp)
	}

	saveReq := makeLoopbackJSONReq(http.MethodPost, "/api/programs/v1", map[string]any{
		"program_id": "cycle-cut-01",
		"title":      "Cycle Cut DAG",
		"rev":        rev1,
		"program":    dag,
	})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, saveReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/programs/v1 expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, "/api/programs/v1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/programs/v1 expected 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, "/api/programs/v1/cycle-cut-01", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/programs/v1/{id} expected 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/programs/v1/cycle-cut-01/replay", map[string]any{
		"mode": "pinned",
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("pinned replay expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var pinnedResp programPinnedReplayResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &pinnedResp); err != nil {
		t.Fatalf("decode pinned replay: %v", err)
	}
	if !pinnedResp.Reproduced || pinnedResp.DeliberateReevaluation {
		t.Fatalf("expected exact pinned reproduction, got %+v", pinnedResp)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/programs/v1/cycle-cut-01/replay", map[string]any{
		"mode":       "reevaluate_at_rev",
		"target_rev": "HEAD",
	}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("reevaluate_at_rev with HEAD expected 400, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/programs/v1/cycle-cut-01/replay", map[string]any{
		"mode":       "reevaluate_at_rev",
		"target_rev": rev2,
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("reevaluate_at_rev expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var reevalResp manifold.ProgramReevaluationResult
	if err := json.Unmarshal(rec.Body.Bytes(), &reevalResp); err != nil {
		t.Fatalf("decode reeval replay: %v", err)
	}
	if !reevalResp.DeliberateReevaluation || !reevalResp.AnyStageDrifted || len(reevalResp.StageDiffs) != 4 {
		t.Fatalf("expected deliberate reevaluation drift at rev2, got %+v", reevalResp)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, "/api/codebase/v1/fusion", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/codebase/v1/fusion expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var fusResp manifold.CrossRepoFusionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &fusResp); err != nil {
		t.Fatalf("decode fusion: %v", err)
	}
	if fusResp.SchemaVersion != manifold.CrossRepoFusionSchemaVersion || fusResp.AtomicGlobalSnapshot || len(fusResp.Watermarks) != 1 {
		t.Fatalf("unexpected fusion response: %+v", fusResp)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodDelete, "/api/programs/v1/cycle-cut-01", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/programs/v1/{id} expected 200, got %d", rec.Code)
	}
}

func TestDesignSpaceAndSensitivity_HTTPContracts(t *testing.T) {
	repoDir, rev1, _ := initServerProgramTestGitRepo(t)
	discovered, err := sqliteadapter.FromPaths([]string{repoDir})
	if err != nil || len(discovered) == 0 {
		t.Fatalf("FromPaths failed: %v", err)
	}
	provider := &MultiSQLiteProvider{
		Repos:       discovered,
		DefaultRepo: discovered[0].ID,
	}
	progStore, err := programs.NewStore(filepath.Join(t.TempDir(), "programs"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	handler := NewHandler(Options{
		Provider:     provider,
		ProgramStore: progStore,
		Version:      "4.5.0-frontier",
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, "/api/codebase/v1/design-space", nil))
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "POST" {
		t.Fatalf("GET /api/codebase/v1/design-space expected 405 Allow: POST, got %d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/sensitivity", map[string]any{}))
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET" {
		t.Fatalf("POST /api/codebase/v1/sensitivity expected 405 Allow: GET, got %d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}

	nonLocalDS := makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space", map[string]any{"rev": rev1})
	nonLocalDS.Host = "evil.example:4410"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, nonLocalDS)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback POST /api/codebase/v1/design-space expected 403, got %d", rec.Code)
	}

	crossOriginDS := makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space", map[string]any{"rev": rev1})
	crossOriginDS.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, crossOriginDS)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin POST /api/codebase/v1/design-space expected 403, got %d", rec.Code)
	}

	nonLocalSens := makeLoopbackJSONReq(http.MethodGet, "/api/codebase/v1/sensitivity", nil)
	nonLocalSens.Host = "evil.example:4410"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, nonLocalSens)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback GET /api/codebase/v1/sensitivity expected 403, got %d", rec.Code)
	}

	noCT := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/design-space", bytes.NewBufferString(`{}`))
	noCT.RemoteAddr = "127.0.0.1:43210"
	noCT.Host = "127.0.0.1:4410"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, noCT)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("POST /api/codebase/v1/design-space without Content-Type expected 415, got %d", rec.Code)
	}

	oversized := bytes.NewBufferString(`{"rev":"` + strings.Repeat("a", 65*1024) + `"}`)
	bigReq := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/design-space", oversized)
	bigReq.RemoteAddr = "127.0.0.1:43210"
	bigReq.Host = "127.0.0.1:4410"
	bigReq.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, bigReq)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("POST /api/codebase/v1/design-space >64 KiB expected 413, got %d", rec.Code)
	}

	for _, badBody := range []map[string]any{
		{"rev": rev1, "selected_objectives": []string{}},
		{"rev": rev1, "selected_objectives": []string{"after_scc_nodes"}},
		{"rev": rev1, "selected_objectives": []string{"after_scc_nodes", "after_beta_1", "after_sdp_violations", "after_hhi_in", "after_max_cb_dir", "delta_reachability_pairs", "affected_modules_count"}},
		{"rev": rev1, "selected_objectives": []string{"after_scc_nodes", "unknown_metric"}},
		{"rev": rev1, "custom_candidates": []map[string]any{{"op": "add_synthetic_edge", "from": "pkg/a", "to": "pkg/c"}}},
		{"rev": rev1, "custom_candidates": []map[string]any{{"op": "omit_edge", "from": "pkg/a", "to": "pkg/c"}}},
	} {
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space", badBody))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid design-space payload %v, got %d: %s", badBody, rec.Code, rec.Body.String())
		}
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space", map[string]any{
		"rev":     rev1,
		"stratum": "code_graph",
		"custom_candidates": []map[string]any{
			{"op": "omit_edge", "from": "pkg/b", "to": "pkg/a"},
		},
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("valid POST /api/codebase/v1/design-space expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var dsResp manifold.DesignSpaceResult
	if err := json.Unmarshal(rec.Body.Bytes(), &dsResp); err != nil {
		t.Fatalf("decode design space response: %v", err)
	}
	if dsResp.SchemaVersion != manifold.DesignSpaceSchemaVersion ||
		dsResp.EpistemicContract.EpistemicClass != manifold.DesignSpaceEpistemicClass ||
		dsResp.EpistemicContract.ParetoGuardrail != manifold.DesignSpaceParetoGuardrail ||
		dsResp.EpistemicContract.MutatesRepository ||
		dsResp.EpistemicContract.ImpliesRuntimeCausality ||
		dsResp.EpistemicContract.ImpliesFailureProbability ||
		dsResp.EpistemicContract.ImpliesGovernanceApproval ||
		dsResp.CandidateCount == 0 ||
		len(dsResp.ParetoFrontierIDs) == 0 ||
		dsResp.AmnionBrief.SuggestedGovernedIntentTemplate.ExecutesHypotheticals ||
		dsResp.AmnionBrief.SuggestedGovernedIntentTemplate.ImpliesGovernanceApproval {
		t.Fatalf("unexpected design space response: %+v", dsResp)
	}

	for _, badQuery := range []string{
		"/api/codebase/v1/sensitivity?stratum=invalid",
		"/api/codebase/v1/sensitivity?max_edges=65",
		"/api/codebase/v1/sensitivity?max_modules=33",
	} {
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, badQuery, nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for %s, got %d: %s", badQuery, rec.Code, rec.Body.String())
		}
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, "/api/codebase/v1/sensitivity?rev="+rev1+"&stratum=code_graph", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("valid GET /api/codebase/v1/sensitivity expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var sensResp manifold.SensitivitySpectrumResult
	if err := json.Unmarshal(rec.Body.Bytes(), &sensResp); err != nil {
		t.Fatalf("decode sensitivity response: %v", err)
	}
	if sensResp.SchemaVersion != manifold.SensitivitySpectrumSchemaVersion ||
		sensResp.EpistemicClass != manifold.DesignSpaceEpistemicClass ||
		sensResp.MutatesRepository ||
		sensResp.ImpliesFailureProbability ||
		sensResp.EvaluatedEdgesCount == 0 ||
		sensResp.EvaluatedModulesCount == 0 ||
		sensResp.SensitivityMagnitudeDisclosure == "" {
		t.Fatalf("unexpected sensitivity response: %+v", sensResp)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, "/morphogenesis/design_space.js", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /morphogenesis/design_space.js expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("GET /morphogenesis/design_space.js expected javascript Content-Type, got %q", rec.Header().Get("Content-Type"))
	}

	fixtureHandler := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "4.5.0-frontier",
	})
	rec = httptest.NewRecorder()
	fixtureHandler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space", map[string]any{}))
	if rec.Code != http.StatusOK {
		t.Fatalf("fixture POST /api/codebase/v1/design-space expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	fixtureHandler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, "/api/codebase/v1/sensitivity", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("fixture GET /api/codebase/v1/sensitivity expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestTemporalDriftAndDesignSpaceEvalDAG_HTTPContracts(t *testing.T) {
	repoDir, rev1, rev2 := initServerProgramTestGitRepo(t)
	discovered, err := sqliteadapter.FromPaths([]string{repoDir})
	if err != nil || len(discovered) == 0 {
		t.Fatalf("FromPaths failed: %v", err)
	}
	provider := &MultiSQLiteProvider{
		Repos:       discovered,
		DefaultRepo: discovered[0].ID,
	}
	progStore, err := programs.NewStore(filepath.Join(t.TempDir(), "programs"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	handler := NewHandler(Options{
		Provider:     provider,
		ProgramStore: progStore,
		Version:      "4.5.0-frontier",
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodGet, "/api/codebase/v1/design-space/temporal-drift", nil))
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "POST" {
		t.Fatalf("GET temporal-drift expected 405 Allow: POST, got %d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}

	nonLocal := makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space/temporal-drift", map[string]any{})
	nonLocal.Host = "evil.example:4410"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, nonLocal)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback temporal-drift expected 403, got %d", rec.Code)
	}

	noCT := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/design-space/temporal-drift", bytes.NewBufferString(`{}`))
	noCT.RemoteAddr = "127.0.0.1:43210"
	noCT.Host = "127.0.0.1:4410"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, noCT)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("missing Content-Type temporal-drift expected 415, got %d", rec.Code)
	}

	oversized := bytes.NewBufferString(`{"from_rev":"` + strings.Repeat("a", 65*1024) + `"}`)
	bigReq := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/design-space/temporal-drift", oversized)
	bigReq.RemoteAddr = "127.0.0.1:43210"
	bigReq.Host = "127.0.0.1:4410"
	bigReq.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, bigReq)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized >64 KiB temporal-drift expected 413, got %d", rec.Code)
	}

	for _, badBody := range []map[string]any{
		{"from_rev": "--exec=evil", "to_rev": rev2},
		{"from_rev": rev1, "to_rev": "HEAD;id"},
		{"from_rev": "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef", "to_rev": rev2},
		{"from_rev": rev1, "to_rev": "cafebabecafebabecafebabecafebabecafebabe"},
		{"from_rev": rev1, "to_rev": rev2, "objectives": []string{"after_scc_nodes"}},
		{"from_rev": rev1, "to_rev": rev2, "max_candidates": 25},
		{"from_rev": rev1, "to_rev": rev2, "stratum": "bogus"},
	} {
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space/temporal-drift", badBody))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for bad temporal-drift payload %v, got %d: %s", badBody, rec.Code, rec.Body.String())
		}
	}

	validBody := map[string]any{
		"from_rev":       rev1,
		"to_rev":         rev2,
		"stratum":        "code_graph",
		"max_candidates": 16,
	}
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space/temporal-drift", validBody))
	if rec1.Code != http.StatusOK {
		t.Fatalf("valid temporal-drift expected 200, got %d: %s", rec1.Code, rec1.Body.String())
	}
	var td1 manifold.TemporalDesignSpaceReport
	if err := json.Unmarshal(rec1.Body.Bytes(), &td1); err != nil {
		t.Fatalf("decode temporal-drift response: %v", err)
	}
	if td1.SchemaVersion != manifold.TemporalDesignSpaceSchemaVersion ||
		td1.Kind != "hypothetical_structural_perturbation_copy" ||
		td1.MutatesRepository ||
		td1.ProvesRuntimeBehavior ||
		td1.FromRev.SHA != rev1 ||
		td1.ToRev.SHA != rev2 ||
		td1.ParetoMetricRelativityDisclosure == "" ||
		len(td1.Alternatives) == 0 {
		t.Fatalf("unexpected temporal-drift response: %+v", td1)
	}

	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space/temporal-drift", validBody))
	if rec2.Code != http.StatusOK {
		t.Fatalf("second temporal-drift expected 200, got %d", rec2.Code)
	}
	var td2 manifold.TemporalDesignSpaceReport
	if err := json.Unmarshal(rec2.Body.Bytes(), &td2); err != nil {
		t.Fatalf("decode second temporal-drift response: %v", err)
	}
	if len(td1.Alternatives) != len(td2.Alternatives) ||
		len(td1.PersistedParetoOptimal) != len(td2.PersistedParetoOptimal) ||
		len(td1.EnteredParetoFrontier) != len(td2.EnteredParetoFrontier) ||
		len(td1.ExitedParetoFrontier) != len(td2.ExitedParetoFrontier) {
		t.Fatalf("temporal-drift responses were not deterministic across calls")
	}

	dsDAG := manifold.ReasoningProgram{
		Title:   "SCC Core Design Space Eval",
		Stratum: "code_graph",
		Stages: []manifold.ProgramStage{
			{ID: "step_1", Label: "SCC Core", Kind: "surgical", Surgical: &manifold.ProgramSurgicalSpec{Mode: "scc_core"}},
			{
				ID:    "step_2",
				Label: "Scoped Pareto Evaluation",
				Kind:  "design_space_eval",
				DesignSpaceEval: &manifold.ProgramDesignSpaceEvalSpec{
					StageID:       "step_1",
					Objectives:    []string{"after_scc_nodes", "after_sdp_violations", "affected_modules_count"},
					MaxCandidates: 12,
				},
			},
		},
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/programs/evaluate", map[string]any{
		"rev":     rev1,
		"program": dsDAG,
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/codebase/v1/programs/evaluate expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var evalResp manifold.ProgramResult
	if err := json.Unmarshal(rec.Body.Bytes(), &evalResp); err != nil {
		t.Fatalf("decode programs/evaluate response: %v", err)
	}
	if evalResp.StageCount != 2 || !evalResp.HasCounterfactual {
		t.Fatalf("unexpected programs/evaluate metadata: %+v", evalResp)
	}
	st2 := evalResp.Stages[1]
	if st2.ValueType.Kind != manifold.ProgramStageTypeDesignSpace || !st2.HypotheticalDerived || st2.DesignSpace == nil || st2.ResultCount == 0 {
		t.Fatalf("expected design_space_result with hypothetical_derived=true, got %+v", st2)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/programs/v1", map[string]any{
		"program_id": "ds-eval-dag-01",
		"title":      "SCC Core Design Space Eval",
		"rev":        rev1,
		"program":    dsDAG,
	}))
	if rec.Code != http.StatusCreated {
		t.Fatalf("save design_space_eval DAG expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/programs/v1/ds-eval-dag-01/replay", map[string]any{
		"mode": "pinned",
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("pinned replay of design_space_eval DAG expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var pinnedRep programPinnedReplayResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &pinnedRep); err != nil || !pinnedRep.Reproduced {
		t.Fatalf("expected exact pinned reproduction of design_space_eval DAG, got err=%v resp=%+v", err, pinnedRep)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/programs/v1/ds-eval-dag-01/replay", map[string]any{
		"mode":       "reevaluate_at_rev",
		"target_rev": rev2,
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("reevaluate_at_rev of design_space_eval DAG expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	fixtureHandler := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "4.5.0-frontier",
	})
	rec = httptest.NewRecorder()
	fixtureHandler.ServeHTTP(rec, makeLoopbackJSONReq(http.MethodPost, "/api/codebase/v1/design-space/temporal-drift", map[string]any{}))
	if rec.Code != http.StatusOK {
		t.Fatalf("fixture POST temporal-drift expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}
