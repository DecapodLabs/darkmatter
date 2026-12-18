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

	"github.com/DecapodLabs/darkmatter/internal/investigations"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

func runGitTestCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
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
	return strings.TrimSpace(string(out))
}

func writeRepoFilesAndCommit(t *testing.T, dir string, files map[string]string, message string) string {
	t.Helper()
	for rel, body := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", message)
	return runGitTestCmd(t, dir, "rev-parse", "HEAD")
}

func listRepoFilePaths(t *testing.T, repoDir string) []string {
	t.Helper()
	var paths []string
	err := filepath.Walk(repoDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, rErr := filepath.Rel(repoDir, path)
		if rErr != nil {
			return rErr
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(filepath.Separator)) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo %s: %v", repoDir, err)
	}
	return paths
}

func TestInvestigationsV1FullLifecycleHistoricalReopenAndZeroRepoWrites(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "alpha")
	stateDir := filepath.Join(base, "dm-state", "investigations")

	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", repoDir, err)
	}
	initTempGitRepo(t, repoDir, map[string]string{
		"go.mod": "module example.com/alpha\n\ngo 1.24\n",
		"pkg/core/core.go": `package core

func Kernel() string { return "v1" }
`,
		"pkg/api/api.go": `package api

import "example.com/alpha/pkg/core"

func Serve() string { return core.Kernel() }
`,
	})
	rev1 := runGitTestCmd(t, repoDir, "rev-parse", "HEAD")
	if len(rev1) != 40 {
		t.Fatalf("expected 40-char rev1, got %q", rev1)
	}

	rev2 := writeRepoFilesAndCommit(t, repoDir, map[string]string{
		"pkg/adapter/adapter.go": `package adapter

import "example.com/alpha/pkg/core"

func Sync() string { return core.Kernel() }
`,
		"pkg/core/core.go": `package core

func Kernel() string { return "v2" }
`,
	}, "Add adapter component")
	if rev2 == rev1 {
		t.Fatalf("expected distinct rev2")
	}

	store, err := investigations.NewStore(stateDir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	provider := &stubEcosystemMultiProvider{
		roots: []manifold.AssemblyRepoTarget{
			{ID: "alpha", RepoRoot: repoDir},
		},
	}
	h := NewHandler(Options{
		Provider:           provider,
		InvestigationStore: store,
		Version:            "4.4.0-test",
	})

	savePayload := map[string]any{
		"title":             "Core dependents at rev1",
		"notes":             "Baseline check before adapter introduction",
		"repository":        "alpha",
		"rev":               rev1,
		"perspective":       "codebase",
		"stratum":           "code_graph",
		"scale_level":       "module",
		"active_dimensions": []string{"dependency_topology", "four_reality"},
		"active_lens":       "blast_radius",
		"camera_pose": map[string]any{
			"yaw": 0.5, "pitch": -0.25, "dist": 3.5, "tx": 0.0, "ty": 0.1, "tz": -0.2,
		},
		"expr": map[string]any{
			"op":        "neighborhood",
			"seed_ids":  []string{"pkg/core"},
			"direction": "downstream",
			"hops":      2,
		},
	}
	rawSave, _ := json.Marshal(savePayload)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/investigations/v1", bytes.NewReader(rawSave))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/investigations/v1 expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var savedResp investigationSaveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &savedResp); err != nil {
		t.Fatalf("decode save response: %v", err)
	}
	inv := savedResp.Investigation
	if inv.SchemaVersion != investigations.SchemaVersion {
		t.Fatalf("unexpected schema_version %q", inv.SchemaVersion)
	}
	if inv.Repository != "alpha" || inv.Rev != rev1 {
		t.Fatalf("expected pinned repo=alpha rev=%s, got repo=%q rev=%q", rev1, inv.Repository, inv.Rev)
	}
	if len(inv.TreeSHA) < 7 || len(inv.ExprDigest) != 64 || len(inv.RecordedResultDigest) != 64 {
		t.Fatalf("expected pinned digests, got tree=%q expr=%q result=%q", inv.TreeSHA, inv.ExprDigest, inv.RecordedResultDigest)
	}
	if inv.RecordedAmnionQuestion == "" || inv.RecordedAmnionSummary == "" {
		t.Fatalf("expected recorded amnion summary/question populated")
	}
	if inv.AuthorityBoundary != investigations.AuthorityBoundary {
		t.Fatalf("unexpected authority_boundary: %q", inv.AuthorityBoundary)
	}

	savePayload["investigation_id"] = inv.InvestigationID
	savePayload["notes"] = "Updated baseline note"
	rawUpdate, _ := json.Marshal(savePayload)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1", bytes.NewReader(rawUpdate))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update POST /api/investigations/v1 expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var updatedResp investigationSaveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &updatedResp); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updatedResp.Investigation.CreatedAt != inv.CreatedAt {
		t.Fatalf("expected created_at preserved across update: %q vs %q", updatedResp.Investigation.CreatedAt, inv.CreatedAt)
	}

	rev3 := writeRepoFilesAndCommit(t, repoDir, map[string]string{
		"pkg/worker/worker.go": `package worker

import "example.com/alpha/pkg/core"

func Run() string { return core.Kernel() }
`,
	}, "Add worker component at rev3")
	if rev3 == rev2 || rev3 == rev1 {
		t.Fatalf("expected distinct rev3")
	}
	repoFilesBefore := listRepoFilePaths(t, repoDir)

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1?repo=alpha", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET list expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var listResp investigationListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if !listResp.ReadOnlyToRepos || listResp.Count != 1 || len(listResp.Investigations) != 1 || listResp.Investigations[0].InvestigationID != inv.InvestigationID {
		t.Fatalf("unexpected list response: %+v", listResp)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1?repo=other", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET list other repo expected 200, got %d", rec.Code)
	}
	var emptyList investigationListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &emptyList); err != nil {
		t.Fatalf("decode empty list: %v", err)
	}
	if emptyList.Count != 0 || len(emptyList.Investigations) != 0 {
		t.Fatalf("expected 0 investigations for repo=other, got %+v", emptyList)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1/"+inv.InvestigationID, nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET single expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var fetched investigations.Investigation
	if err := json.Unmarshal(rec.Body.Bytes(), &fetched); err != nil {
		t.Fatalf("decode fetched: %v", err)
	}
	if fetched.InvestigationID != inv.InvestigationID || fetched.Rev != rev1 {
		t.Fatalf("unexpected fetched record: %+v", fetched)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1/-bad-id", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id expected 400, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1/does-not-exist", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing id expected 404, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/"+inv.InvestigationID+"/reopen", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST reopen expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var reopenResp investigationReopenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &reopenResp); err != nil {
		t.Fatalf("decode reopen response: %v", err)
	}
	if reopenResp.SchemaVersion != investigations.ReopenSchemaVersion {
		t.Fatalf("unexpected reopen schema_version %q", reopenResp.SchemaVersion)
	}
	if reopenResp.ReproductionStatus != "exact_match" || !reopenResp.Reproduced {
		t.Fatalf("expected exact_match reproduced=true, got status=%q reproduced=%v drift=%v", reopenResp.ReproductionStatus, reopenResp.Reproduced, reopenResp.DriftReasons)
	}
	if reopenResp.VerifiedRev != rev1 {
		t.Fatalf("expected verified_rev=%s, got %s", rev1, reopenResp.VerifiedRev)
	}
	if reopenResp.VerifiedTreeSHA != inv.TreeSHA {
		t.Fatalf("expected verified_tree_sha=%s, got %s", inv.TreeSHA, reopenResp.VerifiedTreeSHA)
	}
	if reopenResp.VerifiedExprDigest != inv.ExprDigest {
		t.Fatalf("expected byte-identical expr_digest %s, got %s", inv.ExprDigest, reopenResp.VerifiedExprDigest)
	}
	if reopenResp.VerifiedResultDigest != inv.RecordedResultDigest {
		t.Fatalf("expected byte-identical result_digest %s, got %s", inv.RecordedResultDigest, reopenResp.VerifiedResultDigest)
	}
	if len(reopenResp.DriftReasons) != 0 {
		t.Fatalf("expected empty drift_reasons on exact_match, got %v", reopenResp.DriftReasons)
	}
	if reopenResp.ReasoningResult == nil || reopenResp.ReasoningResult.Rev != rev1 {
		t.Fatalf("expected non-nil reasoning_result at rev1, got %+v", reopenResp.ReasoningResult)
	}

	gitStatus := runGitTestCmd(t, repoDir, "status", "--porcelain")
	if gitStatus != "" {
		t.Fatalf("observed Git repo became dirty: %q", gitStatus)
	}
	repoFilesAfter := listRepoFilePaths(t, repoDir)
	if strings.Join(repoFilesBefore, "|") != strings.Join(repoFilesAfter, "|") {
		t.Fatalf("observed Git repo file tree changed: before=%v after=%v", repoFilesBefore, repoFilesAfter)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/investigations/v1/"+inv.InvestigationID, nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var delResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &delResp); err != nil {
		t.Fatalf("decode delete response: %v", err)
	}
	if delResp["deleted"] != true || delResp["investigation_id"] != inv.InvestigationID {
		t.Fatalf("unexpected delete response: %+v", delResp)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/investigations/v1/"+inv.InvestigationID, nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE expected 404, got %d", rec.Code)
	}
}

