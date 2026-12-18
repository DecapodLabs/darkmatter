package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func setupExplorerHTTPGitRepo(t *testing.T) (repoDir, wtID string) {
	t.Helper()
	tmp := t.TempDir()
	repoDir = filepath.Join(tmp, "repo")
	outside := filepath.Join(tmp, "secret.txt")
	if err := os.WriteFile(outside, []byte("SECRET_OUTSIDE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoDir, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGit := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@decapodlabs.local",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@decapodlabs.local",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v in %s failed: %v (%s)", args, dir, err, string(out))
		}
	}

	runGit(repoDir, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repoDir, "src", "app.go"), []byte("package src\n\nfunc Run() int { return 1 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(repoDir, "add", ".")
	runGit(repoDir, "commit", "-m", "Initial baseline")

	wtID = "wt-agent-1"
	wtDir := filepath.Join(repoDir, ".decapod", "workspaces", wtID)
	runGit(repoDir, "worktree", "add", "-b", "agent/http/todo-5-explorer", wtDir, "main")

	if err := os.WriteFile(filepath.Join(wtDir, "src", "app.go"), []byte("package src\n\nfunc Run() int { return 2 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(wtDir, "add", "src/app.go")
	if err := os.WriteFile(filepath.Join(wtDir, "src", "draft.go"), []byte("package src\n\nfunc Draft() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtDir, ".env"), []byte("SECRET=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(wtDir, "bad_link.txt")); err != nil {
		t.Fatal(err)
	}
	return repoDir, wtID
}

func TestExplorerEndpointsReadOnlyVerbsAndValidation(t *testing.T) {
	repoDir, wtID := setupExplorerHTTPGitRepo(t)
	h := NewHandler(Options{
		Provider: &SQLiteProvider{Reader: sqliteadapter.New(repoDir)},
	})

	endpoints := []string{"/api/v1/explorer", "/api/scene/v1/explorer"}

	for _, ep := range endpoints {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
			req := httptest.NewRequest(method, "http://127.0.0.1:4410"+ep, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s: expected 405, got %d", method, ep, rec.Code)
			}
			if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
				t.Fatalf("%s %s: expected Allow: GET, HEAD, got %q", method, ep, allow)
			}
		}

		headReq := httptest.NewRequest(http.MethodHead, "http://127.0.0.1:4410"+ep+"?worktree="+wtID, nil)
		headRec := httptest.NewRecorder()
		h.ServeHTTP(headRec, headReq)
		if headRec.Code != http.StatusOK {
			t.Fatalf("HEAD %s: expected 200, got %d (%s)", ep, headRec.Code, headRec.Body.String())
		}
		if cc := headRec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("HEAD %s: expected Cache-Control: no-store, got %q", ep, cc)
		}
		if headRec.Body.Len() != 0 {
			t.Fatalf("HEAD %s: expected empty body, got %d bytes", ep, headRec.Body.Len())
		}

		badCases := []struct {
			query string
			code  int
		}{
			{"?repo=../bad", http.StatusBadRequest},
			{"?worktree=bad/slash", http.StatusBadRequest},
			{"?worktree=does-not-exist", http.StatusNotFound},
			{"?baseline=--exec", http.StatusBadRequest},
			{"?baseline=nonexistent-ref", http.StatusNotFound},
			{"?state=bogus", http.StatusBadRequest},
			{"?worktree=" + wtID + "&path=../secret.txt", http.StatusBadRequest},
			{"?worktree=" + wtID + "&path=.git/config", http.StatusBadRequest},
			{"?worktree=" + wtID + "&path=.env", http.StatusForbidden},
			{"?worktree=" + wtID + "&path=bad_link.txt", http.StatusBadRequest},
			{"?worktree=" + wtID + "&include_patch=maybe", http.StatusBadRequest},
		}
		for _, tc := range badCases {
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4410"+ep+tc.query, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.code {
				t.Fatalf("GET %s%s: expected %d, got %d (%s)", ep, tc.query, tc.code, rec.Code, rec.Body.String())
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("GET %s%s: expected Cache-Control: no-store", ep, tc.query)
			}
		}
	}

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4410/api/v1/explorer?worktree="+wtID+"&baseline=main&state=staged&path=src/app.go", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/explorer failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("expected Cache-Control: no-store")
	}
	var payload snapshot.WorkspaceExplorer
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal explorer payload: %v", err)
	}
	if payload.SchemaVersion != snapshot.WorkspaceExplorerSchema || !payload.ReadOnly {
		t.Fatalf("unexpected schema/read_only: %+v", payload)
	}
	if len(payload.RawSource.LiveChanges) != 1 || payload.RawSource.LiveChanges[0].ChangeState != "staged" {
		t.Fatalf("expected 1 staged live change, got %+v", payload.RawSource.LiveChanges)
	}
	if payload.RawSource.FileAudit == nil || payload.RawSource.FileAudit.PatchIncluded {
		t.Fatalf("expected side-by-side audit without default patch")
	}
	if !strings.Contains(payload.RawSource.FileAudit.LiveExcerpt, "return 2") {
		t.Fatalf("expected live excerpt to contain staged code")
	}

	sReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4410/api/scene/v1/explorer?worktree="+wtID+"&baseline=main&path=src/app.go&include_patch=1", nil)
	sRec := httptest.NewRecorder()
	h.ServeHTTP(sRec, sReq)
	if sRec.Code != http.StatusOK {
		t.Fatalf("GET /api/scene/v1/explorer failed: %d %s", sRec.Code, sRec.Body.String())
	}
	var scenePayload scene.SceneWorkspaceExplorer
	if err := json.Unmarshal(sRec.Body.Bytes(), &scenePayload); err != nil {
		t.Fatalf("unmarshal scene explorer payload: %v", err)
	}
	if scenePayload.SchemaVersion != snapshot.WorkspaceExplorerSchema {
		t.Fatalf("unexpected scene explorer schema: %q", scenePayload.SchemaVersion)
	}
	if scenePayload.RawSource.FileAudit == nil || !scenePayload.RawSource.FileAudit.PatchIncluded {
		t.Fatalf("expected opt-in patch to be included")
	}
}

func TestExplorerEndpointsFixtureMode(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}})
	for _, ep := range []string{"/api/v1/explorer", "/api/scene/v1/explorer"} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4410"+ep+"?state=staged&path=internal/snapshot/workspace_explorer.go", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("fixture GET %s: expected 200, got %d (%s)", ep, rec.Code, rec.Body.String())
		}
		var doc map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
			t.Fatalf("fixture JSON decode %s: %v", ep, err)
		}
		if doc["schema_version"] != snapshot.WorkspaceExplorerSchema {
			t.Fatalf("fixture %s: expected schema %s, got %v", ep, snapshot.WorkspaceExplorerSchema, doc["schema_version"])
		}
	}
}
