package eval

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/server"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	_ "modernc.org/sqlite"
)

func TestScaleBaselineAndEmpiricalBudgets(t *testing.T) {
	ctx := context.Background()
	repoRoot := t.TempDir()
	spec := DefaultScaleFixtureSpec()

	fixture, err := BuildScaleFixture(repoRoot, spec)
	if err != nil {
		t.Fatalf("BuildScaleFixture: %v", err)
	}
	if fixture.DBBytes == 0 {
		t.Fatal("expected non-zero SQLite database file size")
	}

	report, err := RunScaleBaseline(ctx, fixture, EmpiricalBudgetCeilings())
	if err != nil {
		t.Fatalf("RunScaleBaseline: %v", err)
	}

	raw, _ := json.MarshalIndent(report, "", "  ")
	t.Logf("SCALE_BASELINE_REPORT:\n%s", string(raw))

	for _, b := range report.Budgets {
		t.Logf("BUDGET %-18s measured=%8.2f %-10s budget<=%8.2f %-10s pass=%v (%s)",
			b.Name, b.Measured, b.Unit, b.Budget, b.Unit, b.Passed, b.Rationale)
		if !b.Passed {
			t.Errorf("empirical budget %q exceeded: measured %.2f %s > budget %.2f %s",
				b.Name, b.Measured, b.Unit, b.Budget, b.Unit)
		}
	}
}

