package api

import (
    "crypto/sha256"
    "fmt"
    "io"
    "log"
    "net/http"
    "net/url"
    "os"
    "strings"
    "sync/atomic"

    "uniproxy/cache"
    "uniproxy/config"
)

func (r *Router) handleProxy(w http.ResponseWriter, req *http.Request) {
    path := req.URL.Path

    // Обычный прокси-запрос
    var upstream *config.Upstream
    for i := range r.cfg.Upstreams {
        if strings.HasPrefix(path, r.cfg.Upstreams[i].Prefix) {
            upstream = &r.cfg.Upstreams[i]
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
    if req.URL.RawQuery != "" {
        proxyURL += "?" + req.URL.RawQuery
    }

    key := r.cacheKey(req.Method, proxyURL)

    downloadFn := func() (*http.Response, error) {
        atomic.AddInt64(&r.stats.MissCount, 1)

        uReq, err := http.NewRequestWithContext(req.Context(), req.Method, proxyURL, req.Body)
        if err != nil {
            return nil, err
        }
        uReq.Header = req.Header.Clone()
        uReq.Host = target.Host

        return r.httpClient.Do(uReq)
    }

    resp, cached, unlock, err := r.cacheManager.GetOrDownload(key, proxyURL, upstream.CacheTTL, downloadFn)
    if err != nil {
        log.Printf("proxy error: %v", err)
        http.Error(w, err.Error(), http.StatusBadGateway)
        return
    }
    defer unlock()
    defer resp.Body.Close()

    if cached {
        atomic.AddInt64(&r.stats.HitCount, 1)
        w.Header().Set("X-Cache", "HIT")
    } else {
        w.Header().Set("X-Cache", "MISS")
    }

    // Удаляем чужие X-Cache заголовки
    for k := range resp.Header {
        if strings.HasPrefix(strings.ToLower(k), "x-cache") {
            delete(resp.Header, k)
        }
    }

    // Определяем, нужно ли кешировать ответ (только если не из кеша уже)
    shouldCache := false
    var tmpFile *os.File
    if !cached && req.Method == http.MethodGet && upstream.CacheTTL >= 0 {
        if resp.StatusCode == http.StatusOK {
            if req.Header.Get("Range") == "" {
                shouldCache = true
            }
        } else if resp.StatusCode >= 300 && resp.StatusCode < 400 {
            shouldCache = true
        }
    }

    if shouldCache {
        tmpFile, err = r.cacheManager.Storage.CreateCacheFile(key, resp)
        if err != nil {
            log.Printf("create cache file error: %v", err)
            shouldCache = false
        }
    }

    // Удаляем наши внутренние заголовки перед отправкой клиенту
    resp.Header.Del("X-UniProxy-URL")
    resp.Header.Del("X-UniProxy-Method")

    for k, vals := range resp.Header {
        for _, v := range vals {
            w.Header().Add(k, v)
        }
    }
    w.WriteHeader(resp.StatusCode)

    var bodyReader io.Reader = resp.Body
    if shouldCache {
        bodyReader = io.TeeReader(resp.Body, tmpFile)
    }

    _, err = io.Copy(w, bodyReader)

    if shouldCache {
        tmpFile.Close()
        if err == nil {
            if err := r.cacheManager.Storage.FinalizeCacheFile(key, tmpFile.Name()); err == nil {
                // Создаём метаданные
                info := &cache.CacheFileInfo{
                    Hash:        key,
                    URL:         proxyURL,
                    Method:      req.Method,
                    TTL:         upstream.CacheTTL,
                    StatusCode:  resp.StatusCode,
                    ContentType: resp.Header.Get("Content-Type"),
                }
                if fi, err := os.Stat(r.cacheManager.Storage.Path(key)); err == nil {
                    info.Size = fi.Size()
                    info.CreatedAt = fi.ModTime()
                    info.LastAccessed = fi.ModTime()
                }
                r.cacheManager.Metadata.Set(key, info)
            } else {
                os.Remove(tmpFile.Name())
            }
        } else {
            log.Printf("copy error, not caching: %v", err)
            os.Remove(tmpFile.Name())
        }
    }
}

func (r *Router) cacheKey(method, urlStr string) string {
    hash := sha256.Sum256([]byte(method + ":" + urlStr))
    return fmt.Sprintf("%x", hash)
}
