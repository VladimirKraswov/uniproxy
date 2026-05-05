package main

import (
    "embed"
    "fmt"
    "io/fs"
    "net/http"
    "os"
    "time"

    "uniproxy/api"
    "uniproxy/cache"
    "uniproxy/config"
)

//go:embed webui/dist/*
var webAssets embed.FS

var startTime time.Time

func main() {
    startTime = time.Now()

    // Загрузка конфигурации
    configPath := "config.json"
    if len(os.Args) > 1 {
        configPath = os.Args[1]
    }
    cfg, err := config.Load(configPath)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
        os.Exit(1)
    }

    // Инициализация кеша
    cacheManager := cache.NewManager(cfg.CacheDir)
    // defer cacheManager.Close() // Add this method if needed

    // Восстановление метаданных из существующих файлов
    if err := cacheManager.RestoreMetadata(); err != nil {
        fmt.Fprintf(os.Stderr, "Warning: failed to restore metadata: %v\n", err)
    }

    // Создание роутера
    router := api.NewRouter(cfg, cacheManager, startTime)

    // Встраивание Web UI
    webDir, err := fs.Sub(webAssets, "webui/dist")
    if err == nil {
        router.HandleWebUI(webDir)
    }

    // Запуск сервера
    fmt.Printf("UniProxy listening on %s (cache: %s)\n", cfg.Listen, cfg.CacheDir)
    if err := http.ListenAndServe(cfg.Listen, router); err != nil {
        fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
        os.Exit(1)
    }
}
