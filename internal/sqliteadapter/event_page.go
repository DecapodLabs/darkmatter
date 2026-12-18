package sqliteadapter

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	EventPageSchemaVersion = "darkmatter.event_page.v1"

	DefaultEventPageLimit = 100
	MaxEventPageLimit     = 500
	maxEventPageScanRows  = 5000
)

var safeEventStreamPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

type EventPageOptions struct {
	Cursor    string
	AfterSeq  int64
	BeforeSeq int64
	Limit     int
	Stream    string
	Tier      string
}

type EventPage struct {
	SchemaVersion     string           `json:"schema_version"`
	GeneratedAt       string           `json:"generated_at"`
	Repository        string           `json:"repository"`
	CheckoutID        string           `json:"checkout_id,omitempty"`
	Freshness         string           `json:"freshness"`
	Watermark         string           `json:"watermark"`
	ReadOnly          bool             `json:"read_only"`
	Direction         string           `json:"direction"`
	Limit             int              `json:"limit"`
	Returned          int              `json:"returned"`
	HasMore           bool             `json:"has_more"`
	MinSeq            int64            `json:"min_seq"`
	MaxSeq            int64            `json:"max_seq"`
	EarliestSeq       int64            `json:"earliest_seq"`
	LatestSeq         int64            `json:"latest_seq"`
	NextCursor        string           `json:"next_cursor,omitempty"`
	PrevCursor        string           `json:"prev_cursor,omitempty"`
	CursorStatus      string           `json:"cursor_status"`
	CursorReset       bool             `json:"cursor_reset,omitempty"`
	CursorResetReason string           `json:"cursor_reset_reason,omitempty"`
	CorruptedRows     int              `json:"corrupted_rows,omitempty"`
	Notice            string           `json:"notice,omitempty"`
	Events            []snapshot.Event `json:"events"`
}

type opaqueEventCursor struct {
	Version        int    `json:"v"`
	ScopeHash      string `json:"sc"`
	LedgerIdentity string `json:"lid"`
	Direction      string `json:"dir"`
	Seq            int64  `json:"seq"`
	Stream         string `json:"st,omitempty"`
	Tier           string `json:"tr,omitempty"`
}

func eventCursorScopeHash(checkoutID string) string {
	sum := sha256.Sum256([]byte("darkmatter.event_cursor.v1\x00" + checkoutID))
	return hex.EncodeToString(sum[:8])
}

func encodeEventCursor(checkoutID, ledgerID, dir string, seq int64, stream, tier string) string {
	if seq <= 0 {
		return ""
	}
	tok := opaqueEventCursor{
		Version:        1,
		ScopeHash:      eventCursorScopeHash(checkoutID),
		LedgerIdentity: ledgerID,
		Direction:      dir,
		Seq:            seq,
		Stream:         stream,
		Tier:           tier,
	}
	raw, err := json.Marshal(tok)
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeEventCursor(raw string) (opaqueEventCursor, error) {
	if len(raw) == 0 || len(raw) > 512 {
		return opaqueEventCursor{}, fmt.Errorf("invalid cursor length")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return opaqueEventCursor{}, err
	}
	var tok opaqueEventCursor
	if err := json.Unmarshal(decoded, &tok); err != nil {
		return opaqueEventCursor{}, err
	}
	if tok.Version != 1 || tok.Seq <= 0 || (tok.Direction != "forward" && tok.Direction != "backward") {
		return opaqueEventCursor{}, fmt.Errorf("unsupported cursor envelope")
	}
	return tok, nil
}

func normalizeEventTierFilter(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "all":
		return "all"
	case "milestone", "heartbeat", "system":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "all"
	}
}

