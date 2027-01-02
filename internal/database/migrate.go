package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/Izzetee/pipimink/internal/database/migrations"
)

// ErrSchemaBehind means the database lacks a migration this binary embeds.
var ErrSchemaBehind = errors.New("database schema is behind this binary; run `pipimink migrate`")

// baseline is migration 1.
func (db *DB) baseline() migrations.Baseline {
	return func(_ context.Context, tx *sql.Tx) error { return initSchema(tx) }
}

// hasSchema reports whether a PiPiMink schema exists. Every release creates the models table first.
func (db *DB) hasSchema(ctx context.Context) (bool, error) {
	var exists bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('models') IS NOT NULL`).Scan(&exists); err != nil {
		return false, fmt.Errorf("failed to look up the models table: %w", err)
	}
	return exists, nil
}

// markFresh marks a new installation, unless another process has already inserted tasks. It locks
// the settings row first: one UPDATE with a NOT EXISTS subquery would still see its old snapshot
// after waiting for that lock, and could bring the mark back.
func (db *DB) markFresh(ctx context.Context) error {
	tx, err := db.lockBenchmarkSettings(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE benchmark_settings SET fresh = TRUE
		WHERE id = 1 AND NOT EXISTS (SELECT 1 FROM benchmark_task_configs)`); err != nil {
		return fmt.Errorf("failed to mark the new installation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to mark the new installation: %w", err)
	}
	return nil
}

func (db *DB) provider() (latest int64, run func(context.Context) error, err error) {
	p, err := migrations.NewProvider(db.DB, db.baseline())
	if err != nil {
		return 0, nil, err
	}
	src := p.ListSources()
	latest = src[len(src)-1].Version
	return latest, func(ctx context.Context) error { _, err := p.Up(ctx); return err }, nil
}

// SchemaVersion returns the highest applied migration (0 when none, or no version table yet).
// It only reads, so it never changes the schema.
func (db *DB) SchemaVersion(ctx context.Context) (int64, error) {
	var exists bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass($1) IS NOT NULL`, migrations.TableName).Scan(&exists); err != nil {
		return 0, fmt.Errorf("failed to look up %s: %w", migrations.TableName, err)
	}
	if !exists {
		return 0, nil
	}
	var v int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version_id), 0) FROM `+migrations.TableName+` WHERE is_applied`).Scan(&v); err != nil {
		return 0, fmt.Errorf("failed to read schema version: %w", err)
	}
	return v, nil
}

// Migrate applies all pending migrations under an advisory lock and returns the schema version
// before and after. A failed migration is rolled back and not recorded. On a database that had no
// PiPiMink table it then marks the new installation; if it is interrupted before that, the mark stays off.
func (db *DB) Migrate(ctx context.Context) (from, to int64, err error) {
	_, up, err := db.provider()
	if err != nil {
		return 0, 0, err
	}
	if from, err = db.SchemaVersion(ctx); err != nil {
		return 0, 0, err
	}
	existed, err := db.hasSchema(ctx)
	if err != nil {
		return 0, 0, err
	}
	if err = up(ctx); err != nil {
		return from, from, fmt.Errorf("migration failed: %w", err)
	}
	if to, err = db.SchemaVersion(ctx); err != nil {
		return from, from, err
	}
	if !existed {
		if err = db.markFresh(ctx); err != nil {
			return from, to, err
		}
	}
	return from, to, nil
}

// CheckSchema never changes the schema: it returns ErrSchemaBehind (wrapped) when the database
// lacks a migration of this binary and only logs a warning when the database is ahead, because
// migrations stay backward compatible.
func (db *DB) CheckSchema(ctx context.Context) error {
	latest, _, err := db.provider()
	if err != nil {
		return err
	}
	cur, err := db.SchemaVersion(ctx)
	if err != nil {
		return err
	}
	switch {
	case cur < latest:
		return fmt.Errorf("%w (database at version %d, binary at %d)", ErrSchemaBehind, cur, latest)
	case cur > latest:
		log.Printf("Warning: database schema version %d is newer than this binary (%d); continuing", cur, latest)
	}
	return nil
}
