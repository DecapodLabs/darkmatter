package tui_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/server"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/tui"
	_ "modernc.org/sqlite"
)

type staticWebProvider struct {
	snap snapshot.Snapshot
}

func (p staticWebProvider) Mode() string                         { return p.snap.Source.Mode }
func (p staticWebProvider) Watermark(ctx context.Context) string { return p.snap.Source.Watermark }
func (p staticWebProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return p.snap, nil
}

func fetchWebProjection(t *testing.T, snap snapshot.Snapshot) (snapshot.Snapshot, snapshot.HorizonSnapshot) {
	t.Helper()
	h := server.NewHandler(server.Options{
		Provider: staticWebProvider{snap: snap},
		Version:  "test",
	})

	get := func(path string) []byte {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000"+path, nil)
		req.Host = "127.0.0.1:3000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, rec.Code, rec.Body.String())
		}
		return rec.Body.Bytes()
	}

	var webSnap snapshot.Snapshot
	if err := json.Unmarshal(get("/api/v1/snapshot"), &webSnap); err != nil {
		t.Fatalf("unmarshal /api/v1/snapshot: %v", err)
	}
	var webHorizon snapshot.HorizonSnapshot
	if err := json.Unmarshal(get("/api/v1/horizon"), &webHorizon); err != nil {
		t.Fatalf("unmarshal /api/v1/horizon: %v", err)
	}
	return webSnap, webHorizon
}

func buildScenarioSnapshots() []struct {
	name      string
	wantBadge string
	snap      snapshot.Snapshot
} {
	fix := snapshot.FixtureSnapshot()

	quietVerified := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   "2026-12-11T06:00:00Z",
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/quiet-verified",
			Branch:     "main",
			HeadSHA:    "111122223333",
			HeadCommit: "1111222233334444555566667777888899990000",
			Freshness:  "live",
			Watermark:  "seq:10",
			ReadOnly:   true,
		},
		Tasks: []snapshot.Task{
			{
				ID:                "tsk_done_1",
				Title:             "Ship verified projection reader",
				Status:            "done",
				VerificationState: "verified",
				LeaseState:        "none",
				IntentAnchor:      "intent:reader-v1",
			},
		},
		Proofs: []snapshot.Proof{
			{
				ID:             "prf_1",
				Kind:           "task_verification",
				Status:         "verified",
				CandidateSHA:   "1111222233334444555566667777888899990000",
				TargetRef:      "tsk_done_1",
				Summary:        "All tests verified",
				AssuranceClass: "measured_test",
			},
		},
	}
	quietVerified.RecomputeSummary(1)

	busyUnproven := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   "2026-12-11T06:05:00Z",
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/busy-unproven",
			Branch:     "agent/a1/work",
			HeadSHA:    "aaaa1111bbbb",
			Freshness:  "live",
			Watermark:  "seq:22",
			ReadOnly:   true,
		},
		Tasks: []snapshot.Task{
			{
				ID:                "tsk_prog_1",
				Title:             "Active work in flight",
				Status:            "in_progress",
				AssignedTo:        "agent-1",
				LeaseState:        "active",
				VerificationState: "unverified",
			},
			{
				ID:                "tsk_claimed_2",
				Title:             "Completed without independent proof",
				Status:            "done",
				VerificationState: "claimed_unverified",
			},
		},
		Agents: []snapshot.Agent{
			{
				AgentID:          "agent-1",
				Status:           "active",
				CurrentTaskID:    "tsk_prog_1",
				CurrentTaskTitle: "Active work in flight",
				WorkspaceBranch:  "agent/a1/work",
				TrustLevel:       "verified",
			},
		},
	}
	busyUnproven.RecomputeSummary(2)

	attentionRequired := snapshot.FixtureSnapshot()
	attentionRequired.Source.Mode = "local_sqlite"
	attentionRequired.Source.Freshness = "live"
	attentionRequired.Source.Notice = ""
	attentionRequired.Proofs = append(attentionRequired.Proofs, snapshot.Proof{
		ID:             "prf_failed_01",
		Kind:           "proof_event",
		Status:         "failed",
		TargetRef:      "code_01dm_reconc04",
		Summary:        "Envelope policy gate failed",
		AssuranceClass: "gate_check",
	})
	attentionRequired.RecomputeSummary(len(attentionRequired.Events))

	staleObs := attentionRequired
	staleObs.Source.Freshness = "stale"
	staleObs.Source.Watermark = "seq:4208-stale"
	staleObs.RecomputeSummary(len(staleObs.Events))

	replayedObs := quietVerified
	replayedObs.Source.Replayed = true
	replayedObs.Source.CapturedFreshness = "live"
	replayedObs.Source.Freshness = "stale"
	replayedObs.RecomputeSummary(1)

	disconnected := snapshot.DisconnectedSnapshot("DecapodLabs/offline", "Store missing")

	return []struct {
		name      string
		wantBadge string
		snap      snapshot.Snapshot
	}{
		{name: "offline_fixture", wantBadge: "OFFLINE FIXTURE", snap: fix},
		{name: "live_quiet_verified", wantBadge: "REAL PROJECTION", snap: quietVerified},
		{name: "live_busy_unproven", wantBadge: "REAL PROJECTION", snap: busyUnproven},
		{name: "live_attention_required", wantBadge: "REAL PROJECTION", snap: attentionRequired},
		{name: "stale_observation", wantBadge: "REAL PROJECTION", snap: staleObs},
		{name: "replayed_observation", wantBadge: "REAL PROJECTION (REPLAYED)", snap: replayedObs},
		{name: "disconnected", wantBadge: "DISCONNECTED (NO LIVE PROJECTION)", snap: disconnected},
	}
}

