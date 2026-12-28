package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"yomi/internal/testdb"

	"github.com/jackc/pgx/v5"
)

const cliProcessVariable = "YOMI_CLI_TEST_PROCESS"

func TestCLIFailures(t *testing.T) {
	for _, test := range []struct {
		name    string
		args    []string
		env     map[string]string
		message string
	}{
		{
			name:    "invalid configuration",
			env:     map[string]string{"HTTP_ADDR": "secret-marker"},
			message: "invalid configuration",
		},
		{
			name:    "unknown command",
			args:    []string{"secret-marker"},
			message: "usage: yomi [migrate up|down]",
		},
		{
			name:    "missing migration direction",
			args:    []string{"migrate"},
			message: "usage: yomi [migrate up|down]",
		},
		{
			name:    "invalid migration direction",
			args:    []string{"migrate", "secret-marker"},
			message: "usage: yomi [migrate up|down]",
		},
		{
			name:    "extra arguments",
			args:    []string{"migrate", "up", "secret-marker"},
			message: "usage: yomi [migrate up|down]",
		},
		{
			name:    "server startup failure",
			message: "backend stopped with an error",
		},
		{
			name:    "migration failure",
			args:    []string{"migrate", "up"},
			message: "migration failed",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			code, output := executeCLI(t, test.args, test.env)
			if code != 1 || !strings.Contains(output, test.message) {
				t.Fatalf("exit=%d, want 1 and %q; output=%s", code, test.message, output)
			}
			assertSafeCLILogs(t, output)
		})
	}
}

func TestCLIMigrations(t *testing.T) {
	databaseURL := testdb.New(t)
	connection := migrationObserver(t, databaseURL)
	for i, direction := range []string{"up", "up", "down", "down", "up"} {
		code, output := executeCLI(t, []string{"migrate", direction}, map[string]string{"DATABASE_URL": databaseURL})
		if code != 0 || !strings.Contains(output, "migrations completed") {
			t.Fatalf("migrate %s: exit=%d output=%s", direction, code, output)
		}
		assertSafeCLILogs(t, output)
		assertMigrationNamespace(t, connection, i != 3)
	}
}

// TestCLIProcess runs the real entry point in a child test executable so os.Exit,
// signal registration, arguments and stdout remain isolated from the test runner.
func TestCLIProcess(t *testing.T) {
	if os.Getenv(cliProcessVariable) != "1" {
		return
	}
	separator := slices.Index(os.Args, "--")
	if separator < 0 {
		os.Exit(2)
	}
	os.Args = append([]string{os.Args[0]}, os.Args[separator+1:]...)
	main()
}

func executeCLI(t *testing.T, args []string, overrides map[string]string) (int, string) {
	t.Helper()
	return executeCLIWithInput(t, args, overrides, "")
}

func executeCLIWithInput(t *testing.T, args []string, overrides map[string]string, input string) (int, string) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	commandArgs := append([]string{"-test.run=^TestCLIProcess$", "--"}, args...)
	command := exec.CommandContext(ctx, executable, commandArgs...)
	command.Env = cliEnvironment(overrides)
	command.Stdin = strings.NewReader(input)
	output, err := command.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatal("CLI process did not finish before its deadline")
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return exitError.ExitCode(), string(output)
	}
	if err != nil {
		t.Fatalf("execute CLI: %v", err)
	}
	return 0, string(output)
}

func cliEnvironment(overrides map[string]string) []string {
	settings := map[string]string{
		cliProcessVariable: "1",
		"DATABASE_URL":     "postgres://user:secret-marker@localhost/yomi?sslmode=secret-marker",
		"HTTP_ADDR":        "127.0.0.1:8080",
		"DATABASE_TIMEOUT": "1s",
		"SHUTDOWN_TIMEOUT": "1s",
		"LOG_LEVEL":        "info",
		"PUBLIC_ORIGIN":    "http://localhost:8080",
		"SETUP_TOKEN":      "",
	}
	for key, value := range overrides {
		settings[key] = value
	}
	var env []string
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if _, replaced := settings[key]; !replaced {
			env = append(env, entry)
		}
	}
	for key, value := range settings {
		env = append(env, key+"="+value)
	}
	return env
}

func assertSafeCLILogs(t *testing.T, output string) {
	t.Helper()
	if strings.Contains(output, "secret-marker") {
		t.Fatal("CLI logs leaked untrusted configuration or arguments")
	}
	decoder := json.NewDecoder(bytes.NewBufferString(output))
	count := 0
	for {
		var entry struct {
			Level   string `json:"level"`
			Message string `json:"msg"`
		}
		err := decoder.Decode(&entry)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil || entry.Level == "" || entry.Message == "" {
			t.Fatalf("CLI emitted invalid structured logs: %s", output)
		}
		count++
	}
	if count == 0 {
		t.Fatal("CLI emitted no logs")
	}
}

func migrationObserver(t *testing.T, databaseURL string) *pgx.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal("connect CLI migration observer failed")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := connection.Close(ctx); err != nil {
			t.Error("close CLI migration observer failed")
		}
	})
	return connection
}

func assertMigrationNamespace(t *testing.T, connection *pgx.Conn, want bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var exists bool
	err := connection.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = 'yomi')").Scan(&exists)
	if err != nil || exists != want {
		t.Fatalf("CLI migration namespace exists=%t, want %t, err=%v", exists, want, err)
	}
}
