package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type healthCase struct {
	name, method, path, code string
	status                   int
	unavailable              bool
	checks                   int
}

func TestHealthAndErrors(t *testing.T) {
	for _, test := range []healthCase{
		{name: "live independent of database", method: http.MethodGet, path: livePath,
			status: http.StatusOK, unavailable: true},
		{name: "ready", method: http.MethodGet, path: readyPath,
			status: http.StatusOK, checks: 1},
		{name: "unavailable", method: http.MethodGet, path: readyPath,
			status: http.StatusServiceUnavailable, unavailable: true, checks: 1, code: "not_ready"},
		{name: "unknown", method: http.MethodGet, path: "/api/future",
			status: http.StatusNotFound, code: "not_found"},
		{name: "wrong method", method: http.MethodPost, path: readyPath,
			status: http.StatusMethodNotAllowed, code: "method_not_allowed"},
	} {
		t.Run(test.name, func(t *testing.T) { runHealthCase(t, test) })
	}
}

func runHealthCase(t *testing.T, test healthCase) {
	t.Helper()

	checks := 0
	var logs bytes.Buffer
	handler := NewHandler(func(ctx context.Context) error {
		checks++
		if _, ok := ctx.Deadline(); !ok {
			t.Error("database check has no deadline")
		}
		if test.unavailable {
			return errors.New("postgres://secret-marker")
		}
		return nil
	}, time.Second, slog.New(slog.NewJSONHandler(&logs, nil)))

	response := performRequest(t.Context(), handler, test.method, test.path)

	if response.Code != test.status || checks != test.checks {
		t.Fatalf("status=%d checks=%d, want %d/%d", response.Code, checks, test.status, test.checks)
	}
	assertCommonHeaders(t, response)
	if test.status == http.StatusMethodNotAllowed {
		assertAllowHeader(t, response)
	}
	if test.code != "" {
		assertErrorBody(t, response, test.code)
	} else if response.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected success: %s", response.Body.String())
	}
	if strings.Contains(response.Body.String()+logs.String(), "secret-marker") {
		t.Fatal("database cause leaked")
	}
}

func TestReadinessPropagatesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	checked := false
	handler := NewHandler(func(ctx context.Context) error {
		checked = true
		return ctx.Err()
	}, time.Second, quietLogger())

	response := performRequest(ctx, handler, http.MethodGet, readyPath)

	if !checked || response.Code != http.StatusServiceUnavailable {
		t.Fatal("canceled check did not fail readiness")
	}
}

func TestReadinessTimeout(t *testing.T) {
	handler := NewHandler(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}, time.Nanosecond, quietLogger())

	response := performRequest(t.Context(), handler, http.MethodGet, readyPath)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatal("expired check did not fail readiness")
	}
}

