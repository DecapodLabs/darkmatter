package server

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	_ "modernc.org/sqlite"
)

func localRequest(method, path string, body io.Reader) *http.Request {
	return httptest.NewRequest(method, "http://127.0.0.1"+path, body)
}

func TestObservationHealthReportsInteractionStartup(t *testing.T) {
	interaction := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	for _, tt := range []struct {
		name        string
		handler     http.Handler
		startupFail bool
	}{
		{name: "disabled"},
		{name: "startup unavailable", startupFail: true},
		{name: "mounted", handler: interaction},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(Options{
				Provider:                 &FixtureProvider{},
				AmnionHandler:            tt.handler,
				AmnionStartupUnavailable: tt.startupFail,
			})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/health", nil))
			var health struct {
				ReadOnly                 bool  `json:"read_only"`
				AmnionEnabled            bool  `json:"amnion_enabled"`
				AmnionStartupUnavailable *bool `json:"amnion_startup_unavailable"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || !health.ReadOnly || health.AmnionEnabled != (tt.handler != nil) ||
				health.AmnionStartupUnavailable == nil || *health.AmnionStartupUnavailable != tt.startupFail {
				t.Fatalf("unexpected health response %d: %s", rec.Code, rec.Body.String())
			}

			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/amnion/v1/session", nil))
			want := http.StatusNotFound
			if tt.handler != nil {
				want = http.StatusNoContent
			}
			if rec.Code != want {
				t.Fatalf("session response = %d, want %d", rec.Code, want)
			}
		})
	}
}

type countingProvider struct {
	FixtureProvider
	reads int
}

func (p *countingProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	p.reads++
	return p.FixtureProvider.ReadSnapshot(ctx)
}

func TestLocalObservationChecksRequestBeforeReading(t *testing.T) {
	for _, tt := range []struct {
		name, host, origin, fetchSite string
		want                          int
	}{
		{name: "local client", host: "127.0.0.1:3000", want: http.StatusOK},
		{name: "same origin", host: "localhost:3000", origin: "http://localhost:3000", fetchSite: "same-origin", want: http.StatusOK},
		{name: "IPv6", host: "[::1]:3000", origin: "http://[::1]:3000", want: http.StatusOK},
		{name: "nonlocal host", host: "example.test", want: http.StatusForbidden},
		{name: "missing host", want: http.StatusForbidden},
		{name: "nonlocal origin", host: "127.0.0.1:3000", origin: "https://example.test", want: http.StatusForbidden},
		{name: "different local origin", host: "127.0.0.1:3000", origin: "http://127.0.0.1:3001", want: http.StatusForbidden},
		{name: "browser cross site", host: "127.0.0.1:3000", fetchSite: "cross-site", want: http.StatusForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			provider := &countingProvider{}
			h := NewHandler(Options{Provider: provider})
			req := localRequest(http.MethodGet, "/api/v1/snapshot", nil)
			req.Host = tt.host
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tt.fetchSite)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
			if tt.want == http.StatusForbidden && (provider.reads != 0 || !strings.Contains(rec.Body.String(), "local_request_required")) {
				t.Fatalf("unexpected rejected request: reads=%d, body=%s", provider.reads, rec.Body.String())
			}
		})
	}
}

func TestServerRejectsMutatingVerbsAndEnforcesCSP(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}, Version: "1.0.0-test"})

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		for _, target := range []string{"/", "/api/v1/snapshot", "/api/v1/capsules", "/api/v1/health", "/api/v1/horizon", "/api/v1/repositories", "/api/manifold", "/api/manifold/lineage", "/api/manifold/projection", "/api/manifold/assembly"} {
			req := localRequest(method, target, strings.NewReader(`{}`))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("expected 405 for %s %s, got %d", method, target, rec.Code)
			}
			if rec.Header().Get("Allow") != "GET, HEAD" {
				t.Fatalf("expected Allow: GET, HEAD, got %q", rec.Header().Get("Allow"))
			}
			if rec.Header().Get("Content-Security-Policy") != StrictCSP {
				t.Fatalf("missing strict CSP on %s %s", method, target)
			}
		}
	}

	req := localRequest(http.MethodGet, "/..%2f..%2fetc/passwd", nil)
	req.RequestURI = "/../../etc/passwd"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on path traversal, got %d", rec.Code)
	}

	for _, asset := range []string{"/", "/darkmatter-ui.js", "/darkmatter-ui.css", "/amnion-ui.js", "/standalone.js", "/standalone.css"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(http.MethodGet, asset, nil))
		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Fatalf("expected embedded asset %s 200 non-empty, got %d (%d bytes)", asset, rec.Code, rec.Body.Len())
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Fatalf("missing security headers on %s", asset)
		}
	}
}

func TestServerFixtureDisconnectedAndFileModes(t *testing.T) {

	hFix := NewHandler(Options{Provider: &FixtureProvider{}})
	rec := httptest.NewRecorder()
	hFix.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected fixture snapshot response: code=%d cc=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	var snap snapshot.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if err := snap.Validate(); err != nil || snap.Source.Mode != "fixture" {
		t.Fatalf("invalid fixture snapshot: %v %+v", err, snap.Source)
	}

	hDisc := NewHandler(Options{Provider: nil})
	recDisc := httptest.NewRecorder()
	hDisc.ServeHTTP(recDisc, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
	var disc snapshot.Snapshot
	if err := json.Unmarshal(recDisc.Body.Bytes(), &disc); err != nil || disc.Source.Mode != "disconnected" {
		t.Fatalf("expected disconnected snapshot, got err=%v source=%+v", err, disc.Source)
	}

	tmpFile := filepath.Join(t.TempDir(), "snap.json")
	raw, _ := json.Marshal(snapshot.FixtureSnapshot())
	if err := os.WriteFile(tmpFile, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	hFile := NewHandler(Options{Provider: &FileProvider{Path: tmpFile}})
	recFile := httptest.NewRecorder()
	hFile.ServeHTTP(recFile, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
	var fileSnap snapshot.Snapshot
	if err := json.Unmarshal(recFile.Body.Bytes(), &fileSnap); err != nil || len(fileSnap.Tasks) == 0 {
		t.Fatalf("expected file snapshot tasks, got err=%v count=%d", err, len(fileSnap.Tasks))
	}
}

func TestFileSnapshotRejectsIncompatibleVersionAndRecovers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.json")
	handler := NewHandler(Options{Provider: &FileProvider{Path: path}})
	sample := snapshot.FixtureSnapshot()
	for _, version := range []string{snapshot.SchemaVersion, "darkmatter.snapshot.v2", ""} {
		sample.SchemaVersion = version
		raw, err := json.Marshal(sample)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("snapshot file %q returned %d, cache control %q", version, rec.Code, rec.Header().Get("Cache-Control"))
		}
		var observed snapshot.Snapshot
		if err := json.Unmarshal(rec.Body.Bytes(), &observed); err != nil {
			t.Fatal(err)
		}
		if err := observed.Validate(); err != nil {
			t.Fatal(err)
		}
		if version == "darkmatter.snapshot.v2" {
			if observed.Source.Freshness != "disconnected" || !strings.Contains(observed.Source.Notice, "Unsupported snapshot schema version.") {
				t.Fatalf("incompatible file did not report disconnection: %+v", observed.Source)
			}
			if observed.Source.HeadSHA != "" || observed.Summary.TasksTotal != 0 || len(observed.Proofs) != 0 || len(observed.GravityWells) != 0 {
				t.Fatal("incompatible file exposed source provenance or claims")
			}
		} else if observed.Source.Freshness != "fixture" || len(observed.Tasks) != len(sample.Tasks) {
			t.Fatalf("supported schema %q did not restore the fixture", version)
		}
	}
}

func TestFileSnapshotBoundsReplayAndRecovers(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "snapshot.json")
	provider := &FileProvider{Path: path}
	handler := NewHandler(Options{Provider: provider})
	observe := func() snapshot.Snapshot {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
		var observed snapshot.Snapshot
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &observed) != nil {
			t.Fatalf("expected snapshot response, got %d: %s", rec.Code, rec.Body.String())
		}
		return observed
	}
	capture := snapshot.FixtureSnapshot()
	capture.Source.Freshness = "live"
	capture.Summary.EventCount = 2001
	capture.Summary.EventCountIsLowerBound = true

	capture.Summary.TasksTotal = 0
	raw, err := json.Marshal(capture)
	if err != nil {
		t.Fatal(err)
	}
	assertReplay := func() {
		t.Helper()
		observed := observe()
		if !observed.Source.Replayed || observed.Source.Freshness != "stale" ||
			observed.Source.CapturedFreshness != "live" || observed.Source.Watermark != capture.Source.Watermark ||
			len(observed.Proofs) != len(capture.Proofs) {
			t.Fatalf("stable capture lost replay provenance: %+v", observed.Source)
		}
		if observed.Summary.EventCount != 2001 || !observed.Summary.EventCountIsLowerBound || observed.Window == nil ||
			observed.Window.TotalEvents != 2001 || !observed.Window.TotalEventsIsLowerBound {
			t.Fatalf("replay lost the event count qualification: summary=%+v window=%+v", observed.Summary, observed.Window)
		}
		rows, err := collectRepositorySummaries(context.Background(), provider)
		if err != nil || len(rows) != 1 || rows[0].EventCount != 2001 || !rows[0].EventCountIsLowerBound {
			t.Fatalf("repository summary lost the captured event count qualification: rows=%+v err=%v", rows, err)
		}
	}
	assertDisconnected := func(reason string) {
		t.Helper()
		observed := observe()
		if observed.Source.Freshness != "disconnected" || !strings.Contains(observed.Source.Notice, reason) ||
			strings.Contains(observed.Source.Notice, root) || len(observed.Proofs) != 0 || len(observed.Tasks) != 0 {
			t.Fatalf("unavailable capture exposed data: %+v", observed.Source)
		}
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	assertDisconnected("regular JSON file")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	assertReplay()
	if err := os.Truncate(path, maxSnapshotFileBytes+1); err != nil {
		t.Fatal(err)
	}
	if provider.Watermark(context.Background()) != "disconnected" {
		t.Fatal("oversized capture supplied a watermark")
	}
	assertDisconnected("16 MiB replay limit")
	if err := os.WriteFile(path, raw[:len(raw)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	assertDisconnected("malformed")
	next := filepath.Join(root, "next.json")
	if err := os.WriteFile(next, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(next, path); err != nil {
		t.Fatal(err)
	}
	assertReplay()
}

func TestStructuralErrorsUsePublicMessages(t *testing.T) {
	repo := t.TempDir()
	h := NewHandler(Options{Provider: &SQLiteProvider{Reader: sqliteadapter.New(repo)}})
	for _, tt := range []struct {
		path, code, message string
	}{
		{"/api/manifold", "manifold_error", "Unable to observe Git history for the selected repository and revision."},
		{"/api/manifold/lineage?component=internal/core", "lineage_error", "Unable to observe lineage for the selected component and revision."},
		{"/api/manifold/projection", "projection_error", "Unable to build the requested structural projection."},
	} {
		t.Run(tt.code, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(http.MethodGet, tt.path, nil))
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" ||
				body["error"] != tt.code || body["message"] != tt.message || len(body) != 2 {
				t.Fatalf("unexpected failure response: status=%d, body=%v", rec.Code, body)
			}
		})
	}
}

type dynamicWatermarkProvider struct {
	wm atomic.Int64
}

func (d *dynamicWatermarkProvider) Mode() string { return "local_sqlite" }
func (d *dynamicWatermarkProvider) Watermark(context.Context) string {
	return "wm-" + string(rune('0'+d.wm.Load()))
}
func (d *dynamicWatermarkProvider) ReadSnapshot(context.Context) (snapshot.Snapshot, error) {
	return snapshot.FixtureSnapshot(), nil
}

func TestServerSSEEmitsSnapshotChangedOnWatermarkAdvance(t *testing.T) {
	prov := &dynamicWatermarkProvider{}
	prov.wm.Store(1)
	ts := httptest.NewServer(NewHandler(Options{
		Provider:        prov,
		SSEPollInterval: 20 * time.Millisecond,
	}))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/v1/events", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("open SSE: %v", err)
	}
	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	gotConnected := false
	gotChanged := false

	go func() {
		time.Sleep(50 * time.Millisecond)
		prov.wm.Store(2)
	}()

	for scanner.Scan() {
		line := scanner.Text()
		if line == "event: connected" {
			gotConnected = true
		}
		if line == "event: snapshot_changed" {
			gotChanged = true
			break
		}
	}
	if !gotConnected || !gotChanged {
		t.Fatalf("expected SSE connected and snapshot_changed events, got connected=%v changed=%v", gotConnected, gotChanged)
	}
}

func TestMultiRepositoryNotificationWatermarkUsesOnlyRequestedScope(t *testing.T) {
	provider := &MultiSQLiteProvider{
		Repos: []sqliteadapter.DiscoveredRepo{
			{ID: "alpha", Reader: sqliteadapter.New(t.TempDir())},
			{ID: "beta", Reader: sqliteadapter.New(t.TempDir())},
		},
		DefaultRepo: "beta",
	}
	for repoID, want := range map[string]string{
		"": "beta:disconnected", "default": "beta:disconnected", "alpha": "alpha:disconnected",
	} {
		got, found := provider.RepositoryWatermark(context.Background(), repoID)
		if !found || got != want {
			t.Errorf("repo %q expected watermark %q, got %q (found %t)", repoID, want, got, found)
		}
	}
	if got, found := provider.RepositoryWatermark(context.Background(), "missing"); found || got != "" {
		t.Errorf("unknown checkout returned watermark %q (found %t)", got, found)
	}
}

func TestSnapshotNotificationCursorIsScopedAndCannotResumeAnOlderWatermark(t *testing.T) {
	type notice struct {
		Watermark    string `json:"watermark"`
		CursorStatus string `json:"cursor_status"`
		ReadOnly     bool   `json:"read_only"`
	}
	connect := func(base, repo, lastID string) (string, notice) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/events?repo="+repo, nil)
		if err != nil {
			t.Fatal(err)
		}
		if lastID != "" {
			req.Header.Set("Last-Event-ID", lastID)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected notification response: %v", resp.Status)
		}
		var id, event string
		var data notice
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() && scanner.Text() != "" {
			line := scanner.Text()
			switch {
			case strings.HasPrefix(line, "id: "):
				id = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "event: "):
				event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &data); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		if len(id) != 64 || event != "connected" || !data.ReadOnly {
			t.Fatalf("expected an opaque connected cursor, got id=%q, event=%q, data=%+v", id, event, data)
		}
		return id, data
	}

	p := &dynamicWatermarkProvider{}
	p.wm.Store(1)
	server := httptest.NewServer(NewHandler(Options{Provider: p}))
	defer server.Close()
	id, initial := connect(server.URL, "", "")
	if initial.CursorStatus != "" {
		t.Fatalf("initial read had cursor status: %+v", initial)
	}
	sameID, same := connect(server.URL, "", id)
	if sameID != id || same.CursorStatus != "current" || same.Watermark != initial.Watermark {
		t.Fatalf("matching cursor did not describe the current watermark: %+v", same)
	}
	p.wm.Store(2)
	replacement := httptest.NewServer(NewHandler(Options{Provider: p}))
	defer replacement.Close()
	newID, advanced := connect(replacement.URL, "", id)
	if newID == id || advanced.CursorStatus != "superseded" || advanced.Watermark == initial.Watermark {
		t.Fatalf("older cursor did not qualify the fresh connection: %+v", advanced)
	}

	scoped := httptest.NewServer(NewHandler(Options{Provider: &MultiSQLiteProvider{
		Repos: []sqliteadapter.DiscoveredRepo{
			{ID: "alpha", Reader: sqliteadapter.New(t.TempDir())},
			{ID: "beta", Reader: sqliteadapter.New(t.TempDir())},
		},
	}}))
	defer scoped.Close()
	alphaID, _ := connect(scoped.URL, "alpha", "")
	betaID, foreign := connect(scoped.URL, "beta", alphaID)
	if betaID == alphaID || foreign.CursorStatus != "superseded" || foreign.Watermark != "beta:disconnected" {
		t.Fatalf("cross-repository cursor retained foreign scope: %+v", foreign)
	}
}

func TestServerMultiRepoRepositoriesAndSnapshotSelection(t *testing.T) {
	scanRoot := t.TempDir()
	for _, name := range []string{"repo-alpha", "repo-beta"} {
		dir := filepath.Join(scanRoot, name, ".decapod", "data")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", filepath.Join(dir, "decapod.db"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`
			CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, updated_at TEXT);
			INSERT INTO tasks VALUES ('t1', '` + name + ` task', 'open', 'high', '2026-12-04T00:00:00Z');
		`); err != nil {
			t.Fatal(err)
		}
		db.Close()
	}

	h := NewHandler(Options{
		Provider: &MultiSQLiteProvider{ScanDirs: []string{scanRoot}},
	})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/repositories", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/repositories, got %d", rec.Code)
	}
	var listResp struct {
		Repositories []snapshot.RepositorySummary `json:"repositories"`
		ReadOnly     bool                         `json:"read_only"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if !listResp.ReadOnly || len(listResp.Repositories) != 2 {
		t.Fatalf("expected 2 read-only repositories, got %+v", listResp)
	}

	var betaID string
	for _, repo := range listResp.Repositories {
		if repo.Name == "repo-beta" {
			betaID = repo.ID
		}
	}
	if betaID == "" {
		t.Fatal("repo-beta missing from discovery")
	}
	recBeta := httptest.NewRecorder()
	h.ServeHTTP(recBeta, localRequest(http.MethodGet, "/api/v1/snapshot?repo="+betaID, nil))
	if recBeta.Code != http.StatusOK {
		t.Fatalf("expected 200 on repo-beta snapshot, got %d", recBeta.Code)
	}
	var betaSnap snapshot.Snapshot
	if err := json.Unmarshal(recBeta.Body.Bytes(), &betaSnap); err != nil {
		t.Fatal(err)
	}
	if len(betaSnap.Tasks) != 1 || betaSnap.Tasks[0].Title != "repo-beta task" {
		t.Fatalf("expected isolated repo-beta task, got %+v", betaSnap.Tasks)
	}

	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, localRequest(http.MethodGet, "/api/v1/snapshot?repo=../etc", nil))
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on traversal repo param, got %d", recBad.Code)
	}
	recMiss := httptest.NewRecorder()
	h.ServeHTTP(recMiss, localRequest(http.MethodGet, "/api/v1/snapshot?repo=nonexistent", nil))
	if recMiss.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown repo, got %d", recMiss.Code)
	}

	explicit, err := sqliteadapter.FromPaths([]string{filepath.Join(scanRoot, "repo-alpha")})
	if err != nil || len(explicit) != 1 {
		t.Fatalf("FromPaths: %v %d", err, len(explicit))
	}
}

