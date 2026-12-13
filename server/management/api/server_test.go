package api_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/api"
	"github.com/gofeatureflag/flag-management-system/server/management/api/middleware"
	"github.com/gofeatureflag/flag-management-system/server/management/config"
	"github.com/gofeatureflag/flag-management-system/server/management/handler"
	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/internal/version"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	emw "github.com/labstack/echo/v5/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const platformWebui = "http://goff.local:5173"

// platformServer builds the real router with the API. Only the handlers
// these tests reach are wired; the rest are bound as nil method values and
// never called.
func platformServer(cfg config.Config) *echo.Echo {
	return platformServerWith(cfg, api.Services{})
}

func platformServerWith(cfg config.Config, s api.Services) *echo.Echo {
	return platformServerLogging(cfg, s, slog.New(slog.DiscardHandler))
}

func platformServerLogging(cfg config.Config, s api.Services, log *slog.Logger) *echo.Echo {
	cfg.API = true
	h := api.Handlers{Auth: handler.NewAuthHandler(cfg, nil, nil, nil, nil), Config: handler.NewConfigHandler(cfg)}
	return api.New(cfg, log, h, s)
}

func platformWebuiConfig() config.Config {
	return config.Config{Auth: config.AuthConfig{PostLoginRedirect: platformWebui + "/"}}
}

func platformServe(e *echo.Echo, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestHealthReportsTheVersion(t *testing.T) {
	t.Cleanup(func() { version.Version = "dev" })
	version.Version = "1.2.3"
	e := api.New(config.Config{}, slog.New(slog.DiscardHandler), api.Handlers{}, api.Services{})
	rec := platformServe(e, httptest.NewRequest(http.MethodGet, "/health", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"data":{"status":"ok","version":"1.2.3"}}`, rec.Body.String())
}

func TestReady(t *testing.T) {
	tests := []struct {
		name     string
		ready    func(context.Context) error
		wantCode int
		wantBody string
	}{
		{"database answers", func(context.Context) error { return nil }, http.StatusOK, `{"data":{"status":"ok"}}`},
		{
			"database down", func(context.Context) error { return errors.New("connection refused") },
			http.StatusServiceUnavailable, `{"message":"not ready"}`,
		},
		{
			"ping gets a deadline", func(ctx context.Context) error {
				_, ok := ctx.Deadline()
				assert.True(t, ok, "ping must not hang on an unreachable database")
				return nil
			}, http.StatusOK, `{"data":{"status":"ok"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := api.New(config.Config{}, slog.New(slog.DiscardHandler), api.Handlers{Ready: tt.ready}, api.Services{})
			rec := platformServe(e, httptest.NewRequest(http.MethodGet, "/ready", nil))
			assert.Equal(t, tt.wantCode, rec.Code)
			assert.JSONEq(t, tt.wantBody, rec.Body.String())
		})
	}
}

func TestCORS(t *testing.T) {
	tests := []struct {
		name      string
		redirect  string // auth.postLoginRedirect, which names the webui origin
		origin    string
		wantAllow string
	}{
		{"webui origin", platformWebui + "/", platformWebui, platformWebui},
		{"other origin", platformWebui + "/", "http://evil.example", ""},
		// A relative redirect is a same-origin deployment: no CORS at all.
		{"same-origin deployment", "/", platformWebui, ""},
		// Browsers send "https://goff.example": lowercase, no default port.
		{"webui origin is normalized", "https://Goff.Example:443/", "https://goff.example", "https://goff.example"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := platformServer(config.Config{Auth: config.AuthConfig{PostLoginRedirect: tt.redirect}})
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			req.Header.Set(echo.HeaderOrigin, tt.origin)
			h := platformServe(e, req).Header()
			assert.Equal(t, tt.wantAllow, h.Get(echo.HeaderAccessControlAllowOrigin))
			if tt.wantAllow != "" {
				assert.Equal(t, "true", h.Get(echo.HeaderAccessControlAllowCredentials))
				assert.Equal(t, echo.HeaderXRequestID, h.Get(echo.HeaderAccessControlExposeHeaders))
			}
		})
	}
}

