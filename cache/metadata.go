package cache

import (
    "bufio"
    "net/http"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "sync"
    "time"
)

// CacheFileInfo — метаданные о файле в кеше
type CacheFileInfo struct {
    Hash         string    `json:"hash"`
    URL          string    `json:"url"`
    Method       string    `json:"method"`
    Size         int64     `json:"size"`
    ContentType  string    `json:"content_type"`
    StatusCode   int       `json:"status_code"`
    Origin       string    `json:"origin"`
    PackageName  string    `json:"package_name"`
    CreatedAt    time.Time `json:"created_at"`
    LastAccessed time.Time `json:"last_accessed"`
    AccessCount  int64     `json:"access_count"`
    TTL          int       `json:"ttl"`
}

// MetadataStore хранит метаданные всех файлов кеша
type MetadataStore struct {
    mu    sync.RWMutex
    items map[string]*CacheFileInfo // ключ — хеш (имя файла без .http)
}

func NewMetadataStore() *MetadataStore {
    return &MetadataStore{
        items: make(map[string]*CacheFileInfo),
    }
}

// Get возвращает метаданные по хешу
func (m *MetadataStore) Get(hash string) *CacheFileInfo {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.items[hash]
}

// Set сохраняет метаданные
func (m *MetadataStore) Set(hash string, info *CacheFileInfo) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.items[hash] = info
}

// Delete удаляет метаданные
func (m *MetadataStore) Delete(hash string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    delete(m.items, hash)
}

// Clear очищает метаданные
func (m *MetadataStore) Clear() {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.items = make(map[string]*CacheFileInfo)
}

// List возвращает все метаданные (для API)
func (m *MetadataStore) List() []*CacheFileInfo {
    m.mu.RLock()
    defer m.mu.RUnlock()
    result := make([]*CacheFileInfo, 0, len(m.items))
    for _, info := range m.items {
        result = append(result, info)
    }
    return result
}

// Filter фильтрует и сортирует метаданные
func (m *MetadataStore) Filter(search, filterType, sortField, order string) []*CacheFileInfo {
    m.mu.RLock()
    defer m.mu.RUnlock()

    var result []*CacheFileInfo
    for _, info := range m.items {
        // Поиск
        if search != "" {
            if !strings.Contains(strings.ToLower(info.PackageName), strings.ToLower(search)) &&
                !strings.Contains(strings.ToLower(info.URL), strings.ToLower(search)) {
                continue
            }
        }

        // Фильтр
        if filterType == "expired" {
            expired := false
            if info.TTL > 0 {
                if time.Since(info.CreatedAt) > time.Duration(info.TTL)*time.Second {
                    expired = true
                }
            } else if info.TTL == 0 {
                if time.Since(info.LastAccessed) > 30*24*time.Hour {
                    expired = true
                }
            }
            if !expired {
                continue
            }
        }

        result = append(result, info)
    }

    // Сортировка
    sort.Slice(result, func(i, j int) bool {
        a, b := result[i], result[j]
        var less bool
        switch sortField {
        case "name":
            less = a.PackageName < b.PackageName
        case "size":
            less = a.Size < b.Size
        case "created_at":
            less = a.CreatedAt.Before(b.CreatedAt)
        case "last_accessed":
            less = a.LastAccessed.Before(b.LastAccessed)
        case "access_count":
            less = a.AccessCount < b.AccessCount
        case "origin":
            less = a.Origin < b.Origin
        default:
            less = a.PackageName < b.PackageName
        }

        if order == "desc" {
            return !less
        }
        return less
    })

    return result
}

// Count возвращает количество записей
func (m *MetadataStore) Count() int {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return len(m.items)
}

// TotalSize возвращает общий размер
func (m *MetadataStore) TotalSize() int64 {
    m.mu.RLock()
    defer m.mu.RUnlock()
    var total int64
    for _, info := range m.items {
        total += info.Size
    }
    return total
}

// RestoreFromDir сканирует директорию кеша и восстанавливает метаданные из .http файлов
func (m *MetadataStore) RestoreFromDir(cacheDir string) error {
    entries, err := os.ReadDir(cacheDir)
    if err != nil {
        return err
    }

    for _, entry := range entries {
        if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".http") {
            continue
        }

        hash := strings.TrimSuffix(entry.Name(), ".http")
        path := filepath.Join(cacheDir, entry.Name())

        info, err := m.readFromFile(path, hash)
        if err != nil {
            continue // пропускаем битые файлы
        }
        m.Set(hash, info)
    }
    return nil
}

// readFromFile читает HTTP-ответ из файла и извлекает метаданные
func (m *MetadataStore) readFromFile(path, hash string) (*CacheFileInfo, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    fileInfo, _ := file.Stat()

    resp, err := http.ReadResponse(bufio.NewReader(file), nil)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    urlStr := resp.Header.Get("X-UniProxy-URL")
    method := resp.Header.Get("X-UniProxy-Method")

    origin := detectOrigin(urlStr)
    packageName := extractPackageName(urlStr, origin)

    return &CacheFileInfo{
        Hash:         hash,
        URL:          urlStr,
        Method:       method,
        Size:         fileInfo.Size(),
        ContentType:  resp.Header.Get("Content-Type"),
        StatusCode:   resp.StatusCode,
        Origin:       origin,
        PackageName:  packageName,
        CreatedAt:    fileInfo.ModTime(),
        LastAccessed: fileInfo.ModTime(),
        AccessCount:  0,
        TTL:          0,
    }, nil
}

// RecordAccess обновляет время последнего доступа и счётчик
func (m *MetadataStore) RecordAccess(hash string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    if info, ok := m.items[hash]; ok {
        info.LastAccessed = time.Now()
        info.AccessCount++
    }
}

// detectOrigin определяет источник по URL
func detectOrigin(url string) string {
    u := strings.ToLower(url)
    switch {
    case strings.Contains(u, "pypi.org") || strings.Contains(u, "/pypi/"):
        return "pypi"
    case strings.Contains(u, "docker.io") || strings.Contains(u, "/docker/"):
        return "docker"
    case strings.Contains(u, "npmjs.org") || strings.Contains(u, "/npm/"):
        return "npm"
    case strings.Contains(u, "huggingface.co") || strings.Contains(u, "/hf/"):
        return "hf"
    case strings.Contains(u, "ubuntu.com") || strings.Contains(u, "/apt/"):
        return "apt"
    case strings.Contains(u, "nvidia.com") || strings.Contains(u, "/cuda/"):
        return "cuda"
    default:
        return "unknown"
    }
}

// extractPackageName извлекает имя пакета из URL
func extractPackageName(url, origin string) string {
    parts := strings.Split(strings.Trim(url, "/"), "/")
    if len(parts) >= 1 {
        return parts[len(parts)-1]
    }
    return url
}
