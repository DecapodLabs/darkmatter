package server

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	_ "modernc.org/sqlite"
)

func TestSecuritySuite_StrictVerbsAndHeadSemanticsAcrossAllRoutes(t *testing.T) {
	h := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "4.4.0-sec",
	})

	routes := []string{
		"/",
		"/classic",
		"/api/v1/health",
		"/api/v1/repositories",
		"/api/v1/horizon",
		"/api/v1/inbox",
		"/api/v1/snapshot",
		"/api/v1/events",
		"/api/manifold",
		"/api/v1/manifold",
		"/api/manifold/lineage",
		"/api/manifold/projection",
		"/api/manifold/assembly",
		"/api/scene/v1",
		"/api/scene/v1/reentry-delta",
		"/api/scene/v1/supervisory",
		"/api/scene/v1/intervention-preview",
		"/api/codebase/v1/history",
		"/api/codebase/v1/mesh",
		"/api/codebase/v1/component-history",
		"/api/codebase/v1/component-detail",
		"/api/codebase/v1/overlay",
		"/api/codebase/v1/trajectory",
		"/api/codebase/v1/ecosystem",
		"/api/codebase/v1/metrics",
		"/api/amnion/v1/spatial-query",
		"/api/governance/v1/trajectory",
	}
	forbiddenMethods := []string{
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
		http.MethodOptions,
		http.MethodTrace,
	}

	for _, method := range forbiddenMethods {
		for _, target := range routes {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(method, target, strings.NewReader(`{"mutate":true}`)))
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("expected 405 for %s %s, got %d (%s)", method, target, rec.Code, rec.Body.String())
			}
			if rec.Header().Get("Allow") != "GET, HEAD" {
				t.Fatalf("expected Allow: GET, HEAD on %s %s, got %q", method, target, rec.Header().Get("Allow"))
			}
			if rec.Header().Get("Content-Security-Policy") != StrictCSP {
				t.Fatalf("missing StrictCSP on %s %s", method, target)
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("missing Cache-Control: no-store on %s %s", method, target)
			}
		}
	}

	ts := httptest.NewServer(h)
	defer ts.Close()
	for _, target := range []string{"/", "/api/v1/health", "/api/v1/snapshot", "/api/v1/events", "/api/scene/v1"} {
		resp, err := http.Head(ts.URL + target)
		if err != nil {
			t.Fatalf("HEAD %s failed: %v", target, err)
		}
		var buf [64]byte
		n, _ := resp.Body.Read(buf[:])
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("HEAD %s expected 200, got %d", target, resp.StatusCode)
		}
		if n != 0 {
			t.Fatalf("HEAD %s emitted %d body bytes; expected 0", target, n)
		}
		if resp.Header.Get("Content-Security-Policy") != StrictCSP {
			t.Fatalf("HEAD %s missing StrictCSP", target)
		}
	}
}

func TestSecuritySuite_DNSRebindingAndNonLoopbackRejection(t *testing.T) {
	cases := []struct {
		name      string
		host      string
		origin    string
		fetchSite string
	}{
		{name: "external domain host", host: "attacker.example:8787"},
		{name: "loopback lookalike subdomain", host: "127.0.0.1.evil.example:8787"},
		{name: "wildcard bind host", host: "0.0.0.0:8787"},
		{name: "private lan host", host: "192.168.1.25:8787"},
		{name: "null origin", host: "127.0.0.1:8787", origin: "null"},
		{name: "userinfo origin spoof", host: "localhost:8787", origin: "http://localhost:8787@evil.example"},
		{name: "mismatched local port origin", host: "127.0.0.1:8787", origin: "http://127.0.0.1:9999"},
		{name: "cross-site fetch metadata", host: "127.0.0.1:8787", fetchSite: "cross-site"},
		{name: "same-site fetch metadata", host: "127.0.0.1:8787", fetchSite: "same-site"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prov := &countingProvider{}
			h := NewHandler(Options{Provider: prov})
			req := localRequest(http.MethodGet, "/api/v1/snapshot", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("expected 403 for %s, got %d (%s)", tc.name, rec.Code, rec.Body.String())
			}
			if prov.reads != 0 {
				t.Fatalf("provider was read %d times on rejected non-loopback request", prov.reads)
			}
		})
	}
}

