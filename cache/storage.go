package cache

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Storage struct {
	Dir string
}

func (s *Storage) CreateCacheFile(key string, resp *http.Response) (*os.File, error) {
	tmpDir := filepath.Join(s.Dir, "tmp")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return nil, err
	}

	tmpFile, err := os.CreateTemp(tmpDir, "cache-*.tmp")
	if err != nil {
		return nil, err
	}

	return tmpFile, nil
}

func (s *Storage) FinalizeCacheFile(key string, tmpPath string) error {
	destPath := filepath.Join(s.Dir, key+".http")

	// Check if already exists (idempotency)
	if _, err := os.Stat(destPath); err == nil {
		os.Remove(tmpPath)
		return nil
	}

	if err := os.MkdirAll(s.Dir, 0755); err != nil {
		return err
	}

	err := os.Rename(tmpPath, destPath)
	if err != nil {
		// If rename fails, try to copy and then delete (for cross-filesystem moves)
		if err := s.copyFile(tmpPath, destPath); err != nil {
			return err
		}
		os.Remove(tmpPath)
	}
	return nil
}

func (s *Storage) copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func (s *Storage) Path(key string) (string, error) {
	return filepath.Join(s.Dir, key+".http"), nil
}

func (s *Storage) Delete(hash string) error {
	path := filepath.Join(s.Dir, hash+".http")
	return os.Remove(path)
}

func (s *Storage) Clear() (int, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return 0, err
	}

	var deleted int
	var lastErr error
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".http") {
			if err := os.Remove(filepath.Join(s.Dir, e.Name())); err != nil {
				lastErr = err
			} else {
				deleted++
			}
		}
	}
	return deleted, lastErr
}