// Preflight advertises only what the webui uses, on the API and on the relay
// proxy preview it fetches with an Authorization header.
func TestCORSPreflight(t *testing.T) {
	e := platformServer(platformWebuiConfig())
	tests := []struct {
		name, path, method, origin string
		allowed                    bool
	}{
		{"API write from the webui", "/api/v1/flags/x", http.MethodPut, platformWebui, true},
		{"relay proxy preview from the webui", "/api/v1/relay-proxy/flagsets.json", http.MethodGet, platformWebui, true},
		{"relay proxy preview from an untrusted origin", "/api/v1/relay-proxy/flagsets.json", http.MethodGet,
			"https://evil.example", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, tt.path, nil)
			req.Header.Set(echo.HeaderOrigin, tt.origin)
			req.Header.Set(echo.HeaderAccessControlRequestMethod, tt.method)
			req.Header.Set(echo.HeaderAccessControlRequestHeaders, "authorization,content-type")
			rec := platformServe(e, req)
			if !tt.allowed {
				assert.Empty(t, rec.Header().Get(echo.HeaderAccessControlAllowOrigin))
				return
			}
			assert.Equal(t, http.StatusNoContent, rec.Code)
			assert.Equal(t, tt.origin, rec.Header().Get(echo.HeaderAccessControlAllowOrigin))
			assert.Equal(t, "GET,POST,PUT,PATCH,DELETE,OPTIONS", rec.Header().Get(echo.HeaderAccessControlAllowMethods))
			assert.Equal(t, "Content-Type,Accept,Authorization", rec.Header().Get(echo.HeaderAccessControlAllowHeaders))
		})
	}
}

func TestCrossOriginWritesAreRejected(t *testing.T) {
	tests := []struct {
		name, redirect, site, origin string
		want                         int
	}{
		{"cross-site", platformWebui + "/", "cross-site", "http://evil.example", http.StatusForbidden},
		{"same-origin", platformWebui + "/", "same-origin", "", http.StatusNoContent},
		{"trusted webui origin", platformWebui + "/", "same-site", platformWebui, http.StatusNoContent},
		{"non-browser client", platformWebui + "/", "", "", http.StatusNoContent},
		{"webui origin is normalized", "https://Goff.Example:443/", "cross-site", "https://goff.example",
			http.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := platformServer(config.Config{Auth: config.AuthConfig{PostLoginRedirect: tt.redirect}})
			req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
			if tt.site != "" {
				req.Header.Set("Sec-Fetch-Site", tt.site)
			}
			if tt.origin != "" {
				req.Header.Set(echo.HeaderOrigin, tt.origin)
			}
			rec := platformServe(e, req)
			assert.Equal(t, tt.want, rec.Code)
			if tt.want == http.StatusForbidden {
				assert.JSONEq(t, `{"message":"cross-origin request rejected"}`, rec.Body.String())
			}
		})
	}
}

// Pins the api.New order: CORS runs before BodyLimit, so the webui can read the 413.
func TestBodyLimit413CarriesCORS(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewReader(make([]byte, 256*1024+1)))
	req.Header.Set(echo.HeaderOrigin, platformWebui)
	req.Header.Set("Sec-Fetch-Site", "same-site")
	rec := platformServe(platformServer(platformWebuiConfig()), req)

	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	assert.Equal(t, platformWebui, rec.Header().Get(echo.HeaderAccessControlAllowOrigin))
	assert.JSONEq(t, `{"message":"Request Entity Too Large"}`, rec.Body.String())
}

// Pins the api.New order: RequestID and RequestLogger wrap Recover, so a
// recovered panic is logged as a 500 with its stack and request id.
func TestPanicIsLoggedWithRequestID(t *testing.T) {
	var buf bytes.Buffer
	e := api.New(config.Config{}, slog.New(slog.NewTextHandler(&buf, nil)), api.Handlers{}, api.Services{})
	e.GET("/boom", func(c *echo.Context) error { panic("kaboom") })
	rec := platformServe(e, httptest.NewRequest(http.MethodGet, "/boom", nil))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	out := buf.String()
	assert.Contains(t, out, "level=ERROR")
	assert.Contains(t, out, "status=500")
	assert.Contains(t, out, "request_id="+rec.Header().Get(echo.HeaderXRequestID))
	assert.Contains(t, out, "PANIC RECOVER")
}

