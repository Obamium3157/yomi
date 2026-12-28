package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	goosedb "github.com/pressly/goose/v3/database"
	"github.com/pressly/goose/v3/lock"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrate applies embedded migrations using a dedicated connection pool.
// Migration sessions are serialized by PostgreSQL's session advisory lock.
// Driver errors are internal diagnostics, not safe operator output.
func Migrate(ctx context.Context, databaseURL string, direction string) error {
	cfg, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("parse migration connection settings: %w", err)
	}

	db := stdlib.OpenDB(*cfg)
	defer db.Close()

	return migrate(ctx, db, direction)
}

func migrate(ctx context.Context, db *sql.DB, direction string) error {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("open embedded migrations: %w", err)
	}

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("initialize migration lock: %w", err)
	}

	// Creating the yomi schema changes current_schema() for the Compose login
	// under PostgreSQL's default "$user",public search path. History must not move.
	store, err := goosedb.NewStore(goosedb.DialectPostgres, "public.goose_db_version")
	if err != nil {
		return fmt.Errorf("initialize migration history store: %w", err)
	}

	provider, err := goose.NewProvider(
		"", // The store supplies the dialect; Goose requires it to be omitted here.
		db,
		files,
		goose.WithStore(store),
		goose.WithDisableGlobalRegistry(true),
		goose.WithSessionLocker(locker),
	)

	if err != nil {
		return fmt.Errorf("initialize migrations: %w", err)
	}

	switch direction {
	case "up":
		_, err = provider.Up(ctx)
	case "down":
		_, err = provider.Down(ctx)
	default:
		return errors.New("unsupported migration direction")
	}

	if err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	return nil
}
