package api

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/api/middleware"
	"github.com/gofeatureflag/flag-management-system/server/management/config"
	"github.com/gofeatureflag/flag-management-system/server/management/handler"
	"github.com/gofeatureflag/flag-management-system/server/management/internal/version"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/gofeatureflag/flag-management-system/server/management/service"
	"github.com/labstack/echo/v5"
	emw "github.com/labstack/echo/v5/middleware"
	echoSwagger "github.com/swaggo/echo-swagger/v2"
)

type Handlers struct {
	Auth       *handler.AuthHandler
	Companies  *handler.CompanyHandler
	Teams      *handler.TeamHandler
	Flagsets   *handler.FlagsetHandler
	Flags      *handler.FlagHandler
	Versions   *handler.VersionHandler
	Audit      *handler.AuditHandler
	Onboarding *handler.OnboardingHandler
	Config     *handler.ConfigHandler
	// WebUI is the built web UI; without an index.html the server is API-only.
	WebUI fs.FS
	// Ready reports whether the server can serve traffic (the database answers).
	Ready func(context.Context) error
}

type Services struct {
	Auth      *service.AuthService
	Companies *service.CompanyService
	Teams     *service.TeamService
	Flagsets  *service.FlagsetService
	Flags     *service.FlagService
	// RateLimits shares the rate limits across replicas; nil keeps them in
	// this process's memory.
	RateLimits *repository.RateLimitRepo
}

func New(cfg config.Config, log *slog.Logger, h Handlers, s Services) *echo.Echo {
	e := echo.New()
	e.Logger = log
	configureProxyExtractors(e, cfg.Server)
	// First, so the route reaches otelhttp before any middleware swaps the request.
	e.Use(middleware.RouteTelemetry())
	// Tag every log line written through c.Logger() with the request id.
	e.Use(emw.RequestIDWithConfig(emw.RequestIDConfig{
		RequestIDHandler: func(c *echo.Context, id string) { c.SetLogger(log.With("request_id", id)) },
	}))
	// The logger wraps Recover so recovered panics are logged with their stack.
	e.Use(middleware.RequestLogger(log))
	e.Use(emw.Recover())
	hsts := 0
	if cfg.Auth.CookieSecure {
		hsts = 365 * 24 * 3600
	}
	e.Use(emw.SecureWithConfig(emw.SecureConfig{
		ContentTypeNosniff: "nosniff",
		XFrameOptions:      "DENY",
		HSTSMaxAge:         hsts,
		ReferrerPolicy:     "no-referrer",
	}))
	// The webui is the only browser client. An absolute PostLoginRedirect means it
	// is served from another origin (dev: Vite on goff.local:5173), the only one
	// allowed to call the API with credentials. A relative one means same-origin:
	// no CORS at all (echo's CORS refuses an empty allow-list).
	cop := http.NewCrossOriginProtection()
	if origin := webuiOrigin(cfg.Auth.PostLoginRedirect); origin != "" {
		// Before BodyLimit so its 413s carry CORS headers too.
		e.Use(emw.CORSWithConfig(emw.CORSConfig{
			AllowOrigins:     []string{origin},
			AllowCredentials: true,
			AllowMethods: []string{
				http.MethodGet, http.MethodPost, http.MethodPut,
				http.MethodPatch, http.MethodDelete, http.MethodOptions,
			},
			AllowHeaders:  []string{echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
			ExposeHeaders: []string{echo.HeaderXRequestID},
		}))
		_ = cop.AddTrustedOrigin(origin) // same validation as CORS, which already panicked on a bad origin
	}
	// CSRF: auth is a cookie, so reject cross-origin browser writes. Safe methods
	// (the OIDC redirects) and non-browser clients always pass.
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if err := cop.Check(c.Request()); err != nil {
				return c.JSON(http.StatusForbidden, model.APIResponse{Message: "cross-origin request rejected"})
			}
			return next(c)
		}
	})
	// Cap request bodies so a single client can't force the server to decode an
	// unbounded payload into memory (the Viewer-reachable POST /flags/:id/evaluate
	// route then drives it through the CPU-bound evaluation engine). Tune if a
	// legitimate flag payload ever exceeds this.
	e.Use(emw.BodyLimit(256 * 1024))
	e.Use(emw.ContextTimeout(30 * time.Second))

	registerProbes(e, h.Ready)

	if cfg.API {
		registerAPIRoutes(e, cfg, h, s)
	}
	// A not-found route, not GET /*: other methods on unknown paths keep their
	// 404 instead of a 405, and the groups' own 404s (e.g. /api/v1/*) win.
	if ui := webuiHandler(h.WebUI); cfg.UI && ui != nil {
		e.RouteNotFound("/*", ui)
	}

	return e
}

