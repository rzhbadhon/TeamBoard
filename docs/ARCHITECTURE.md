# Architecture

Teamboard is one Go binary with an embedded React frontend and a single
SQLite database file. No external services are required.

## Principles

- **One binary, one database file.** The frontend is compiled into the Go
  binary with `go:embed`; SQLite runs in-process.
- **Server-side permissions.** Every rule lives in `internal/policy`, and the
  server enforces it. The UI only mirrors what the server decides.
- **Thin handlers, real services.** HTTP handlers parse/validate and map
  errors; business rules live in `internal/service`.
- **Low footprint.** Target under 50 MB of RAM at idle.

## Layout

```
cmd/teamboard        CLI entrypoint: serve, migrate, create-admin, seed
internal/
  config/            env configuration + defaults + validation
  db/                SQLite connection, goose runner, sqlc queries & schema
  store/             sqlc-generated data access (committed)
  auth/              argon2id, session/CSRF tokens, login rate limiter
  policy/            the permission matrix (the only place rules live)
  service/           business logic (auth, users, teams, seed)
  http/              Gin router, middleware, handlers, DTOs, static serving
migrations/          goose SQL migrations, embedded in the binary
web/                 React + Vite frontend; embed.go embeds web/dist
```

## Request flow

```
browser → Gin router → middleware (headers, session, auth, CSRF)
        → handler (DTO) → service → policy / sqlc → SQLite
        ← JSON { ... } or {"error":{"code","message"}}
```

The API lives under `/api/v1`. `GET /healthz` is the liveness probe. Any
non-API path falls back to the embedded SPA (`index.html`).

## Authentication and sessions

1. `POST /api/v1/auth/login` checks the rate limiter (per IP + username),
   looks the user up, verifies the argon2id hash and creates a session.
2. The session token is random (32 bytes). The cookie carries the token; the
   `sessions` table stores only its SHA-256 hash, plus a CSRF token, the user
   id and the expiry (7 days by default).
3. The cookie is `HttpOnly`, `SameSite=Lax`, `Path=/` and `Secure` when
   configured (default in production).
4. All state-changing requests must send `X-CSRF-Token`, compared in constant
   time with the token bound to the session. The frontend receives the token
   from `/auth/me` and the login response.
5. Passwords are hashed with argon2id (m=64 MiB, t=3, p=2, 16-byte salt).
6. A temporary password (`must_change_password`) only unlocks the
   change-password and logout endpoints. Everything else answers
   `403 password_change_required`.
7. Changing a password deletes every other session of that user. Disabling a
   user deletes all their sessions.

The rate limiter is in-memory; a restart clears it. That is acceptable for a
single-instance app, and it is documented here as a known limit.

## Permissions

`internal/policy` defines an `Actor` (user id, role, team) and answers every
permission question from the matrix in `docs/PLAN.md` §2: managing users and
teams, viewing teams, creating/editing/deleting tasks, viewing tasks, changing
task status, approving review → done, commenting, and posting/reading
announcements. Handlers and services never inspect roles directly.

Tests cover both the allowed and the forbidden case for each rule.

## Database

- SQLite via `modernc.org/sqlite` (pure Go, no CGO), WAL journal, foreign keys
  on, 5 s busy timeout, one pooled connection to keep writes simple and
  deterministic.
- Migrations are goose SQL files embedded from `migrations/` and run at
  startup (and by `teamboard migrate`).
- Data access is sqlc-generated code in `internal/store` from the queries in
  `internal/db/queries`. `internal/db/schema.sql` is the schema snapshot sqlc
  reads; the migrations are the runtime source of truth and both must be kept
  in sync.
- IDs are integers; timestamps are stored in UTC and rendered in the
  configured time zone by the UI.

## Frontend

React 19 + Vite + TypeScript + plain CSS. Design tokens (every colour,
radius, shadow, space step and type size) live in `web/src/styles/tokens.css`
and are the only place a colour value may appear; shared UI components live in
`web/src/components/ui/`. All user-facing strings live in
`web/src/i18n/strings.ts` so translations can be added later. Fonts (Inter,
Noto Sans Bengali) are self-hosted through `@fontsource` packages, never a
CDN. Icons are lucide-react at 18px, stroke 1.75.

- **Dev:** `npm run dev` serves the app on :5173 and proxies `/api` and
  `/healthz` to the Go server on :8080.
- **Production:** `npm run build` writes `web/dist`, which `web/embed.go`
  embeds into the binary. A fresh clone without a frontend build still
  compiles (the embed matches the committed `.gitkeep`) and the server answers
  503 on `/` until the frontend is built.

