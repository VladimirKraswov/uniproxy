package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorage_FinalizeCacheFile(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "uniproxy-test-*")
	defer os.RemoveAll(tmpDir)

	s := &Storage{Dir: tmpDir}

	tmpPath := filepath.Join(tmpDir, "test.tmp")
	os.WriteFile(tmpPath, []byte("data"), 0644)

	err := s.FinalizeCacheFile("key1", tmpPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(tmpDir, "key1.http")); err != nil {
		t.Errorf("Expected key1.http to exist")
	}

	// Test idempotency
	tmpPath2 := filepath.Join(tmpDir, "test2.tmp")
	os.WriteFile(tmpPath2, []byte("data2"), 0644)
	err = s.FinalizeCacheFile("key1", tmpPath2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tmpPath2); !os.IsNotExist(err) {
		t.Errorf("Expected tmpPath2 to be removed")
	}
}