func TestReadinessLogsSafeFailureClassification(t *testing.T) {
	for _, test := range []struct {
		name     string
		err      error
		kind     string
		sqlstate string
	}{
		{
			name: "canceled request",
			err:  context.Canceled,
			kind: "canceled",
		},
		{
			name: "expired query",
			err:  context.DeadlineExceeded,
			kind: "timeout",
		},
		{
			name: "server error",
			err: &pgconn.PgError{
				Code:    "42501",
				Message: "secret-marker",
				Detail:  "secret-marker",
			},
			kind:     "postgres",
			sqlstate: "42501",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var logs bytes.Buffer
			handler := NewHandler(func(context.Context) error {
				return test.err
			}, time.Second, slog.New(slog.NewJSONHandler(&logs, nil)))

			response := performRequest(t.Context(), handler, http.MethodGet, readyPath)

			if response.Code != http.StatusServiceUnavailable {
				t.Fatalf("readiness status=%d", response.Code)
			}
			assertErrorBody(t, response, "not_ready")
			var entry struct {
				Kind     string `json:"error_kind"`
				SQLState string `json:"sqlstate"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}
			if entry.Kind != test.kind || entry.SQLState != test.sqlstate {
				t.Fatalf("missing failure classification: %s", logs.String())
			}
			if strings.Contains(logs.String()+response.Body.String(), "secret-marker") {
				t.Fatal("readiness exposed raw error details")
			}
			if response.Body.String() != "{\"error\":{\"code\":\"not_ready\",\"message\":\"Database unavailable; retry shortly.\"}}\n" {
				t.Fatalf("internal diagnostics changed the API response: %s", response.Body.String())
			}
		})
	}
}

func TestReadinessCancelsRunningCheck(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan context.Context, 1)
	finished := make(chan struct{})
	handler := NewHandler(func(ctx context.Context) error {
		started <- ctx
		<-ctx.Done()
		return ctx.Err()
	}, time.Second, quietLogger())

	var response *httptest.ResponseRecorder
	go func() {
		defer close(finished)
		response = performRequest(ctx, handler, http.MethodGet, readyPath)
	}()
	t.Cleanup(func() {
		cancel()
		waitForHTTP(t, finished)
	})

	var checkContext context.Context
	select {
	case checkContext = <-started:
	case <-time.After(time.Second):
		t.Fatal("database check did not start")
	}
	if checkContext.Err() != nil {
		t.Fatal("database check started with a canceled context")
	}
	cancel()
	waitForHTTP(t, finished)

	if !errors.Is(checkContext.Err(), context.Canceled) || response.Code != http.StatusServiceUnavailable {
		t.Fatalf("running check did not receive request cancellation: err=%v status=%d", checkContext.Err(), response.Code)
	}
}

func TestReadinessDeadline(t *testing.T) {
	const timeout = time.Second
	parentDeadline := time.Now().Add(time.Minute)
	for _, test := range []struct {
		name           string
		timeout        time.Duration
		parentDeadline bool
	}{
		{name: "configured timeout", timeout: timeout},
		{name: "earlier parent deadline", timeout: 2 * time.Minute, parentDeadline: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithDeadline(t.Context(), parentDeadline)
			defer cancel()
			var deadline time.Time
			var hasDeadline bool
			handler := NewHandler(func(ctx context.Context) error {
				deadline, hasDeadline = ctx.Deadline()
				return nil
			}, test.timeout, quietLogger())

			before := time.Now()
			performRequest(ctx, handler, http.MethodGet, readyPath)
			after := time.Now()

			if !hasDeadline {
				t.Fatal("database check has no deadline")
			}
			if test.parentDeadline {
				if !deadline.Equal(parentDeadline) {
					t.Fatalf("parent deadline changed: got %s, want %s", deadline, parentDeadline)
				}
			} else if deadline.Before(before.Add(timeout)) || deadline.After(after.Add(timeout)) {
				t.Fatalf("database deadline does not use configured timeout: %s", deadline)
			}
		})
	}
}

func TestReadinessChecksEachRequest(t *testing.T) {
	results := []error{nil, errors.New("unavailable"), nil}
	checks := 0
	handler := NewHandler(func(context.Context) error {
		if checks >= len(results) {
			t.Error("unexpected extra database check")
			return errors.New("unexpected check")
		}
		err := results[checks]
		checks++
		return err
	}, time.Second, quietLogger())

	for index, status := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusOK} {
		response := performRequest(t.Context(), handler, http.MethodGet, readyPath)
		if response.Code != status || checks != index+1 {
			t.Fatalf("request %d: status=%d checks=%d, want %d/%d", index, response.Code, checks, status, index+1)
		}
	}
}

func TestHealthRejectsUnsupportedMethods(t *testing.T) {
	handler := NewHandler(func(context.Context) error {
		t.Error("unsupported method accessed database")
		return nil
	}, time.Second, quietLogger())
	methods := []string{
		http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
		http.MethodOptions, http.MethodTrace, http.MethodConnect,
	}

	for _, path := range []string{livePath, readyPath} {
		for _, method := range methods {
			t.Run(method+" "+path, func(t *testing.T) {
				response := performRequest(t.Context(), handler, method, path)
				if response.Code != http.StatusMethodNotAllowed {
					t.Fatalf("status=%d", response.Code)
				}
				assertAllowHeader(t, response)
				assertErrorBody(t, response, "method_not_allowed")
			})
		}
	}
}

func TestWriteJSONDoesNotRetryFailedWrite(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	writer := &failingResponseWriter{header: make(http.Header)}

	writeJSON(writer, http.StatusOK, healthResponse{Status: "ok"}, logger)

	if writer.headers != 1 || writer.writes != 1 || writer.status != http.StatusOK {
		t.Fatalf("response was retried: headers=%d writes=%d status=%d", writer.headers, writer.writes, writer.status)
	}
	if !strings.Contains(logs.String(), "write API response failed") || strings.Contains(logs.String(), "secret-marker") {
		t.Fatalf("missing or unsafe write diagnostic: %s", logs.String())
	}
}

func TestWriteJSONSerializationFailure(t *testing.T) {
	response := httptest.NewRecorder()
	writeJSON(response, http.StatusOK, make(chan string), quietLogger())

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("serialization failure status=%d", response.Code)
	}
	assertErrorBody(t, response, "internal_error")
}

func performRequest(ctx context.Context, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(method, path, nil).WithContext(ctx))
	return response
}

func assertCommonHeaders(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()
	if response.Header().Get("Content-Type") != "application/json" || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing JSON/no-store headers")
	}
}

func assertAllowHeader(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()
	if allow := response.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Fatalf("missing allowed methods: allow=%q", allow)
	}
}

func assertErrorBody(t *testing.T, response *httptest.ResponseRecorder, code string) {
	t.Helper()
	var body errorResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Error.Code != code || body.Error.Message == "" {
		t.Fatalf("unexpected API error: %s", response.Body.String())
	}
}

type failingResponseWriter struct {
	header  http.Header
	headers int
	writes  int
	status  int
}

func (w *failingResponseWriter) Header() http.Header {
	return w.header
}

func (w *failingResponseWriter) WriteHeader(status int) {
	w.headers++
	w.status = status
}

func (w *failingResponseWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, errors.New("secret-marker")
}

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func waitForHTTP(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("HTTP handler did not finish")
	}
}