func TestWebVsTUIStatusParityAcrossFixtures(t *testing.T) {
	for _, tc := range buildScenarioSnapshots() {
		t.Run(tc.name, func(t *testing.T) {
			webSnap, webHorizon := fetchWebProjection(t, tc.snap)
			if len(webHorizon.Repositories) != 1 {
				t.Fatalf("expected 1 repository in web horizon, got %d", len(webHorizon.Repositories))
			}
			webRepo := webHorizon.Repositories[0]

			proj := tui.Project(tc.snap)

			if proj.SourceBadge != tc.wantBadge {
				t.Fatalf("SourceBadge=%q, want %q", proj.SourceBadge, tc.wantBadge)
			}

			if proj.Posture != webRepo.Posture {
				t.Fatalf("posture mismatch: TUI=%q Web=%q", proj.Posture, webRepo.Posture)
			}
			if webRepo.Dimensions == nil {
				t.Fatalf("web repo missing dimensions")
			}
			if proj.Dimensions != *webRepo.Dimensions {
				t.Fatalf("dimensions mismatch: TUI=%+v Web=%+v", proj.Dimensions, *webRepo.Dimensions)
			}
			if proj.RepositorySummary.HumanAttentionCount != webRepo.HumanAttentionCount {
				t.Fatalf("HumanAttentionCount mismatch: TUI=%d Web=%d",
					proj.RepositorySummary.HumanAttentionCount, webRepo.HumanAttentionCount)
			}
			if proj.RepositorySummary.AttentionCount != webRepo.AttentionCount {
				t.Fatalf("AttentionCount mismatch: TUI=%d Web=%d",
					proj.RepositorySummary.AttentionCount, webRepo.AttentionCount)
			}

			if proj.Snapshot.Source.Freshness != webSnap.Source.Freshness {
				t.Fatalf("freshness mismatch: TUI=%q Web=%q", proj.Snapshot.Source.Freshness, webSnap.Source.Freshness)
			}
			if proj.Snapshot.Summary.TasksVerifiedDone != webSnap.Summary.TasksVerifiedDone ||
				proj.Snapshot.Summary.TasksClaimedDone != webSnap.Summary.TasksClaimedDone ||
				proj.Snapshot.Summary.TasksBlocked != webSnap.Summary.TasksBlocked ||
				proj.Snapshot.Summary.TasksStaleLeased != webSnap.Summary.TasksStaleLeased ||
				proj.Snapshot.Summary.ActiveAgents != webSnap.Summary.ActiveAgents {
				t.Fatalf("summary counts mismatch: TUI=%+v Web=%+v", proj.Snapshot.Summary, webSnap.Summary)
			}

			if (proj.Snapshot.Capsules == nil) != (webSnap.Capsules == nil) {
				t.Fatalf("capsules presence mismatch")
			}
			if proj.Snapshot.Capsules != nil {
				if len(proj.Snapshot.Capsules.Items) != len(webSnap.Capsules.Items) {
					t.Fatalf("capsule count mismatch: TUI=%d Web=%d", len(proj.Snapshot.Capsules.Items), len(webSnap.Capsules.Items))
				}
				for i, wc := range webSnap.Capsules.Items {
					tcCap := proj.Snapshot.Capsules.Items[i]
					if tcCap.ID != wc.ID || tcCap.State != wc.State || tcCap.Title != wc.Title {
						t.Fatalf("capsule[%d] mismatch: TUI=%+v Web=%+v", i, tcCap, wc)
					}
				}
			}

			if got, want := len(proj.ViewRows[tui.ViewAgents]), len(webSnap.Agents)+len(webSnap.Workspaces); got != want {
				t.Fatalf("Agents & Custody rows=%d, want %d", got, want)
			}
			if got, want := len(proj.ViewRows[tui.ViewSpecs]), len(webSnap.Knowledge); got != want {
				t.Fatalf("Specs & Obligations rows=%d, want %d", got, want)
			}
			if got, want := len(proj.ViewRows[tui.ViewProofs]), len(webSnap.Proofs); got != want {
				t.Fatalf("Proofs rows=%d, want %d", got, want)
			}
			for i, wp := range webSnap.Proofs {
				row := proj.ViewRows[tui.ViewProofs][i]
				if row.ID != wp.ID || !strings.Contains(row.Status, wp.Status) {
					t.Fatalf("proof row[%d] mismatch: got (%s, %s), want (%s, %s)", i, row.ID, row.Status, wp.ID, wp.Status)
				}
			}

			m := tui.NewModel(tc.snap, nil, "4.4.1")
			frame := m.Render(140, 40)
			for _, token := range []string{
				"[" + tc.wantBadge + "]",
				"[READ-ONLY]",
				"Posture: " + webRepo.Posture,
				"Freshness: " + webSnap.Source.Freshness,
				"activity=" + webRepo.Dimensions.Activity,
				"assurance=" + webRepo.Dimensions.Assurance,
				"attention=" + webRepo.Dimensions.Attention,
			} {
				if !strings.Contains(frame, token) {
					t.Fatalf("rendered frame missing expected parity token %q:\n%s", token, frame)
				}
			}
		})
	}
}

