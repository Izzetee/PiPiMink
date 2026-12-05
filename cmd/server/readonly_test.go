package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Izzetee/pipimink/internal/config"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const readOnlyText = "configuration is read-only (CONFIG_READONLY=true)"

// These tests are plain functions (not ServerTestSuite methods) so they also run under
// `go test -short`; they use mocks only and need no database.
type rig struct {
	t       *testing.T
	server  *Server
	config  *config.Config
	mockDB  *MockDB
	mockLLM *MockLLMClient
}

func newRig(t *testing.T) *rig {
	t.Helper()
	cfg := &config.Config{AdminAPIKey: "test-admin-key", Port: "8080"}
	db := new(MockDB)
	llm := new(MockLLMClient)
	llm.On("IsLocalServerUsingMLX").Return(false).Maybe()
	llm.On("SetProviders", mock.Anything).Return().Maybe()
	db.On("GetAllBenchmarkScores").Return(map[string]map[string]float64{}, nil).Maybe()
	db.On("GetAllModelLatencies").Return(map[string]int64{}, nil).Maybe()
	db.On("EnableModel", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	return &rig{t: t, server: NewServer(cfg, db, llm), config: cfg, mockDB: db, mockLLM: llm}
}

// configSandbox chdirs into a temp dir holding .env and a providers file (PROVIDERS_FILE)
// and returns both paths.
func (r *rig) configSandbox() (envPath, providersPath string) {
	dir := r.t.TempDir()
	r.t.Chdir(dir)
	envPath = filepath.Join(dir, ".env")
	providersPath = filepath.Join(dir, "providers.json")
	require.NoError(r.t, os.WriteFile(envPath, []byte("A=1\n"), 0600))
	require.NoError(r.t, os.WriteFile(providersPath, []byte("[]\n"), 0644))
	r.t.Setenv("PROVIDERS_FILE", providersPath)
	return envPath, providersPath
}

func (r *rig) adminDo(method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		require.NoError(r.t, json.NewEncoder(&buf).Encode(body))
	}
	req, err := http.NewRequest(method, path, &buf)
	require.NoError(r.t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-admin-key")
	rec := httptest.NewRecorder()
	r.server.GetRouter().ServeHTTP(rec, req)
	return rec
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

func TestReadOnly_SettingsPatchRejected(t *testing.T) {
	r := newRig(t)
	envPath, _ := r.configSandbox()
	t.Setenv("CONFIG_READONLY", "true")
	before := r.config.Port

	rec := r.adminDo("PATCH", "/admin/settings", map[string]interface{}{
		"changes": []map[string]interface{}{{"key": "PORT", "value": 9999}},
	})

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Equal(t, readOnlyText, strings.TrimSpace(rec.Body.String()))
	assert.Equal(t, before, r.config.Port)
	assert.Equal(t, "A=1\n", readFile(t, envPath))
}

// Every non-GET route under the configuration prefixes must answer 409 in read-only mode,
// so a new write route without requireWritableConfig fails this test.
func TestReadOnly_EveryConfigRouteRejected(t *testing.T) {
	r := newRig(t)
	envPath, providersPath := r.configSandbox()
	t.Setenv("CONFIG_READONLY", "true")
	r.server.config.Providers = []config.ProviderConfig{{Name: "x", Type: "openai-compatible", BaseURL: "https://example.com", Enabled: true}}
	providersBefore := append([]config.ProviderConfig(nil), r.server.config.Providers...)

	type route struct{ method, path string }
	var routes []route
	err := r.server.GetRouter().Walk(func(rt *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		path, perr := rt.GetPathTemplate()
		if perr != nil {
			return nil
		}
		methods, merr := rt.GetMethods()
		if merr != nil {
			return nil
		}
		if !(strings.HasPrefix(path, "/admin/settings") || strings.HasPrefix(path, "/admin/api-keys") || strings.HasPrefix(path, "/providers")) {
			return nil
		}
		for _, m := range methods {
			if m == "GET" || (m == "POST" && path == "/providers/{name}/test") {
				continue
			}
			routes = append(routes, route{m, path})
		}
		return nil
	})
	require.NoError(t, err)
	assert.Len(t, routes, 8, "route list changed: guard the new write route with requireWritableConfig")

	for _, rt := range routes {
		concrete := strings.NewReplacer("{name}", "x", "{envVarName}", "EXAMPLE_KEY").Replace(rt.path)
		rec := r.adminDo(rt.method, concrete, map[string]interface{}{"value": "v", "changes": []int{}})
		assert.Equal(t, http.StatusConflict, rec.Code, rt.method+" "+rt.path)
		assert.Equal(t, readOnlyText, strings.TrimSpace(rec.Body.String()), rt.method+" "+rt.path)
	}
	assert.Equal(t, "A=1\n", readFile(t, envPath))
	assert.Equal(t, "[]\n", readFile(t, providersPath))
	assert.Equal(t, providersBefore, r.server.config.Providers)
}

func TestReadOnly_ReadsKeepWorking(t *testing.T) {
	r := newRig(t)
	r.configSandbox()
	t.Setenv("CONFIG_READONLY", "true")
	t.Setenv("PPM_TEST_RO_KEY", "0123456789abcdefghijklmnopqrstuvwxyz0123")
	r.server.config.Providers = []config.ProviderConfig{{Name: "x", APIKeyEnv: "PPM_TEST_RO_KEY"}}

	for _, path := range []string{"/admin/settings", "/providers", "/admin/api-keys"} {
		rec := r.adminDo("GET", path, nil)
		assert.Equal(t, http.StatusOK, rec.Code, path)
		assert.NotContains(t, rec.Body.String(), "0123456789abcdefghij")
	}
}

func TestReadOnly_DatabaseBackedChangeUnaffected(t *testing.T) {
	r := newRig(t)
	r.configSandbox()
	t.Setenv("CONFIG_READONLY", "true")

	rec := r.adminDo("PATCH", "/models/some-model/enable", map[string]interface{}{"source": "x", "enabled": true})

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestApiKeys_EnvironmentOnlyStart(t *testing.T) {
	r := newRig(t)
	t.Chdir(t.TempDir()) // no .env
	value := strings.Repeat("k", 40)
	t.Setenv("PPM_TEST_ENV_ONLY_KEY", value)
	r.server.config.Providers = []config.ProviderConfig{{Name: "x", APIKeyEnv: "PPM_TEST_ENV_ONLY_KEY"}}
	config.ResolveProviderKeys(&r.server.config.Providers[0])

	rec := r.adminDo("GET", "/admin/api-keys", nil)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, value, r.server.config.Providers[0].APIKey)
	var keys []apiKeyResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &keys))
	require.Len(t, keys, 1)
	assert.NotEmpty(t, keys[0].MaskedValue)
	assert.NotContains(t, rec.Body.String(), value)
}

