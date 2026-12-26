// Package buildversion reports the Go build version shared by OKF programs.
package buildversion

import "runtime/debug"

// Current returns the build version or "dev" when the binary has no version.
func Current() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}
