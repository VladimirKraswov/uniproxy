package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"uniproxy/cache"
	"uniproxy/config"
)

func TestRouter_CORS(t *testing.T) {
	cfg := &config.Config{BasePath: "/__cache__"}
	cm := cache.NewManager("test_cache", 0)
	r := NewRouter(cfg, cm)

	req := httptest.NewRequest("OPTIONS", "/__cache__/api/stats", nil)
	w := httptest.NewRecorder()

	r.HandleProxy(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("Expected CORS header")
	}
}
