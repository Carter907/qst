package main

import (
	"runtime/debug"
	"strings"

	"github.com/Carter907/qst/cmd"
)

// GoReleaser sets these for downloads.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	if info, ok := debug.ReadBuildInfo(); ok && version == "dev" {
		version = moduleVersion(info)
	}
	cmd.SetVersionInfo(version, commit, date)
	cmd.Execute()
}

// moduleVersion returns the version that Go recorded for a go install or source build, written like
// the version of a download.
func moduleVersion(info *debug.BuildInfo) string {
	if info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}
