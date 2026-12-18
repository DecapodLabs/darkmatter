package sqliteadapter

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func createEventPageTestDB(t *testing.T, repoRoot string, startSeq, count int) *sql.DB {
	t.Helper()
	dbDir := filepath.Join(repoRoot, ".decapod", "data")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dbDir, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS events (
			event_id TEXT PRIMARY KEY,
			seq INTEGER NOT NULL,
			ts TEXT NOT NULL,
			stream TEXT NOT NULL,
			subject_kind TEXT,
			subject_id TEXT,
			event_type TEXT NOT NULL,
			actor TEXT,
			payload TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_events_seq ON events(seq);
	`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	insertEventRange(t, db, "evt", startSeq, count)
	return db
}

func insertEventRange(t *testing.T, db *sql.DB, prefix string, startSeq, count int) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := tx.Prepare(`INSERT INTO events (event_id, seq, ts, stream, subject_kind, subject_id, event_type, actor, payload) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	defer stmt.Close()
	for i := 0; i < count; i++ {
		seq := startSeq + i
		stream := "work"
		evType := "task.updated"
		if seq%5 == 0 {
			stream = "proof"
			evType = "proof.verified"
		}
		if _, err := stmt.Exec(
			fmt.Sprintf("%s_%06d", prefix, seq),
			seq,
			fmt.Sprintf("2026-12-11T00:%02d:%02dZ", (seq/60)%60, seq%60),
			stream,
			"task",
			fmt.Sprintf("task_%04d", seq%100),
			evType,
			fmt.Sprintf("agent-%d", seq%4),
			fmt.Sprintf(`{"summary":"Event %d","task_id":"task_%04d"}`, seq, seq%100),
		); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestReadEventPageIncrementalForwardAndBackwardPagination(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	db := createEventPageTestDB(t, repo, 1, 150)
	defer db.Close()

	reader := New(repo)

	tail, err := reader.ReadEventPage(ctx, EventPageOptions{Limit: 25})
	if err != nil {
		t.Fatalf("tail ReadEventPage: %v", err)
	}
	if !tail.ReadOnly || tail.Freshness != "live" || tail.CursorStatus != "ok" || tail.CursorReset {
		t.Fatalf("unexpected tail metadata: %+v", tail)
	}
	if tail.Returned != 25 || tail.MinSeq != 126 || tail.MaxSeq != 150 || tail.LatestSeq != 150 {
		t.Fatalf("unexpected tail bounds: returned=%d min=%d max=%d latest=%d", tail.Returned, tail.MinSeq, tail.MaxSeq, tail.LatestSeq)
	}
	for i, ev := range tail.Events {
		wantSeq := int64(126 + i)
		if ev.Seq != wantSeq {
			t.Fatalf("tail chronology mismatch at %d: got seq %d, want %d", i, ev.Seq, wantSeq)
		}
		if ev.Payload != nil {
			t.Fatalf("expected raw payload stripped for observation safety, got %+v", ev.Payload)
		}
	}

	insertEventRange(t, db, "evt", 151, 40)

	fwd1, err := reader.ReadEventPage(ctx, EventPageOptions{Cursor: tail.NextCursor, Limit: 25})
	if err != nil {
		t.Fatalf("fwd1 ReadEventPage: %v", err)
	}
	if fwd1.CursorReset || fwd1.Returned != 25 || fwd1.MinSeq != 151 || fwd1.MaxSeq != 175 || !fwd1.HasMore {
		t.Fatalf("unexpected fwd1: %+v", fwd1)
	}

	fwd2, err := reader.ReadEventPage(ctx, EventPageOptions{Cursor: fwd1.NextCursor, Limit: 25})
	if err != nil {
		t.Fatalf("fwd2 ReadEventPage: %v", err)
	}
	if fwd2.CursorReset || fwd2.Returned != 15 || fwd2.MinSeq != 176 || fwd2.MaxSeq != 190 || fwd2.HasMore {
		t.Fatalf("unexpected fwd2: %+v", fwd2)
	}

	caughtUp, err := reader.ReadEventPage(ctx, EventPageOptions{Cursor: fwd2.NextCursor, Limit: 25})
	if err != nil {
		t.Fatalf("caughtUp ReadEventPage: %v", err)
	}
	if caughtUp.CursorReset || caughtUp.Returned != 0 || caughtUp.HasMore {
		t.Fatalf("expected empty caught-up page, got %+v", caughtUp)
	}

	prev, err := reader.ReadEventPage(ctx, EventPageOptions{Cursor: tail.PrevCursor, Limit: 25})
	if err != nil {
		t.Fatalf("prev ReadEventPage: %v", err)
	}
	if prev.CursorReset || prev.Returned != 25 || prev.MinSeq != 101 || prev.MaxSeq != 125 || !prev.HasMore {
		t.Fatalf("unexpected backward page: %+v", prev)
	}
	if prev.Events[0].Seq != 125 || prev.Events[len(prev.Events)-1].Seq != 101 {
		t.Fatalf("expected descending backward order 125..101, got %d..%d", prev.Events[0].Seq, prev.Events[len(prev.Events)-1].Seq)
	}
}

func TestReadEventPageCursorResetBoundaries(t *testing.T) {
	ctx := context.Background()
	repoA := t.TempDir()
	dbA := createEventPageTestDB(t, repoA, 100, 50)
	readerA := New(repoA)

	tailA, err := readerA.ReadEventPage(ctx, EventPageOptions{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}

	malformed, err := readerA.ReadEventPage(ctx, EventPageOptions{Cursor: "not-valid-base64!!!", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !malformed.CursorReset || malformed.CursorStatus != "cursor_reset" || malformed.CursorResetReason != "cursor_malformed" {
		t.Fatalf("expected cursor_malformed reset, got %+v", malformed)
	}
	if malformed.Returned != 10 || malformed.MinSeq != 140 || malformed.MaxSeq != 149 {
		t.Fatalf("expected bounded resync tail 140..149, got %+v", malformed)
	}

	repoB := t.TempDir()
	dbB := createEventPageTestDB(t, repoB, 100, 50)
	defer dbB.Close()
	readerB := New(repoB)
	crossRepo, err := readerB.ReadEventPage(ctx, EventPageOptions{Cursor: tailA.NextCursor, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !crossRepo.CursorReset || crossRepo.CursorResetReason != "cursor_scope_mismatch" {
		t.Fatalf("expected cursor_scope_mismatch, got %+v", crossRepo)
	}

	ahead, err := readerA.ReadEventPage(ctx, EventPageOptions{AfterSeq: 9999, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !ahead.CursorReset || ahead.CursorResetReason != "cursor_ahead_of_ledger" {
		t.Fatalf("expected cursor_ahead_of_ledger, got %+v", ahead)
	}

	expired, err := readerA.ReadEventPage(ctx, EventPageOptions{AfterSeq: 50, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !expired.CursorReset || expired.CursorResetReason != "cursor_expired_beyond_retention" {
		t.Fatalf("expected cursor_expired_beyond_retention, got %+v", expired)
	}

	dbA.Close()
	if err := os.Remove(filepath.Join(repoA, ".decapod", "data", "decapod.db")); err != nil {
		t.Fatal(err)
	}
	dbReplaced := createEventPageTestDB(t, repoA, 1, 20)
	defer dbReplaced.Close()
	replaced, err := readerA.ReadEventPage(ctx, EventPageOptions{Cursor: tailA.NextCursor, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !replaced.CursorReset || replaced.CursorResetReason != "ledger_identity_changed" {
		t.Fatalf("expected ledger_identity_changed after DB replacement, got %+v", replaced)
	}
	if replaced.Returned != 10 || replaced.MinSeq != 11 || replaced.MaxSeq != 20 {
		t.Fatalf("expected clean resync tail 11..20 after DB replacement, got %+v", replaced)
	}
}

func TestReadEventPageDegradesHonestlyOnCorruptedRowsAndStore(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	db := createEventPageTestDB(t, repo, 1, 10)
	if _, err := db.Exec(`
		INSERT INTO events (event_id, seq, ts, stream, subject_kind, subject_id, event_type, actor, payload)
		VALUES
			('evt_corrupt_json', 11, '2026-12-11T00:01:00Z', 'work', 'task', 't1', 'task.updated', 'agent-1', '{truncated json'),
			('', 12, '2026-12-11T00:01:01Z', 'work', 'task', 't1', 'task.updated', 'agent-1', '{"summary":"missing id"}');
	`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	reader := New(repo)
	page, err := reader.ReadEventPage(ctx, EventPageOptions{Limit: 20})
	if err != nil {
		t.Fatalf("ReadEventPage should degrade without returning hard error: %v", err)
	}
	if page.Freshness != "degraded" || page.CorruptedRows != 2 || page.Returned != 10 {
		t.Fatalf("expected degraded freshness with 2 corrupted rows skipped and 10 valid events, got %+v", page)
	}

	dbPath := filepath.Join(repo, ".decapod", "data", "decapod.db")
	if err := os.WriteFile(dbPath, []byte("not-a-sqlite-database-corrupted-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	corruptPage, _ := reader.ReadEventPage(ctx, EventPageOptions{Limit: 20})
	if corruptPage.Freshness != "disconnected" || !corruptPage.ReadOnly || len(corruptPage.Events) != 0 {
		t.Fatalf("expected disconnected read-only page on corrupt SQLite file, got %+v", corruptPage)
	}
}
