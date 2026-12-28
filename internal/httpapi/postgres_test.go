package httpapi

import (
	"context"
	"errors"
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
	pool, err := database.Open(ctx, databaseURL, time.Second)
	if err != nil {
		t.Fatal("open disposable database failed")
	}
	t.Cleanup(pool.Close)
	queries := dbsql.New(pool)
	handler := NewHandler(func(ctx context.Context) error {
		_, err := queries.CheckConnection(ctx)
		return err
	}, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if response.Code != http.StatusOK {
		t.Fatal("healthy database did not pass readiness")
	}
	admin, err := pgx.Connect(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal("connect to disposable admin database failed")
	}
	defer admin.Close(ctx)
	// Prevent reconnection while leaving the fixture in place for testdb cleanup.
	name := pgx.Identifier{pool.Config().ConnConfig.Database}.Sanitize()
	if _, err := admin.Exec(ctx, "ALTER DATABASE "+name+" ALLOW_CONNECTIONS false"); err != nil {
		t.Fatal("disable disposable database failed")
	}
	// PostgreSQL waits up to five seconds for each termination, rather than only
	// acknowledging the signal and racing the subsequent readiness assertion.
	if _, err := admin.Exec(ctx, "SELECT pg_terminate_backend(pid, 5000) FROM pg_stat_activity WHERE datname = $1", pool.Config().ConnConfig.Database); err != nil {
		t.Fatal("disconnect disposable database failed")
	}
	for _, test := range []struct {
		path   string
		status int
	}{
		{path: "/health/ready", status: http.StatusServiceUnavailable},
		{path: "/health/live", status: http.StatusOK},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.status {
			t.Errorf("%s status=%d, want %d", test.path, response.Code, test.status)
		}
	}

	if _, err := admin.Exec(ctx, "ALTER DATABASE "+name+" ALLOW_CONNECTIONS true"); err != nil {
		t.Fatal("restore disposable database connections failed")
	}
	waitForReadiness(t, ctx, handler)
}

func TestReadinessCancelsRunningSQL(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, databaseURL, time.Second)
	if err != nil {
		t.Fatal("open disposable database failed")
	}
	t.Cleanup(pool.Close)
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
