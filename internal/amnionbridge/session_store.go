package amnionbridge

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const amnionSessionsSchemaSQL = `
CREATE TABLE IF NOT EXISTS amnion_sessions (
	id TEXT PRIMARY KEY,
	repo_id TEXT NOT NULL,
	thread_index INTEGER NOT NULL DEFAULT 0,
	parent_intent_id TEXT NOT NULL DEFAULT '',
	todo_ids_json TEXT NOT NULL DEFAULT '[]',
	todo_cardinality TEXT NOT NULL DEFAULT 'create_new',
	spatial_context_json TEXT NOT NULL DEFAULT '{}',
	prompt TEXT NOT NULL,
	source TEXT NOT NULL DEFAULT 'text',
	harness TEXT NOT NULL DEFAULT 'antigravity',
	model TEXT NOT NULL DEFAULT 'latest',
	route_source TEXT NOT NULL DEFAULT 'repo_default',
	state TEXT NOT NULL DEFAULT 'ack',
	summary TEXT NOT NULL DEFAULT '',
	question TEXT NOT NULL DEFAULT '',
	result TEXT NOT NULL DEFAULT '',
	auth_action TEXT NOT NULL DEFAULT '',
	auth_provider TEXT NOT NULL DEFAULT '',
	auth_url TEXT NOT NULL DEFAULT '',
	run_id TEXT NOT NULL DEFAULT '',
	persistence_target TEXT NOT NULL DEFAULT 'decapod_db',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_amnion_sessions_repo_created ON amnion_sessions(repo_id, created_at DESC);
`

