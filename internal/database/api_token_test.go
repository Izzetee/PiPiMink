package database

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestCreateUserAPIToken_StoresExpiry(t *testing.T) {
	expiry := time.Date(2030, 1, 2, 3, 4, 5, 6000, time.UTC)
	for name, tc := range map[string]struct {
		expiresAt *time.Time
		arg       any
	}{
		"with expiry":    {&expiry, expiry},
		"without expiry": {nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			db, mock := newMockDB(t)
			defer func() { _ = db.Close() }()
			mock.ExpectExec(`INSERT INTO user_api_tokens \(id, user_id, name, token_hash, expires_at\)`).
				WithArgs(sqlmock.AnyArg(), "u1", "ci", sqlmock.AnyArg(), tc.arg).
				WillReturnResult(sqlmock.NewResult(0, 1))

			_, _, err := db.CreateUserAPIToken("u1", "ci", tc.expiresAt)

			require.NoError(t, err)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
