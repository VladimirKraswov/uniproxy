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
	Listen    string     `json:"listen"`
	CacheDir  string     `json:"cache_dir"`
	BasePath  string     `json:"base_path"`
	Upstreams []Upstream `json:"upstreams"`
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

	if cfg.BasePath == "" {
		cfg.BasePath = "/__cache__"
	}
	if cfg.CacheDir == "" {
		cfg.CacheDir = "/var/cache/uniproxy"
	}

	return &cfg, nil
}
