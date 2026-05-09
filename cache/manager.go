package cache

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type Manager struct {
	Storage  *Storage
	Metadata *MetadataStore
	km       *KeyedMutex
}

func NewManager(cacheDir string, cleanupInterval time.Duration) *Manager {
	m := &Manager{
		Storage:  &Storage{Dir: cacheDir},
		Metadata: NewMetadataStore(),
		km:       NewKeyedMutex(),
	}

	if cleanupInterval > 0 {
		go m.startCleanupWorker(cleanupInterval)
	}

	return m
}

func (m *Manager) startCleanupWorker(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		m.CleanupExpired()
	}
}

func (m *Manager) CleanupExpired() {
	items := m.Metadata.List()
	now := time.Now()
	for _, item := range items {
		if item.TTL > 0 && item.CreatedAt.Add(time.Duration(item.TTL)*time.Second).Before(now) {
			log.Printf("Deleting expired cache: %s", item.Hash)
			m.Storage.Delete(item.Hash)
			m.Metadata.Delete(item.Hash)
		}
	}
}

func (m *Manager) GetOrDownload(key string, downloadFn func() (*http.Response, error)) (*http.Response, bool, func(), error) {
	unlock := m.km.Lock(key)

	// Check cache
	info := m.Metadata.Get(key)
	if info != nil {
		if info.TTL == 0 || time.Since(info.CreatedAt) < time.Duration(info.TTL)*time.Second {
			path, _ := m.Storage.Path(key)
			file, err := os.Open(path)
			if err == nil {
				resp, err := http.ReadResponse(bufio.NewReader(file), nil)
				if err == nil {
					// Update last accessed
					info.LastAccessed = time.Now()
					return resp, true, unlock, nil
				}
				file.Close()
			}
		}
	}

	// Cache miss or expired
	resp, err := downloadFn()
	if err != nil {
		unlock()
		return nil, false, nil, err
	}

	return resp, false, unlock, nil
}

func (m *Manager) RestoreMetadata() error {
	if _, err := os.Stat(m.Storage.Dir); os.IsNotExist(err) {
		return err
	}

	entries, err := os.ReadDir(m.Storage.Dir)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".http") {
			hash := strings.TrimSuffix(e.Name(), ".http")
			info, err := e.Info()
			if err == nil {
				m.Metadata.Set(hash, &CacheFileInfo{
					Hash:         hash,
					Size:         info.Size(),
					CreatedAt:    info.ModTime(),
					LastAccessed: info.ModTime(),
				})
			}
		}
	}
	return nil
}

func CacheKey(method, urlStr string) string {
	h := sha256.New()
	h.Write([]byte(method + ":" + urlStr))
	return hex.EncodeToString(h.Sum(nil))
}
