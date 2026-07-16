package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigrateAppliesAndIsIdempotent(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "migrate.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("first Migrate: %v", err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}

	var count int
	if err := st.DB().QueryRow("SELECT COUNT(*) FROM schema_migrations;").Scan(&count); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if count != 8 {
		t.Errorf("applied migrations = %d, want 8", count)
	}
}

func TestMigrateCreatesReviewTagsTable(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "tags_schema.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	var name string
	if err := st.DB().QueryRow(
		"SELECT name FROM sqlite_master WHERE type='table' AND name='review_tags';",
	).Scan(&name); err != nil {
		t.Fatalf("review_tags missing: %v", err)
	}
}

func TestMigrateCreatesReviewsAndSyncRunsTables(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "migrate.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	for _, table := range []string{"reviews", "sync_runs"} {
		var name string
		err := st.DB().QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?;",
			table,
		).Scan(&name)
		if err != nil {
			t.Fatalf("query table %q: %v", table, err)
		}
		if name != table {
			t.Errorf("table name = %q, want %q", name, table)
		}
	}
}
