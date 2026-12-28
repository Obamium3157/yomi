package testdb

import (
	"context"
	"net/url"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestDatabaseURLIsolatesDatabaseWithoutChangingInput(t *testing.T) {
	admin, err := url.Parse("postgres://user:secret-marker@localhost:5432/admin%20db?dbname=other&database=another&sslmode=require&application_name=fixture&options=-c+statement_timeout%3D1000")
	if err != nil {
		t.Fatal("parse fixture URL failed")
	}
	original := *admin

	result := databaseURL(admin, "yomi_test_example")

	if !reflect.DeepEqual(*admin, original) {
		t.Fatal("databaseURL mutated the admin URL")
	}
	connection, err := pgx.ParseConfig(result)
	if err != nil {
		t.Fatal("generated database URL is invalid")
	}
	if connection.Database != "yomi_test_example" {
		t.Fatal("connection settings do not target the isolated database")
	}
	parsed, err := url.Parse(result)
	if err != nil {
		t.Fatal("parse generated database URL failed")
	}
	query := parsed.Query()
	if query.Has("dbname") || query.Has("database") || parsed.RawPath != "" {
		t.Fatal("database overrides were not removed")
	}
	wantQuery := original.Query()
	wantQuery.Del("dbname")
	wantQuery.Del("database")
	if !reflect.DeepEqual(query, wantQuery) || parsed.Host != original.Host || parsed.User.String() != original.User.String() {
		t.Fatal("unrelated connection settings were changed")
	}
}

func TestNewCreatesAndCleansUpIsolatedDatabases(t *testing.T) {
	admin := connectAdmin(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	var names []string
	var connections []*pgx.Conn
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
		defer cancel()
		for _, connection := range connections {
			if err := connection.Close(ctx); err != nil {
				t.Error("close fixture verification connection failed")
			}
		}
	})

	t.Run("fixtures", func(t *testing.T) {
		for range 2 {
			isolatedURL := New(t)
			connection := connectFixture(t, ctx, isolatedURL, admin.Config().Database)
			connections = append(connections, connection)
			names = append(names, connection.Config().Database)
		}
		if names[0] == names[1] {
			t.Fatal("fixtures shared a database")
		}
	})

	// Connections remain open until parent cleanup, so database cleanup must
	// force-disconnect them rather than depend on cooperating test clients.
	for _, name := range names {
		var exists bool
		if err := admin.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
			t.Fatal("check fixture cleanup failed")
		}
		if exists {
			t.Errorf("fixture database %s survived cleanup", name)
		}
	}
}

func connectFixture(t *testing.T, ctx context.Context, databaseURL, adminDatabase string) *pgx.Conn {
	t.Helper()
	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal("connect to isolated database failed")
	}
	var name string
	if err := connection.QueryRow(ctx, "SELECT current_database()").Scan(&name); err != nil {
		connection.Close(ctx)
		t.Fatal("read isolated database identity failed")
	}
	if name != connection.Config().Database || name == adminDatabase {
		connection.Close(ctx)
		t.Fatal("fixture connected to the wrong database")
	}
	return connection
}

func connectAdmin(t *testing.T) *pgx.Conn {
	t.Helper()
	raw := os.Getenv(adminURLVariable)
	if raw == "" {
		t.Skip("set TEST_DATABASE_URL to run disposable PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(t.Context(), operationTimeout)
	defer cancel()
	connection, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal("connect to disposable admin database failed")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
		defer cancel()
		if err := connection.Close(ctx); err != nil {
			t.Error("close disposable admin connection failed")
		}
	})
	return connection
}