func TestMultiSQLiteProviderCanceledSummaryDoesNotReturnObservations(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	provider := &MultiSQLiteProvider{Repos: []sqliteadapter.DiscoveredRepo{
		{ID: "first", Name: "First", Reader: sqliteadapter.New(t.TempDir())},
	}}
	got, err := provider.ListRepositories(ctx)
	if !errors.Is(err, context.Canceled) || got != nil {
		t.Fatalf("canceled summary read returned %v, %v", got, err)
	}
}

func TestServerKeepsSameNameCheckoutsSeparatelyAddressable(t *testing.T) {
	firstRoot, secondRoot := t.TempDir(), t.TempDir()
	firstPath, secondPath := filepath.Join(firstRoot, "project"), filepath.Join(secondRoot, "project")
	for path, title := range map[string]string{firstPath: "Pinned checkout", secondPath: "Scanned checkout"} {
		dir := filepath.Join(path, ".decapod", "data")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", filepath.Join(dir, "decapod.db"))
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT);
			INSERT INTO tasks VALUES ('t1', ?, 'open');`, title)
		db.Close()
		if err != nil {
			t.Fatal(err)
		}
	}

	pinned, err := sqliteadapter.FromPaths([]string{firstPath})
	if err != nil || len(pinned) != 1 {
		t.Fatalf("discover pinned checkout: %v, %v", pinned, err)
	}
	provider := &MultiSQLiteProvider{Repos: pinned, ScanDirs: []string{firstRoot, secondRoot}, DefaultRepo: pinned[0].ID}
	h := NewHandler(Options{Provider: provider, SSEPollInterval: 10 * time.Millisecond})
	request := func(method, path string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(method, path, nil))
		return rec
	}
	loadHorizon := func() snapshot.HorizonSnapshot {
		t.Helper()
		var horizon snapshot.HorizonSnapshot
		rec := request(http.MethodGet, "/api/v1/horizon")
		if rec.Code != http.StatusOK {
			t.Fatalf("Horizon returned %d", rec.Code)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &horizon); err != nil {
			t.Fatal(err)
		}
		return horizon
	}
	horizon := loadHorizon()
	if len(horizon.Repositories) != 2 || horizon.Totals.RepositoriesTotal != 2 {
		t.Fatalf("expected two checkouts after overlapping discovery: %+v", horizon)
	}
	firstID, secondID := horizon.Repositories[0].ID, horizon.Repositories[1].ID
	if firstID != pinned[0].ID || firstID == secondID || horizon.Repositories[0].Name != horizon.Repositories[1].Name {
		t.Fatalf("expected same labels and distinct checkout IDs: %+v", horizon.Repositories)
	}

	for id, title := range map[string]string{"default": "Pinned checkout", firstID: "Pinned checkout", secondID: "Scanned checkout"} {
		rec := request(http.MethodGet, "/api/v1/snapshot?repo="+id)
		var snap snapshot.Snapshot
		if rec.Code != http.StatusOK {
			t.Fatalf("snapshot %s returned %d", id, rec.Code)
		}
		expectedID := id
		if id == "default" {
			expectedID = firstID
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil || snap.Source.CheckoutID != expectedID ||
			snap.Capsules == nil || snap.Capsules.Observation.CheckoutID != expectedID ||
			len(snap.Tasks) != 1 || snap.Tasks[0].Title != title {
			t.Fatalf("snapshot %s did not resolve to %q: %+v %+v (%v)", id, title, snap.Source, snap.Tasks, err)
		}
		stream := request(http.MethodHead, "/api/v1/events?repo="+id)
		if stream.Code != http.StatusOK || !strings.Contains(stream.Body.String(), expectedID+":") {
			t.Fatalf("events %s did not retain checkout identity: %d %s", id, stream.Code, stream.Body.String())
		}
	}
	alias := filepath.Join(t.TempDir(), "focused-checkout")
	if err := os.Symlink(firstPath, alias); err != nil {
		t.Fatal(err)
	}
	focused := NewHandler(Options{Provider: &SQLiteProvider{Reader: sqliteadapter.New(alias)}})
	rec := httptest.NewRecorder()
	focused.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
	var focusedSnapshot snapshot.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &focusedSnapshot); err != nil || rec.Code != http.StatusOK ||
		focusedSnapshot.Source.CheckoutID != firstID || focusedSnapshot.Capsules == nil ||
		focusedSnapshot.Capsules.Observation.CheckoutID != firstID {
		t.Fatalf("focused alias did not resolve to the scoped discovery identity: %+v, %v", focusedSnapshot.Source, err)
	}
	if root, found := provider.ResolveRepoRoot(secondID); !found || filepath.Base(filepath.Dir(root)) != filepath.Base(secondRoot) {
		t.Fatalf("resolver routed second checkout to %q (%t)", root, found)
	}

	eventServer := httptest.NewServer(h)
	defer eventServer.Close()
	client := eventServer.Client()
	client.Timeout = 5 * time.Second
	stream, err := client.Get(eventServer.URL + "/api/v1/events?repo=" + secondID)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	events := bufio.NewScanner(stream.Body)
	if stream.StatusCode != http.StatusOK || !events.Scan() || events.Text() != "event: connected" {
		t.Fatalf("expected a connected stream for %s, got HTTP %d, %q", secondID, stream.StatusCode, events.Text())
	}

	if err := os.Rename(secondPath, filepath.Join(t.TempDir(), "project")); err != nil {
		t.Fatal(err)
	}
	var remainingEvents []string
	for events.Scan() {
		remainingEvents = append(remainingEvents, events.Text())
	}
	if err := events.Err(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(remainingEvents, "\n"), "event: snapshot_changed\ndata: {\"watermark\":\"disconnected\"}") {
		t.Fatalf("expected a disconnected event before the stream closed, got %q", remainingEvents)
	}
	if after := loadHorizon(); len(after.Repositories) != 1 || after.Repositories[0].ID != firstID {
		t.Fatalf("remaining checkout changed identity after rescan: %+v", after.Repositories)
	}
	for _, path := range []string{"/api/v1/snapshot", "/api/v1/events", "/api/manifold"} {
		rec := request(http.MethodHead, path+"?repo="+secondID)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("removed checkout returned %d from %s", rec.Code, path)
		}
	}
}

func TestServerHorizonKeepsUnboundVerificationUnproven(t *testing.T) {
	scanRoot := t.TempDir()

	repo1Root := filepath.Join(scanRoot, "repo-verified")
	r1 := filepath.Join(repo1Root, ".decapod", "data")
	if err := os.MkdirAll(r1, 0o755); err != nil {
		t.Fatal(err)
	}
	runGitIn := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	runGitIn(repo1Root, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo1Root, "README.md"), []byte("# verified\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitIn(repo1Root, "add", "README.md")
	runGitIn(repo1Root, "commit", "-m", "initial")
	head1 := runGitIn(repo1Root, "rev-parse", "HEAD")

	db1, err := sql.Open("sqlite", filepath.Join(r1, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db1.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, updated_at TEXT);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, last_verified_status TEXT, candidate_sha TEXT);
		INSERT INTO tasks VALUES ('v1', 'Verified task', 'done', 'high', '2026-12-04T00:00:00Z');
		INSERT INTO task_verification VALUES ('v1', 'pass', ?);
	`, head1); err != nil {
		t.Fatal(err)
	}
	db1.Close()

	r2 := filepath.Join(scanRoot, "repo-unproven", ".decapod", "data")
	if err := os.MkdirAll(r2, 0o755); err != nil {
		t.Fatal(err)
	}
	db2, err := sql.Open("sqlite", filepath.Join(r2, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db2.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, updated_at TEXT);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, last_verified_status TEXT);
		INSERT INTO tasks VALUES ('u1', 'Claimed-only done task', 'done', 'high', '2026-12-04T00:00:00Z');
		INSERT INTO task_verification VALUES ('u1', 'CLAIMED');
	`); err != nil {
		t.Fatal(err)
	}
	db2.Close()

	r3 := filepath.Join(scanRoot, "repo-unbound-pass", ".decapod", "data")
	if err := os.MkdirAll(r3, 0o755); err != nil {
		t.Fatal(err)
	}
	db3, err := sql.Open("sqlite", filepath.Join(r3, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db3.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, updated_at TEXT);
		CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, last_verified_status TEXT);
		INSERT INTO tasks VALUES ('u2', 'Unbound pass task', 'done', 'high', '2026-12-04T00:00:00Z');
		INSERT INTO task_verification VALUES ('u2', 'pass');
	`); err != nil {
		t.Fatal(err)
	}
	db3.Close()

	h := NewHandler(Options{
		Provider: &MultiSQLiteProvider{ScanDirs: []string{scanRoot}},
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/horizon", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/horizon, got %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Content-Security-Policy") != StrictCSP {
		t.Fatalf("missing no-store or CSP header on /api/v1/horizon")
	}

	var hz snapshot.HorizonSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &hz); err != nil {
		t.Fatalf("decode horizon: %v", err)
	}
	if !hz.ReadOnly || hz.Totals.RepositoriesTotal != 3 {
		t.Fatalf("unexpected horizon header/totals: %+v", hz)
	}
	if hz.Totals.QuietVerifiedCount != 1 || hz.Totals.BusyUnprovenCount != 2 {
		t.Fatalf("expected 1 quiet_verified and 2 busy_unproven, got %+v", hz.Totals)
	}
	if hz.Totals.TotalVerifiedDone != 1 || hz.Totals.TotalClaimedUnverified != 2 {
		t.Fatalf("expected 1 verified done and 2 claimed-unverified done, got %+v", hz.Totals)
	}
	if hz.Totals.RepositoriesWithReportedAttention < 2 || hz.Totals.AttentionRequiredCount != 0 ||
		hz.Totals.RepositoriesWithReportedVerification != 1 {
		t.Fatalf("expected independent attention and verification counts, got %+v", hz.Totals)
	}
}