func TestKeyboardNavigationAllSixViewsInspectorAndRefresh(t *testing.T) {
	ctx := context.Background()
	snap := snapshot.FixtureSnapshot()
	refreshCalls := 0
	src := dynamicSource{fn: func(ctx context.Context) (snapshot.Snapshot, error) {
		refreshCalls++
		next := snap
		next.Source.Watermark = "fixture-seq-4209"
		return next, nil
	}}

	m := tui.NewModel(snap, src, "4.4.1")

	viewKeys := []struct {
		key  tui.Key
		view tui.ViewID
		want string
	}{
		{tui.KeyView1, tui.ViewOverview, "Overview"},
		{tui.KeyView2, tui.ViewCapsules, "Capsules"},
		{tui.KeyView3, tui.ViewAgents, "Agents & Custody"},
		{tui.KeyView4, tui.ViewBlockers, "Blockers & Attention"},
		{tui.KeyView5, tui.ViewSpecs, "Specs & Obligations"},
		{tui.KeyView6, tui.ViewProofs, "Proofs"},
		{tui.KeyView7, tui.ViewBriefing, "Briefing"},
	}
	for _, vk := range viewKeys {
		if quit := m.HandleKey(ctx, vk.key); quit {
			t.Fatalf("unexpected quit on view key %v", vk.key)
		}
		if m.ActiveView != vk.view {
			t.Fatalf("ActiveView=%v, want %v", m.ActiveView, vk.view)
		}
		frame := m.Render(130, 38)
		if !strings.Contains(frame, vk.want) {
			t.Fatalf("frame for view %v missing label %q", vk.view, vk.want)
		}
	}

	m.HandleKey(ctx, tui.KeyNextView)
	if m.ActiveView != tui.ViewOverview {
		t.Fatalf("expected Tab wrap to Overview, got %v", m.ActiveView)
	}
	m.HandleKey(ctx, tui.KeyPrevView)
	if m.ActiveView != tui.ViewBriefing {
		t.Fatalf("expected Shift-Tab wrap to Briefing, got %v", m.ActiveView)
	}
	m.HandleKey(ctx, tui.KeyView6)

	m.HandleKey(ctx, tui.KeyDown)
	if m.Selected[tui.ViewProofs] != 1 {
		t.Fatalf("expected selection 1 after j, got %d", m.Selected[tui.ViewProofs])
	}
	m.HandleKey(ctx, tui.KeyInspect)
	if !m.Inspecting {
		t.Fatalf("expected Inspecting=true after Enter")
	}
	inspFrame := m.Render(130, 40)
	if !strings.Contains(inspFrame, "INSPECTOR: Proof Provenance Anchor") ||
		!strings.Contains(inspFrame, "Candidate SHA:") {
		t.Fatalf("inspector frame missing proof provenance details:\n%s", inspFrame)
	}
	m.HandleKey(ctx, tui.KeyDown)
	if m.InspectorScroll != 1 {
		t.Fatalf("expected inspector scroll=1 after j, got %d", m.InspectorScroll)
	}
	m.HandleKey(ctx, tui.KeyBack)
	if m.Inspecting {
		t.Fatalf("expected Inspecting=false after Esc")
	}

	m.HandleKey(ctx, tui.KeyRefresh)
	if refreshCalls != 1 || m.RefreshCount != 1 {
		t.Fatalf("expected refreshCalls=1, RefreshCount=1, got %d / %d", refreshCalls, m.RefreshCount)
	}
	if m.Projection.Snapshot.Source.Watermark != "fixture-seq-4209" {
		t.Fatalf("expected refreshed watermark fixture-seq-4209, got %q", m.Projection.Snapshot.Source.Watermark)
	}

	if quit := m.HandleKey(ctx, tui.KeyQuit); !quit || !m.QuitRequested {
		t.Fatalf("expected clean quit on q")
	}
}

