package app

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"yomi/internal/config"
	"yomi/internal/database"
	"yomi/internal/testdb"
)

func TestRunClosesPoolOnListenerFailure(t *testing.T) {
	databaseURL := testdb.New(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err = Run(ctx, config.Config{
		HTTPAddr:        listener.Addr().String(),
		DatabaseURL:     databaseURL,
		DatabaseTimeout: time.Second,
		ShutdownTimeout: time.Second,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err == nil {
		t.Fatal("expected occupied listener to fail startup")
	}

	pool, err := database.Open(ctx, databaseURL, time.Second)
	if err != nil {
		t.Fatal("connect after startup failure failed")
	}
	defer pool.Close()

	var connections int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
		WHERE datname = current_database() AND pid <> pg_backend_pid()`).Scan(&connections)

	if err != nil || connections != 0 {
		t.Fatalf("startup failure left connections open: count=%d, err=%v", connections, err)
	}
}
