package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The Swagger UI must keep serving after the move to http-swagger v2.
func TestSwaggerUIServes(t *testing.T) {
	r := newRig(t)
	// httptest.NewRequest sets RequestURI, which the handler reads (as a real server request has it).
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.server.GetRouter().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, strings.Contains(rec.Body.String(), "swagger-ui"))
}
