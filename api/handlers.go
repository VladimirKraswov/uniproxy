package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"uniproxy/cache"
	"uniproxy/config"
)

type Router struct {
	cfg          *config.Config
	cacheManager *cache.Manager
	startTime    time.Time
}

func (r *Router) handlePing(w http.ResponseWriter, req *http.Request) {
	w.Write([]byte("pong"))
}

func (r *Router) handleStats(w http.ResponseWriter, req *http.Request) {
	stats := map[string]interface{}{
		"file_count":  r.cacheManager.Metadata.Count(),
		"total_size":  r.cacheManager.Metadata.TotalSize(),
		"cache_dir":   r.cfg.CacheDir,
		"uptime_sec": int64(time.Since(r.startTime).Seconds()),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (r *Router) handleList(w http.ResponseWriter, req *http.Request) {
	search := req.URL.Query().Get("search")
	filterType := req.URL.Query().Get("type")
	sortField := req.URL.Query().Get("sort")
	order := req.URL.Query().Get("order")

	files := r.cacheManager.Metadata.Filter(search, filterType, sortField, order)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}

func (r *Router) handleClear(w http.ResponseWriter, req *http.Request) {
	deleted, err := r.cacheManager.Storage.Clear()
	r.cacheManager.Metadata.Clear()

	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "error",
			"error":   err.Error(),
			"deleted": deleted,
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"deleted": deleted,
	})
}

func (r *Router) handleFileByHash(w http.ResponseWriter, req *http.Request) {
	hash := filepath.Base(req.URL.Path)
	if req.Method == http.MethodDelete {
		err := r.cacheManager.Storage.Delete(hash)
		if err != nil {
			if os.IsNotExist(err) {
				http.Error(w, "file not found", http.StatusNotFound)
			} else {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		r.cacheManager.Metadata.Delete(hash)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}

	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// GET file (optional)
	info := r.cacheManager.Metadata.Get(hash)
	if info == nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	path, _ := r.cacheManager.Storage.Path(hash)
	http.ServeFile(w, req, path)
}

func (r *Router) handleConfig(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(r.cfg)
}

func (r *Router) handleDisks(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if runtime.GOOS == "windows" {
		json.NewEncoder(w).Encode(map[string]string{"error": "not implemented for this OS"})
		return
	}

	var stat syscall.Statfs_t
	err := syscall.Statfs(r.cfg.CacheDir, &stat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bfree * uint64(stat.Bsize)
	used := total - free

	json.NewEncoder(w).Encode(map[string]uint64{
		"total": total,
		"used":  used,
		"free":  free,
	})
}

// Support for old endpoints from test script
func (r *Router) handleOldDelete(w http.ResponseWriter, req *http.Request) {
	filename := req.URL.Query().Get("file")
	if filename == "" {
		http.Error(w, "missing 'file' parameter", http.StatusBadRequest)
		return
	}
	hash := strings.TrimSuffix(filename, ".http")
	err := r.cacheManager.Storage.Delete(hash)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	r.cacheManager.Metadata.Delete(hash)
	w.Write([]byte(`{"status":"ok","deleted":"` + filename + `"}`))
}