// resolveSessionDBPath prefers <canonRoot>/.decapod/data/decapod.db when the target
// repository has Decapod configured, falling back to ~/.config/darkmatter/sessions.db.
func (b *Bridge) resolveSessionDBPath(canonRoot string) (dbPath string, target string, decapodConfigured bool) {
	if strings.TrimSpace(canonRoot) != "" {
		decapodDir := filepath.Join(canonRoot, ".decapod")
		if st, err := os.Stat(decapodDir); err == nil && st.IsDir() {
			dataDir := filepath.Join(decapodDir, "data")
			if err := os.MkdirAll(dataDir, 0o700); err == nil {
				return filepath.Join(dataDir, "decapod.db"), "decapod_db", true
			}
		}
	}
	if strings.TrimSpace(b.opts.RoutingOverridePath) != "" {
		return filepath.Join(filepath.Dir(b.opts.RoutingOverridePath), "sessions.db"), "local_fallback", false
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(cfgDir) == "" {
		return "", "memory_only", false
	}
	dmDir := filepath.Join(cfgDir, "darkmatter")
	_ = os.MkdirAll(dmDir, 0o700)
	return filepath.Join(dmDir, "sessions.db"), "local_fallback", false
}

func openAmnionSessionDB(dbPath string) (*sql.DB, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, os.ErrNotExist
	}
	db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(3000)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(amnionSessionsSchemaSQL); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// upsertAmnionSession persists a voice/chat session + todo correlation durably to SQLite.
func (b *Bridge) upsertAmnionSession(canonRoot string, item StashedIntent) (string, bool) {
	dbPath, target, decapodCfg := b.resolveSessionDBPath(canonRoot)
	if dbPath == "" {
		return target, decapodCfg
	}
	db, err := openAmnionSessionDB(dbPath)
	if err != nil {
		return "memory_only", decapodCfg
	}
	defer db.Close()

	todoJSON, _ := json.Marshal(item.TodoIDs)
	if len(item.TodoIDs) == 0 {
		todoJSON = []byte("[]")
	}
	spatialJSON := []byte("{}")
	if item.SpatialContext != nil {
		if raw, err := json.Marshal(item.SpatialContext); err == nil {
			spatialJSON = raw
		}
	}
	card := strings.TrimSpace(item.TodoCardinality)
	if card == "" {
		card = inferTodoCardinality(item.TodoIDs)
	}
	_, _ = db.Exec(`
		INSERT INTO amnion_sessions (
			id, repo_id, thread_index, parent_intent_id, todo_ids_json, todo_cardinality,
			spatial_context_json, prompt, source, harness, model, route_source,
			state, summary, question, result, auth_action, auth_provider, auth_url,
			run_id, persistence_target, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			todo_ids_json = excluded.todo_ids_json,
			todo_cardinality = excluded.todo_cardinality,
			state = excluded.state,
			summary = excluded.summary,
			question = excluded.question,
			result = excluded.result,
			auth_action = excluded.auth_action,
			auth_provider = excluded.auth_provider,
			auth_url = excluded.auth_url,
			run_id = excluded.run_id,
			updated_at = excluded.updated_at
	`,
		item.ID, item.RepoID, item.ThreadIndex, item.ParentIntentID, string(todoJSON), card,
		string(spatialJSON), item.Prompt, item.Source, item.EffectiveRoute.Harness, item.EffectiveRoute.Model, item.RouteSource,
		item.State, item.Summary, item.Question, item.Result, item.AuthAction, item.AuthProvider, item.AuthURL,
		item.RunID, target, item.CreatedAt, item.UpdatedAt,
	)
	return target, decapodCfg
}

// loadPersistedAmnionSessions reads persisted voice/chat sessions from the repo's Decapod DB (or fallback).
func (b *Bridge) loadPersistedAmnionSessions(canonRoot, repoID string, limit int) []StashedIntent {
	if limit <= 0 {
		limit = maxStashedIntents
	}
	dbPath, _, _ := b.resolveSessionDBPath(canonRoot)
	if dbPath == "" {
		return nil
	}
	if _, err := os.Stat(dbPath); err != nil {
		return nil
	}
	db, err := openAmnionSessionDB(dbPath)
	if err != nil {
		return nil
	}
	defer db.Close()

	var rows *sql.Rows
	if strings.TrimSpace(repoID) != "" {
		rows, err = db.Query(`
			SELECT id, repo_id, thread_index, parent_intent_id, todo_ids_json, todo_cardinality,
			       spatial_context_json, prompt, source, harness, model, route_source,
			       state, summary, question, result, auth_action, auth_provider, auth_url,
			       run_id, persistence_target, created_at, updated_at
			FROM amnion_sessions
			WHERE repo_id = ?
			ORDER BY created_at DESC
			LIMIT ?
		`, repoID, limit)
	} else {
		rows, err = db.Query(`
			SELECT id, repo_id, thread_index, parent_intent_id, todo_ids_json, todo_cardinality,
			       spatial_context_json, prompt, source, harness, model, route_source,
			       state, summary, question, result, auth_action, auth_provider, auth_url,
			       run_id, persistence_target, created_at, updated_at
			FROM amnion_sessions
			ORDER BY created_at DESC
			LIMIT ?
		`, limit)
	}
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []StashedIntent
	for rows.Next() {
		var it StashedIntent
		var todoJSON, spatialJSON string
		if err := rows.Scan(
			&it.ID, &it.RepoID, &it.ThreadIndex, &it.ParentIntentID, &todoJSON, &it.TodoCardinality,
			&spatialJSON, &it.Prompt, &it.Source, &it.EffectiveRoute.Harness, &it.EffectiveRoute.Model, &it.RouteSource,
			&it.State, &it.Summary, &it.Question, &it.Result, &it.AuthAction, &it.AuthProvider, &it.AuthURL,
			&it.RunID, &it.PersistenceTarget, &it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(todoJSON), &it.TodoIDs)
		var sc map[string]any
		if json.Unmarshal([]byte(spatialJSON), &sc) == nil && len(sc) > 0 {
			it.SpatialContext = sc
		}
		out = append(out, it)
	}
	return out
}

func inferTodoCardinality(todoIDs []string) string {
	switch len(todoIDs) {
	case 0:
		return "create_new"
	case 1:
		return "attach_existing"
	default:
		return "fan_out_many"
	}
}
