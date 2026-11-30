package main

import (
	"runtime/debug"
	"strings"
)

// version is set at release time (-ldflags "-X main.version=1.2.3", see
// .goreleaser.yaml).
var version = ""

// versionString is the stamped version, else the module version `go install
// …@vX.Y.Z` records, else "dev" (a build from a checkout).
func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "dev"
}