func TestInvestigationsV1ReopenUnauthorizedUnavailableAndDrifted(t *testing.T) {
	base := t.TempDir()
	alphaDir := filepath.Join(base, "alpha")
	betaDir := filepath.Join(base, "beta")
	stateDir := filepath.Join(base, "dm-state", "investigations")

	if err := os.MkdirAll(alphaDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", alphaDir, err)
	}
	initTempGitRepo(t, alphaDir, map[string]string{
		"go.mod":           "module example.com/alpha\n\ngo 1.24\n",
		"pkg/core/core.go": "package core\n\nfunc Hello() string { return \"alpha\" }\n",
	})
	alphaRev1 := runGitTestCmd(t, alphaDir, "rev-parse", "HEAD")

	if err := os.MkdirAll(betaDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", betaDir, err)
	}
	initTempGitRepo(t, betaDir, map[string]string{
		"go.mod":           "module example.com/beta\n\ngo 1.24\n",
		"pkg/core/core.go": "package core\n\nfunc Hello() string { return \"beta\" }\n",
	})

	store, err := investigations.NewStore(stateDir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	alphaHandler := NewHandler(Options{
		Provider: &stubEcosystemMultiProvider{
			roots: []manifold.AssemblyRepoTarget{{ID: "alpha", RepoRoot: alphaDir}},
		},
		InvestigationStore: store,
		Version:            "4.4.0-test",
	})

	unauthSave, _ := json.Marshal(map[string]any{
		"title":      "Unauthorized repo attempt",
		"repository": "secret-other-repo",
		"expr":       map[string]any{"op": "entity", "ids": []string{"pkg/core"}},
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/investigations/v1", bytes.NewReader(unauthSave))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	alphaHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusForbidden {
		t.Fatalf("unauthorized repo save expected 403/404, got %d: %s", rec.Code, rec.Body.String())
	}

	validSave, _ := json.Marshal(map[string]any{
		"investigation_id": "inv-alpha-baseline",
		"title":            "Alpha baseline",
		"repository":       "alpha",
		"rev":              alphaRev1,
		"expr":             map[string]any{"op": "entity", "ids": []string{"pkg/core"}},
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1", bytes.NewReader(validSave))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	alphaHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("valid save expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	betaOnlyHandler := NewHandler(Options{
		Provider: &stubEcosystemMultiProvider{
			roots: []manifold.AssemblyRepoTarget{{ID: "beta", RepoRoot: betaDir}},
		},
		InvestigationStore: store,
		Version:            "4.4.0-test",
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/inv-alpha-baseline/reopen", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	betaOnlyHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("unauthorized_repo reopen expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var rawMap map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rawMap); err != nil {
		t.Fatalf("decode raw reopen map: %v", err)
	}
	if _, hasKey := rawMap["reasoning_result"]; !hasKey || rawMap["reasoning_result"] != nil {
		t.Fatalf("expected explicit reasoning_result: null on unauthorized_repo, got %v", rawMap["reasoning_result"])
	}
	var unauthResp investigationReopenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &unauthResp); err != nil {
		t.Fatalf("decode unauthorized reopen: %v", err)
	}
	if unauthResp.ReproductionStatus != "unauthorized_repo" || unauthResp.Reproduced || unauthResp.ReasoningResult != nil {
		t.Fatalf("unexpected unauthorized_repo payload: %+v", unauthResp)
	}

	missingInv, err := store.Get("inv-alpha-baseline")
	if err != nil {
		t.Fatalf("Get baseline: %v", err)
	}
	missingInv.InvestigationID = "inv-alpha-pruned"
	missingInv.Rev = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	if _, _, err := store.Save(missingInv); err != nil {
		t.Fatalf("Save pruned inv: %v", err)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/inv-alpha-pruned/reopen", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	alphaHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("subject_unavailable reopen expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	bodyStr := rec.Body.String()
	for _, rawLeak := range []string{"fatal:", "ambiguous argument", "unknown revision", alphaDir} {
		if strings.Contains(bodyStr, rawLeak) {
			t.Fatalf("subject_unavailable leaked raw git/path detail %q in body: %s", rawLeak, bodyStr)
		}
	}
	var unavailResp investigationReopenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &unavailResp); err != nil {
		t.Fatalf("decode subject_unavailable: %v", err)
	}
	if unavailResp.ReproductionStatus != "subject_unavailable" || unavailResp.Reproduced || unavailResp.ReasoningResult != nil {
		t.Fatalf("unexpected subject_unavailable payload: %+v", unavailResp)
	}

	tampered, err := store.Get("inv-alpha-baseline")
	if err != nil {
		t.Fatalf("Get baseline for tamper: %v", err)
	}
	tampered.InvestigationID = "inv-alpha-drifted"
	tampered.RecordedResultDigest = strings.Repeat("0", 64)
	if _, _, err := store.Save(tampered); err != nil {
		t.Fatalf("Save tampered inv: %v", err)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/inv-alpha-drifted/reopen", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	alphaHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("drifted reopen expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var driftedResp investigationReopenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &driftedResp); err != nil {
		t.Fatalf("decode drifted reopen: %v", err)
	}
	if driftedResp.ReproductionStatus != "drifted" || driftedResp.Reproduced {
		t.Fatalf("expected drifted reproduced=false, got status=%q reproduced=%v", driftedResp.ReproductionStatus, driftedResp.Reproduced)
	}
	if len(driftedResp.DriftReasons) == 0 || !strings.Contains(driftedResp.DriftReasons[0], "result_digest mismatch") {
		t.Fatalf("expected explicit result_digest mismatch drift reason, got %v", driftedResp.DriftReasons)
	}
	if driftedResp.ReasoningResult == nil || driftedResp.VerifiedRev != alphaRev1 || driftedResp.VerifiedResultDigest == tampered.RecordedResultDigest {
		t.Fatalf("expected freshly verified reasoning result on drift, got %+v", driftedResp)
	}
}

func TestInvestigationsV1SecurityContentType405AndBodyLimits(t *testing.T) {
	store, err := investigations.NewStore(filepath.Join(t.TempDir(), "investigations"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	h := NewHandler(Options{
		Provider:           &FixtureProvider{},
		InvestigationStore: store,
		Version:            "4.4.0-test",
	})

	for _, ct := range []string{"", "text/plain", "application/x-www-form-urlencoded", "multipart/form-data"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/investigations/v1", strings.NewReader(`{"title":"x","expr":{"op":"entity","ids":["src/core"]}}`))
		req.Host = "127.0.0.1:3000"
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("POST /api/investigations/v1 with Content-Type=%q expected 415, got %d", ct, rec.Code)
		}

		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/inv-1/reopen", strings.NewReader(`{}`))
		req.Host = "127.0.0.1:3000"
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("POST reopen with Content-Type=%q expected 415, got %d", ct, rec.Code)
		}
	}

	methodCases := []struct {
		method string
		path   string
		allow  string
	}{
		{http.MethodPut, "/api/investigations/v1", "GET, POST"},
		{http.MethodDelete, "/api/investigations/v1", "GET, POST"},
		{http.MethodPatch, "/api/investigations/v1", "GET, POST"},
		{http.MethodPost, "/api/investigations/v1/valid-id", "GET, DELETE"},
		{http.MethodPut, "/api/investigations/v1/valid-id", "GET, DELETE"},
		{http.MethodGet, "/api/investigations/v1/valid-id/reopen", "POST"},
		{http.MethodDelete, "/api/investigations/v1/valid-id/reopen", "POST"},
	}
	for _, tc := range methodCases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s expected 405, got %d", tc.method, tc.path, rec.Code)
		}
		if gotAllow := rec.Header().Get("Allow"); gotAllow != tc.allow {
			t.Fatalf("%s %s expected Allow %q, got %q", tc.method, tc.path, tc.allow, gotAllow)
		}
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/investigations/v1", nil)
	req.Host = "attacker.example.com"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback Host expected 403, got %d", rec.Code)
	}

	oversized := bytes.Repeat([]byte("a"), maxInvestigationRequestBytes+128)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1", bytes.NewReader(oversized))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized POST expected 413, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1", strings.NewReader(`{"title":"bad expr","expr":{"op":"exec_shell"}}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid expr expected 400, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1/..%2Fsecret", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("path traversal expected 400, got %d", rec.Code)
	}
}

func TestInvestigationsV1ComparativeExperimentsReplayStaleAndZeroRepoWrites(t *testing.T) {
	base := t.TempDir()
	alphaDir := filepath.Join(base, "alpha")
	betaDir := filepath.Join(base, "beta")
	stateDir := filepath.Join(base, "dm-state", "investigations")

	if err := os.MkdirAll(alphaDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", alphaDir, err)
	}
	initTempGitRepo(t, alphaDir, map[string]string{
		"go.mod": "module example.com/alpha\n\ngo 1.24\n",
		"pkg/core/core.go": `package core

func Kernel() string { return "v1" }
`,
		"pkg/api/api.go": `package api

import "example.com/alpha/pkg/core"

func Serve() string { return core.Kernel() }
`,
	})
	alphaRev1 := runGitTestCmd(t, alphaDir, "rev-parse", "HEAD")

	alphaRev2 := writeRepoFilesAndCommit(t, alphaDir, map[string]string{
		"pkg/adapter/adapter.go": `package adapter

import (
	"example.com/alpha/pkg/api"
	"example.com/alpha/pkg/core"
)

func Bridge() string { return api.Serve() + core.Kernel() }
`,
	}, "Add adapter component at rev2")

	alphaRev3 := writeRepoFilesAndCommit(t, alphaDir, map[string]string{
		"pkg/worker/worker.go": `package worker

import "example.com/alpha/pkg/adapter"

func Run() string { return adapter.Bridge() }
`,
	}, "Add worker component at rev3")

	if err := os.MkdirAll(betaDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", betaDir, err)
	}
	initTempGitRepo(t, betaDir, map[string]string{
		"go.mod": "module example.com/beta\n\ngo 1.24\n",
		"pkg/engine/engine.go": `package engine

func Eval() string { return "beta" }
`,
	})
	betaRev1 := runGitTestCmd(t, betaDir, "rev-parse", "HEAD")

	store, err := investigations.NewStore(stateDir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	provider := &stubEcosystemMultiProvider{
		roots: []manifold.AssemblyRepoTarget{
			{ID: "alpha", RepoRoot: alphaDir},
			{ID: "beta", RepoRoot: betaDir},
		},
	}
	h := NewHandler(Options{
		Provider:           provider,
		InvestigationStore: store,
		Version:            "4.4.1-test",
	})

	saveBody, _ := json.Marshal(map[string]any{
		"investigation_id": "inv-alpha-v1",
		"title":            "Alpha core reach v1",
		"repository":       "alpha",
		"rev":              alphaRev1,
		"stratum":          "code_graph",
		"expr":             map[string]any{"op": "neighborhood", "seed_ids": []string{"pkg/core"}, "direction": "downstream", "hops": 2},
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/investigations/v1", bytes.NewReader(saveBody))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("save v1 expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	refineBody, _ := json.Marshal(map[string]any{
		"investigation_id": "inv-alpha-v1",
		"title":            "Alpha core reach v2",
		"notes":            "Refined notes",
		"repository":       "alpha",
		"rev":              alphaRev1,
		"stratum":          "code_graph",
		"expr":             map[string]any{"op": "neighborhood", "seed_ids": []string{"pkg/core"}, "direction": "downstream", "hops": 2},
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1", bytes.NewReader(refineBody))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("refine v2 expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var refinedResp investigationSaveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &refinedResp); err != nil {
		t.Fatalf("decode refined response: %v", err)
	}
	if refinedResp.Investigation.Version != 2 || len(refinedResp.Investigation.RevisionHistory) != 1 {
		t.Fatalf("expected version 2 with 1 revision_history entry, got ver=%d hist=%d", refinedResp.Investigation.Version, len(refinedResp.Investigation.RevisionHistory))
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/inv-alpha-v1/reopen", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("pinned reopen expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var pinnedReopen investigationReopenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &pinnedReopen); err != nil {
		t.Fatalf("decode pinned reopen: %v", err)
	}
	if pinnedReopen.ReproductionStatus != "exact_match" || !pinnedReopen.Reproduced {
		t.Fatalf("expected exact_match on pinned reopen, got %+v", pinnedReopen)
	}
	if !pinnedReopen.StaleAgainstHead || pinnedReopen.HeadFreshnessStatus != "stale_against_head" || pinnedReopen.CurrentHeadRev != alphaRev3 {
		t.Fatalf("expected stale_against_head against alphaRev3=%s, got stale=%v status=%q head=%q", alphaRev3, pinnedReopen.StaleAgainstHead, pinnedReopen.HeadFreshnessStatus, pinnedReopen.CurrentHeadRev)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/inv-alpha-v1/reopen", strings.NewReader(`{"mode":"compare_head"}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("compare_head reopen expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var headReopen investigationReopenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &headReopen); err != nil {
		t.Fatalf("decode compare_head reopen: %v", err)
	}
	if headReopen.ReproductionStatus != "stale_against_head" || headReopen.Reproduced || headReopen.HeadComparison == nil {
		t.Fatalf("expected stale_against_head with head_comparison, got status=%q reproduced=%v cmp=%v", headReopen.ReproductionStatus, headReopen.Reproduced, headReopen.HeadComparison)
	}
	if headReopen.Investigation.Rev != alphaRev1 {
		t.Fatalf("historical provenance must not be overwritten: got %s want %s", headReopen.Investigation.Rev, alphaRev1)
	}

	compareBody, _ := json.Marshal(map[string]any{
		"experiment_id": "exp-alpha-beta-01",
		"title":         "Alpha rev1 vs rev2 vs Beta core",
		"notes":         "Cross-revision and cross-repo comparative experiment",
		"save":          true,
		"arms": []map[string]any{
			{
				"arm_id":           "baseline-rev1",
				"investigation_id": "inv-alpha-v1",
				"assumption":       "Historical baseline at rev1",
			},
			{
				"arm_id":     "variant-rev2",
				"label":      "Alpha rev2 with adapter",
				"repository": "alpha",
				"rev":        alphaRev2,
				"stratum":    "code_graph",
				"assumption": "After introducing adapter layer",
				"expr":       map[string]any{"op": "neighborhood", "seed_ids": []string{"pkg/core"}, "direction": "downstream", "hops": 2},
			},
			{
				"arm_id":     "variant-beta",
				"label":      "Beta engine",
				"repository": "beta",
				"rev":        betaRev1,
				"stratum":    "code_graph",
				"assumption": "Independent authorized repository",
				"expr":       map[string]any{"op": "entity", "ids": []string{"pkg/engine"}},
			},
		},
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/compare", bytes.NewReader(compareBody))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/investigations/v1/compare expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var cmpResp compareExperimentResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &cmpResp); err != nil {
		t.Fatalf("decode compare response: %v", err)
	}
	exp := cmpResp.Experiment
	if exp.SchemaVersion != investigations.ComparativeExperimentSchemaVersion {
		t.Fatalf("unexpected schema_version %q", exp.SchemaVersion)
	}
	if !exp.CrossRepo || exp.AtomicGlobalSnapshot {
		t.Fatalf("expected cross_repo=true atomic_global_snapshot=false, got cross=%v atomic=%v", exp.CrossRepo, exp.AtomicGlobalSnapshot)
	}
	if !exp.AnyStaleAgainstHead || len(exp.StaleArmIDs) != 2 {
		t.Fatalf("expected 2 stale arms on alpha, got any=%v ids=%v", exp.AnyStaleAgainstHead, exp.StaleArmIDs)
	}
	if len(exp.BaselineDigest) != 64 || len(exp.VariantDigest) != 64 || len(exp.DeltaDigest) != 64 || len(exp.ExperimentDigest) != 64 {
		t.Fatalf("expected 64-char digests, got %q %q %q %q", exp.BaselineDigest, exp.VariantDigest, exp.DeltaDigest, exp.ExperimentDigest)
	}
	if len(exp.ParetoFrontier) == 0 || len(exp.SensitivityRanking) != 2 || cmpResp.Saved == nil {
		t.Fatalf("expected pareto_frontier, 2 sensitivity entries, and saved record, got frontier=%v sens=%d saved=%v", exp.ParetoFrontier, len(exp.SensitivityRanking), cmpResp.Saved != nil)
	}

	_ = writeRepoFilesAndCommit(t, alphaDir, map[string]string{
		"pkg/cli/cli.go": "package cli\n\nfunc Main() string { return \"cli\" }\n",
	}, "Add cli at rev4")

	alphaFilesBefore := listRepoFilePaths(t, alphaDir)
	betaFilesBefore := listRepoFilePaths(t, betaDir)

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/experiments/exp-alpha-beta-01/replay", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST replay expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var replayResp experimentReplayResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &replayResp); err != nil {
		t.Fatalf("decode replay response: %v", err)
	}
	if replayResp.ReproductionStatus != "exact_match" || !replayResp.Reproduced {
		t.Fatalf("expected exact_match on replay, got status=%q reproduced=%v drift=%v", replayResp.ReproductionStatus, replayResp.Reproduced, replayResp.DriftReasons)
	}
	if replayResp.VerifiedBaselineDigest != exp.BaselineDigest ||
		replayResp.VerifiedVariantDigest != exp.VariantDigest ||
		replayResp.VerifiedDeltaDigest != exp.DeltaDigest ||
		replayResp.VerifiedExperimentDigest != exp.ExperimentDigest {
		t.Fatalf("replay digests did not match original saved digests")
	}
	if !replayResp.AnyStaleAgainstHead {
		t.Fatalf("expected any_stale_against_head=true after rev4 advance")
	}

	alphaOnlyHandler := NewHandler(Options{
		Provider:           &stubEcosystemMultiProvider{roots: []manifold.AssemblyRepoTarget{{ID: "alpha", RepoRoot: alphaDir}}},
		InvestigationStore: store,
		Version:            "4.4.1-test",
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/experiments/exp-alpha-beta-01/replay", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	alphaOnlyHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("unauthorized replay expected 200 with unauthorized_repo status, got %d", rec.Code)
	}
	var unauthReplay experimentReplayResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &unauthReplay); err != nil {
		t.Fatalf("decode unauthorized replay: %v", err)
	}
	if unauthReplay.ReproductionStatus != "unauthorized_repo" || unauthReplay.Reproduced || unauthReplay.Experiment != nil {
		t.Fatalf("expected unauthorized_repo with nil experiment, got %+v", unauthReplay)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1/experiments?repo=alpha", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET experiments list expected 200, got %d", rec.Code)
	}
	var listExpResp experimentListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &listExpResp); err != nil {
		t.Fatalf("decode experiments list: %v", err)
	}
	if !listExpResp.ReadOnlyToRepos || listExpResp.Count != 1 {
		t.Fatalf("expected 1 saved experiment, got %+v", listExpResp)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1/experiments/exp-alpha-beta-01", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET single experiment expected 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/investigations/v1/experiments/exp-alpha-beta-01", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE experiment expected 200, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/investigations/v1/experiments/exp-alpha-beta-01", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE experiment expected 404, got %d", rec.Code)
	}

	for name, dir := range map[string]string{"alpha": alphaDir, "beta": betaDir} {
		if st := runGitTestCmd(t, dir, "status", "--porcelain"); st != "" {
			t.Fatalf("observed repo %s became dirty: %q", name, st)
		}
	}
	if strings.Join(alphaFilesBefore, "|") != strings.Join(listRepoFilePaths(t, alphaDir), "|") {
		t.Fatalf("alpha file tree mutated during comparative experiments")
	}
	if strings.Join(betaFilesBefore, "|") != strings.Join(listRepoFilePaths(t, betaDir), "|") {
		t.Fatalf("beta file tree mutated during comparative experiments")
	}
}

