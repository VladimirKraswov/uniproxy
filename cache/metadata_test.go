package cache

import (
	"testing"
	"time"
)

func TestMetadataStore_Filter(t *testing.T) {
	ms := NewMetadataStore()
	ms.Set("hash1", &CacheFileInfo{
		Hash:        "hash1",
		URL:         "http://example.com/a",
		ContentType: "application/json",
		Size:        100,
		CreatedAt:   time.Now().Add(-10 * time.Minute),
	})
	ms.Set("hash2", &CacheFileInfo{
		Hash:        "hash2",
		URL:         "http://example.com/b",
		ContentType: "text/plain",
		Size:        200,
		CreatedAt:   time.Now().Add(-5 * time.Minute),
	})

	// Test search
	filtered := ms.Filter("http://example.com/a", "", "", "")
	if len(filtered) != 1 || filtered[0].Hash != "hash1" {
		t.Errorf("Expected hash1, got %v", len(filtered))
		for _, f := range filtered {
			t.Logf("Got: %s", f.URL)
		}
	}

	// Test filterType
	filtered = ms.Filter("", "text", "", "")
	if len(filtered) != 1 || filtered[0].Hash != "hash2" {
		t.Errorf("Expected hash2, got %v", filtered)
	}

	// Test sort size
	filtered = ms.Filter("", "", "size", "desc")
	if len(filtered) != 2 || filtered[0].Hash != "hash2" {
		t.Errorf("Expected hash2 first, got %v", filtered)
	}
}
