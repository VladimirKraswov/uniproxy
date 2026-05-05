package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Upstream описывает один удалённый реестр
type Upstream struct {
	Prefix   string `json:"prefix"`    // URL-префикс, например "/pypi/"
	Target   string `json:"target"`    // URL удалённого реестра
	CacheTTL int    `json:"cache_ttl"` // TTL в секундах (0 = вечный)
}

// Config хранит глобальную конфигурацию прокси
type Config struct {
	Listen    string     `json:"listen"`    // адрес и порт для прослушивания
	CacheDir  string     `json:"cache_dir"` // директория для кеша
	Upstreams []Upstream `json:"upstreams"` // список upstream-ов
}

var config Config

// Глобальная карта блокировок для ключей кеша
var lockMap sync.Map

// --- Работа с кешем ---

// cacheKey генерирует путь к файлу кеша на основе метода и URL
func cacheKey(method, uri string) string {
	hash := sha256.Sum256([]byte(method + ":" + uri))
	return filepath.Join(config.CacheDir, hex.EncodeToString(hash[:])+".http")
}

// cacheFresh проверяет, актуален ли кеш-файл с учётом TTL
func cacheFresh(path string, ttl int) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	if ttl == 0 {
		return true
	}
	return time.Since(info.ModTime()) < time.Duration(ttl)*time.Second
}

// --- API кеша ---

func cachePingHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("pong"))
}

func cacheListHandler(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(config.CacheDir)
	if err != nil {
		http.Error(w, "cannot read cache dir", http.StatusInternalServerError)
		return
	}
	type fileInfo struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	}
	var files []fileInfo
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".http") {
			info, err := e.Info()
			if err == nil {
				files = append(files, fileInfo{Name: info.Name(), Size: info.Size()})
			}
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	json.NewEncoder(w).Encode(files)
}

func cacheStatsHandler(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(config.CacheDir)
	if err != nil {
		http.Error(w, "cannot read cache dir", http.StatusInternalServerError)
		return
	}
	var totalSize int64
	var count int
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".http") {
			info, err := e.Info()
			if err == nil {
				totalSize += info.Size()
				count++
			}
		}
	}
	stats := map[string]interface{}{
		"file_count": count,
		"total_size":  totalSize,
		"cache_dir":   config.CacheDir,
	}
	json.NewEncoder(w).Encode(stats)
}

func cacheClearHandler(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(config.CacheDir)
	if err != nil {
		http.Error(w, "cannot read cache dir", http.StatusInternalServerError)
		return
	}
	var deleted int
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".http") {
			os.Remove(filepath.Join(config.CacheDir, e.Name()))
			deleted++
		}
	}
	w.Write([]byte(fmt.Sprintf(`{"status":"ok","deleted":%d}`, deleted)))
}

func cacheDeleteHandler(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("file")
	if filename == "" {
		http.Error(w, "missing 'file' parameter", http.StatusBadRequest)
		return
	}
	if !strings.HasSuffix(filename, ".http") || strings.Contains(filename, "/") {
		http.Error(w, "invalid file name", http.StatusBadRequest)
		return
	}
	path := filepath.Join(config.CacheDir, filename)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	if err := os.Remove(path); err != nil {
		http.Error(w, "cannot delete file", http.StatusInternalServerError)
		return
	}
	w.Write([]byte(`{"status":"ok","deleted":"` + filename + `"}`))
}

// --- Блокировки ---
func getLock(key string) *sync.Mutex {
	lock, _ := lockMap.LoadOrStore(key, &sync.Mutex{})
	return lock.(*sync.Mutex)
}

// Удаляет из заголовков ответа все ключи, начинающиеся с "X-Cache"
func removeXCacheHeaders(header http.Header) {
	for k := range header {
		if strings.HasPrefix(strings.ToLower(k), "x-cache") {
			delete(header, k)
		}
	}
}

