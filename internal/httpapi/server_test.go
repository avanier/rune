package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"

	"github.com/avanier/rune/internal/config"
	"github.com/avanier/rune/internal/exporter"
)

func TestHealthzAndReadyz(t *testing.T) {
	exp := exporter.New(config.Config{
		Collectors: []string{"system"},
	}, nil, zerolog.Nop(), exporter.BuildInfo{})
	api := New(exp, zerolog.Nop())

	rec := httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz=%d", rec.Code)
	}

	rec = httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz=%d", rec.Code)
	}
}
