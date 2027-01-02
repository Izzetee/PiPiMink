package server

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTTLRig(t *testing.T) (*rig, string) {
	t.Helper()
	r := newRig(t)
	envPath, _ := r.configSandbox()
	t.Setenv("USER_TOKEN_DEFAULT_TTL", "")
	t.Setenv("USER_TOKEN_MAX_TTL", "")
	r.config.UserTokenDefaultTTL = 2160 * time.Hour
	r.config.UserTokenMaxTTL = 8760 * time.Hour
	return r, envPath
}

func change(key string, value interface{}) map[string]interface{} {
	return map[string]interface{}{"key": key, "value": value}
}

func (r *rig) patchSettings(changes ...map[string]interface{}) int {
	return r.adminDo("PATCH", "/admin/settings", map[string]interface{}{"changes": changes}).Code
}

func TestSettingsPatchUserTokenTTLRejected(t *testing.T) {
	const def, max = "USER_TOKEN_DEFAULT_TTL", "USER_TOKEN_MAX_TTL"
	tests := []struct {
		name    string
		changes []map[string]interface{}
	}{
		{"default zero with a cap", []map[string]interface{}{change(def, "0")}},
		{"default above the maximum", []map[string]interface{}{change(def, "9000h")}},
		{"maximum below the running default", []map[string]interface{}{change(max, "24h")}},
		{"not a duration", []map[string]interface{}{change(max, "soon")}},
		{"negative", []map[string]interface{}{change(max, "-1h")}},
		{"empty", []map[string]interface{}{change(max, "")}},
		{"number", []map[string]interface{}{change(max, 0)}},
		{"boolean", []map[string]interface{}{change(def, true)}},
		{"null", []map[string]interface{}{change(def, nil)}},
		{"object", []map[string]interface{}{change(def, map[string]string{"a": "b"})}},
		{"duplicate key", []map[string]interface{}{change(def, "24h"), change(def, "48h")}},
		{"valid other key with an invalid lifetime", []map[string]interface{}{change("PORT", 9999), change(max, "soon")}},
		{"valid other key with a broken pair", []map[string]interface{}{change("PORT", 9999), change(def, "0")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, envPath := newTTLRig(t)

			assert.Equal(t, http.StatusBadRequest, r.patchSettings(tc.changes...))

			assert.Equal(t, "A=1\n", readFile(t, envPath))
			assert.Equal(t, 2160*time.Hour, r.config.UserTokenDefaultTTL)
			assert.Equal(t, 8760*time.Hour, r.config.UserTokenMaxTTL)
			assert.Equal(t, "8080", r.config.Port)
			body := r.adminDo("GET", "/admin/settings", nil).Body.String()
			assert.Contains(t, body, `"2160h0m0s"`)
			assert.Contains(t, body, `"8760h0m0s"`)
		})
	}
}

func TestSettingsPatchUserTokenTTLAccepted(t *testing.T) {
	t.Run("both values", func(t *testing.T) {
		r, envPath := newTTLRig(t)

		require.Equal(t, http.StatusOK, r.patchSettings(change("USER_TOKEN_MAX_TTL", "0"), change("USER_TOKEN_DEFAULT_TTL", "0")))

		assert.Zero(t, r.config.UserTokenMaxTTL)
		assert.Zero(t, r.config.UserTokenDefaultTTL)
		env := readFile(t, envPath)
		assert.Contains(t, env, "USER_TOKEN_MAX_TTL=0")
		assert.Contains(t, env, "USER_TOKEN_DEFAULT_TTL=0")
	})
	t.Run("one value against the running other", func(t *testing.T) {
		r, _ := newTTLRig(t)

		require.Equal(t, http.StatusOK, r.patchSettings(change("USER_TOKEN_DEFAULT_TTL", "24h")))

		assert.Equal(t, 24*time.Hour, r.config.UserTokenDefaultTTL)
		assert.Equal(t, 8760*time.Hour, r.config.UserTokenMaxTTL)
	})
}

// Two patches that are each valid alone but contradictory together: exactly one applies.
func TestSettingsPatchUserTokenTTLConcurrent(t *testing.T) {
	r, envPath := newTTLRig(t)
	for range 20 {
		require.NoError(t, os.WriteFile(envPath, []byte("A=1\n"), 0600))
		r.config.UserTokenDefaultTTL = 100 * time.Hour
		r.config.UserTokenMaxTTL = 1000 * time.Hour
		var defCode, maxCode int
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			defCode = r.patchSettings(change("USER_TOKEN_DEFAULT_TTL", "900h"))
		}()
		go func() {
			defer wg.Done()
			maxCode = r.patchSettings(change("USER_TOKEN_MAX_TTL", "500h"))
		}()
		wg.Wait()

		require.ElementsMatch(t, []int{http.StatusOK, http.StatusBadRequest}, []int{defCode, maxCode})
		env := readFile(t, envPath)
		if defCode == http.StatusOK {
			require.Equal(t, 900*time.Hour, r.config.UserTokenDefaultTTL)
			require.Equal(t, 1000*time.Hour, r.config.UserTokenMaxTTL)
			require.Contains(t, env, `USER_TOKEN_DEFAULT_TTL="900h"`)
			require.NotContains(t, env, "USER_TOKEN_MAX_TTL")
		} else {
			require.Equal(t, 100*time.Hour, r.config.UserTokenDefaultTTL)
			require.Equal(t, 500*time.Hour, r.config.UserTokenMaxTTL)
			require.Contains(t, env, `USER_TOKEN_MAX_TTL="500h"`)
			require.NotContains(t, env, "USER_TOKEN_DEFAULT_TTL")
		}
	}
}

// For go test -race: GET reads the pair while a PATCH writes it.
func TestSettingsGetDuringPatch(t *testing.T) {
	r, _ := newTTLRig(t)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 20 {
			assert.Equal(t, http.StatusOK, r.patchSettings(change("USER_TOKEN_DEFAULT_TTL", fmt.Sprintf("%dh", i+1))))
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			assert.Equal(t, http.StatusOK, r.adminDo("GET", "/admin/settings", nil).Code)
		}
	}()
	wg.Wait()
}
