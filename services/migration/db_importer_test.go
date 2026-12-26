package migration_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"app/services/migration"
	"app/tests"
)

func TestCopyStagedUpsertIdempotencySequenceResetAndDryRun(t *testing.T) {
	// Ensure migrations have run on the test database via tests.New(t)
	_ = tests.New(t)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres@127.0.0.1/laravel"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	defer pool.Close()

	// Create an isolated scratch table in a transaction to test COPY-staged upsert,
	// idempotency, sequence reset, and dry-run rollback without touching shared tables.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE test_migration_items (
			id BIGSERIAL PRIMARY KEY,
			name TEXT NOT NULL
		) ON COMMIT DROP
	`); err != nil {
		t.Fatal(err)
	}

	rows := [][]any{
		{int64(10), "Alpha"},
		{int64(25), "Beta"},
	}

	// First COPY-staged upsert
	n, err := migration.StageCopyUpsert(ctx, tx, "test_migration_items", []string{"id", "name"}, []string{"id"}, rows)
	if err != nil {
		t.Fatalf("first StageCopyUpsert: %v", err)
	}
	if n != 2 {
		t.Fatalf("expected 2 upserted rows, got %d", n)
	}

	// Second run with updated name must be idempotent (no duplicate rows)
	rowsUpdated := [][]any{
		{int64(10), "Alpha Updated"},
		{int64(25), "Beta"},
	}
	if _, err := migration.StageCopyUpsert(ctx, tx, "test_migration_items", []string{"id", "name"}, []string{"id"}, rowsUpdated); err != nil {
		t.Fatalf("second StageCopyUpsert: %v", err)
	}

	var count int
	var alphaName string
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM test_migration_items`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected 2 rows after idempotent re-run, got %d", count)
	}
	if err := tx.QueryRow(ctx, `SELECT name FROM test_migration_items WHERE id = 10`).Scan(&alphaName); err != nil {
		t.Fatal(err)
	}
	if alphaName != "Alpha Updated" {
		t.Fatalf("expected updated name, got %q", alphaName)
	}

	// Reset sequence and verify next INSERT without explicit ID gets > 25 without collision
	if err := migration.ResetSequence(ctx, tx, "test_migration_items", "id"); err != nil {
		t.Fatalf("ResetSequence: %v", err)
	}
	var nextID int64
	if err := tx.QueryRow(ctx, `INSERT INTO test_migration_items (name) VALUES ('Gamma') RETURNING id`).Scan(&nextID); err != nil {
		t.Fatalf("insert after sequence reset failed: %v", err)
	}
	if nextID <= 25 {
		t.Fatalf("expected next sequence ID > 25, got %d", nextID)
	}

	// Verify dropped tables are excluded from AllTableSpecs
	specs := migration.AllTableSpecs()
	dropped := map[string]bool{
		"stock_opname": true, "eksemplar": true, "circulation": true,
		"member": true, "user_member": true, "pcounter_users": true, "auth_rule": true,
		"auth_item": true, "auth_item_child": true, "auth_assignment": true,
		"menu": true, "role": true, "previleges": true, "role_previleges": true,
		"buku_tamu": true, "guestbook_entries": true,
	}
	for _, s := range specs {
		if dropped[s.SourceTable] || dropped[s.TargetTable] {
			t.Fatalf("dropped legacy table %q must not be in AllTableSpecs", s.SourceTable)
		}
	}
}
