# Teamboard: Build Plan for the Coding Agent

> Put this file in the repo root as `docs/PLAN.md`. The agent reads it before every phase.

---

## 0. Rules for the agent (read first, follow always)

1. You build **Teamboard**, a source-available, self-hosted, lightweight team task manager, **phase by phase**.
2. I start a phase by writing `Phase 1`, `Phase 2`, ... Do **only** that phase, then stop.
3. Inside a phase, **never stop and never ask questions**. If something is unclear, pick the simplest sensible option, record it under "Decisions" in the report, and continue.
4. If something fails, fix it yourself. Give up on a task only after 3 genuinely different attempts; record it under "Problems".
5. No fake, stubbed or placeholder code for features of the current phase. "Done" means it runs and is tested.
6. Do not add features that are not in this plan.
7. Between phases I may paste **Advisor notes**. Apply them first, before new work, and report how.
8. Before ending a phase, tick every checklist item of that phase in `docs/PLAN.md` (`[ ]` → `[x]`). Items you could not finish stay unticked and go in the report.
9. This is a **public source-available project**: never commit secrets, real company data, real names, server IPs, passwords, `.env` files, databases or uploads.
10. Work on Windows with PowerShell. All scripts must also work on Linux/macOS (use Go and `make`-free cross-platform commands; provide both `scripts/*.ps1` and `scripts/*.sh` where scripts are needed).
11. End every phase with: all checks green, commits pushed, tag `v0.N.0`, then the **phase report** (section 12).

---

## 1. Product

**One line:** A simple, fast, self-hosted app where leads assign weekly tasks, members update them, and leadership sees progress.

**Principles:** easy UI, low RAM (target < 50 MB), one binary, one SQLite file, no external services.

**Out of scope (v1):** group chat, attendance, leave, salary, email/SMS, Gantt, native mobile app.

---

## 2. Roles and permissions

| Action | Admin | Lead | Member | Viewer (CEO) |
|---|---|---|---|---|
| Manage users and teams | ✅ | ❌ | ❌ | ❌ |
| Create / edit / assign / delete tasks | All teams | Own team | ❌ | ❌ |
| Change task status | All | Own team | Own tasks, not to Done | ❌ |
| Approve Review → Done | ✅ | Own team | ❌ | ❌ |
| See tasks | All | Own team | Own tasks | All (read-only) |
| Comment, attach files | ✅ | Own team | Own tasks | ✅ |
| Post announcements | ✅ | Own team | ❌ | Leads or everyone |

- One user = one role. Lead and Member belong to exactly one team. Interns are Members.
- Every permission is enforced **on the server** in one place (a policy package), never only in the UI.

---

## 3. Features

1. **Auth:** username + password, forced password change on first login, logout, sessions (7 days).
2. **My Week** (Member home): my tasks this week + overdue; one-click status change.
3. **Team board** (Lead home): columns To Do, Doing, Blocked, Review, Done. Drag-and-drop on desktop, status buttons on mobile. Filter by person and week. "New task" button.
4. **Task details:** title, description, assignee, priority (Low/Normal/High), due date, status, comments, attachments, activity history. Reason required when moving to Blocked.
5. **Overview dashboard** (Viewer home): totals Done / In progress (Doing+Review) / Blocked / Overdue, progress per team, "Needs attention" list, announcements with "seen by" count. Each number links to the filtered task list.
6. **Announcements** and **in-app notifications** with unread badge.
7. **People** (Admin): add user, set role/team, reset password, disable. Users with history are never deleted.
8. **Carry over:** unfinished tasks stay visible next week; overdue if past due date.

**Configurable settings** (env vars, documented): app name, time zone (default `UTC`), week start day (default `sunday`), work days (default `sun-thu`), max upload size (default 10 MB).
Overdue = due date passed and status ≠ Done.

---

## 4. Design

