package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Migrate(ctx context.Context, pool *sql.DB) error {
	goose.SetBaseFS(migrationsFS)
	goose.SetDialect("postgres")
	goose.SetTableName("goose_db_version")

	if err := goose.UpContext(ctx, pool, "migrations"); err != nil {
		return fmt.Errorf("db.Migrate: up: %w", err)
	}
	return nil
}