func TestCloudConnectorStatusLoginBillingMembersAndSnapshot(t *testing.T) {
	tmp := t.TempDir()
	fakeDecapod := filepath.Join(tmp, "fake-decapod.sh")
	script := `#!/bin/sh
case "$1 $2" in
  "cloud status")
    echo '{"device_key_present":true,"session_present":true,"status":"ready","github_login":"example-maintainer","selected_project":"DecapodLabs/darkmatter"}'
    ;;
  "cloud projects")
    echo '{"projects":[{"name":"DecapodLabs/darkmatter"}]}'
    ;;
  "cloud orgs")
    echo '{"organizations":[{"slug":"DecapodLabs"}]}'
    ;;
  "cloud members")
    if [ "$3" = "list" ]; then
      echo '{"members":[{"github_login":"example-maintainer","role":"owner"}]}'
    else
      echo '{"assigned":true}'
    fi
    ;;
  "cloud login")
    echo 'Authorize in browser: https://decapodlabs.ai/cloud/authorize?nonce=abc123'
    ;;
  "cloud billing")
    echo '{"portal_url":"https://billing.stripe.com/session/test_123"}'
    ;;
  "todo list")
    echo '{"todos":[{"id":"t_cloud_1","title":"Fleet task from Supabase","status":"in_progress","priority":"high","owner":"teammate"}]}'
    ;;
  *)
    echo '{}'
    ;;
esac
`
	if err := os.WriteFile(fakeDecapod, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	repoDir := filepath.Join(tmp, "demo")
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, ".decapod", "data", "decapod.db"), []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	mp := &MultiSQLiteProvider{ScanDirs: []string{tmp}}
	discoveredRepos, err := mp.ListRepositories(context.Background())
	if err != nil || len(discoveredRepos) != 1 {
		t.Fatalf("expected 1 discovered repo, got %v (err=%v)", discoveredRepos, err)
	}
	repoID := discoveredRepos[0].ID
	cc := &CloudConnector{
		ResolveDecapodBin: func() (string, error) { return fakeDecapod, nil },
		RepoResolver:      mp,
	}
	h := NewHandler(Options{
		Provider:       mp,
		CloudConnector: cc,
	})

	recHealth := httptest.NewRecorder()
	h.ServeHTTP(recHealth, localRequest(http.MethodGet, "/api/v1/health", nil))
	if !strings.Contains(recHealth.Body.String(), `"cloud_connect_enabled":true`) {
		t.Fatalf("expected cloud_connect_enabled=true in /api/v1/health, got %s", recHealth.Body.String())
	}

	recSt := httptest.NewRecorder()
	h.ServeHTTP(recSt, localRequest(http.MethodGet, "/api/v1/cloud/status?repo="+repoID, nil))
	if recSt.Code != http.StatusOK || !strings.Contains(recSt.Body.String(), `"authenticated":true`) || !strings.Contains(recSt.Body.String(), `"DecapodLabs/darkmatter"`) {
		t.Fatalf("unexpected /api/v1/cloud/status: %d %s", recSt.Code, recSt.Body.String())
	}

	badLogin := localRequest(http.MethodPost, "/api/v1/cloud/login?repo="+repoID, nil)
	badLogin.Header.Set("Origin", "https://evil.example.com")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, badLogin)
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-site /api/v1/cloud/login, got %d", recBad.Code)
	}
	okLogin := localRequest(http.MethodPost, "/api/v1/cloud/login?repo="+repoID, nil)
	okLogin.Host = "127.0.0.1:4190"
	okLogin.Header.Set("Origin", "http://127.0.0.1:4190")
	recLogin := httptest.NewRecorder()
	h.ServeHTTP(recLogin, okLogin)
	if recLogin.Code != http.StatusOK || !strings.Contains(recLogin.Body.String(), "https://decapodlabs.ai/cloud/authorize?nonce=abc123") {
		t.Fatalf("unexpected /api/v1/cloud/login: %d %s", recLogin.Code, recLogin.Body.String())
	}

	billReq := localRequest(http.MethodPost, "/api/v1/cloud/billing?repo="+repoID, nil)
	billReq.Host = "127.0.0.1:4190"
	billReq.Header.Set("Origin", "http://127.0.0.1:4190")
	recBill := httptest.NewRecorder()
	h.ServeHTTP(recBill, billReq)
	if recBill.Code != http.StatusOK || !strings.Contains(recBill.Body.String(), "https://billing.stripe.com/session/test_123") {
		t.Fatalf("unexpected /api/v1/cloud/billing: %d %s", recBill.Code, recBill.Body.String())
	}

	recSnap := httptest.NewRecorder()
	h.ServeHTTP(recSnap, localRequest(http.MethodGet, "/api/v1/cloud/snapshot?repo="+repoID, nil))
	if recSnap.Code != http.StatusOK || !strings.Contains(recSnap.Body.String(), `"mode":"cloud_dpop"`) || !strings.Contains(recSnap.Body.String(), "Fleet task from Supabase") {
		t.Fatalf("unexpected /api/v1/cloud/snapshot: %d %s", recSnap.Code, recSnap.Body.String())
	}
}

