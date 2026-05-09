package cache

import (
	"sort"
	"strings"
	"sync"
)

type MetadataStore struct {
	mu    sync.RWMutex
	items map[string]*CacheFileInfo
}

func NewMetadataStore() *MetadataStore {
	return &MetadataStore{
		items: make(map[string]*CacheFileInfo),
	}
}

func (ms *MetadataStore) Count() int {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	return len(ms.items)
}

func (ms *MetadataStore) TotalSize() int64 {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	var total int64
	for _, item := range ms.items {
		total += item.Size
	}
	return total
}

func (ms *MetadataStore) List() []*CacheFileInfo {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	list := make([]*CacheFileInfo, 0, len(ms.items))
	for _, item := range ms.items {
		list = append(list, item)
	}
	return list
}

func (ms *MetadataStore) Get(hash string) *CacheFileInfo {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	return ms.items[hash]
}

func (ms *MetadataStore) Set(hash string, info *CacheFileInfo) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.items[hash] = info
}

func (ms *MetadataStore) Delete(hash string) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	delete(ms.items, hash)
}

func (ms *MetadataStore) Clear() {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.items = make(map[string]*CacheFileInfo)
}

func (ms *MetadataStore) Filter(search, filterType, sortField, order string) []*CacheFileInfo {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	var filtered []*CacheFileInfo
	searchLower := strings.ToLower(search)

	for _, item := range ms.items {
		if search != "" && !strings.Contains(strings.ToLower(item.URL), searchLower) {
			continue
		}
		if filterType != "" && !strings.Contains(item.ContentType, filterType) {
			continue
		}
		filtered = append(filtered, item)
	}

	sort.Slice(filtered, func(i, j int) bool {
		var less bool
		switch sortField {
		case "name":
			less = filtered[i].URL < filtered[j].URL
		case "size":
			less = filtered[i].Size < filtered[j].Size
		case "created_at":
			less = filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
		case "last_accessed":
			less = filtered[i].LastAccessed.Before(filtered[j].LastAccessed)
		default:
			less = filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
		}

		if order == "desc" {
			return !less
		}
		return less
	})

	return filtered
}