func TestOperationalReliabilityRestartAndCursorLoss(t *testing.T) {
	repoRoot := t.TempDir()
	spec := ScaleFixtureSpec{
		Name:       "restart_cursor_loss_fixture",
		Agents:     4,
		Workspaces: 4,
		Tasks:      40,
		Events:     200,
		Proofs:     12,
		Knowledge:  8,
	}
	fixture, err := BuildScaleFixture(repoRoot, spec)
	if err != nil {
		t.Fatalf("BuildScaleFixture: %v", err)
	}

	startServer := func() *httptest.Server {
		return httptest.NewServer(server.NewHandler(server.Options{
			Provider:        &server.SQLiteProvider{Reader: sqliteadapter.New(repoRoot)},
			Version:         "4.4.1-restart-test",
			SSEPollInterval: 20 * time.Millisecond,
		}))
	}

	readSSEFrames := func(baseURL, lastEventID string, maxFrames int) ([]string, []map[string]any, []string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/events", nil)
		if err != nil {
			t.Fatal(err)
		}
		if lastEventID != "" {
			req.Header.Set("Last-Event-ID", lastEventID)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected SSE status: %d", resp.StatusCode)
		}

		var events []string
		var payloads []map[string]any
		var ids []string
		scanner := bufio.NewScanner(resp.Body)
		var curEvent, curID string
		var curData map[string]any
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				if curEvent != "" {
					events = append(events, curEvent)
					payloads = append(payloads, curData)
					ids = append(ids, curID)
					curEvent, curID, curData = "", "", nil
					if len(events) >= maxFrames {
						break
					}
				}
				continue
			}
			switch {
			case strings.HasPrefix(line, "event: "):
				curEvent = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "id: "):
				curID = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "data: "):
				var m map[string]any
				if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &m); err != nil {
					t.Fatalf("invalid SSE JSON: %v", err)
				}
				curData = m
			}
		}
		return events, payloads, ids
	}

	srv1 := startServer()
	evs1, _, ids1 := readSSEFrames(srv1.URL, "", 1)
	if len(evs1) != 1 || evs1[0] != "connected" || len(ids1[0]) != 64 {
		t.Fatalf("expected initial connected frame, got events=%v ids=%v", evs1, ids1)
	}
	staleSSECursor := ids1[0]

	pResp1, err := http.Get(srv1.URL + "/api/v1/events/page?limit=20")
	if err != nil {
		t.Fatal(err)
	}
	var page1 sqliteadapter.EventPage
	if err := json.NewDecoder(pResp1.Body).Decode(&page1); err != nil {
		pResp1.Body.Close()
		t.Fatal(err)
	}
	pResp1.Body.Close()
	if page1.Returned != 20 || page1.MaxSeq != 200 || page1.CursorReset {
		t.Fatalf("unexpected initial event page: %+v", page1)
	}

	srv1.Close()
	for seq := int64(201); seq <= 215; seq++ {
		if err := AppendSyntheticEvent(fixture.DBPath, seq, fmt.Sprintf("offline-commit-%d", seq)); err != nil {
			t.Fatalf("AppendSyntheticEvent(%d): %v", seq, err)
		}
	}

	srv2 := startServer()
	defer srv2.Close()

	evs2, payloads2, ids2 := readSSEFrames(srv2.URL, staleSSECursor, 2)
	if len(evs2) != 2 || evs2[0] != "connected" || evs2[1] != "cursor_reset" {
		t.Fatalf("expected connected + cursor_reset frames after restart/advance, got events=%v payloads=%+v", evs2, payloads2)
	}
	if payloads2[0]["cursor_status"] != "superseded" || payloads2[0]["resync_required"] != true {
		t.Fatalf("expected superseded + resync_required on connected frame, got %+v", payloads2[0])
	}
	if payloads2[1]["cursor_status"] != "cursor_reset" || payloads2[1]["resync_required"] != true {
		t.Fatalf("expected explicit cursor_reset payload, got %+v", payloads2[1])
	}
	if ids2[0] == staleSSECursor {
		t.Fatal("new SSE cursor after ledger advance must differ from stale cursor")
	}

	pResp2, err := http.Get(srv2.URL + "/api/v1/events/page?limit=50&cursor=" + page1.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	var page2 sqliteadapter.EventPage
	if err := json.NewDecoder(pResp2.Body).Decode(&page2); err != nil {
		pResp2.Body.Close()
		t.Fatal(err)
	}
	pResp2.Body.Close()
	if page2.CursorReset || page2.Returned != 15 || page2.MinSeq != 201 || page2.MaxSeq != 215 {
		t.Fatalf("expected seamless post-restart forward catch-up 201..215, got %+v", page2)
	}
	for i, ev := range page2.Events {
		if ev.Seq != int64(201+i) {
			t.Fatalf("chronology gap/inversion at %d: got seq %d, want %d", i, ev.Seq, 201+i)
		}
	}

	pRespBad, err := http.Get(srv2.URL + "/api/v1/events/page?limit=15&cursor=corrupt-cursor-token")
	if err != nil {
		t.Fatal(err)
	}
	var pageReset sqliteadapter.EventPage
	if err := json.NewDecoder(pRespBad.Body).Decode(&pageReset); err != nil {
		pRespBad.Body.Close()
		t.Fatal(err)
	}
	pRespBad.Body.Close()
	if !pageReset.CursorReset || pageReset.CursorStatus != "cursor_reset" || pageReset.CursorResetReason != "cursor_malformed" {
		t.Fatalf("expected explicit cursor_reset on malformed cursor, got %+v", pageReset)
	}
	if pageReset.Returned != 15 || pageReset.MinSeq != 201 || pageReset.MaxSeq != 215 {
		t.Fatalf("expected bounded resync window 201..215, got %+v", pageReset)
	}
}

