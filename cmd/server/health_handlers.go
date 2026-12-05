package server

import (
	"context"
	"log"
	"net/http"
	"time"
)

// readyzTimeout bounds the database ping of the readiness probe.
var readyzTimeout = 2 * time.Second

// handleHealthz is the liveness probe: no dependencies, constant body.
//
// @Summary      Liveness probe
// @Description  Returns 200 while the process is running. Does not touch the database or any provider.
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /healthz [get]
func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeProbe(w, http.StatusOK, `{"status":"ok"}`)
}

// handleReadyz is the readiness probe: 200 when the database answers a ping in time.
//
// @Summary      Readiness probe
// @Description  Returns 200 when the database answers a ping within 2 seconds, otherwise 503.
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      503  {object}  map[string]string
// @Router       /readyz [get]
func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyzTimeout)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		log.Printf("readiness probe failed: %v", err)
		writeProbe(w, http.StatusServiceUnavailable, `{"status":"unavailable"}`)
		return
	}
	writeProbe(w, http.StatusOK, `{"status":"ready"}`)
}

func writeProbe(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body))
}
