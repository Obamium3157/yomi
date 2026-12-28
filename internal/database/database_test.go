package database

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"yomi/internal/database/dbsql"
	"yomi/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3/lock"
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
	assertVersion(t, ctx, second, 2)

	// Reverse product tables first, then exercise the namespace's refusal to
	// remove unrelated data. Each down still reverses exactly one migration.
	mustMigrate(t, ctx, databaseURL, "down")

	assertFailedDownKeepsState(t, ctx, pool, databaseURL)

	mustMigrate(t, ctx, databaseURL, "down")
	assertNamespace(t, ctx, pool, false)
	assertVersion(t, ctx, pool, 0)
	mustMigrate(t, ctx, databaseURL, "up")
	assertNamespace(t, ctx, pool, true)
	assertVersion(t, ctx, pool, 2)
}

func TestConcurrentMigrations(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx := testContext(t)
	pool := openTestPool(t, ctx, databaseURL)
	lockConnection := holdMigrationLock(t, ctx, databaseURL)

	first := startMigration(t, ctx, withApplicationName(t, databaseURL, "first-migrator"))
	second := startMigration(t, ctx, withApplicationName(t, databaseURL, "second-migrator"))
	waitForLockAttempt(t, ctx, pool, "first-migrator")
	waitForLockAttempt(t, ctx, pool, "second-migrator")
	assertMigrationPending(t, first)
	assertMigrationPending(t, second)
	assertNamespace(t, ctx, pool, false)

	releaseMigrationLock(t, ctx, lockConnection)
	assertMigrationFinished(t, ctx, first)
	assertMigrationFinished(t, ctx, second)
	assertNamespace(t, ctx, pool, true)
	assertPublicMigrationHistory(t, ctx, pool)
}

func TestCanceledMigrationReleasesResources(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx := testContext(t)
	pool := openTestPool(t, ctx, databaseURL)
	lockConnection := holdMigrationLock(t, ctx, databaseURL)
	requestContext, cancel := context.WithCancel(ctx)
	defer cancel()

	result := startMigration(t, requestContext, withApplicationName(t, databaseURL, "canceled-migrator"))
	waitForLockAttempt(t, ctx, pool, "canceled-migrator")
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected canceled migration, got %v", err)
		}
	case <-ctx.Done():
		t.Fatal("canceled migration did not return")
	}
	waitForDatabaseCondition(t, ctx, pool, `SELECT NOT EXISTS (
		SELECT 1 FROM pg_stat_activity WHERE application_name = $1)`, "canceled-migrator")
	assertNamespace(t, ctx, pool, false)

	releaseMigrationLock(t, ctx, lockConnection)
	mustMigrate(t, ctx, databaseURL, "up")
	assertPublicMigrationHistory(t, ctx, pool)
}

func TestMigrationsKeepHistoryWhenCurrentSchemaChanges(t *testing.T) {
	// This reproduces the default "$user",public path for the Compose user yomi,
	// without creating a shared role on the disposable PostgreSQL server.
	databaseURL := withSearchPath(t, testdb.New(t), "yomi,public")
	ctx := testContext(t)
	pool := openTestPool(t, ctx, databaseURL)
	assertCurrentSchema(t, ctx, pool, "public")

	mustMigrate(t, ctx, databaseURL, "up")
	assertCurrentSchema(t, ctx, pool, "yomi")

	// Each Migrate call opens a new pool, as a recreated migration container does.
	mustMigrate(t, ctx, databaseURL, "up")
	assertPublicMigrationHistory(t, ctx, pool)

	mustMigrate(t, ctx, databaseURL, "down")
	assertNamespace(t, ctx, pool, true)
	assertVersion(t, ctx, pool, 1)
	mustMigrate(t, ctx, databaseURL, "down")
	assertNamespace(t, ctx, pool, false)
	assertVersion(t, ctx, pool, 0)
	mustMigrate(t, ctx, databaseURL, "up")
	assertNamespace(t, ctx, pool, true)
	assertPublicMigrationHistory(t, ctx, pool)
}

func withSearchPath(t *testing.T, databaseURL, searchPath string) string {
	t.Helper()

	u, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal("parse disposable database URL failed")
	}
	query := u.Query()
	query.Set("search_path", searchPath)
	u.RawQuery = query.Encode()
	return u.String()
}

func assertCurrentSchema(t *testing.T, ctx context.Context, pool *pgxpool.Pool, want string) {
	t.Helper()

	var schema string
	if err := pool.QueryRow(ctx, "SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatalf("read current schema: %v", err)
	}
	if schema != want {
		t.Fatalf("current schema=%q, want %q", schema, want)
	}
}

