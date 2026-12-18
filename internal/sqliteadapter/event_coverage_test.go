package sqliteadapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalEventObservationDoesNotReturnSourcePayload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	large := `{"summary":"unavailable-large-summary","attachment":"` + strings.Repeat("x", maxEventPayloadBytes) + `"}`
	if _, err := db.Exec(`
		CREATE TABLE events(event_id TEXT, ts TEXT, seq INTEGER, stream TEXT, event_type TEXT, payload TEXT, actor TEXT);
		INSERT INTO events VALUES
		  ('ordinary','2026-01-01T00:00:00Z',1,'todo','todo.updated','{"summary":"Task status updated","task_id":"task_alpha","internal":{"credential":"private-canary"}}','agent'),
		  ('large','2026-01-01T00:00:00Z',2,'todo','todo.updated',?,'agent'),
		  ('no-payload','2026-01-01T00:00:00Z',3,'todo','todo.updated',NULL,'agent');
	`, large); err != nil {
		t.Fatal(err)
	}
	reader := NewWithDBPath(filepath.Dir(path), path)
	snap, err := reader.ReadSnapshot(context.Background())
	if err != nil || len(snap.Events) != 3 || snap.EventCoverage == nil || snap.EventCoverage.HasUnresolvedHistory() {
		t.Fatalf("event identities or sequence audit degraded: events=%d, coverage=%+v, err=%v", len(snap.Events), snap.EventCoverage, err)
	}
	for _, event := range snap.Events {
		if len(event.Payload) != 0 {
			t.Fatalf("event %q exposed a payload", event.EventID)
		}
		if event.EventID == "ordinary" && (event.Summary != "Task status updated" || event.TaskID != "task_alpha") {
			t.Fatalf("recorded event summary or task association lost: %+v", event)
		}
	}
	raw, err := json.Marshal(snap)
	if err != nil || strings.Contains(string(raw), "private-canary") || strings.Contains(string(raw), "unavailable-large-summary") {
		t.Fatalf("source payload content escaped the observation filter: %v", err)
	}
}

func TestEventAuditScopesSequenceAndRejectsConflicts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		CREATE TABLE tasks(id TEXT PRIMARY KEY, status TEXT);
		CREATE TABLE events(event_id TEXT, ts TEXT, seq INTEGER, stream TEXT, event_type TEXT, payload TEXT, actor TEXT);
		INSERT INTO events VALUES
		  ('todo-first','2026-01-01T00:00:00Z',1,'todo','todo.updated','{}','agent'),
		  ('proof-first','2026-01-01T00:00:00Z',100,'proof','proof.verified','{}','agent'),
		  ('todo-third','2026-01-01T00:00:00Z',3,'todo','todo.updated','{}','agent'),
		  ('duplicate','2026-01-01T00:00:00Z',101,'proof','proof.verified','{"value":"private-canary"}','agent'),
		  ('duplicate','2026-01-01T00:00:00Z',102,'proof','proof.verified','{}','agent'),
		  ('colliding-position','2026-01-01T00:00:00Z',101,'proof','proof.verified','{}','agent'),
		  ('','2026-01-01T00:00:00Z',103,'proof','proof.verified','{}','agent'),
		  ('covered-by-hidden','2026-01-01T00:00:00Z',1,'broker','todo.list','{}','agent'),
		  ('invalid-payload','2026-01-01T00:00:00Z',1,'workspace','workspace.released','bad private-canary','agent'),
		  ('covered-by-regular','2026-01-01T00:00:00Z',2,'broker','todo.updated','{}','agent');
	`); err != nil {
		t.Fatal(err)
	}

	reader := NewWithDBPath(filepath.Dir(path), path)
	ctx := context.Background()
	snap, err := reader.ReadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	c := snap.EventCoverage
	if c == nil || c.OlderRowsUnchecked || c.SampledRows != 10 || c.GapCount != 1 ||
		c.DuplicateIDs != 1 || c.DuplicatePositions != 1 || c.UnusableRows != 1 || c.InvalidPayloads != 1 {
		t.Fatalf("incorrect event coverage: %+v", c)
	}
	if len(c.Gaps) != 1 || c.Gaps[0].Stream != "todo" || c.Gaps[0].First != 2 || c.Gaps[0].Last != 2 {
		t.Fatalf("inaccurate unresolved ranges: %+v", c.Gaps)
	}
	if len(c.StreamWindows) != 4 || c.StreamWindowsLimited ||
		c.StreamWindows[0].Stream != "broker" || c.StreamWindows[0].First != 1 || c.StreamWindows[0].Last != 2 || c.StreamWindows[0].SampledRows != 2 ||
		c.StreamWindows[1].Stream != "proof" || c.StreamWindows[1].First != 100 || c.StreamWindows[1].Last != 103 || c.StreamWindows[1].SampledRows != 5 ||
		c.StreamWindows[2].Stream != "todo" || c.StreamWindows[2].First != 1 || c.StreamWindows[2].Last != 3 || c.StreamWindows[2].SampledRows != 2 {
		t.Fatalf("inaccurate sampled stream windows: %+v", c.StreamWindows)
	}
	if snap.Source.Freshness != "degraded" || !strings.Contains(snap.Source.Notice, "Event history") {
		t.Fatalf("event uncertainty missing from source: %+v", snap.Source)
	}
	if len(snap.Events) != 5 {
		t.Fatalf("ambiguous rows retained: %+v", snap.Events)
	}
	for _, ev := range snap.Events {
		if ev.EventID == "" || ev.EventID == "duplicate" || ev.EventID == "colliding-position" || ev.EventID == "invalid-payload" {
			t.Fatalf("ambiguous event retained: %+v", ev)
		}
	}
	if _, err := db.Exec(`
		DELETE FROM events WHERE event_id IN ('','duplicate','colliding-position','invalid-payload');
		INSERT INTO events VALUES
		  ('todo-second','2026-01-01T00:00:00Z',2,'todo','todo.updated','{}','agent'),
		  ('proof-second','2026-01-01T00:00:00Z',101,'proof','proof.verified','{}','agent'),
		  ('proof-third','2026-01-01T00:00:00Z',102,'proof','proof.verified','{}','agent');
	`); err != nil {
		t.Fatal(err)
	}
	snap, err = reader.ReadSnapshot(ctx)
	if err != nil || snap.EventCoverage == nil || snap.EventCoverage.HasUnresolvedHistory() ||
		snap.Source.Freshness != "live" || snap.Summary.EventCount != 8 {
		t.Fatalf("restored stream did not produce clean readback: err=%v coverage=%+v source=%+v", err, snap.EventCoverage, snap.Source)
	}
}

func TestEventAuditBoundsAndSanitizesSampledStreamWindows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		CREATE TABLE events(event_id TEXT, ts TEXT, seq INTEGER, stream TEXT, event_type TEXT);
		WITH RECURSIVE n(v) AS (SELECT 1 UNION ALL SELECT v+1 FROM n WHERE v < 30)
		INSERT INTO events SELECT printf('event-%02d', v), '2026-01-01T00:00:00Z', 1, printf('stream-%02d', v), 'todo.updated' FROM n;
		INSERT INTO events VALUES
		  ('proof-first','2026-01-01T00:00:00Z',9007199254740993,'proof','proof.verified'),
		  ('proof-second','2026-01-01T00:00:00Z',9007199254740994,'proof','proof.verified'),
		  ('private-stream','2026-01-01T00:00:00Z',1,'!unsafe stream canary','todo.updated');
	`); err != nil {
		t.Fatal(err)
	}
	snap, err := NewWithDBPath(filepath.Dir(path), path).ReadSnapshot(context.Background())
	c := snap.EventCoverage
	if err != nil || c == nil || c.SampledRows != 33 || c.HasUnresolvedHistory() || !c.StreamWindowsLimited || len(c.StreamWindows) != maxReportedEventStreams {
		t.Fatalf("incorrect bounded stream coverage: err=%v coverage=%+v", err, c)
	}
	if c.StreamWindows[0].Stream != "proof" || c.StreamWindows[maxReportedEventStreams-1].Stream != "stream-23" {
		t.Fatalf("windows should be deterministically ordered: %+v", c.StreamWindows)
	}
	raw, err := json.Marshal(c)
	if err != nil || !strings.Contains(string(raw), `"first":"9007199254740993","last":"9007199254740994"`) || strings.Contains(string(raw), "unsafe stream canary") {
		t.Fatalf("stream windows should preserve decimal endpoints and omit unsafe names: %s (%v)", raw, err)
	}
}

