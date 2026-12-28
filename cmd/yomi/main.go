package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"yomi/internal/account"
	"yomi/internal/app"
	"yomi/internal/config"
	"yomi/internal/database"
)

const (
	migrationTimeout = time.Minute
	// Maximum bcrypt password plus CRLF, and one byte to detect overflow.
	recoveryInputLimit = 75
)

func main() {
	os.Exit(run())
}

// run loads the configuration, dispatches the command and returns the exit code.
func run() int {
	logger := newLogger(slog.LevelInfo)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err.Error())
		return 1
	}
	logger = newLogger(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	args := os.Args[1:]
	switch {
	case len(args) == 0:
		return runServer(ctx, cfg, logger)
	case isMigrateCommand(args):
		return runMigration(ctx, cfg.DatabaseURL, args[1], logger)
	case len(args) == 2 && args[0] == "recover-password" && args[1] == "--password-stdin":
		return runPasswordRecovery(ctx, cfg, os.Stdin, logger)
	default:
		logger.Error("usage: yomi [migrate up|down] | recover-password --password-stdin")
		return 1
	}
}

func runPasswordRecovery(ctx context.Context, cfg config.Config, input io.Reader, logger *slog.Logger) int {
	// Noninteractive, bounded stdin avoids secrets in process arguments, shell
	// history, or container environment. Operators must redirect a private input.
	data, err := io.ReadAll(io.LimitReader(input, recoveryInputLimit))
	if err != nil {
		logger.Error("cannot read recovery password from stdin")
		return 1
	}
	password, err := parseRecoveryPassword(data)
	if err != nil {
		logger.Error("supply a 12–72 byte password on stdin, optionally followed by a newline")
		return 1
	}

	ctx, cancel := context.WithTimeout(ctx, migrationTimeout)
	defer cancel()
	pool, err := database.Open(ctx, cfg.DatabaseURL, cfg.DatabaseTimeout)
	if err != nil {
		logger.LogAttrs(ctx, slog.LevelError, "password recovery database connection failed", database.ErrorAttributes(err)...)
		return 1
	}
	defer pool.Close()
	if err := account.New(pool, time.Now).RecoverPassword(ctx, password); err != nil {
		logger.LogAttrs(ctx, slog.LevelError, "password recovery failed; complete initial setup first and check database availability", database.ErrorAttributes(err)...)
		return 1
	}
	logger.Info("password recovered; all sessions revoked")
	return 0
}

func parseRecoveryPassword(data []byte) (string, error) {
	if len(data) >= recoveryInputLimit {
		return "", errors.New("recovery input exceeds password and newline limit")
	}
	password, newline := strings.CutSuffix(string(data), "\n")
	if newline {
		password = strings.TrimSuffix(password, "\r")
	}
	if err := account.ValidatePassword(password); err != nil {
		return "", err
	}
	return password, nil
}

func newLogger(level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}

func isMigrateCommand(args []string) bool {
	return len(args) == 2 && args[0] == "migrate" && (args[1] == "up" || args[1] == "down")
}

func runMigration(ctx context.Context, databaseURL, direction string, logger *slog.Logger) int {
	ctx, cancel := context.WithTimeout(ctx, migrationTimeout)
	defer cancel()

	if err := database.Migrate(ctx, databaseURL, direction); err != nil {
		logger.LogAttrs(ctx, slog.LevelError,
			"migration failed; check DATABASE_URL, PostgreSQL environment settings (PG*), connectivity, privileges, and migration compatibility (driver details withheld)",
			database.ErrorAttributes(err)...,
		)
		return 1
	}

	logger.Info("migrations completed", "direction", direction)
	return 0
}

func runServer(ctx context.Context, cfg config.Config, logger *slog.Logger) int {
	if err := app.Run(ctx, cfg, logger); err != nil {
		logger.Error("backend stopped with an error; review preceding diagnostics (driver details withheld)")
		return 1
	}

	logger.Info("backend stopped")
	return 0
}