func TestSecurityHeaders(t *testing.T) {
	rec := platformServe(platformServer(config.Config{}), httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, "nosniff", rec.Header().Get(echo.HeaderXContentTypeOptions))
	assert.Equal(t, "DENY", rec.Header().Get(echo.HeaderXFrameOptions))
	assert.Equal(t, "no-store", rec.Header().Get(echo.HeaderCacheControl))
	assert.Equal(t, "default-src 'none'; frame-ancestors 'none'", rec.Header().Get(echo.HeaderContentSecurityPolicy))
	assert.Equal(t, "no-referrer", rec.Header().Get(echo.HeaderReferrerPolicy))
	assert.NotEmpty(t, rec.Header().Get(echo.HeaderXRequestID))
	assert.Empty(t, rec.Header().Get(echo.HeaderStrictTransportSecurity), "no HSTS without CookieSecure")

	secure := platformServer(config.Config{Auth: config.AuthConfig{CookieSecure: true}})
	rec = platformServe(secure, httptest.NewRequest(http.MethodGet, "https://goff.example/health", nil))
	assert.Equal(t, "max-age=31536000; includeSubdomains", rec.Header().Get(echo.HeaderStrictTransportSecurity))
}

// The login redirects carry the one-time code (callback) or set cookies:
// caches must not keep them, even when the request is refused. Logout needs no
// session, under the API prefix too, and clears the session cookie.
func TestAuthRoutesAreNotCached(t *testing.T) {
	e := platformServer(config.Config{})
	tests := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/auth/callback?state=s&code=c", http.StatusBadRequest}, // no state cookie
		{http.MethodPost, "/auth/logout", http.StatusNoContent},
		{http.MethodPost, "/api/v1/auth/logout", http.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := platformServe(e, httptest.NewRequest(tt.method, tt.path, nil))
			assert.Equal(t, tt.want, rec.Code)
			assert.Equal(t, "no-store", rec.Header().Get(echo.HeaderCacheControl))
			assert.Equal(t, "no-referrer", rec.Header().Get(echo.HeaderReferrerPolicy))
			if tt.want == http.StatusNoContent {
				var cleared *http.Cookie
				for _, ck := range rec.Result().Cookies() {
					if ck.Name == middleware.SessionCookieName(config.AuthConfig{}) {
						cleared = ck
					}
				}
				require.NotNil(t, cleared, "session cookie must be cleared")
				assert.Negative(t, cleared.MaxAge)
			}
		})
	}

	// A rate-limited login is not cached either.
	for range 6 {
		platformServe(e, httptest.NewRequest(http.MethodGet, "/auth/callback", nil))
	}
	rec := platformServe(e, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "no-store", rec.Header().Get(echo.HeaderCacheControl))
}

func TestSwaggerOffByDefaultAndRequiresSession(t *testing.T) {
	req := func() *http.Request { return httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil) }

	rec := platformServe(platformServer(config.Config{}), req())
	assert.Equal(t, http.StatusNotFound, rec.Code)

	rec = platformServe(platformServer(config.Config{Server: config.ServerConfig{EnableSwagger: true}}), req())
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

