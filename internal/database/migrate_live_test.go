package database

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/internal/benchmark"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// previousReleaseSchema is pg_dump --schema-only of a database the previous release's start-up
// code (the old InitSchema) initialised, frozen so the test does not depend on current code.
//
//go:embed testdata/previous_release_schema.sql
var previousReleaseSchema string

// newLiveDB creates a throwaway database on the server named by DATABASE_URL and drops it
// afterwards. Skipped with -short or without DATABASE_URL.
func newLiveDB(t *testing.T) *DB {
	t.Helper()
	if testing.Short() {
		t.Skip("live database test")
	}
	raw := os.Getenv("DATABASE_URL")
	if raw == "" {
		t.Skip("DATABASE_URL not set")
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal("DATABASE_URL does not parse as a URL") // the parse error would echo the URL
	}
	admin, err := sql.Open("postgres", raw)
	require.NoError(t, err)
	name := "pipimink_mig_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	_, err = admin.Exec(`CREATE DATABASE ` + name)
	require.NoError(t, err)
	u.Path = "/" + name
	sdb, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = sdb.Close()
		_, _ = admin.Exec(`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`)
		_ = admin.Close()
	})
	return &DB{DB: sdb}
}

// schemaDump is the normalized schema form: columns, indexes and constraints ordered by name, not
// position, apart from the version table.
func schemaDump(t *testing.T, db *DB) []string {
	t.Helper()
	var out []string
	for _, q := range []string{
		`SELECT table_name||'.'||column_name||' '||data_type||' '||is_nullable||' '||COALESCE(column_default,'')
		   FROM information_schema.columns WHERE table_schema='public' AND table_name <> 'goose_db_version' ORDER BY 1`,
		`SELECT indexdef FROM pg_indexes WHERE schemaname='public' AND tablename <> 'goose_db_version' ORDER BY 1`,
		`SELECT conrelid::regclass::text||' '||pg_get_constraintdef(oid) FROM pg_constraint
		   WHERE connamespace='public'::regnamespace AND conrelid::regclass::text <> 'goose_db_version' ORDER BY 1`,
	} {
		rows, err := db.Query(q)
		require.NoError(t, err)
		for rows.Next() {
			var s string
			require.NoError(t, rows.Scan(&s))
			out = append(out, s)
		}
		require.NoError(t, rows.Close())
	}
	return out
}

func appliedCount(t *testing.T, db *DB, version int64) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM goose_db_version WHERE version_id=$1 AND is_applied`, version).Scan(&n))
	return n
}

func TestLiveMigrate_FreshAndRerun(t *testing.T) {
	db := newLiveDB(t)
	ctx := context.Background()

	require.ErrorIs(t, db.CheckSchema(ctx), ErrSchemaBehind)
	var n int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM pg_tables WHERE schemaname='public'`).Scan(&n))
	require.Zero(t, n, "CheckSchema must not change the schema")

	from, to, err := db.Migrate(ctx)
	require.NoError(t, err)
	require.Equal(t, [2]int64{0, 2}, [2]int64{from, to})
	require.Equal(t, 1, appliedCount(t, db, 1))
	require.Equal(t, 1, appliedCount(t, db, 2))
	require.NoError(t, db.CheckSchema(ctx))
	require.True(t, freshMark(t, db), "a new installation is marked")

	from, to, err = db.Migrate(ctx)
	require.NoError(t, err)
	require.Equal(t, [2]int64{2, 2}, [2]int64{from, to})
	require.Equal(t, 1, appliedCount(t, db, 1))
	require.Equal(t, 1, appliedCount(t, db, 2))
	require.True(t, freshMark(t, db), "a rerun before the first seeding keeps the mark")

	require.NoError(t, db.SeedBenchmarkTasksIfEmpty(benchmark.DefaultTaskConfigs()))
	require.False(t, freshMark(t, db))
	_, _, err = db.Migrate(ctx)
	require.NoError(t, err)
	require.False(t, freshMark(t, db), "the mark never returns")
}