- Sidebar dark navy `#141a2b`, active item `#2451c7`; page `#f5f6f8`; white cards, `1px #e1e4ea` border.
- Accent `#2451c7`, text `#171a21`, muted `#545b6b`.
- Status: done `#17703f`, blocked `#a14a00`, overdue `#b3261e`. Always show a text label, never color alone.
- Fonts: Space Grotesk (headings), Inter (body), Noto Sans Bengali fallback. **Self-hosted** font files (no Google CDN).
- Radius: cards 12px, controls 8px. Touch targets ≥ 44px. WCAG AA contrast.
- Overview layout: title + week line → 4 total cards → left "Team progress" + "Needs attention", right "Announcements".
- Team board layout: title + week, "New task" top right → 5 columns of cards (title, person, due) → click opens details.
- Mobile: sidebar becomes top menu, board scrolls sideways.
- Any common action ≤ 3 clicks. Empty, loading and error states everywhere. Confirm before delete.
- English UI; all user text is UTF-8 (Bengali etc. must work). Put UI strings in one file so translations can be added later.
- Reference screenshots live in `docs/design/`.

---

## 5. Tech stack (fixed)

**Backend**
- Go (latest stable), **Gin** web framework.
- SQLite via `modernc.org/sqlite` (pure Go, no CGO), WAL mode, foreign keys on.
- Migrations: `pressly/goose`, SQL files embedded with `go:embed`, run on startup.
- Data access: `sqlc` generated code (commit the generated code). No ORM.
- Passwords: argon2id (`golang.org/x/crypto`).
- Sessions: server-side session table + HttpOnly, Secure, SameSite=Lax cookie. CSRF token on all writes.
- Logging: `log/slog` (JSON in production, text in dev).
- Config: environment variables (+ optional `.env` in dev only).
- Validation: Gin binding + explicit checks.

**Frontend**
- React + Vite + TypeScript + plain CSS (CSS variables). Small libraries only: React Router, a small drag-and-drop lib (`@dnd-kit/core`). No UI kits.
- Built to static files and embedded into the Go binary (`go:embed`) → **one binary**.
- Polling every 30 s for updates.

**Tooling**
- Lint: `golangci-lint`, `eslint`, `prettier`, TypeScript strict.
- Tests: `go test` (unit + HTTP tests with `httptest`), `vitest` for frontend logic.
- Releases: GoReleaser (Windows, Linux, macOS; amd64 + arm64) + Docker image on GHCR.
- Docker: multi-stage, final image distroless, non-root, healthcheck.

---

## 6. Repository layout (source-available, publication ready)

```
teamboard/
├─ cmd/teamboard/main.go          # entrypoint: serve, migrate, create-admin, seed, backup
├─ internal/
│  ├─ config/                     # env config + defaults
│  ├─ db/                         # connection, migrations runner
│  │  └─ queries/                 # sqlc .sql files
│  ├─ store/                      # sqlc generated code
│  ├─ auth/                       # passwords, sessions, CSRF, rate limit
│  ├─ policy/                     # ALL permission rules
│  ├─ service/                    # business logic (tasks, users, teams, dashboard...)
│  ├─ http/                       # Gin router, handlers, middleware, DTOs
│  ├─ week/                       # week + overdue rules
│  └─ files/                      # upload storage
├─ migrations/                    # goose SQL files
├─ web/                           # React app (Vite)
│  ├─ src/
│  └─ embed.go                    # go:embed of web/dist
├─ deploy/
│  ├─ docker/Dockerfile
│  ├─ docker-compose.yml
│  ├─ caddy/Caddyfile.example
│  ├─ systemd/teamboard.service
│  └─ DEPLOY.md
├─ scripts/                       # dev.ps1/.sh, backup.ps1/.sh, restore.ps1/.sh
├─ docs/
│  ├─ PLAN.md                     # this file
│  ├─ ARCHITECTURE.md
│  ├─ API.md
│  ├─ CONFIGURATION.md
│  ├─ design/                     # screenshots
│  └─ reports/                    # phase reports
├─ .github/
│  ├─ workflows/ci.yml
│  ├─ workflows/release.yml
│  ├─ ISSUE_TEMPLATE/ (bug, feature)
│  ├─ PULL_REQUEST_TEMPLATE.md
│  └─ dependabot.yml
├─ .env.example
├─ .gitignore  .editorconfig  .gitattributes
├─ .golangci.yml  .goreleaser.yml
├─ Taskfile.yml                   # cross-platform task runner (go-task)
├─ README.md  LICENSE  CHANGELOG.md
├─ CONTRIBUTING.md  CODE_OF_CONDUCT.md  SECURITY.md
└─ go.mod
```

