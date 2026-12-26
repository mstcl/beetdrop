package handler

import (
	"runtime/debug"
)

var (
	Version    = "unknown"
	Revision   = "unknown"
	DirtyBuild = true
)

func init() {
	initRuntimeInfo()
}

// initRuntimeInfo grabs package info
// stolen from https://www.piotrbelina.com/blog/go-build-info-debug-readbuildinfo-ldflags/
func initRuntimeInfo() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}

	if info.Main.Version != "" {
		Version = info.Main.Version
	}

	for _, kv := range info.Settings {
		if kv.Value == "" {
			continue
		}
		switch kv.Key {
		case "vcs.revision":
			Revision = kv.Value
		case "vcs.modified":
			DirtyBuild = kv.Value == "true"
		}
	}
}

// GitVersion returns a short git revision for display, e.g. "a1b2c3d" or
// "a1b2c3d-dirty" for unclean trees, falling back to the module version.
func GitVersion() string {
	if Revision == "unknown" {
		return Version
	}

	v := Revision
	if len(v) > 7 {
		v = v[:7]
	}

	if DirtyBuild {
		v += "-dirty"
	}

	return v
}