func TestHorizonAggregatesOnlyLiveVerificationAndActivity(t *testing.T) {
	rows := []snapshot.RepositorySummary{
		{Freshness: "live", TasksInProgress: 1},
		{Freshness: "live", TasksDone: 2, TasksVerifiedDone: 2, TasksBlocked: 1},
		{Freshness: "stale", TasksDone: 3, TasksVerifiedDone: 3, TasksInProgress: 1, AttentionCount: 1},
		{Freshness: "disconnected"},
	}
	hz := buildHorizonSnapshot(rows)
	totals := hz.Totals
	if totals.RepositoriesTotal != 4 || totals.RepositoriesWithActiveWork != 1 ||
		totals.RepositoriesWithReportedVerification != 1 || totals.TotalVerifiedDone != 2 ||
		totals.RepositoriesWithReportedAttention != 2 || totals.RepositoriesWithoutLiveObservation != 2 {
		t.Fatalf("unexpected independent horizon counts: %+v", totals)
	}
}

func TestAssemblyReportsDefaultLimitAndBoundsExplicitSelection(t *testing.T) {
	provider := &MultiSQLiteProvider{}
	var selected []string
	for i := range 17 {
		id := "checkout-" + strconv.Itoa(i)
		selected = append(selected, id)
		provider.Repos = append(provider.Repos, sqliteadapter.DiscoveredRepo{ID: id, RepoRoot: filepath.Join(t.TempDir(), "checkout")})
	}
	handler := NewHandler(Options{Provider: provider})
	read := func(path string) (int, map[string]any) {
		t.Helper()
		record := httptest.NewRecorder()
		handler.ServeHTTP(record, localRequest(http.MethodGet, path, nil))
		var body map[string]any
		if err := json.Unmarshal(record.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return record.Code, body
	}

	const path = "/api/manifold/assembly"
	status, body := read(path)
	if status != http.StatusOK || body["repository_limit"] != float64(16) || body["repository_scope_limited"] != true {
		t.Fatalf("default scope returned status %d and body %v", status, body)
	}
	status, body = read(path + "?repos=" + strings.Join(selected, ","))
	if status != http.StatusBadRequest || body["error"] != "assembly_repository_limit" {
		t.Fatalf("oversized scope returned status %d and body %v", status, body)
	}
	selected = append(selected[:16], selected[0])
	status, body = read(path + "?repos=" + strings.Join(selected, ","))
	if status != http.StatusOK || body["repository_limit"] != float64(16) || body["repository_scope_limited"] == true {
		t.Fatalf("explicit scope returned status %d and body %v", status, body)
	}
}

func TestServerManifoldLineageAndComposableProjectionEndpoints(t *testing.T) {
	repoDir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	writeF := func(rel, content string) {
		full := filepath.Join(repoDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	runGit("init", "-b", "main")
	writeF("go.mod", "module example.com/srv\n\ngo 1.24\n")
	writeF("internal/core/engine.go", "package core\n\n// SECRET_SERVER_SENTINEL\nfunc Compute() int { return 42 }\n")
	writeF("cmd/srv/main.go", "package main\n\nimport \"example.com/srv/internal/core\"\n\nfunc main() { _ = core.Compute() }\n")
	runGit("add", "-A")
	runGit("commit", "-m", "feat: initial service")
	rev0 := runGit("rev-parse", "HEAD")

	writeF("internal/storage/store.go", "package storage\n\nfunc Load() int { return 43 }\n")
	writeF("internal/core/engine.go", "package core\n\nimport \"example.com/srv/internal/storage\"\n\n// SECRET_SERVER_SENTINEL\nfunc Compute() int { return storage.Load() }\nfunc ValidateCore() bool { return true }\n")
	runGit("add", "-A")
	runGit("commit", "-m", "feat(core): add ValidateCore (#12)")
	rev1 := runGit("rev-parse", "HEAD")

	h := NewHandler(Options{
		Provider: &SQLiteProvider{Reader: sqliteadapter.New(repoDir)},
	})

	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/api/manifold/source-history?limit=1", http.StatusOK},
		{http.MethodHead, "/api/manifold/source-history", http.StatusOK},
		{http.MethodGet, "/api/manifold/source-history?limit=1025", http.StatusBadRequest},
		{http.MethodGet, "/api/manifold/source-history?repo=unknown", http.StatusNotFound},
		{http.MethodPost, "/api/manifold/source-history", http.StatusMethodNotAllowed},
	} {
		historyResponse := httptest.NewRecorder()
		h.ServeHTTP(historyResponse, localRequest(tc.method, tc.path, nil))
		if historyResponse.Code != tc.status {
			t.Fatalf("%s %s got %d: %s", tc.method, tc.path, historyResponse.Code, historyResponse.Body.String())
		}
		if tc.method != http.MethodGet || tc.status != http.StatusOK {
			continue
		}
		var history manifold.SourceHistory
		if err := json.Unmarshal(historyResponse.Body.Bytes(), &history); err != nil ||
			history.AcceptedHead != rev1 || history.OldestScanned != rev1 || !history.Bounded || history.Anchor != nil ||
			historyResponse.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected read-only source history response: %+v (%v)", history, err)
		}
	}

	for _, tc := range []struct {
		query  string
		status int
	}{
		{"?rev=" + rev0 + "&head=" + rev1, http.StatusOK},
		{"?rev=" + rev0 + "&head=" + rev0, http.StatusConflict},
		{"?rev=" + rev0[:8], http.StatusBadRequest},
		{"?repo=unknown", http.StatusNotFound},
	} {
		revisionResponse := httptest.NewRecorder()
		h.ServeHTTP(revisionResponse, localRequest(http.MethodGet, "/api/manifold/source-revision"+tc.query, nil))
		if revisionResponse.Code != tc.status {
			t.Fatalf("source revision %s got %d: %s", tc.query, revisionResponse.Code, revisionResponse.Body.String())
		}
		if tc.status == http.StatusOK {
			var source manifold.SourceRevision
			if err := json.Unmarshal(revisionResponse.Body.Bytes(), &source); err != nil ||
				source.AcceptedHead != rev1 || source.Commit != rev0 || source.ObservedFiles != 3 ||
				revisionResponse.Header().Get("Cache-Control") != "no-store" ||
				strings.Contains(revisionResponse.Body.String(), "SECRET_SERVER_SENTINEL") {
				t.Fatalf("unexpected source revision: %+v (%v)", source, err)
			}
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/manifold?rev=HEAD&compare="+rev0+"&limit=10", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("expected 200 no-store on /api/manifold, got %d body=%s", rec.Code, rec.Body.String())
	}
	var mf manifold.ManifoldResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &mf); err != nil {
		t.Fatal(err)
	}
	if !mf.ReadOnly || mf.SelectedRev != rev1 || mf.Compare == nil || mf.Collision == nil {
		t.Fatalf("unexpected manifold response: selected=%s compare=%v collision=%v", mf.SelectedRev, mf.Compare != nil, mf.Collision != nil)
	}

	recLin := httptest.NewRecorder()
	h.ServeHTTP(recLin, localRequest(http.MethodGet, "/api/manifold/lineage?component=internal/core", nil))
	if recLin.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/manifold/lineage, got %d body=%s", recLin.Code, recLin.Body.String())
	}
	var lin manifold.ComponentLineageResponse
	if err := json.Unmarshal(recLin.Body.Bytes(), &lin); err != nil {
		t.Fatal(err)
	}
	if lin.Component.ID != "internal/core" || lin.SelectedRev != rev1 || lin.TotalTransforms != 2 || len(lin.DownstreamDeps) == 0 || len(lin.UpstreamDeps) == 0 {
		t.Fatalf("unexpected lineage payload: %+v", lin)
	}
	historical := httptest.NewRecorder()
	h.ServeHTTP(historical, localRequest(http.MethodGet, "/api/manifold/lineage?component=internal/core&rev="+rev0, nil))
	if historical.Code != http.StatusOK {
		t.Fatalf("expected historical lineage, got %d: %s", historical.Code, historical.Body.String())
	}
	var earlier manifold.ComponentLineageResponse
	if err := json.Unmarshal(historical.Body.Bytes(), &earlier); err != nil {
		t.Fatal(err)
	}
	if earlier.SelectedRev != rev0 || earlier.Window.NewestSHA != rev1 || len(earlier.KeyRevisions) != 1 ||
		earlier.KeyRevisions[0].SHA != rev0 || len(earlier.UpstreamDeps) != 0 || len(earlier.DownstreamDeps) == 0 {
		t.Fatalf("historical lineage included later information or missed recorded dependencies: %+v", earlier)
	}
	invalid := httptest.NewRecorder()
	h.ServeHTTP(invalid, localRequest(http.MethodGet, "/api/manifold/lineage?component=internal/core&rev=unresolved-name", nil))
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid historical revision returned %d", invalid.Code)
	}

	for _, url := range []string{
		"/api/manifold/projection?unit=overview",
		"/api/manifold/projection?unit=delta&rev=" + rev1 + "&compare=" + rev0,
		"/api/manifold/projection?unit=component&component=internal/core",
	} {
		recP := httptest.NewRecorder()
		h.ServeHTTP(recP, localRequest(http.MethodGet, url, nil))
		if recP.Code != http.StatusOK {
			t.Fatalf("expected 200 on %s, got %d body=%s", url, recP.Code, recP.Body.String())
		}
		if recP.Body.Len() > manifold.MaxProjectionUnitBytes {
			t.Fatalf("projection %s exceeded 256 KiB: %d bytes", url, recP.Body.Len())
		}
		if strings.Contains(recP.Body.String(), "SECRET_SERVER_SENTINEL") {
			t.Fatalf("projection %s leaked source code!", url)
		}
		if recP.Header().Get("X-Darkmatter-Projection-Bytes") == "" {
			t.Fatalf("missing X-Darkmatter-Projection-Bytes header on %s", url)
		}
	}

	recAsm := httptest.NewRecorder()
	h.ServeHTTP(recAsm, localRequest(http.MethodGet, "/api/manifold/assembly", nil))
	if recAsm.Code != http.StatusOK || recAsm.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("expected 200 no-store on /api/manifold/assembly, got %d body=%s", recAsm.Code, recAsm.Body.String())
	}
	var asm manifold.AssemblyResponse
	if err := json.Unmarshal(recAsm.Body.Bytes(), &asm); err != nil {
		t.Fatal(err)
	}
	if !asm.ReadOnly || asm.AtomicGlobalSnapshot || len(asm.ObservedRevisionSet) != 1 {
		t.Fatalf("unexpected assembly response: %+v", asm)
	}

	for _, badURL := range []string{
		"/api/manifold?rev=--evil-flag",
		"/api/manifold?isolate=../etc",
		"/api/manifold?limit=9999",
		"/api/manifold/lineage",
		"/api/manifold/projection?unit=bogus",
		"/api/manifold/projection?unit=component",
		"/api/manifold/assembly?repos=../etc",
	} {
		recBad := httptest.NewRecorder()
		h.ServeHTTP(recBad, localRequest(http.MethodGet, badURL, nil))
		if recBad.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on %s, got %d", badURL, recBad.Code)
		}
	}
}