func computeLedgerIdentity(ctx context.Context, db sqliteQueries, cols map[string]bool) (identity string, earliestSeq, latestSeq int64, err error) {
	idExpr := colOrDefault(cols, "event_id", "''")
	seqExpr := colOrDefault(cols, "seq", "0")

	var firstID string
	var firstSeq int64
	row := db.QueryRowContext(ctx, fmt.Sprintf(`SELECT %s, %s FROM events ORDER BY rowid ASC LIMIT 1`, idExpr, seqExpr))
	if scanErr := row.Scan(&firstID, &firstSeq); scanErr != nil && scanErr != sql.ErrNoRows {
		return "", 0, 0, scanErr
	}
	if cols["seq"] {

		if minErr := db.QueryRowContext(ctx, `SELECT seq FROM events WHERE seq > 0 ORDER BY seq ASC LIMIT 1`).Scan(&earliestSeq); minErr != nil && minErr != sql.ErrNoRows {
			return "", 0, 0, minErr
		}
		if maxErr := db.QueryRowContext(ctx, `SELECT seq FROM events WHERE seq > 0 ORDER BY seq DESC LIMIT 1`).Scan(&latestSeq); maxErr != nil && maxErr != sql.ErrNoRows {
			return "", 0, 0, maxErr
		}
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d", firstID, firstSeq)))
	return hex.EncodeToString(sum[:8]), earliestSeq, latestSeq, nil
}

func (r *Reader) ReadEventPage(ctx context.Context, opts EventPageOptions) (EventPage, error) {
	now := time.Now().UTC()
	checkoutID := canonicalCheckoutID(r.RepoRoot)
	repoName := detectRepoName(r.RepoRoot)

	limit := opts.Limit
	if limit <= 0 {
		limit = DefaultEventPageLimit
	}
	if limit > MaxEventPageLimit {
		limit = MaxEventPageLimit
	}
	streamFilter := strings.TrimSpace(opts.Stream)
	if streamFilter != "" && !safeEventStreamPattern.MatchString(streamFilter) {
		streamFilter = ""
	}
	tierFilter := normalizeEventTierFilter(opts.Tier)

	disconnected := func(notice string) EventPage {
		return EventPage{
			SchemaVersion: EventPageSchemaVersion,
			GeneratedAt:   now.Format(time.RFC3339),
			Repository:    repoName,
			CheckoutID:    checkoutID,
			Freshness:     "disconnected",
			Watermark:     "disconnected",
			ReadOnly:      true,
			Direction:     "tail",
			Limit:         limit,
			CursorStatus:  "empty",
			Notice:        notice,
			Events:        []snapshot.Event{},
		}
	}

	state, path, file, err := r.localSourceState()
	if state != snapshot.LocalSourceReady {
		return disconnected("The local Decapod store is unavailable for incremental event pagination."), err
	}

	db, err := openReadOnlySQLite(path)
	if err != nil {
		return disconnected("Failed to open the local Decapod store in read-only mode."), err
	}
	defer db.Close()

	read, err := beginSQLiteObservation(ctx, db)
	if err != nil {
		return disconnected("Unable to start a read-only SQLite event page transaction."), err
	}
	defer read.close()
	tx := read.tx

	tables, err := listObservationTables(ctx, tx)
	if err != nil {
		return disconnected("Unable to inspect local SQLite schema."), err
	}
	if len(tables) == 0 {
		return disconnected("The local SQLite store contains no supported observation tables."), nil
	}
	if !tables["events"] {
		page := disconnected("The local SQLite store has no events table.")
		page.Freshness = "degraded"
		return page, nil
	}

	cols, err := tableColumns(ctx, tx, "events")
	if err != nil {
		return disconnected("Unable to inspect local events table schema."), err
	}
	ledgerID, earliestSeq, latestSeq, err := computeLedgerIdentity(ctx, tx, cols)
	if err != nil {
		return disconnected("Unable to read event ledger boundaries."), err
	}

	direction := "tail"
	var afterSeq int64
	var beforeSeq int64
	cursorReset := false
	cursorResetReason := ""
	expectedScope := eventCursorScopeHash(checkoutID)

	if rawCursor := strings.TrimSpace(opts.Cursor); rawCursor != "" {
		tok, decErr := decodeEventCursor(rawCursor)
		switch {
		case decErr != nil:
			cursorReset = true
			cursorResetReason = "cursor_malformed"
		case tok.ScopeHash != expectedScope:
			cursorReset = true
			cursorResetReason = "cursor_scope_mismatch"
		case tok.LedgerIdentity != ledgerID:
			cursorReset = true
			cursorResetReason = "ledger_identity_changed"
		case tok.Direction == "forward" && tok.Seq > latestSeq:
			cursorReset = true
			cursorResetReason = "cursor_ahead_of_ledger"
		case tok.Direction == "forward" && earliestSeq > 0 && tok.Seq+1 < earliestSeq:
			cursorReset = true
			cursorResetReason = "cursor_expired_beyond_retention"
		case tok.Direction == "backward" && tok.Seq <= earliestSeq && earliestSeq > 0:

			direction = "backward"
			beforeSeq = tok.Seq
			if streamFilter == "" {
				streamFilter = tok.Stream
			}
			if opts.Tier == "" && tok.Tier != "" {
				tierFilter = normalizeEventTierFilter(tok.Tier)
			}
		default:
			direction = tok.Direction
			if tok.Direction == "forward" {
				afterSeq = tok.Seq
			} else {
				beforeSeq = tok.Seq
			}
			if streamFilter == "" {
				streamFilter = tok.Stream
			}
			if opts.Tier == "" && tok.Tier != "" {
				tierFilter = normalizeEventTierFilter(tok.Tier)
			}
		}
	} else if opts.AfterSeq > 0 {
		switch {
		case latestSeq == 0 || opts.AfterSeq > latestSeq:
			cursorReset = true
			cursorResetReason = "cursor_ahead_of_ledger"
		case earliestSeq > 0 && opts.AfterSeq+1 < earliestSeq:
			cursorReset = true
			cursorResetReason = "cursor_expired_beyond_retention"
		default:
			direction = "forward"
			afterSeq = opts.AfterSeq
		}
	} else if opts.BeforeSeq > 0 {
		direction = "backward"
		beforeSeq = opts.BeforeSeq
	}

	if cursorReset {
		direction = "tail"
		afterSeq = 0
		beforeSeq = 0
	}

	payloadExpr := fmt.Sprintf("CAST(substr(CAST(COALESCE(%s, '{}') AS BLOB), 1, %d) AS TEXT)",
		colOrDefault(cols, "payload", "'{}'"), maxEventPayloadBytes+1)
	evCols := fmt.Sprintf("%s, %s, %s, %s, %s, %s, %s, %s, %s",
		colOrDefault(cols, "event_id", "''"),
		colOrDefault(cols, "seq", "0"),
		colOrDefault(cols, "ts", "''"),
		colOrDefault(cols, "stream", "''"),
		colOrDefault(cols, "subject_kind", "''"),
		colOrDefault(cols, "subject_id", "''"),
		colOrDefault(cols, "event_type", "''"),
		colOrDefault(cols, "actor", "'decapod'"),
		payloadExpr,
	)

	scanLimit := min(max(limit*4, limit+1), maxEventPageScanRows)
	var whereParts []string
	var args []any
	if cols["seq"] {
		whereParts = append(whereParts, "seq > 0")
	}
	if streamFilter != "" && cols["stream"] {
		whereParts = append(whereParts, "stream = ?")
		args = append(args, streamFilter)
	}

	orderClause := "ORDER BY seq DESC, rowid DESC"
	if !cols["seq"] {
		orderClause = "ORDER BY rowid DESC"
	}
	switch direction {
	case "forward":
		if cols["seq"] {
			whereParts = append(whereParts, "seq > ?")
			args = append(args, afterSeq)
			orderClause = "ORDER BY seq ASC, rowid ASC"
		}
	case "backward":
		if cols["seq"] {
			whereParts = append(whereParts, "seq < ?")
			args = append(args, beforeSeq)
			orderClause = "ORDER BY seq DESC, rowid DESC"
		}
	}

	query := fmt.Sprintf("SELECT %s FROM events", evCols)
	if len(whereParts) > 0 {
		query += " WHERE " + strings.Join(whereParts, " AND ")
	}
	query += " " + orderClause + " LIMIT ?"
	args = append(args, scanLimit)

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return disconnected("Unable to query event page from local SQLite store."), err
	}
	defer rows.Close()

	events := make([]snapshot.Event, 0, limit)
	seenID := make(map[string]bool, limit)
	corruptedRows := 0
	hasMore := false

	for rows.Next() {
		var ev snapshot.Event
		var subjKind, subjID, rawPayload string
		if scanErr := rows.Scan(
			&ev.EventID, &ev.Seq, &ev.TS, &ev.Stream,
			&subjKind, &subjID, &ev.Kind, &ev.Actor, &rawPayload,
		); scanErr != nil {
			corruptedRows++
			continue
		}
		ev.EventID = strings.TrimSpace(ev.EventID)
		if ev.EventID == "" || ev.Seq <= 0 {
			corruptedRows++
			continue
		}
		if seenID[ev.EventID] {
			continue
		}
		ev.Tier = ClassifyEventTier(ev.Stream, ev.Kind)
		if tierFilter != "all" && ev.Tier != tierFilter {
			continue
		}
		parsedPayload := parseBoundedPayload(rawPayload)
		if parsedPayload == nil {
			corruptedRows++
			continue
		}
		if len(events) >= limit {
			hasMore = true
			break
		}
		seenID[ev.EventID] = true
		ev.TS = normalizeTimestamp(ev.TS)
		ev.Payload = parsedPayload
		if subjKind == "task" || subjKind == "todo" {
			ev.TaskID = subjID
		}
		if ev.TaskID == "" {
			if tid := firstString(ev.Payload, "task_id", "todo_id", "id"); strings.Contains(tid, "_") {
				ev.TaskID = tid
			}
		}
		if caller := firstString(ev.Payload, "caller_agent_id", "agent_id", "assigned_to"); caller != "" && (ev.Actor == "" || ev.Actor == "decapod") {
			ev.Actor = caller
		}
		ev.Summary = summarizeEvent(ev, subjKind, subjID)
		ev.Payload = nil
		events = append(events, ev)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		corruptedRows++
	}

	if direction == "tail" || direction == "forward" {
		sort.Slice(events, func(i, j int) bool {
			if events[i].Seq != events[j].Seq {
				return events[i].Seq < events[j].Seq
			}
			return events[i].EventID < events[j].EventID
		})
	} else {
		sort.Slice(events, func(i, j int) bool {
			if events[i].Seq != events[j].Seq {
				return events[i].Seq > events[j].Seq
			}
			return events[i].EventID > events[j].EventID
		})
	}

	var minSeq, maxSeq int64
	for _, ev := range events {
		if minSeq == 0 || ev.Seq < minSeq {
			minSeq = ev.Seq
		}
		if ev.Seq > maxSeq {
			maxSeq = ev.Seq
		}
	}

	watermark, changed, finErr := read.finish(ctx, r, file)
	if finErr != nil {
		return disconnected("Unable to finish read-only SQLite event page transaction."), finErr
	}
	if _, headCommit := localgit.ReadHead(r.RepoRoot); headCommit != "" && !strings.Contains(watermark, ":head:") && watermark != "" {
		watermark += ":head:" + headCommit
	}
	if latestSeq > 0 && watermark != "" {
		watermark = eventWatermark(latestSeq, watermark)
	}

	freshness := "live"
	var notices []string
	if changed {
		freshness = "stale"
		notices = append(notices, "Repository storage changed during this read. Refresh to observe the latest committed state.")
	}
	if corruptedRows > 0 {
		freshness = "degraded"
		notices = append(notices, fmt.Sprintf("Skipped %d corrupted or unusable event row(s) in this bounded page.", corruptedRows))
	}
	if cursorReset {
		notices = append(notices, fmt.Sprintf("Cursor resync boundary (%s): returning latest bounded window without duplicates.", cursorResetReason))
	}

	cursorStatus := "ok"
	if cursorReset {
		cursorStatus = "cursor_reset"
	} else if len(events) == 0 && latestSeq == 0 {
		cursorStatus = "empty"
	}

	nextSeq := maxSeq
	if nextSeq == 0 {
		if direction == "forward" && afterSeq > 0 {
			nextSeq = afterSeq
		} else {
			nextSeq = latestSeq
		}
	}
	var nextCursor, prevCursor string
	if nextSeq > 0 {
		nextCursor = encodeEventCursor(checkoutID, ledgerID, "forward", nextSeq, streamFilter, tierFilter)
	}
	if minSeq > 0 && (minSeq > earliestSeq || hasMore) {
		prevCursor = encodeEventCursor(checkoutID, ledgerID, "backward", minSeq, streamFilter, tierFilter)
	}

	return EventPage{
		SchemaVersion:     EventPageSchemaVersion,
		GeneratedAt:       now.Format(time.RFC3339),
		Repository:        repoName,
		CheckoutID:        checkoutID,
		Freshness:         freshness,
		Watermark:         watermark,
		ReadOnly:          true,
		Direction:         direction,
		Limit:             limit,
		Returned:          len(events),
		HasMore:           hasMore,
		MinSeq:            minSeq,
		MaxSeq:            maxSeq,
		EarliestSeq:       earliestSeq,
		LatestSeq:         latestSeq,
		NextCursor:        nextCursor,
		PrevCursor:        prevCursor,
		CursorStatus:      cursorStatus,
		CursorReset:       cursorReset,
		CursorResetReason: cursorResetReason,
		CorruptedRows:     corruptedRows,
		Notice:            strings.TrimSpace(strings.Join(notices, " ")),
		Events:            events,
	}, nil
}
