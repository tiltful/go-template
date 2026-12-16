package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tiltful/go-template/internal/config"
	"go.uber.org/zap"
)

func TestRouterEndpoints(t *testing.T) {
	cfg := config.Config{
		Environment: "test",
		HTTP:        config.HTTPConfig{Host: "127.0.0.1", Port: 3000, ReadTimeout: time.Second, WriteTimeout: time.Second, IdleTimeout: time.Second},
	}
	router := NewRouter(cfg, zap.NewNop())
	for _, path := range []string{"/healthz", "/readyz", "/api/v1/hello"} {
		t.Run(path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
		})
	}
}