func TestServerAmnionBoundaryIsolationKeepsObservationRoutesStrictlyReadOnly(t *testing.T) {
	amnionHits := 0
	mockAmnion := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		amnionHits++
		writeJSON(w, http.StatusOK, map[string]any{"scoped": true, "path": r.URL.Path, "method": r.Method})
	})

	h := NewHandler(Options{
		Provider:      &FixtureProvider{},
		AmnionHandler: mockAmnion,
		Version:       "3.2.0",
	})

	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, localRequest(http.MethodPost, "/api/amnion/v1/intents", strings.NewReader(`{"repo":"alpha"}`)))
	if recPost.Code != http.StatusOK || amnionHits != 1 {
		t.Fatalf("expected /api/amnion/v1/intents to reach AmnionHandler, got code=%d hits=%d", recPost.Code, amnionHits)
	}
	if recPost.Header().Get("Content-Security-Policy") != StrictCSP {
		t.Fatalf("expected strict CSP header on /api/amnion/v1/intents")
	}

	reqTrav := localRequest(http.MethodPost, "/api/amnion/v1/../v1/snapshot", nil)
	reqTrav.RequestURI = "/api/amnion/v1/../v1/snapshot"
	recTrav := httptest.NewRecorder()
	h.ServeHTTP(recTrav, reqTrav)
	if recTrav.Code != http.StatusBadRequest || amnionHits != 1 {
		t.Fatalf("expected 400 path traversal rejection before AmnionHandler, got code=%d hits=%d", recTrav.Code, amnionHits)
	}

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		for _, target := range []string{
			"/",
			"/api/v1/health",
			"/api/v1/snapshot",
			"/api/v1/horizon",
			"/api/v1/repositories",
			"/api/v1/events",
			"/api/manifold",
			"/api/manifold/lineage",
			"/api/manifold/projection",
			"/api/manifold/assembly",
			"/api/v1/manifold",
		} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(method, target, strings.NewReader(`{}`)))
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("expected 405 for %s %s with AmnionHandler enabled, got %d", method, target, rec.Code)
			}
			if rec.Header().Get("Allow") != "GET, HEAD" {
				t.Fatalf("expected Allow: GET, HEAD on %s %s, got %q", method, target, rec.Header().Get("Allow"))
			}
		}
	}
	if amnionHits != 1 {
		t.Fatalf("observation routes must never dispatch to AmnionHandler, got hits=%d", amnionHits)
	}

	hRO := NewHandler(Options{Provider: &FixtureProvider{}, Version: "3.2.0"})
	recRO := httptest.NewRecorder()
	hRO.ServeHTTP(recRO, localRequest(http.MethodPost, "/api/amnion/v1/intents", strings.NewReader(`{}`)))
	if recRO.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 when AmnionHandler is nil, got %d", recRO.Code)
	}
}

