package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestCodebaseV1EndpointsFixtureAndValidation(t *testing.T) {
	h := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "4.3.0-test",
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/codebase/v1/history", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("history expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var hist manifold.CodebaseHistoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &hist); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if hist.SchemaVersion != manifold.CodebaseHistorySchemaVersion || hist.TotalGovernedCommits != 2 {
		t.Fatalf("unexpected history payload: %+v", hist)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/mesh?rev=HEAD&compare=genesis", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("mesh expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var mesh manifold.CodebaseMeshResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &mesh); err != nil {
		t.Fatalf("decode mesh: %v", err)
	}
	if mesh.SchemaVersion != manifold.CodebaseMeshSchemaVersion || mesh.CompareRevision == nil {
		t.Fatalf("unexpected mesh payload: %+v", mesh)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/component-history?component=src/core", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("component-history expected 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/overlay?rev=HEAD", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("overlay expected 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/component-detail?rev=HEAD&component=src/core", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("component-detail expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var detail manifold.CodebaseComponentDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode component-detail: %v", err)
	}
	if detail.SchemaVersion != manifold.CodebaseComponentDetailSchemaVersion || len(detail.Files) != 2 || detail.TotalSymbols != 3 || len(detail.SymbolEdges) != 2 {
		t.Fatalf("unexpected component-detail payload: %+v", detail)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/component-detail?rev=HEAD", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing component expected 400, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/trajectory?component=src/core&neighborhood=1", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("trajectory expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var traj manifold.ComponentTrajectoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &traj); err != nil {
		t.Fatalf("decode trajectory: %v", err)
	}
	if traj.SchemaVersion != manifold.ComponentTrajectorySchemaVersion || len(traj.Slices) != 2 || traj.ComponentID != "src/core" {
		t.Fatalf("unexpected trajectory payload: %+v", traj)
	}
	if len(traj.Slices[1].ObservedDependents) == 0 || len(traj.Slices[1].PotentialDependents) == 0 {
		t.Fatalf("expected separated observed and potential dependents in fixture trajectory: %+v", traj.Slices[1])
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/trajectory?neighborhood=1", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("trajectory missing component expected 400, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/trajectory?component=src/core&neighborhood=9", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("trajectory invalid neighborhood expected 400, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/codebase/v1/trajectory?component=src/core", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("trajectory POST expected 405, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/mesh?rev=../../etc/passwd", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid rev expected 400, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/codebase/v1/mesh", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST expected 405, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/v1/ecosystem", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ecosystem expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var eco manifold.CodebaseEcosystemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &eco); err != nil {
		t.Fatalf("decode ecosystem: %v", err)
	}
	if eco.SchemaVersion != manifold.CodebaseEcosystemSchemaVersion || len(eco.Repositories) != 1 || len(eco.CrossRepoEdges) != 0 {
		t.Fatalf("unexpected fixture ecosystem payload: %+v", eco)
	}
	if len(eco.Repositories[0].RegionSilhouettes) == 0 {
		t.Fatalf("expected non-empty region_silhouettes in fixture ecosystem")
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/codebase/v1/ecosystem", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("ecosystem POST expected 405, got %d", rec.Code)
	}
}

type stubEcosystemMultiProvider struct {
	roots []manifold.AssemblyRepoTarget
}

func (s *stubEcosystemMultiProvider) Mode() string                         { return "local_sqlite" }
func (s *stubEcosystemMultiProvider) Watermark(ctx context.Context) string { return "stub-wm" }
func (s *stubEcosystemMultiProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return snapshot.FixtureSnapshot(), nil
}
func (s *stubEcosystemMultiProvider) ResolveRepoRoot(repoID string) (string, bool) {
	for _, r := range s.roots {
		if r.ID == repoID || (repoID == "" && len(s.roots) > 0) {
			return r.RepoRoot, true
		}
	}
	return "", false
}
func (s *stubEcosystemMultiProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	return s.roots
}
func (s *stubEcosystemMultiProvider) ListRepositories(ctx context.Context) ([]snapshot.RepositorySummary, error) {
	out := make([]snapshot.RepositorySummary, 0, len(s.roots))
	for _, r := range s.roots {
		out = append(out, snapshot.RepositorySummary{
			ID:      r.ID,
			Name:    r.ID,
			Label:   r.ID,
			Posture: "quiet_verified",
		})
	}
	return out, nil
}
func (s *stubEcosystemMultiProvider) ReadRepositorySnapshot(ctx context.Context, repoID string) (snapshot.Snapshot, bool, error) {
	return snapshot.FixtureSnapshot(), true, nil
}
func (s *stubEcosystemMultiProvider) RepositoryWatermark(ctx context.Context, repoID string) (string, bool) {
	return "stub-wm", true
}

