package database

import (
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/Izzetee/pipimink/internal/database/migrations"
	"github.com/stretchr/testify/require"
)

// expectMigrationStart mocks everything goose does before it runs migration 1 on a database
// without a version table: version lookup, advisory lock, version table creation, version listing.
func expectMigrationStart(mock sqlmock.Sqlmock) {
	versions := func() {
		mock.ExpectQuery(`SELECT version_id, is_applied from goose_db_version`).
			WillReturnRows(sqlmock.NewRows([]string{"version_id", "is_applied"}).AddRow(0, true))
	}
	mock.ExpectQuery(`to_regclass`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(false))
	// Is there a PiPiMink table yet?
	mock.ExpectQuery(`to_regclass`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(false))
	// HasPending: creates the version table (unlocked), lists versions.
	mock.ExpectQuery(`pg_tables`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(false))
	mock.ExpectBegin()
	mock.ExpectExec(`CREATE TABLE goose_db_version`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO goose_db_version`).WithArgs(0, true).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	versions()
	// Up: advisory lock, versions again, then migration 1 in its own transaction.
	mock.ExpectQuery(`pg_try_advisory_lock`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(true))
	versions()
	mock.ExpectBegin()
}

// The embedded migrations end at version 2 and are numbered without a gap: goose refuses a lower
// number that appears later.
func TestMigrations_LatestVersionAndNoGap(t *testing.T) {
	db, _ := newMockDB(t)
	defer func() { _ = db.Close() }()
	p, err := migrations.NewProvider(db.DB, nil)
	require.NoError(t, err)

	var versions []int64
	for _, src := range p.ListSources() {
		versions = append(versions, src.Version)
	}
	require.Equal(t, []int64{1, 2}, versions)
}

// A failing baseline must roll back and never write version 1 (the mock has no INSERT
// expectation after the rollback, so any attempt fails the test).
func TestMigrate_FailedBaselineIsNotRecorded(t *testing.T) {
	for name, fail := range map[string]func(mock sqlmock.Sqlmock){
		"column probe": func(mock sqlmock.Sqlmock) {
			mock.ExpectExec(`CREATE TABLE IF NOT EXISTS models`).WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectQuery(`information_schema.columns`).WillReturnError(errors.New("probe boom"))
		},
		"alter table": func(mock sqlmock.Sqlmock) {
			mock.ExpectExec(`CREATE TABLE IF NOT EXISTS models`).WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectQuery(`information_schema.columns`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(false))
			mock.ExpectExec(`ALTER TABLE models ADD COLUMN enabled`).WillReturnError(errors.New("alter boom"))
		},
		"reasoning backfill": func(mock sqlmock.Sqlmock) {
			mock.ExpectExec(`CREATE TABLE IF NOT EXISTS models`).WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectQuery(`information_schema.columns`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(true))
			mock.ExpectQuery(`information_schema.columns`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(true))
			mock.ExpectQuery(`information_schema.columns`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(false))
			mock.ExpectExec(`ALTER TABLE models ADD COLUMN has_reasoning`).WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectQuery(`SELECT name, source FROM models`).WillReturnError(errors.New("backfill boom"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			db, mock := newMockDB(t)
			defer func() { _ = db.Close() }()
			expectMigrationStart(mock)
			fail(mock)
			mock.ExpectRollback()
			mock.ExpectQuery(`pg_advisory_unlock`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(true))

			_, _, err := db.Migrate(context.Background())
			require.ErrorContains(t, err, "boom")
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// After a failed first run the version table exists at version 0. With the cause gone, the next
// run applies the baseline completely (including the reasoning backfill) and records version 1.
func TestMigrate_RetryAfterFailureAppliesBaseline(t *testing.T) {
	// Statement order is what matters here; the text is covered by the tests above.
	sdb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherFunc(
		func(_, _ string) error { return nil })))
	require.NoError(t, err)
	db := &DB{DB: sdb}
	defer func() { _ = db.Close() }()

	row := func(v any) *sqlmock.Rows { return sqlmock.NewRows([]string{"x"}).AddRow(v) }
	version := func(v int64) *sqlmock.Rows { return row(v) }
	mock.ExpectQuery("").WillReturnRows(row(true))  // to_regclass
	mock.ExpectQuery("").WillReturnRows(version(0)) // current version
	mock.ExpectQuery("").WillReturnRows(row(false)) // no PiPiMink table yet
	mock.ExpectQuery("").WillReturnRows(row(true))  // HasPending: version table exists
	mock.ExpectQuery("").WillReturnRows(sqlmock.NewRows([]string{"v", "a"}).AddRow(0, true))
	mock.ExpectQuery("").WillReturnRows(row(true)) // advisory lock
	mock.ExpectQuery("").WillReturnRows(sqlmock.NewRows([]string{"v", "a"}).AddRow(0, true))
	mock.ExpectBegin()
	// baseline: models, enabled/updated_at probes (present), has_reasoning probe (missing) + backfill
	mock.ExpectExec("").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("").WillReturnRows(row(true))
	mock.ExpectQuery("").WillReturnRows(row(true))
	mock.ExpectQuery("").WillReturnRows(row(false))
	mock.ExpectExec("").WillReturnResult(sqlmock.NewResult(0, 0)) // ALTER has_reasoning
	mock.ExpectQuery("").WillReturnRows(sqlmock.NewRows([]string{"name", "source"}).AddRow("o1-mini", "openai"))
	mock.ExpectExec("").WithArgs("o1-mini", "openai", true).WillReturnResult(sqlmock.NewResult(0, 1))
	// benchmark: table, 2 indexes, 2 probes (present); config; analytics: table, probe, index; auth; token
	for _, step := range []string{"x", "x", "x", "q", "q", "x", "x", "q", "x", "x", "x"} {
		if step == "x" {
			mock.ExpectExec("").WillReturnResult(sqlmock.NewResult(0, 0))
		} else {
			mock.ExpectQuery("").WillReturnRows(row(true))
		}
	}
	mock.ExpectExec("").WithArgs(1, true).WillReturnResult(sqlmock.NewResult(1, 1)) // record version 1
	mock.ExpectCommit()
	// migration 2: the ALTER, ten tables, the settings row and one index, then its version
	mock.ExpectBegin()
	for range 13 {
		mock.ExpectExec("").WillReturnResult(sqlmock.NewResult(0, 0))
	}
	mock.ExpectExec("").WithArgs(2, true).WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("").WillReturnRows(version(2)) // goose reads the new version
	mock.ExpectQuery("").WillReturnRows(row(true))  // unlock
	mock.ExpectQuery("").WillReturnRows(row(true))  // to_regclass
	mock.ExpectQuery("").WillReturnRows(version(2))
	// mark the new installation: lock the settings row, then update it
	mock.ExpectBegin()
	mock.ExpectQuery("").WillReturnRows(row(false))
	mock.ExpectExec("").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	from, to, err := db.Migrate(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(0), from)
	require.Equal(t, int64(2), to)
	require.NoError(t, mock.ExpectationsWereMet())
}
