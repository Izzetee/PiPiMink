package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/internal/database"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	defaultTokenTTL = 2160 * time.Hour
	maxTokenTTL     = 8760 * time.Hour
)

func newTokenRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	r.config.UserTokenDefaultTTL = defaultTokenTTL
	r.config.UserTokenMaxTTL = maxTokenTTL
	return r
}

// createToken calls the handler as a signed-in user (the session, not a Bearer token).
func (r *rig) createToken(body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/auth/tokens", strings.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), contextKeyUserID, "user-1"))
	rec := httptest.NewRecorder()
	r.server.handleCreateToken(rec, req)
	return rec
}

// requireCreated checks the 201 answer and that the stored expiry is the answered one,
// ttl after the request (0 = no expiry).
func requireCreated(t *testing.T, r *rig, body string, ttl time.Duration) {
	t.Helper()
	var stored *time.Time
	r.mockDB.On("CreateUserAPIToken", "user-1", mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) { stored = args.Get(2).(*time.Time) }).
		Return("tok_1", "ppm_plain", nil).Once()

	before := time.Now()
	rec := r.createToken(body)
	after := time.Now()

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var resp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "tok_1", resp["id"])
	assert.Equal(t, "ppm_plain", resp["token"])
	require.Contains(t, resp, "expiresAt")
	if ttl == 0 {
		assert.Nil(t, resp["expiresAt"])
		assert.Nil(t, stored)
		return
	}
	require.NotNil(t, stored)
	answered, err := time.Parse(time.RFC3339, resp["expiresAt"].(string))
	require.NoError(t, err)
	assert.True(t, answered.Equal(*stored), "answered %s, stored %s", answered, stored)
	assert.Zero(t, stored.Nanosecond()%1000, "PostgreSQL keeps microseconds")
	assert.WithinRange(t, answered, before.Add(ttl-time.Microsecond), after.Add(ttl))
}

func TestCreateToken_Lifetime(t *testing.T) {
	tests := []struct {
		name, body string
		ttl        time.Duration
	}{
		{"default expiry", `{"name":"ci"}`, defaultTokenTTL},
		{"empty expires_in", `{"name":"ci","expires_in":""}`, defaultTokenTTL},
		{"empty body", "", defaultTokenTTL},
		{"only white space", " \t\r\n ", defaultTokenTTL},
		{"valid requested lifetime", `{"expires_in":"720h"}`, 720 * time.Hour},
		{"the maximum itself", `{"expires_in":"8760h"}`, maxTokenTTL},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireCreated(t, newTokenRig(t), tc.body, tc.ttl)
		})
	}
}

func TestCreateToken_NoDefaultExpiry(t *testing.T) {
	r := newTokenRig(t)
	r.config.UserTokenDefaultTTL, r.config.UserTokenMaxTTL = 0, 0

	requireCreated(t, r, `{"name":"ci"}`, 0)
}

func TestCreateToken_NoCap(t *testing.T) {
	r := newTokenRig(t)
	r.config.UserTokenMaxTTL = 0

	requireCreated(t, r, `{"expires_in":"87600h"}`, 87600*time.Hour)
}

func TestCreateToken_Rejected(t *testing.T) {
	tests := []struct {
		name, body string
		namesField bool
	}{
		{"not a duration", `{"expires_in":"abc"}`, true},
		{"zero", `{"expires_in":"0s"}`, true},
		{"negative", `{"expires_in":"-1h"}`, true},
		{"above the maximum", `{"expires_in":"8761h"}`, true},
		{"number", `{"expires_in":3600}`, true},
		{"boolean", `{"expires_in":true}`, true},
		{"null field", `{"name":"ci","expires_in":null}`, true},
		{"null body", `null`, false},
		{"unknown field", `{"expiresIn":"1h"}`, false},
		{"unknown field beside known ones", `{"name":"ci","scope":"x"}`, false},
		{"object", `{"expires_in":{}}`, true},
		{"truncated body", `{"expires_in":"1h"`, false},
		{"not JSON", `expires_in=1h`, false},
		{"not an object", `["1h"]`, false},
		{"data after the object", `{"name":"ci"},"expires_in":"1h"}`, false},
		{"wrong type of name", `{"name":1}`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newTokenRig(t)
			r.mockDB.On("CreateUserAPIToken", mock.Anything, mock.Anything, mock.Anything).Return("tok", "ppm", nil).Maybe()

			rec := r.createToken(tc.body)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			if tc.namesField {
				assert.Contains(t, rec.Body.String(), "expires_in")
			}
			r.mockDB.AssertNotCalled(t, "CreateUserAPIToken", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestCreateToken_BearerStays403(t *testing.T) {
	for name, body := range map[string]string{
		"with expires_in": `{"expires_in":"1h"}`,
		"empty body":      "",
		"unreadable body": `{`,
	} {
		t.Run(name, func(t *testing.T) {
			r := newTokenRig(t)
			token := "ppm_mint-attempt-token"
			r.mockDB.On("GetUserByAPIToken", database.HashToken(token)).
				Return(&database.UserRow{ID: "user-1", Role: "user"}, nil)
			req := httptest.NewRequest(http.MethodPost, "/auth/tokens", strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()

			r.server.GetRouter().ServeHTTP(rec, req)

			assert.Equal(t, http.StatusForbidden, rec.Code)
			r.mockDB.AssertNotCalled(t, "CreateUserAPIToken", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}