**Conventions**
- Conventional Commits (`feat:`, `fix:`, `docs:`, `test:`, `chore:`, `refactor:`).
- Semantic versioning; each phase ends with tag `v0.N.0`; `CHANGELOG.md` updated (Keep a Changelog format).
- Branch per phase: `phase-N` → merged to `main` when green.
- `.gitattributes` forces LF line endings (Windows dev).
- License: started as AGPL-3.0; since v1.1.0 the project is source-available under **PolyForm Noncommercial 1.0.0** (commercial use by separate agreement with the author).
- API is versioned under `/api/v1`, JSON, consistent error shape: `{"error":{"code":"...","message":"..."}}`.
- Health endpoint: `GET /healthz`.

---

## 7. Data model

Tables: `users, teams, sessions, tasks, comments, attachments, activity, announcements, announcement_reads, notifications, settings`.

- All IDs integer; timestamps UTC in DB, converted to configured time zone in UI.
- `tasks`: team_id, assignee_id, created_by, title, description, priority, status, blocked_reason, due_date, week_start, created_at, updated_at, done_at.
- `activity`: every status change, assignment, edit (who, what, old, new, when).
- Soft disable for users (`disabled_at`), never hard delete with history.
- Indexes on (team_id, week_start), (assignee_id, status), (due_date).

---

## 8. Security baseline

- argon2id, minimum password length 10, login rate limit per IP + username.
- Secure cookies, CSRF, strict security headers (CSP, X-Frame-Options, etc.).
- Uploads: size limit, allow-list types (images, PDF, Office, text), sniff content type, random stored names, served only after permission check, `Content-Disposition: attachment`.
- No default credentials: `teamboard create-admin` creates the first admin interactively or from env.
- `SECURITY.md` with private disclosure instructions.
- `govulncheck` and `npm audit` in CI.

---

## 9. Quality bar (every phase)

- `go vet`, `golangci-lint`, `go test -race ./...` (race on Linux CI), frontend lint + typecheck + tests + build all pass.
- Every permission row has tests for allowed **and** forbidden cases.
- New code has tests; aim ≥ 70% coverage on `internal/service`, `internal/policy`, `internal/week`.
- README instructions actually work from a fresh clone on Windows.

---

## 10. Phases and checklists

### Phase 1 — Repo foundation and auth  (`v0.1.0`)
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
- [x] Each role lands on its home page (placeholder pages allowed only for Phase 2–3 screens)
- [x] Seed: fake demo users (one per role) and teams Development, Interns, Operations
- [x] Project files: README (badges, screenshot placeholder, quick start), LICENSE, CONTRIBUTING, CODE_OF_CONDUCT, SECURITY, CHANGELOG, templates, `.editorconfig`, `.gitattributes`, `.gitignore`
- [x] `Taskfile.yml` tasks: dev, build, test, lint, seed
- [x] CI workflow: Go lint/vet/test, govulncheck, frontend lint/typecheck/test/build
- [x] Dependabot config
- [x] `docs/ARCHITECTURE.md` first version

**Done when:** fresh clone → `task dev` → each demo role can log in; CI green.

