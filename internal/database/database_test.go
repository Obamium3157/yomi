package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"yomi/internal/database/dbsql"
	"yomi/internal/testdb"
)

func TestOpenRejectsInvalidSettings(t *testing.T) {
	pool, err := Open(context.Background(), "postgres://%", time.Second)
	if err == nil || pool != nil {
		t.Fatal("expected parse failure without pool")
	}
}

func TestOpenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	pool, err := Open(ctx, "postgres://localhost:1/unreachable?sslmode=disable", time.Second)
	if pool != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled connection and no pool, got %v", err)
	}
}

func TestPostgresConnectivityAndMigrations(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := Open(ctx, databaseURL, 3*time.Second)
	if err != nil {
		t.Fatal("open disposable database failed")
	}
	t.Cleanup(pool.Close)
	value, err := dbsql.New(pool).CheckConnection(ctx)
	if err != nil || value != 1 {
		t.Fatal("generated connectivity query failed")
	}

	for i := 0; i < 2; i++ {
		if err := Migrate(ctx, databaseURL, "up"); err != nil {
			t.Fatalf("apply migrations: %v", err)
		}
	}
	var exists bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = 'yomi')").Scan(&exists); err != nil || !exists {
		t.Fatal("migration did not create application namespace")
	}
	// A second connection verifies persistence independent of the first pool.
	second, err := Open(ctx, databaseURL, 3*time.Second)
	if err != nil {
		t.Fatal("reconnect after migrations failed")
	}
	var version int64
	err = second.QueryRow(ctx, "SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&version)
	second.Close()
	if err != nil || version != 1 {
		t.Fatalf("migration version=%d, err=%v", version, err)
	}
	// A failed transactional down migration must leave both schema and version intact.
	if _, err := pool.Exec(ctx, "CREATE TABLE yomi.migration_guard (id integer PRIMARY KEY)"); err != nil {
		t.Fatal("create migration rollback fixture failed")
	}
	if err := Migrate(ctx, databaseURL, "down"); err == nil {
		t.Fatal("expected nonempty namespace to block down migration")
	}
	if err := pool.QueryRow(ctx, "SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&version); err != nil || version != 1 {
		t.Fatal("failed migration changed version history")
	}
	if _, err := pool.Exec(ctx, "DROP TABLE yomi.migration_guard"); err != nil {
		t.Fatal("failed migration did not preserve fixture table")
	}
	if err := Migrate(ctx, databaseURL, "down"); err != nil {
		t.Fatalf("reverse migration: %v", err)
	}
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = 'yomi')").Scan(&exists); err != nil || exists {
		t.Fatal("down migration did not remove namespace")
	}
	if err := Migrate(ctx, databaseURL, "up"); err != nil {
		t.Fatalf("reapply migration: %v", err)
	}
}

func TestConcurrentMigrations(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { results <- Migrate(ctx, databaseURL, "up") }()
	}
	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Errorf("concurrent migration failed: %v", err)
		}
	}
}
