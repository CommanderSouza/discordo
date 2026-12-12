package cmd

import (
	"runtime/debug"
)

var packagedVersion string

func buildVersion() string {
	if packagedVersion != "" {
		return packagedVersion
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	switch info.Main.Version {
	case "", "(devel)":
		return "v0.0.0-dev"
	default:
		return info.Main.Version
	}
}
