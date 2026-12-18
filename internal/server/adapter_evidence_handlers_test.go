package server

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func runServerTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Server Test",
		"GIT_AUTHOR_EMAIL=test@decapodlabs.example",
		"GIT_COMMITTER_NAME=Darkmatter Server Test",
		"GIT_COMMITTER_EMAIL=test@decapodlabs.example",
		"GIT_TERMINAL_PROMPT=0",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func treeDigest(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(raw)
			out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		} else {
			out[filepath.ToSlash(rel)] = info.Mode().String()
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAdapterEvidenceEndpointMethodAndParamValidation(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}, Version: "4.4.1-test"})

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(method, "/api/v1/adapter/evidence", strings.NewReader(`{}`)))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /api/v1/adapter/evidence = %d, want 405", method, rec.Code)
		}
		if rec.Header().Get("Allow") != "GET, HEAD" {
			t.Fatalf("Allow = %q, want GET, HEAD", rec.Header().Get("Allow"))
		}
		if rec.Header().Get("Content-Security-Policy") != StrictCSP {
			t.Fatalf("missing StrictCSP on %s", method)
		}
	}

	req := localRequest(http.MethodGet, "/api/v1/adapter/evidence", nil)
	req.Host = "evil.example:3000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback request = %d, want 403", rec.Code)
	}

	invalidQueries := []string{
		"/api/v1/adapter/evidence?repo=bad/repo",
		"/api/v1/adapter/evidence?limit=0",
		"/api/v1/adapter/evidence?limit=501",
		"/api/v1/adapter/evidence?max_files=0",
		"/api/v1/adapter/evidence?max_files=1025",
		"/api/v1/adapter/evidence?include_digests=maybe",
		"/api/v1/adapter/evidence?task_id=bad%20space",
		"/api/v1/adapter/evidence?capsule_id=bad$id",
	}
	for _, target := range invalidQueries {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(http.MethodGet, target, nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("GET %s = %d, want 400 (%s)", target, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("missing Cache-Control: no-store on %s", target)
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/adapter/evidence?repo=unknown_repo", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown repo = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/adapter/evidence", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Darkmatter-Evidence-Bytes") == "" {
		t.Fatalf("GET fixture failed: status=%d headers=%v", rec.Code, rec.Header())
	}
	var ev snapshot.DecapodAdapterEvidence
	if err := json.Unmarshal(rec.Body.Bytes(), &ev); err != nil {
		t.Fatalf("decode fixture evidence: %v", err)
	}
	if ev.SchemaVersion != snapshot.DecapodAdapterEvidenceSchema || !ev.Authority.ReadOnly || ev.Source.Mode != "fixture" {
		t.Fatalf("unexpected fixture evidence: %+v", ev.Source)
	}

	headRec := httptest.NewRecorder()
	h.ServeHTTP(headRec, localRequest(http.MethodHead, "/api/v1/adapter/evidence", nil))
	if headRec.Code != http.StatusOK || headRec.Body.Len() != 0 || headRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("HEAD fixture failed: status=%d bodyLen=%d", headRec.Code, headRec.Body.Len())
	}
}

func TestAdapterEvidenceEndpointLiveRepoReadOnlyAndCacheInvalidation(t *testing.T) {
	repo := t.TempDir()
	runServerTestGit(t, repo, "init", "-b", "main")
	if err := os.MkdirAll(filepath.Join(repo, ".decapod", "managed", "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".decapod", "managed", "specs", "INTENT.md"), []byte("# Intent\nLive repo test.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte(".decapod/data/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runServerTestGit(t, repo, "add", ".")
	runServerTestGit(t, repo, "commit", "-m", "initial commit")

	dbPath := filepath.Join(repo, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		PRAGMA journal_mode = WAL;
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, intent_anchor TEXT);
		INSERT INTO tasks VALUES ('todo_srv_1', 'Verify HTTP adapter endpoint', 'in_progress', 'intent:srv');
	`)
	if closeErr := db.Close(); err != nil || closeErr != nil {
		t.Fatalf("db init: %v / %v", err, closeErr)
	}

	before := treeDigest(t, repo)

	provider := &SQLiteProvider{Reader: sqliteadapter.New(repo)}
	h := NewHandler(Options{Provider: provider, Version: "4.4.1-test"})

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, localRequest(http.MethodGet, "/api/v1/adapter/evidence?limit=50&max_files=64", nil))
	if rec1.Code != http.StatusOK {
		t.Fatalf("GET live adapter evidence = %d: %s", rec1.Code, rec1.Body.String())
	}
	var ev1 snapshot.DecapodAdapterEvidence
	if err := json.Unmarshal(rec1.Body.Bytes(), &ev1); err != nil {
		t.Fatal(err)
	}
	if ev1.SchemaVersion != snapshot.DecapodAdapterEvidenceSchema || !ev1.Authority.ReadOnly || ev1.Workspace.Dirty {
		t.Fatalf("unexpected clean live response: schema=%q dirty=%v", ev1.SchemaVersion, ev1.Workspace.Dirty)
	}
	if len(ev1.Inputs.Objectives) != 1 || ev1.Inputs.Objectives[0].ID != "todo_srv_1" {
		t.Fatalf("missing task todo_srv_1: %+v", ev1.Inputs.Objectives)
	}

	headRec := httptest.NewRecorder()
	h.ServeHTTP(headRec, localRequest(http.MethodHead, "/api/v1/adapter/evidence?limit=50&max_files=64", nil))
	if headRec.Code != http.StatusOK || headRec.Body.Len() != 0 {
		t.Fatalf("HEAD live failed: status=%d bodyLen=%d", headRec.Code, headRec.Body.Len())
	}
	after := treeDigest(t, repo)
	if len(before) != len(after) {
		t.Fatalf("HTTP read mutated repo file count: before=%d after=%d", len(before), len(after))
	}
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("HTTP read mutated %s: before=%q after=%q", k, v, after[k])
		}
	}

	if err := os.WriteFile(filepath.Join(repo, "untracked.txt"), []byte("live edit\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, localRequest(http.MethodGet, "/api/v1/adapter/evidence?limit=50&max_files=64", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("second GET = %d: %s", rec2.Code, rec2.Body.String())
	}
	var ev2 snapshot.DecapodAdapterEvidence
	if err := json.Unmarshal(rec2.Body.Bytes(), &ev2); err != nil {
		t.Fatal(err)
	}
	if !ev2.Workspace.Dirty || ev2.Workspace.UntrackedCount != 1 || ev2.Source.Watermark == ev1.Source.Watermark {
		t.Fatalf("cache failed to invalidate on live worktree edit: dirty=%v untracked=%d wm1=%q wm2=%q",
			ev2.Workspace.Dirty, ev2.Workspace.UntrackedCount, ev1.Source.Watermark, ev2.Source.Watermark)
	}
}
