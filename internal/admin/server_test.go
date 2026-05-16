package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"myvpn/internal/config"
	"myvpn/internal/session"
)

func TestHealthzPublicToggle(t *testing.T) {
	cfg := config.Config{Admin: config.AdminConfig{AllowPublicHealthz: true}}
	s, err := NewServer("./config.yaml", cfg, session.NewStore(time.Minute), time.Now())
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200 got %d", w.Code)
	}
}
