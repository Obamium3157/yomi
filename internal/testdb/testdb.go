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

const (
	adminURLVariable = "TEST_DATABASE_URL"
	operationTimeout = 15 * time.Second
)

// New creates a uniquely named disposable database. TEST_DATABASE_URL must point
// to a disposable PostgreSQL server with CREATEDB privileges, never personal data.
// No migrations or application writes are performed against that admin database.
func New(t *testing.T) string {
	t.Helper()

	adminURL := os.Getenv(adminURLVariable)
	if adminURL == "" {
		t.Skip("set TEST_DATABASE_URL to run disposable PostgreSQL integration tests")
	}
	// Parse first, so that an invalid URL never leaves a database to clean up.
	u := parseAdminURL(t, adminURL)

	name := "yomi_test_" + hex.EncodeToString(randomBytes(t))
	createDatabase(t, adminURL, name)

	return databaseURL(u, name)
}

func parseAdminURL(t *testing.T, raw string) *url.URL {
	t.Helper()

	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" {
		t.Fatal("TEST_DATABASE_URL must be a PostgreSQL URL")
	}
	return u
}

// createDatabase creates the database and schedules its removal after the test.
func createDatabase(t *testing.T, adminURL, name string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal("connect to disposable PostgreSQL server failed (details withheld)")
	}

	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier); err != nil {
		_ = admin.Close(ctx)
		t.Fatal("create disposable database failed; check CREATEDB privileges")
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
		defer cancel()
		defer admin.Close(ctx)

		if _, err := admin.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
			t.Errorf("drop disposable database %s failed (details withheld)", name)
		}
	})
}

// databaseURL points the admin URL at the database called name.
func databaseURL(admin *url.URL, name string) string {
	u := *admin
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