func initTempGitRepo(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	run("init", "-b", "main")
	for rel, body := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
	run("add", ".")
	run("commit", "-m", "Initialize test repository")
}

func TestCodebaseV1EcosystemMultiRepoSilhouettesAndManifestTruth(t *testing.T) {
	base := t.TempDir()
	alphaDir := filepath.Join(base, "alpha")
	betaDir := filepath.Join(base, "beta")
	gammaDir := filepath.Join(base, "gamma")
	if err := os.MkdirAll(alphaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(betaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(gammaDir, 0o755); err != nil {
		t.Fatal(err)
	}

	initTempGitRepo(t, alphaDir, map[string]string{
		".decapod/config.toml": "project = \"alpha\"\n",
		"go.mod":               "module github.com/DecapodLabs/alpha\n\ngo 1.24\n",
		"internal/core/lib.go": "package core\n\nfunc Compute() int { return 42 }\n",
		"internal/api/srv.go":  "package api\n\nimport \"github.com/DecapodLabs/alpha/internal/core\"\n\nfunc Serve() int { return core.Compute() }\n",
	})
	initTempGitRepo(t, betaDir, map[string]string{
		".decapod/config.toml": "project = \"beta\"\n",
		"go.mod":               "module github.com/DecapodLabs/beta\n\ngo 1.24\n\nrequire (\n\tgithub.com/DecapodLabs/alpha v0.1.0\n)\n",
		"cmd/app/main.go":      "package main\n\nfunc main() {}\n",
	})
	initTempGitRepo(t, gammaDir, map[string]string{
		".decapod/config.toml": "project = \"gamma\"\n",
		"Cargo.toml":           "[package]\nname = \"gamma\"\nversion = \"0.1.0\"\n",
		"src/lib.rs":           "pub fn hello() -> usize { 1 }\n",
	})

	prov := &stubEcosystemMultiProvider{
		roots: []manifold.AssemblyRepoTarget{
			{ID: "alpha", RepoRoot: alphaDir},
			{ID: "beta", RepoRoot: betaDir},
			{ID: "gamma", RepoRoot: gammaDir},
		},
	}
	h := NewHandler(Options{Provider: prov, Version: "4.4.0-test"})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/codebase/v1/ecosystem", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ecosystem multi-repo expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var eco manifold.CodebaseEcosystemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &eco); err != nil {
		t.Fatalf("decode ecosystem: %v", err)
	}
	if len(eco.Repositories) != 3 {
		t.Fatalf("expected 3 repos, got %d", len(eco.Repositories))
	}
	for _, r := range eco.Repositories {
		if len(r.RegionSilhouettes) == 0 || r.HeadSHA == "" || r.ModuleCount == 0 {
			t.Fatalf("repo %s missing structural summary: %+v", r.RepoID, r)
		}
	}
	if len(eco.CrossRepoEdges) != 1 {
		t.Fatalf("expected exactly 1 verified manifest edge (beta->alpha), got %d: %+v", len(eco.CrossRepoEdges), eco.CrossRepoEdges)
	}
	ce := eco.CrossRepoEdges[0]
	if ce.FromRepoID != "beta" || ce.ToRepoID != "alpha" || ce.Basis != "verified_go_mod_require" || ce.ManifestPath != "go.mod" {
		t.Fatalf("unexpected cross-repo edge: %+v", ce)
	}

	if err := os.MkdirAll(filepath.Join(alphaDir, ".decapod", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(alphaDir, ".decapod", "data", "todo.json"), []byte(`{"todos":[{"id":"t1"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/codebase/v1/ecosystem", nil)
	req2.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec2, req2)
	var eco2 manifold.CodebaseEcosystemResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &eco2); err != nil {
		t.Fatalf("decode second ecosystem: %v", err)
	}
	if eco2.Repositories[0].ModuleCount != eco.Repositories[0].ModuleCount || len(eco2.Repositories[0].RegionSilhouettes) != len(eco.Repositories[0].RegionSilhouettes) {
		t.Fatalf("expected zero-task invariance across cached ecosystem reads")
	}
}

func TestGovernanceTrajectoryEndpoint_ContractAndValidation(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}, Version: "4.4.0-test"})

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/governance/v1/trajectory?subject=fixture/demo::task::todo_1", nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /api/governance/v1/trajectory expected 405, got %d", method, rec.Code)
		}
	}

	for _, path := range []string{
		"/api/governance/v1/trajectory",
		"/api/governance/v1/trajectory?subject=",
		"/api/governance/v1/trajectory?subject=bad..traversal",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("GET %s expected 400, got %d: %s", path, rec.Code, rec.Body.String())
		}
	}

	rec404 := httptest.NewRecorder()
	req404 := httptest.NewRequest(http.MethodGet, "/api/governance/v1/trajectory?subject=fixture/demo::task::does_not_exist", nil)
	req404.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec404, req404)
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown subject, got %d: %s", rec404.Code, rec404.Body.String())
	}

	recScene := httptest.NewRecorder()
	reqScene := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
	reqScene.Host = "127.0.0.1:3000"
	h.ServeHTTP(recScene, reqScene)
	if recScene.Code != http.StatusOK {
		t.Fatalf("GET /api/scene/v1 expected 200, got %d", recScene.Code)
	}
	var sc struct {
		Entities []struct {
			CanonicalID string `json:"canonical_id"`
			Key         struct {
				Kind string `json:"kind"`
			} `json:"key"`
		} `json:"entities"`
	}
	if err := json.Unmarshal(recScene.Body.Bytes(), &sc); err != nil {
		t.Fatalf("decode fixture scene: %v", err)
	}
	targetCID := ""
	for _, e := range sc.Entities {
		if e.Key.Kind == "task" {
			targetCID = e.CanonicalID
			break
		}
	}
	if targetCID == "" {
		t.Fatalf("expected at least one task in fixture scene")
	}

	recOK := httptest.NewRecorder()
	reqOK := httptest.NewRequest(http.MethodGet, "/api/governance/v1/trajectory?subject="+targetCID, nil)
	reqOK.Host = "127.0.0.1:3000"
	h.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid fixture task %s, got %d: %s", targetCID, recOK.Code, recOK.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(recOK.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode governance trajectory: %v", err)
	}
	if payload["schema_version"] != "darkmatter.governance_trajectory.v1" {
		t.Fatalf("unexpected schema_version: %v", payload["schema_version"])
	}
	if payload["read_only"] != true {
		t.Fatalf("expected read_only=true")
	}
	if payload["subject_canonical_id"] != targetCID {
		t.Fatalf("expected subject_canonical_id=%s, got %v", targetCID, payload["subject_canonical_id"])
	}
}

func TestCodebaseMetricsAndSpatialQueryContract(t *testing.T) {
	h := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "4.4.0-test",
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/codebase/v1/metrics?rev=HEAD&compare=genesis", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var m manifold.QuantitativeMetricsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode metrics: %v", err)
	}
	if m.SchemaVersion != manifold.QuantitativeMetricsSchemaVersion || !m.ReadOnly {
		t.Fatalf("unexpected metrics header: %+v", m)
	}
	if len(m.MetricRegistry) < 10 {
		t.Fatalf("expected full versioned metric registry, got %d entries", len(m.MetricRegistry))
	}
	if m.CodeGraph.Stratum != "code_graph" || m.FullGraph.Stratum != "full_graph" {
		t.Fatalf("expected dual strata code_graph and full_graph, got %s and %s", m.CodeGraph.Stratum, m.FullGraph.Stratum)
	}
	if m.StructuralDiff == nil || m.StructuralDiff.DeltaV != 1 {
		t.Fatalf("expected structural_diff delta_v=1 on fixture genesis->HEAD, got %+v", m.StructuralDiff)
	}
	if m.FourReality.VerifiedCurrent.Count < 1 || m.FourReality.ProvenStale.Count < 1 {
		t.Fatalf("expected populated 4-reality tensor in fixture metrics, got %+v", m.FourReality)
	}

	rec400 := httptest.NewRecorder()
	req400 := httptest.NewRequest(http.MethodGet, "/api/codebase/v1/metrics?rev=../../etc/passwd", nil)
	req400.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec400, req400)
	if rec400.Code != http.StatusBadRequest {
		t.Fatalf("metrics invalid rev expected 400, got %d", rec400.Code)
	}
	rec405 := httptest.NewRecorder()
	req405 := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/metrics", nil)
	req405.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec405, req405)
	if rec405.Code != http.StatusMethodNotAllowed {
		t.Fatalf("metrics POST expected 405, got %d", rec405.Code)
	}

	questions := []struct {
		query string
		id    string
	}{
		{"Q1", "Q1"}, {"emergence", "Q1"},
		{"Q2", "Q2"}, {"dependents", "Q2"},
		{"Q3", "Q3"}, {"governing_work", "Q3"},
		{"Q4", "Q4"}, {"unresolved_obligations", "Q4"},
		{"Q5", "Q5"}, {"material_changes", "Q5"},
		{"Q6", "Q6"}, {"proof_support", "Q6"},
		{"Q7", "Q7"}, {"knowledge_boundary", "Q7"},
		{"Q8", "Q8"}, {"acceptance_requirements", "Q8"},
	}
	for _, tc := range questions {
		u := "/api/amnion/v1/spatial-query?q=" + tc.query + "&component=src/core&rev=HEAD&compare=genesis&stratum=code_graph"
		qRec := httptest.NewRecorder()
		qReq := httptest.NewRequest(http.MethodGet, u, nil)
		qReq.Host = "127.0.0.1:3000"
		h.ServeHTTP(qRec, qReq)
		if qRec.Code != http.StatusOK {
			t.Fatalf("spatial-query q=%s expected 200, got %d: %s", tc.query, qRec.Code, qRec.Body.String())
		}
		rawBody := qRec.Body.String()
		for _, forbidden := range []string{"decapod todo ", "decapod validate", "decapod govern "} {
			if containsSubstr(rawBody, forbidden) {
				t.Fatalf("spatial-query q=%s leaked forbidden CLI command %q", tc.query, forbidden)
			}
		}
		var ans SpatialQueryAnswerResponse
		if err := json.Unmarshal(qRec.Body.Bytes(), &ans); err != nil {
			t.Fatalf("decode spatial-query q=%s: %v", tc.query, err)
		}
		if ans.SchemaVersion != SpatialQueryAnswerSchemaVersion || !ans.ReadOnly {
			t.Fatalf("unexpected spatial-query envelope for q=%s: %+v", tc.query, ans)
		}
		if ans.QuestionID != tc.id {
			t.Fatalf("spatial-query q=%s expected id=%s, got %s", tc.query, tc.id, ans.QuestionID)
		}
		if ans.InterpretationBoundary != SpatialInterpretationBoundary {
			t.Fatalf("unexpected interpretation boundary: %s", ans.InterpretationBoundary)
		}
		if len(ans.MeasuredFacts) == 0 || len(ans.CoverageAndUnknowns) == 0 {
			t.Fatalf("expected non-empty measured_facts and coverage_and_unknowns for q=%s", tc.query)
		}
		if ans.ReproducibleQueryURI == "" {
			t.Fatalf("expected non-empty reproducible_query_uri for q=%s", tc.query)
		}
	}

	for _, bad := range []string{
		"/api/amnion/v1/spatial-query",
		"/api/amnion/v1/spatial-query?q=Q99",
		"/api/amnion/v1/spatial-query?q=Q1&stratum=invalid",
		"/api/amnion/v1/spatial-query?q=Q1&rev=../../bad",
	} {
		bRec := httptest.NewRecorder()
		bReq := httptest.NewRequest(http.MethodGet, bad, nil)
		bReq.Host = "127.0.0.1:3000"
		h.ServeHTTP(bRec, bReq)
		if bRec.Code != http.StatusBadRequest {
			t.Fatalf("GET %s expected 400, got %d", bad, bRec.Code)
		}
	}
	pRec := httptest.NewRecorder()
	pReq := httptest.NewRequest(http.MethodPost, "/api/amnion/v1/spatial-query?q=Q1", nil)
	pReq.Host = "127.0.0.1:3000"
	h.ServeHTTP(pRec, pReq)
	if pRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/amnion/v1/spatial-query expected 405, got %d", pRec.Code)
	}

	hWithAmnion := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "4.4.0-test",
		AmnionHandler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "should not intercept spatial-query", http.StatusTeapot)
		}),
	})
	amRec := httptest.NewRecorder()
	amReq := httptest.NewRequest(http.MethodGet, "/api/amnion/v1/spatial-query?q=Q2&component=src/core", nil)
	amReq.Host = "127.0.0.1:3000"
	hWithAmnion.ServeHTTP(amRec, amReq)
	if amRec.Code != http.StatusOK {
		t.Fatalf("spatial-query with mounted AmnionHandler expected 200, got %d: %s", amRec.Code, amRec.Body.String())
	}
}

func TestCodebaseReasonEndpointContract(t *testing.T) {
	h := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "4.4.0-test",
	})

	for _, verb := range []string{http.MethodGet, http.MethodDelete, http.MethodPut} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(verb, "/api/codebase/v1/reason", nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /api/codebase/v1/reason expected 405, got %d", verb, rec.Code)
		}
		if rec.Header().Get("Allow") != "POST" {
			t.Fatalf("%s /api/codebase/v1/reason expected Allow: POST, got %q", verb, rec.Header().Get("Allow"))
		}
	}

	badBodies := []string{
		`{not json`,
		`{"expr":{"op":"exec_shell"}}`,
		`{"expr":{"op":"neighborhood","seed_ids":["src/core"],"hops":5}}`,
		`{"stratum":"invalid","expr":{"op":"entity","ids":["src/core"]}}`,
		`{"expr":{"op":"decompose","axis":"layer","children":[{"op":"decompose","axis":"layer","children":[{"op":"decompose","axis":"layer","children":[{"op":"decompose","axis":"layer","children":[{"op":"decompose","axis":"layer","children":[{"op":"decompose","axis":"layer","children":[{"op":"decompose","axis":"layer","children":[{"op":"decompose","axis":"layer","children":[{"op":"entity","ids":["src/core"]}]}]}]}]}]}]}]}]}}`,
	}
	for i, body := range badBodies {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/reason", strings.NewReader(body))
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("badBodies[%d] expected 400, got %d: %s", i, rec.Code, rec.Body.String())
		}
	}

	payload := map[string]any{
		"rev":     "HEAD",
		"stratum": "code_graph",
		"expr": map[string]any{
			"op": "intersect",
			"children": []any{
				map[string]any{"op": "neighborhood", "seed_ids": []string{"src/core"}, "direction": "downstream", "hops": 2},
				map[string]any{"op": "four_reality", "state": "observed_unproven"},
			},
		},
	}
	rawReq, _ := json.Marshal(payload)

	var first manifold.ReasoningResult
	for attempt := 0; attempt < 2; attempt++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/reason", bytes.NewReader(rawReq))
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/codebase/v1/reason attempt %d expected 200, got %d: %s", attempt, rec.Code, rec.Body.String())
		}
		rawBody := rec.Body.String()
		for _, forbidden := range []string{"decapod todo ", "decapod validate", "decapod govern "} {
			if containsSubstr(rawBody, forbidden) {
				t.Fatalf("reason response leaked forbidden CLI command %q", forbidden)
			}
		}
		var res manifold.ReasoningResult
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("decode reasoning response: %v", err)
		}
		if res.SchemaVersion != manifold.ReasoningResultSchemaVersion || !res.ReadOnly {
			t.Fatalf("unexpected reasoning envelope: %+v", res)
		}
		if len(res.ExprDigest) != 64 {
			t.Fatalf("expected 64-char sha256 expr_digest, got %q", res.ExprDigest)
		}
		if res.AmnionInterpretation.PlainEnglishQuestion == "" || len(res.AmnionInterpretation.MeasuredFacts) == 0 {
			t.Fatalf("expected populated amnion_interpretation, got %+v", res.AmnionInterpretation)
		}
		if attempt == 0 {
			first = res
		} else if res.ExprDigest != first.ExprDigest {
			t.Fatalf("expr_digest mismatch across identical POST calls: %s vs %s", first.ExprDigest, res.ExprDigest)
		}
	}

	for _, opExpr := range []map[string]any{
		{
			"op": "compare",
			"children": []any{
				map[string]any{"op": "entity", "ids": []string{"src/core"}},
				map[string]any{"op": "entity", "ids": []string{"src/api"}},
			},
		},
		{
			"op":     "project",
			"target": "governance",
			"children": []any{
				map[string]any{"op": "entity", "ids": []string{"src/core", "src/api"}},
			},
		},
		{
			"op":   "decompose",
			"axis": "four_reality",
			"children": []any{
				map[string]any{"op": "metric_filter", "metric": "bytes", "cmp": ">=", "value": 0},
			},
		},
	} {
		b, _ := json.Marshal(map[string]any{"expr": opExpr})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/reason", bytes.NewReader(b))
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/codebase/v1/reason op=%v expected 200, got %d: %s", opExpr["op"], rec.Code, rec.Body.String())
		}
	}

	validBody := `{"expr":{"op":"entity","ids":["src/core"]}}`
	for _, ct := range []string{"", "text/plain", "application/x-www-form-urlencoded", "multipart/form-data"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/reason", strings.NewReader(validBody))
		req.Host = "127.0.0.1:3000"
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("POST /api/codebase/v1/reason Content-Type=%q expected 415, got %d: %s", ct, rec.Code, rec.Body.String())
		}
	}
	conflictBody := `{"repo":"repo-body","expr":{"op":"entity","ids":["src/core"]}}`
	recConflict := httptest.NewRecorder()
	reqConflict := httptest.NewRequest(http.MethodPost, "/api/codebase/v1/reason?repo=repo-query", strings.NewReader(conflictBody))
	reqConflict.Host = "127.0.0.1:3000"
	reqConflict.Header.Set("Content-Type", "application/json; charset=utf-8")
	h.ServeHTTP(recConflict, reqConflict)
	if recConflict.Code != http.StatusBadRequest {
		t.Fatalf("conflicting ?repo and body.repo expected 400, got %d: %s", recConflict.Code, recConflict.Body.String())
	}
}

func TestCloudConnectSecurityAndNoCLILeakage(t *testing.T) {

	binDir := t.TempDir()
	fakeBin := filepath.Join(binDir, "decapod")
	script := `#!/bin/sh
if [ "$1" = "cloud" ] && [ "$2" = "status" ]; then
  echo '{"device_key_present":true,"session_present":false}'
  exit 0
fi
if [ "$1" = "cloud" ] && [ "$2" = "login" ]; then
  echo 'Open https://decapodlabs.ai/cloud/authorize?nonce=test'
  exit 0
fi
if [ "$1" = "cloud" ] && [ "$2" = "members" ]; then
  echo 'fatal: /Users/secret/private/keychain.db failed' >&2
  exit 1
fi
if [ "$1" = "todo" ] && [ "$2" = "list" ]; then
  echo 'auth error /Users/secret/token' >&2
  exit 1
fi
exit 1
`
	if err := os.WriteFile(fakeBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	repoDir := t.TempDir()
	stub := &stubEcosystemMultiProvider{roots: []manifold.AssemblyRepoTarget{{ID: "alpha", RepoRoot: repoDir}}}
	cc := &CloudConnector{
		ResolveDecapodBin: func() (string, error) { return fakeBin, nil },
		RepoResolver:      stub,
	}
	h := NewHandler(Options{
		Provider:       stub,
		CloudConnector: cc,
	})

	for _, tc := range []struct {
		method string
		path   string
		ct     string
	}{
		{http.MethodGet, "/api/v1/cloud/status?repo=alpha", ""},
		{http.MethodPost, "/api/v1/cloud/login?repo=alpha", "application/json"},
		{http.MethodGet, "/api/v1/cloud/snapshot?repo=alpha", ""},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Host = "127.0.0.1:4190"
		req.Header.Set("Origin", "http://127.0.0.1:4190")
		if tc.ct != "" {
			req.Header.Set("Content-Type", tc.ct)
		}
		h.ServeHTTP(rec, req)
		body := rec.Body.String()
		if strings.Contains(body, "login_command") || strings.Contains(body, "decapod cloud login") {
			t.Fatalf("%s %s leaked CLI login command: %s", tc.method, tc.path, body)
		}
		if tc.path == "/api/v1/cloud/snapshot?repo=alpha" && !strings.Contains(body, "Sign in to Darkmatter Pro or verify repository enrollment.") {
			t.Fatalf("snapshot error expected UI-grounded sign-in message, got: %s", body)
		}
	}

	for _, badOrigin := range []string{"http://127.0.0.1:4190.evil.com", "http://localhost:9999"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/login?repo=alpha", nil)
		req.Host = "127.0.0.1:4190"
		req.Header.Set("Origin", badOrigin)
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("spoofed origin %q expected 403, got %d: %s", badOrigin, rec.Code, rec.Body.String())
		}
	}

	for _, p := range []string{"/api/v1/cloud/login?repo=alpha", "/api/v1/cloud/billing?repo=alpha", "/api/v1/cloud/members?repo=alpha"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, p, strings.NewReader("a=1"))
		req.Host = "127.0.0.1:4190"
		req.Header.Set("Origin", "http://127.0.0.1:4190")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("POST %s with form Content-Type expected 415, got %d: %s", p, rec.Code, rec.Body.String())
		}
	}

	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/members?repo=alpha", strings.NewReader(`{"project_id":"p1","slot":"s1"}`))
		req.Host = "127.0.0.1:4190"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("members without Content-Type expected 415, got %d", rec.Code)
		}
	}
	{
		big := `{"project_id":"` + strings.Repeat("a", 65*1024) + `"}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/members?repo=alpha", strings.NewReader(big))
		req.Host = "127.0.0.1:4190"
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("oversized members payload expected 400, got %d", rec.Code)
		}
	}
	for _, tc := range []struct {
		url  string
		body string
	}{
		{"/api/v1/cloud/members?repo=../../etc", `{"project_id":"p1","slot":"s1"}`},
		{"/api/v1/cloud/members?repo=alpha", `{"project_id":"--evil","slot":"s1"}`},
		{"/api/v1/cloud/members?repo=alpha", `{"project_id":"p1","slot":"-bad"}`},
		{"/api/v1/cloud/members?repo=alpha", `{"project_id":"p1;rm","slot":"s1"}`},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, tc.url, strings.NewReader(tc.body))
		req.Host = "127.0.0.1:4190"
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST %s body=%s expected 400, got %d: %s", tc.url, tc.body, rec.Code, rec.Body.String())
		}
	}
	{
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/cloud/members?repo=alpha", strings.NewReader(`{"project_id":"proj_1","slot":"slot:1"}`))
		req.Host = "127.0.0.1:4190"
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("valid members assign fallback expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "/Users/secret") || strings.Contains(rec.Body.String(), "keychain.db") {
			t.Fatalf("members assign leaked raw stderr path: %s", rec.Body.String())
		}
	}
}

func containsSubstr(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
