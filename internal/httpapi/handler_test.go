package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHealthAndErrors(t *testing.T) {
	for _, test := range []struct {
		name, method, path, code string
		status                   int
		unavailable              bool
		checks                   int
	}{
		{name: "live independent of database", method: "GET", path: "/health/live", status: 200, unavailable: true},
		{name: "ready", method: "GET", path: "/health/ready", status: 200, checks: 1},
		{name: "unavailable", method: "GET", path: "/health/ready", status: 503, unavailable: true, checks: 1, code: "not_ready"},
		{name: "unknown", method: "GET", path: "/api/future", status: 404, code: "not_found"},
		{name: "wrong method", method: "POST", path: "/health/ready", status: 405, code: "method_not_allowed"},
	} {
		t.Run(test.name, func(t *testing.T) {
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
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
			if response.Code != test.status || checks != test.checks {
				t.Fatalf("status=%d checks=%d, want %d/%d", response.Code, checks, test.status, test.checks)
			}
			if response.Header().Get("Content-Type") != "application/json" || response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("missing JSON/no-store headers")
			}
			if test.status == 405 && response.Header().Get("Allow") != "GET, HEAD" {
				t.Fatal("missing allowed methods")
			}
			if test.code != "" {
				var body errorResponse
				if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Error.Code != test.code || body.Error.Message == "" {
					t.Fatalf("unexpected API error: %s", response.Body.String())
				}
			} else if response.Body.String() != "{\"status\":\"ok\"}\n" {
				t.Fatalf("unexpected success: %s", response.Body.String())
			}
			if strings.Contains(response.Body.String()+logs.String(), "secret-marker") {
				t.Fatal("database cause leaked")
			}
		})
	}
}

func TestReadinessPropagatesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	checked := false
	handler := NewHandler(func(ctx context.Context) error {
		checked = true
		return ctx.Err()
	}, time.Second, slog.Default())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health/ready", nil).WithContext(ctx))
	if !checked || response.Code != http.StatusServiceUnavailable {
		t.Fatal("canceled check did not fail readiness")
	}
}

func TestReadinessTimeout(t *testing.T) {
	handler := NewHandler(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}, time.Nanosecond, slog.Default())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatal("expired check did not fail readiness")
	}
}