// Authenticated and auth responses must not be cached: they carry API keys,
// session cookies, or (the callback URL) the one-time code. They are JSON
// or redirects, so a CSP that loads nothing costs nothing (kept off
// /swagger/*, which needs scripts).
func apiHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		h := c.Response().Header()
		h.Set(echo.HeaderCacheControl, "no-store")
		h.Set(echo.HeaderContentSecurityPolicy, "default-src 'none'; frame-ancestors 'none'")
		return next(c)
	}
}

// registerAPIRoutes wires login, the session-authenticated API the web UI
// calls and the relay proxy routes: everything but the UI and the probes.
func registerAPIRoutes(e *echo.Echo, cfg config.Config, h Handlers, s Services) {
	// Login is the public surface and each callback costs an OAuth exchange.
	// Keyed by RealIP: behind a reverse proxy, set server.trustedProxies or
	// every client shares the proxy's IP and this becomes a global 5 req/s limit.
	loginLimit := rateLimit("login", 5, nil, s.RateLimits)
	e.GET("/auth/login", h.Auth.Login, apiHeaders, loginLimit)
	e.GET("/auth/callback", h.Auth.Callback, apiHeaders, loginLimit)
	e.POST("/auth/logout", h.Auth.Logout, apiHeaders)
	// Outside the auth group so an expired session can still log out.
	e.POST("/api/v1/auth/logout", h.Auth.Logout, apiHeaders)

	// Public: the webui reads it before login.
	e.GET("/api/v1/config", h.Config.Get)

	// Read by GO Feature Flag relay proxies, authenticated with their company's
	// secret instead of a session.
	relayProxy := e.Group("/api/v1/relay-proxy", apiHeaders, middleware.ValidIDs(),
		middleware.RequireRelayProxySecret(s.Companies))
	relayProxy.GET("/flagsets.json", h.Flagsets.RelayProxyFlagSets)
	relayProxy.GET("/flagsets/:id/flags.json", h.Flagsets.RelayProxyFlags)

	auth := middleware.RequireAuth(s.Auth, middleware.SessionCookieName(cfg.Auth))

	// Off by default; when on, still requires a session (it is HTML served on
	// the origin that holds the session cookie).
	if cfg.Server.EnableSwagger {
		e.GET("/swagger/*", echoSwagger.WrapHandler, auth)
	}

	api := e.Group("/api/v1", apiHeaders, auth, middleware.ValidIDs())
	api.GET("/auth/me", h.Auth.Me)

	registerOnboardingRoutes(api, h)
	registerCompanyRoutes(api, h, s)
	registerTeamRoutes(api, h, s)
	registerFlagsetRoutes(api, h, s)
	registerFlagRoutes(api, h, s)
	registerVersionRoutes(api, h, s)
	api.GET("/audit", h.Audit.List)
}

// Both client IPs and generated retriever URLs must use the configured proxy
// boundary, not Echo's implicit trust of private, loopback and link-local peers.
func configureProxyExtractors(e *echo.Echo, cfg config.ServerConfig) {
	e.SchemeExtractor = echo.ExtractSchemeDirect()
	nets, _ := cfg.TrustedProxyNets() // Validate already rejected bad entries
	if len(nets) == 0 {
		return
	}
	opts := []echo.TrustOption{echo.TrustLoopback(false), echo.TrustLinkLocal(false), echo.TrustPrivateNet(false)}
	for _, n := range nets {
		opts = append(opts, echo.TrustIPRange(n))
	}
	e.IPExtractor = echo.ExtractIPFromXFFHeader(opts...)
	e.SchemeExtractor = echo.ExtractSchemeFromHeaders(opts...)
}

