package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"yomi/internal/app"
	"yomi/internal/config"
	"yomi/internal/database"
)

const migrationTimeout = time.Minute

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
	default:
		logger.Error("usage: yomi [migrate up|down]")
		return 1
	}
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
