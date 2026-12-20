# narfy-market

The prediction market of the **Narfsquad ebacklash International Gaming Germany e.V.**
Log in with Discord, get **Copium** (the house currency), and bet on anything.

![Landing page with the 3D Copium coin](docs/screenshots/landing.png)

- **Yes / No markets** – pari-mutuel: the winning side splits the whole pool by stake.
- **Guess-the-number markets** – everybody locks in a guess. The pool is split by
  `stake × 0.5^(|guess − result| / tolerance)`, so the closer you are, the more you get.
- Bets can be **topped up but never withdrawn**.
- Everybody gets a **free stake** in every market (`FREE_STAKE`, 50 Copium by default, 0 turns
  it off), even with an empty balance. It only counts towards the first bet there, winnings are
  paid out in full, refunds only return what you paid yourself.
- Markets can carry up to 5 **tags**. The markets page filters by them, lists open markets you
  have not bet on first, then the ones awaiting a result, and keeps settled ones in the history.
  Sort by newest (default), closing time, your bet or pool size.
- Anyone can **suggest** a market, admins review, edit, approve or reject it, and
  **resolve** ("auflösen") or cancel it, which pays out or refunds atomically.

## Screenshots

| Markets and leaderboard | Yes / No market |
| --- | --- |
| ![Open markets next to the leaderboard](docs/screenshots/markets.png) | ![Odds chart and bet panel of a yes / no market](docs/screenshots/market-yes-no.png) |
| **Guess-the-number market** | **Portfolio** |
| ![Histogram of all guesses and the crowd estimate](docs/screenshots/market-number.png) | ![Balance, bets and transactions of a user](docs/screenshots/portfolio.png) |
| **Admin: review suggestions** | |
| ![Suggested markets waiting for approval](docs/screenshots/admin.png) | |

## Project structure

```
narfy-market/
├── cmd/narfy/            main.go only: API annotations for swag, calls app.Run
├── api/openapi/          generated OpenAPI spec (swag), served at /api/docs
├── internal/
│   ├── app/              composition root: config, wiring, router, health checks, shutdown
│   ├── market/           markets, bets, settlement and user suggestions
│   ├── auth/             Discord login, sessions, RequireUser/RequireAdmin middleware
│   ├── user/             me, ledger, leaderboard, Copium grants
│   ├── domain/           shared business errors and enum types
│   └── platform/         infrastructure shared by all features
│       ├── store/        SQLite: migrations, SQL queries, sqlc generated code, transactions
│       ├── webhook/      delivers messages to an external endpoint
│       ├── httpx/        JSON decoding + validation, problem+json errors
│       └── metrics/      Prometheus metrics
├── pkg/payout/           reusable, dependency free pari-mutuel math
├── website/              React 19 + Vite + Tailwind + TanStack Query + three.js
├── monitoring/           Prometheus config, alert rules, Grafana dashboard
├── deploy/               Dockerfiles for the backend and website images
├── dev/                  local Docker Compose stack
├── docs/screenshots/     images for this README
└── .github/              check, image and PR title workflows
```

### How the backend packages depend on each other

The Go code is organised by feature: everything about markets lives in
`internal/market`, from the HTTP handler to the service and its tests. A
package only gets its own directory when more than one package uses it,
everything with a single consumer lives next to that consumer (the Discord
client in `auth`). `internal/app` wires everything together, `cmd/narfy`
only starts it. Imports only ever point
"down", so import cycles cannot happen:

```
cmd/narfy ──► app ──► market, user, auth
                │  all features ──► auth   (current user, middleware)
                ▼
      domain, platform/{store, metrics, webhook}, gokit
```

