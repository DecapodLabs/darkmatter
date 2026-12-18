package sqliteadapter

import (
	"context"
	"os"
	"path/filepath"
	"sync"
)

const maxSchemaCacheEntries = 64

type sqliteSchemaContextKey struct{}

type sqliteSchemaEntry struct {
	mu            sync.RWMutex
	fileInfo      os.FileInfo
	schemaVersion int64
	tables        map[string]bool
	columns       map[string]map[string]bool
}

type sqliteSchemaCache struct {
	mu      sync.RWMutex
	entries map[string]*sqliteSchemaEntry
}

var defaultSchemaCache = &sqliteSchemaCache{
	entries: make(map[string]*sqliteSchemaEntry),
}

func withSQLiteSchema(ctx context.Context, dbPath string, fileInfo os.FileInfo, q sqliteQueries) context.Context {
	if dbPath == "" || fileInfo == nil || q == nil {
		return ctx
	}
	var schemaVersion int64
	if err := q.QueryRowContext(ctx, `PRAGMA schema_version`).Scan(&schemaVersion); err != nil {
		return ctx
	}
	entry := defaultSchemaCache.getOrInit(filepath.Clean(dbPath), fileInfo, schemaVersion)
	return context.WithValue(ctx, sqliteSchemaContextKey{}, entry)
}

func schemaFromContext(ctx context.Context) *sqliteSchemaEntry {
	if ctx == nil {
		return nil
	}
	entry, _ := ctx.Value(sqliteSchemaContextKey{}).(*sqliteSchemaEntry)
	return entry
}

func (c *sqliteSchemaCache) getOrInit(cleanPath string, fileInfo os.FileInfo, schemaVersion int64) *sqliteSchemaEntry {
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
	if len(c.entries) >= maxSchemaCacheEntries {

		c.entries = make(map[string]*sqliteSchemaEntry, maxSchemaCacheEntries/2)
	}
	entry = &sqliteSchemaEntry{
		fileInfo:      fileInfo,
		schemaVersion: schemaVersion,
		columns:       make(map[string]map[string]bool),
	}
	c.entries[cleanPath] = entry
	return entry
}

func (e *sqliteSchemaEntry) getTables() map[string]bool {
	e.mu.RLock()
	t := e.tables
	e.mu.RUnlock()
	return t
}

func (e *sqliteSchemaEntry) setTables(tables map[string]bool) {
	e.mu.Lock()
	if e.tables == nil {
		e.tables = tables
	}
	e.mu.Unlock()
}

func (e *sqliteSchemaEntry) getColumns(table string) (map[string]bool, bool) {
	e.mu.RLock()
	cols, ok := e.columns[table]
	e.mu.RUnlock()
	return cols, ok
}

func (e *sqliteSchemaEntry) setColumns(table string, cols map[string]bool) {
	e.mu.Lock()
	if _, exists := e.columns[table]; !exists {
		e.columns[table] = cols
	}
	e.mu.Unlock()
}
