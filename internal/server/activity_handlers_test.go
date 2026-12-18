package server

import (
	"bufio"
	"context"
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

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	_ "modernc.org/sqlite"
)

func setupServerActivitySQLiteRepo(t *testing.T, base time.Time) (string, string) {
	t.Helper()
	repoRoot := t.TempDir()
	dataDir := filepath.Join(repoRoot, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("mkdir data dir: %v", err)
	}
	dbPath := filepath.Join(dataDir, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	ts := func(d time.Duration) string { return base.Add(d).UTC().Format(time.RFC3339) }
	schema := `
		CREATE TABLE tasks (
			id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT,
			owner TEXT, assigned_to TEXT, lease_expires_at TEXT, lease_generation INTEGER,
			lease_lifecycle TEXT, intent_anchor TEXT, revision INTEGER,
			created_at TEXT, updated_at TEXT, completed_at TEXT
		);
		CREATE TABLE authoring_bindings (
			worktree_id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, branch TEXT,
			lease_generation INTEGER, updated_at TEXT
		);
		CREATE TABLE agents (
			agent_id TEXT PRIMARY KEY, trust_level TEXT, last_seen TEXT, status TEXT, updated_at TEXT
		);
		CREATE TABLE events (
			event_id TEXT, seq INTEGER, ts TEXT, stream TEXT, subject_kind TEXT,
			subject_id TEXT, event_type TEXT, actor TEXT, payload TEXT
		);
		CREATE TABLE request_dedupe (
			request_id TEXT PRIMARY KEY, status TEXT, result_envelope TEXT, created_at TEXT
		);
		CREATE TABLE proof_events (
			event_id TEXT PRIMARY KEY, claim_id TEXT, ts TEXT, surface TEXT, result TEXT
		);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	rows := []struct {
		q    string
		args []any
	}{
		{
			`INSERT INTO tasks VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			[]any{"task_srv_1", "Deliver read-only activity endpoint", "Bounded timeline", "in_progress", "high", "worker-alpha", "worker-alpha", ts(30 * time.Minute), 2, "claimed", "intent:activity-api", 4, ts(-50 * time.Minute), ts(-5 * time.Minute), ""},
		},
		{
			`INSERT INTO tasks VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			[]any{"task_srv_2", "Audit causal action receipts", "Replay fixture", "blocked", "high", "worker-beta", "worker-beta", ts(25 * time.Minute), 1, "claimed", "intent:receipt-audit", 2, ts(-45 * time.Minute), ts(-7 * time.Minute), ""},
		},
		{
			`INSERT INTO authoring_bindings VALUES (?,?,?,?,?,?)`,
			[]any{"wt_srv_alpha", "task_srv_1", "worker-alpha", "agent/worker-alpha/task_srv_1", 2, ts(-5 * time.Minute)},
		},
		{
			`INSERT INTO agents VALUES (?,?,?,?,?)`,
			[]any{"worker-alpha", "verified", ts(-2 * time.Minute), "active", ts(-2 * time.Minute)},
		},
		{
			`INSERT INTO agents VALUES (?,?,?,?,?)`,
			[]any{"worker-beta", "verified", ts(-4 * time.Minute), "active", ts(-4 * time.Minute)},
		},
		{

			`INSERT INTO agents VALUES (?,?,?,?,?)`,
			[]any{"worker-mystery", "basic", ts(-1 * time.Minute), "active", ts(-1 * time.Minute)},
		},
		{
			`INSERT INTO events VALUES (?,?,?,?,?,?,?,?,?)`,
			[]any{"srv_evt_1", 1, ts(-25 * time.Minute), "governance", "task", "task_srv_1", "consultation.recorded", "worker-alpha", `{"summary":"Consulted core/DECAPOD"}`},
		},
		{
			`INSERT INTO events VALUES (?,?,?,?,?,?,?,?,?)`,
			[]any{"srv_evt_2", 1, ts(-20 * time.Minute), "work", "task", "task_srv_2", "task.blocked", "worker-beta", `{"summary":"Blocked on action receipt witness"}`},
		},
		{
			`INSERT INTO events VALUES (?,?,?,?,?,?,?,?,?)`,
			[]any{"srv_evt_3", 2, ts(-15 * time.Minute), "work", "task", "task_srv_1", "task.handoff", "worker-alpha", `{"summary":"Handed off audit review to worker-beta","target_agent":"worker-beta"}`},
		},
		{
			`INSERT INTO request_dedupe VALUES (?,?,?,?)`,
			[]any{"action_admission_decision:srv_denied", "denied", `{"seq":1,"actor":"worker-beta","task_id":"task_srv_2","action_state":"denied","admission_state":"denied","effect_outcome":"denied","causal_parent_id":"srv_evt_2","idempotency_key":"idem-srv-1","custody_identity":"worker-beta:gen1","receipt_ref":"rcpt:srv:denied","receipt_version":"dactyl.receipt.v1","summary":"Denied disallowed write"}`, ts(-12 * time.Minute)},
		},
		{
			`INSERT INTO request_dedupe VALUES (?,?,?,?)`,
			[]any{"action_execution_witness:srv_completed", "completed", `{"seq":2,"actor":"worker-alpha","task_id":"task_srv_1","action_state":"completed","admission_state":"admitted","effect_outcome":"completed","causal_parent_id":"srv_evt_1","idempotency_key":"idem-srv-2","custody_identity":"worker-alpha:gen2","receipt_ref":"rcpt:srv:completed","receipt_version":"dactyl.receipt.v1","summary":"Completed read-only validation"}`, ts(-10 * time.Minute)},
		},
		{
			`INSERT INTO request_dedupe VALUES (?,?,?,?)`,
			[]any{"action_reconcile_receipt:srv_timeout", "timeout", `{"seq":3,"actor":"worker-beta","task_id":"task_srv_2","action_state":"admitted","admission_state":"admitted","effect_outcome":"unknown","causal_parent_id":"srv_evt_3","idempotency_key":"idem-srv-3","custody_identity":"worker-beta:gen1","receipt_ref":"rcpt:srv:timeout","receipt_version":"dactyl.receipt.v1","delayed_ms":9000,"timed_out":true,"summary":"Timed out after admission; outcome unknown"}`, ts(-8 * time.Minute)},
		},
		{
			`INSERT INTO request_dedupe VALUES (?,?,?,?)`,
			[]any{"action_execution_witness:srv_ooo", "completed", `{"seq":4,"actor":"worker-alpha","task_id":"task_srv_1","action_state":"completed","admission_state":"admitted","effect_outcome":"completed","causal_parent_id":"action_execution_witness:srv_completed","idempotency_key":"idem-srv-4","custody_identity":"worker-alpha:gen2","receipt_ref":"rcpt:srv:ooo","receipt_version":"dactyl.receipt.v1","delayed_ms":2100,"delivered_out_of_order":true,"summary":"Out-of-order receipt"}`, ts(-11 * time.Minute)},
		},
	}
	for _, r := range rows {
		if _, err := db.Exec(r.q, r.args...); err != nil {
			t.Fatalf("insert row: %v", err)
		}
	}
	return repoRoot, dbPath
}

func TestActivityEndpointsReadOnlyVerbsAndParameterValidation(t *testing.T) {
	handler := NewHandler(Options{Provider: &FixtureProvider{}})

	for _, ep := range []string{"/api/v1/activity", "/api/scene/v1/activity"} {

		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			req := httptest.NewRequest(method, "http://127.0.0.1"+ep, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s expected 405, got %d", method, ep, rec.Code)
			}
			if rec.Header().Get("Allow") != "GET, HEAD" {
				t.Fatalf("%s %s expected Allow: GET, HEAD, got %q", method, ep, rec.Header().Get("Allow"))
			}
		}

		for _, method := range []string{http.MethodGet, http.MethodHead} {
			req := httptest.NewRequest(method, "http://127.0.0.1"+ep, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s %s expected 200, got %d (%s)", method, ep, rec.Code, rec.Body.String())
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("%s %s missing Cache-Control: no-store", method, ep)
			}
			if rec.Header().Get("Content-Security-Policy") != StrictCSP {
				t.Fatalf("%s %s missing strict CSP", method, ep)
			}
			if method == http.MethodHead && rec.Body.Len() != 0 {
				t.Fatalf("HEAD %s must return empty body, got %d bytes", ep, rec.Body.Len())
			}
		}

		badQueries := []string{
			"repo=bad%20repo",
			"limit=0",
			"limit=501",
			"limit=abc",
			"since=not-a-time",
			"until=not-a-time",
			"freeze_at=not-a-time",
			"since=2026-12-11T05:00:00Z&until=2026-12-11T04:00:00Z",
			"since=2026-12-11T05:00:00Z&freeze_at=2026-12-11T04:00:00Z",
			"cursor=bogus-cursor",
			"kind=bogus_kind",
			"agent=bad%20agent!",
		}
		for _, qs := range badQueries {
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+ep+"?"+qs, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("GET %s?%s expected 400, got %d (%s)", ep, qs, rec.Code, rec.Body.String())
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("GET %s?%s error missing Cache-Control: no-store", ep, qs)
			}
		}

		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+ep+"?repo=unknown-repo", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s?repo=unknown-repo expected 404, got %d", ep, rec.Code)
		}
	}
}

func TestActivityEndpointsMultiAgentRestartFreezePaginationAndSSEReconnect(t *testing.T) {
	base := time.Now().UTC().Truncate(time.Second)
	repoRoot, dbPath := setupServerActivitySQLiteRepo(t, base)

	newServer := func() *httptest.Server {
		return httptest.NewServer(NewHandler(Options{
			Provider:        &SQLiteProvider{Reader: sqliteadapter.New(repoRoot)},
			SSEPollInterval: 20 * time.Millisecond,
		}))
	}

	fetchActivity := func(baseURL, path string, params url.Values) snapshot.LiveActivityResponse {
		t.Helper()
		u := baseURL + path
		if len(params) > 0 {
			u += "?" + params.Encode()
		}
		resp, err := http.Get(u)
		if err != nil {
			t.Fatalf("GET %s: %v", u, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status=%d", u, resp.StatusCode)
		}
		var out snapshot.LiveActivityResponse
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("decode %s: %v", u, err)
		}
		return out
	}

	srv1 := newServer()
	defer srv1.Close()

	v1 := fetchActivity(srv1.URL, "/api/v1/activity", url.Values{"limit": {"50"}})
	sceneAct := fetchActivity(srv1.URL, "/api/scene/v1/activity", url.Values{"limit": {"50"}})
	if v1.SchemaVersion != snapshot.LiveActivitySchemaVersion || sceneAct.SchemaVersion != snapshot.LiveActivitySchemaVersion {
		t.Fatalf("unexpected schema versions: %q / %q", v1.SchemaVersion, sceneAct.SchemaVersion)
	}
	if sceneAct.Source.SceneScope == "" {
		t.Fatalf("expected non-empty scene_scope on /api/scene/v1/activity")
	}
	if v1.Source.SourceIdentity != sceneAct.Source.SourceIdentity {
		t.Fatalf("source_identity mismatch between v1 and scene endpoints: %q vs %q", v1.Source.SourceIdentity, sceneAct.Source.SourceIdentity)
	}

	var foundUnknown bool
	for _, obj := range v1.Objectives {
		if obj.AgentID == "worker-mystery" {
			foundUnknown = true
			if obj.ObjectiveStatus != "unknown" || obj.Objective != "unknown" {
				t.Fatalf("worker-mystery must display unknown objective, got %+v", obj)
			}
		}
	}
	if !foundUnknown {
		t.Fatalf("missing worker-mystery in objectives")
	}

	seen := map[string]bool{}
	cursor := ""
	totalPaged := 0
	for i := 0; i < 20; i++ {
		params := url.Values{"limit": {"2"}}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		page := fetchActivity(srv1.URL, "/api/v1/activity", params)
		for _, ev := range page.Events {
			if seen[ev.EventIdentity] {
				t.Fatalf("duplicate event_identity across pagination: %s", ev.EventIdentity)
			}
			seen[ev.EventIdentity] = true
			totalPaged++
		}
		if !page.Window.HasMore {
			break
		}
		cursor = page.Window.NextCursor
	}
	if totalPaged != len(v1.Events) {
		t.Fatalf("pagination total mismatch: paged=%d full=%d", totalPaged, len(v1.Events))
	}

	idByRecord := map[string]string{}
	for _, ev := range v1.Events {
		idByRecord[ev.Origin+":"+ev.RecordID] = ev.EventIdentity
	}
	filtered := fetchActivity(srv1.URL, "/api/v1/activity", url.Values{
		"kind":  {"action_ledger"},
		"agent": {"worker-beta"},
	})
	if len(filtered.Events) != 2 {
		t.Fatalf("expected 2 action_ledger events for worker-beta (denied + timeout), got %d", len(filtered.Events))
	}
	for _, ev := range filtered.Events {
		if ev.EventIdentity != idByRecord[ev.Origin+":"+ev.RecordID] {
			t.Fatalf("event_identity drifted under filters for %s", ev.RecordID)
		}
	}

	freezeAt := base.Add(-5 * time.Minute).Format(time.RFC3339)
	frozenBefore := fetchActivity(srv1.URL, "/api/v1/activity", url.Values{"freeze_at": {freezeAt}, "limit": {"50"}})
	if !frozenBefore.Window.Frozen {
		t.Fatalf("expected frozen=true")
	}
	resumeCursor := v1.Window.ResumeCursor

	srv1.Close()
	srv2 := newServer()
	defer srv2.Close()

	afterRestart := fetchActivity(srv2.URL, "/api/v1/activity", url.Values{"limit": {"50"}})
	if afterRestart.Source.SourceIdentity != v1.Source.SourceIdentity || afterRestart.Window.SnapshotDigest != v1.Window.SnapshotDigest {
		t.Fatalf("server restart drifted identity/digest: before=(%s,%s) after=(%s,%s)",
			v1.Source.SourceIdentity, v1.Window.SnapshotDigest,
			afterRestart.Source.SourceIdentity, afterRestart.Window.SnapshotDigest)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	sseReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv2.URL+"/api/v1/events", nil)
	sseResp, err := http.DefaultClient.Do(sseReq)
	if err != nil {
		t.Fatalf("open SSE: %v", err)
	}
	defer sseResp.Body.Close()

	go func() {
		time.Sleep(60 * time.Millisecond)
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			return
		}
		_, _ = db.Exec(`INSERT INTO events VALUES (?,?,?,?,?,?,?,?,?)`,
			"srv_evt_live_post_freeze", 3, base.Add(-1*time.Minute).Format(time.RFC3339),
			"work", "task", "task_srv_2", "task.unblocked", "worker-beta",
			`{"summary":"Unblocked after live receipt verification"}`)
		_ = db.Close()
	}()

	var gotChanged bool
	var sseActivityCursor string
	scanner := bufio.NewScanner(sseResp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data: ") {
			var n snapshotNotification
			if json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &n) == nil && n.ActivityCursor != "" {
				sseActivityCursor = n.ActivityCursor
			}
		}
		if line == "event: snapshot_changed" {
			gotChanged = true
			break
		}
	}
	if !gotChanged || !strings.HasPrefix(sseActivityCursor, "after:v1:") {
		t.Fatalf("expected SSE snapshot_changed with canonical activity_cursor, got changed=%v cursor=%q", gotChanged, sseActivityCursor)
	}

	frozenAfter := fetchActivity(srv2.URL, "/api/v1/activity", url.Values{"freeze_at": {freezeAt}, "limit": {"50"}})
	if frozenAfter.Window.SnapshotDigest != frozenBefore.Window.SnapshotDigest || len(frozenAfter.Events) != len(frozenBefore.Events) {
		t.Fatalf("live event mutated frozen snapshot: before=(%s,%d) after=(%s,%d)",
			frozenBefore.Window.SnapshotDigest, len(frozenBefore.Events),
			frozenAfter.Window.SnapshotDigest, len(frozenAfter.Events))
	}

	resumed := fetchActivity(srv2.URL, "/api/v1/activity", url.Values{"cursor": {resumeCursor}, "limit": {"50"}})
	if len(resumed.Events) != 1 || resumed.Events[0].RecordID != "srv_evt_live_post_freeze" {
		t.Fatalf("expected 1 new event on reconnect resume, got %+v", resumed.Events)
	}
	if seen[resumed.Events[0].EventIdentity] {
		t.Fatalf("resumed event duplicated already-seen event_identity %s", resumed.Events[0].EventIdentity)
	}
}
