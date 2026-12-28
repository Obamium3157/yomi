package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"yomi/internal/config"
	"yomi/internal/database"
	"yomi/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRunClosesPoolOnListenerFailure(t *testing.T) {
	databaseURL := testdb.New(t)
	listener := listenLocal(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var logs bytes.Buffer
	err := Run(ctx, config.Config{
		HTTPAddr:        listener.Addr().String(),
		DatabaseURL:     databaseURL,
		DatabaseTimeout: time.Second,
		ShutdownTimeout: time.Second,
	}, slog.New(slog.NewJSONHandler(&logs, nil)))

	if err == nil {
		t.Fatal("expected occupied listener to fail startup")
	}
	assertSafeStartupLogs(t, logs.String(), "HTTP listener failed")
	assertNoDatabaseSessions(t, databaseURL)
}

func TestRunRejectsUnavailableDatabaseBeforeListening(t *testing.T) {
	databaseURL := testdb.New(t)
	listener := listenLocal(t)
	addr := listener.Addr().String()
	listener.Close()
	var logs bytes.Buffer

	err := Run(t.Context(), config.Config{
		HTTPAddr:        addr,
		DatabaseURL:     unavailableDatabaseURL(t, databaseURL),
		DatabaseTimeout: time.Second,
		ShutdownTimeout: time.Second,
	}, slog.New(slog.NewJSONHandler(&logs, nil)))

	if err == nil {
		t.Fatal("unavailable database did not prevent startup")
	}
	assertListenerClosed(t, addr)
	assertSafeStartupLogs(t, logs.String(), "database startup failed")
	if strings.Contains(logs.String(), "backend listening") {
		t.Fatal("HTTP startup was reported despite unavailable database")
	}
}

func TestRunClosesPoolOnCancellation(t *testing.T) {
	databaseURL := testdb.New(t)
	running := startApplication(t, databaseURL)
	assertApplicationReady(t, running.addr)

	running.stop()
	if err := receive(t, running.result, "application did not stop"); err != nil {
		t.Fatalf("application shutdown failed: %v", err)
	}
	assertListenerClosed(t, running.addr)
	assertNoDatabaseSessions(t, databaseURL)
}

func TestServeShutdownWithRunningSQL(t *testing.T) {
	for _, forced := range []bool{false, true} {
		name := "graceful"
		timeout := time.Second
		if forced {
			name = "forced"
			timeout = time.Nanosecond
		}
		t.Run(name, func(t *testing.T) {
			databaseURL := testdb.New(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			pool, blocker := lockedDatabase(t, ctx, databaseURL)
			queryDone := make(chan error, 1)
			running := startServe(t, timeout, func(w http.ResponseWriter, r *http.Request) {
				_, err := pool.Exec(r.Context(), "SELECT pg_advisory_xact_lock(42)")
				queryDone <- err
				if err == nil {
					w.WriteHeader(http.StatusNoContent)
				}
			})
			requestDone := getAsync(running.addr)
			waitForBlockedSQL(t, ctx, pool)
			shutdownStarted := make(chan struct{})
			running.server.RegisterOnShutdown(func() { close(shutdownStarted) })

			running.stop()
			receive(t, shutdownStarted, "shutdown did not start")
			if !forced {
				select {
				case err := <-queryDone:
					t.Fatalf("SQL ended before lock release: %v", err)
				default:
				}
				if _, err := blocker.Exec(ctx, "SELECT pg_advisory_unlock(42)"); err != nil {
					t.Fatalf("release SQL fixture lock: %v", err)
				}
			}

			queryErr := receive(t, queryDone, "SQL did not release its connection")
			serveErr := receive(t, running.result, "HTTP server did not stop")
			clientErr := receive(t, requestDone, "HTTP client did not stop")
			if forced {
				if !errors.Is(queryErr, context.Canceled) || !errors.Is(serveErr, context.DeadlineExceeded) {
					t.Fatalf("forced shutdown: SQL=%v server=%v", queryErr, serveErr)
				}
			} else if queryErr != nil || serveErr != nil || clientErr != nil {
				t.Fatalf("graceful shutdown: SQL=%v server=%v client=%v", queryErr, serveErr, clientErr)
			}
			closeTestPool(t, pool)
			if pool.Stat().AcquiredConns() != 0 {
				t.Fatal("SQL connection remained acquired after pool closure")
			}
			if err := blocker.Close(ctx); err != nil {
				t.Fatalf("close SQL fixture: %v", err)
			}
			assertNoDatabaseSessions(t, databaseURL)
		})
	}
}

type runningApplication struct {
	addr   string
	stop   context.CancelFunc
	result <-chan error
}

func startApplication(t *testing.T, databaseURL string) runningApplication {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	listening := make(chan string, 1)
	logger := slog.New(startupLogHandler{
		Handler:   slog.NewJSONHandler(io.Discard, nil),
		listening: listening,
	})
	result := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result <- Run(ctx, config.Config{
			HTTPAddr:        "127.0.0.1:0",
			DatabaseURL:     databaseURL,
			DatabaseTimeout: time.Second,
			ShutdownTimeout: time.Second,
		}, logger)
	}()
	t.Cleanup(func() {
		cancel()
		receive(t, done, "application did not stop")
	})
	addr := receive(t, listening, "application did not start listening")
	return runningApplication{addr: addr, stop: cancel, result: result}
}