func TestCloudSnapshotIssue55CandidateApplicabilityParity(t *testing.T) {
	repoDir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repoDir, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "a.go")
	runGit("commit", "-m", "commit A")
	headSHA := runGit("rev-parse", "HEAD")
	treeSHA := runGit("rev-parse", "HEAD^{tree}")
	staleSHA := strings.Repeat("b", 40)
	baseSHA := strings.Repeat("c", 40)

	payloadFile := filepath.Join(t.TempDir(), "cloud_payload.json")
	validPayload := fmt.Sprintf(`{
		"base_sha": %q,
		"policy_revision": "pol-cloud-v2",
		"todos": [
			{"id": "t_ok", "title": "Current verified cloud task", "status": "done", "verification_state": "verified"},
			{"id": "t_unbound", "title": "Claimed verified without bound proof", "status": "done", "verification_state": "verified"},
			{"id": "t_stale", "title": "Stale candidate task", "status": "done", "verification_state": "verified"},
			{"id": "t_failed", "title": "Failed proof task", "status": "done", "verification_state": "verified"}
		],
		"proofs": [
			{"id": "cp_ok", "kind": "task_verification", "status": "verified", "recorded_status": "pass", "candidate_sha": %q, "tree_sha": %q, "base_sha": %q, "policy_revision": "pol-cloud-v2", "repo_scope": "cloud-repo", "receipt_id": "rcpt_cloud_1", "custody_state": "active", "target_ref": "t_ok", "summary": "Valid cloud proof"},
			{"id": "cp_unbound", "kind": "proof_event", "status": "verified", "recorded_status": "pass", "candidate_sha": "", "target_ref": "t_unbound", "summary": "Unbound cloud pass"},
			{"id": "cp_stale", "kind": "task_verification", "status": "verified", "recorded_status": "pass", "candidate_sha": %q, "receipt_id": "rcpt_cloud_2", "target_ref": "t_stale", "summary": "Old commit proof"},
			{"id": "cp_synth", "kind": "task_verification", "status": "verified", "recorded_status": "pass", "candidate_sha": %q, "receipt_id": "synthetic_cloud_99", "target_ref": "t_unbound", "summary": "Synthetic receipt"},
			{"id": "cp_retired", "kind": "task_verification", "status": "verified", "recorded_status": "pass", "candidate_sha": %q, "custody_state": "expired", "receipt_id": "rcpt_cloud_3", "target_ref": "t_unbound", "summary": "Expired custody"},
			{"id": "cp_failed", "kind": "proof_event", "status": "failed", "recorded_status": "failed", "candidate_sha": %q, "target_ref": "t_failed", "summary": "Failed required check"},
			{"id": "cp_approval", "kind": "approval", "status": "verified", "recorded_status": "approved", "candidate_sha": %q, "target_ref": "t_unbound", "summary": "Human approval only"}
		]
	}`, baseSHA, headSHA, treeSHA, baseSHA, staleSHA, headSHA, headSHA, headSHA, headSHA)
	if err := os.WriteFile(payloadFile, []byte(validPayload), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeBin := filepath.Join(t.TempDir(), "fake-decapod")
	script := fmt.Sprintf("#!/bin/sh\nwhile IFS= read -r line || [ -n \"$line\" ]; do printf '%%s\\n' \"$line\"; done < %q\n", payloadFile)
	if err := os.WriteFile(fakeBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	provider := &MultiSQLiteProvider{
		Repos: []sqliteadapter.DiscoveredRepo{{ID: "cloud-repo", RepoRoot: repoDir}},
	}
	h := NewHandler(Options{
		Provider: provider,
		CloudConnector: &CloudConnector{
			ResolveDecapodBin: func() (string, error) { return fakeBin, nil },
			RepoResolver:      provider,
		},
	})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/cloud/snapshot?repo=cloud-repo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var snap snapshot.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("unmarshal cloud snapshot: %v", err)
	}
	if err := snap.Validate(); err != nil {
		t.Fatalf("cloud snapshot must validate: %v", err)
	}
	if snap.Summary.TasksVerifiedDone != 1 || snap.Summary.TasksClaimedDone != 3 {
		t.Fatalf("expected exactly 1 verified done + 3 claimed/stale/failed done, got %+v", snap.Summary)
	}
	if snap.Summary.ProofsApplicableCount != 5 || snap.Summary.ProofsCurrentVerifiedCount != 1 ||
		snap.Summary.ProofsStaleCount != 2 || snap.Summary.ProofsFailedCount != 2 ||
		snap.Summary.ProofsUnknownBindingCount != 1 || snap.Summary.ProofsNonProofRecordsCount != 1 {
		t.Fatalf("unexpected cloud proof denominators: %+v", snap.Summary)
	}
	proofByID := map[string]snapshot.Proof{}
	for _, p := range snap.Proofs {
		proofByID[p.ID] = p
	}
	if proofByID["cp_unbound"].CandidateSHA != "" || proofByID["cp_unbound"].Applicability != "unknown_binding" {
		t.Fatalf("cloud unbound proof must NEVER backfill HEAD: %+v", proofByID["cp_unbound"])
	}
	if proofByID["cp_approval"].IsCurrentVerified() || proofByID["cp_approval"].Applicability != "approval_only" {
		t.Fatalf("cloud approval must NEVER become verified: %+v", proofByID["cp_approval"])
	}
	if proofByID["cp_synth"].Applicability != "synthetic_receipt" || proofByID["cp_retired"].Applicability != "custody_retired" {
		t.Fatalf("cloud synthetic/retired proofs must fail closed: synth=%+v retired=%+v", proofByID["cp_synth"], proofByID["cp_retired"])
	}

	if err := os.WriteFile(payloadFile, []byte("{corrupt-cloud-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, localRequest(http.MethodGet, "/api/v1/cloud/snapshot?repo=cloud-repo", nil))
	if recBad.Code != http.StatusOK {
		t.Fatalf("expected 200 degraded payload, got %d", recBad.Code)
	}
	var badSnap snapshot.Snapshot
	if err := json.Unmarshal(recBad.Body.Bytes(), &badSnap); err != nil {
		t.Fatalf("unmarshal degraded cloud snapshot: %v", err)
	}
	if badSnap.Source.Freshness != "degraded" {
		t.Fatalf("malformed Cloud payload must return Freshness=degraded, got %+v", badSnap.Source)
	}
}

func TestHorizonDisambiguatesDuplicateNamesAndDedupesOnlyProvenClones(t *testing.T) {
	rows := []snapshot.RepositorySummary{
		{
			ID:                      "checkout-aaa111111111",
			Name:                    "DecapodLabs/darkmatter",
			Label:                   "DecapodLabs/darkmatter",
			CanonicalKey:            "github.com/decapodlabs/darkmatter",
			CanonicalIdentityProven: true,
			CheckoutName:            "darkmatter",
			CheckoutPathHint:        "src/darkmatter",
			Freshness:               "live",
			TasksDone:               8,
			TasksVerifiedDone:       8,
			TasksBlocked:            1,
			HumanAttentionCount:     2,
		},
		{
			ID:                      "checkout-bbb222222222",
			Name:                    "DecapodLabs/darkmatter",
			Label:                   "DecapodLabs/darkmatter",
			CanonicalKey:            "github.com/decapodlabs/darkmatter",
			CanonicalIdentityProven: true,
			CheckoutName:            "darkmatter",
			CheckoutPathHint:        "worktrees/darkmatter",
			Freshness:               "live",
			TasksDone:               8,
			TasksVerifiedDone:       8,
			TasksBlocked:            1,
			HumanAttentionCount:     2,
		},
		{
			ID:                      "checkout-ccc333333333",
			Name:                    "project",
			Label:                   "project",
			CanonicalIdentityProven: false,
			CheckoutName:            "project",
			CheckoutPathHint:        "alpha/project",
			Freshness:               "live",
			TasksInProgress:         3,
			TasksDone:               0,
			TasksVerifiedDone:       0,
		},
		{
			ID:                      "checkout-ddd444444444",
			Name:                    "project",
			Label:                   "project",
			CanonicalIdentityProven: false,
			CheckoutName:            "project",
			CheckoutPathHint:        "beta/project",
			Freshness:               "stale",
			TasksDone:               4,
			TasksVerifiedDone:       4,
		},
		{
			ID:               "checkout-eee555555555",
			Name:             "unobserved",
			Label:            "unobserved",
			CheckoutName:     "unobserved",
			CheckoutPathHint: "src/unobserved",
			Freshness:        "disconnected",
		},
	}

	hz := buildHorizonSnapshot(rows)
	if hz.Totals.RepositoriesTotal != 5 {
		t.Fatalf("expected 5 total checkouts, got %d", hz.Totals.RepositoriesTotal)
	}

	if hz.Totals.CanonicalRepositoriesTotal != 4 || hz.Totals.DuplicateClonesCount != 1 {
		t.Fatalf("expected 4 canonical repos and 1 duplicate clone, got canonical=%d dup=%d",
			hz.Totals.CanonicalRepositoriesTotal, hz.Totals.DuplicateClonesCount)
	}

	if hz.Totals.CanonicalVerifiedDone != 8 || hz.Totals.TotalVerifiedDone != 16 {
		t.Fatalf("expected canonical verified=8 vs total verified=16, got canonical=%d total=%d",
			hz.Totals.CanonicalVerifiedDone, hz.Totals.TotalVerifiedDone)
	}
	if hz.Totals.CanonicalHumanAttention != 2 || hz.Totals.TotalHumanAttention != 4 {
		t.Fatalf("expected canonical human attention=2 vs total=4, got canonical=%d total=%d",
			hz.Totals.CanonicalHumanAttention, hz.Totals.TotalHumanAttention)
	}

	liveAttnCount := 0
	seenLabels := map[string]bool{}
	for _, r := range hz.Repositories {
		if seenLabels[strings.ToLower(r.Label)] {
			t.Fatalf("duplicate display label survived disambiguation: %q in %+v", r.Label, hz.Repositories)
		}
		seenLabels[strings.ToLower(r.Label)] = true
		if r.Posture == "attention_required" {
			liveAttnCount++
		}
		if r.ID == "checkout-ccc333333333" {
			if r.Posture == "active_verified" || r.Dimensions == nil || r.Dimensions.Assurance != "unproven" || r.Dimensions.Activity != "active" {
				t.Fatalf("active repo with 0 done tasks misclassified: posture=%q dims=%+v", r.Posture, r.Dimensions)
			}
			if r.IsDuplicateClone {
				t.Fatalf("unrelated local repo without proven remote must not be marked duplicate clone: %+v", r)
			}
		}
		if r.ID == "checkout-ddd444444444" {
			if r.Posture != "observation_incomplete" || r.Dimensions == nil || r.Dimensions.Assurance != "unknown" {
				t.Fatalf("stale repo must never receive verified assurance: posture=%q dims=%+v", r.Posture, r.Dimensions)
			}
		}
		if r.ID == "checkout-eee555555555" {
			if r.Posture != "disconnected" || r.Dimensions == nil || r.Dimensions.Activity != "unknown" || r.Dimensions.Attention != "unknown" {
				t.Fatalf("disconnected repo must report unknown dimensions: posture=%q dims=%+v", r.Posture, r.Dimensions)
			}
		}
	}
	if hz.Totals.AttentionRequiredCount != liveAttnCount || hz.Totals.AttentionRequiredCount != 2 {
		t.Fatalf("headline attention_required_count=%d contradicted repo posture count=%d", hz.Totals.AttentionRequiredCount, liveAttnCount)
	}
}

func TestHealthDistinguishesFixtureRealProjectionAndDegradedInteraction(t *testing.T) {
	type healthPayload struct {
		Mode                string   `json:"mode"`
		ProjectionKind      string   `json:"projection_kind"`
		IsFixture           bool     `json:"is_fixture"`
		ModeLabel           string   `json:"mode_label"`
		ReadOnly            bool     `json:"read_only"`
		ObservationReadOnly bool     `json:"observation_read_only"`
		ComponentsMode      string   `json:"components_mode"`
		InteractionDegraded bool     `json:"interaction_degraded"`
		DegradedComponents  []string `json:"degraded_components"`
	}

	cases := []struct {
		name               string
		opts               Options
		wantMode           string
		wantProjectionKind string
		wantIsFixture      bool
		wantLabelSubstr    string
		wantDegraded       bool
		wantCompMode       string
	}{
		{
			name:               "offline fixture",
			opts:               Options{Provider: &FixtureProvider{}, ComponentsMode: "disabled"},
			wantMode:           "fixture",
			wantProjectionKind: "offline_fixture",
			wantIsFixture:      true,
			wantLabelSubstr:    "OFFLINE FIXTURE",
			wantDegraded:       false,
			wantCompMode:       "disabled",
		},
		{
			name: "real projection with degraded optional components",
			opts: Options{
				Provider:            &MultiSQLiteProvider{},
				ComponentsMode:      "unconfigured",
				InteractionDegraded: true,
				DegradedComponents:  []string{"pincher", "amnion", "decapod"},
			},
			wantMode:           "local_sqlite",
			wantProjectionKind: "real_projection",
			wantIsFixture:      false,
			wantLabelSubstr:    "REAL PROJECTION",
			wantDegraded:       true,
			wantCompMode:       "unconfigured",
		},
		{
			name:               "snapshot file replay",
			opts:               Options{Provider: &FileProvider{Path: "/nonexistent.json"}},
			wantMode:           "snapshot_file",
			wantProjectionKind: "snapshot_replay",
			wantIsFixture:      false,
			wantLabelSubstr:    "SAVED SNAPSHOT REPLAY",
			wantDegraded:       false,
			wantCompMode:       "disabled",
		},
		{
			name:               "disconnected nil provider",
			opts:               Options{Provider: nil},
			wantMode:           "disconnected",
			wantProjectionKind: "disconnected",
			wantIsFixture:      false,
			wantLabelSubstr:    "DISCONNECTED",
			wantDegraded:       false,
			wantCompMode:       "disabled",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(tc.opts)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/health", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("health status = %d", rec.Code)
			}
			var got healthPayload
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode health: %v", err)
			}
			if got.Mode != tc.wantMode || got.ProjectionKind != tc.wantProjectionKind || got.IsFixture != tc.wantIsFixture ||
				!strings.Contains(got.ModeLabel, tc.wantLabelSubstr) || !got.ReadOnly || !got.ObservationReadOnly ||
				got.InteractionDegraded != tc.wantDegraded || got.ComponentsMode != tc.wantCompMode {
				t.Fatalf("unexpected health payload: %+v", got)
			}
			if tc.wantDegraded && len(got.DegradedComponents) != 3 {
				t.Fatalf("expected 3 degraded components, got %v", got.DegradedComponents)
			}
		})
	}
}

