package cache

import "time"

type CacheFileInfo struct {
	Hash         string    `json:"hash"`
	URL          string    `json:"url"`
	Method       string    `json:"method"`
	TTL          int       `json:"ttl"`
	StatusCode   int       `json:"status_code"`
	ContentType  string    `json:"content_type"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
	LastAccessed time.Time `json:"last_accessed"`
}