func TestInvestigationsV1ComparativeExperimentsSecurityAndFailClosed(t *testing.T) {
	store, err := investigations.NewStore(filepath.Join(t.TempDir(), "investigations"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	h := NewHandler(Options{
		Provider:           &FixtureProvider{},
		InvestigationStore: store,
		Version:            "4.4.1-test",
	})

	methodCases := []struct {
		method string
		path   string
		allow  string
	}{
		{http.MethodGet, "/api/investigations/v1/compare", "POST"},
		{http.MethodDelete, "/api/investigations/v1/compare", "POST"},
		{http.MethodPost, "/api/investigations/v1/experiments", "GET"},
		{http.MethodPost, "/api/investigations/v1/experiments/exp-1", "GET, DELETE"},
		{http.MethodGet, "/api/investigations/v1/experiments/exp-1/replay", "POST"},
	}
	for _, tc := range methodCases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Host = "127.0.0.1:3000"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != tc.allow {
			t.Fatalf("%s %s expected 405 Allow=%q, got %d Allow=%q", tc.method, tc.path, tc.allow, rec.Code, rec.Header().Get("Allow"))
		}
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/investigations/v1/compare", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "text/plain")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-JSON compare expected 415, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/compare", strings.NewReader(`{}`))
	req.Host = "evil.example.com"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback compare expected 403, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/compare", bytes.NewReader(bytes.Repeat([]byte("a"), maxInvestigationRequestBytes+64)))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized compare expected 413, got %d", rec.Code)
	}

	badOpBody := `{"title":"bad op","arms":[{"arm_id":"a","repository":"default","stratum":"code_graph","expr":{"op":"entity","ids":["src/core"]}},{"arm_id":"b","repository":"default","stratum":"code_graph","expr":{"op":"exec_shell"}}]}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/compare", strings.NewReader(badOpBody))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("disallowed op expected 400, got %d: %s", rec.Code, rec.Body.String())
	}

	mixedStrataBody := `{"title":"mixed strata","arms":[{"arm_id":"a","repository":"default","stratum":"code_graph","expr":{"op":"entity","ids":["src/core"]}},{"arm_id":"b","repository":"default","stratum":"full_graph","expr":{"op":"entity","ids":["src/api"]}}]}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/compare", strings.NewReader(mixedStrataBody))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("mixed strata expected 422, got %d: %s", rec.Code, rec.Body.String())
	}

	outOfScopeBody := `{"title":"escape repo","arms":[{"arm_id":"a","repository":"default","stratum":"code_graph","expr":{"op":"entity","ids":["src/core"]}},{"arm_id":"b","repository":"../etc","stratum":"code_graph","expr":{"op":"entity","ids":["src/core"]}}]}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/investigations/v1/compare", strings.NewReader(outOfScopeBody))
	req.Host = "127.0.0.1:3000"
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusNotFound {
		t.Fatalf("out-of-scope repo expected 400/404, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/investigations/v1/experiments/..%2Fsecret", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("experiment path traversal expected 400, got %d", rec.Code)
	}
}

func TestWorkspaceInvestigationRetainsPinnedViewAcrossStoreReopen(t *testing.T) {
	repoDir := t.TempDir()
	initTempGitRepo(t, repoDir, map[string]string{
		"go.mod":             "module example.com/replay\n\ngo 1.24\n",
		"pkg/logic/logic.go": "package logic\n\nfunc Old() string { return \"baseline\" }\n",
	})
	pin := runGitTestCmd(t, repoDir, "rev-parse", "HEAD")
	tree := runGitTestCmd(t, repoDir, "rev-parse", "HEAD^{tree}")
	stateDir := t.TempDir()
	provider := &stubEcosystemMultiProvider{roots: []manifold.AssemblyRepoTarget{{ID: "replay", RepoRoot: repoDir}}}
	newHandler := func() http.Handler {
		store, err := investigations.NewStore(stateDir)
		if err != nil {
			t.Fatal(err)
		}
		return NewHandler(Options{Provider: provider, InvestigationStore: store, Version: "test"})
	}
	post := func(h http.Handler, path string, payload any) *httptest.ResponseRecorder {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	epoch := "observed-epoch"
	workspace := investigations.WorkspaceView{
		SchemaVersion: investigations.WorkspaceViewSchema,
		Theme:         "light",
		ActivePaneID:  "pane_2",
		Panes: []investigations.WorkspacePane{{
			PaneID: "pane_1", SliceID: "slice_repo", Representation: "mesh", EpochID: &epoch, FieldID: "four_reality",
			Camera: &investigations.CameraPose{Yaw: 0.7, Pitch: 0.21, Dist: 14, Tx: 1},
			InspectionFrames: []investigations.WorkspaceObjectFrame{{
				ComponentID: "pkg/logic", RepoKey: "replay", Revision: pin, SliceID: "slice_repo", Offset: [3]float64{0, 1, 0},
			}},
		}, {
			PaneID: "pane_2", SliceID: "slice_cf", Representation: "matrix", EpochID: &epoch, FieldID: "four_reality",
			ExperimentReturn: &investigations.WorkspaceExperimentReturn{
				PaneID: "pane_1", SliceID: "slice_repo", Revision: pin,
				RecordID: "relationship-at-revision", SubjectKind: "dependency_edge", SubjectID: "pkg/logic->pkg/core:import",
			},
		}},
		Slices: []json.RawMessage{
			json.RawMessage(`{"id":"slice_repo","recipe":{"op":"repository"},"componentIds":["pkg/logic"],"edgeKeys":[]}`),
			json.RawMessage(`{"id":"slice_cf","recipe":{"op":"counterfactual"},"componentIds":["pkg/logic"],"edgeKeys":[]}`),
		},
		Selected: &investigations.WorkspaceSubject{
			Kind: "component_node", ID: "pkg/logic", PaneID: "pane_1", SourceRev: pin,
			SubjectRefs: []string{"component:pkg/logic"},
		},
	}
	save := map[string]any{
		"title": "Pinned view", "repository": "replay", "rev": pin,
		"workspace": workspace, "workspace_tree": strings.Repeat("0", 40),
		"expr": map[string]any{"op": "metric_filter", "metric": "bytes", "cmp": ">=", "value": 0},
	}
	h := newHandler()
	refused := post(h, "/api/investigations/v1", save)
	if refused.Code != http.StatusUnprocessableEntity || !strings.Contains(refused.Body.String(), "workspace_anchor_mismatch") {
		t.Fatalf("wrong tree accepted: %d %s", refused.Code, refused.Body.String())
	}
	save["workspace_tree"] = tree
	origin := workspace.Panes[1].ExperimentReturn
	recordID := origin.RecordID
	origin.RecordID = ""
	if invalid := post(h, "/api/investigations/v1", save); invalid.Code != http.StatusBadRequest ||
		!strings.Contains(invalid.Body.String(), "invalid_investigation") {
		t.Fatalf("invalid origin accepted: %d %s", invalid.Code, invalid.Body.String())
	}
	origin.RecordID = recordID
	saved := post(h, "/api/investigations/v1", save)
	var response investigationSaveResponse
	if saved.Code != http.StatusCreated || json.Unmarshal(saved.Body.Bytes(), &response) != nil {
		t.Fatalf("workspace save: %d %s", saved.Code, saved.Body.String())
	}

	head := writeRepoFilesAndCommit(t, repoDir, map[string]string{
		"pkg/logic/logic.go": "package logic\n\nfunc New() string { return \"changed\" }\n",
	}, "Advance observed repo")
	path := "/api/investigations/v1/" + response.Investigation.InvestigationID + "/reopen"
	replayed := post(newHandler(), path, map[string]any{"mode": "pinned"})
	var reopened investigationReopenResponse
	if replayed.Code != http.StatusOK || json.Unmarshal(replayed.Body.Bytes(), &reopened) != nil ||
		!reopened.Reproduced || reopened.VerifiedRev != pin || reopened.VerifiedTreeSHA != tree ||
		reopened.CurrentHeadRev != head || !reopened.StaleAgainstHead {
		t.Fatalf("pinned replay: %d %s", replayed.Code, replayed.Body.String())
	}
	want, _ := json.Marshal(workspace)
	got, _ := json.Marshal(reopened.Investigation.Workspace)
	if !bytes.Equal(got, want) {
		t.Fatalf("workspace memento changed: got %s, want %s", got, want)
	}
}