func TestOperationalReliabilityCorruptedAndIncompleteDegradation(t *testing.T) {
	ctx := context.Background()

	corruptRepo := t.TempDir()
	corruptDB := filepath.Join(corruptRepo, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(corruptDB), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(corruptDB, []byte("corrupted-non-sqlite-bytes-000111222"), 0o644); err != nil {
		t.Fatal(err)
	}
	corruptSnap, _ := sqliteadapter.New(corruptRepo).ReadSnapshot(ctx)
	if corruptSnap.Source.Freshness != "disconnected" || corruptSnap.Source.LocalState != snapshot.LocalSourceStoreUnreadable || len(corruptSnap.Tasks) != 0 || len(corruptSnap.Proofs) != 0 {
		t.Fatalf("corrupted SQLite must degrade to disconnected without records, got %+v", corruptSnap.Source)
	}

	partialRepo := t.TempDir()
	partialDBPath := filepath.Join(partialRepo, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(partialDBPath), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", partialDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE events (event_id TEXT, seq INTEGER, ts TEXT, stream TEXT, subject_kind TEXT, subject_id TEXT, event_type TEXT, actor TEXT, payload TEXT);
		INSERT INTO events VALUES ('e1', 1, '2026-12-11T00:00:00Z', 'work', 'task', 't1', 'task.updated', 'agent-1', '{"summary":"ok"}');
		INSERT INTO events VALUES ('e2', 2, '2026-12-11T00:00:01Z', 'work', 'task', 't1', 'task.updated', 'agent-1', '{broken json');
	`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()

	partialReader := sqliteadapter.New(partialRepo)
	partialSnap, err := partialReader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatalf("partial snapshot should degrade cleanly: %v", err)
	}
	if partialSnap.Source.Freshness != "degraded" || partialSnap.EventCoverage == nil || partialSnap.EventCoverage.InvalidPayloads != 1 {
		t.Fatalf("expected degraded freshness and invalid_payloads=1 on partial DB, got freshness=%q coverage=%+v notice=%q",
			partialSnap.Source.Freshness, partialSnap.EventCoverage, partialSnap.Source.Notice)
	}
	partialPage, err := partialReader.ReadEventPage(ctx, sqliteadapter.EventPageOptions{Limit: 10})
	if err != nil {
		t.Fatalf("partial ReadEventPage: %v", err)
	}
	if partialPage.Freshness != "degraded" || partialPage.CorruptedRows != 1 || partialPage.Returned != 1 {
		t.Fatalf("expected degraded event page with 1 corrupted row skipped, got %+v", partialPage)
	}

	snapDir := t.TempDir()
	snapFile := filepath.Join(snapDir, "capture.json")
	fp := &server.FileProvider{Path: snapFile}

	if err := os.WriteFile(snapFile, []byte(`{"schema_version":"darkmatter.snapshot.v1","tasks":[`), 0o644); err != nil {
		t.Fatal(err)
	}
	truncSnap, err := fp.ReadSnapshot(ctx)
	if err != nil || truncSnap.Source.Freshness != "disconnected" || len(truncSnap.Tasks) != 0 {
		t.Fatalf("truncated JSON snapshot must degrade to disconnected, got %+v err=%v", truncSnap.Source, err)
	}

	if err := os.WriteFile(snapFile, []byte(`{"schema_version":"darkmatter.snapshot.v1","source":{"mode":"local_sqlite","freshness":"fabricated_green","read_only":true}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	invalidSnap, err := fp.ReadSnapshot(ctx)
	if err != nil || invalidSnap.Source.Freshness != "disconnected" {
		t.Fatalf("invalid freshness JSON snapshot must fail validation into disconnected, got %+v err=%v", invalidSnap.Source, err)
	}

	validBytes, _ := json.Marshal(snapshot.FixtureSnapshot())
	tmpFile := snapFile + ".tmp"
	if err := os.WriteFile(tmpFile, validBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmpFile, snapFile); err != nil {
		t.Fatal(err)
	}
	recovered, err := fp.ReadSnapshot(ctx)
	if err != nil || !recovered.Source.Replayed || recovered.Source.Freshness == "disconnected" || len(recovered.Tasks) == 0 {
		t.Fatalf("expected atomic valid snapshot replacement to recover cleanly, got %+v err=%v", recovered.Source, err)
	}
}

type blockingSnapshotProvider struct {
	block chan struct{}
}

func (b *blockingSnapshotProvider) Mode() string                      { return "local_sqlite" }
func (b *blockingSnapshotProvider) Watermark(context.Context) string  { return "wm-bp-1" }
func (b *blockingSnapshotProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	select {
	case <-b.block:
	case <-ctx.Done():
		return snapshot.DisconnectedSnapshot("bp", "canceled"), ctx.Err()
	}
	return snapshot.FixtureSnapshot(), nil
}

func TestOperationalReliabilityBackpressureSaturation(t *testing.T) {
	bp := &blockingSnapshotProvider{block: make(chan struct{})}
	ts := httptest.NewServer(server.NewHandler(server.Options{
		Provider:                    bp,
		Version:                     "4.4.1-bp-test",
		SSEPollInterval:             25 * time.Millisecond,
		MaxSSEStreams:               3,
		MaxConcurrentSnapshots:      2,
		SnapshotBackpressureTimeout: 25 * time.Millisecond,
	}))
	defer ts.Close()

	type openStream struct {
		cancel context.CancelFunc
		resp   *http.Response
	}
	streams := make([]openStream, 0, 3)
	for i := 0; i < 3; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/v1/events", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			cancel()
			t.Fatalf("open stream %d: %v", i, err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			cancel()
			t.Fatalf("expected 200 on stream %d, got %d", i, resp.StatusCode)
		}

		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() && sc.Text() != "" {
		}
		streams = append(streams, openStream{cancel: cancel, resp: resp})
	}

	overResp, err := http.Get(ts.URL + "/api/v1/events")
	if err != nil {
		t.Fatal(err)
	}
	var errBody map[string]any
	_ = json.NewDecoder(overResp.Body).Decode(&errBody)
	overResp.Body.Close()
	if overResp.StatusCode != http.StatusTooManyRequests || overResp.Header.Get("Retry-After") == "" || errBody["error"] != "too_many_streams" {
		t.Fatalf("expected 429 too_many_streams with Retry-After, got status=%d retry=%q body=%+v",
			overResp.StatusCode, overResp.Header.Get("Retry-After"), errBody)
	}

	streams[0].cancel()
	streams[0].resp.Body.Close()
	time.Sleep(40 * time.Millisecond)

	ctx4, cancel4 := context.WithCancel(context.Background())
	req4, _ := http.NewRequestWithContext(ctx4, http.MethodGet, ts.URL+"/api/v1/events", nil)
	resp4, err := http.DefaultClient.Do(req4)
	if err != nil {
		cancel4()
		t.Fatalf("reopen stream after release: %v", err)
	}
	if resp4.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after freeing SSE slot, got %d", resp4.StatusCode)
	}
	cancel4()
	resp4.Body.Close()
	for i := 1; i < len(streams); i++ {
		streams[i].cancel()
		streams[i].resp.Body.Close()
	}

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := http.Get(ts.URL + "/api/v1/snapshot")
			if err == nil {
				r.Body.Close()
			}
		}()
	}
	time.Sleep(30 * time.Millisecond)

	satResp, err := http.Get(ts.URL + "/api/v1/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	var satBody map[string]any
	_ = json.NewDecoder(satResp.Body).Decode(&satBody)
	satResp.Body.Close()
	if satResp.StatusCode != http.StatusServiceUnavailable || satResp.Header.Get("Retry-After") == "" || satBody["error"] != "snapshot_backpressure" {
		t.Fatalf("expected 503 snapshot_backpressure with Retry-After, got status=%d retry=%q body=%+v",
			satResp.StatusCode, satResp.Header.Get("Retry-After"), satBody)
	}

	close(bp.block)
	wg.Wait()

	okResp, err := http.Get(ts.URL + "/api/v1/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after snapshot backpressure clears, got %d", okResp.StatusCode)
	}
}

func TestCrossHarness25kActiveSliceScaleBudget(t *testing.T) {
	report, err := RunCrossHarness25kSliceBudget(context.Background(), EmpiricalBudgetCeilings())
	if err != nil {
		t.Fatalf("RunCrossHarness25kSliceBudget: %v", err)
	}
	t.Logf("CROSS_HARNESS_25K_BUDGET: total=%d window=%d p95=%.2fms maxBytes=%d goroutineDelta=%d pass=%v",
		report.TotalSpans, report.WindowSize, report.Latency.P95Ms, report.MaxBodyBytes, report.GoroutineDelta, report.Passed)
	if !report.Passed {
		t.Fatalf("cross-harness 25k active slice exceeded scale budget: %+v", report)
	}
}
