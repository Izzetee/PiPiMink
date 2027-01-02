package database

import (
	"errors"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/internal/benchmark"
	"github.com/stretchr/testify/require"
)

type prepareFunc = func(*benchmark.BenchmarkTaskConfig) (benchmark.BenchmarkTaskConfig, error)

func prepared(in benchmark.BenchmarkTaskConfig) prepareFunc {
	return func(stored *benchmark.BenchmarkTaskConfig) (benchmark.BenchmarkTaskConfig, error) {
		return benchmark.PrepareSave(in, stored)
	}
}

// overlap runs second while a save of first is between its read and its write, and returns the
// errors of both. second has to wait for that save.
func overlap(t *testing.T, db *DB, first benchmark.BenchmarkTaskConfig, second func() error) (error, error) {
	t.Helper()
	read, release := make(chan struct{}), make(chan struct{})
	firstDone, secondDone := make(chan error, 1), make(chan error, 1)
	go func() {
		firstDone <- db.SaveBenchmarkTaskConfig(first.TaskID, func(stored *benchmark.BenchmarkTaskConfig) (benchmark.BenchmarkTaskConfig, error) {
			out, err := prepared(first)(stored)
			close(read)
			<-release
			return out, err
		})
	}()
	<-read
	go func() { secondDone <- second() }()
	var early bool
	var secondErr error
	select {
	case secondErr = <-secondDone:
		early = true
	case <-time.After(500 * time.Millisecond):
	}
	close(release)
	firstErr := <-firstDone
	if !early {
		secondErr = <-secondDone
	}
	require.False(t, early, "the second operation did not wait")
	return firstErr, secondErr
}

func lockTask() benchmark.BenchmarkTaskConfig {
	return benchmark.BenchmarkTaskConfig{
		TaskID: "own", Category: "coding", Prompt: "p", ScoringMethod: "llm-judge", Enabled: true,
		JudgeCriteria: []benchmark.JudgeCriterion{{Name: "n", Description: "d"}},
	}
}

func save(db *DB, in benchmark.BenchmarkTaskConfig) error {
	return db.SaveBenchmarkTaskConfig(in.TaskID, prepared(in))
}

// An old-form save must not write back the weight it read before another save.
func TestLiveBenchmarkTasks_OverlapKeepsWeight(t *testing.T) {
	db := migratedDB(t)
	old := lockTask()
	require.NoError(t, save(db, old))
	weighted := lockTask()
	weighted.JudgeCriteria[0].Weight = ptr(8.0)

	first, second := overlap(t, db, old, func() error { return save(db, weighted) })
	require.NoError(t, first)
	require.NoError(t, second)
	require.Equal(t, ptr(8.0), storedTask(t, db, "own").JudgeCriteria[0].Weight)
}

func TestLiveBenchmarkTasks_OverlapKeepsOneYardstick(t *testing.T) {
	db := migratedDB(t)
	both := lockTask()
	both.JudgeCriteria, both.Expectation = nil, ptr("short")
	both.Checks = []benchmark.Check{{Kind: "valid_json"}}
	require.NoError(t, save(db, both))
	noExpectation, noChecks := lockTask(), lockTask()
	noExpectation.JudgeCriteria, noExpectation.Expectation = nil, ptr("")
	noChecks.JudgeCriteria, noChecks.Checks = nil, []benchmark.Check{}

	first, second := overlap(t, db, noExpectation, func() error { return save(db, noChecks) })
	require.NoError(t, first)
	require.True(t, errors.Is(second, benchmark.ErrNoYardstick), "got %v", second)
	require.Len(t, storedTask(t, db, "own").Checks, 1)
}

func TestLiveBenchmarkTasks_OverlapOfFirstInsert(t *testing.T) {
	db := migratedDB(t)
	weighted := lockTask()
	weighted.JudgeCriteria[0].Weight = ptr(8.0)

	first, second := overlap(t, db, weighted, func() error { return save(db, lockTask()) })
	require.NoError(t, first)
	require.NoError(t, second)
	require.Equal(t, ptr(8.0), storedTask(t, db, "own").JudgeCriteria[0].Weight)
}

// Reset and delete wait for a save, so it cannot bring the task back.
func TestLiveBenchmarkTasks_DeleteAndResetWaitForSave(t *testing.T) {
	db := migratedDB(t)
	defaults := benchmark.DefaultTaskConfigs()
	require.NoError(t, save(db, lockTask()))
	first, second := overlap(t, db, lockTask(), func() error { return db.DeleteBenchmarkTaskConfig("own", defaults) })
	require.NoError(t, first)
	require.NoError(t, second)
	require.Empty(t, rows(t, db, `SELECT task_id FROM benchmark_task_configs`))

	edited := defaults[0]
	require.NoError(t, db.UpsertBenchmarkTaskConfig(edited))
	edited.Prompt = "mine"
	first, second = overlap(t, db, edited, func() error { return db.DeleteBenchmarkTaskConfig(edited.TaskID, defaults) })
	require.NoError(t, first)
	require.NoError(t, second)
	require.Equal(t, defaults[0].Prompt, storedTask(t, db, edited.TaskID).Prompt)
}

// A task whose checks cannot be read is not taken for a new one.
func TestLiveBenchmarkTasks_UnreadableChecks(t *testing.T) {
	db := migratedDB(t)
	require.NoError(t, save(db, lockTask()))
	_, err := db.Exec(`UPDATE benchmark_task_configs SET checks = '"broken"'::jsonb`)
	require.NoError(t, err)
	before := rows(t, db, `SELECT t::text FROM benchmark_task_configs t`)

	require.Error(t, save(db, lockTask()))
	require.Equal(t, before, rows(t, db, `SELECT t::text FROM benchmark_task_configs t`))
	cfgs, err := db.GetBenchmarkTaskConfigs()
	require.NoError(t, err)
	require.Empty(t, cfgs)
}
