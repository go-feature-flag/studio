// Package main is the entry point of the GO Feature Flag Management API.
//
// @title       GO Feature Flag Management API
// x-release-please-start-version
// @version     0.1.0-beta.5
// x-release-please-end
// @description Source-of-truth API for managing GO Feature Flag flagsets, flags, teams, and audit history.
// @description Every route except GET /config and POST /auth/logout requires the HttpOnly `goff_mgmt_session`
// @description session cookie set by the OIDC login (GET /auth/login, outside this base path;
// @description see docs/reference/api.md)
// @description and answers 401 without it. The /relay-proxy routes take a company's relay proxy secret instead
// @description (`Authorization: Bearer <secret>`), for GO Feature Flag relay proxies.
// @description Errors use the `{message, errors?}` envelope (model.APIResponse).
// @BasePath    /api/v1
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/api"
	"github.com/gofeatureflag/flag-management-system/server/management/config"
	"github.com/gofeatureflag/flag-management-system/server/management/db/migrations"
	_ "github.com/gofeatureflag/flag-management-system/server/management/docs"
	"github.com/gofeatureflag/flag-management-system/server/management/handler"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/gofeatureflag/flag-management-system/server/management/service"
	"github.com/gofeatureflag/flag-management-system/server/management/telemetry"
	"github.com/gofeatureflag/flag-management-system/server/management/webui"
	"github.com/labstack/echo/v5"
	"github.com/spf13/pflag"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// webuiFS is the embedded web UI; a variable so tests can swap it.
var webuiFS = webui.FS()

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

// run serves the API until ctx is cancelled, then shuts down gracefully.
func run(ctx context.Context, args []string) error {
	fs := pflag.NewFlagSet("goff-management", pflag.ContinueOnError)
	config.RegisterFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}

	cfg, err := config.Load(fs)
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}

	log, err := newLogger(cfg.Log)
	if err != nil {
		return err
	}
	slog.SetDefault(log)

	shutdownTelemetry, err := telemetry.Setup(ctx)
	if err != nil {
		return fmt.Errorf("telemetry: %w", err)
	}
	defer func() {
		// ctx is already cancelled here; flush with a fresh deadline.
		flushCtx, c := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer c()
		if err := shutdownTelemetry(flushCtx); err != nil {
			log.Warn("telemetry shutdown", "error", err)
		}
	}()

	e, closeDB, err := newServer(ctx, cfg, log)
	if err != nil {
		return err
	}
	defer closeDB()

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr: addr,
		Handler: otelhttp.NewHandler(e, "http.server",
			otelhttp.WithFilter(func(r *http.Request) bool { return r.URL.Path != "/health" && r.URL.Path != "/ready" })),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("starting server", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
		// ctx is cancelled: keep its values but give Shutdown its own deadline.
		shutdownCtx, c2 := context.WithTimeout(context.WithoutCancel(ctx), cfg.Server.ShutdownTimeout)
		defer c2()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// newServer builds the router for cfg's mode. Only the API opens (and
// migrates) the database; closeDB releases it.
func newServer(ctx context.Context, cfg *config.Config, log *slog.Logger) (e *echo.Echo, closeDB func(), err error) {
	if !cfg.API {
		// Serving only /health would pass every probe while serving nothing.
		if _, err := fs.Stat(webuiFS, "index.html"); err != nil {
			return nil, nil, errors.New("ui: this binary has no embedded web UI (build it with make snapshot)")
		}
		// No database to wait for: once the UI is served, the server is ready.
		ready := func(context.Context) error { return nil }
		return api.New(*cfg, log, api.Handlers{WebUI: webuiFS, Ready: ready}, api.Services{}), func() {}, nil
	}
	db, err := repository.NewDB(ctx, cfg.DB)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if err != nil {
			db.Close()
		}
	}()
	if cfg.DB.Migrate {
		n, err := migrations.Up(ctx, db.Pool)
		if err != nil {
			return nil, nil, fmt.Errorf("migrate: %w", err)
		}
		log.Info("database migrated", "applied", n)
	}
	if e, err = newRouter(ctx, cfg, log, db); err != nil {
		return nil, nil, err
	}
	return e, db.Close, nil
}

// newRouter wires every repository, service and handler on db into the API.
func newRouter(ctx context.Context, cfg *config.Config, log *slog.Logger, db *repository.DB) (*echo.Echo, error) {
	userRepo := repository.NewUserRepo(db)
	companyRepo := repository.NewCompanyRepo(db)
	teamRepo := repository.NewTeamRepo(db)
	flagsetRepo := repository.NewFlagsetRepo(db)
	flagRepo := repository.NewFlagRepo(db)
	versionRepo := repository.NewFlagVersionRepo(db)
	auditRepo := repository.NewAuditRepo(db)

	authSvc, err := service.NewAuthService(ctx, *cfg, userRepo, companyRepo)
	if err != nil {
		return nil, err
	}
	mono := !cfg.Server.MultiCompany
	companySvc := service.NewCompanyService(companyRepo, userRepo, auditRepo, mono)
	teamSvc := service.NewTeamService(teamRepo, userRepo, companyRepo, auditRepo)
	flagsetSvc := service.NewFlagsetService(flagsetRepo, auditRepo)
	flagSvc := service.NewFlagService(db, flagRepo, versionRepo, flagsetRepo, auditRepo)

	handlers := api.Handlers{
		Auth:      handler.NewAuthHandler(*cfg, authSvc, userRepo, teamSvc, companySvc),
		Companies: handler.NewCompanyHandler(companySvc, teamSvc),
		Teams:     handler.NewTeamHandler(teamSvc),
		Flagsets:  handler.NewFlagsetHandler(flagsetSvc),
		Flags:     handler.NewFlagHandler(flagSvc),
		Versions: handler.NewVersionHandler(
			service.NewVersionService(db, flagRepo, versionRepo, flagsetRepo, auditRepo)),
		Audit: handler.NewAuditHandler(service.NewAuditService(auditRepo, companyRepo)),
		Onboarding: handler.NewOnboardingHandler(
			service.NewOnboardingService(companyRepo, userRepo, auditRepo, mono)),
		Config: handler.NewConfigHandler(*cfg),
		WebUI:  webuiFS,
		Ready:  db.Pool.Ping,
	}
	services := api.Services{
		Auth: authSvc, Companies: companySvc, Teams: teamSvc, Flagsets: flagsetSvc, Flags: flagSvc,
		RateLimits: repository.NewRateLimitRepo(db),
	}
	return api.New(*cfg, log, handlers, services), nil
}

// newLogger builds the logger for log.level and log.format, which
// Config.Validate restricts to known values; anything else is an error here
// too, so a format the validator accepts can't silently fall back to JSON.
func newLogger(cfg config.LogConfig) (*slog.Logger, error) {
	opts := &slog.HandlerOptions{}
	if cfg.Level != "" {
		var lvl slog.Level
		if err := lvl.UnmarshalText([]byte(cfg.Level)); err != nil {
			return nil, err
		}
		opts.Level = lvl
	}
	switch cfg.Format {
	case "text":
		return slog.New(slog.NewTextHandler(os.Stderr, opts)), nil
	case "", "json":
		return slog.New(slog.NewJSONHandler(os.Stderr, opts)), nil
	default:
		return nil, fmt.Errorf("invalid log.format %q: expected json or text", cfg.Format)
	}
}
