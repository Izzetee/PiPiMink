package server

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/Izzetee/pipimink/internal/benchmark"
	"github.com/Izzetee/pipimink/internal/config"
	"github.com/Izzetee/pipimink/internal/database"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// liveStore creates a throwaway migrated database on the server named by DATABASE_URL.
func liveStore(t *testing.T) *database.DB {
	t.Helper()
	raw := os.Getenv("DATABASE_URL")
	if testing.Short() || raw == "" {
		t.Skip("live database test")
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal("DATABASE_URL does not parse as a URL") // the parse error would echo the URL
	}
	admin, err := sql.Open("postgres", raw)
	require.NoError(t, err)
	name := "pipimink_srv_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	_, err = admin.Exec(`CREATE DATABASE ` + name)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = admin.Exec(`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`)
		_ = admin.Close()
	})
	u.Path = "/" + name
	sdb, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = sdb.Close() })
	db := &database.DB{DB: sdb}
	_, _, err = db.Migrate(context.Background())
	require.NoError(t, err)
	return db
}

func TestLiveDeleteBenchmarkTask_EncodedID(t *testing.T) {
	db := liveStore(t)
	server := NewServer(&config.Config{AdminAPIKey: "test-admin-key"}, db, new(MockLLMClient))
	ids := func() []string {
		cfgs, err := db.GetBenchmarkTaskConfigs()
		require.NoError(t, err)
		out := []string{}
		for _, c := range cfgs {
			out = append(out, c.TaskID)
		}
		return out
	}
	remove := func(path string) int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("DELETE", "/admin/benchmark-tasks/"+path, nil)
		req.Header.Set("X-API-Key", "test-admin-key")
		server.GetRouter().ServeHTTP(rec, req)
		return rec.Code
	}
	for _, id := range []string{"my task", "pr\u00fcfung", "a/b", "100%", "a%20b", "line\nbreak", "a+b c"} {
		neighbour := url.PathEscape(id)
		if neighbour == id {
			neighbour = id + "-other"
		}
		for _, taskID := range []string{id, neighbour} {
			require.NoError(t, db.UpsertBenchmarkTaskConfig(benchmark.BenchmarkTaskConfig{
				TaskID: taskID, Category: "coding", Prompt: "p", ScoringMethod: "deterministic",
			}))
		}
		require.Equal(t, http.StatusOK, remove(url.PathEscape(id)), id)
		require.Equal(t, []string{neighbour}, ids(), id)
		require.Equal(t, http.StatusOK, remove(url.PathEscape(neighbour)), id)
		require.Empty(t, ids(), id)
	}
	// Unknown ids, also ones the store could not hold.
	for _, path := range []string{"unknown", "a%00b", "%ff"} {
		require.Equal(t, http.StatusOK, remove(path), path)
	}
}
