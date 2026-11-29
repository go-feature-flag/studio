package api_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/gofeatureflag/flag-management-system/server/management/api"
	"github.com/gofeatureflag/flag-management-system/server/management/config"
	"github.com/gofeatureflag/flag-management-system/server/management/handler"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

const webuiIndex = "<!doctype html><title>Studio</title>"

// Server modes, as set by --ui and --api.
var (
	allInOne = config.Config{UI: true, API: true}
	apiOnly  = config.Config{API: true}
	uiOnly   = config.Config{UI: true}
)

func webuiServer(cfg config.Config, ui fstest.MapFS) *echo.Echo {
	h := api.Handlers{Auth: handler.NewAuthHandler(cfg, nil, nil, nil, nil), Config: handler.NewConfigHandler(cfg), WebUI: ui}
	return api.New(cfg, slog.New(slog.DiscardHandler), h, api.Services{})
}

func TestWebUI(t *testing.T) {
	built := fstest.MapFS{
		"index.html":          {Data: []byte(webuiIndex)},
		"assets/index-abc.js": {Data: []byte("console.log(1)")},
		"assets/logo-abc.svg": {Data: []byte("<svg/>")},
		"robots.txt":          {Data: []byte("User-agent: *")},
		"assets/nested/.keep": {},
	}
	noUI := fstest.MapFS{"robots.txt": {Data: []byte("User-agent: *")}}
	const (
		html      = "text/html; charset=utf-8"
		immutable = "public, max-age=31536000, immutable"
	)
	tests := []struct {
		name, method, path string
		cfg                config.Config
		ui                 fstest.MapFS
		wantCode           int
		wantType           string // Content-Type prefix
		wantBody           string // substring
		wantCache          string
		wantUIHeaders      bool
	}{
		{"root serves index", http.MethodGet, "/", allInOne, built, 200, html, webuiIndex, "no-cache", true},
		{"index.html serves index", http.MethodGet, "/index.html", allInOne, built, 200, html, webuiIndex, "no-cache", true},
		{"client route serves index", http.MethodGet, "/flags/123/edit", allInOne, built, 200, html, webuiIndex, "no-cache", true},
		{"asset is immutable", http.MethodGet, "/assets/index-abc.js", allInOne, built, 200, "text/javascript", "console.log(1)",
			immutable, true},
		{"svg asset", http.MethodGet, "/assets/logo-abc.svg", allInOne, built, 200, "image/svg+xml", "<svg/>", immutable, true},
		{"root file is revalidated", http.MethodGet, "/robots.txt", allInOne, built, 200, "text/plain", "User-agent", "no-cache", true},
		{"missing asset is 404", http.MethodGet, "/assets/gone-123.js", allInOne, built, 404, "application/json", "Not Found", "", false},
		{"asset directory is 404", http.MethodGet, "/assets/nested", allInOne, built, 404, "application/json", "Not Found", "", false},
		{"HEAD serves index headers", http.MethodHead, "/flags/123", allInOne, built, 200, html, "", "no-cache", true},
		{"unknown API path keeps JSON 404", http.MethodGet, "/api/v2/unknown", allInOne, built, 404, "application/json",
			"Not Found", "", false},
		{"unknown v1 API path is not the app", http.MethodGet, "/api/v1/unknown", allInOne, built, 401, "application/json",
			"", "no-store", false},
		{"unknown auth path keeps JSON 404", http.MethodGet, "/auth/unknown", allInOne, built, 404, "application/json", "Not Found",
			"", false},
		{"swagger off keeps JSON 404", http.MethodGet, "/swagger/index.html", allInOne, built, 404, "application/json", "Not Found",
			"", false},
		{"POST on a client route is not HTML", http.MethodPost, "/some/route", allInOne, built, 404, "application/json",
			"Not Found", "", false},
		{"no index.html disables the UI", http.MethodGet, "/", allInOne, noUI, 404, "application/json", "Not Found", "", false},
		{"no index.html serves no files", http.MethodGet, "/robots.txt", allInOne, noUI, 404, "application/json", "Not Found", "",
			false},
		{"no index.html keeps the API", http.MethodGet, "/api/v1/config", allInOne, noUI, 200, "application/json", "", "", false},
		{"health is unaffected", http.MethodGet, "/health", allInOne, built, 200, "application/json", `"status":"ok"`, "", false},
		{"auth route is unaffected", http.MethodGet, "/auth/callback", allInOne, built, 400, "application/json", "invalid state",
			"no-store", false},
		{"API only: no app", http.MethodGet, "/flags/1", apiOnly, built, 404, "application/json", "Not Found", "",
			false},
		{"API only: API answers", http.MethodGet, "/api/v1/config", apiOnly, built, 200, "application/json", "", "",
			false},
		{"API only: relay proxy routes answer", http.MethodGet, "/api/v1/relay-proxy/flagsets.json", apiOnly, built,
			401, "application/json", "", "no-store", false},
		{"UI only: app is served", http.MethodGet, "/flags/1", uiOnly, built, 200, html, webuiIndex, "no-cache", true},
		{"UI only: health stays", http.MethodGet, "/health", uiOnly, built, 200, "application/json", "ok", "", false},
		{"UI only: no login", http.MethodGet, "/auth/login", uiOnly, built, 404, "application/json", "Not Found", "",
			false},
		{"UI only: no API", http.MethodGet, "/api/v1/config", uiOnly, built, 404, "application/json", "Not Found", "",
			false},
		{"UI only: no relay proxy routes", http.MethodGet, "/api/v1/relay-proxy/flagsets.json", uiOnly, built, 404,
			"application/json", "Not Found", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := platformServe(webuiServer(tt.cfg, tt.ui), httptest.NewRequest(tt.method, tt.path, nil))

			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Contains(t, rec.Header().Get(echo.HeaderContentType), tt.wantType)
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			assert.Equal(t, tt.wantCache, rec.Header().Get(echo.HeaderCacheControl))
			if tt.method == http.MethodHead {
				assert.Empty(t, rec.Body.String())
			}
			csp := rec.Header().Get(echo.HeaderContentSecurityPolicy)
			if tt.wantUIHeaders {
				assert.Contains(t, csp, "script-src 'self'")
				assert.Equal(t, "same-origin", rec.Header().Get("Cross-Origin-Opener-Policy"))
				assert.Contains(t, rec.Header().Get("Permissions-Policy"), "camera=()")
			} else {
				assert.NotContains(t, csp, "script-src")
				assert.Empty(t, rec.Header().Get("Cross-Origin-Opener-Policy"))
			}
			assert.Equal(t, "nosniff", rec.Header().Get(echo.HeaderXContentTypeOptions))
		})
	}
}