// The login limit holds for the whole deployment: replicas share the bucket
// through Postgres. Requests alternate between the replicas.
func TestLoginIsRateLimited(t *testing.T) {
	tests := []struct {
		name string
		// replicas returns the servers and a func that stops the shared bucket
		// refilling, so a slow run can't earn a token back (nil: no shared
		// bucket).
		replicas func(t *testing.T) ([]*echo.Echo, func())
	}{
		{"one replica, in memory", func(*testing.T) ([]*echo.Echo, func()) {
			return []*echo.Echo{platformServer(config.Config{})}, nil
		}},
		{"replicas share the bucket in Postgres", func(t *testing.T) ([]*echo.Echo, func()) {
			db := testutil.StartPostgres(t)
			s := api.Services{RateLimits: repository.NewRateLimitRepo(db)}
			freeze := func() {
				_, err := db.Pool.Exec(t.Context(), `UPDATE rate_limits SET updated_at = now() + interval '1 hour'`)
				require.NoError(t, err)
			}
			return []*echo.Echo{platformServerWith(config.Config{}, s), platformServerWith(config.Config{}, s)}, freeze
		}},
		{"database down: fails open to the replica's own limit", func(t *testing.T) ([]*echo.Echo, func()) {
			store, _ := rateLimitsOn(t, "postgres://u:p@127.0.0.1:1/db?connect_timeout=1", 4)
			s := api.Services{RateLimits: store}
			return []*echo.Echo{platformServerWith(config.Config{}, s)}, nil
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replicas, freeze := tt.replicas(t)
			for i := range 5 {
				rec := platformServe(replicas[i%len(replicas)], httptest.NewRequest(http.MethodGet, "/auth/callback", nil))
				if i == 0 && freeze != nil {
					// Once the row exists: from then on it refills nothing, so
					// the remaining requests must drain it.
					freeze()
				}
				assert.NotEqual(t, http.StatusTooManyRequests, rec.Code, "request %d", i+1)
				assert.Equal(t, "5", rec.Header().Get(emw.HeaderXRateLimitLimit))
				assert.NotEmpty(t, rec.Header().Get(emw.HeaderXRateLimitRemaining))
			}
			// With two replicas each local bucket still has tokens: the 429 and
			// its headers come from the shared one.
			for _, e := range replicas {
				rec := platformServe(e, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
				assert.Equal(t, http.StatusTooManyRequests, rec.Code)
				assert.Contains(t, rec.Body.String(), "too many requests")
				assert.Equal(t, "0", rec.Header().Get(emw.HeaderXRateLimitRemaining))
				assert.Equal(t, "1", rec.Header().Get(echo.HeaderRetryAfter))
			}

			// Another client is not affected.
			req := httptest.NewRequest(http.MethodGet, "/auth/callback", nil)
			req.RemoteAddr = "198.51.100.7:1234"
			assert.NotEqual(t, http.StatusTooManyRequests, platformServe(replicas[0], req).Code)
		})
	}
}

// rateLimitsOn is a shared store on its own pool of maxConns to url.
func rateLimitsOn(t *testing.T, url string, maxConns int32) (*repository.RateLimitRepo, *pgxpool.Pool) {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(url)
	require.NoError(t, err)
	cfg.MaxConns = maxConns
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return repository.NewRateLimitRepo(&repository.DB{Pool: pool}), pool
}

// A database that hangs must not hold a login for the 30s request timeout:
// the shared check gives up quickly and the replica's own limit applies.
// Not a TestLoginIsRateLimited case: each request there waits out the
// deadline, long enough for the in-memory bucket to refill before the probe.
// The failure is logged, unless the client already left.
func TestSharedRateLimitFailsOpenQuickly(t *testing.T) {
	hung := func(t *testing.T) *repository.RateLimitRepo {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		t.Cleanup(func() { _ = l.Close() })
		go func() {
			for {
				conn, err := l.Accept()
				if err != nil {
					return
				}
				t.Cleanup(func() { _ = conn.Close() })
			}
		}()
		store, _ := rateLimitsOn(t, "postgres://u:p@"+l.Addr().String()+"/db?sslmode=disable", 4)
		return store
	}
	tests := []struct {
		name       string
		store      func(t *testing.T) *repository.RateLimitRepo
		clientGone bool
		wantWarn   bool
	}{
		{name: "server accepts the connection and never answers", store: hung, wantWarn: true},
		{name: "client left: not logged", store: hung, clientGone: true},
		{name: "connection pool exhausted", wantWarn: true, store: func(t *testing.T) *repository.RateLimitRepo {
			url := testutil.StartPostgres(t).Pool.Config().ConnString()
			store, pool := rateLimitsOn(t, url, 1)
			conn, err := pool.Acquire(t.Context())
			require.NoError(t, err)
			t.Cleanup(conn.Release)
			return store
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			e := platformServerLogging(config.Config{}, api.Services{RateLimits: tt.store(t)},
				slog.New(slog.NewTextHandler(&logs, nil)))
			req := httptest.NewRequest(http.MethodGet, "/auth/callback", nil)
			if tt.clientGone {
				ctx, cancel := context.WithCancel(req.Context())
				cancel()
				req = req.WithContext(ctx)
			}
			start := time.Now()
			// No state cookie: once the limiter lets it through, the handler
			// answers 400, so a quick 500 from the limiter would fail here.
			rec := platformServe(e, req)
			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Less(t, time.Since(start), 2*time.Second)
			assert.Equal(t, "4", rec.Header().Get(emw.HeaderXRateLimitRemaining), "the replica's own bucket")
			assert.Equal(t, tt.wantWarn, strings.Contains(logs.String(), "shared rate limit unavailable"), logs.String())
		})
	}
}

// Behind a reverse proxy the login limit must key on the client, read from
// X-Forwarded-For only when the direct peer is a configured trusted proxy.
func TestLoginRateLimitBehindProxy(t *testing.T) {
	const proxy = "10.0.0.5:4000"
	trusted := config.Config{Server: config.ServerConfig{TrustedProxies: []string{"10.0.0.0/8"}}}
	tests := []struct {
		name     string
		cfg      config.Config
		peer     string // socket address of every request
		drainXFF string // client of the 5 requests that use up a bucket
		probeXFF string // client of the 6th request
		want429  bool
	}{
		{"trusted proxy: another client has its own bucket", trusted, proxy, "198.51.100.1", "198.51.100.2", false},
		{"trusted proxy: the same client is limited", trusted, proxy, "198.51.100.1", "198.51.100.1", true},
		{"no trusted proxies: clients share the proxy's bucket", config.Config{}, proxy,
			"198.51.100.1", "198.51.100.2", true},
		{"untrusted peer can't pick its key with the header", trusted, "203.0.113.9:4000",
			"198.51.100.1", "198.51.100.2", true},
		{"private peer outside the ranges isn't trusted", trusted, "192.168.1.1:4000",
			"198.51.100.1", "198.51.100.2", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := platformServer(tt.cfg)
			get := func(xff string) int {
				req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
				req.RemoteAddr = tt.peer
				req.Header.Set(echo.HeaderXForwardedFor, xff)
				return platformServe(e, req).Code
			}
			for range 5 {
				require.NotEqual(t, http.StatusTooManyRequests, get(tt.drainXFF))
			}
			assert.Equal(t, tt.want429, get(tt.probeXFF) == http.StatusTooManyRequests)
		})
	}
}

