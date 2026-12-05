package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/Izzetee/pipimink/internal/config"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/mock"
)

const readOnlyText = "configuration is read-only (CONFIG_READONLY=true)"

// configSandbox chdirs into a temp dir holding .env and a providers file (PROVIDERS_FILE)
// and returns both paths.
func (s *ServerTestSuite) configSandbox() (envPath, providersPath string) {
	dir := s.T().TempDir()
	s.T().Chdir(dir)
	envPath = filepath.Join(dir, ".env")
	providersPath = filepath.Join(dir, "providers.json")
	s.Require().NoError(os.WriteFile(envPath, []byte("A=1\n"), 0600))
	s.Require().NoError(os.WriteFile(providersPath, []byte("[]\n"), 0644))
	s.T().Setenv("PROVIDERS_FILE", providersPath)
	s.mockLLM.On("SetProviders", mock.Anything).Return().Maybe()
	return envPath, providersPath
}

func (s *ServerTestSuite) adminDo(method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		s.Require().NoError(json.NewEncoder(&buf).Encode(body))
	}
	req, err := http.NewRequest(method, path, &buf)
	s.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-admin-key")
	rec := httptest.NewRecorder()
	s.server.GetRouter().ServeHTTP(rec, req)
	return rec
}

func (s *ServerTestSuite) readFile(path string) string {
	b, err := os.ReadFile(path)
	s.Require().NoError(err)
	return string(b)
}

func (s *ServerTestSuite) TestReadOnly_SettingsPatchRejected() {
	envPath, _ := s.configSandbox()
	s.T().Setenv("CONFIG_READONLY", "true")
	before := s.config.Port

	rec := s.adminDo("PATCH", "/admin/settings", map[string]interface{}{
		"changes": []map[string]interface{}{{"key": "PORT", "value": 9999}},
	})

	s.Equal(http.StatusConflict, rec.Code)
	s.Equal(readOnlyText, strings.TrimSpace(rec.Body.String()))
	s.Equal(before, s.config.Port)
	s.Equal("A=1\n", s.readFile(envPath))
}

// Every non-GET route under the configuration prefixes must answer 409 in read-only mode,
// so a new write route without requireWritableConfig fails this test.
func (s *ServerTestSuite) TestReadOnly_EveryConfigRouteRejected() {
	envPath, providersPath := s.configSandbox()
	s.T().Setenv("CONFIG_READONLY", "true")
	s.server.config.Providers = []config.ProviderConfig{{Name: "x", Type: "openai-compatible", BaseURL: "https://example.com", Enabled: true}}
	providersBefore := append([]config.ProviderConfig(nil), s.server.config.Providers...)

	type route struct{ method, path string }
	var routes []route
	err := s.server.GetRouter().Walk(func(r *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		path, perr := r.GetPathTemplate()
		if perr != nil {
			return nil
		}
		methods, merr := r.GetMethods()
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
	s.Require().NoError(err)
	s.Len(routes, 8, "route list changed: guard the new write route with requireWritableConfig")

	for _, rt := range routes {
		concrete := strings.NewReplacer("{name}", "x", "{envVarName}", "EXAMPLE_KEY").Replace(rt.path)
		rec := s.adminDo(rt.method, concrete, map[string]interface{}{"value": "v", "changes": []int{}})
		s.Equal(http.StatusConflict, rec.Code, rt.method+" "+rt.path)
		s.Equal(readOnlyText, strings.TrimSpace(rec.Body.String()), rt.method+" "+rt.path)
	}
	s.Equal("A=1\n", s.readFile(envPath))
	s.Equal("[]\n", s.readFile(providersPath))
	s.Equal(providersBefore, s.server.config.Providers)
}

func (s *ServerTestSuite) TestReadOnly_ReadsKeepWorking() {
	s.configSandbox()
	s.T().Setenv("CONFIG_READONLY", "true")
	s.T().Setenv("PPM_TEST_RO_KEY", "0123456789abcdefghijklmnopqrstuvwxyz0123")
	s.server.config.Providers = []config.ProviderConfig{{Name: "x", APIKeyEnv: "PPM_TEST_RO_KEY"}}

	for _, path := range []string{"/admin/settings", "/providers", "/admin/api-keys"} {
		rec := s.adminDo("GET", path, nil)
		s.Equal(http.StatusOK, rec.Code, path)
		s.NotContains(rec.Body.String(), "0123456789abcdefghij")
	}
}

func (s *ServerTestSuite) TestReadOnly_DatabaseBackedChangeUnaffected() {
	s.configSandbox()
	s.T().Setenv("CONFIG_READONLY", "true")

	rec := s.adminDo("PATCH", "/models/some-model/enable", map[string]interface{}{"source": "x", "enabled": true})

	s.Equal(http.StatusOK, rec.Code)
}

func (s *ServerTestSuite) TestApiKeys_EnvironmentOnlyStart() {
	dir := s.T().TempDir()
	s.T().Chdir(dir) // no .env
	value := strings.Repeat("k", 40)
	s.T().Setenv("PPM_TEST_ENV_ONLY_KEY", value)
	s.mockLLM.On("SetProviders", mock.Anything).Return().Maybe()
	s.server.config.Providers = []config.ProviderConfig{{Name: "x", APIKeyEnv: "PPM_TEST_ENV_ONLY_KEY"}}
	config.ResolveProviderKeys(&s.server.config.Providers[0])

	rec := s.adminDo("GET", "/admin/api-keys", nil)

	s.Equal(http.StatusOK, rec.Code)
	s.Equal(value, s.server.config.Providers[0].APIKey)
	var keys []apiKeyResponse
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &keys))
	s.Require().Len(keys, 1)
	s.NotEmpty(keys[0].MaskedValue)
	s.NotContains(rec.Body.String(), value)
}

