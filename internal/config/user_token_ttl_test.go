package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateUserTokenTTL(t *testing.T) {
	const day = 24 * time.Hour
	tests := []struct {
		name     string
		def, max time.Duration
		ok       bool
	}{
		{"defaults", 90 * day, 365 * day, true},
		{"default equals max", day, day, true},
		{"no cap", day, 0, true},
		{"no cap, no default expiry", 0, 0, true},
		{"default zero with a cap", 0, day, false},
		{"default above max", 2 * day, day, false},
		{"negative default", -time.Hour, day, false},
		{"negative max", day, -time.Hour, false},
		{"negative default without cap", -time.Hour, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateUserTokenTTL(tc.def, tc.max)
			if tc.ok {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), "USER_TOKEN_DEFAULT_TTL")
			assert.Contains(t, err.Error(), "USER_TOKEN_MAX_TTL")
		})
	}
}

func TestLoadUserTokenTTL(t *testing.T) {
	// A nil value leaves the variable absent.
	load := func(t *testing.T, def, max *string) (*Config, error) {
		t.Helper()
		t.Setenv("PROVIDERS_FILE", "")
		for key, value := range map[string]*string{"USER_TOKEN_DEFAULT_TTL": def, "USER_TOKEN_MAX_TTL": max} {
			t.Setenv(key, "") // restores the caller's environment afterwards
			if value == nil {
				require.NoError(t, os.Unsetenv(key))
			} else {
				t.Setenv(key, *value)
			}
		}
		return Load()
	}
	set := func(s string) *string { return &s }

	t.Run("defaults", func(t *testing.T) {
		cfg, err := load(t, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, 2160*time.Hour, cfg.UserTokenDefaultTTL)
		assert.Equal(t, 8760*time.Hour, cfg.UserTokenMaxTTL)
	})
	t.Run("configured", func(t *testing.T) {
		cfg, err := load(t, set("0"), set("0"))
		require.NoError(t, err)
		assert.Zero(t, cfg.UserTokenDefaultTTL)
		assert.Zero(t, cfg.UserTokenMaxTTL)
	})
	t.Run("default zero with a cap", func(t *testing.T) {
		_, err := load(t, set("0"), set("8760h"))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "USER_TOKEN_DEFAULT_TTL")
		assert.Contains(t, err.Error(), "USER_TOKEN_MAX_TTL")
		assert.Contains(t, err.Error(), ".env")
		assert.NotContains(t, ValidateUserTokenTTL(0, time.Hour).Error(), ".env")
	})
	t.Run("explicitly empty default", func(t *testing.T) {
		_, err := load(t, set(""), nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "USER_TOKEN_DEFAULT_TTL")
	})
	t.Run("explicitly empty maximum", func(t *testing.T) {
		_, err := load(t, nil, set(""))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "USER_TOKEN_MAX_TTL")
	})
	t.Run("unparseable maximum", func(t *testing.T) {
		_, err := load(t, nil, set("soon"))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "USER_TOKEN_MAX_TTL")
	})
	t.Run("unparseable default", func(t *testing.T) {
		_, err := load(t, set("90d"), nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "USER_TOKEN_DEFAULT_TTL")
	})
}

func TestUserTokenTTLSettings(t *testing.T) {
	for _, key := range []string{"USER_TOKEN_DEFAULT_TTL", "USER_TOKEN_MAX_TTL"} {
		t.Setenv(key, "")
		def := FindSettingDef(key)
		require.NotNil(t, def, key)
		assert.Equal(t, SettingTypeDuration, def.Type)
		assert.Equal(t, CategoryServer, def.Category)

		cfg := &Config{}
		require.NoError(t, SetSettingValue(cfg, key, "48h"))
		assert.Equal(t, "48h0m0s", GetSettingValue(cfg, key))
		assert.Error(t, SetSettingValue(cfg, key, "soon"))
	}
}