func TestParseKeySequencesAndZeroMutatingKeys(t *testing.T) {
	cases := []struct {
		in       string
		wantKey  tui.Key
		wantCons int
	}{
		{"1", tui.KeyView1, 1},
		{"6", tui.KeyView6, 1},
		{"7", tui.KeyView7, 1},
		{"\t", tui.KeyNextView, 1},
		{"\x1b[Z", tui.KeyPrevView, 3},
		{"\x1b[A", tui.KeyUp, 3},
		{"\x1b[B", tui.KeyDown, 3},
		{"\x1b[C", tui.KeyNextView, 3},
		{"\x1b[D", tui.KeyPrevView, 3},
		{"j", tui.KeyDown, 1},
		{"k", tui.KeyUp, 1},
		{"\r", tui.KeyInspect, 1},
		{"\x1b", tui.KeyBack, 1},
		{"r", tui.KeyRefresh, 1},
		{"q", tui.KeyQuit, 1},
		{"\x03", tui.KeyQuit, 1},

		{":", tui.KeyNone, 1},
		{"/", tui.KeyNone, 1},
		{"a", tui.KeyNone, 1},
		{"c", tui.KeyNone, 1},
		{"d", tui.KeyNone, 1},
		{"m", tui.KeyNone, 1},
		{"w", tui.KeyNone, 1},
		{"x", tui.KeyNone, 1},
	}
	for _, tc := range cases {
		got, cons := tui.ParseKey([]byte(tc.in))
		if got != tc.wantKey || cons != tc.wantCons {
			t.Fatalf("ParseKey(%q) = (%v, %d), want (%v, %d)", tc.in, got, cons, tc.wantKey, tc.wantCons)
		}
	}
}

