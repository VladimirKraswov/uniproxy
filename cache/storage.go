package cache

import (
    "fmt"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "time"
)

// FileStorage управляет файлами на диске
type FileStorage struct {
    Dir string
}

func NewFileStorage(dir string) *FileStorage {
    os.MkdirAll(dir, 0755)
    return &FileStorage{Dir: dir}
}

// Path возвращает полный путь к файлу кеша и проверяет на выход за пределы директории
func (fs *FileStorage) Path(key string) (string, error) {
    if strings.Contains(key, "..") || strings.Contains(key, "/") || strings.Contains(key, "\\") {
        return "", fmt.Errorf("invalid key")
    }
    return filepath.Join(fs.Dir, key+".http"), nil
}

// Exists проверяет существование файла
func (fs *FileStorage) Exists(key string) bool {
    path, err := fs.Path(key)
    if err != nil {
        return false
    }
    _, err = os.Stat(path)
    return err == nil
}

// IsFresh проверяет, не истёк ли TTL
func (fs *FileStorage) IsFresh(key string, ttl int) bool {
    if ttl == 0 {
        return true
    }
    path, err := fs.Path(key)
    if err != nil {
        return false
    }
    info, err := os.Stat(path)
    if err != nil {
        return false
    }
    return time.Since(info.ModTime()) < time.Duration(ttl)*time.Second
}

// Open открывает файл кеша для чтения
func (fs *FileStorage) Open(key string) (*os.File, error) {
    path, err := fs.Path(key)
    if err != nil {
        return nil, err
    }
    return os.Open(path)
}

// Delete удаляет файл кеша
func (fs *FileStorage) Delete(key string) error {
    path, err := fs.Path(key)
    if err != nil {
        return err
    }
    return os.Remove(path)
}

// Clear удаляет все файлы
func (fs *FileStorage) Clear() (int, error) {
    entries, err := os.ReadDir(fs.Dir)
    if err != nil {
        return 0, err
    }
    deleted := 0
    for _, e := range entries {
        if !e.IsDir() && strings.HasSuffix(e.Name(), ".http") {
            os.Remove(filepath.Join(fs.Dir, e.Name()))
            deleted++
        }
    }
    return deleted, nil
}

// CreateCacheFile создает временный файл и записывает в него заголовки
func (fs *FileStorage) CreateCacheFile(key string, resp *http.Response) (*os.File, error) {
    if strings.Contains(key, "..") || strings.Contains(key, "/") || strings.Contains(key, "\\") {
        return nil, fmt.Errorf("invalid key")
    }
    tmpPath := filepath.Join(fs.Dir, "tmp-"+key+".tmp")
    file, err := os.Create(tmpPath)
    if err != nil {
        return nil, err
    }

    // Записываем статус и заголовки
    fmt.Fprintf(file, "HTTP/1.1 %d %s\r\n", resp.StatusCode, http.StatusText(resp.StatusCode))

    // Добавляем наши мета-данные как X-UniProxy заголовки ВНУТРЬ HTTP ответа
    fmt.Fprintf(file, "X-UniProxy-URL: %s\r\n", resp.Request.URL.String())
    fmt.Fprintf(file, "X-UniProxy-Method: %s\r\n", resp.Request.Method)

    for k, vals := range resp.Header {
        for _, v := range vals {
            fmt.Fprintf(file, "%s: %s\r\n", k, v)
        }
    }
    fmt.Fprintf(file, "\r\n")

    return file, nil
}

// FinalizeCacheFile переименовывает временный файл в финальный
func (fs *FileStorage) FinalizeCacheFile(key, tmpPath string) error {
    finalPath, err := fs.Path(key)
    if err != nil {
        return err
    }
    return os.Rename(tmpPath, finalPath)
}
