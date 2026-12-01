// Package db opens the database and applies each module's migrations.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	_ "modernc.org/sqlite" // registers the "sqlite" driver (pure Go, no cgo)
)

// Open opens the SQLite database at dsn and checks the connection. Use
// ":memory:" in tests.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// SQLite allows one writer; one connection also keeps ":memory:" a single
	// database instead of one per connection.
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	return db, nil
}

// Migrate applies the migrations in files (NNN_name.sql at its root) that
// have not run yet for module, in name order, each in its own transaction.
// Every module owns its migrations; the module name keeps their versions
// apart.
func Migrate(ctx context.Context, db *sql.DB, module string, files fs.FS) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		module  TEXT NOT NULL,
		version TEXT NOT NULL,
		PRIMARY KEY (module, version)
	)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return fmt.Errorf("list %s migrations: %w", module, err)
	}
	sort.Strings(names)

	for _, name := range names {
		version := strings.TrimSuffix(path.Base(name), ".sql")
		var n int
		if err := db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM schema_migrations WHERE module = ? AND version = ?`,
			module, version).Scan(&n); err != nil {
			return fmt.Errorf("check migration %s/%s: %w", module, version, err)
		}
		if n > 0 {
			continue
		}
		body, err := fs.ReadFile(files, name)
		if err != nil {
			return fmt.Errorf("read migration %s/%s: %w", module, version, err)
		}
		if err := apply(ctx, db, module, version, string(body)); err != nil {
			return err
		}
	}
	return nil
}

func apply(ctx context.Context, db *sql.DB, module, version, body string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s/%s: %w", module, version, err)
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit

	if _, err := tx.ExecContext(ctx, body); err != nil {
		return fmt.Errorf("run migration %s/%s: %w", module, version, err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (module, version) VALUES (?, ?)`, module, version); err != nil {
		return fmt.Errorf("record migration %s/%s: %w", module, version, err)
	}
	return tx.Commit()
}
