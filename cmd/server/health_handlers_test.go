package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"time"

	"github.com/Izzetee/pipimink/internal/config"

	"github.com/stretchr/testify/mock"
)

func (s *ServerTestSuite) probe(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req, err := http.NewRequest("GET", path, nil)
	s.Require().NoError(err)
	s.server.GetRouter().ServeHTTP(rec, req)
	return rec
}

func (s *ServerTestSuite) TestHealthz_AliveWithoutDatabase() {
	// no Ping expectation: a call would panic the mock
	rec := s.probe("/healthz")
	s.Equal(http.StatusOK, rec.Code)
	s.JSONEq(`{"status":"ok"}`, rec.Body.String())
}

func (s *ServerTestSuite) TestProbes_PublicWhenAuthRequired() {
	s.config.RequireAuthForChat = true
	s.config.OAuthIssuerURL = "http://localhost:9999"
	s.config.OAuthClientID = "id"
	s.config.OAuthClientSecret = "placeholder"
	s.mockDB.On("Ping", mock.Anything).Return(nil)
	for _, p := range []string{"/healthz", "/readyz"} {
		s.Equal(http.StatusOK, s.probe(p).Code, p)
	}
}

func (s *ServerTestSuite) TestProbes_OnlyExactPathPublic() {
	// mux has no route below the probe paths, so the router answers 404 before the
	// auth middleware runs; isPublicPath is the guard that keeps the paths non-public.
	for _, p := range []string{"/healthz/x", "/readyz/x", "/healthz/", "/readyz?x"} {
		s.False(isPublicPath(p), p)
	}
	for _, p := range []string{"/healthz/x", "/readyz/x"} {
		s.Equal(http.StatusNotFound, s.probe(p).Code, p)
	}
}

func (s *ServerTestSuite) TestReadyz_DatabaseUp() {
	s.mockDB.On("Ping", mock.Anything).Return(nil).Once()
	rec := s.probe("/readyz")
	s.Equal(http.StatusOK, rec.Code)
	s.JSONEq(`{"status":"ready"}`, rec.Body.String())
}

func (s *ServerTestSuite) TestReadyz_DatabaseDownRevealsNothing() {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	s.mockDB.On("Ping", mock.Anything).Return(errors.New("dial dbhost-marker:5432 refused")).Once()

	rec := s.probe("/readyz")
	s.Equal(http.StatusServiceUnavailable, rec.Code)
	s.Equal(`{"status":"unavailable"}`, rec.Body.String())
	s.Contains(logs.String(), "dbhost-marker")
}

func (s *ServerTestSuite) TestReadyz_SlowDatabaseTimesOut() {
	old := readyzTimeout
	readyzTimeout = 50 * time.Millisecond
	defer func() { readyzTimeout = old }()
	s.mockDB.On("Ping", mock.Anything).Run(func(args mock.Arguments) {
		<-args.Get(0).(context.Context).Done()
	}).Return(context.DeadlineExceeded).Once()

	rec := s.probe("/readyz")
	s.Equal(http.StatusServiceUnavailable, rec.Code)
	s.Equal(`{"status":"unavailable"}`, rec.Body.String())
}

func (s *ServerTestSuite) TestProbes_NotInAccessLog() {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	s.mockDB.On("Ping", mock.Anything).Return(nil).Once()

	s.probe("/healthz")
	s.probe("/readyz")
	s.NotContains(logs.String(), "/healthz")
	s.NotContains(logs.String(), "/readyz")
}

// "Mode cannot be set": an in-place .env write whose chmod fails answers 500 and changes nothing.
func (s *ServerTestSuite) TestSetApiKey_ModeCannotBeSet() {
	dir := s.T().TempDir()
	s.T().Chdir(dir)
	envPath := filepath.Join(dir, ".env")
	s.Require().NoError(os.WriteFile(envPath, []byte("A=1\n"), 0644))
	restore := config.SetChmodForTest(func(string, os.FileMode) error { return fmt.Errorf("denied: %w", fs.ErrPermission) })
	defer restore()
	const name = "PPM_TEST_HARDENING_KEY"
	_ = os.Unsetenv(name)

	body, _ := json.Marshal(map[string]string{"value": "placeholder"})
	req, _ := http.NewRequest("PUT", "/admin/api-keys/"+name, bytes.NewBuffer(body))
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusInternalServerError, s.recorder.Code)
	got, _ := os.ReadFile(envPath)
	s.Equal("A=1\n", string(got))
	s.Empty(os.Getenv(name))
}