// --- Основной обработчик прокси ---
func proxyHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Служебные маршруты (без проксирования)
	if strings.HasPrefix(path, "/__cache__") {
		switch {
		case path == "/__cache__/ping" && r.Method == http.MethodGet:
			cachePingHandler(w, r)
		case path == "/__cache__/list" && r.Method == http.MethodGet:
			cacheListHandler(w, r)
		case path == "/__cache__/stats" && r.Method == http.MethodGet:
			cacheStatsHandler(w, r)
		case path == "/__cache__/clear" && r.Method == http.MethodPost:
			cacheClearHandler(w, r)
		case path == "/__cache__/delete" && r.Method == http.MethodPost:
			cacheDeleteHandler(w, r)
		default:
			http.NotFound(w, r)
		}
		return
	}

	// Обычный прокси-запрос
	var upstream *Upstream
	for i := range config.Upstreams {
		if strings.HasPrefix(path, config.Upstreams[i].Prefix) {
			upstream = &config.Upstreams[i]
			break
		}
	}
	if upstream == nil {
		log.Printf("no upstream for path: %s", path)
		http.Error(w, "no upstream for path", http.StatusBadGateway)
		return
	}

	target, err := url.Parse(upstream.Target)
	if err != nil {
		http.Error(w, "bad upstream URL", http.StatusInternalServerError)
		return
	}
	newPath := target.Path + strings.TrimPrefix(path, upstream.Prefix)
	proxyURL := target.Scheme + "://" + target.Host + newPath
	if r.URL.RawQuery != "" {
		proxyURL += "?" + r.URL.RawQuery
	}

	log.Printf("proxying %s %s -> %s", r.Method, path, proxyURL)

	cachePath := cacheKey(r.Method, proxyURL)

	// Попытка отдать из кеша (быстрая проверка без блокировки)
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		if upstream.CacheTTL >= 0 && cacheFresh(cachePath, upstream.CacheTTL) {
			w.Header().Set("X-Cache", "HIT") // Устанавливаем ДО отправки заголовков
			if serveFromCache(w, r, cachePath) {
				log.Printf("served from cache: %s", cachePath)
				return
			}
		}
	}

	// Кеша нет — захватываем блокировку для этого ключа
	lock := getLock(cachePath)
	lock.Lock()
	defer lock.Unlock()

	// Пока ждали блокировку, кеш мог появиться
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		if upstream.CacheTTL >= 0 && cacheFresh(cachePath, upstream.CacheTTL) {
			w.Header().Set("X-Cache", "HIT") // Устанавливаем ДО отправки заголовков
			if serveFromCache(w, r, cachePath) {
				log.Printf("served from cache (after lock): %s", cachePath)
				return
			}
		}
	}

	// Создаём запрос к апстриму, отключая автоматический фоллоу-редирект
	req, err := http.NewRequestWithContext(r.Context(), r.Method, proxyURL, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	req.Header = r.Header.Clone()
	req.Host = target.Host

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // не следуем редиректам
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("upstream error: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	// Удаляем чужие X-Cache заголовки
	removeXCacheHeaders(resp.Header)

	// Определяем, нужно ли кешировать ответ
	shouldCache := false
	if r.Method == http.MethodGet && upstream.CacheTTL >= 0 {
		if resp.StatusCode == http.StatusOK {
			if r.Header.Get("Range") == "" {
				shouldCache = true
			}
		} else if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			// Кешируем также редиректы (301, 302 и т.д.)
			shouldCache = true
		}
	}

	var tmpFile *os.File
	if shouldCache {
		tmpFile, err = os.CreateTemp(config.CacheDir, "cache-*.tmp")
		if err != nil {
			log.Printf("create temp file error: %v", err)
			shouldCache = false
		} else {
			fmt.Fprintf(tmpFile, "HTTP/1.1 %d %s\r\n", resp.StatusCode, http.StatusText(resp.StatusCode))
			for k, vals := range resp.Header {
				for _, v := range vals {
					fmt.Fprintf(tmpFile, "%s: %s\r\n", k, v)
				}
			}
			fmt.Fprintf(tmpFile, "\r\n")
		}
	}

	if shouldCache {
		teeReader := io.TeeReader(resp.Body, tmpFile)
		resp.Body = &readCloserWithCallback{
			Reader: teeReader,
			closeFn: func() error {
				if err := tmpFile.Close(); err != nil {
					return err
				}
				if err := os.Rename(tmpFile.Name(), cachePath); err != nil {
					os.Remove(tmpFile.Name())
					return err
				}
				return nil
			},
		}
	}

	w.Header().Set("X-Cache", "MISS")
	for k, vals := range resp.Header {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)

	if resp.Body != nil {
		resp.Body.Close()
		if shouldCache {
			log.Printf("cached to %s", cachePath)
		}
	}
}

// readCloserWithCallback оборачивает Reader и вызывает closeFn при закрытии
type readCloserWithCallback struct {
	io.Reader
	closeFn func() error
}

func (r *readCloserWithCallback) Close() error { return r.closeFn() }

// serveFromCache отдаёт ответ из файла кеша
func serveFromCache(w http.ResponseWriter, r *http.Request, path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	resp, err := http.ReadResponse(bufio.NewReader(file), r)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	// Удаляем сохранённые в кеше X-Cache заголовки (если есть)
	removeXCacheHeaders(resp.Header)

	for k, vals := range resp.Header {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
	return true
}

// loadConfig читает конфигурационный JSON
func loadConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &config)
}

func main() {
	configPath := "config.json"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	if err := loadConfig(configPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Создаём директорию кеша, если её нет
	if err := os.MkdirAll(config.CacheDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Cannot create cache directory: %v\n", err)
		os.Exit(1)
	}

	http.HandleFunc("/", proxyHandler)
	fmt.Printf("UniProxy listening on %s (cache: %s)\n", config.Listen, config.CacheDir)
	if err := http.ListenAndServe(config.Listen, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}