func TestLiveMigrate_DatabaseAhead(t *testing.T) {
	db := newLiveDB(t)
	ctx := context.Background()
	_, _, err := db.Migrate(ctx)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO goose_db_version (version_id, is_applied) VALUES (99, true)`)
	require.NoError(t, err)
	require.NoError(t, db.CheckSchema(ctx)) // warning only
}

func TestLiveMigrate_UpgradeFromPreviousRelease(t *testing.T) {
	ctx := context.Background()
	old := newLiveDB(t)
	// The frozen dump sets an empty search_path on its session; reset it before the connection
	// goes back to the pool.
	conn, err := old.Conn(ctx)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, previousReleaseSchema)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `SET search_path TO public`)
	require.NoError(t, err)
	require.NoError(t, conn.Close())
	for _, stmt := range []string{
		`INSERT INTO models (name, source) VALUES ('o1-mini','openai'), ('gpt-4o','openai')`,
		`INSERT INTO benchmark_results (model_name, source, category, task_id, score) VALUES ('gpt-4o','openai','coding','t1',0.5)`,
		`INSERT INTO routing_decisions (prompt_snippet, full_prompt, selected_model) VALUES ('p','p','gpt-4o')`,
	} {
		_, err := old.Exec(stmt)
		require.NoError(t, err, stmt)
	}

	_, to, err := old.Migrate(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(2), to)
	require.False(t, freshMark(t, old), "an upgrade is not a new installation")

	var models, results, decisions int
	require.NoError(t, old.QueryRow(`SELECT COUNT(*) FROM models`).Scan(&models))
	require.NoError(t, old.QueryRow(`SELECT COUNT(*) FROM benchmark_results`).Scan(&results))
	require.NoError(t, old.QueryRow(`SELECT COUNT(*) FROM routing_decisions`).Scan(&decisions))
	require.Equal(t, []int{2, 1, 1}, []int{models, results, decisions})
	// The previous release already has has_reasoning, so the backfill (only for a newly added column)
	// must leave the stored value alone.
	var reasoning bool
	require.NoError(t, old.QueryRow(`SELECT has_reasoning FROM models WHERE name='o1-mini'`).Scan(&reasoning))
	require.False(t, reasoning, "baseline left existing values unchanged")

	fresh := newLiveDB(t)
	_, _, err = fresh.Migrate(ctx)
	require.NoError(t, err)
	require.Equal(t, schemaDump(t, fresh), schemaDump(t, old))
}

// secondHandle opens a separate connection pool on the same database, like a second replica.
func secondHandle(t *testing.T, first *DB) *DB {
	t.Helper()
	var dbName string
	require.NoError(t, first.QueryRow(`SELECT current_database()`).Scan(&dbName))
	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	require.NoError(t, err)
	u.Path = "/" + dbName
	sdb, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = sdb.Close() })
	return &DB{DB: sdb}
}

func TestLiveMigrate_ConcurrentRunners(t *testing.T) {
	first := newLiveDB(t)
	second := secondHandle(t, first)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, d := range []*DB{first, second} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, errs[i] = d.Migrate(context.Background())
			if errs[i] == nil {
				errs[i] = d.SeedBenchmarkTasksIfEmpty(benchmark.DefaultTaskConfigs())
			}
		}()
	}
	wg.Wait()
	require.NoError(t, errs[0], fmt.Sprint(errs))
	require.NoError(t, errs[1], fmt.Sprint(errs))
	require.Equal(t, 1, appliedCount(t, first, 1))
	require.Equal(t, 1, appliedCount(t, first, 2))
	require.False(t, freshMark(t, first))
	var tasks int
	require.NoError(t, first.QueryRow(`SELECT COUNT(*) FROM benchmark_task_configs`).Scan(&tasks))
	require.Equal(t, len(benchmark.DefaultTaskConfigs()), tasks)
}

// Regression: a personal Bearer token must resolve to its user (GetUserByID once selected a
// column that does not exist, so every token lookup failed).
func TestLive_UserAPIToken_ResolvesUser(t *testing.T) {
	db := newLiveDB(t)
	_, _, err := db.Migrate(context.Background())
	require.NoError(t, err)

	now := time.Now().UTC().Format(time.RFC3339)
	require.NoError(t, db.UpsertUser(UserRow{
		ID: "u1", Name: "Test User", Email: "user@example.com", Role: "user",
		AuthSource: "local", Groups: []string{"dev"},
		LastLogin: now, CreatedAt: now,
	}))
	_, plain, err := db.CreateUserAPIToken("u1", "test", nil)
	require.NoError(t, err)

	u, err := db.GetUserByAPIToken(HashToken(plain))
	require.NoError(t, err)
	require.NotNil(t, u)
	require.Equal(t, "u1", u.ID)
	require.Equal(t, []string{"dev"}, u.Groups)
}
