package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"yomi/internal/config"
	"yomi/internal/database"
	"yomi/internal/testdb"
)

func TestCLIClassifiesInvalidDatabaseSettings(t *testing.T) {
	for _, command := range []struct {
		name string
		args []string
	}{
		{name: "server"},
		{name: "migration", args: []string{"migrate", "up"}},
	} {
		t.Run(command.name, func(t *testing.T) {
			code, output := executeCLI(t, command.args, map[string]string{
				"DATABASE_URL": "postgres://user:secret-marker@127.0.0.1/yomi?sslmode=secret-marker",
			})

			if code != 1 {
				t.Fatalf("invalid connection settings: exit=%d, want 1", code)
			}
			assertSafeCLILogs(t, output)
			assertDatabaseDiagnostic(t, output, "invalid_configuration", "")
		})
	}
}

func TestCommandsClassifyDatabaseCancellation(t *testing.T) {
	const databaseURL = "postgres://user:secret-marker@127.0.0.1:1/yomi?sslmode=disable"
	for _, command := range []struct {
		name string
		run  func(context.Context, *slog.Logger) int
	}{
		{
			name: "server",
			run: func(ctx context.Context, logger *slog.Logger) int {
				return runServer(ctx, config.Config{
					HTTPAddr:        "127.0.0.1:8080",
					DatabaseURL:     databaseURL,
					DatabaseTimeout: time.Second,
					ShutdownTimeout: time.Second,
				}, logger)
			},
		},
		{
			name: "migration",
			run: func(ctx context.Context, logger *slog.Logger) int {
				return runMigration(ctx, databaseURL, "up", logger)
			},
		},
	} {
		t.Run(command.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))

			if code := command.run(ctx, logger); code != 1 {
				t.Fatalf("canceled command: exit=%d, want 1", code)
			}
			assertSafeCLILogs(t, logs.String())
			assertDatabaseDiagnostic(t, logs.String(), "canceled", "")
		})
	}
}

func TestCLIClassifiesDatabaseHandshakeTimeout(t *testing.T) {
	// TCP can connect, but this listener never accepts or answers PostgreSQL's
	// startup packet. No real database or timing-based progress assumption is needed.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	databaseURL := "postgres://user:secret-marker@" + listener.Addr().String() + "/yomi?sslmode=disable&connect_timeout=1"

	for _, command := range []struct {
		name string
		args []string
	}{
		{name: "server"},
		{name: "migration", args: []string{"migrate", "up"}},
	} {
		t.Run(command.name, func(t *testing.T) {
			code, output := executeCLI(t, command.args, map[string]string{"DATABASE_URL": databaseURL})

			if code != 1 {
				t.Fatalf("unavailable database: exit=%d, want 1", code)
			}
			assertSafeCLILogs(t, output)
			assertDatabaseDiagnostic(t, output, "timeout", "")
		})
	}
}

func TestCLIMigrationLogsSQLStateWithoutSQLDetails(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if err := database.Migrate(ctx, databaseURL, "up"); err != nil {
		t.Fatal("prepare migration diagnostic fixture failed")
	}
	// Remove migration 2 first so the next down exercises the namespace guard.
	if err := database.Migrate(ctx, databaseURL, "down"); err != nil {
		t.Fatal("prepare namespace rollback diagnostic fixture failed")
	}
	connection := migrationObserver(t, databaseURL)
	if _, err := connection.Exec(ctx, `CREATE TABLE yomi."secret-marker" (id integer)`); err != nil {
		t.Fatal("create nonempty namespace fixture failed")
	}

	code, output := executeCLI(t, []string{"migrate", "down"}, map[string]string{"DATABASE_URL": databaseURL})

	if code != 1 {
		t.Fatalf("nonempty namespace rollback: exit=%d, want 1", code)
	}
	assertSafeCLILogs(t, output)
	assertDatabaseDiagnostic(t, output, "postgres", "2BP01")
	assertMigrationNamespace(t, connection, true)
}

func assertDatabaseDiagnostic(t *testing.T, output, kind, sqlstate string) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewBufferString(output))
	for {
		var entry struct {
			Kind     string `json:"error_kind"`
			SQLState string `json:"sqlstate"`
		}
		err := decoder.Decode(&entry)
		if errors.Is(err, io.EOF) {
			t.Fatalf("missing database diagnostic kind=%q sqlstate=%q: %s", kind, sqlstate, output)
		}
		if err != nil {
			t.Fatalf("decode database diagnostic: %v", err)
		}
		if entry.Kind == kind && entry.SQLState == sqlstate {
			return
		}
	}
}
