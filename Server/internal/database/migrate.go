package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrate applies every .sql file in dir that has not been applied yet.
//
// The files use the "goose" format that this project already has:
//
//	-- +goose Up      <- the part we run
//	...
//	-- +goose Down    <- ignored here
//
// Applied file names are remembered in the schema_migrations table,
// so running Migrate twice is safe.
func Migrate(ctx context.Context, db *pgxpool.Pool, dir string) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(files) // 00001_..., 00002_... run in order

	if len(files) == 0 {
		return fmt.Errorf("no migration files found in %q", dir)
	}

	for _, file := range files {
		version := filepath.Base(file)

		var already bool
		err := db.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`,
			version).Scan(&already)
		if err != nil {
			return err
		}
		if already {
			fmt.Println("skip   ", version)
			continue
		}

		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}

		upSQL := extractUp(string(content))

		// One transaction per file: either everything is applied or nothing.
		tx, err := db.Begin(ctx)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, upSQL); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("migration %s failed: %w", version, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}

		fmt.Println("applied", version)
	}

	return nil
}

// extractUp returns only the SQL between "+goose Up" and "+goose Down".
func extractUp(content string) string {
	content = strings.ReplaceAll(content, "\r\n", "\n")

	if i := strings.Index(content, "-- +goose Down"); i >= 0 {
		content = content[:i]
	}
	content = strings.Replace(content, "-- +goose Up", "", 1)

	return content
}
