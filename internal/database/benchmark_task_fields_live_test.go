package database

import (
	"context"
	"testing"

	"github.com/Izzetee/pipimink/internal/benchmark"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

func storedTask(t *testing.T, db *DB, id string) benchmark.BenchmarkTaskConfig {
	t.Helper()
	cfgs, err := db.GetBenchmarkTaskConfigs()
	require.NoError(t, err)
	for _, c := range cfgs {
		if c.TaskID == id {
			c.UpdatedAt = ""
			return c
		}
	}
	t.Fatalf("task %s is not stored", id)
	return benchmark.BenchmarkTaskConfig{}
}

func fullTask(id string, builtin bool) benchmark.BenchmarkTaskConfig {
	return benchmark.BenchmarkTaskConfig{
		TaskID: id, Category: "coding", Prompt: "p", ScoringMethod: "llm-judge", JudgeStrictness: 4,
		JudgeCriteria: []benchmark.JudgeCriterion{{Name: "Correct", Description: "d", Weight: ptr(2.5)}},
		Enabled:       true, IsBuiltin: builtin,
		Expectation:   ptr("Kurz.\nKeine Listen, ü."),
		GoodExample:   ptr("good"),
		BadExample:    ptr("bad"),
		StripMarkdown: ptr(true),
		Checks:        []benchmark.Check{{Kind: "max_words", Value: "10", Weight: ptr(0.5)}},
	}
}

func emptyFields(c benchmark.BenchmarkTaskConfig) benchmark.BenchmarkTaskConfig {
	c.Expectation, c.GoodExample, c.BadExample = ptr(""), ptr(""), ptr("")
	c.StripMarkdown, c.Checks = ptr(false), []benchmark.Check{}
	return c
}

func TestLiveBenchmarkTasks_NewFields(t *testing.T) {
	db := migratedDB(t)
	want := fullTask("own", false)
	require.NoError(t, db.UpsertBenchmarkTaskConfig(want))
	require.Equal(t, want, storedTask(t, db, "own"))

	// Not given: kept.
	old := want
	old.Prompt = "changed"
	old.Expectation, old.GoodExample, old.BadExample, old.StripMarkdown, old.Checks = nil, nil, nil, nil, nil
	require.NoError(t, db.UpsertBenchmarkTaskConfig(old))
	want.Prompt = "changed"
	require.Equal(t, want, storedTask(t, db, "own"))

	// Explicitly empty: cleared.
	require.NoError(t, db.UpsertBenchmarkTaskConfig(emptyFields(want)))
	cleared := emptyFields(want)
	require.Equal(t, cleared, storedTask(t, db, "own"))

	// A new task without them gets the column defaults.
	require.NoError(t, db.UpsertBenchmarkTaskConfig(benchmark.BenchmarkTaskConfig{
		TaskID: "plain", Category: "own", Prompt: "p", ScoringMethod: "deterministic", ExpectedAnswer: "a",
		JudgeStrictness: 3,
	}))
	require.Equal(t, "[]", rows(t, db, `SELECT checks::text FROM benchmark_task_configs WHERE task_id='plain'`)[0])
}

// A row as release 0.8.2 writes it reads with the defaults of the new columns.
func TestLiveBenchmarkTasks_RowOfVersion1(t *testing.T) {
	db := newVersion1DB(t)
	_, err := db.Exec(`INSERT INTO benchmark_task_configs
		(task_id, category, prompt, scoring_method, expected_answer, judge_criteria, judge_strictness, enabled, is_builtin)
		VALUES ('old', 'coding', 'p', 'llm-judge', '', '[{"Name":"n","Description":"d"}]', 2, TRUE, FALSE)`)
	require.NoError(t, err)
	_, _, err = db.Migrate(context.Background())
	require.NoError(t, err)

	require.Equal(t, emptyFields(benchmark.BenchmarkTaskConfig{
		TaskID: "old", Category: "coding", Prompt: "p", ScoringMethod: "llm-judge", JudgeStrictness: 2,
		JudgeCriteria: []benchmark.JudgeCriterion{{Name: "n", Description: "d"}}, Enabled: true,
	}), storedTask(t, db, "old"))
}

func TestLiveBenchmarkTasks_ResetClearsNewFields(t *testing.T) {
	db := migratedDB(t)
	defaults := benchmark.DefaultTaskConfigs()
	first, second := defaults[0], defaults[1]
	for _, cfg := range []benchmark.BenchmarkTaskConfig{
		fullTask(first.TaskID, true), fullTask(second.TaskID, true), fullTask("own", false), fullTask("own-2", false),
	} {
		require.NoError(t, db.UpsertBenchmarkTaskConfig(cfg))
	}
	untouched := []benchmark.BenchmarkTaskConfig{storedTask(t, db, second.TaskID), storedTask(t, db, "own-2")}

	require.NoError(t, db.DeleteBenchmarkTaskConfig(context.Background(), first.TaskID, defaults))
	require.NoError(t, db.DeleteBenchmarkTaskConfig(context.Background(), "own", defaults))

	first.JudgeStrictness = benchmark.NormalizeStrictness(first.JudgeStrictness)
	require.Equal(t, emptyFields(first), storedTask(t, db, first.TaskID))
	require.Equal(t, untouched, []benchmark.BenchmarkTaskConfig{storedTask(t, db, second.TaskID), storedTask(t, db, "own-2")})
	require.Len(t, rows(t, db, `SELECT task_id FROM benchmark_task_configs`), 3)
}
