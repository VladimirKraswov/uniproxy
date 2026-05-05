package api

import (
    "io/fs"
    "net/http"
    "time"

    "uniproxy/cache"
    "uniproxy/config"
)

// Stats содержит глобальную статистику
type Stats struct {
    HitCount   int64
    MissCount  int64
}

type Router struct {
    mux          *http.ServeMux
    cfg          *config.Config
    cacheManager *cache.Manager
    stats        *Stats
    startTime    time.Time
    httpClient   *http.Client
}

func NewRouter(cfg *config.Config, cacheManager *cache.Manager, startTime time.Time) *Router {
    r := &Router{
        mux:          http.NewServeMux(),
        cfg:          cfg,
        cacheManager: cacheManager,
        stats:        &Stats{},
        startTime:    startTime,
        httpClient: &http.Client{
            CheckRedirect: func(req *http.Request, via []*http.Request) error {
                return http.ErrUseLastResponse // не следуем редиректам
            },
            Transport: &http.Transport{
                MaxIdleConns:        100,
                IdleConnTimeout:     90 * time.Second,
                MaxIdleConnsPerHost: 10,
            },
        },
    }
    r.registerRoutes()
    return r
}

func (r *Router) registerRoutes() {
    // Старые эндпоинты (обратная совместимость)
    r.mux.HandleFunc("/__cache__/ping", r.handlePing)
    r.mux.HandleFunc("/__cache__/stats", r.handleOldStats)
    r.mux.HandleFunc("/__cache__/list", r.handleOldList)
    r.mux.HandleFunc("/__cache__/clear", r.handleOldClear)
    r.mux.HandleFunc("/__cache__/delete", r.handleOldDelete)

    // Новые API эндпоинты
    r.mux.HandleFunc("/__cache__/api/stats", r.handleStats)
    r.mux.HandleFunc("/__cache__/api/files", r.handleFiles)
    r.mux.HandleFunc("/__cache__/api/files/", r.handleFileByHash)
    r.mux.HandleFunc("/__cache__/api/clear", r.handleClear)
    r.mux.HandleFunc("/__cache__/api/config", r.handleConfig)
    r.mux.HandleFunc("/__cache__/api/disks", r.handleDisks)

    // Прокси-обработчик (для всех остальных путей)
    r.mux.HandleFunc("/", r.handleProxy)
}

func (r *Router) HandleWebUI(webDir fs.FS) {
    r.mux.Handle("/__cache__/ui/", http.StripPrefix("/__cache__/ui/",
        http.FileServer(http.FS(webDir))))
    r.mux.HandleFunc("/__cache__/", func(w http.ResponseWriter, req *http.Request) {
        if req.URL.Path == "/__cache__/" {
            http.Redirect(w, req, "/__cache__/ui/", http.StatusFound)
        }
    })
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
    // CORS middleware
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

    if req.Method == http.MethodOptions {
        w.WriteHeader(http.StatusOK)
        return
    }

    r.mux.ServeHTTP(w, req)
}