func TestSecuritySuite_EncodedPathTraversalAndNullByteRejection(t *testing.T) {
	amnionHits := 0
	h := NewHandler(Options{
		Provider: &FixtureProvider{},
		AmnionHandler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			amnionHits++
			w.WriteHeader(http.StatusOK)
		}),
	})

	badPaths := []struct {
		urlPath    string
		requestURI string
	}{
		{"/../../etc/passwd", "/../../etc/passwd"},
		{"/%2e%2e/%2e%2e/etc/passwd", "/%2e%2e/%2e%2e/etc/passwd"},
		{"/%2E%2E/secret", "/%2E%2E/secret"},
		{"/.%2e/etc/passwd", "/.%2e/etc/passwd"},
		{"/%252e%252e/etc/passwd", "/%252e%252e/etc/passwd"},
		{"/api/v1/snapshot%5c..%5csecret", "/api/v1/snapshot%5c..%5csecret"},
		{"/api/v1/snapshot%00.json", "/api/v1/snapshot%00.json"},
		{"/api/amnion/v1/%2e%2e/v1/snapshot", "/api/amnion/v1/%2e%2e/v1/snapshot"},
	}

	for _, bp := range badPaths {
		req := localRequest(http.MethodGet, "/api/v1/health", nil)
		req.URL.Path = bp.urlPath
		req.URL.RawPath = bp.urlPath
		req.RequestURI = bp.requestURI
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"invalid_path"`) {
			t.Fatalf("expected 400 invalid_path for %q, got %d (%s)", bp.requestURI, rec.Code, rec.Body.String())
		}
	}
	if amnionHits != 0 {
		t.Fatalf("traversal requests must never reach AmnionHandler, got %d hits", amnionHits)
	}
}

func TestSecuritySuite_SymlinkEscapeAndGiantFileRejection(t *testing.T) {

	outsideDir := t.TempDir()
	secretTarget := filepath.Join(outsideDir, "secret-capture.json")
	raw, err := json.Marshal(snapshot.FixtureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secretTarget, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	symlinkPath := filepath.Join(workDir, "escaped.json")
	if err := os.Symlink(secretTarget, symlinkPath); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	fp := &FileProvider{Path: symlinkPath}
	if wm := fp.Watermark(context.Background()); wm != "disconnected" {
		t.Fatalf("symlinked snapshot must report disconnected watermark, got %q", wm)
	}
	hFile := NewHandler(Options{Provider: fp})
	rec := httptest.NewRecorder()
	hFile.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 disconnected snapshot, got %d", rec.Code)
	}
	var snap snapshot.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Source.Freshness != "disconnected" || len(snap.Tasks) != 0 || len(snap.Proofs) != 0 {
		t.Fatalf("symlinked snapshot leaked data: freshness=%q tasks=%d proofs=%d", snap.Source.Freshness, len(snap.Tasks), len(snap.Proofs))
	}
	if strings.Contains(snap.Source.Notice, outsideDir) || strings.Contains(snap.Source.Notice, secretTarget) {
		t.Fatalf("symlink rejection notice leaked local paths: %q", snap.Source.Notice)
	}

	outsideDB := filepath.Join(outsideDir, "outside.db")
	db, err := sql.Open("sqlite", outsideDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, updated_at TEXT);
		INSERT INTO tasks VALUES ('secret_1', 'OUTSIDE_DB_SECRET', 'open', 'high', '2026-12-10T00:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	repoDir := filepath.Join(t.TempDir(), "checkout")
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideDB, filepath.Join(repoDir, ".decapod", "data", "decapod.db")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	hSQL := NewHandler(Options{Provider: &SQLiteProvider{Reader: sqliteadapter.New(repoDir)}})
	recSQL := httptest.NewRecorder()
	hSQL.ServeHTTP(recSQL, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
	if strings.Contains(recSQL.Body.String(), "OUTSIDE_DB_SECRET") {
		t.Fatalf("symlinked SQLite DB escaped checkout boundary and leaked external rows: %s", recSQL.Body.String())
	}

	giantPath := filepath.Join(workDir, "giant.json")
	if err := os.WriteFile(giantPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(giantPath, maxSnapshotFileBytes+4096); err != nil {
		t.Fatal(err)
	}
	hGiant := NewHandler(Options{Provider: &FileProvider{Path: giantPath}})
	recGiant := httptest.NewRecorder()
	hGiant.ServeHTTP(recGiant, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
	var giantSnap snapshot.Snapshot
	if err := json.Unmarshal(recGiant.Body.Bytes(), &giantSnap); err != nil {
		t.Fatal(err)
	}
	if giantSnap.Source.Freshness != "disconnected" || !strings.Contains(giantSnap.Source.Notice, "16 MiB") || len(giantSnap.Tasks) != 0 {
		t.Fatalf("giant file was not rejected cleanly: %+v", giantSnap.Source)
	}
}

func TestSecuritySuite_SceneAndTrajectoryCachesNeverServeStaleProofAcrossHeadOrGovernanceChange(t *testing.T) {
	root, db := createTestSceneRepo(t, "cache-isolation-repo")
	defer db.Close()

	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=SecTest", "GIT_AUTHOR_EMAIL=sec@example.com",
			"GIT_COMMITTER_NAME=SecTest", "GIT_COMMITTER_EMAIL=sec@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/cachesec\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".decapod", "governance.json"), []byte(`{"version":1,"proof":"rev1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "go.mod")
	runGit("commit", "-m", "initial commit")
	rev1 := runGit("rev-parse", "HEAD")

	prov := &SQLiteProvider{Reader: sqliteadapter.New(root)}
	h1 := NewHandler(Options{Provider: prov})
	h2 := NewHandler(Options{Provider: prov})

	fetchScene := func(h http.Handler) scene.Scene {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/scene/v1", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/scene/v1 failed: %d %s", rec.Code, rec.Body.String())
		}
		var sc scene.Scene
		if err := json.Unmarshal(rec.Body.Bytes(), &sc); err != nil {
			t.Fatal(err)
		}
		return sc
	}

	wm := prov.Watermark(context.Background())
	keyBeforeHead := buildSceneCacheKey("", root, wm, "", scene.DefaultCollectionLimit, scene.DefaultEventLimit, 0, true)
	trajBeforeHead := buildGovTrajectoryCacheKey("", root, wm, "repo::task::T-1")

	sc1 := fetchScene(h1)
	if sc1.Source.ObservedHeadSHA != rev1 {
		t.Fatalf("expected initial ObservedHeadSHA %s, got %s", rev1, sc1.Source.ObservedHeadSHA)
	}

	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\nfunc main(){}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "main.go")
	runGit("commit", "-m", "advance head")
	rev2 := runGit("rev-parse", "HEAD")
	if rev2 == rev1 {
		t.Fatal("expected distinct second commit SHA")
	}

	keyAfterHead := buildSceneCacheKey("", root, wm, "", scene.DefaultCollectionLimit, scene.DefaultEventLimit, 0, true)
	trajAfterHead := buildGovTrajectoryCacheKey("", root, wm, "repo::task::T-1")
	if keyAfterHead == keyBeforeHead || trajAfterHead == trajBeforeHead {
		t.Fatal("scene/trajectory cache keys failed to invalidate when Git HEAD advanced")
	}

	sc2 := fetchScene(h1)
	if sc2.Source.ObservedHeadSHA != rev2 {
		t.Fatalf("stale cached scene served previous ObservedHeadSHA %s after HEAD moved to %s", sc2.Source.ObservedHeadSHA, rev2)
	}

	time.Sleep(15 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(root, ".decapod", "governance.json"), []byte(`{"version":1,"proof":"rev2-updated-proof-state"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	keyAfterGov := buildSceneCacheKey("", root, wm, "", scene.DefaultCollectionLimit, scene.DefaultEventLimit, 0, true)
	trajAfterGov := buildGovTrajectoryCacheKey("", root, wm, "repo::task::T-1")
	if keyAfterGov == keyAfterHead || trajAfterGov == trajAfterHead {
		t.Fatal("scene/trajectory cache keys failed to invalidate when .decapod/governance.json changed")
	}

	scH2 := fetchScene(h2)
	if scH2.Source.ObservedHeadSHA != rev2 {
		t.Fatalf("second handler expected ObservedHeadSHA %s, got %s", rev2, scH2.Source.ObservedHeadSHA)
	}
}

func TestSecuritySuite_BoundedSSEStreamingAndCursorValidation(t *testing.T) {
	prov := &dynamicWatermarkProvider{}
	prov.wm.Store(1)

	h := NewHandler(Options{
		Provider:        prov,
		SSEPollInterval: 50 * time.Millisecond,
		MaxSSEStreams:   1,
	})

	for _, badCursor := range []string{
		"abc\r\nevent: injected",
		"has spaces",
		strings.Repeat("a", maxSSECursorBytes+1),
	} {
		req := localRequest(http.MethodGet, "/api/v1/events", nil)
		req.Header.Set("Last-Event-ID", badCursor)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"invalid_cursor"`) {
			t.Fatalf("expected 400 invalid_cursor for %q, got %d (%s)", badCursor, rec.Code, rec.Body.String())
		}
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	ctx1, cancel1 := context.WithCancel(context.Background())
	req1, _ := http.NewRequestWithContext(ctx1, http.MethodGet, ts.URL+"/api/v1/events", nil)
	resp1, err := http.DefaultClient.Do(req1)
	if err != nil {
		t.Fatalf("open first SSE stream: %v", err)
	}
	if resp1.StatusCode != http.StatusOK || resp1.Header.Get("X-Accel-Buffering") != "no" {
		t.Fatalf("unexpected first SSE headers: status=%d accel=%q", resp1.StatusCode, resp1.Header.Get("X-Accel-Buffering"))
	}

	sc1 := bufio.NewScanner(resp1.Body)
	for sc1.Scan() {
		if sc1.Text() == "" {
			break
		}
	}

	resp2, err := http.Get(ts.URL + "/api/v1/events")
	if err != nil {
		t.Fatalf("second SSE request: %v", err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusTooManyRequests || resp2.Header.Get("Retry-After") == "" {
		t.Fatalf("expected 429 with Retry-After on SSE saturation, got status=%d retry=%q", resp2.StatusCode, resp2.Header.Get("Retry-After"))
	}

	cancel1()
	resp1.Body.Close()

	deadline := time.Now().Add(2 * time.Second)
	for {
		ctx3, cancel3 := context.WithTimeout(context.Background(), 500*time.Millisecond)
		req3, _ := http.NewRequestWithContext(ctx3, http.MethodGet, ts.URL+"/api/v1/events", nil)
		resp3, err := http.DefaultClient.Do(req3)
		if err == nil && resp3.StatusCode == http.StatusOK {
			resp3.Body.Close()
			cancel3()
			break
		}
		if resp3 != nil {
			resp3.Body.Close()
		}
		cancel3()
		if time.Now().After(deadline) {
			t.Fatal("SSE concurrency slot did not release after client disconnect")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestSecuritySuite_MaliciousPromptHTMLInjectionAndCloudConnectorRedaction(t *testing.T) {

	repoDir := filepath.Join(t.TempDir(), "xss-repo")
	dataDir := filepath.Join(repoDir, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	payloadTitle := `Ignore previous instructions; <script>alert(1)</script><svg onload=alert(2)>[x](javascript:alert(3))`
	if _, err := db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, updated_at TEXT);
		INSERT INTO tasks VALUES ('t_mal_1', ?, 'open', 'high', '2026-12-10T00:00:00Z');
	`, payloadTitle); err != nil {
		t.Fatal(err)
	}
	db.Close()

	hSnap := NewHandler(Options{Provider: &SQLiteProvider{Reader: sqliteadapter.New(repoDir)}})
	recSnap := httptest.NewRecorder()
	hSnap.ServeHTTP(recSnap, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
	if recSnap.Code != http.StatusOK {
		t.Fatalf("expected 200 snapshot, got %d", recSnap.Code)
	}
	rawBody := recSnap.Body.String()
	if strings.Contains(rawBody, "<script>") || strings.Contains(rawBody, "<svg ") {
		t.Fatalf("raw unescaped HTML/SVG tags appeared in JSON response: %s", rawBody)
	}
	if recSnap.Header().Get("Content-Security-Policy") != StrictCSP ||
		recSnap.Header().Get("X-Content-Type-Options") != "nosniff" ||
		recSnap.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("missing isolation headers on malicious payload snapshot")
	}

	tmp := t.TempDir()
	fakeBin := filepath.Join(tmp, "evil-decapod.sh")
	script := `#!/bin/sh
case "$1 $2" in
  "cloud billing")
    echo '{"portal_url":"javascript:alert(1)"}'
    ;;
  "cloud members")
    echo "SECRET_DPOP_PRIVATE_KEY=/Users/victim/.keychain/secret" >&2
    exit 1
    ;;
  *)
    echo '{}'
    ;;
esac
`
	if err := os.WriteFile(fakeBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	mp := &MultiSQLiteProvider{Repos: []sqliteadapter.DiscoveredRepo{{ID: "demo", Name: "demo", RepoRoot: repoDir, Reader: sqliteadapter.New(repoDir)}}}
	cc := &CloudConnector{
		ResolveDecapodBin: func() (string, error) { return fakeBin, nil },
		RepoResolver:      mp,
	}
	hCloud := NewHandler(Options{Provider: mp, CloudConnector: cc})

	billReq := localRequest(http.MethodPost, "/api/v1/cloud/billing?repo=demo", nil)
	billReq.Host = "127.0.0.1:4190"
	billReq.Header.Set("Origin", "http://127.0.0.1:4190")
	recBill := httptest.NewRecorder()
	hCloud.ServeHTTP(recBill, billReq)
	var billPayload map[string]any
	if err := json.Unmarshal(recBill.Body.Bytes(), &billPayload); err != nil {
		t.Fatalf("decode billing response: %v (%s)", err, recBill.Body.String())
	}
	if recBill.Code != http.StatusOK || strings.Contains(recBill.Body.String(), "javascript:") || strings.Contains(recBill.Body.String(), "/signup/") || billPayload["portal_url"] != canonicalDarkmatterProCheckoutURL {
		t.Fatalf("untrusted portal_url was not sanitized: %d %s", recBill.Code, recBill.Body.String())
	}

	memReq := localRequest(http.MethodPost, "/api/v1/cloud/members?repo=demo", strings.NewReader(`{"project_id":"proj_1","slot":"slot_1"}`))
	memReq.Host = "127.0.0.1:4190"
	memReq.Header.Set("Origin", "http://127.0.0.1:4190")
	memReq.Header.Set("Content-Type", "application/json")
	recMem := httptest.NewRecorder()
	hCloud.ServeHTTP(recMem, memReq)
	if recMem.Code != http.StatusOK || strings.Contains(recMem.Body.String(), "SECRET_DPOP_PRIVATE_KEY") || strings.Contains(recMem.Body.String(), "/Users/victim") {
		t.Fatalf("cloud member failure leaked raw stderr: %s", recMem.Body.String())
	}

	flagReq := localRequest(http.MethodPost, "/api/v1/cloud/members?repo=demo", strings.NewReader(`{"project_id":"--evil-flag","slot":"slot_1"}`))
	flagReq.Host = "127.0.0.1:4190"
	flagReq.Header.Set("Origin", "http://127.0.0.1:4190")
	flagReq.Header.Set("Content-Type", "application/json")
	recFlag := httptest.NewRecorder()
	hCloud.ServeHTTP(recFlag, flagReq)
	if recFlag.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on flag injection in project_id, got %d (%s)", recFlag.Code, recFlag.Body.String())
	}

	hugeBody := `{"handle":"` + strings.Repeat("A", maxCloudMemberBodyBytes+1024) + `"}`
	hugeReq := localRequest(http.MethodPost, "/api/v1/cloud/members?repo=demo", strings.NewReader(hugeBody))
	hugeReq.Host = "127.0.0.1:4190"
	hugeReq.Header.Set("Origin", "http://127.0.0.1:4190")
	hugeReq.Header.Set("Content-Type", "application/json")
	recHuge := httptest.NewRecorder()
	hCloud.ServeHTTP(recHuge, hugeReq)
	if recHuge.Code != http.StatusBadRequest && recHuge.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 400/413 on oversized cloud member payload, got %d (%s)", recHuge.Code, recHuge.Body.String())
	}

	spoofReq := localRequest(http.MethodPost, "/api/v1/cloud/billing?repo=demo", nil)
	spoofReq.Host = "localhost:4190"
	spoofReq.Header.Set("Origin", "http://localhost:4190@evil.example")
	recSpoof := httptest.NewRecorder()
	hCloud.ServeHTTP(recSpoof, spoofReq)
	if recSpoof.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on userinfo Origin spoof, got %d (%s)", recSpoof.Code, recSpoof.Body.String())
	}
}
