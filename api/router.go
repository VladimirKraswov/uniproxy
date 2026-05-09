package api

import (
	"net/http"
	"strings"
	"time"
	"uniproxy/cache"
	"uniproxy/config"
)

func NewRouter(cfg *config.Config, cacheManager *cache.Manager) *Router {
	return &Router{
		cfg:          cfg,
		cacheManager: cacheManager,
		startTime:    time.Now(),
	}
}

func (r *Router) handleServiceRoutes(w http.ResponseWriter, req *http.Request) {
	path := strings.TrimPrefix(req.URL.Path, r.cfg.BasePath)

	// CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if req.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch {
	case path == "/ping":
		r.handlePing(w, req)
	case path == "/api/stats" || path == "/stats":
		r.handleStats(w, req)
	case path == "/api/files" || path == "/list":
		r.handleList(w, req)
	case path == "/api/clear" || path == "/clear":
		if req.Method == http.MethodPost {
			r.handleClear(w, req)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	case strings.HasPrefix(path, "/api/files/"):
		r.handleFileByHash(w, req)
	case path == "/delete": // Old API
		if req.Method == http.MethodPost {
			r.handleOldDelete(w, req)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	case path == "/api/config" || path == "/config":
		r.handleConfig(w, req)
	case path == "/api/disks" || path == "/disks":
		r.handleDisks(w, req)
	case path == "/" || path == "":
		http.Redirect(w, req, r.cfg.BasePath + "/ui/", http.StatusMovedPermanently)
	case strings.HasPrefix(path, "/ui/"):
		// Will be handled by SPA in main.go via http.FileServer and embedding
		// But we need to handle it here if it's part of the Router
		http.NotFound(w, req)
	default:
		http.NotFound(w, req)
	}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.HandleProxy(w, req)
}
