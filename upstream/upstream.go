package upstream

import (
    "strings"
    "uniproxy/config"
)

// Select выбирает подходящий upstream для данного пути
func Select(path string, upstreams []config.Upstream) *config.Upstream {
    for i := range upstreams {
        if strings.HasPrefix(path, upstreams[i].Prefix) {
            return &upstreams[i]
        }
    }
    return nil
}