func assertPublicMigrationHistory(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	assertVersion(t, ctx, pool, 2)

	var shadowTables int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_tables
		WHERE tablename = 'goose_db_version' AND schemaname <> 'public'`).Scan(&shadowTables)
	if err != nil {
		t.Fatalf("check for shadow migration history: %v", err)
	}
	if shadowTables != 0 {
		t.Fatalf("found %d migration history tables outside public", shadowTables)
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

	// Goose keeps up/down history; an older applied row must not hide a later down.
	var version int64
	err := pool.QueryRow(ctx, `SELECT COALESCE(max(version_id), 0) FROM (
		SELECT DISTINCT ON (version_id) version_id, is_applied
		FROM public.goose_db_version ORDER BY version_id, id DESC
	) AS latest WHERE is_applied`).Scan(&version)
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
	if _, err := pool.Exec(ctx, "INSERT INTO yomi.migration_guard (id) VALUES (42)"); err != nil {
		t.Fatal("insert migration rollback fixture failed")
	}
	if err := Migrate(ctx, databaseURL, "down"); err == nil {
		t.Fatal("expected nonempty namespace to block down migration")
	}
	assertVersion(t, ctx, pool, 1)

	var id int
	if err := pool.QueryRow(ctx, "SELECT id FROM yomi.migration_guard").Scan(&id); err != nil || id != 42 {
		t.Fatalf("failed migration did not preserve fixture data: id=%d err=%v", id, err)
	}

	// DROP succeeds only if the fixture table survived the failed migration.
	if _, err := pool.Exec(ctx, "DROP TABLE yomi.migration_guard"); err != nil {
		t.Fatal("failed migration did not preserve fixture table")
	}
}

func withApplicationName(t *testing.T, databaseURL, name string) string {
	t.Helper()
	u, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal("parse disposable database URL failed")
	}
	query := u.Query()
	query.Set("application_name", name)
	u.RawQuery = query.Encode()
	return u.String()
}

func holdMigrationLock(t *testing.T, ctx context.Context, databaseURL string) *pgx.Conn {
	t.Helper()
	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal("connect migration lock owner failed")
	}
	t.Cleanup(func() {
		closeContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := connection.Close(closeContext); err != nil {
			t.Errorf("close migration lock owner: %v", err)
		}
	})
	if _, err := connection.Exec(ctx, "SELECT pg_advisory_lock($1)", lock.DefaultLockID); err != nil {
		t.Fatal("acquire migration lock failed")
	}
	return connection
}

func releaseMigrationLock(t *testing.T, ctx context.Context, connection *pgx.Conn) {
	t.Helper()
	var unlocked bool
	if err := connection.QueryRow(ctx, "SELECT pg_advisory_unlock($1)", lock.DefaultLockID).Scan(&unlocked); err != nil || !unlocked {
		t.Fatalf("release migration lock: unlocked=%t err=%v", unlocked, err)
	}
}

func startMigration(t *testing.T, parent context.Context, databaseURL string) <-chan error {
	t.Helper()
	ctx, cancel := context.WithCancel(parent)
	result := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result <- Migrate(ctx, databaseURL, "up")
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("migration goroutine did not stop")
		}
	})
	return result
}

func waitForLockAttempt(t *testing.T, ctx context.Context, pool *pgxpool.Pool, name string) {
	t.Helper()
	// Goose probes with pg_try_advisory_lock, so a failed attempt is idle rather
	// than a blocked pg_locks row. Observe the actual query, not elapsed time.
	waitForDatabaseCondition(t, ctx, pool, `SELECT EXISTS (
		SELECT 1 FROM pg_stat_activity
		WHERE application_name = $1 AND query LIKE '%pg_try_advisory_lock%')`, name)
}

func waitForDatabaseCondition(t *testing.T, ctx context.Context, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var ready bool
		if err := pool.QueryRow(ctx, query, args...).Scan(&ready); err != nil {
			t.Fatalf("observe database condition: %v", err)
		}
		if ready {
			return
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatalf("database condition was not reached: %v", ctx.Err())
		}
	}
}

func assertMigrationPending(t *testing.T, result <-chan error) {
	t.Helper()
	select {
	case err := <-result:
		t.Fatalf("migration returned while another session held its lock: %v", err)
	default:
	}
}

func assertMigrationFinished(t *testing.T, ctx context.Context, result <-chan error) {
	t.Helper()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("migration failed: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("migration did not finish after lock release")
	}
}
