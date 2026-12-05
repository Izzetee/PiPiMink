package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const twoProviders = `[{"name":"a","type":"openai-compatible","base_url":"https://example.com","api_key_env":"A_KEY","timeout":"1m","models":[]},
{"name":"b","type":"openai-compatible","base_url":"https://example.org","api_key_env":"","timeout":"1m","models":[]}]`

func TestLoad_ProvidersFile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	file := filepath.Join(dir, "mounted.json")

	t.Run("set valid", func(t *testing.T) {
		require.NoError(t, os.WriteFile(file, []byte(twoProviders), 0644))
		t.Setenv("PROVIDERS_FILE", file)
		cfg, err := Load()
		require.NoError(t, err)
		require.Len(t, cfg.Providers, 2)
		assert.Equal(t, "a", cfg.Providers[0].Name)
		assert.Equal(t, "b", cfg.Providers[1].Name)
	})
	t.Run("set missing", func(t *testing.T) {
		t.Setenv("PROVIDERS_FILE", filepath.Join(dir, "missing.json"))
		_, err := Load()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "PROVIDERS_FILE")
	})
	t.Run("set invalid", func(t *testing.T) {
		require.NoError(t, os.WriteFile(file, []byte("not json"), 0644))
		t.Setenv("PROVIDERS_FILE", file)
		_, err := Load()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "PROVIDERS_FILE")
	})
	t.Run("unset missing", func(t *testing.T) {
		t.Setenv("PROVIDERS_FILE", "")
		cfg, err := Load()
		require.NoError(t, err)
		require.Len(t, cfg.Providers, 1)
		assert.Equal(t, "openai", cfg.Providers[0].Name)
	})
}

func TestSaveProviders_UsesResolvedPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	file := filepath.Join(t.TempDir(), "mounted.json")
	require.NoError(t, os.WriteFile(file, []byte("[]"), 0644))
	t.Setenv("PROVIDERS_FILE", file)

	require.NoError(t, SaveProviders(ProvidersPath(), []ProviderConfig{{Name: "x"}}))

	got, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(got), `"x"`)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestReadOnly(t *testing.T) {
	for v, want := range map[string]bool{"": false, "false": false, "0": false, "true": true, "1": true, "garbage": true} {
		t.Setenv("CONFIG_READONLY", v)
		assert.Equal(t, want, ReadOnly(), v)
	}
}

func TestWriteHelperRefusesInReadOnlyMode(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	path := filepath.Join(dir, "providers.json")
	require.NoError(t, os.WriteFile(path, []byte("[]"), 0644))
	t.Setenv("CONFIG_READONLY", "true")

	assert.ErrorIs(t, SaveProviders(path, []ProviderConfig{{Name: "x"}}), ErrConfigReadOnly)
	assert.ErrorIs(t, PatchDotEnv(map[string]string{"A": "1"}), ErrConfigReadOnly)
	assert.ErrorIs(t, RemoveDotEnvKey("A"), ErrConfigReadOnly)

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "[]", string(got))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

func TestValidateKeyName(t *testing.T) {
	for _, ok := range []string{"EXAMPLE_PROVIDER_API_KEY", "OPENAI_API_KEY", "K1"} {
		assert.NoError(t, ValidateKeyName(ok), ok)
	}
	rejected := []string{
		"", "my_key", "1KEY", "A=B", "A\nB", "A B",
		"DATABASE_URL", "ADMIN_API_KEY", "OAUTH_CLIENT_SECRET", "SESSION_SECRET", "PGSSLMODE", "PGPASSWORD",
		"KUBERNETES_SERVICE_HOST", "HOME", "HOSTNAME", "PATH", "CONFIG_READONLY", "PROVIDERS_FILE", "ENVIRONMENT",
		"LOG_LEVEL", "OPENAI_BASE_URL", "TAGGING_MAX_TOKENS", "ANTHROPIC_MAX_TOKENS",
		"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "SSL_CERT_FILE", "SSL_CERT_DIR", "GODEBUG", "GOMAXPROCS", "GOMEMLIMIT",
		"OTEL_EXPORTER_OTLP_ENDPOINT", "http_proxy",
	}
	for _, r := range rejected {
		assert.Error(t, ValidateKeyName(r), r)
	}
	for _, def := range Registry {
		assert.Error(t, ValidateKeyName(def.Key), def.Key)
	}
}

func TestValidateProviderKeyNames(t *testing.T) {
	assert.NoError(t, ValidateProviderKeyNames("", []ModelConfig{{Name: "m"}}))
	assert.Error(t, ValidateProviderKeyNames("DATABASE_URL", nil))
	assert.Error(t, ValidateProviderKeyNames("", []ModelConfig{{Name: "m", APIKeyEnv: "DATABASE_URL"}}))
}
