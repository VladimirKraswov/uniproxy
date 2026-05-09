package api

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"uniproxy/cache"
	"uniproxy/upstream"
)

func (r *Router) HandleProxy(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	// 1. Service routes
	if strings.HasPrefix(path, r.cfg.BasePath) {
		r.handleServiceRoutes(w, req)
		return
	}

	// 2. Select upstream
	up := upstream.SelectUpstream(path, r.cfg.Upstreams)
	if up == nil {
		log.Printf("no upstream for path: %s", path)
		http.Error(w, "no upstream for path", http.StatusBadGateway)
		return
	}

	// 3. Prepare proxy URL
	target, err := url.Parse(up.Target)
	if err != nil {
		http.Error(w, "bad upstream URL", http.StatusInternalServerError)
		return
	}
	newPath := target.Path + strings.TrimPrefix(path, up.Prefix)
	proxyURL := target.Scheme + "://" + target.Host + newPath
	if req.URL.RawQuery != "" {
		proxyURL += "?" + req.URL.RawQuery
	}

	cacheKey := cache.CacheKey(req.Method, proxyURL)

	// 4. GetOrDownload
	downloadFn := func() (*http.Response, error) {
		// This will be called under lock
		upstreamReq, err := http.NewRequestWithContext(req.Context(), req.Method, proxyURL, req.Body)
		if err != nil {
			return nil, err
		}
		upstreamReq.Header = req.Header.Clone()
		upstreamReq.Host = target.Host
		// Remove X-Cache from request headers
		removeXCacheHeaders(upstreamReq.Header)

		client := &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}

		resp, err := client.Do(upstreamReq)
		if err != nil {
			return nil, err
		}

		shouldCache := false
		if req.Method == http.MethodGet && up.CacheTTL >= 0 {
			if resp.StatusCode == http.StatusOK && req.Header.Get("Range") == "" {
				shouldCache = true
			} else if resp.StatusCode >= 300 && resp.StatusCode < 400 {
				shouldCache = true
			}
		}

		if !shouldCache {
			return resp, nil
		}

		// Save to cache
		tmpFile, err := r.cacheManager.Storage.CreateCacheFile(cacheKey, resp)
		if err != nil {
			log.Printf("failed to create cache file: %v", err)
			return resp, nil
		}

		// Write headers to file
		fmt.Fprintf(tmpFile, "HTTP/1.1 %d %s\r\n", resp.StatusCode, http.StatusText(resp.StatusCode))
		for k, vals := range resp.Header {
			for _, v := range vals {
				fmt.Fprintf(tmpFile, "%s: %s\r\n", k, v)
			}
		}
		fmt.Fprintf(tmpFile, "\r\n")

		// We need to read the whole body to ensure it's cached before returning
		// But we want to return a response that can be streamed.

		_, err = io.Copy(tmpFile, resp.Body)
		resp.Body.Close()
		tmpFile.Close()

		if err != nil {
			os.Remove(tmpFile.Name())
			return nil, err
		}

		err = r.cacheManager.Storage.FinalizeCacheFile(cacheKey, tmpFile.Name())
		if err != nil {
			return nil, err
		}

		// Update metadata
		finalPath, _ := r.cacheManager.Storage.Path(cacheKey)
		fi, _ := os.Stat(finalPath)
		r.cacheManager.Metadata.Set(cacheKey, &cache.CacheFileInfo{
			Hash:         cacheKey,
			URL:          proxyURL,
			Method:       req.Method,
			TTL:          up.CacheTTL,
			StatusCode:   resp.StatusCode,
			ContentType:  resp.Header.Get("Content-Type"),
			Size:         fi.Size(),
			CreatedAt:    fi.ModTime(),
			LastAccessed: fi.ModTime(),
		})

		// Reopen for reading
		file, err := os.Open(finalPath)
		if err != nil {
			return nil, err
		}

		// Construct new response from file
		newResp, err := http.ReadResponse(bufio.NewReader(file), nil)
		if err != nil {
			file.Close()
			return nil, err
		}

		return newResp, nil
	}

	resp, fromCache, unlock, err := r.cacheManager.GetOrDownload(cacheKey, downloadFn)
	if err != nil {
		log.Printf("error in GetOrDownload: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer unlock()

	// 5. Send response
	if fromCache {
		w.Header().Set("X-Cache", "HIT")
	} else {
		w.Header().Set("X-Cache", "MISS")
	}

	removeXCacheHeaders(resp.Header)
	for k, vals := range resp.Header {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
	resp.Body.Close()
}

func removeXCacheHeaders(header http.Header) {
	for k := range header {
		if strings.HasPrefix(strings.ToLower(k), "x-cache") {
			delete(header, k)
		}
	}
}
