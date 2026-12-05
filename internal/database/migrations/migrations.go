// Package migrations holds the numbered schema migrations of PiPiMink and builds the goose
// provider that applies them.
//
// Migration 1 is the baseline (a Go migration, supplied by the database package because it
// needs that package's schema code). Migrations from 2 on are SQL files in ./sql, named
// <version>_<name>.sql, and must stay additive and backward compatible.
package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// all: keeps the .gitkeep that holds the directory while it has no SQL file yet.
//
//go:embed all:sql
var sqlFiles embed.FS

// TableName is the bookkeeping table that records applied migrations.
const TableName = "goose_db_version"

// Baseline is the body of migration 1; it runs inside the migration's transaction.
type Baseline func(ctx context.Context, tx *sql.Tx) error

// NewProvider returns a goose provider for db. Runs are serialised by a PostgreSQL advisory lock.
func NewProvider(db *sql.DB, baseline Baseline) (*goose.Provider, error) {
	sub, err := fs.Sub(sqlFiles, "sql")
	if err != nil {
		return nil, fmt.Errorf("embedded migrations: %w", err)
	}
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, fmt.Errorf("migration lock: %w", err)
	}
	return goose.NewProvider(goose.DialectPostgres, db, sub,
		goose.WithTableName(TableName),
		goose.WithSessionLocker(locker),
		goose.WithDisableGlobalRegistry(true),
		goose.WithGoMigrations(goose.NewGoMigration(1, &goose.GoFunc{RunTx: baseline}, nil)),
	)
}
