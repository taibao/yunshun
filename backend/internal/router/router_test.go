package router

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/config"
	"yunshu/backend/internal/security/jwt"
)

func newTestRouter() *gin.Engine {
	cfg := &config.Config{
		App: config.AppConfig{Name: "yunshu-test", Env: "test", Port: 8080},
		JWT: config.JWTConfig{
			Issuer:         "yunshu-test",
			AccessSecret:   "test-access-secret",
			RefreshSecret:  "test-refresh-secret",
			AccessTTLHours: 2,
			RefreshTTLDays: 7,
		},
	}
	return New(Deps{
		Config: cfg,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		JWT:    jwt.NewManager(cfg.JWT),
	})
}

func TestHealthz(t *testing.T) {
	r := newTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if body := w.Body.String(); body == "" {
		t.Fatal("expected non-empty body")
	}
}

func TestProtectedRouteRejectsMissingToken(t *testing.T) {
	r := newTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/portal/_scaffold/ping", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}
