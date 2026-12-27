package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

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
	ctx := testContext(t)
	pool := openTestPool(t, ctx, databaseURL)

	value, err := dbsql.New(pool).CheckConnection(ctx)
	if err != nil || value != 1 {
		t.Fatal("generated connectivity query failed")
	}

	// The second run checks that applying migrations is idempotent.
	for range 2 {
		mustMigrate(t, ctx, databaseURL, "up")
	}
	assertNamespace(t, ctx, pool, true)

	// A second connection verifies persistence independent of the first pool.
	second := openTestPool(t, ctx, databaseURL)
	assertVersion(t, ctx, second, 1)

	assertFailedDownKeepsState(t, ctx, pool, databaseURL)

	mustMigrate(t, ctx, databaseURL, "down")
	assertNamespace(t, ctx, pool, false)
	mustMigrate(t, ctx, databaseURL, "up")
}

func TestConcurrentMigrations(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx := testContext(t)

	results := make(chan error, 2)
	for range 2 {
		go func() { results <- Migrate(ctx, databaseURL, "up") }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Errorf("concurrent migration failed: %v", err)
		}
	}
}

func testContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func openTestPool(t *testing.T, ctx context.Context, databaseURL string) *pgxpool.Pool {
	t.Helper()

	pool, err := Open(ctx, databaseURL, 3*time.Second)
	if err != nil {
		t.Fatal("open disposable database failed")
	}
	t.Cleanup(pool.Close)
	return pool
}

func mustMigrate(t *testing.T, ctx context.Context, databaseURL, direction string) {
	t.Helper()

	if err := Migrate(ctx, databaseURL, direction); err != nil {
		t.Fatalf("migrate %s: %v", direction, err)
	}
}

func assertNamespace(t *testing.T, ctx context.Context, pool *pgxpool.Pool, want bool) {
	t.Helper()

	var exists bool
	err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = 'yomi')").Scan(&exists)
	if err != nil || exists != want {
		t.Fatalf("namespace exists=%t, want %t, err=%v", exists, want, err)
	}
}

func assertVersion(t *testing.T, ctx context.Context, pool *pgxpool.Pool, want int64) {
	t.Helper()

	var version int64
	err := pool.QueryRow(ctx, "SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&version)
	if err != nil || version != want {
		t.Fatalf("migration version=%d, want %d, err=%v", version, want, err)
	}
}

// assertFailedDownKeepsState checks that a failed transactional down migration
// leaves both schema and version intact.
func assertFailedDownKeepsState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, databaseURL string) {
	t.Helper()

	if _, err := pool.Exec(ctx, "CREATE TABLE yomi.migration_guard (id integer PRIMARY KEY)"); err != nil {
		t.Fatal("create migration rollback fixture failed")
	}
	if err := Migrate(ctx, databaseURL, "down"); err == nil {
		t.Fatal("expected nonempty namespace to block down migration")
	}
	assertVersion(t, ctx, pool, 1)

	// DROP succeeds only if the fixture table survived the failed migration.
	if _, err := pool.Exec(ctx, "DROP TABLE yomi.migration_guard"); err != nil {
		t.Fatal("failed migration did not preserve fixture table")
	}
}
