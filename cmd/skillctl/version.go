package main

import (
	"runtime/debug"
	"strings"
)

// version is set at build time by goreleaser (-ldflags "-X main.version=...").
var version = "dev"

// resolveVersion returns the released version. A binary built by `go install ...@v1.2.3` has no
// ldflags, so its version comes from the module information that Go embeds.
func resolveVersion(ldflags string, info *debug.BuildInfo) string {
	if ldflags != "dev" || info == nil || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return ldflags
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}
