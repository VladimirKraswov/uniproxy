package upstream

import (
	"testing"
	"uniproxy/config"
)

func TestSelectUpstream(t *testing.T) {
	upstreams := []config.Upstream{
		{Prefix: "/pypi/", Target: "https://pypi.org/"},
		{Prefix: "/npm/", Target: "https://registry.npmjs.org/"},
	}

	up := SelectUpstream("/pypi/simple/requests/", upstreams)
	if up == nil || up.Prefix != "/pypi/" {
		t.Errorf("Expected /pypi/ upstream, got %v", up)
	}

	up = SelectUpstream("/other/", upstreams)
	if up != nil {
		t.Errorf("Expected nil upstream, got %v", up)
	}
}
