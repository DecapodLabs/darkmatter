package server

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func initTestGitDecapodRepo(t *testing.T, name string) (string, func()) {
	t.Helper()
	root, db := createTestSceneRepo(t, name)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Server Test",
			"GIT_AUTHOR_EMAIL=server@example.invalid",
			"GIT_COMMITTER_NAME=Server Test",
			"GIT_COMMITTER_EMAIL=server@example.invalid",
			"GIT_AUTHOR_DATE=2026-12-20T12:00:00Z",
			"GIT_COMMITTER_DATE=2026-12-20T12:00:00Z",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".decapod/data/*\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".decapod", "config.toml"), []byte("schema_version = \"1.0.0\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/srvtest\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("init", "-b", "main")
	runGit("add", ".")
	runGit("commit", "-m", "feat: initial repo")

	// Insert > 500 events including large > 1 KB validation payloads so source.coverage == truncated.
	bigBlob := strings.Repeat("x", 4096)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := tx.Prepare(`INSERT INTO events(event_id, ts, seq, stream, subject_kind, subject_id, event_type, payload, actor) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 2; i <= 540; i++ {
		payload := fmt.Sprintf(`{"status":"passed","task_id":"T-1","candidate_sha":"%040d","blob":"%s"}`, i, bigBlob)
		if _, err := stmt.Exec(
			fmt.Sprintf("ev-%04d", i),
			fmt.Sprintf("2026-12-20T00:%02d:%02dZ", (i/60)%60, i%60),
			i,
			"broker",
			"task",
			"T-1",
			"validation.completed",
			payload,
			"agent-1",
		); err != nil {
			t.Fatal(err)
		}
	}
	stmt.Close()
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	return root, func() { _ = db.Close() }
}

func TestSceneSingleflightTruncatedCacheGzipAndDiskPersistence(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-truncated-cache")
	defer cleanup()

	prevDisk := manifold.DiskCacheEnabled()
	manifold.SetDiskCacheEnabled(true)
	defer manifold.SetDiskCacheEnabled(prevDisk)
	manifold.ResetCodebaseCaches()
	manifold.ResetWorkspaceInspectCaches()

	prov := &SQLiteProvider{Reader: sqliteadapter.New(root)}
	h1 := NewHandler(Options{
		Provider:        prov,
		EnableDiskCache: true,
	})

	// Fire concurrent requests across /api/scene/v1, /api/scene/v1/explorer, and /api/scene/v1/reentry-delta.
	paths := []string{
		"/api/scene/v1",
		"/api/scene/v1",
		"/api/scene/v1/explorer",
		"/api/scene/v1/reentry-delta",
		"/api/scene/v1",
	}
	var wg sync.WaitGroup
	errs := make(chan error, len(paths))
	for _, p := range paths {
		wg.Add(1)
		go func(target string) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, target, nil)
			req.Host = "127.0.0.1:3000"
			if target == "/api/scene/v1" {
				req.Header.Set("Accept-Encoding", "gzip")
			}
			rec := httptest.NewRecorder()
			h1.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				errs <- fmt.Errorf("GET %s status=%d body=%s", target, rec.Code, rec.Body.String())
				return
			}
			if target == "/api/scene/v1" {
				if rec.Header().Get("Content-Encoding") != "gzip" {
					errs <- fmt.Errorf("expected gzip Content-Encoding on %s, got %q", target, rec.Header().Get("Content-Encoding"))
					return
				}
				gz, gErr := gzip.NewReader(rec.Body)
				if gErr != nil {
					errs <- fmt.Errorf("gzip reader: %w", gErr)
					return
				}
				raw, rErr := io.ReadAll(gz)
				_ = gz.Close()
				if rErr != nil {
					errs <- fmt.Errorf("gzip read: %w", rErr)
					return
				}
				var sc scene.Scene
				if uErr := json.Unmarshal(raw, &sc); uErr != nil {
					errs <- fmt.Errorf("unmarshal scene: %w", uErr)
					return
				}
				if sc.Source.Coverage != scene.CoverageTruncated {
					errs <- fmt.Errorf("expected CoverageTruncated, got %q", sc.Source.Coverage)
					return
				}
				if len(sc.Events) > maxSceneInlineDefaultEvents {
					errs <- fmt.Errorf("expected bounded default events <= %d, got %d", maxSceneInlineDefaultEvents, len(sc.Events))
					return
				}
				for _, ev := range sc.Events {
					if ev.EventType == "validation.completed" {
						if trunc, _ := ev.Payload["_payload_truncated"].(bool); !trunc {
							errs <- fmt.Errorf("expected oversized validation.completed payload to be compacted")
							return
						}
					}
				}
			}
		}(p)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}

	// Verify scene_wire disk cache was written inside .decapod/data/darkmatter-cache/scene_wire.
	wireDir := filepath.Join(root, ".decapod", "data", "darkmatter-cache", "scene_wire")
	entries, err := os.ReadDir(wireDir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("expected persisted scene_wire cache entry in %s, err=%v count=%d", wireDir, err, len(entries))
	}

	// Simulate full process restart: fresh handler with empty RAM caches should serve from disk cache cleanly.
	h2 := NewHandler(Options{
		Provider:        prov,
		EnableDiskCache: true,
	})
	req2 := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
	req2.Host = "127.0.0.1:3000"
	req2.Header.Set("Accept-Encoding", "gzip")
	rec2 := httptest.NewRecorder()
	h2.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK || rec2.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("restarted handler expected 200 gzip, got %d enc=%q", rec2.Code, rec2.Header().Get("Content-Encoding"))
	}
	gz2, err := gzip.NewReader(rec2.Body)
	if err != nil {
		t.Fatalf("gzip reader on restarted handler: %v", err)
	}
	raw2, err := io.ReadAll(gz2)
	_ = gz2.Close()
	if err != nil {
		t.Fatalf("read restarted gzip body: %v", err)
	}
	var sc2 scene.Scene
	if err := json.Unmarshal(raw2, &sc2); err != nil || sc2.SchemaVersion != scene.SceneSchemaVersion {
		t.Fatalf("invalid scene from restarted disk cache: err=%v schema=%q", err, sc2.SchemaVersion)
	}
}

func TestReadOnlyModeZeroRepoCacheWrites(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-readonly-zero-writes")
	defer cleanup()

	prevDisk := manifold.DiskCacheEnabled()
	manifold.SetDiskCacheEnabled(false)
	defer manifold.SetDiskCacheEnabled(prevDisk)
	manifold.ResetCodebaseCaches()
	manifold.ResetWorkspaceInspectCaches()

	prov := &SQLiteProvider{Reader: sqliteadapter.New(root)}
	h := NewHandler(Options{
		Provider:        prov,
		EnableDiskCache: false,
	})

	for _, path := range []string{
		"/api/codebase/v1/history?limit=48",
		"/api/codebase/v1/mesh?rev=HEAD",
		"/api/codebase/v1/overlay?rev=HEAD",
		"/api/codebase/v1/metrics?rev=HEAD",
		"/api/codebase/v1/epochs",
		"/api/scene/v1",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Host = "127.0.0.1:3000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d (%s)", path, rec.Code, rec.Body.String())
		}
	}

	cacheDir := filepath.Join(root, ".decapod", "data", "darkmatter-cache")
	if _, err := os.Stat(cacheDir); !os.IsNotExist(err) {
		t.Fatalf("read-only mode must never create %s", cacheDir)
	}
}

func TestProjectionPrewarmer_PopulatesDiskCacheAndRespectsReadOnly(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-prewarmer")
	defer cleanup()

	prov := &SQLiteProvider{Reader: sqliteadapter.New(root)}

	// 1. Disabled/read-only mode: strict no-op.
	prevDisk := manifold.DiskCacheEnabled()
	manifold.SetDiskCacheEnabled(false)
	defer manifold.SetDiskCacheEnabled(prevDisk)
	stopDisabled := StartProjectionPrewarmer(context.Background(), prov, PrewarmerOptions{
		Enabled:      false,
		StartupDelay: time.Millisecond,
	})
	stopDisabled()
	if _, err := os.Stat(filepath.Join(root, ".decapod", "data", "darkmatter-cache")); !os.IsNotExist(err) {
		t.Fatalf("disabled prewarmer must not create disk cache directory")
	}

	// 2. Enabled local interactive mode: warms mesh, history, overlay, metrics onto disk.
	manifold.SetDiskCacheEnabled(true)
	manifold.ResetCodebaseCaches()
	warmedCh := make(chan string, 2)
	stop := StartProjectionPrewarmer(context.Background(), prov, PrewarmerOptions{
		Enabled:      true,
		StartupDelay: 5 * time.Millisecond,
		RepoYield:    5 * time.Millisecond,
		OnRepoWarmed: func(r string) {
			warmedCh <- r
		},
	})
	defer stop()

	select {
	case got := <-warmedCh:
		if got != root {
			t.Fatalf("expected warmed repo %q, got %q", root, got)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("timed out waiting for background prewarmer")
	}
	stop()

	cacheDir := filepath.Join(root, ".decapod", "data", "darkmatter-cache")
	for _, ns := range []string{"codebase_mesh", "codebase_history", "codebase_overlay", "codebase_metrics"} {
		entries, err := os.ReadDir(filepath.Join(cacheDir, ns))
		if err != nil || len(entries) == 0 {
			t.Fatalf("expected prewarmer to populate %s/%s, err=%v count=%d", cacheDir, ns, err, len(entries))
		}
	}
}