func TestDeterministicOnceRenderAndInteractiveRun(t *testing.T) {
	snap := snapshot.FixtureSnapshot()
	src := tui.StaticSource{Snapshot: snap}

	var out1, out2 bytes.Buffer
	if err := tui.Run(context.Background(), tui.RunOptions{
		Source:  src,
		Out:     &out1,
		Once:    true,
		Width:   120,
		Height:  36,
		Version: "4.4.1",
	}); err != nil {
		t.Fatalf("first --once run failed: %v", err)
	}
	if err := tui.Run(context.Background(), tui.RunOptions{
		Source:  src,
		Out:     &out2,
		Once:    true,
		Width:   120,
		Height:  36,
		Version: "4.4.1",
	}); err != nil {
		t.Fatalf("second --once run failed: %v", err)
	}
	if !bytes.Equal(out1.Bytes(), out2.Bytes()) {
		t.Fatalf("expected deterministic byte-identical --once output")
	}

	var interactiveOut bytes.Buffer
	keys := strings.NewReader("2\r\x1b5jj\rrq")
	if err := tui.Run(context.Background(), tui.RunOptions{
		Source:  src,
		In:      keys,
		Out:     &interactiveOut,
		Once:    false,
		Width:   120,
		Height:  42,
		Version: "4.4.1",
	}); err != nil {
		t.Fatalf("interactive Run failed: %v", err)
	}
	rendered := interactiveOut.String()
	for _, must := range []string{
		"[OFFLINE FIXTURE]",
		"Capsule Evidence Anchor",
		"Specs & Obligations",
		"UNRESOLVED: absent from loaded snapshot",
		"Refreshes: 1",
		"STRICTLY READ-ONLY",
	} {
		if !strings.Contains(rendered, must) {
			t.Fatalf("interactive run output missing %q", must)
		}
	}
}