## Error format

All API errors share one shape:

```json
{ "error": { "code": "validation_error", "message": "name is required" } }
```

Codes map to HTTP statuses: `invalid_credentials`/`unauthorized` → 401,
`forbidden` → 403, `not_found` → 404, `conflict` → 409,
`validation_error` → 400, `rate_limited` → 429, `internal_error` → 500.

## Security headers

CSP (`default-src 'self'`, no inline scripts; inline styles allowed because
React tooling sets style attributes), `X-Content-Type-Options: nosniff`,
`X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`,
`Permissions-Policy`, `Cross-Origin-Opener-Policy`, and HSTS when running
production with secure cookies.

## Tasks, weeks and status flow

- A task belongs to a team and an assignee of that team. `week_start` is the
  start date of the task's week: the week of its due date, or the week it was
  created without one.
- Week rules live in `internal/week`: configurable week start (Sunday by
  default), working days (Sun–Thu), and overdue = due date strictly before
  today in the configured time zone and status ≠ done.
- Board and My Week lists show the selected week plus unfinished tasks from
  earlier weeks (carry-over). Finished tasks from earlier weeks disappear.
- Statuses: `todo → doing → blocked/review → done`. A move to `blocked`
  requires a reason, `done` is only reached through approval of a `review`
  task by the team's lead or an admin, and reopening a done task is reserved
  for leads/admins.
- Every status change, assignment and edit is written to the `activity`
  table and shown in the task drawer.

## Dashboard, announcements and notifications

- The overview is admin/viewer only (`Actor.CanViewDashboard`). Its four total
  cards and per-team progress are computed from the very same `ListTasks`
  result that backs `GET /tasks?bucket=…`, so the numbers cannot drift.
- Buckets overlap: `overdue` counts any task past due and not done, including
  blocked ones. `needs_attention` shows up to 10 blocked or overdue tasks.
- Announcements carry an audience (`team`, `leads`, `everyone`) checked by the
  policy package; `announcement_reads` tracks seen-by counts per user.
- Notifications are generated as side effects of task creation, comments, a
  lead returning a task from review, and new announcements. They never break
  the underlying action. Disabled users receive none.
- The notification bell polls `/notifications` every 30 s only while the tab
  is visible (`useVisiblePolling`), keeping idle traffic near zero.

## Files and packaging

- Uploads live in `internal/files`: extension allow-list, MIME sniffing,
  random 64-hex-char stored names and 0600 file mode. Download paths are
  validated to block traversal, served only after the service checks the
  task permission, and always with `Content-Disposition: attachment`.
- `teamboard backup` uses SQLite `VACUUM INTO` for a consistent snapshot of a
  live WAL database and copies the uploads folder plus a manifest. Restore
  scripts stop first and ask for confirmation.
- The Docker image builds the frontend and the Go binary in separate stages,
  runs as `nonroot` on distroless, stores data in `/data`, and uses
  `teamboard healthcheck` as its HEALTHCHECK (no shell in the final image).
- GoReleaser builds five target combinations (linux/darwin/windows ×
  amd64/arm64); the tag workflow also publishes a GHCR image.
- Self-hosting files live in `deploy/`: a binary/systemd/Caddy/Docker guide,
  a hardened unit (`NoNewPrivileges`, `ProtectSystem=strict`, `MemoryMax`),
  daily backup units with 14-day retention, and a Caddy HTTPS example. The
  app binds to `127.0.0.1` by default; the port is configurable.
- `scripts/preflight.sh` performs read-only checks; `scripts/e2e-deploy.sh`
  exercises install → admin → login → API write → backup in a clean Linux
  container on CI.
- `teamboard serve --pprof 127.0.0.1:6060` (refused in production) exposes Go
  pprof for local profiling; a soak test keeps the dashboard heap under 40 MB
  after 5,000 requests.
- `teamboard seed` refuses to run in production and prints a random password
  per demo account once; `teamboard dev-reset` (development only) wipes and
  re-seeds the local database.

## Testing

- Go: unit tests per package and HTTP integration tests with `httptest`
  against a real temporary SQLite database (`internal/http/*_test.go`).
- Frontend: Vitest for pure logic.
- CI (`.github/workflows/ci.yml`): `go vet`, golangci-lint, `go test -race`,
  govulncheck, then frontend lint, typecheck, tests, build and `npm audit`.

## Phases

This document describes the final shape and the project is complete at
v1.0.0: auth and policy, People/Teams, tasks and board, overview,
announcements, notifications, attachments, packaging and the self-hosting
package. See `docs/PLAN.md` for the phase history and roadmap.
