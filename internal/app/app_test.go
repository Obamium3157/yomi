package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

const waitTimeout = 5 * time.Second

func TestServerDiagnosticsAreRedacted(t *testing.T) {
	var output bytes.Buffer
	writer := serverLogWriter{logger: slog.New(slog.NewJSONHandler(&output, nil))}
	data := []byte("panic: secret-marker")

	n, err := writer.Write(data)

	if err != nil ||
		n != len(data) ||
		strings.Contains(output.String(), "secret-marker") ||
		!strings.Contains(output.String(), `"level":"ERROR"`) {
		t.Fatalf("unsafe or missing structured HTTP diagnostic: %s", output.String())
	}
}

func TestServeDrainsRequests(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	running := startServe(t, time.Second, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-release:
			w.WriteHeader(http.StatusNoContent)
		case <-r.Context().Done():
		}
	})
	requestDone := getAsync(running.addr)
	receive(t, started, "request did not start")

	shutdownStarted := make(chan struct{})
	running.server.RegisterOnShutdown(func() { close(shutdownStarted) })
	running.stop()
	receive(t, shutdownStarted, "shutdown did not start")
	close(release)

	if err := receive(t, requestDone, "request did not finish"); err != nil {
		t.Fatal(err)
	}
	if err := receive(t, running.result, "serve did not return"); err != nil {
		t.Fatalf("graceful shutdown: %v", err)
	}
	if conn, err := net.DialTimeout("tcp", running.addr, time.Second); err == nil {
		conn.Close()
		t.Fatal("listener remained open")
	}
}

func TestServeForcedShutdownCancelsRequest(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan struct{})
	running := startServe(t, time.Nanosecond, func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
		close(finished)
	})
	requestDone := getAsync(running.addr)
	receive(t, started, "request did not start")

	running.stop()

	err := receive(t, running.result, "serve did not return")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected shutdown deadline, got %v", err)
	}
	receive(t, finished, "request context was not canceled")
	// The request is expected to fail here, so only wait for it to end.
	receive(t, requestDone, "client did not finish")
}

func TestServeFailureClosesListener(t *testing.T) {
	listener := listenLocal(t)
	listener.Close()

	err := serve(
		context.Background(),
		&http.Server{Handler: http.NotFoundHandler()},
		listener,
		time.Second,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	if err == nil {
		t.Fatal("expected listener failure")
	}
}

type runningServer struct {
	server *http.Server
	addr   string
	stop   context.CancelFunc
	result <-chan error
}

// startServe runs serve in the background on a random local port.
func startServe(t *testing.T, shutdownTimeout time.Duration, handler http.HandlerFunc) runningServer {
	t.Helper()

	server := &http.Server{Handler: handler}
	listener := listenLocal(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	result := make(chan error, 1)
	go func() {
		result <- serve(ctx, server, listener, shutdownTimeout, slog.Default())
	}()

	return runningServer{server: server, addr: listener.Addr().String(), stop: cancel, result: result}
}

func listenLocal(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

// getAsync sends a GET request and reports an error unless it ends with 204.
func getAsync(addr string) <-chan error {
	done := make(chan error, 1)
	go func() {
		client := &http.Client{Timeout: 3 * time.Second}
		response, err := client.Get("http://" + addr)
		if err == nil {
			defer response.Body.Close()
			if response.StatusCode != http.StatusNoContent {
				err = errors.New("request did not finish normally")
			}
		}
		done <- err
	}()
	return done
}

// receive waits for a value or channel close and fails the test on timeout.
func receive[T any](t *testing.T, ch <-chan T, failure string) T {
	t.Helper()

	select {
	case value := <-ch:
		return value
	case <-time.After(waitTimeout):
		t.Fatal(failure)
		panic("unreachable")
	}
}
