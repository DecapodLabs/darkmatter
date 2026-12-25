package server

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

var safeAgentIDPattern = regexp.MustCompile(`^[a-zA-Z0-9._:@/-]{1,128}$`)

type ActivityProvider interface {
	ReadRepositoryActivity(ctx context.Context, repoID string, query snapshot.ActivityQuery) (snapshot.LiveActivityResponse, bool, error)
}

func (p *SQLiteProvider) ReadRepositoryActivity(ctx context.Context, repoID string, query snapshot.ActivityQuery) (snapshot.LiveActivityResponse, bool, error) {
	if !isDefaultRepository(repoID) {
		return snapshot.LiveActivityResponse{}, false, nil
	}
	if p.Reader == nil {
		snap := snapshot.DisconnectedSnapshot("unconnected", "")
		resp, err := snapshot.BuildLiveActivityFromSnapshot(snap, query)
		return resp, true, err
	}
	resp, err := p.Reader.ReadLiveActivity(ctx, query)
	return resp, true, err
}

func (p *MultiSQLiteProvider) ReadRepositoryActivity(ctx context.Context, repoID string, query snapshot.ActivityQuery) (snapshot.LiveActivityResponse, bool, error) {
	repos, report := p.discoverRepos()
	if len(repos) == 0 && isDefaultRepository(repoID) {
		snap := snapshot.DisconnectedSnapshot("local-scan", report.Summary)
		snap.Source.LocalState = report.LocalSourceState()
		disc := report
		snap.Source.Discovery = &disc
		resp, err := snapshot.BuildLiveActivityFromSnapshot(snap, query)
		return resp, true, err
	}
	repo, found := p.selectRepo(repos, repoID)
	if !found {
		return snapshot.LiveActivityResponse{}, false, nil
	}
	resp, err := repo.Reader.ReadLiveActivity(ctx, query)
	return resp, true, err
}

func parseActivityTimestamp(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, true
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func parseActivitySince(raw string, ref time.Time) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, true
	}
	if t, ok := parseActivityTimestamp(s); ok && !t.IsZero() {
		return t, true
	}
	switch strings.ToLower(s) {
	case "15m":
		return ref.Add(-15 * time.Minute), true
	case "1h":
		return ref.Add(-1 * time.Hour), true
	case "6h":
		return ref.Add(-6 * time.Hour), true
	case "24h":
		return ref.Add(-24 * time.Hour), true
	case "7d":
		return ref.Add(-7 * 24 * time.Hour), true
	default:
		return time.Time{}, false
	}
}

func parseActivityLimit(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return snapshot.DefaultActivityLimit, true
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 1 || v > snapshot.MaxActivityLimit {
		return 0, false
	}
	return v, true
}

