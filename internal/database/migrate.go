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

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		db,
		files,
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