func TestSSEClosesCleanlyOnShutdownSignal(t *testing.T) {
	shutdownCh := make(chan struct{})
	h := NewHandler(Options{
		Provider:        &FixtureProvider{},
		SSEPollInterval: 5 * time.Second,
		ShutdownCh:      shutdownCh,
	})
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/events", nil))
	}()

	time.Sleep(25 * time.Millisecond)
	close(shutdownCh)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("SSE handler did not exit promptly when ShutdownCh closed")
	}
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "event: connected") {
		t.Fatalf("unexpected SSE response on shutdown: code=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestServerCapsulesEndpointReadOnlyProvenanceAndValidation(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}, Version: "4.4.1-test"})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/capsules", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/v1/capsules, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("expected Cache-Control: no-store, got %q", rec.Header().Get("Cache-Control"))
	}
	var proj snapshot.EvolutionCapsuleProjection
	if err := json.Unmarshal(rec.Body.Bytes(), &proj); err != nil {
		t.Fatalf("decode /api/v1/capsules: %v", err)
	}
	if proj.SchemaVersion != snapshot.EvolutionCapsuleSchema {
		t.Fatalf("unexpected schema_version: %q", proj.SchemaVersion)
	}
	if proj.ClusteringVersion != snapshot.CapsuleClusteringVersion {
		t.Fatalf("unexpected clustering_version: %q", proj.ClusteringVersion)
	}
	if !strings.HasPrefix(proj.ClusteringDigest, "sha256:") {
		t.Fatalf("missing clustering_digest: %q", proj.ClusteringDigest)
	}
	if gotHeader := rec.Header().Get("X-Darkmatter-Clustering-Digest"); gotHeader != proj.ClusteringDigest {
		t.Fatalf("digest header=%q, body digest=%q", gotHeader, proj.ClusteringDigest)
	}
	if len(proj.Items) == 0 {
		t.Fatal("expected non-empty fixture capsules")
	}
	for _, cap := range proj.Items {
		if cap.CapsuleID != cap.ID || !strings.HasPrefix(cap.CapsuleID, "capsule:") {
			t.Fatalf("invalid canonical capsule_id: %+v", cap)
		}
		if cap.CaptionAuthority != snapshot.CaptionAuthorityUntrusted {
			t.Fatalf("expected untrusted_claim caption_authority, got %q", cap.CaptionAuthority)
		}
		if len(cap.GroupingBasis) == 0 || len(cap.SupportingAnchors) == 0 || cap.CoverageIndicator == "" {
			t.Fatalf("missing capsule clustering provenance: %+v", cap)
		}
	}

	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, localRequest(http.MethodGet, "/api/v1/capsules?repo=../etc", nil))
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid repo param, got %d", recBad.Code)
	}
	recMiss := httptest.NewRecorder()
	h.ServeHTTP(recMiss, localRequest(http.MethodGet, "/api/v1/capsules?repo=nonexistent", nil))
	if recMiss.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown repo param, got %d", recMiss.Code)
	}
}

func TestSessionNativeAutonomousHealthAndPortfolioInbox(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}, Version: "4.4.1"})

	recHealth := httptest.NewRecorder()
	h.ServeHTTP(recHealth, localRequest(http.MethodGet, "/api/v1/health", nil))
	if recHealth.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health = %d, want 200", recHealth.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(recHealth.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["governance_model"] != "session_native_autonomous" || health["mandatory_approval_ui"] != false || health["read_only"] != true {
		t.Fatalf("unexpected health governance posture: %+v", health)
	}

	repos := []snapshot.RepositorySummary{
		{ID: "repo-ext", Label: "External Store Down", Freshness: "disconnected"},
		{ID: "repo-blocked", Label: "Kernel Rejected", Freshness: "live", TasksBlocked: 2, HumanAttentionCount: 1},
		{ID: "repo-evidence", Label: "Evidence Pending", Freshness: "live", TasksClaimedDone: 3},
		{ID: "repo-auto", Label: "Autonomous Remediation", Freshness: "live", TasksStaleLeased: 4},
		{ID: "repo-verified", Label: "Verified Delivery", Freshness: "live", TasksVerifiedDone: 5},
		{ID: "repo-replayed-verified", Label: "Historical Replay", Freshness: "fixture", Replayed: true, TasksVerifiedDone: 5},
	}
	inbox := buildPortfolioInbox(t.Context(), nil, repos)
	if inbox["governance_model"] != "session_native_autonomous" || inbox["mandatory_approval_ui"] != false || inbox["read_only"] != true {
		t.Fatalf("unexpected inbox metadata: %+v", inbox)
	}
	states, ok := inbox["governance_states"].(map[string]int)
	if !ok {
		t.Fatalf("missing governance_states map: %+v", inbox)
	}
	if states["external_blocker"] != 1 || states["rejected_or_blocked"] != 1 || states["evidence_pending"] != 1 ||
		states["autonomous_remediation"] != 1 || states["verified_completion"] != 1 {
		t.Fatalf("expected 1 in each of the 5 typed states (excluding replayed fixture from verified_completion), got %+v", states)
	}
	items, ok := inbox["items"].([]portfolioInboxItem)
	if !ok || len(items) != 4 {
		t.Fatalf("expected 4 inbox attention items, got %+v", inbox["items"])
	}
	seenStates := map[string]bool{}
	for _, it := range items {
		if it.MandatoryApprovalRequired || it.RequiresHumanAction {
			t.Fatalf("session-native inbox item must never require mandatory approval: %+v", it)
		}
		seenStates[it.GovernanceState] = true
	}
	for _, want := range []string{"external_blocker", "rejected_or_blocked", "evidence_pending", "autonomous_remediation"} {
		if !seenStates[want] {
			t.Fatalf("missing expected typed governance state %q in inbox items: %+v", want, items)
		}
	}

	for _, path := range []string{"/api/v1/inbox", "/api/amnion/v1/runs/run_1/decisions"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(http.MethodPost, path, strings.NewReader(`{}`)))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST %s in read-only mode = %d, want 405", path, rec.Code)
		}
	}
}