func serveActivityV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, sceneProjection bool) {
	w.Header().Set("Cache-Control", "no-store")
	q := r.URL.Query()

	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}

	limit, ok := parseActivityLimit(q.Get("limit"))
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_limit", "Limit must be an integer between 1 and 500.")
		return
	}

	freezeAt, ok := parseActivityTimestamp(q.Get("freeze_at"))
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_freeze_at", "freeze_at must be a valid RFC3339 timestamp.")
		return
	}

	until, ok := parseActivityTimestamp(q.Get("until"))
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_until", "until must be a valid RFC3339 timestamp.")
		return
	}

	refNow := time.Now().UTC()
	sinceRef := refNow
	if !freezeAt.IsZero() {
		sinceRef = freezeAt
	} else if !until.IsZero() {
		sinceRef = until
	}
	since, ok := parseActivitySince(q.Get("since"), sinceRef)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_since", "since must be a valid RFC3339 timestamp or bounded window (15m, 1h, 6h, 24h, 7d).")
		return
	}
	if !since.IsZero() && !until.IsZero() && since.After(until) {
		writeJSONError(w, http.StatusBadRequest, "invalid_time_window", "since must not be after until.")
		return
	}
	if !since.IsZero() && !freezeAt.IsZero() && since.After(freezeAt) {
		writeJSONError(w, http.StatusBadRequest, "invalid_time_window", "since must not be after freeze_at.")
		return
	}

	rawCursor := strings.TrimSpace(q.Get("cursor"))
	if rawCursor != "" {
		if _, err := snapshot.DecodeActivityCursor(rawCursor); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_cursor", "Malformed or unsupported activity cursor.")
			return
		}
	}

	kinds, err := snapshot.ParseActivityKinds(q.Get("kind"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_kind", "Unsupported activity kind filter.")
		return
	}

	agent := strings.TrimSpace(q.Get("agent"))
	if agent != "" && !safeAgentIDPattern.MatchString(agent) {
		writeJSONError(w, http.StatusBadRequest, "invalid_agent", "Invalid agent identifier filter.")
		return
	}

	query := snapshot.ActivityQuery{
		Since:    since,
		Until:    until,
		FreezeAt: freezeAt,
		Cursor:   rawCursor,
		Limit:    limit,
		Kinds:    kinds,
		Agent:    agent,
		Now:      refNow,
	}
	if sceneProjection {
		if repoID != "" {
			query.SceneScope = repoID
		} else {
			query.SceneScope = "default"
		}
	}

	var resp snapshot.LiveActivityResponse
	switch {
	case provider == nil:
		resp, err = snapshot.BuildLiveActivityFromSnapshot(snapshot.DisconnectedSnapshot("unconnected", ""), query)
	case provider.Mode() == "fixture":
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		resp = snapshot.FixtureLiveActivity(query)
		if sceneProjection && resp.Source.SceneScope == "" {
			resp.Source.SceneScope = resp.Source.Repository
		}
	default:
		if ap, ok := provider.(ActivityProvider); ok {
			var found bool
			resp, found, err = ap.ReadRepositoryActivity(r.Context(), repoID, query)
			if !found {
				writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
				return
			}
			if err != nil && resp.SchemaVersion == "" {
				resp, err = snapshot.BuildLiveActivityFromSnapshot(snapshot.DisconnectedSnapshot(repoID, "Read-only live activity temporarily unavailable."), query)
			}
		} else if mp, ok := provider.(MultiRepoProvider); ok {
			snap, found, snapErr := mp.ReadRepositorySnapshot(r.Context(), repoID)
			if !found {
				writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
				return
			}
			if snapErr != nil && snap.SchemaVersion == "" {
				snap = snapshot.DisconnectedSnapshot(repoID, "Read-only live activity temporarily unavailable.")
			}
			resp, err = snapshot.BuildLiveActivityFromSnapshot(snap, query)
		} else {
			if !isDefaultRepository(repoID) {
				writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
				return
			}
			snap, snapErr := provider.ReadSnapshot(r.Context())
			if snapErr != nil && snap.SchemaVersion == "" {
				snap = snapshot.DisconnectedSnapshot("unconnected", "Read-only live activity temporarily unavailable.")
			}
			resp, err = snapshot.BuildLiveActivityFromSnapshot(snap, query)
		}
	}

	if err != nil && resp.SchemaVersion == "" {
		writeJSONError(w, http.StatusInternalServerError, "activity_unavailable", "Unable to build read-only live activity timeline.")
		return
	}
	resp.ReadOnly = true
	resp.Source.ReadOnly = true
	if sceneProjection && (resp.Source.SceneScope == "" || resp.Source.SceneScope == "default") && resp.Source.Repository != "" {
		resp.Source.SceneScope = resp.Source.Repository
	}

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, resp)
}

func currentActivityResumeCursor(ctx context.Context, provider SnapshotProvider, repoID string) string {
	if provider == nil {
		return ""
	}
	query := snapshot.ActivityQuery{Limit: 1}
	if ap, ok := provider.(ActivityProvider); ok {
		if resp, found, err := ap.ReadRepositoryActivity(ctx, repoID, query); err == nil && found {
			return resp.Window.ResumeCursor
		}
	}
	return ""
}
