package httpapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"yomi/internal/database"
	"yomi/internal/database/dbsql"
	"yomi/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestHealthDuringDatabaseLoss(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool := openPool(t, ctx, databaseURL)
	handler := newDatabaseHandler(pool)
	assertStatus(t, handler, readyPath, http.StatusOK)

	admin := connectAdmin(t, ctx)
	databaseName := pool.Config().ConnConfig.Database
	disconnectDatabase(t, ctx, admin, databaseName)

	assertStatus(t, handler, readyPath, http.StatusServiceUnavailable)
	assertStatus(t, handler, "/health/live", http.StatusOK)

	allowConnections(t, ctx, admin, databaseName, true)
	waitForReadiness(t, ctx, handler)
}

func TestReadinessCancelsRunningSQL(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	pool := openPool(t, ctx, databaseURL)

	queryErrors := make(chan error, 1)
	handler := NewHandler(func(ctx context.Context) error {
		_, err := pool.Exec(ctx, "SELECT pg_sleep(60)")
		queryErrors <- err
		return err
	}, 500*time.Millisecond, quietLogger())

	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, readyPath, nil).WithContext(ctx))
	}()
	t.Cleanup(func() {
		cancel()
		waitForHTTP(t, done)
	})

	waitForSleepingQuery(t, ctx, pool)
	waitForHTTP(t, done)

	if err := <-queryErrors; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("SQL query was not canceled by readiness deadline: %v", err)
	}
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expired SQL readiness status=%d", response.Code)
	}
	if _, err := pool.Exec(ctx, "SELECT 1"); err != nil {
		t.Fatalf("pool unusable after SQL cancellation: %v", err)
	}
}

func openPool(t *testing.T, ctx context.Context, databaseURL string) *pgxpool.Pool {
	t.Helper()
	pool, err := database.Open(ctx, databaseURL, time.Second)
	if err != nil {
		t.Fatal("open disposable database failed")
	}
	t.Cleanup(pool.Close)
	return pool
}

// newDatabaseHandler builds the API with a readiness check that queries pool.
func newDatabaseHandler(pool *pgxpool.Pool) http.Handler {
	queries := dbsql.New(pool)
	check := func(ctx context.Context) error {
		_, err := queries.CheckConnection(ctx)
		return err
	}
	return NewHandler(check, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func assertStatus(t *testing.T, handler http.Handler, path string, want int) {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != want {
		t.Errorf("%s status=%d, want %d", path, response.Code, want)
	}
}

func connectAdmin(t *testing.T, ctx context.Context) *pgx.Conn {
	t.Helper()
	admin, err := pgx.Connect(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal("connect to disposable admin database failed")
	}
	t.Cleanup(func() { admin.Close(context.Background()) })
	return admin
}

func allowConnections(t *testing.T, ctx context.Context, admin *pgx.Conn, name string, allowed bool) {
	t.Helper()
	statement := fmt.Sprintf("ALTER DATABASE %s ALLOW_CONNECTIONS %t", pgx.Identifier{name}.Sanitize(), allowed)
	if _, err := admin.Exec(ctx, statement); err != nil {
		t.Fatalf("set ALLOW_CONNECTIONS=%t failed", allowed)
	}
}

// disconnectDatabase blocks new connections and terminates the existing ones,
// leaving the database in place for testdb cleanup.
func disconnectDatabase(t *testing.T, ctx context.Context, admin *pgx.Conn, name string) {
	t.Helper()
	allowConnections(t, ctx, admin, name, false)
	// PostgreSQL waits up to five seconds for each termination, rather than only
	// acknowledging the signal and racing the subsequent readiness assertion.
	_, err := admin.Exec(ctx, "SELECT pg_terminate_backend(pid, 5000) FROM pg_stat_activity WHERE datname = $1", name)
	if err != nil {
		t.Fatal("disconnect disposable database failed")
	}
}

func waitForReadiness(t *testing.T, ctx context.Context, handler http.Handler) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, readyPath, nil).WithContext(ctx))
		if response.Code == http.StatusOK {
			return
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatal("same pool and handler did not recover readiness")
		}
	}
}

func waitForSleepingQuery(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var running bool
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE datname = current_database() AND query = 'SELECT pg_sleep(60)' AND state = 'active'
			AND wait_event = 'PgSleep')`).Scan(&running)
		if err != nil {
			t.Fatalf("observe running readiness SQL: %v", err)
		}
		if running {
			return
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatal("readiness SQL did not start")
		}
	}
}
