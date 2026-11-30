package api

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
)

// webuiCSP allows only what the built UI loads: its own scripts, Google Fonts
// (stylesheet and font files), images inlined by Vite as data: URIs and OIDC
// avatars from any https host. Radix and sonner inject <style> elements, hence
// 'unsafe-inline' styles.
const webuiCSP = "default-src 'self'; base-uri 'self'; object-src 'none'; frame-ancestors 'none'; " +
	"form-action 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
	"font-src https://fonts.gstatic.com; img-src 'self' data: https:"

// Server paths no client-side route starts with: unknown ones keep the JSON 404.
var serverPrefixes = []string{"/api", "/auth", "/health", "/swagger"}

// webuiHandler serves the built web UI in fsys as the router's not-found
// handler: existing files as they are, any other GET as index.html so
// client-side routes load the app. It returns nil when fsys has no index.html
// (a build without the UI).
func webuiHandler(fsys fs.FS) echo.HandlerFunc {
	if fsys == nil {
		return nil
	}
	index, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		return nil
	}
	return func(c *echo.Context) error {
		req := c.Request()
		p := path.Clean(req.URL.Path)
		if req.Method != http.MethodGet && req.Method != http.MethodHead || isServerPath(p) {
			return echo.ErrNotFound
		}
		name := strings.TrimPrefix(p, "/")
		hashed := strings.HasPrefix(name, "assets/")
		file := name != "" && name != "index.html" && isFile(fsys, name)
		if hashed && !file {
			return echo.ErrNotFound // a stale or mistyped asset must not load the app as JS
		}

		h := c.Response().Header()
		h.Set(echo.HeaderContentSecurityPolicy, webuiCSP)
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), browsing-topics=()")
		h.Set(echo.HeaderCacheControl, "no-cache")
		if hashed {
			h.Set(echo.HeaderCacheControl, "public, max-age=31536000, immutable")
		}
		if file {
			http.ServeFileFS(c.Response(), req, fsys, name)
			return nil
		}
		http.ServeContent(c.Response(), req, "index.html", time.Time{}, bytes.NewReader(index))
		return nil
	}
}

func isServerPath(p string) bool {
	for _, prefix := range serverPrefixes {
		if p == prefix || strings.HasPrefix(p, prefix+"/") {
			return true
		}
	}
	return false
}

func isFile(fsys fs.FS, name string) bool {
	fi, err := fs.Stat(fsys, name)
	return err == nil && fi.Mode().IsRegular()
}
