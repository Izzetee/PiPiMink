package database

import (
	"context"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/internal/benchmark"
	"github.com/Izzetee/pipimink/internal/database/migrations"
	"github.com/stretchr/testify/require"
)

func freshMark(t *testing.T, db *DB) bool {
	t.Helper()
	var fresh bool
	require.NoError(t, db.QueryRow(`SELECT fresh FROM benchmark_settings WHERE id = 1`).Scan(&fresh))
	return fresh
}

// newVersion1DB is a database as release 0.8.2 leaves it before its first start has seeded.
func newVersion1DB(t *testing.T) *DB {
	t.Helper()
	db := newLiveDB(t)
	p, err := migrations.NewProvider(db.DB, db.baseline())
	require.NoError(t, err)
	_, err = p.UpTo(context.Background(), 1)
	require.NoError(t, err)
	return db
}

// rows returns every row of a query as text, one string per row.
func rows(t *testing.T, db *DB, query string) []string {
	t.Helper()
	res, err := db.Query(query)
	require.NoError(t, err)
	defer func() { _ = res.Close() }()
	var out []string
	for res.Next() {
		var s string
		require.NoError(t, res.Scan(&s))
		out = append(out, s)
	}
	require.NoError(t, res.Err())
	return out
}

// Every column of version 1, updated_at included.
const (
	v1Tasks = `SELECT ROW(task_id, category, prompt, scoring_method, expected_answer, judge_criteria,
		enabled, is_builtin, updated_at, judge_strictness)::text FROM benchmark_task_configs ORDER BY task_id`
	v1Results = `SELECT ROW(id, model_name, source, category, task_id, score, latency_ms, run_at,
		judge_model, response)::text FROM benchmark_results ORDER BY id`
)

func upgradeAndStartTwice(t *testing.T, db *DB) {
	t.Helper()
	_, to, err := db.Migrate(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(2), to)
	require.False(t, freshMark(t, db))
	for range 2 {
		require.NoError(t, db.SeedBenchmarkTasksIfEmpty(benchmark.DefaultTaskConfigs()))
	}
}

// Scenario "Upgrade keeps edits" (the new built-in tasks come with M4).
func TestLiveBenchmarkV2_UpgradeKeepsEdits(t *testing.T) {
	db := newVersion1DB(t)
	defaults := benchmark.DefaultTaskConfigs()
	// Release 0.8.2 seeds by upserting every built-in task.
	for _, cfg := range defaults {
		require.NoError(t, db.UpsertBenchmarkTaskConfig(cfg))
	}
	edited := defaults[0]
	edited.Prompt = "my own wording"
	edited.JudgeStrictness = 5
	require.NoError(t, db.UpsertBenchmarkTaskConfig(edited))
	off := defaults[1]
	off.Enabled = false
	require.NoError(t, db.UpsertBenchmarkTaskConfig(off))
	require.NoError(t, db.UpsertBenchmarkTaskConfig(benchmark.BenchmarkTaskConfig{
		TaskID: "own-task", Category: "own", Prompt: "p", ScoringMethod: defaults[0].ScoringMethod,
		ExpectedAnswer: "42", Enabled: true,
	}))
	require.NoError(t, db.SaveBenchmarkResult("m", "p", edited.Category, edited.TaskID, 0.4, 12, "judge", "answer"))
	require.NoError(t, db.SaveBenchmarkResult("m", "p", off.Category, off.TaskID, 1, 7, "", ""))
	tasks, results := rows(t, db, v1Tasks), rows(t, db, v1Results)
	require.Len(t, tasks, len(defaults)+1)
	require.Len(t, results, 2)

	upgradeAndStartTwice(t, db)

	require.Equal(t, tasks, rows(t, db, v1Tasks))
	require.Equal(t, results, rows(t, db, v1Results))
	require.False(t, freshMark(t, db))
}

// An upgrade is no new installation even when its task table is empty.
func TestLiveBenchmarkV2_UpgradeWithoutTasksIsNotFresh(t *testing.T) {
	db := newVersion1DB(t)

	upgradeAndStartTwice(t, db)

	require.False(t, freshMark(t, db))
	require.Len(t, rows(t, db, v1Tasks), len(benchmark.DefaultTaskConfigs()))
}

// waitForLockWaiter returns once a session of this database waits for a lock.
func waitForLockWaiter(t *testing.T, db *DB) {
	t.Helper()
	require.Eventually(t, func() bool {
		var n int
		err := db.QueryRow(`SELECT COUNT(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&n)
		return err == nil && n > 0
	}, 10*time.Second, 10*time.Millisecond)
}

// The other process seeds and clears the mark while this one waits: it must neither bring the
// mark back nor seed again.
func TestLiveBenchmarkV2_WaitsForTheOtherProcess(t *testing.T) {
	for name, call := range map[string]func(*DB) error{
		"mark": func(db *DB) error { return db.markFresh(context.Background()) },
		"seed": func(db *DB) error { return db.SeedBenchmarkTasksIfEmpty(benchmark.DefaultTaskConfigs()) },
	} {
		t.Run(name, func(t *testing.T) {
			db := newLiveDB(t)
			_, _, err := db.Migrate(context.Background())
			require.NoError(t, err)

			other, err := secondHandle(t, db).Begin()
			require.NoError(t, err)
			defer func() { _ = other.Rollback() }()
			_, err = other.Exec(`SELECT fresh FROM benchmark_settings WHERE id = 1 FOR UPDATE`)
			require.NoError(t, err)
			_, err = other.Exec(`INSERT INTO benchmark_task_configs (task_id, category, prompt, scoring_method)
				VALUES ('theirs', 'coding', 'p', 'llm-judge')`)
			require.NoError(t, err)
			_, err = other.Exec(`UPDATE benchmark_settings SET fresh = FALSE WHERE id = 1`)
			require.NoError(t, err)

			done := make(chan error, 1)
			go func() { done <- call(db) }()
			waitForLockWaiter(t, db)
			require.NoError(t, other.Commit())

			require.NoError(t, <-done)
			require.False(t, freshMark(t, db))
			require.Len(t, rows(t, db, v1Tasks), 1)
		})
	}
}