func TestSchemeBehindProxy(t *testing.T) {
	tests := []struct {
		name, peer, url, forwarded, want string
		trusted                          []string
	}{
		{"trusted public proxy", "203.0.113.10:4000", "http://studio.example", "https", "https", []string{"203.0.113.0/24"}},
		{"trusted private proxy", "10.0.0.5:4000", "http://studio.example", "https", "https", []string{"10.0.0.0/8"}},
		{"untrusted public peer", "198.51.100.5:4000", "http://studio.example", "https", "http", []string{"203.0.113.0/24"}},
		{"untrusted private peer", "192.168.1.5:4000", "http://studio.example", "https", "http", []string{"10.0.0.0/8"}},
		{"no trusted proxies", "127.0.0.1:4000", "http://studio.example", "https", "http", nil},
		{"direct TLS", "198.51.100.5:4000", "https://studio.example", "http", "https", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := platformServer(config.Config{Server: config.ServerConfig{TrustedProxies: tt.trusted}})
			e.GET("/scheme", func(c *echo.Context) error { return c.String(http.StatusOK, c.Scheme()) })
			req := httptest.NewRequest(http.MethodGet, tt.url+"/scheme", nil)
			req.RemoteAddr = tt.peer
			req.Header.Set(echo.HeaderXForwardedProto, tt.forwarded)
			rec := platformServe(e, req)
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.want, rec.Body.String())
		})
	}
}
