package main

import "runtime/debug"

// Version is set by release builds with -ldflags "-X main.Version=<version>".
var Version = "0.0.0-dev"

func versionString() string {
	if Version != "" && Version != "0.0.0-dev" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return Version
}
