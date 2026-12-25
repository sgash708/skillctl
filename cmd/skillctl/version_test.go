package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	module := func(v string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: v}}
	}
	tests := []struct {
		name    string
		ldflags string
		info    *debug.BuildInfo
		want    string
	}{
		{name: "release build uses ldflags", ldflags: "0.1.1", info: module("v0.0.9"), want: "0.1.1"},
		{name: "go install uses the module version", ldflags: "dev", info: module("v0.1.1"), want: "0.1.1"},
		{name: "local build without a version", ldflags: "dev", info: module("(devel)"), want: "dev"},
		{name: "empty module version", ldflags: "dev", info: module(""), want: "dev"},
		{name: "no build info", ldflags: "dev", info: nil, want: "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.ldflags, tt.info); got != tt.want {
				t.Errorf("resolveVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}
