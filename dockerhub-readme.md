# GO Feature Flag Studio

The web interface for [GO Feature Flag](https://gofeatureflag.org), the open-source feature flag
solution built on [OpenFeature](https://openfeature.dev).

GO Feature Flag already lets you evaluate flags from a file through the relay proxy and the
OpenFeature SDKs. The Studio adds the place where humans manage those flags: create and edit them
in a UI, organize them by team, control who can change what, and keep a history of every change.
Relay proxies (v1.59.2 or later) load their flagsets straight from Studio.

> 🚧 **Work in progress.** Studio is under active development: features, APIs and the data model
> can change at any time, and it is not ready for production use yet. Feedback is welcome on
> [GitHub](https://github.com/go-feature-flag/studio/issues) or
> [Slack](https://gofeatureflag.org/slack).

## Tags

<!-- x-release-please-start-version -->
- `0.1.0-beta.5`: pin a specific version, see all old versions in
  [releases](https://github.com/go-feature-flag/studio/releases).
- `latest`: the last stable (non-prerelease) release.
<!-- x-release-please-end -->

Images are built for `linux/amd64` and `linux/arm64` on `gcr.io/distroless/static-debian12:nonroot`.
The same images are published to `ghcr.io/go-feature-flag/studio`.

## Requirements

- **PostgreSQL 18 or later.** The server refuses to start on an older version and applies its
  schema migrations at startup (set `GOFF_STUDIO_DB_MIGRATE=false` to run them yourself).
- **An OpenID Connect provider** (Keycloak, Auth0, Okta, Google, ...) with a confidential client
  for Studio, whose redirect URL is `https://<studio host>/auth/callback`.
- **HTTPS in front of the server.** Session cookies are `Secure` by default.

## Quick start

The image holds one binary that serves both the API and the web UI on port `8080`.

<!-- x-release-please-start-version -->
```sh
docker run -p 8080:8080 \
  -e GOFF_STUDIO_DB_URL='postgres://user:pass@db:5432/goff?sslmode=require' \
  -e GOFF_STUDIO_OIDC_ISSUER=https://idp.example.com/realms/goff \
  -e GOFF_STUDIO_OIDC_CLIENTID=goff-studio \
  -e GOFF_STUDIO_OIDC_CLIENTSECRET=... \
  -e GOFF_STUDIO_OIDC_REDIRECTURL=https://studio.example.com/auth/callback \
  -e GOFF_STUDIO_AUTH_JWTSECRET=... \
  -e GOFF_STUDIO_AUTH_ADMINEMAILS=you@example.com \
  gofeatureflag/studio:0.1.0-beta.5
```
<!-- x-release-please-end -->

Log in with an email listed in `GOFF_STUDIO_AUTH_ADMINEMAILS` to become super admin and create your
company.

## Configuration

Every setting is an environment variable: `GOFF_STUDIO_` + the key in upper case with `.` replaced
by `_` (`auth.cookieSecure` → `GOFF_STUDIO_AUTH_COOKIESECURE`). You can also mount a YAML file and
pass it with `--config /path/to/config.yaml`.

| Variable | Default | Notes |
|---|---|---|
| `GOFF_STUDIO_DB_URL` | **required** | PostgreSQL DSN. |
| `GOFF_STUDIO_OIDC_ISSUER` | **required** | Issuer URL; its discovery document must be reachable at startup. |
| `GOFF_STUDIO_OIDC_CLIENTID` / `GOFF_STUDIO_OIDC_CLIENTSECRET` | **required** | |
| `GOFF_STUDIO_OIDC_REDIRECTURL` | **required** | `https://<studio host>/auth/callback`. |
| `GOFF_STUDIO_AUTH_JWTSECRET` | **required** | At least 32 characters; signs the session tokens. |
| `GOFF_STUDIO_AUTH_ADMINEMAILS` | (none) | Comma-separated super admin emails. |
| `GOFF_STUDIO_SERVER_PORT` | `8080` | |
| `GOFF_STUDIO_SERVER_TRUSTEDPROXIES` | (none) | CIDR ranges of your reverse proxies (client IP, forwarded scheme). |
| `GOFF_STUDIO_SERVER_MULTICOMPANY` | `false` | Multi-tenancy. |
| `GOFF_STUDIO_SERVER_DEFAULTTRACKEVENTS` | `true` | New flags start with `trackEvents` on. |
| `GOFF_STUDIO_AUTH_COOKIESECURE` | `true` | Only turn off for local http development. |
| `GOFF_STUDIO_LOG_LEVEL` / `GOFF_STUDIO_LOG_FORMAT` | `info` / `json` | |

The full list (pool sizes, sessions, cookies, running the UI and the API separately,
OpenTelemetry) is in the
[deployment guide](https://github.com/go-feature-flag/studio/blob/main/docs/deployment.md).

## Health checks

- `GET /health`: liveness, `200` while the process runs, with the running version.
- `GET /ready`: readiness, `503` while the database doesn't answer.

The container stops gracefully on `SIGTERM`.

## Links

- Source code: <https://github.com/go-feature-flag/studio>
- Deployment guide: <https://github.com/go-feature-flag/studio/blob/main/docs/deployment.md>
- GO Feature Flag: <https://gofeatureflag.org>

## License

[MIT](https://github.com/go-feature-flag/studio/blob/main/LICENSE)
