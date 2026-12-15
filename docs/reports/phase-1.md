# Teamboard – Phase 1 report

## Summary

Phase 1 is complete: Teamboard now has its Go/Gin + SQLite foundation, embedded
goose migrations, a sqlc-generated store, argon2id auth with server-side
sessions, CSRF, login rate limiting and security headers, a centralized policy
package, admin People/Teams management, and a React shell that is embedded into
the single binary. Docs, CI, Dependabot and the open-source files are in place.

## Checklist

- [x] Go module, Gin server, folder layout from section 6
- [x] Config from env + `.env.example` + `docs/CONFIGURATION.md`
- [x] SQLite connection (WAL, FK), goose migrations embedded, sqlc set up
- [x] Tables: users, teams, sessions, settings
- [x] argon2id, sessions, CSRF, login rate limit, security headers
- [x] CLI: `serve`, `migrate`, `create-admin`, `seed`
- [x] Login, logout, forced password change
- [x] `internal/policy` with role checks + tests
- [x] People page (Admin): add, edit role/team, reset password, disable
- [x] Teams: create, rename
- [x] React app with Vite, router, sidebar layout, design tokens, self-hosted fonts
- [x] Frontend embedded into Go binary; dev mode with Vite proxy
- [x] Each role lands on its home page (Phase 2–3 screens are honest placeholders)
- [x] Seed: fake demo users (one per role) and teams Development, Interns, Operations
- [x] Open-source files: README, LICENSE, CONTRIBUTING, CODE_OF_CONDUCT, SECURITY, CHANGELOG, templates, `.editorconfig`, `.gitattributes`, `.gitignore`
- [x] `Taskfile.yml` tasks: dev, build, test, lint, seed
- [x] CI workflow: Go lint/vet/test, govulncheck, frontend lint/typecheck/test/build
- [x] Dependabot config
- [x] `docs/ARCHITECTURE.md` first version

## Advisor notes applied

- none received

## Decisions I made

- **Plan file name** → renamed `docs/TEAMBOARD_PLAN.md` to `docs/PLAN.md`, as the plan's own header requests.
- **Announcements policy** → the viewer cell "Leads or everyone" is read as audience choices: admin posts anywhere, lead only to their team, viewer to "leads" or "everyone", member never. Only policy is implemented; UI comes in Phase 3.
- **Admin home** → Overview, like the viewer, because admins oversee all teams.
- **Session storage** → cookie carries a random token; the DB stores only its SHA-256 hash plus the session-bound CSRF token.
- **Rate limiter** → in-memory sliding window keyed by IP + username (10 per 15 min). Restarts clear it; documented as a single-instance limit.
- **SQLite pooling** → one connection for deterministic pragmas and no write contention at this scale.
- **Password flows** → admin-created/reset passwords must be changed on next login; the first admin from `create-admin` keeps the password they chose.
- **Team assignment** → leads/members must have exactly one team; admins/viewers never do.
- **Admin safety** → the last enabled admin cannot be demoted/disabled, and nobody can disable their own account.
- **CSRF** → session-bound token returned by `/auth/me`, required in `X-CSRF-Token` on every write.
- **Fonts** → `@fontsource` packages (self-hosted, no CDN), Latin subsets for Inter/Space Grotesk plus Bengali for Noto Sans Bengali.
- **Go package scope** → `./cmd/... ./internal/... ./migrations/... ./web` because an npm dependency ships Go code under `web/node_modules`.
- **Cookie flag** → `Secure` defaults on in production and off in development so local HTTP works.

## Tests and checks

- Go tests: 48 test functions, all passing. Coverage: auth 92.2%, config 81.2%, db 50.0%, http 85.2%, policy 81.1%, service 78.6% (store is generated code).
- `go vet`: clean. `golangci-lint`: 0 issues.
- Frontend: eslint clean, `tsc --noEmit` clean, vitest 8/8 passed, Vite build OK (283.7 kB JS, 87.9 kB gzipped).
- `govulncheck`: no vulnerabilities after pinning Go 1.26.12 and quic-go 0.59.1.
- CI: workflow added and mirrors these commands; it runs on GitHub after the push.

## How to check it myself (Windows)

1. `git clone https://github.com/rzhbadhon/TeamBoard.git`, `cd TeamBoard`, `copy .env.example .env`, `npm --prefix web install`.
2. `go run ./cmd/teamboard seed` (or `task seed`), then `task dev`.
3. Open <http://localhost:5173>; log in as `admin`, `lead`, `member`, `intern`, `ops` or `viewer` with the passwords printed by `teamboard seed`.
4. As `admin`: People (add/edit/reset/disable), Teams (create/rename). Other roles land on their home placeholder and get 403 from admin endpoints.
5. API-only: `http://localhost:8080/healthz` and `/api/v1/meta`.

## Problems and risks

- The Go standard library in the original 1.26.6 toolchain had known CVEs; fixed by requiring Go 1.26.12 in `go.mod`. Builders must let Go fetch the toolchain (or install 1.26.12).
- In-memory rate limiting means multiple instances would not share counters (out of scope: single binary).
- `SetTrustedProxies(nil)`: behind a reverse proxy all requests appear from the proxy IP. Revisit in Phase 5.
- Vite on this machine listens on `localhost` (IPv6) only; use `http://localhost:5173`, not `127.0.0.1`.
- CI is committed but only verifiable once pushed to GitHub.

## Numbers

- Idle RAM: 13.6 MB working set / 47.0 MB private bytes (target < 50 MB).
- Binary: 38,195,200 bytes (~36.4 MiB), debug build with embedded UI.
- Go 1.26.12. Main modules: gin, modernc.org/sqlite, pressly/goose/v3, x/crypto, x/term.
- npm: 6 runtime packages (React, React Router, 3 font packages) + ~15 dev packages.

## Git

- Branch: `phase-1`
- Last code commit: `b52caae`
- Tag: `v0.1.0` (on the report commit; merged to `main`)

## Next phase plan

- Add tasks, comments and activity tables + queries.
- Build `internal/week` (week start, work days, overdue) with time-zone edge tests.
- Task API with policy enforcement (blocked reason, no member→Done, lead/admin approval).
- Team board with 5 columns, drag-and-drop, mobile buttons, filters; My Week page; task details panel.
- Seed ~30 tasks; write `docs/API.md`; permission tests for every action.
