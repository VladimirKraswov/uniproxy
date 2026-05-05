package config

import (
    "encoding/json"
    "os"
)

type Upstream struct {
    Prefix   string `json:"prefix"`
    Target   string `json:"target"`
    CacheTTL int    `json:"cache_ttl"`
}

type Config struct {
    Listen       string     `json:"listen"`
    CacheDir     string     `json:"cache_dir"`
    MaxCacheSize string     `json:"max_cache_size,omitempty"`
    Upstreams    []Upstream `json:"upstreams"`
}

func Load(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    var cfg Config
    if err := json.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    // Значения по умолчанию
    if cfg.Listen == "" {
        cfg.Listen = ":8080"
    }
    if cfg.CacheDir == "" {
        cfg.CacheDir = "/var/cache/uniproxy"
    }
    return &cfg, nil
}

func Save(path string, cfg *Config) error {
    data, err := json.MarshalIndent(cfg, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(path, data, 0644)
}
