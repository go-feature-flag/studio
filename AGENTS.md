# AGENTS.md

GO Feature Flag Studio: the web UI + management API for [GO Feature Flag](https://gofeatureflag.org).
Released as betas (`0.1.0-beta.N`, see `CHANGELOG.md`): people run it, so breaking changes are still allowed
but must be explicit. See [Compatibility](#compatibility).

## Layout
- `server/management/` — Go module for the management API: `api/` (routes, middleware), `handler/`,
  `service/`, `repository/`, `model/`, `config/`, `db/migrations/`, `telemetry/`, `docs/` (generated swagger).
- `webui/` — frontend (Vite, React, Refine, pnpm). Run from `webui/`: `pnpm install`, `pnpm dev`,
  `pnpm exec eslint .`, `pnpm build`, `pnpm test:run`. CI: `.github/workflows/webui.yml`.
- `docs/deployment.md` — operator docs (config keys, migrations, relay proxy setup).
- `TODOS.md` — known follow-ups, ordered by priority (P0–P3).

## Commands (run from repo root)
- `make build` · `make vet` · `make test` (writes `<module>/coverage.out`) · `make lint` · `make tidy`
- `make dev` runs Postgres + Keycloak, the API and the UI; `CONTRIBUTING.md` has the logins and other targets.
- `make snapshot`: GoReleaser (`.goreleaser.yaml`) builds the binaries and images with the web UI embedded
  (`server/management/webui/dist/`, gitignored except the placeholder). `make build` stays UI-free.
- After changing a handler's swag annotations, regenerate from `server/management/`:
  `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init`. CI fails if `docs/` is stale.
- New Go module → add it to `ALL_GO_MOD_DIRS` in the `Makefile`.
- CI (`.github/workflows/server.yml`) runs vet, build, swagger check, test, lint; all must pass.

## Compatibility
While in beta, breaking changes are fine when they're worth it, but never silent. Prefer an additive change
when it costs about the same. When a change breaks one of the surfaces below, mark the commit and PR title
`feat(server)!:` (or `fix(...)!:`) with a `BREAKING CHANGE:` footer giving the upgrade steps, so release-please
lists it under breaking changes.
- **API** (`/api/v1`): renaming or removing a route, field or enum value, or making an optional field required.
  The web UI ships with the server, but scripts and relay proxies call the API too.
- **Config**: renaming or removing a config key or `GOFF_STUDIO_` env var, or changing its default.
  Document every new or changed key in `docs/deployment.md`.
- **Relay proxy**: a generated `goff-proxy.yaml` that relay proxies already deployed can't load.
- **Database**: the schema may change, but upgrades never lose data: add the next `NNNN_*.sql` in
  `db/migrations/` with a working `-- +goose Down`, and migrate existing rows (defaults or a backfill, not a
  `NOT NULL` column without one). Never edit a migration that is on `main`: installs that already ran it
  won't run it again. Migrations run at startup under an advisory lock, so keep them fast.

## Go conventions
- Go version comes from `server/management/go.mod`; prefer stdlib (`slices`, `maps`, `errors.Join`) over helpers.
- Lint config is `.golangci.yml`: funlen 90 lines / 50 statements, `lll`, `gocognit`, `gocyclo`, `gosec`, `revive`.
  Formatters: `gci`, `gofmt`, `goimports`. Fix lint findings, don't `//nolint` them without a reason.
- Reuse GO Feature Flag core (`github.com/thomaspoignant/go-feature-flag/modules/core`) for flag semantics
  instead of re-implementing them; document any rule where Studio is stricter than GOFF.
- Validation returns every problem at once (`errors.Join`), with messages naming the field
  (e.g. `server.port must be between 1 and 65535`).
- Config is loaded with koanf; env vars use the `GOFF_STUDIO_` prefix.
- JSON tags are camelCase; DB tags are snake_case.
- Comments explain *why* or a non-obvious invariant; no comments restating code.

## WebUI accessibility
- Every interactive control has an accessible name: a `<Label htmlFor>` (or `Field htmlFor`) when there is
  visible text, an `aria-label` otherwise. Icon-only buttons and `role="combobox"` triggers (Select, popover
  pickers) always need an `aria-label`: their visible text does not count as their name.
- `aria-label` text goes through i18n: `t("key")` with the key in `webui/src/i18n/locales/en.json`, never a
  string literal or a template string. A shared `ui/` component that can't call `t` takes the label as a prop.
- Storybook stories run axe in light and dark mode (`pnpm test:run`) and fail on any violation. Fix the
  component; disable a rule only for a third-party false positive, with the reason in a comment.

## Tests
- Every change ships with tests; Codecov requires 80% patch coverage.
- **Test list first.** Search for the tests that already cover each criterion before planning any. Then, for
  each test you'd add, find the closest existing test and extend it where it already sets up the case; a new
  test names that closest test and why it can't be extended.
- Test file next to the code (`foo.go` → `foo_test.go`), assertions with `testify/assert`.
- Default to table-driven tests: a `tests := []struct{ name string; ...; wantErr bool }` slice looped with
  `t.Run(tt.name, ...)`. Add a case to the table rather than writing a new test function.
- Use Go native fuzzing (`func FuzzXxx(f *testing.F)`) when a function takes untrusted or free-form input:
  parsers, validators, name/query checks, JSON payload decoding. Seed the corpus with the table cases
  (`f.Add(...)`), and assert invariants (no panic, valid input round-trips, rejected input returns an error).
  Commit any failing input found under `testdata/fuzz/` as a regression case. Run locally with
  `go test -fuzz=FuzzXxx -fuzztime=30s ./<pkg>`; `make test` replays the seed corpus only.
- Database tests use testcontainers and are **skipped** without Docker: check for `SKIP` before trusting a run.
- A migration that changes existing data gets an upgrade test in `db/migrations/migrations_test.go`: `UpTo` the
  previous version, insert rows, `Up`, assert them (see `TestUpdatedByUpgradeKeepsGoffConfig`).
- Assert the specific failing field/message, not just `err != nil`.
- Delete unreachable error paths rather than writing contrived tests for them.

## Code review
- Review this diff using Google's code review standard. First: does it improve overall code health?
  Then list blockers and optional nits separately. A [Compatibility](#compatibility) break that isn't marked
  `!` is a blocker.

## Commits & PRs
- Conventional Commits, scoped by area: `feat(server): …`, `fix(webui): …`, `test(server): …`, `docs: …`,
  `chore: …`. PR titles are linted for this. The squashed PR title becomes the `CHANGELOG.md` entry, so write it
  for users.
- Commit body: short bullet list of what changed and why.
- Fill `.github/pull_request_template.md` (what & why, how to test, linked issue).
- release-please owns `CHANGELOG.md`, the version strings and the swagger `@version`; don't edit them by hand.

## Follow-ups
- Issues found but out of scope go in `TODOS.md` under the matching priority (P0–P3), tagged with their `[Area]`,
  with the concrete failure and the suggested fix. Remove the entry when it's resolved.
