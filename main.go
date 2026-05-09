package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"uniproxy/api"
	"uniproxy/cache"
	"uniproxy/config"
)

//go:embed webui/dist/*
var webuiDist embed.FS

func main() {
	configPath := flag.String("config", "config.json", "Path to configuration file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Create cache directory
	if err := os.MkdirAll(cfg.CacheDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Cannot create cache directory: %v\n", err)
		os.Exit(1)
	}

	cacheManager := cache.NewManager(cfg.CacheDir, 5*time.Minute)
	if err := cacheManager.RestoreMetadata(); err != nil {
		log.Printf("Warning: Metadata restoration failed: %v", err)
	}

	router := api.NewRouter(cfg, cacheManager)

	// Web UI handling
	uiSub, err := fs.Sub(webuiDist, "webui/dist")
	if err != nil {
		log.Fatal(err)
	}
	uiHandler := http.StripPrefix(cfg.BasePath+"/ui/", http.FileServer(http.FS(uiSub)))

	// Main handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == cfg.BasePath+"/ui" {
			http.Redirect(w, r, cfg.BasePath+"/ui/", http.StatusMovedPermanently)
			return
		}
		if (r.URL.Path == cfg.BasePath+"/ui/") || (len(r.URL.Path) > len(cfg.BasePath+"/ui/") && r.URL.Path[:len(cfg.BasePath+"/ui/")] == cfg.BasePath+"/ui/") {
			uiHandler.ServeHTTP(w, r)
			return
		}
		// Serve UI assets if they are requested with relative paths
		if strings.HasPrefix(r.URL.Path, "/assets/") || r.URL.Path == "/favicon.svg" || r.URL.Path == "/icons.svg" {
			http.FileServer(http.FS(uiSub)).ServeHTTP(w, r)
			return
		}
		router.HandleProxy(w, r)
	})

	server := &http.Server{
		Addr:    cfg.Listen,
		Handler: http.DefaultServeMux,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down server...")

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Fatalf("Server forced to shutdown: %v", err)
		}
	}()

	fmt.Printf("UniProxy listening on %s (cache: %s, base: %s)\n", cfg.Listen, cfg.CacheDir, cfg.BasePath)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
	log.Println("Server stopped")
}
