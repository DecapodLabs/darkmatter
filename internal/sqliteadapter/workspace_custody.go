package sqliteadapter

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func readWorkspaces(ctx context.Context, db sqliteQueries, tables map[string]bool, events []snapshot.Event, now time.Time) ([]snapshot.Workspace, error) {
	var bindings, sessions []snapshot.Workspace
	var bindingErr, sessionErr error
	if tables["authoring_bindings"] {
		bindings, bindingErr = readWorkspaceBindings(ctx, db, tables["tasks"], now)
	}
	if tables["sessions"] {
		sessions, sessionErr = readWorkspaceSessions(ctx, db)
	}
	workspaces := append(bindings, sessions...)
	return append(workspaces, observedWorkspaceReleases(events)...), errors.Join(bindingErr, sessionErr)
}

func readWorkspaceBindings(ctx context.Context, db sqliteQueries, tasksAvailable bool, now time.Time) ([]snapshot.Workspace, error) {
	bindingColumns, err := tableColumns(ctx, db, "authoring_bindings")
	if err != nil {
		return nil, err
	}
	bindingGeneration := "0"
	if bindingColumns["lease_generation"] {
		bindingGeneration = "COALESCE(b.lease_generation, 0)"
	}
	taskCols := map[string]bool{}
	join := ""
	if tasksAvailable {
		taskCols, err = tableColumns(ctx, db, "tasks")
		if err != nil {
			return nil, err
		}
		join = "LEFT JOIN tasks t ON t.id = b.task_id"
	}
	taskField := func(name, fallback string) string {
		if taskCols[name] {
			return "COALESCE(t." + name + ", " + fallback + ")"
		}
		return fallback
	}

	query := fmt.Sprintf(`
		SELECT COALESCE(b.worktree_id,''), COALESCE(b.task_id,''), COALESCE(b.agent_id,''),
		       COALESCE(b.branch,''), COALESCE(b.updated_at,''), %s, %s, %s, %s, %s, %s
		FROM authoring_bindings b %s
		ORDER BY b.updated_at DESC, b.worktree_id
		LIMIT ?
	`, bindingGeneration, taskField("assigned_to", "''"), taskField("lease_generation", "0"),
		taskField("lease_lifecycle", "''"), taskField("status", "''"), taskField("lease_expires_at", "''"), join)
	rows, err := db.QueryContext(ctx, query, defaultMaxWorkspaces)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bindings []snapshot.Workspace
	matches := make(map[string]int)
	for rows.Next() {
		w := snapshot.Workspace{RecordKind: "authoring_binding"}
		var taskStatus, expires string
		if err := rows.Scan(&w.ID, &w.TaskID, &w.Owner, &w.Branch, &w.UpdatedAt, &w.LeaseGeneration,
			&w.TaskLeaseAssignee, &w.TaskLeaseGeneration, &w.TaskLeaseLifecycle, &taskStatus, &expires); err != nil {
			return nil, err
		}
		w.UpdatedAt = normalizeTimestamp(w.UpdatedAt)
		classifyWorkspaceBinding(&w, taskStatus, expires, now)
		if w.Status == "active" {
			matches[w.TaskID]++
		}
		bindings = append(bindings, w)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range bindings {
		w := &bindings[i]
		if w.Status == "active" && matches[w.TaskID] > 1 {
			w.Status = "idle"
			w.CustodyState = "conflicting_bindings"
		}
	}
	return bindings, nil
}

func classifyWorkspaceBinding(w *snapshot.Workspace, taskStatus, expires string, now time.Time) {
	w.Status = "idle"
	w.CustodyState = "unconfirmed"
	terminal := snapshot.NormalizeTaskStatus(taskStatus)
	if terminal == "done" || terminal == "closed" || w.TaskLeaseLifecycle == "released" || w.TaskLeaseLifecycle == "yielded" {
		w.Status = "retired"
		w.CustodyState = "retired"
		return
	}
	if w.Owner != "" && w.TaskLeaseAssignee != "" && w.Owner != w.TaskLeaseAssignee ||
		w.LeaseGeneration > 0 && w.TaskLeaseGeneration > 0 && w.LeaseGeneration != w.TaskLeaseGeneration {
		w.CustodyState = "superseded"
		return
	}
	if w.ID == "" || w.Branch == "" || w.TaskID == "" || w.Owner == "" ||
		w.TaskLeaseAssignee == "" || w.LeaseGeneration <= 0 || w.TaskLeaseGeneration <= 0 {
		return
	}

	expiresAt, err := time.Parse(time.RFC3339, normalizeTimestamp(expires))
	if err == nil {
		w.LeaseExpiresAt = expiresAt.UTC().Format(time.RFC3339)
	}
	if w.TaskLeaseLifecycle == "expired" || (err == nil && !expiresAt.After(now)) {
		w.CustodyState = "expired"
		return
	}
	if err != nil || (taskStatus != "open" && taskStatus != "in_progress") {
		return
	}
	switch w.TaskLeaseLifecycle {
	case "claimed", "extended", "reclaimed":
		w.CustodyState = "matching_lease"
		w.Status = "active"
	}
}

func readWorkspaceSessions(ctx context.Context, db sqliteQueries) ([]snapshot.Workspace, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(id,''), COALESCE(title,''), COALESCE(actor,''), COALESCE(status,''), COALESCE(updated_at,'')
		FROM sessions ORDER BY updated_at DESC, id LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []snapshot.Workspace
	for rows.Next() {
		session := snapshot.Workspace{RecordKind: "session", CustodyState: "session_only", Status: "idle"}
		var id string
		if err := rows.Scan(&id, &session.SessionTitle, &session.Owner, &session.SessionStatus, &session.UpdatedAt); err != nil {
			return nil, err
		}
		if id == "" {
			continue
		}
		session.ID = "session:" + id
		session.UpdatedAt = normalizeTimestamp(session.UpdatedAt)
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

func observedWorkspaceReleases(events []snapshot.Event) []snapshot.Workspace {
	var releases []snapshot.Workspace
	for _, event := range events {
		if event.EventID == "" || event.Stream != "workspace_lifecycle" ||
			(event.Kind != "authoring.release" && event.Kind != "workspace.authoring.release") {
			continue
		}
		payload := event.Payload
		if nested, ok := payload["payload"].(map[string]any); ok {
			payload = nested
		}
		worktree := firstString(payload, "worktree_id")
		if worktree == "" {
			continue
		}
		release := snapshot.Workspace{
			ID: "release:" + event.EventID, RecordKind: "release_receipt", CustodyState: "released", Status: "retired",
			TaskID: event.TaskID, UpdatedAt: event.TS, Branch: firstString(payload, "branch"),
			WorktreeID: worktree, ReleaseEventID: event.EventID, ReleaseActor: event.Actor,
		}
		if gen, ok := payload["lease_generation"].(float64); ok && gen > 0 && gen <= 4294967295 && gen == float64(int64(gen)) {
			release.LeaseGeneration = int64(gen)
		}
		releases = append(releases, release)
	}
	sort.Slice(releases, func(i, j int) bool {
		if releases[i].UpdatedAt == releases[j].UpdatedAt {
			return releases[i].ID < releases[j].ID
		}
		return releases[i].UpdatedAt > releases[j].UpdatedAt
	})
	return releases[:min(50, len(releases))]
}
