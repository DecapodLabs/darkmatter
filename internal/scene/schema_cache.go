package scene

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sync"
)

const maxSceneSchemaCacheEntries = 64

type sceneSchemaContextKey struct{}

type sceneSchemaEntry struct {
	mu            sync.RWMutex
	fileInfo      os.FileInfo
	schemaVersion int64
	tables        map[string]bool
	columns       map[string]map[string]bool
}

type sceneSchemaCache struct {
	mu      sync.RWMutex
	entries map[string]*sceneSchemaEntry
}

var defaultSceneSchemaCache = &sceneSchemaCache{
	entries: make(map[string]*sceneSchemaEntry),
}

func withSceneSchema(ctx context.Context, dbPath string, fileInfo os.FileInfo, db *sql.DB) context.Context {
	if dbPath == "" || fileInfo == nil || db == nil {
		return ctx
	}
	var schemaVersion int64
	if err := db.QueryRowContext(ctx, `PRAGMA schema_version`).Scan(&schemaVersion); err != nil {
		return ctx
	}
	entry := defaultSceneSchemaCache.getOrInit(filepath.Clean(dbPath), fileInfo, schemaVersion)
	return context.WithValue(ctx, sceneSchemaContextKey{}, entry)
}

func sceneSchemaFromContext(ctx context.Context) *sceneSchemaEntry {
	if ctx == nil {
		return nil
	}
	entry, _ := ctx.Value(sceneSchemaContextKey{}).(*sceneSchemaEntry)
	return entry
}

func (c *sceneSchemaCache) getOrInit(cleanPath string, fileInfo os.FileInfo, schemaVersion int64) *sceneSchemaEntry {
	c.mu.RLock()
	entry := c.entries[cleanPath]
	c.mu.RUnlock()
	if entry != nil && entry.schemaVersion == schemaVersion && os.SameFile(entry.fileInfo, fileInfo) {
		return entry
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	entry = c.entries[cleanPath]
	if entry != nil && entry.schemaVersion == schemaVersion && os.SameFile(entry.fileInfo, fileInfo) {
		return entry
	}
	if len(c.entries) >= maxSceneSchemaCacheEntries {
		c.entries = make(map[string]*sceneSchemaEntry, maxSceneSchemaCacheEntries/2)
	}
	entry = &sceneSchemaEntry{
		fileInfo:      fileInfo,
		schemaVersion: schemaVersion,
		columns:       make(map[string]map[string]bool),
	}
	c.entries[cleanPath] = entry
	return entry
}

func (e *sceneSchemaEntry) getTables() map[string]bool {
	e.mu.RLock()
	t := e.tables
	e.mu.RUnlock()
	return t
}

func (e *sceneSchemaEntry) setTables(tables map[string]bool) {
	e.mu.Lock()
	if e.tables == nil {
		e.tables = tables
	}
	e.mu.Unlock()
}

func (e *sceneSchemaEntry) getColumns(table string) (map[string]bool, bool) {
	e.mu.RLock()
	cols, ok := e.columns[table]
	e.mu.RUnlock()
	return cols, ok
}

func (e *sceneSchemaEntry) setColumns(table string, cols map[string]bool) {
	e.mu.Lock()
	if _, exists := e.columns[table]; !exists {
		e.columns[table] = cols
	}
	e.mu.Unlock()
}
