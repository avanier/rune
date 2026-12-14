package httpapi

import (
	"net/http"

	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/exporter"
)

// Server serves metrics and health endpoints.
type Server struct {
	exp    *exporter.Exporter
	logger zerolog.Logger
	mux    *http.ServeMux
}

// New creates the HTTP API.
func New(exp *exporter.Exporter, logger zerolog.Logger) *Server {
	s := &Server{exp: exp, logger: logger, mux: http.NewServeMux()}
	s.mux.Handle("GET /metrics", exp.MetricsHandler())
	s.mux.HandleFunc("GET /healthz", s.handleHealthz)
	s.mux.HandleFunc("GET /readyz", s.handleReadyz)
	return s
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) handleReadyz(w http.ResponseWriter, _ *http.Request) {
	if !s.exp.Ready() {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
