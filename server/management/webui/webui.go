// Package webui embeds the built web UI. GoReleaser copies webui/dist into
// dist/ before building; a plain go build embeds only the placeholder, so the
// server then runs API-only.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// FS returns the built web UI, rooted at its index.html.
func FS() fs.FS {
	sub, _ := fs.Sub(dist, "dist") // only fails on an invalid path
	return sub
}
