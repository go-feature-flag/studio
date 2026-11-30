// Package version holds the Studio version, set at build time.
package version

// Version is set by GoReleaser with -ldflags "-X <this package>.Version=<tag>";
// "dev" means a build that didn't go through it (go build, make build).
var Version = "dev"
