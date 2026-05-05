package cache

import (
    "bufio"
    "net/http"
    "sync"
)

// Manager управляет кешем: координирует блокировки, хранилище и метаданные
type Manager struct {
    Storage   *FileStorage
    Metadata  *MetadataStore
    lockMap   sync.Map
}

func NewManager(cacheDir string) *Manager {
    return &Manager{
        Storage:  NewFileStorage(cacheDir),
        Metadata: NewMetadataStore(),
    }
}

// RestoreMetadata восстанавливает метаданные из файлов
func (m *Manager) RestoreMetadata() error {
    return m.Metadata.RestoreFromDir(m.Storage.Dir)
}

// GetOrDownload получает ответ из кеша или загружает.
// Возвращает ответ, признак "из кеша", и функцию-разблокировку, которую нужно вызвать после завершения чтения тела.
func (m *Manager) GetOrDownload(key, upstreamURL string, ttl int, downloadFn func() (*http.Response, error)) (*http.Response, bool, func(), error) {
    // Проверяем кеш
    if m.Storage.Exists(key) && m.Storage.IsFresh(key, ttl) {
        file, err := m.Storage.Open(key)
        if err == nil {
            resp, err := http.ReadResponse(bufio.NewReader(file), nil)
            if err == nil {
                m.Metadata.RecordAccess(key)
                return resp, true, func() {}, nil
            }
            file.Close()
        }
    }

    // Блокировка для этого ключа
    lock := m.getLock(key)
    lock.Lock()
    unlock := func() { lock.Unlock() }

    // Повторная проверка (могли успеть закешировать)
    if m.Storage.Exists(key) && m.Storage.IsFresh(key, ttl) {
        file, err := m.Storage.Open(key)
        if err == nil {
            resp, err := http.ReadResponse(bufio.NewReader(file), nil)
            if err == nil {
                m.Metadata.RecordAccess(key)
                return resp, true, unlock, nil
            }
            file.Close()
        }
    }

    // Загружаем
    resp, err := downloadFn()
    if err != nil {
        unlock()
        return nil, false, nil, err
    }

    return resp, false, unlock, nil
}

func (m *Manager) getLock(key string) *sync.Mutex {
    lock, _ := m.lockMap.LoadOrStore(key, &sync.Mutex{})
    return lock.(*sync.Mutex)
}

func (m *Manager) Close() {
    // Очистка временных файлов
}