func TestApiKeys_RejectedNames(t *testing.T) {
	r := newRig(t)
	envPath, _ := r.configSandbox()
	t.Setenv("DATABASE_URL", "placeholder-before")
	for _, name := range []string{"DATABASE_URL", "OAUTH_CLIENT_SECRET", "ADMIN_API_KEY", "PGSSLMODE", "HTTPS_PROXY", "OTEL_SERVICE_NAME", "my_key", "A%3DB", "A%0AB"} {
		for _, method := range []string{"PUT", "DELETE"} {
			rec := r.adminDo(method, "/admin/api-keys/"+name, map[string]string{"value": "v"})
			assert.Equal(t, http.StatusBadRequest, rec.Code, method+" "+name)
		}
	}
	assert.Equal(t, "A=1\n", readFile(t, envPath))
	assert.Equal(t, "placeholder-before", os.Getenv("DATABASE_URL"))
}

func TestApiKeys_AcceptedName(t *testing.T) {
	r := newRig(t)
	r.configSandbox()
	t.Setenv("EXAMPLE_PROVIDER_API_KEY", "")

	rec := r.adminDo("PUT", "/admin/api-keys/EXAMPLE_PROVIDER_API_KEY", map[string]string{"value": "placeholder"})

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestProviders_ReservedKeyNamesRejected(t *testing.T) {
	r := newRig(t)
	_, providersPath := r.configSandbox()
	r.server.config.Providers = []config.ProviderConfig{{Name: "x", Type: "openai-compatible", BaseURL: "https://example.com", Enabled: true}}
	before := append([]config.ProviderConfig(nil), r.server.config.Providers...)
	base := map[string]interface{}{"name": "new", "type": "openai-compatible", "base_url": "https://example.com"}
	withKey := func(k string, v interface{}) map[string]interface{} {
		m := map[string]interface{}{}
		for a, b := range base {
			m[a] = b
		}
		m[k] = v
		return m
	}
	badMC := []map[string]string{{"name": "m", "api_key_env": "DATABASE_URL"}}

	cases := []struct {
		method, path string
		body         interface{}
	}{
		{"POST", "/providers", withKey("api_key_env", "DATABASE_URL")},
		{"POST", "/providers", withKey("model_configs", badMC)},
		{"PUT", "/providers/x", map[string]interface{}{"api_key_env": "PGPASSWORD"}},
		{"PUT", "/providers/x/model-configs", map[string]interface{}{"model_configs": badMC}},
	}
	for _, c := range cases {
		rec := r.adminDo(c.method, c.path, c.body)
		assert.Equal(t, http.StatusBadRequest, rec.Code, c.method+" "+c.path)
	}
	assert.Equal(t, "[]\n", readFile(t, providersPath))
	assert.Equal(t, before, r.server.config.Providers)
}

func TestProviders_KeylessProvider(t *testing.T) {
	r := newRig(t)
	_, providersPath := r.configSandbox()

	rec := r.adminDo("POST", "/providers", map[string]interface{}{
		"name": "local", "type": "openai-compatible", "base_url": "http://localhost:11434", "api_key_env": "", "enabled": true,
	})
	assert.Equal(t, http.StatusCreated, rec.Code)

	rec = r.adminDo("PUT", "/providers/local", map[string]interface{}{"api_key_env": "", "enabled": true})
	assert.Equal(t, http.StatusOK, rec.Code)

	var saved []config.ProviderConfig
	require.NoError(t, json.Unmarshal([]byte(readFile(t, providersPath)), &saved))
	require.Len(t, saved, 1)
	assert.Equal(t, "local", saved[0].Name)
	assert.Empty(t, saved[0].APIKeyEnv)
}

func TestMaskValue(t *testing.T) {
	assert.Equal(t, "••••••••••••••", maskValue(strings.Repeat("a", 12)))
	long := "0123456789abcdefghijklmnopqrstuvwxyzWXYZ"
	masked := maskValue(long)
	assert.True(t, strings.HasSuffix(masked, "WXYZ"))
	assert.NotContains(t, masked, "0123")
	assert.NotContains(t, masked, "xyz")
}

func TestMaskDatabaseURL(t *testing.T) {
	assert.Equal(t, "postgres://u:****@localhost:5432/app?sslmode=require",
		maskDatabaseURL("postgres://u:s3cret%2A@localhost:5432/app?sslmode=require"))
	assert.Equal(t, "postgres://u@localhost/app", maskDatabaseURL("postgres://u@localhost/app"))
	assert.Equal(t, "postgres://localhost/app?password=****&sslmode=require",
		maskDatabaseURL("postgres://localhost/app?password=s3cret&sslmode=require"))
	assert.Equal(t, "****", maskDatabaseURL("host=db password=s3cret dbname=app"))
	assert.Equal(t, "", maskDatabaseURL(""))
}

func TestSettingsMaskDatabaseURLPassword(t *testing.T) {
	r := newRig(t)
	r.config.DatabaseURL = "postgres://u:s3cretvalue@localhost:5432/app?sslmode=require"

	rec := r.adminDo("GET", "/admin/settings", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "s3cretvalue")
	assert.Contains(t, rec.Body.String(), "postgres://u:****@localhost:5432/app?sslmode=require")
}

func TestSettingsPatchRejectsMaskedDatabaseURL(t *testing.T) {
	r := newRig(t)
	envPath, _ := r.configSandbox()

	rec := r.adminDo("PATCH", "/admin/settings", map[string]interface{}{
		"changes": []map[string]interface{}{{"key": "DATABASE_URL", "value": "postgres://u:****@db:5432/app?sslmode=require"}},
	})

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "A=1\n", readFile(t, envPath))
}