type startupLogHandler struct {
	slog.Handler
	listening chan<- string
}

func (h startupLogHandler) Handle(ctx context.Context, record slog.Record) error {
	if record.Message == "backend listening" {
		record.Attrs(func(attr slog.Attr) bool {
			if attr.Key == "address" {
				h.listening <- attr.Value.String()
			}
			return true
		})
	}
	return h.Handler.Handle(ctx, record)
}

func unavailableDatabaseURL(t *testing.T, databaseURL string) string {
	t.Helper()
	u, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal("parse disposable database URL failed")
	}
	u.Path += "-missing-secret-marker"
	u.RawPath = ""
	query := u.Query()
	query.Del("dbname")
	query.Del("database")
	u.RawQuery = query.Encode()
	return u.String()
}

func assertApplicationReady(t *testing.T, addr string) {
	t.Helper()
	client := &http.Client{Timeout: time.Second}
	defer client.CloseIdleConnections()
	response, err := client.Get("http://" + addr + "/health/ready")
	if err != nil {
		t.Fatalf("request application readiness: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("application readiness=%d", response.StatusCode)
	}
}

func assertSafeStartupLogs(t *testing.T, logs, message string) {
	t.Helper()
	if !strings.Contains(logs, message) || strings.Contains(logs, "secret-marker") || strings.Contains(logs, "postgres://") || strings.Contains(logs, "postgresql://") {
		t.Fatalf("missing or unsafe startup diagnostic: %s", logs)
	}
}

func assertNoDatabaseSessions(t *testing.T, databaseURL string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal("connect to verify session cleanup failed")
	}
	defer connection.Close(ctx)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var count int
		err := connection.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND backend_type = 'client backend' AND pid <> pg_backend_pid()`).Scan(&count)
		if err != nil {
			t.Fatalf("check session cleanup: %v", err)
		}
		if count == 0 {
			return
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatalf("application left %d database sessions open", count)
		}
	}
}

func lockedDatabase(t *testing.T, ctx context.Context, databaseURL string) (*pgxpool.Pool, *pgx.Conn) {
	t.Helper()
	pool, err := database.Open(ctx, databaseURL, time.Second)
	if err != nil {
		t.Fatal("open SQL shutdown fixture failed")
	}
	t.Cleanup(func() { closeTestPool(t, pool) })
	blocker, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal("connect SQL lock owner failed")
	}
	t.Cleanup(func() {
		closeContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := blocker.Close(closeContext); err != nil {
			t.Errorf("close SQL lock owner: %v", err)
		}
	})
	if _, err := blocker.Exec(ctx, "SELECT pg_advisory_lock(42)"); err != nil {
		t.Fatal("acquire SQL fixture lock failed")
	}
	return pool, blocker
}

func closeTestPool(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		pool.Close()
	}()
	receive(t, done, "database pool did not close after HTTP shutdown")
}

func waitForBlockedSQL(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var blocked bool
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE datname = current_database() AND query = 'SELECT pg_advisory_xact_lock(42)'
			AND wait_event_type = 'Lock')`).Scan(&blocked)
		if err != nil {
			t.Fatalf("observe blocked SQL: %v", err)
		}
		if blocked {
			return
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatal("SQL did not start waiting for its lock")
		}
	}
}
