package api

import (
    "encoding/json"
    "fmt"
    "net/http"
    "sort"
    "strings"
    "sync/atomic"
    "time"

    "uniproxy/cache"
)

func (r *Router) handlePing(w http.ResponseWriter, req *http.Request) {
    w.Write([]byte("pong"))
}

func (r *Router) handleOldStats(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    stats := map[string]interface{}{
        "file_count": r.cacheManager.Metadata.Count(),
        "total_size": r.cacheManager.Metadata.TotalSize(),
        "cache_dir":  r.cacheManager.Storage.Dir,
    }
    json.NewEncoder(w).Encode(stats)
}

func (r *Router) handleOldList(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    items := r.cacheManager.Metadata.List()
    type fileInfo struct {
        Name string `json:"name"`
        Size int64  `json:"size"`
    }
    files := make([]fileInfo, 0)
    for _, item := range items {
        files = append(files, fileInfo{
            Name: item.Hash + ".http",
            Size: item.Size,
        })
    }
    sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
    json.NewEncoder(w).Encode(files)
}

func (r *Router) handleOldClear(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    deleted, _ := r.cacheManager.Storage.Clear()
    r.cacheManager.Metadata.Clear()
    w.Write([]byte(fmt.Sprintf(`{"status":"ok","deleted":%d}`, deleted)))
}

func (r *Router) handleOldDelete(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    filename := req.URL.Query().Get("file")
    if filename == "" {
        http.Error(w, "missing 'file' parameter", http.StatusBadRequest)
        return
    }
    hash := strings.TrimSuffix(filename, ".http")
    if err := r.cacheManager.Storage.Delete(hash); err != nil {
        http.Error(w, "cannot delete file", http.StatusInternalServerError)
        return
    }
    r.cacheManager.Metadata.Delete(hash)
    w.Write([]byte(`{"status":"ok","deleted":"` + filename + `"}`))
}

func (r *Router) handleStats(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    stats := map[string]interface{}{
        "hit_count":   atomic.LoadInt64(&r.stats.HitCount),
        "miss_count":  atomic.LoadInt64(&r.stats.MissCount),
        "file_count":  r.cacheManager.Metadata.Count(),
        "total_size":  r.cacheManager.Metadata.TotalSize(),
        "uptime_sec":  int64(time.Since(r.startTime).Seconds()),
    }
    json.NewEncoder(w).Encode(stats)
}

func (r *Router) handleFiles(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    search := req.URL.Query().Get("search")
    filterType := req.URL.Query().Get("filter")
    sortField := req.URL.Query().Get("sort")
    order := req.URL.Query().Get("order")

    list := r.cacheManager.Metadata.Filter(search, filterType, sortField, order)
    if list == nil {
        list = make([]*cache.CacheFileInfo, 0)
    }
    json.NewEncoder(w).Encode(list)
}

func (r *Router) handleFileByHash(w http.ResponseWriter, req *http.Request) {
    hash := strings.TrimPrefix(req.URL.Path, "/__cache__/api/files/")
    if req.Method == http.MethodDelete {
        if err := r.cacheManager.Storage.Delete(hash); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        r.cacheManager.Metadata.Delete(hash)
        w.WriteHeader(http.StatusNoContent)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    info := r.cacheManager.Metadata.Get(hash)
    if info == nil {
        http.NotFound(w, req)
        return
    }
    json.NewEncoder(w).Encode(info)
}

func (r *Router) handleClear(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    deleted, _ := r.cacheManager.Storage.Clear()
    r.cacheManager.Metadata.Clear()
    w.Write([]byte(fmt.Sprintf(`{"status":"ok","deleted":%d}`, deleted)))
}

func (r *Router) handleConfig(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(r.cfg)
}

func (r *Router) handleDisks(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    // Заглушка
    w.Write([]byte(`[]`))
}