- HTTP helpers, problem+json errors, SQLite setup, middleware, health checks
  and the metrics registry come from [gokit](https://github.com/SoWieMarkus/gokit).
  Business errors (`apperr`) live in the package that returns them.
- Features never import each other, except `auth` for the logged in user.
- A feature that needs another feature's *data* uses `store` directly: there is
  one store with all queries, not a repository per service.
- If two features ever need each other's *logic*, that logic moves down into a
  shared package instead of creating a cycle (Go refuses to compile cycles anyway).

## Quick start

Needs Docker.

```bash
make up     # docker compose -f dev/docker-compose.yml up --build -d
```

| What        | URL                                         |
| ----------- | ------------------------------------------- |
| App         | http://localhost:3000 (dev login enabled)   |
| API docs    | http://localhost:3000/api/docs/index.html   |
| Grafana     | http://localhost:3001 (admin / admin)       |
| Prometheus  | http://localhost:9090                       |
| Metrics     | `backend:9091/metrics` (internal only)      |

The landing page shows a **dev login** form while `DEV_LOGIN_ENABLED=true`.
Tick "admin" to see the admin area.

### Hot reload development

```bash
make backend     # go run with dev login on :8080, data in ./narfy.db
make website     # vite on :5173, proxies /api to :8080
```

### Discord login

1. Create an application at <https://discord.com/developers/applications>.
2. Under OAuth2 add the redirect `<PUBLIC_URL>/api/v1/auth/discord/callback`
   (e.g. `http://localhost:3000/api/v1/auth/discord/callback`).
3. `cp .env.example .env` and fill in `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET`
   and your own Discord user id in `ADMIN_DISCORD_IDS`.
4. Set `DISCORD_GUILD_ID` to the id of the Narfsquad server (Discord developer
   mode on, right click the server, "Copy Server ID"). Only its members can log
   in, everyone else is sent back with a "members only" message. The login
   then also asks for the `guilds.members.read` permission, and names in the app
   use the server nickname. Membership is checked at login, a session stays
   valid for `SESSION_TTL` (30 days) even if someone leaves the server.

### Webhook

Set `WEBHOOK_URL` and `WEBHOOK_TOKEN` to get a `POST` whenever a market is opened
(created by an admin or an approved suggestion) or resolved. The token is sent
unchanged in the header named by `WEBHOOK_TOKEN_HEADER` (default `X-Webhook-Token`).
If the receiver wants a prefix like `Bearer `, put it in the token.

The body is a finished Discord message in German, the bot only has to post it:

```json
{ "text": "🏁 **Markt aufgelöst: Who wins?**\nErgebnis: **Blue**\n🏆 Gewinner:\n- <@123456> bekommt 200 Copium\nhttps://market.example/markets/1" }
```

- Messages stay below Discord's limit of 2000 characters and list the 5 biggest payouts.
- Winners are mentioned. Text written by users is escaped, so it cannot ping anybody.
- Any `2xx` is a success. Network errors, `429` and `5xx` are tried up to 3 times, so a
  message can arrive twice if the receiver answers too late (5 seconds). After that, or if
  the app stops in between, it is lost (failed deliveries are logged). Redirects are not
  followed.
- Cancelled markets send nothing.

## Backend

Go, [chi](https://github.com/go-chi/chi), SQLite via the pure Go [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) driver (no cgo),
[sqlc](https://sqlc.dev), [goose](https://github.com/pressly/goose),
[validator](https://github.com/go-playground/validator), [swag](https://github.com/swaggo/swag).

- **SQLite.** The whole database is one file (`DATABASE_PATH`, `/data/narfy.db` in
  Docker). WAL mode, foreign keys and a busy timeout are set on every connection.
  Back up the `app-data` volume, or stream it with [Litestream](https://litestream.io).
- **SQL first.** Queries live in `internal/platform/store/queries/*.sql`, sqlc generates
  type safe Go next to them in `internal/platform/store`. No ORM.
- **Layers.** Handlers decode + validate DTOs and map to services. Services own
  business rules and transactions and return `domain.Error`s. The API layer maps
  those to [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) `application/problem+json`.
- **Auth.** Discord OAuth2 (state cookie against CSRF) → opaque session token in
  an `HttpOnly`, `SameSite=Lax` cookie. Only the SHA-256 of the token is stored.
- **API docs.** Generated from handler annotations, served at `/api/docs/`.
  `make generate` refreshes both sqlc and swagger output, CI fails if it is stale.

### How money stays safe

| Concern                       | Mechanism                                                                                   |
| ----------------------------- | ------------------------------------------------------------------------------------------- |
| Never negative balances       | `CHECK (balance >= 0)` and a conditional `UPDATE … WHERE balance >= amount`                 |
| Double submits / retries      | `Idempotency-Key` header, `UNIQUE (user_id, idempotency_key)` on wagers                     |
| Betting while resolving       | every write transaction starts with `BEGIN IMMEDIATE`, so transactions are fully serialized |
| Changing a numeric guess      | upsert only matches when the guess is identical (`IS NOT DISTINCT FROM`)                    |
| Rounding losing/creating coins| `pkg/payout` uses exact rationals + largest remainder; payouts always sum to the pool       |
| Auditability                  | append-only `wagers` and `ledger_entries` (every balance change with `balance_after`)       |

### Tests

```bash
make test
```

Service tests run against a real SQLite database (a fresh file per test, nothing to set up),
including a concurrency test that fires 25 parallel bets at a 1000 Copium balance. An
end-to-end test in `internal/app` drives the API over HTTP, from login to payout.

### Metrics

`narfy_http_requests_total`, `narfy_http_request_duration_seconds`,
`narfy_wagers_placed_total`, `narfy_copium_wagered_total`, `narfy_copium_paid_out_total`,
`narfy_markets_settled_total`, `narfy_logins_total`, `narfy_db_pool_*`, `narfy_build_info`
plus Go runtime metrics. Grafana ships with a provisioned overview dashboard,
Prometheus with alert rules (`monitoring/alerts.yml`).

## Website

React 19, TypeScript (strict), Vite, Tailwind CSS 4, TanStack Query, React Router,
Recharts and react-three-fiber. Linting with [oxlint](https://oxc.rs/docs/guide/usage/linter)
(type aware, React hooks rules), formatting with [oxfmt](https://oxc.rs/docs/guide/usage/formatter)
(including Tailwind class sorting).

- Landing page with a 3D Copium coin (lazy loaded, so three.js only ships when needed).
- A coin fountain rains down after every successful bet (respects `prefers-reduced-motion`).
- Odds chart over time for yes/no markets, stake weighted guess histogram with
  crowd estimate for numeric markets, payout preview before you bet.
- English and German (i18next). The browser language decides at first, the switch in
  the header is remembered. Texts live in `website/src/i18n/{en,de}.ts`, a missing or
  misspelled key is a type error. API errors are translated by their `code` in `de.ts`.

## CI/CD

- **Checks** (`backend.yml`, `website.yml`): run on PRs and on `main`, each only
  when its own files change. Backend: golangci-lint, generated-code drift check,
  tests with race detector. Website: npm signature audit, oxfmt, oxlint (type
  aware), tsc, vitest, build.
- **Images** (`release-backend.yml`, `release-website.yml`): build and push to GHCR
  when the sources change on `main` (`:latest`, `:main`, `:sha-…`), or when started
  by hand. They run alongside the checks and do not wait for them.
- **PR titles** must follow [Conventional Commits](https://www.conventionalcommits.org)
  (`feat(website): …`), since squash merges use them as the commit message.
- **Renovate** groups and automerges safe updates, including the tool versions in CI.

### Repository setup checklist

1. Branch protection on `main`: require PRs, squash merge only. Do not make
   `Backend` or `Website` required checks: a PR that does not touch their files never
   starts them and would wait forever.
2. Install the [Renovate app](https://github.com/apps/renovate).
