package sqliteadapter

import (
	"context"
	"database/sql"
	"slices"
	"sort"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	eventCoverageLimit      = 2000
	eventCountProbeLimit    = eventCoverageLimit + 1
	maxReportedEventGaps    = 24
	maxReportedEventStreams = 24
	unnamedEventStream      = "Unnamed stream"
)

type eventPosition struct {
	stream string
	seq    int64
}

type eventAudit struct {
	coverage           snapshot.EventCoverage
	duplicateIDs       map[string]bool
	duplicatePositions map[eventPosition]bool
	timestamps         []string
	latestSeq          int64
}

func auditEventTail(ctx context.Context, tx *sql.Tx) (eventAudit, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT COALESCE(event_id, ''), COALESCE(stream, ''),
		       COALESCE(seq, 0), COALESCE(ts, '')
		FROM events ORDER BY rowid DESC LIMIT ?
	`, eventCountProbeLimit)
	if err != nil {
		return eventAudit{}, err
	}
	defer rows.Close()

	audit := eventAudit{
		duplicateIDs:       make(map[string]bool),
		duplicatePositions: make(map[eventPosition]bool),
	}
	ids := make(map[string]bool)
	sequences := make(map[string][]int64)
	for rows.Next() {
		if audit.coverage.SampledRows == eventCoverageLimit {
			audit.coverage.OlderRowsUnchecked = true
			break
		}
		var eventID, ts string
		var pos eventPosition
		if err := rows.Scan(&eventID, &pos.stream, &pos.seq, &ts); err != nil {
			return eventAudit{}, err
		}
		if audit.coverage.SampledRows == 0 {
			audit.latestSeq = pos.seq
		}
		audit.coverage.SampledRows++
		if timestamp := normalizeTimestamp(ts); timestamp != "" {
			audit.timestamps = append(audit.timestamps, timestamp)
		}
		hasPosition := pos.stream != "" && pos.seq > 0
		if eventID == "" || !hasPosition {
			audit.coverage.UnusableRows++
		}
		if eventID != "" {
			if ids[eventID] {
				audit.duplicateIDs[eventID] = true
			}
			ids[eventID] = true
		}
		if hasPosition {
			sequences[pos.stream] = append(sequences[pos.stream], pos.seq)
		}
	}
	if err := rows.Err(); err != nil {
		return eventAudit{}, err
	}

	streams := make([]string, 0, len(sequences))
	for stream := range sequences {
		streams = append(streams, stream)
	}
	sort.Strings(streams)
	for _, stream := range streams {
		seqs := sequences[stream]
		slices.Sort(seqs)
		label := coverageStreamLabel(stream)
		if label != unnamedEventStream && len(audit.coverage.StreamWindows) < maxReportedEventStreams {
			audit.coverage.StreamWindows = append(audit.coverage.StreamWindows, snapshot.EventStreamWindow{
				Stream: label, First: seqs[0], Last: seqs[len(seqs)-1], SampledRows: len(seqs),
			})
		}
		for i := 1; i < len(seqs); i++ {
			prior, current := seqs[i-1], seqs[i]
			if prior == current {
				audit.duplicatePositions[eventPosition{stream: stream, seq: current}] = true
			} else if current-prior > 1 {
				audit.coverage.GapCount++
				if len(audit.coverage.Gaps) < maxReportedEventGaps {
					audit.coverage.Gaps = append(audit.coverage.Gaps, snapshot.EventSequenceGap{
						Stream: label, First: prior + 1, Last: current - 1,
					})
				}
			}
		}
	}
	audit.coverage.StreamWindowsLimited = len(audit.coverage.StreamWindows) < len(streams)
	audit.coverage.DuplicateIDs = len(audit.duplicateIDs)
	audit.coverage.DuplicatePositions = len(audit.duplicatePositions)
	return audit, nil
}

func coverageStreamLabel(stream string) string {
	if len(stream) <= 64 && strings.IndexFunc(stream, func(c rune) bool {
		return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.')
	}) == -1 {
		return stream
	}
	return unnamedEventStream
}

func (a eventAudit) accepts(event snapshot.Event) bool {
	return event.EventID != "" && event.Stream != "" && event.Seq > 0 &&
		!a.duplicateIDs[event.EventID] &&
		!a.duplicatePositions[eventPosition{stream: event.Stream, seq: event.Seq}]
}
