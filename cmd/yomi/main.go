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

func main() {
	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err.Error())
		return 1
	}
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	args := os.Args[1:]
	if len(args) == 2 && args[0] == "migrate" && (args[1] == "up" || args[1] == "down") {
		migrationCtx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		if err := database.Migrate(migrationCtx, cfg.DatabaseURL, args[1]); err != nil {
			logger.Error("migration failed; check database connectivity, privileges, and migration compatibility (driver details withheld)")
			return 1
		}
		logger.Info("migrations completed", "direction", args[1])
		return 0
	}
	if len(args) != 0 {
		logger.Error("usage: yomi [migrate up|down]")
		return 1
	}
	if err := app.Run(ctx, cfg, logger); err != nil {
		logger.Error("backend stopped with an error; review preceding diagnostics (driver details withheld)")
		return 1
	}
	logger.Info("backend stopped")
	return 0
}