// rateLimit caps each identifier (default: client IP) at perSec requests per
// second, burst perSec, answering 429 in the usual envelope. With shared set,
// the bucket is shared by every replica through Postgres; scope keeps the
// limits apart there.
func rateLimit(scope string, perSec float64, id emw.Extractor, shared *repository.RateLimitRepo) echo.MiddlewareFunc {
	local := emw.NewRateLimiterMemoryStore(perSec)
	var store emw.RateLimiterStore = local
	if shared != nil {
		store = &sharedRateLimitStore{
			local: local, shared: shared, scope: scope, rate: perSec, burst: max(1, int(math.Ceil(perSec))),
		}
	}
	return emw.RateLimiterWithConfig(emw.RateLimiterConfig{
		Store:               store,
		IdentifierExtractor: id,
		DenyHandler: func(c *echo.Context, _ string, _ error) error {
			return c.JSON(http.StatusTooManyRequests, model.APIResponse{Message: "too many requests"})
		},
	})
}

// sharedRateLimitTimeout bounds the shared check. The upsert touches one row
// by primary key and takes about a millisecond on a healthy database; past a
// quarter second the database is hung or out of connections, and waiting
// longer would only hold logins (up to the 30s request timeout) to learn that.
const sharedRateLimitTimeout = 250 * time.Millisecond

// sharedRateLimitStore applies the limit across replicas. The in-memory
// bucket in front denies a single replica's flood without a database write
// per request, and is what still holds if the database errors, doesn't
// answer within sharedRateLimitTimeout or the repo is at capacity: the
// request then goes through (fail open) at the per-replica limit, the
// pre-Postgres behavior. Failing closed
// would turn a database outage into 429s on every login, blaming the user
// for an outage.
type sharedRateLimitStore struct {
	local  *emw.RateLimiterMemoryStore
	shared *repository.RateLimitRepo
	scope  string
	rate   float64
	burst  int
}

// Allow is never called (the middleware prefers AllowContext); it is here to
// satisfy RateLimiterStore.
func (s *sharedRateLimitStore) Allow(identifier string) (bool, error) {
	return s.local.Allow(identifier)
}

// AllowContext sets the same X-RateLimit-* and Retry-After headers as echo's
// memory store: the local bucket's first, replaced by the shared bucket's
// once it answers.
func (s *sharedRateLimitStore) AllowContext(c *echo.Context, identifier string) (bool, error) {
	if ok, _ := s.local.AllowContext(c, identifier); !ok {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(c.Request().Context(), sharedRateLimitTimeout)
	defer cancel()
	left, ok, err := s.shared.Take(ctx, s.scope+":"+identifier, s.rate, s.burst)
	if err != nil {
		// Busy is the limiter shedding its own load, and a cancelled request
		// is a client that left: neither is the database failing.
		if !errors.Is(err, repository.ErrRateLimitBusy) && c.Request().Context().Err() == nil {
			c.Logger().Warn("shared rate limit unavailable, applying this replica's limit only",
				"scope", s.scope, "error", err)
		}
		return true, nil
	}
	h := c.Response().Header()
	h.Set(emw.HeaderXRateLimitRemaining, strconv.Itoa(max(int(left), 0)))
	if !ok {
		// A denied bucket holds under one token, so the next is at most
		// 1/rate away: exactly 1s rounded up for any rate of 1/s or more.
		h.Set(echo.HeaderRetryAfter, strconv.Itoa(int(math.Ceil(1/s.rate))))
	}
	return ok, nil
}

// webuiOrigin returns the scheme://host[:port] of an absolute redirect URL, or
// "" for a relative one. It is normalized to the form browsers send in Origin
// (lowercase, no default port): CrossOriginProtection matches it exactly.
func webuiOrigin(redirect string) string {
	u, err := url.Parse(redirect)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	host := strings.ToLower(u.Host)
	switch u.Scheme {
	case "http":
		host = strings.TrimSuffix(host, ":80")
	case "https":
		host = strings.TrimSuffix(host, ":443")
	}
	return u.Scheme + "://" + host
}

func registerProbes(e *echo.Echo, ready func(context.Context) error) {
	e.GET("/health", func(c *echo.Context) error {
		return c.JSON(200, model.APIResponse{Data: map[string]string{"status": "ok", "version": version.Version}})
	})
	// Unlike /health (liveness), /ready fails while the database is down so the
	// orchestrator stops routing traffic here instead of restarting the process.
	e.GET("/ready", func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
		defer cancel()
		if err := ready(ctx); err != nil {
			c.Logger().Warn("readiness check failed", "error", err)
			return c.JSON(http.StatusServiceUnavailable, model.APIResponse{Message: "not ready"})
		}
		return c.JSON(http.StatusOK, model.APIResponse{Data: map[string]string{"status": "ok"}})
	})
}