func TestEventAuditMakesOlderHistoryBoundaryExplicit(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "decapod.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		CREATE TABLE events(event_id TEXT PRIMARY KEY, ts TEXT, seq INTEGER, stream TEXT, event_type TEXT, payload TEXT, actor TEXT);
		WITH RECURSIVE n(v) AS (SELECT 1 UNION ALL SELECT v+1 FROM n WHERE v < ?)
		INSERT INTO events SELECT printf('event-%d', v), '2026-01-01T00:00:00Z',
			v, 'todo', 'todo.updated', '{}', 'agent' FROM n;
		DELETE FROM events WHERE seq=2;
	`, eventCoverageLimit+5); err != nil {
		t.Fatal(err)
	}
	reader := NewWithDBPath(filepath.Dir(path), path)
	snap, err := reader.ReadSnapshot(ctx)
	if err != nil || snap.EventCoverage == nil || !snap.EventCoverage.OlderRowsUnchecked ||
		snap.EventCoverage.SampledRows != eventCoverageLimit || snap.EventCoverage.HasUnresolvedHistory() {
		t.Fatalf("older gap incorrectly included in sampled claim: err=%v coverage=%+v", err, snap.EventCoverage)
	}
	if snap.Summary.EventCount != eventCountProbeLimit || !snap.Summary.EventCountIsLowerBound ||
		snap.Window.TotalEvents != eventCountProbeLimit || !snap.Window.TotalEventsIsLowerBound || !snap.Window.Bounded {
		t.Fatalf("bounded counts should disclose the known minimum: summary=%+v window=%+v", snap.Summary, snap.Window)
	}
	if sum := reader.ReadQuickSummary(ctx, "retained", "Retained"); sum.EventCount != eventCountProbeLimit || !sum.EventCountIsLowerBound {
		t.Fatalf("bounded repository count should disclose the known minimum: %+v", sum)
	}
	if _, err := db.Exec(`DELETE FROM events WHERE seq < ?`, eventCoverageLimit+3); err != nil {
		t.Fatal(err)
	}
	snap, err = reader.ReadSnapshot(ctx)
	if err != nil || snap.EventCoverage == nil || snap.EventCoverage.OlderRowsUnchecked || snap.Summary.EventCount != 3 ||
		snap.Summary.EventCountIsLowerBound || snap.Window.TotalEvents != 3 || snap.Window.TotalEventsIsLowerBound {
		t.Fatalf("retained events should have an exact count of three: err=%v coverage=%+v summary=%+v", err, snap.EventCoverage, snap.Summary)
	}
	if sum := reader.ReadQuickSummary(ctx, "retained", "Retained"); sum.EventCount != 3 || sum.EventCountIsLowerBound {
		t.Fatalf("retained repository count should be exact: %+v", sum)
	}
}
