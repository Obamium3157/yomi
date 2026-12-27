package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"yomi/internal/database"
	"yomi/internal/database/dbsql"
	"yomi/internal/testdb"

	"github.com/jackc/pgx/v5"
)

func TestHealthDuringDatabaseLoss(t *testing.T) {
	databaseURL := testdb.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, databaseURL, time.Second)
	if err != nil {
		t.Fatal("open disposable database failed")
	}
	t.Cleanup(pool.Close)
	queries := dbsql.New(pool)
	handler := NewHandler(func(ctx context.Context) error {
		_, err := queries.CheckConnection(ctx)
		return err
	}, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if response.Code != http.StatusOK {
		t.Fatal("healthy database did not pass readiness")
	}
	admin, err := pgx.Connect(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal("connect to disposable admin database failed")
	}
	defer admin.Close(ctx)
	// Prevent reconnection while leaving the fixture in place for testdb cleanup.
	name := pgx.Identifier{pool.Config().ConnConfig.Database}.Sanitize()
	if _, err := admin.Exec(ctx, "ALTER DATABASE "+name+" ALLOW_CONNECTIONS false"); err != nil {
		t.Fatal("disable disposable database failed")
	}
	// PostgreSQL waits up to five seconds for each termination, rather than only
	// acknowledging the signal and racing the subsequent readiness assertion.
	if _, err := admin.Exec(ctx, "SELECT pg_terminate_backend(pid, 5000) FROM pg_stat_activity WHERE datname = $1", pool.Config().ConnConfig.Database); err != nil {
		t.Fatal("disconnect disposable database failed")
	}
	for _, test := range []struct {
		path   string
		status int
	}{
		{path: "/health/ready", status: http.StatusServiceUnavailable},
		{path: "/health/live", status: http.StatusOK},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.status {
			t.Errorf("%s status=%d, want %d", test.path, response.Code, test.status)
		}
	}
}
