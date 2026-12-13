# GO Feature Flag Studio

<p align="center">
    <img src="https://img.shields.io/badge/status-work%20in%20progress-orange" alt="Status: Work in progress" />
    <a href="https://codecov.io/gh/go-feature-flag/studio"><img src="https://codecov.io/gh/go-feature-flag/studio/branch/main/graph/badge.svg" alt="codecov" /></a>
    <a href="https://gofeatureflag.org/slack"><img src="https://img.shields.io/badge/join-us%20on%20slack-gray.svg?longCache=true&logo=slack&colorB=green" alt="Join us on slack"></a>
    <a href="https://github.com/sponsors/thomaspoignant"><img src="https://img.shields.io/github/sponsors/thomaspoignant?logo=GitHub%20Sponsors" alt="Sponsors"></a>
    <a href="https://github.com/thomaspoignant/go-feature-flag/blob/main/LICENSE"><img src="https://img.shields.io/github/license/thomaspoignant/go-feature-flag" alt="License"/></a>
    <a href="https://www.greptile.com/?utm_source=oss_badge&utm_medium=readme&utm_campaign=greptile_for_open_source"><img src="https://www.greptile.com/badge.svg" alt="License"/></a>
</p>

> 🚧 **We are currently building this.** The Studio is under active development:
> features, APIs and the data model can change at any time, and it is not ready
> for production use yet. Feedback and contributions are welcome!

## What is it?

GO Feature Flag Studio is the web interface for
[GO Feature Flag](https://gofeatureflag.org), the open-source feature flag
solution built on [OpenFeature](https://openfeature.dev).

GO Feature Flag already lets you evaluate flags from a file through the relay
proxy and the OpenFeature SDKs. The Studio adds the place where humans manage
those flags: create and edit them in a UI, organize them by team, control who
can change what, and keep a history of every change.

## Try it

The [`compose.yaml`](compose.yaml) at the root of this repository starts the
published Studio image with PostgreSQL, a pre-configured Keycloak and a relay proxy:

```sh
docker compose up -d
```

Open http://localhost:8080 and log in as `admin@local` / `admin` (a super admin)
or `user@local` / `user`. The database starts with a demo company, flagset and flag,
which the relay proxy serves at http://localhost:1031 (the URL the flag code samples use)
with the API key `goff_demo_api_key`:

```sh
curl -X POST http://localhost:1031/ofrep/v1/evaluate/flags/my-first-feature-flag \
  -H 'Authorization: Bearer goff_demo_api_key' -H 'Content-Type: application/json' \
  -d '{"context":{"targetingKey":"user-1"}}'
```

Run `docker compose down -v` to stop it and wipe the data.
These are demo settings, not for production.

## Requirements

- **PostgreSQL 18 or later.** The schema uses `uuidv7()` and virtual generated
  columns, both new in PostgreSQL 18; the server refuses to start on an older
  version. It applies its migrations at startup (set `GOFF_STUDIO_DB_MIGRATE=false`
  to run them yourself).

See the [deployment guide](docs/deployment.md) for configuration, reverse proxies and cookies.

## License

MIT
