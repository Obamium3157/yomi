package database

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestOpenTimesOutDuringHandshake(t *testing.T) {
	databaseURL, accepted := stalledPostgres(t)
	result := openAsync(t, t.Context(), databaseURL, 100*time.Millisecond)
	waitForConnection(t, accepted)

	if err := waitForOpen(t, result); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected connection deadline, got %v", err)
	}
}

func TestOpenCancelsDuringHandshake(t *testing.T) {
	databaseURL, accepted := stalledPostgres(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := openAsync(t, ctx, databaseURL, time.Minute)
	waitForConnection(t, accepted)

	cancel()
	if err := waitForOpen(t, result); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected connection cancellation, got %v", err)
	}
}

// stalledPostgres accepts TCP but never replies to the PostgreSQL startup packet.
func stalledPostgres(t *testing.T) (string, <-chan struct{}) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	accepted := make(chan struct{})
	done := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer close(done)
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		defer connection.Close()
		stop := context.AfterFunc(ctx, func() { connection.Close() })
		defer stop()
		close(accepted)
		_, _ = io.Copy(io.Discard, connection)
	}()
	t.Cleanup(func() {
		cancel()
		listener.Close()
		waitForConnection(t, done)
	})
	return "postgres://test@" + listener.Addr().String() + "/test?sslmode=disable", accepted
}

type openResult struct {
	err     error
	hasPool bool
}

func openAsync(t *testing.T, parent context.Context, databaseURL string, timeout time.Duration) <-chan openResult {
	t.Helper()
	ctx, cancel := context.WithCancel(parent)
	result := make(chan openResult, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		pool, err := Open(ctx, databaseURL, timeout)
		if pool != nil {
			pool.Close()
		}
		result <- openResult{err: err, hasPool: pool != nil}
	}()
	t.Cleanup(func() {
		cancel()
		waitForConnection(t, done)
	})
	return result
}

func waitForConnection(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("connection event did not occur")
	}
}

func waitForOpen(t *testing.T, result <-chan openResult) error {
	t.Helper()
	select {
	case outcome := <-result:
		if outcome.hasPool {
			t.Fatal("failed connection returned a pool")
		}
		return outcome.err
	case <-time.After(5 * time.Second):
		t.Fatal("Open did not return")
		return nil
	}
}
