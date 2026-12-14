# TODOs

Known follow-ups, most important first. Each item is tagged with the area it touches.

- **P0** — security holes and deploy blockers.
- **P1** — correctness bugs users will hit.
- **P2** — hardening, hygiene and decisions with a safe workaround.
- **P3** — nice to have, or blocked on something else.

## P0 — Security holes and deploy blockers

_Nothing open._

## P1 — Correctness bugs

- [ ] **[Server] Reject flag payloads with duplicate or case-variant keys.** `preparePayload` validates the raw bytes as `encoding/json` reads them (keys match case-insensitively, the last one wins), but stores the bytes re-marshalled by `orderedObject` (first position, last value), and the relay proxy reads them through jsonb (duplicates dropped, keys reordered). So the flag the relay proxy serves can differ from the one Studio validated:
  - `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"off"},"targeting":[{"query":"beta eq true","variation":"on"}],"Targeting":[]}` validates with no targeting rule, but jsonb orders `Targeting` first, so the relay proxy serves the rule Studio never checked (query cost limits included).
  - `{"targeting":[],"variations":{"on":true,"off":false},"defaultRule":{"variation":"off"},"Targeting":[],"targeting":[{"query":"beta eq true","variation":"on"}]}` validates with the rule, but is stored as `{"targeting":[rule],…,"Targeting":[]}`, which Go then reads with no rule.
  - `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},"diſable":true,"disable":null}` validates (`encoding/json` folds `ſ` to `s` and the last key, `null`, wins), but the `goff_flags` view's `|| {"disable": …}` only replaces the exact key `disable`, so the relay proxy decodes `diſable: true` and serves the flag disabled.

  The home dashboard reads payloads through jsonb like the relay proxy, so duplicate and case-variant keys resolve the same way there, except for the view's exact-key `disable` override (third payload: the dashboard calls the flag stale). Fix: reject keys that are duplicates or equal under `encoding/json`'s folding (`bytes.EqualFold`-like: `ſ`→`s`, `K`→`k`, so ASCII lowercasing isn't enough) at every level in `ParseFlagPayload`, or re-validate the bytes actually stored, read back as jsonb.

## P2 — Hardening and hygiene

- [ ] **[WebUI] Keep delete/remove dialogs open until the request finishes.** The confirm button in `ConfirmDeleteDialog` (`src/components/`) and the remove dialogs in `pages/company/members.tsx`, `teams.tsx` and `team-members-card.tsx` is a Radix `AlertDialogAction`, which closes the dialog on click. The "Deleting…/Removing…" state never shows, and on an API error the dialog is already gone (the flagset delete makes the user retype the name). Call `e.preventDefault()` in the confirm handler and close on success; the current tests assert today's behaviour and need updating with the fix.
- [ ] **[WebUI] Fix the dialog/button a11y warnings seen in tests.** `flag-detail-history-tab.tsx` nests the Revert `<Button>` inside the row's `<button>` (invalid HTML, React warns); make the row a `div role="button"` or move Revert out. `flag-wizard.tsx` has no `DialogTitle` (wrap the "New flag" heading) and the "Generate API key" dialog in `settings-api-keys-tab.tsx` has no `DialogDescription`; Radix warns about both.

- [ ] **[WebUI] Fix the unused query-builder editors before a field needs them.** In `components/react-querybuilder-shadcn-ui/`: the radio branch of `ShadcnUiValueEditor.tsx` renders `<Label>Default</Label>` for every option instead of `v.label`, and uses `id={v.name}` (duplicate ids across rules); `ShadcnUiValueSelector` with `multiple` only reads a comma-separated string but writes back `MultiSelect`'s `string[]`, so after the first toggle the selection is lost (join on the way out or accept arrays on the way in); and it never passes `disabled` to `MultiSelect`, which has no such prop, so read-only rules stay editable. No field uses radio or multiselect today; the tests record the current behaviour.
- [ ] **[Roles] Keep a team's explicit admin when its admin leaves the company.** `CompanyRepo.RemoveMember` deletes the user's `team_members` rows on every team of the company without the team last-admin guard and without locking the `teams` rows, so removing a team's only explicit admin from the company, or doing it while another admin of that team is demoted, leaves the team with no explicit admin (company admins still inherit admin, so it stays manageable). Refuse the removal with a 409 naming the teams it would leave admin-less (locking those `teams` rows `FOR NO KEY UPDATE` first, as `adminGuard` does), or ask for a replacement admin.
- [ ] **[Tests] Run the Storybook axe checks on each story's loaded state.** The `storybook` and `storybook-dark` Chromium projects run axe as soon as a story renders, without waiting for its fixture data, so a story whose data loads asynchronously is only checked in its loading state and an a11y violation in its loaded content passes CI. Reuse the smoke test's wait (`waitForStory` in `src/stories.test.tsx`) or give those stories `play` functions that wait for their loaded content before axe runs.
- [ ] **[Exporters] Let a Kafka exporter authenticate.** `model.Exporter` only carries the Kafka `topic` and `addresses`, so the relay proxy can't reach a broker that needs SASL or TLS (most managed Kafka): the relay proxy takes those in `kafka.config`, a raw Sarama config. Add the few settings people need (`net.sasl.enable`, `mechanism`, `user`, `password`, `net.tls.enable`) as exporter fields sent under `kafka.config`, rather than a free-form object.

## P3 — Nice to have or blocked

- [ ] **[WebUI] Self-host the fonts.** `webui/index.html` loads Poppins and JetBrains Mono from Google Fonts, so every page view sends the user's IP to Google (a GDPR complaint in the EU) and an air-gapped install renders fallback fonts. The server's CSP (`api/webui.go`) allows `fonts.googleapis.com` and `fonts.gstatic.com` only for this. Bundle them with `@fontsource/poppins` and `@fontsource/jetbrains-mono`, then drop both hosts from the CSP.
- [ ] **[WebUI] Remove Refine's leftover meta tags.** `webui/index.html` still has the `og:image`/`twitter:image` meta pointing at `refine.dev/img/refine_social.png` and the template comment mentioning `npm dev`/`yarn start`; link previews of a Studio URL show Refine's image. Replace them with a Studio image or delete them.
- [ ] **[CI] Pin the actions in `webui.yml` by commit hash.** `actions/checkout@v7`, `pnpm/action-setup@v6`, `setup-node@v7` and `codecov-action@v7` use mutable tags, unlike `server.yml` and `ci.yml`. A retagged action would run in CI with the Codecov token. Pin them like the other workflows.

- [ ] **[Server] Feed the parts of the home dashboard the API can't serve yet.** `webui/src/pages/home/` ships a frontend-only v1 that leaves out several things from the design:
  - **Distinct actors.** The "by N people" line needs the number of distinct actors over 7 days; add it to `GET /teams/:id/dashboard`.
  - **Missing concepts.** There is no data at all for:
    - retriever sync status per flagset ("Synced / Retrying")
    - evaluation telemetry ("no evaluations in 14 days")
    - pausing a rollout

- [ ] **[Notifiers] Send a test message from the notifier dialog.** The design has a "Send test message" button, left out because it needs `POST /flagsets/:id/notifiers/test` making outbound requests from Studio to user-given URLs. Add it with SSRF guards (block private and link-local addresses, short timeout, no redirects) and reuse the relay proxy's payload shape.
- [ ] **[Server] Add an optional `server.publicUrl` once Studio builds links outside a request.** Today every URL comes from the caller: the webui calls a relative `/api/v1`, the relay proxy snippet uses `window.location.origin`, and relay proxy retriever URLs use the request's scheme and `Host`. That breaks as soon as Studio sends links with no request to read from (notifier messages linking back to a flag, emails). Add `server.publicUrl` (`GOFF_STUDIO_SERVER_PUBLICURL`, an absolute http(s) URL) and default `oidc.redirectUrl` from it, so admins don't repeat the public host. Keep relay proxy retriever URLs request-derived, since relay proxies often reach Studio on an internal address; use the public URL there only as a fallback.
- [ ] **[Roles] Rename `User.Role()`.** It returns a `CompanyRole`, while `Role` is also the name of the team role type, so callers can mix the two up. Something like `CompanyRoleOrEmpty()` is clearer.
- [ ] **[Roles] Fill two test gaps.** No `AtLeast` test checks that an unknown role (e.g. `Role("owner").AtLeast(RoleViewer)`) is denied, for team or company roles. `TestNewMeResponse` doesn't cover a user with `CompanyID` set but `CompanyRole` nil, which would return `company.role: ""`; the `users_company_role_pair` CHECK rules that state out in the DB, but the Go side has no test for it.
- [ ] **[Handlers] Make the `params` test helper reject an odd argument count.** A trailing key without a value is dropped silently, so a test can pass with an empty path param.
- [ ] **[Flag evaluation] Guard against a nil request.** `EvaluateFlag` reads `req.EvaluationContext` without a nil check, so a nil `*EvaluateFlagRequest` panics. The only caller always passes a request today; add a check (or take the struct by value) if another caller shows up.
- [ ] **[Flag evaluation] Test a percentage rule with no targeting key.** It only exercises the core engine's behaviour, not code in this package.
- [ ] **[Dev scripts] Stop pinning the dev port to 8080.** `.env.example`'s `GOFF_STUDIO_OIDC_REDIRECTURL` assumes `goff.local:8080`, so `GOFF_STUDIO_SERVER_PORT=9000` breaks the login callback. Derive the redirect URL from the port in `dev.sh` if other ports are needed (the Keycloak realm already accepts any port).
- [ ] **[Database] Add a company join date if the UI shows one.** `CompanyMember.CreatedAt` can only come from `users.created_at`, so "joined" would mean "account created". Add a `company_joined_at` column when a screen needs the real date.
- [ ] **[Repo] Update `AGENTS.md` once Studio has a working version.** It still describes a work in progress: `webui/` is listed as "not created yet" and it says no backward-compat shims are needed. When the API and UI ship, refresh the layout, commands and compatibility rules.
- [ ] **[WebUI] Work around cmdk's combobox ARIA.** cmdk's input always sets `aria-expanded="true"` and points `aria-controls` at its list, overriding our props (`home/index.tsx` and `tag-input.tsx` keep an empty hidden list mounted for that). When a search matches nothing, the tag filter, member picker and query-builder field selector show an empty `role="listbox"`, which axe rejects (no story covers that state). Fix upstream or render the "no match" text outside the list.
