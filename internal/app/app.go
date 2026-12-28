package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"time"

	"yomi/internal/account"
	"yomi/internal/config"
	"yomi/internal/database"
	"yomi/internal/database/dbsql"
	"yomi/internal/httpapi"
)

// Run owns the pool and HTTP listener until cancellation or a serving error.
// Callers must not log returned internal errors verbatim.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	pool, err := database.Open(ctx, cfg.DatabaseURL, cfg.DatabaseTimeout)
	if err != nil {
		logger.LogAttrs(ctx, slog.LevelError,
			"database startup failed; check DATABASE_URL, PostgreSQL environment settings (PG*), credentials, TLS, and PostgreSQL availability",
			database.ErrorAttributes(err)...,
		)
		return err
	}
	defer pool.Close()

	queries := dbsql.New(pool)
	check := func(ctx context.Context) error {
		_, err := queries.CheckConnection(ctx)
		return err
	}

	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		logger.Error("HTTP listener failed; check HTTP_ADDR and whether the port is in use")
		return fmt.Errorf("listen for HTTP: %w", err)
	}

	server := &http.Server{
		Handler: httpapi.NewAccountHandler(check, httpapi.AccountOptions{
			Service:      account.New(pool, time.Now),
			Queries:      queries,
			PublicOrigin: cfg.PublicOrigin,
			SetupToken:   cfg.SetupToken,
			Timeout:      cfg.DatabaseTimeout,
		}, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      65 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		// net/http's default logger can print request-controlled values and panic
		// contents. Current handlers log safe diagnostics at their own boundaries.
		ErrorLog: log.New(serverLogWriter{logger: logger}, "", 0),
	}

	logger.Info("backend listening", "address", listener.Addr().String())

	return serve(ctx, server, listener, cfg.ShutdownTimeout, logger)
}

type serverLogWriter struct {
	logger *slog.Logger
}

func (w serverLogWriter) Write(data []byte) (int, error) {
	w.logger.Error("HTTP server diagnostic (details withheld)")

	return len(data), nil
}

// serve transfers listener ownership to server and joins its serving goroutine.
// Requests use a separate context so shutdown can drain before canceling them.
func serve(ctx context.Context, server *http.Server, listener net.Listener, timeout time.Duration, logger *slog.Logger) error {
	requests, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()

	server.BaseContext = func(net.Listener) context.Context { return requests }
	result := make(chan error, 1)
	go func() {
		result <- server.Serve(listener)
	}()

	select {
	case err := <-result:
		cancelRequests()
		closeErr := server.Close()
		return errors.Join(fmt.Errorf("serve HTTP: %w", err), closeErr)
	case <-ctx.Done():
	}

	logger.Info("backend shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	shutdownErr := server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		logger.Warn("graceful HTTP shutdown failed; canceling active requests")
		cancelRequests()
		shutdownErr = errors.Join(shutdownErr, server.Close())
	}

	serveErr := <-result
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}

	return errors.Join(shutdownErr, serveErr)
}