### Phase 2 — Tasks and board  (`v0.2.0`)
- [x] Tables: tasks, comments, activity
- [x] `internal/week`: week start, work days, overdue + tests (incl. time zone edges)
- [x] Task API: create, edit, assign, delete, change status, approve
- [x] Blocked requires reason; Member cannot set Done; Review → Done only by Lead/Admin
- [x] Team board: 5 columns, drag-and-drop, mobile status buttons, filters (person, week), New task
- [x] My Week page
- [x] Task details panel: fields, comments, activity history
- [x] Carry over and overdue badges
- [x] Permission tests for all task actions (allowed + forbidden)
- [x] Seed ~30 fake tasks across statuses, some blocked and overdue
- [x] `docs/API.md` for task endpoints

**Done when:** lead assigns → member moves to Review → lead approves to Done, in UI and in tests.

### Phase 3 — Overview, announcements, notifications  (`v0.3.0`)
- [x] Tables: announcements, announcement_reads, notifications
- [x] Overview dashboard (Viewer home) with totals, team progress, needs attention
- [x] Totals link to filtered task lists
- [x] Announcements: post (by role rules), audience (leads / everyone), seen-by count
- [x] Notifications: new task, comment, returned from review, announcement; unread badge; mark read
- [x] Polling every 30 s (pause when tab hidden)
- [x] Tests: dashboard numbers equal task-list counts; notification rules
- [x] Update API docs

**Done when:** dashboard numbers match task lists in tests; notifications appear for the right users only.

### Phase 4 — Polish, files, packaging  (`v0.4.0`)
- [x] Table: attachments; upload/download with all section 8 rules
- [x] Mobile layout pass on every page
- [x] Empty, loading, error states; delete confirmations
- [x] Accessibility pass: keyboard navigation, labels, focus styles, contrast
- [x] UI strings centralized
- [x] `backup` command using SQLite online backup + uploads folder; restore script
- [x] Dockerfile (multi-stage, distroless, non-root, healthcheck) + docker-compose
- [x] GoReleaser config + release workflow (binaries + GHCR image) on tag
- [x] Measure RAM idle and under light load; report numbers
- [x] Real screenshots in README and `docs/design/`

**Done when:** `docker compose up` from fresh clone works; release workflow builds artifacts on a test tag; all checks green.

### Phase 5 — Self-hosting package  (`v1.0.0`)
- [x] `deploy/DEPLOY.md`: generic Linux server guide (binary + systemd, and Docker options)
- [x] App binds to `127.0.0.1` by default; port configurable
- [x] `deploy/caddy/Caddyfile.example` (HTTPS, custom port example) — no real domains/IPs
- [x] `deploy/systemd/teamboard.service` with hardening (NoNewPrivileges, ProtectSystem, MemoryMax)
- [x] Daily backup example (systemd timer + cron), keep 14 days
- [x] `scripts/preflight.sh`: read-only checks (RAM, disk, port free) — changes nothing
- [x] Upgrade guide (backup → replace binary → migrations run → verify)
- [x] Full end-to-end test of the guide in a clean Linux container
- [x] README polished: features, screenshots, install, config, contributing, roadmap

**Done when:** a stranger can install Teamboard on a fresh Linux server using only the docs.

---

## 11. Roadmap (not now — list in README only)
Email notifications, attendance and leave module, time tracking, reports export (CSV/PDF), translations (Bengali first), SSO/OIDC, mobile PWA.

---

## 12. Phase report (end of every phase)

Save it as `docs/reports/phase-N.md`, commit it, **and** print it in chat. Markdown, 300–700 words.

```
# Teamboard – Phase N report

## Summary
2–3 lines.

## Checklist
- [x] item ...  /  - [ ] item ... (why not done)

## Advisor notes applied
- note → what changed (or "none received")

## Decisions I made
- question → choice → reason

## Tests and checks
- Go tests: X passed / Y failed, coverage per package
- Frontend: lint / typecheck / tests / build
- CI status

## How to check it myself (Windows)
1. commands
2. demo logins (fake)
3. what to click

## Problems and risks
- open bugs, limits, security concerns

## Numbers
- RAM, binary size, Go version, main modules added, npm packages added

## Git
- branch, last commit hash, tag

## Next phase plan
- bullets
```