func (s *ServerTestSuite) TestApiKeys_RejectedNames() {
	envPath, _ := s.configSandbox()
	s.T().Setenv("DATABASE_URL", "placeholder-before")
	for _, name := range []string{"DATABASE_URL", "OAUTH_CLIENT_SECRET", "ADMIN_API_KEY", "PGSSLMODE", "my_key", "A%3DB", "A%0AB"} {
		for _, method := range []string{"PUT", "DELETE"} {
			rec := s.adminDo(method, "/admin/api-keys/"+name, map[string]string{"value": "v"})
			s.Equal(http.StatusBadRequest, rec.Code, method+" "+name)
		}
	}
	s.Equal("A=1\n", s.readFile(envPath))
	s.Equal("placeholder-before", os.Getenv("DATABASE_URL"))
}

func (s *ServerTestSuite) TestApiKeys_AcceptedName() {
	s.configSandbox()
	s.T().Setenv("EXAMPLE_PROVIDER_API_KEY", "")

	rec := s.adminDo("PUT", "/admin/api-keys/EXAMPLE_PROVIDER_API_KEY", map[string]string{"value": "placeholder"})

	s.Equal(http.StatusOK, rec.Code)
}

func (s *ServerTestSuite) TestProviders_ReservedKeyNamesRejected() {
	_, providersPath := s.configSandbox()
	s.server.config.Providers = []config.ProviderConfig{{Name: "x", Type: "openai-compatible", BaseURL: "https://example.com", Enabled: true}}
	before := append([]config.ProviderConfig(nil), s.server.config.Providers...)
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
		rec := s.adminDo(c.method, c.path, c.body)
		s.Equal(http.StatusBadRequest, rec.Code, c.method+" "+c.path)
	}
	s.Equal("[]\n", s.readFile(providersPath))
	s.Equal(before, s.server.config.Providers)
}

func (s *ServerTestSuite) TestProviders_KeylessProvider() {
	_, providersPath := s.configSandbox()

	rec := s.adminDo("POST", "/providers", map[string]interface{}{
		"name": "local", "type": "openai-compatible", "base_url": "http://localhost:11434", "api_key_env": "", "enabled": true,
	})
	s.Equal(http.StatusCreated, rec.Code)

	rec = s.adminDo("PUT", "/providers/local", map[string]interface{}{"api_key_env": "", "enabled": true})
	s.Equal(http.StatusOK, rec.Code)

	var saved []config.ProviderConfig
	s.Require().NoError(json.Unmarshal([]byte(s.readFile(providersPath)), &saved))
	s.Require().Len(saved, 1)
	s.Equal("local", saved[0].Name)
	s.Empty(saved[0].APIKeyEnv)
}

func (s *ServerTestSuite) TestMaskValue() {
	s.Equal("••••••••••••••", maskValue(strings.Repeat("a", 12)))
	long := "0123456789abcdefghijklmnopqrstuvwxyzWXYZ"
	masked := maskValue(long)
	s.True(strings.HasSuffix(masked, "WXYZ"))
	s.NotContains(masked, "0123")
	s.NotContains(masked, "xyz")
}
