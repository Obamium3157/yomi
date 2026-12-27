// Package testdb provisions isolated databases on an explicitly supplied test server.
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// New creates a uniquely named disposable database. TEST_DATABASE_URL must point
// to a disposable PostgreSQL server with CREATEDB privileges, never personal data.
// No migrations or application writes are performed against that admin database.
func New(t *testing.T) string {
	t.Helper()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("set TEST_DATABASE_URL to run disposable PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal("connect to disposable PostgreSQL server failed (details withheld)")
	}
	name := "yomi_test_" + hex.EncodeToString(randomBytes(t))
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier); err != nil {
		_ = admin.Close(ctx)
		t.Fatal("create disposable database failed; check CREATEDB privileges")
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		defer admin.Close(cleanupCtx)
		if _, err := admin.Exec(cleanupCtx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
			t.Errorf("drop disposable database %s failed (details withheld)", name)
		}
	})
	u, err := url.Parse(adminURL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" {
		t.Fatal("TEST_DATABASE_URL must be a PostgreSQL URL")
	}
	u.Path = "/" + name
	u.RawPath = ""
	// libpq query parameters can override the URL's database path.
	query := u.Query()
	query.Del("dbname")
	query.Del("database")
	u.RawQuery = query.Encode()
	return u.String()
}

func randomBytes(t *testing.T) []byte {
	t.Helper()
	data := make([]byte, 12)
	if _, err := rand.Read(data); err != nil {
		t.Fatal("generate test database name failed")
	}
	return data
}
