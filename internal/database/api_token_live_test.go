package database_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/cmd/server"
	"github.com/Izzetee/pipimink/internal/config"
	"github.com/Izzetee/pipimink/internal/database"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// GET /auth/tokens needs a user, so it shows whether a Bearer token still authenticates.
func TestLive_UserAPIToken_Expiry(t *testing.T) {
	db := database.NewLiveDB(t)
	_, _, err := db.Migrate(context.Background())
	require.NoError(t, err)

	now := time.Now().UTC()
	require.NoError(t, db.UpsertUser(database.UserRow{
		ID: "u1", Name: "Test User", Email: "user@example.com", Role: "user",
		AuthSource: "local", Groups: []string{"dev"},
		LastLogin: now.Format(time.RFC3339), CreatedAt: now.Format(time.RFC3339),
	}))
	router := server.NewServer(&config.Config{}, db, nil).GetRouter()

	past := now.Add(-time.Second)
	future := now.Add(time.Hour)
	for name, tc := range map[string]struct {
		expiresAt *time.Time
		status    int
	}{
		"expired":        {&past, http.StatusUnauthorized},
		"not yet":        {&future, http.StatusOK},
		"without expiry": {nil, http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			id, plain, err := db.CreateUserAPIToken("u1", name, tc.expiresAt)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodGet, "/auth/tokens", nil)
			req.Header.Set("Authorization", "Bearer "+plain)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.status, rec.Code)
			var isNull bool
			require.NoError(t, db.QueryRow(`SELECT expires_at IS NULL FROM user_api_tokens WHERE id = $1`, id).Scan(&isNull))
			assert.Equal(t, tc.expiresAt == nil, isNull)
		})
	}
}