func TestServerDiscoveryDistinguishesAbsentInaccessibleEmptyAndPartialFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses chmod 0000 permission checks")
	}

	seedGitDecapodRepo := func(t *testing.T, repoRoot string) {
		t.Helper()
		dataDir := filepath.Join(repoRoot, ".decapod", "data")
		if err := os.MkdirAll(dataDir, 0o755); err != nil {
			t.Fatal(err)
		}
		runGit := func(args ...string) {
			t.Helper()
			cmd := exec.Command("git", append([]string{"-C", repoRoot}, args...)...)
			cmd.Env = append(os.Environ(),
				"GIT_AUTHOR_NAME=Discovery Test",
				"GIT_AUTHOR_EMAIL=disc@example.invalid",
				"GIT_COMMITTER_NAME=Discovery Test",
				"GIT_COMMITTER_EMAIL=disc@example.invalid",
			)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, string(out))
			}
		}
		runGit("init", "-b", "main")
		if err := os.WriteFile(filepath.Join(repoRoot, "README.md"), []byte("# synthetic\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit("add", "README.md")
		runGit("commit", "-m", "seed repo")
		db, err := sql.Open("sqlite", filepath.Join(dataDir, "decapod.db"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT);
			INSERT INTO tasks VALUES ('t1', 'Synthetic task', 'open');`); err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}

	type discoveryPayload struct {
		Status          string   `json:"status"`
		ScannedPaths    []string `json:"scanned_paths"`
		DiscoveredCount int      `json:"discovered_count"`
		IssueCount      int      `json:"issue_count"`
		Issues          []struct {
			Scope   string `json:"scope"`
			Code    string `json:"code"`
			Path    string `json:"path"`
			Entry   string `json:"entry"`
			Message string `json:"message"`
		} `json:"issues"`
		Summary  string `json:"summary"`
		Recovery struct {
			ReadOnly         bool   `json:"read_only"`
			AutoInitialize   bool   `json:"auto_initialize"`
			AutoUpload       bool   `json:"auto_upload"`
			ChooseFolderHint string `json:"choose_folder_hint"`
			ExplicitRepoHint string `json:"explicit_repo_hint"`
			ExplicitRepoCmd  string `json:"explicit_repo_cmd"`
		} `json:"recovery"`
		ReadOnly bool `json:"read_only"`
	}

	queryDiscovery := func(t *testing.T, scanDir string) (int, discoveryPayload, snapshot.Snapshot) {
		t.Helper()
		h := NewHandler(Options{
			Provider: &MultiSQLiteProvider{ScanDirs: []string{scanDir}},
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/repositories", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/v1/repositories = %d (%s)", rec.Code, rec.Body.String())
		}
		var reposResp struct {
			Repositories []snapshot.RepositorySummary `json:"repositories"`
			ReadOnly     bool                         `json:"read_only"`
			Discovery    *discoveryPayload            `json:"discovery"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &reposResp); err != nil {
			t.Fatalf("decode /api/v1/repositories: %v", err)
		}
		if reposResp.Discovery == nil {
			t.Fatalf("GET /api/v1/repositories omitted discovery diagnostics: %s", rec.Body.String())
		}
		recSnap := httptest.NewRecorder()
		h.ServeHTTP(recSnap, localRequest(http.MethodGet, "/api/v1/snapshot", nil))
		if recSnap.Code != http.StatusOK {
			t.Fatalf("GET /api/v1/snapshot = %d (%s)", recSnap.Code, recSnap.Body.String())
		}
		var snap snapshot.Snapshot
		if err := json.Unmarshal(recSnap.Body.Bytes(), &snap); err != nil {
			t.Fatalf("decode /api/v1/snapshot: %v", err)
		}
		return len(reposResp.Repositories), *reposResp.Discovery, snap
	}

	t.Run("missing_root", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "absent-src")
		n, disc, snap := queryDiscovery(t, missing)
		if n != 0 || disc.Status != "missing_root" || disc.IssueCount != 1 {
			t.Fatalf("missing_root got repos=%d disc=%+v", n, disc)
		}
		if len(disc.ScannedPaths) != 1 || disc.ScannedPaths[0] != missing {
			t.Fatalf("expected scanned_paths=[%s], got %v", missing, disc.ScannedPaths)
		}
		if !disc.ReadOnly || !disc.Recovery.ReadOnly || disc.Recovery.AutoInitialize || disc.Recovery.AutoUpload {
			t.Fatalf("discovery recovery must be strictly read-only: %+v", disc.Recovery)
		}
		if !strings.Contains(strings.ToLower(disc.Recovery.ChooseFolderHint), "choose") || !strings.Contains(disc.Recovery.ExplicitRepoHint, "--repo") {
			t.Fatalf("expected Choose folder and --repo recovery hints: %+v", disc.Recovery)
		}
		if snap.Source.LocalState != snapshot.LocalSourceMissing {
			t.Fatalf("snapshot local_state=%q, want %q", snap.Source.LocalState, snapshot.LocalSourceMissing)
		}
	})

	t.Run("unreadable_root", func(t *testing.T) {
		locked := filepath.Join(t.TempDir(), "locked-src")
		if err := os.MkdirAll(locked, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(locked, 0o000); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(locked, 0o755) }()

		n, disc, snap := queryDiscovery(t, locked)
		if n != 0 || disc.Status != "unreadable_root" || disc.IssueCount != 1 {
			t.Fatalf("unreadable_root got repos=%d disc=%+v", n, disc)
		}
		if snap.Source.LocalState != snapshot.LocalSourceInaccessible {
			t.Fatalf("snapshot local_state=%q, want %q", snap.Source.LocalState, snapshot.LocalSourceInaccessible)
		}
	})

	t.Run("empty", func(t *testing.T) {
		emptyDir := t.TempDir()
		n, disc, snap := queryDiscovery(t, emptyDir)
		if n != 0 || disc.Status != "empty" || disc.IssueCount != 0 {
			t.Fatalf("empty got repos=%d disc=%+v", n, disc)
		}
		if snap.Source.LocalState != snapshot.LocalSourceEmptyScan {
			t.Fatalf("snapshot local_state=%q, want %q", snap.Source.LocalState, snapshot.LocalSourceEmptyScan)
		}
	})

	t.Run("partial_error", func(t *testing.T) {
		mixed := t.TempDir()
		seedGitDecapodRepo(t, filepath.Join(mixed, "readable-proj"))
		broken := filepath.Join(mixed, "unreadable-proj")
		if err := os.MkdirAll(broken, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(broken, 0o000); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(broken, 0o755) }()

		n, disc, snap := queryDiscovery(t, mixed)
		if n != 1 || disc.Status != "partial_error" || disc.DiscoveredCount != 1 || disc.IssueCount != 1 {
			t.Fatalf("partial_error got repos=%d disc=%+v", n, disc)
		}
		if len(disc.Issues) != 1 || disc.Issues[0].Scope != "entry" || disc.Issues[0].Entry != "unreadable-proj" {
			t.Fatalf("expected structured entry issue for unreadable-proj, got %+v", disc.Issues)
		}
		if snap.Source.LocalState != snapshot.LocalSourceReady || snap.Source.Freshness != "live" {
			t.Fatalf("readable project snapshot must remain live/ready on partial_error: %+v", snap.Source)
		}
		if snap.Source.Discovery == nil || snap.Source.Discovery.Status != snapshot.DiscoveryStatusPartialError {
			t.Fatalf("readable project snapshot should attach partial_error discovery diagnostics: %+v", snap.Source.Discovery)
		}

		// Verify /api/v1/horizon, /api/v1/health, and /api/codebase/v1/ecosystem all surface partial_error cleanly.
		h := NewHandler(Options{Provider: &MultiSQLiteProvider{ScanDirs: []string{mixed}}})
		for _, ep := range []string{"/api/v1/horizon", "/api/v1/health", "/api/codebase/v1/ecosystem"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(http.MethodGet, ep, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s = %d (%s)", ep, rec.Code, rec.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode %s: %v", ep, err)
			}
			d, _ := body["discovery"].(map[string]any)
			if d == nil || d["status"] != "partial_error" {
				t.Fatalf("GET %s missing partial_error discovery payload: %s", ep, rec.Body.String())
			}
		}

		// Verify remote_view keeps the authorized readable repo AND never leaks local host scan paths.
		mp := &MultiSQLiteProvider{ScanDirs: []string{mixed}}
		repos, listErr := mp.ListRepositories(context.Background())
		var scanErr *sqliteadapter.ScanError
		if len(repos) != 1 || !errors.As(listErr, &scanErr) {
			t.Fatalf("expected 1 readable repo with ScanError, got len=%d err=%v", len(repos), listErr)
		}
		const rvToken = "remote-view-token-discovery-partial-102"
		rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
			SchemaVersion: RemoteViewSchemaVersion,
			Enabled:       true,
			OrgID:         "org-test",
			AllowedHosts:  []string{"dm.example.com"},
			Tokens: []RemoteViewTokenSpec{
				{
					TokenID:      "tok-102",
					Token:        rvToken,
					Principal:    "reviewer@example.invalid",
					OrgID:        "org-test",
					AllowedRepos: []string{repos[0].ID},
					ExpiresAt:    time.Now().UTC().Add(time.Hour),
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		rh := NewHandler(Options{Provider: mp, RemoteView: rvAuth})
		for _, ep := range []string{"/api/v1/repositories", "/api/v1/horizon", "/api/v1/health", "/api/v1/snapshot"} {
			req := httptest.NewRequest(http.MethodGet, "https://dm.example.com"+ep, nil)
			req.Header.Set("Authorization", "Bearer "+rvToken)
			rec := httptest.NewRecorder()
			rh.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("remote GET %s = %d (%s)", ep, rec.Code, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), mixed) || strings.Contains(rec.Body.String(), `"discovery"`) {
				t.Fatalf("remote GET %s leaked host discovery paths: %s", ep, rec.Body.String())
			}
		}
	})
}

func TestHealthExposesBuildCommitAndTime(t *testing.T) {
	hExplicit := NewHandler(Options{
		Provider:    &FixtureProvider{},
		Version:     "5.2.0",
		BuildCommit: "a1b2c3d4",
		BuildTime:   "2026-12-26T04:00:00Z",
	})
	rec := httptest.NewRecorder()
	hExplicit.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health = %d, want 200", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal health: %v", err)
	}
	if body["version"] != "5.2.0" {
		t.Fatalf("version = %v, want 5.2.0", body["version"])
	}
	if body["build_commit"] != "a1b2c3d4" {
		t.Fatalf("build_commit = %v, want a1b2c3d4", body["build_commit"])
	}
	if body["build_time"] != "2026-12-26T04:00:00Z" {
		t.Fatalf("build_time = %v, want 2026-12-26T04:00:00Z", body["build_time"])
	}

	hDefault := NewHandler(Options{Provider: &FixtureProvider{}})
	recDef := httptest.NewRecorder()
	hDefault.ServeHTTP(recDef, localRequest(http.MethodGet, "/api/v1/health", nil))
	if recDef.Code != http.StatusOK {
		t.Fatalf("default GET /api/v1/health = %d, want 200", recDef.Code)
	}
	var defBody map[string]any
	if err := json.Unmarshal(recDef.Body.Bytes(), &defBody); err != nil {
		t.Fatalf("unmarshal default health: %v", err)
	}
	commitStr, _ := defBody["build_commit"].(string)
	if strings.TrimSpace(commitStr) == "" {
		t.Fatalf("default /api/v1/health must populate build_commit, got %+v", defBody)
	}
}
