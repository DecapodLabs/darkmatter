package sqliteadapter

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestSQLiteSchemaCacheHitAndDDLInvalidation(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "decapod.db")

	rw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open rw sqlite: %v", err)
	}
	defer rw.Close()

	if _, err := rw.ExecContext(ctx, `CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT)`); err != nil {
		t.Fatalf("create tasks table: %v", err)
	}

	ro, err := openReadOnlySQLite(dbPath)
	if err != nil {
		t.Fatalf("open ro sqlite: %v", err)
	}
	defer ro.Close()

	info, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat db: %v", err)
	}

	ctx1 := withSQLiteSchema(ctx, dbPath, info, ro)
	tables1, err := listObservationTables(ctx1, ro)
	if err != nil || !tables1["tasks"] {
		t.Fatalf("expected tasks table on first lookup, got %v err=%v", tables1, err)
	}
	cols1, err := tableColumns(ctx1, ro, "tasks")
	if err != nil || !cols1["id"] || !cols1["title"] || cols1["priority"] {
		t.Fatalf("unexpected initial columns: %v err=%v", cols1, err)
	}

	ctx2 := withSQLiteSchema(ctx, dbPath, info, ro)
	if schemaFromContext(ctx1) != schemaFromContext(ctx2) {
		t.Fatalf("expected identical schema cache entry on unchanged schema_version")
	}

	if _, err := rw.ExecContext(ctx, `ALTER TABLE tasks ADD COLUMN priority TEXT`); err != nil {
		t.Fatalf("alter tasks table: %v", err)
	}

	info2, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat db after DDL: %v", err)
	}
	ctx3 := withSQLiteSchema(ctx, dbPath, info2, ro)
	if schemaFromContext(ctx3) == schemaFromContext(ctx1) {
		t.Fatalf("expected new schema cache entry after DDL schema_version bump")
	}
	cols3, err := tableColumns(ctx3, ro, "tasks")
	if err != nil || !cols3["priority"] {
		t.Fatalf("expected newly added priority column after DDL invalidation, got %v err=%v", cols3, err)
	}
}

func TestSQLiteSchemaCacheInvalidatesOnFileReplacement(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "decapod.db")

	createDB := func(ddl string) {
		rw, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatalf("open rw sqlite: %v", err)
		}
		if _, err := rw.ExecContext(ctx, ddl); err != nil {
			rw.Close()
			t.Fatalf("exec ddl: %v", err)
		}
		rw.Close()
	}

	createDB(`CREATE TABLE tasks (id TEXT PRIMARY KEY, alpha TEXT)`)
	info1, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat db1: %v", err)
	}
	ro1, err := openReadOnlySQLite(dbPath)
	if err != nil {
		t.Fatalf("open ro1: %v", err)
	}
	ctx1 := withSQLiteSchema(ctx, dbPath, info1, ro1)
	cols1, err := tableColumns(ctx1, ro1, "tasks")
	ro1.Close()
	if err != nil || !cols1["alpha"] || cols1["beta"] {
		t.Fatalf("unexpected cols1: %v err=%v", cols1, err)
	}

	tmpPath := filepath.Join(dir, "replacement.db")
	rw2, err := sql.Open("sqlite", tmpPath)
	if err != nil {
		t.Fatalf("open replacement sqlite: %v", err)
	}
	if _, err := rw2.ExecContext(ctx, `CREATE TABLE tasks (id TEXT PRIMARY KEY, beta TEXT)`); err != nil {
		rw2.Close()
		t.Fatalf("create replacement table: %v", err)
	}
	rw2.Close()
	if err := os.Rename(tmpPath, dbPath); err != nil {
		t.Fatalf("rename replacement db: %v", err)
	}

	info2, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat db2: %v", err)
	}
	ro2, err := openReadOnlySQLite(dbPath)
	if err != nil {
		t.Fatalf("open ro2: %v", err)
	}
	defer ro2.Close()

	ctx2 := withSQLiteSchema(ctx, dbPath, info2, ro2)
	cols2, err := tableColumns(ctx2, ro2, "tasks")
	if err != nil || cols2["alpha"] || !cols2["beta"] {
		t.Fatalf("expected replaced DB schema (beta only), got %v err=%v", cols2, err)
	}
}

func TestSQLiteSchemaCacheBoundedAndConcurrent(t *testing.T) {
	cache := &sqliteSchemaCache{entries: make(map[string]*sqliteSchemaEntry)}
	dir := t.TempDir()
	f := filepath.Join(dir, "dummy.db")
	if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
		t.Fatalf("write dummy file: %v", err)
	}
	info, err := os.Stat(f)
	if err != nil {
		t.Fatalf("stat dummy file: %v", err)
	}

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for i := 0; i < maxSchemaCacheEntries*2; i++ {
				p := filepath.Join(dir, fmt.Sprintf("db-%d-%d.db", gid, i))
				e := cache.getOrInit(p, info, 1)
				e.setTables(map[string]bool{"tasks": true})
				_ = e.getTables()
				e.setColumns("tasks", map[string]bool{"id": true})
				_, _ = e.getColumns("tasks")
			}
		}(g)
	}
	wg.Wait()

	cache.mu.RLock()
	size := len(cache.entries)
	cache.mu.RUnlock()
	if size > maxSchemaCacheEntries {
		t.Fatalf("expected bounded cache size <= %d, got %d", maxSchemaCacheEntries, size)
	}
}
