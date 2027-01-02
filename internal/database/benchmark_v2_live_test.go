package database

import (
	"context"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/internal/benchmark"
	"github.com/Izzetee/pipimink/internal/database/migrations"
	"github.com/google/uuid"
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

const allTaskColumns = `SELECT ROW(t.*)::text FROM benchmark_task_configs t ORDER BY task_id`

// A start on a populated task table clears the mark without touching any task. Else M4 would take
// the instance for a new installation.
func TestLiveBenchmarkV2_StartWithTasksClearsTheMark(t *testing.T) {
	defaults := benchmark.DefaultTaskConfigs()
	for name, populate := range map[string]func(*testing.T, *DB){
		// Migrated only, then started by release 0.8.2, which does not know the mark.
		"seeded by 0.8.2": func(t *testing.T, db *DB) {
			for _, cfg := range defaults {
				require.NoError(t, db.UpsertBenchmarkTaskConfig(cfg))
			}
		},
		"own task after a failed first seeding": func(t *testing.T, db *DB) {
			broken := defaults[0]
			broken.Prompt = "\x00" // PostgreSQL rejects it
			require.Error(t, db.SeedBenchmarkTasksIfEmpty([]benchmark.BenchmarkTaskConfig{broken}))
			require.True(t, freshMark(t, db))
			require.NoError(t, db.UpsertBenchmarkTaskConfig(benchmark.BenchmarkTaskConfig{
				TaskID: "own-task", Category: "own", Prompt: "p", ScoringMethod: defaults[0].ScoringMethod,
				ExpectedAnswer: "42", Enabled: true,
			}))
		},
	} {
		t.Run(name, func(t *testing.T) {
			db := newLiveDB(t)
			_, _, err := db.Migrate(context.Background())
			require.NoError(t, err)
			populate(t, db)
			require.True(t, freshMark(t, db))
			tasks := rows(t, db, allTaskColumns)
			require.NotEmpty(t, tasks)

			require.NoError(t, db.SeedBenchmarkTasksIfEmpty(defaults))

			require.False(t, freshMark(t, db))
			require.Equal(t, tasks, rows(t, db, allTaskColumns))
		})
	}
}

// Seeding runs before the listener opens, so it must not wait for the row lock forever.
func TestLiveBenchmarkV2_SeedingGivesUpOnAHeldLock(t *testing.T) {
	db := newLiveDB(t)
	_, _, err := db.Migrate(context.Background())
	require.NoError(t, err)
	defer func(d time.Duration) { seedTimeout = d }(seedTimeout)
	seedTimeout = 200 * time.Millisecond

	other, err := secondHandle(t, db).Begin()
	require.NoError(t, err)
	defer func() { _ = other.Rollback() }()
	_, err = other.Exec(`SELECT fresh FROM benchmark_settings WHERE id = 1 FOR UPDATE`)
	require.NoError(t, err)

	done := make(chan error, 1)
	go func() { done <- db.SeedBenchmarkTasksIfEmpty(benchmark.DefaultTaskConfigs()) }()
	select {
	case err := <-done:
		require.Error(t, err)
	case <-time.After(10 * time.Second):
		_ = other.Rollback()
		t.Log("after the rollback:", <-done)
		t.Fatal("seeding still waits for the lock")
	}
}

// migratedDB is a database at the latest version.
func migratedDB(t *testing.T) *DB {
	t.Helper()
	db := newLiveDB(t)
	_, _, err := db.Migrate(context.Background())
	require.NoError(t, err)
	return db
}

func insertRun(db *DB, id, state string) error {
	_, err := db.Exec(`INSERT INTO benchmark_runs (id, trigger, state, owner, method, plan, planned_calls, max_calls)
		VALUES ($1, 'manual', $2, $1, 2, '{}', 1, 1)`, id, state)
	return err
}

func TestLiveBenchmarkV2_OneRunningRun(t *testing.T) {
	db := migratedDB(t)
	require.NoError(t, insertRun(db, uuid.NewString(), "running"))
	require.ErrorContains(t, insertRun(db, uuid.NewString(), "running"), "benchmark_runs_one_active")
	for _, state := range []string{"complete", "complete", "incomplete", "incomplete", "interrupted", "interrupted"} {
		require.NoError(t, insertRun(db, uuid.NewString(), state))
	}
}

func TestLiveBenchmarkV2_Cascades(t *testing.T) {
	db := migratedDB(t)
	run := uuid.NewString()
	require.NoError(t, insertRun(db, run, "complete"))
	answer := func(no int) (id int64) {
		require.NoError(t, db.QueryRow(`INSERT INTO benchmark_answers
			(run_id, yardstick, category, task_id, answer_no, model_name, source, state)
			VALUES ($1, 'y', 'c', 't', $2, 'm', 's', 'ok') RETURNING id`, run, no).Scan(&id))
		return id
	}
	review := func(a, b int64) {
		_, err := db.Exec(`INSERT INTO benchmark_reviews (id, answer_a, answer_b) VALUES ($1, $2, $3)`, uuid.NewString(), a, b)
		require.NoError(t, err)
	}
	count := func(table string) (n int) {
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM `+table).Scan(&n))
		return n
	}
	deleteAnswer := func(id int64) {
		_, err := db.Exec(`DELETE FROM benchmark_answers WHERE id = $1`, id)
		require.NoError(t, err)
	}
	first, second, third := answer(1), answer(2), answer(3)

	_, err := db.Exec(`INSERT INTO benchmark_verdicts (answer_id, judge_provider, judge_model, judge_family, state)
		VALUES ($1, 'p', 'j', 'f', 'ok')`, first)
	require.NoError(t, err)
	deleteAnswer(first)
	require.Zero(t, count("benchmark_verdicts"), "verdicts go with their answer")

	review(second, third)
	deleteAnswer(second)
	require.Zero(t, count("benchmark_reviews"), "a review goes with answer_a")

	review(answer(4), third)
	deleteAnswer(third)
	require.Zero(t, count("benchmark_reviews"), "a review goes with answer_b")

	require.Equal(t, 1, count("benchmark_answers"))
	_, err = db.Exec(`DELETE FROM benchmark_runs WHERE id = $1`, run)
	require.NoError(t, err)
	require.Zero(t, count("benchmark_answers"), "answers go with their run")
}

func TestLiveBenchmarkV2_SettingsBounds(t *testing.T) {
	db := migratedDB(t)
	for column, bounds := range map[string][2]int{"answers_per_task": {2, 5}, "max_calls": {1, 100000}} {
		set := `UPDATE benchmark_settings SET ` + column + ` = $1 WHERE id = 1`
		for _, v := range bounds {
			_, err := db.Exec(set, v)
			require.NoError(t, err, "%s = %d", column, v)
		}
		for _, v := range []int{bounds[0] - 1, bounds[1] + 1} {
			_, err := db.Exec(set, v)
			require.ErrorContains(t, err, "check constraint", "%s = %d", column, v)
		}
	}
	_, err := db.Exec(`INSERT INTO benchmark_settings (id) VALUES (2)`)
	require.ErrorContains(t, err, "check constraint")
}