func TestReadOnlySQLiteInspectionSHA256Invariance(t *testing.T) {
	repoDir := t.TempDir()
	dbDir := filepath.Join(repoDir, ".decapod", "data")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dbDir, "decapod.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	stmts := []string{
		`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT, owner TEXT, assigned_to TEXT, component TEXT, intent_anchor TEXT, revision INTEGER, created_at TEXT, updated_at TEXT, completed_at TEXT);`,
		`CREATE TABLE events (event_id TEXT PRIMARY KEY, seq INTEGER, ts TEXT, stream TEXT, kind TEXT, actor TEXT, task_id TEXT, summary TEXT, payload TEXT);`,
		`CREATE TABLE obligations (id TEXT PRIMARY KEY, title TEXT, content TEXT, provenance TEXT, status TEXT, updated_at TEXT);`,
		`INSERT INTO tasks (id, title, description, status, priority, owner, assigned_to, component, intent_anchor, revision, created_at, updated_at, completed_at)
		 VALUES ('tsk_ro_1', 'Read-only invariant verification', 'Confirm zero mutation', 'in_progress', 'high', 'agent-tui', 'agent-tui', 'tui', 'intent:tui-ro', 1, '2026-12-11T05:00:00Z', '2026-12-11T05:30:00Z', '');`,
		`INSERT INTO events (event_id, seq, ts, stream, kind, actor, task_id, summary, payload)
		 VALUES ('evt_ro_1', 1, '2026-12-11T05:30:00Z', 'work', 'task.updated', 'agent-tui', 'tsk_ro_1', 'Started read-only cockpit observation', '{}');`,
		`INSERT INTO obligations (id, title, content, provenance, status, updated_at)
		 VALUES ('obl_ro_1', 'Zero repository writes', 'Never mutate inspected SQLite or git files', 'intent:tui-ro', 'open', '2026-12-11T05:30:00Z');`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			_ = db.Close()
			t.Fatalf("seed sqlite %q: %v", stmt, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	before := hashDirectoryTree(t, repoDir)

	var out bytes.Buffer
	err = tui.Run(context.Background(), tui.RunOptions{
		Source:  tui.NewSQLiteSource(repoDir),
		In:      strings.NewReader("23456\rr1rq"),
		Out:     &out,
		Once:    false,
		Width:   120,
		Height:  36,
		Version: "4.4.1",
	})
	if err != nil {
		t.Fatalf("TUI run against SQLite repo failed: %v", err)
	}

	after := hashDirectoryTree(t, repoDir)
	if before != after {
		t.Fatalf("inspected repository mutated during TUI observation!\nbefore:\n%s\nafter:\n%s", before, after)
	}

	rendered := out.String()
	if !strings.Contains(rendered, "[REAL PROJECTION]") {
		t.Fatalf("expected [REAL PROJECTION] badge for live SQLite repo:\n%s", rendered)
	}
	if !strings.Contains(rendered, "Read-only invariant verification") {
		t.Fatalf("expected seeded SQLite task in rendered output")
	}
}

func TestTerminalEscapeInjectionSanitizedAndIncompatibleSchemaFailsClosed(t *testing.T) {
	snap := snapshot.FixtureSnapshot()
	snap.Tasks[0].Title = "\x1b]0;spoof-title\x07\x1b[31mINJECTED\x1b[0m clean-title"
	snap.RecomputeSummary(len(snap.Events))

	m := tui.NewModel(snap, nil, "4.4.1")
	for _, v := range tui.Views() {
		m.SetView(v.ID)
		frame := m.Render(120, 36)
		if strings.Contains(frame, "\x1b") || strings.Contains(frame, "\x07") {
			t.Fatalf("view %s leaked raw terminal control byte in frame:\n%q", v.Label, frame)
		}
	}

	bad := snapshot.FixtureSnapshot()
	bad.SchemaVersion = "darkmatter.snapshot.v999"
	proj := tui.Project(bad)
	if proj.SourceBadge != "DISCONNECTED (NO LIVE PROJECTION)" || proj.Posture != "disconnected" {
		t.Fatalf("expected disconnected fail-closed projection, got badge=%q posture=%q", proj.SourceBadge, proj.Posture)
	}
	if len(proj.Snapshot.Tasks) != 0 || len(proj.Snapshot.Proofs) != 0 {
		t.Fatalf("incompatible schema leaked %d tasks / %d proofs", len(proj.Snapshot.Tasks), len(proj.Snapshot.Proofs))
	}
}

func TestTUIBriefingViewSeparatedStates139(t *testing.T) {
	if vid, ok := tui.ParseView("briefing"); !ok || vid != tui.ViewBriefing {
		t.Fatalf("expected ParseView(briefing)=ViewBriefing, got (%v, %v)", vid, ok)
	}
	snap := snapshot.FixtureSnapshot()
	snap.Tasks = append(snap.Tasks, snapshot.Task{
		ID:                "tsk_tui_claimed",
		Title:             "Agent claimed done only",
		Status:            "done",
		VerificationState: "claimed_unverified",
	})
	snap.RecomputeSummary(len(snap.Events))

	proj := tui.Project(snap)
	rows := proj.ViewRows[tui.ViewBriefing]
	if len(rows) < 2 {
		t.Fatalf("expected briefing summary and state rows, got %d", len(rows))
	}
	foundAgentReported := false
	for _, r := range rows {
		if r.ID == "tsk_tui_claimed" && r.Kind == "agent_reported_done" {
			foundAgentReported = true
		}
		if r.ID == "tsk_tui_claimed" && r.Kind == "independently_qualified" {
			t.Fatalf("claimed-only task must never appear as independently_qualified in TUI briefing")
		}
	}
	if !foundAgentReported {
		t.Fatalf("expected agent_reported_done row in TUI briefing view, got %+v", rows)
	}
}

type dynamicSource struct {
	fn func(ctx context.Context) (snapshot.Snapshot, error)
}

func (d dynamicSource) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return d.fn(ctx)
}

func hashDirectoryTree(t *testing.T, root string) string {
	t.Helper()
	var entries []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			entries = append(entries, "D:"+rel)
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(raw)
		entries = append(entries, "F:"+rel+":"+hex.EncodeToString(sum[:]))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	sort.Strings(entries)
	return strings.Join(entries, "\n")
}
