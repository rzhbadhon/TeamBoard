# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.1.0] - 2026-12-15

### Changed

- License: AGPL-3.0 → **PolyForm Noncommercial 1.0.0** (source-available).
  Free for personal, educational and non-profit use; commercial use needs a
  separate license from the author. Versions before v1.1.0 stay AGPL-3.0.
- Added an author credit and a contributor agreement (CONTRIBUTING.md and the
  pull-request template).
- README screenshots refreshed for the new design.

## [Unreleased]

### Changed

- Fully fluid layout: grids use `auto-fit`/ratio tracks so the dashboard fits
  the viewport width at every size from 1920px down to 320px (verified with an
  automated overflow audit across overview, board, people, teams, week and
  notifications); card headers wrap and shrink instead of pushing the page;
  long tables and lists scroll inside their cards; on phones stat cards show
  a 2x2 grid with icon-only detail buttons and legacy tables scroll in place.

- New light design system: every colour, radius, shadow, space step and type
  size lives in `web/src/styles/tokens.css`; shared components under
  `web/src/components/ui/` (app shell, cards, stat cards, pills, badges,
  avatars, lists, tables, drawer, empty states, SVG mini-charts). Overview,
  Team board, My week, the task drawer, login and the mobile layouts were
  rebuilt on it; zero hex colours outside the token file.
- Sidebar is a white rounded panel with a green active pill and collapses to
  icons only; the top bar gains a task/people search, notification bell and
  user menu; on phones the sidebar becomes a bottom tab bar and the board
  shows one column with a status tab strip.

### Fixed

- Task drawer accessibility: Escape and backdrop click close it, focus is
  trapped inside while open and returns to the opening card (unit-tested
  helpers plus a browser check).
- Login page no longer calls `/auth/me` when nobody is signed in (the server
  sets a non-secret `teamboard_signed_in` hint cookie), so a signed-out visit
  produces no 401 noise.
- `teamboard seed` refuses to run in production, generates a random password
  per demo account and prints it once; the server warns at startup when demo
  accounts exist in a production database. The fixed demo password is gone
  from the code and all docs.
- Dashboard endpoint profiled with pprof (new dev-only `--pprof` flag): heap
  stays flat (≈3 MB in use after 5,000 requests, goroutines constant); the
  aggregation now runs in a single pass. Added a 5,000-request soak test that
  fails above 40 MB.
- Binary size: release builds use `-trimpath -ldflags="-s -w"`
  (40.0 MB → 27.9 MB on Windows).

### Added

- `teamboard dev-reset` (development only): wipes and re-seeds the local
  database with fresh random passwords.
- `docs/VERIFY.md`: what only CI can verify and the Windows commands to verify
  it locally (WSL/Docker).
- Task list responses now include `comments_count`, shown on board and week
  cards.

## [1.0.0] - 2026-12-14

### Added

- `deploy/DEPLOY.md`: complete binary + systemd + Caddy + Docker install guide,
  backup/restore, upgrade procedure and verification steps.
- Hardened systemd unit and daily backup timer/service (14-day retention) plus
  a cron example.
- Caddy HTTPS example with placeholder domain and custom-port variant.
- Read-only `scripts/preflight.sh` and a full deploy-guide E2E script; CI runs
  it inside a clean Ubuntu container.
- Config test asserting the default `127.0.0.1:8080` bind.
- Polished README with install, configuration, screenshots, contributing and
  roadmap links.

## [0.4.0] - 2026-12-14

### Added

- Attachments: uploads with extension allow-list, size limit and content
  sniffing; random stored names, permission-checked downloads and deletion.
- Real screenshots for the overview, team board and My Week in the README and
  `docs/design/`.
- `backup` CLI command (consistent SQLite snapshot plus uploads) and
  cross-platform backup/restore scripts.
- `healthcheck` CLI command for container health checks.
- Multi-stage distroless non-root Dockerfile with healthcheck and a
  docker-compose file.
- GoReleaser config and a tag-triggered release workflow for binaries and a
  GHCR image.
- CI packaging job: compose config validation, image build and
  `goreleaser check`.
- Skip link and small accessibility improvements.

[Unreleased]: https://github.com/rzhbadhon/TeamBoard/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/rzhbadhon/TeamBoard/releases/tag/v1.0.0
[0.4.0]: https://github.com/rzhbadhon/TeamBoard/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/rzhbadhon/TeamBoard/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/rzhbadhon/TeamBoard/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/rzhbadhon/TeamBoard/releases/tag/v0.1.0

### Added

- Overview dashboard (Viewer home): totals for done / in progress / blocked /
  overdue, progress per team, "needs attention" list; every total links to its
  filtered task list.
- Announcements: post by role rules (admin anywhere, lead own team, viewer
  leads/everyone), audience targeting, seen-by count and mark-as-read.
- In-app notifications with an unread badge: new task, comment, returned from
  review, announcement; mark read and mark all read.
- Polling every 30 seconds for notifications and announcements, paused when the
  tab is hidden.
- Notifications bell in the top bar and an Announcements panel shared by the
  overview, board and My Week pages.
- `docs/API.md` extended with dashboard, announcement and notification endpoints.

### Changed

- Task list gained a `bucket` filter (done / in-progress / blocked / overdue)
  matching the dashboard totals exactly.
- Board gained announcement composer panel (admin/lead/viewer).

## [0.2.0] - 2026-12-14

### Added

- Tasks, comments and activity tables with sqlc queries and a goose migration.
- `internal/week`: week start, work days and overdue rules with time-zone edge
  tests.
- Task API: list (filters + carry-over), create, details, edit, delete, status
  change, approve and comments.
- Permission enforcement for every task action: blocked needs a reason,
  members cannot set Done, Review → Done only by the team's lead or an admin.
- Team board: five columns, drag-and-drop on desktop, status select on mobile,
  filters by team, person and week, and a New task dialog.
- My Week page: this week's tasks plus carried-over work, with one-click
  status changes.
- Task details drawer: fields, edit form, status actions, approval, comments
  and activity history.
- Overdue and carry-over badges.
- Demo seed of 30 fake tasks across every status, including blocked and
  overdue examples.
- `docs/API.md` covering the whole API.

### Changed

- `service.New` now receives the week configuration.
- Admin and viewer navigation includes the read-only team board.

## [0.1.0] - 2026-12-14

### Added

- Go module, Gin server, sqlc + goose + SQLite foundation and project layout.
- Environment-based configuration, `.env.example` and `docs/CONFIGURATION.md`.
- Database schema for users, teams, sessions and settings.
- argon2id password hashing, server-side sessions, CSRF protection, login rate
  limiting and security headers.
- CLI: `serve`, `migrate`, `create-admin`, `seed`.
- Login, logout and forced password change.
- `internal/policy` with the role/permission matrix and tests.
- Admin People page (add, edit role/team, reset password, disable) and Teams
  page (create, rename).
- React + Vite + TypeScript frontend with design tokens, self-hosted fonts,
  role-based sidebar layout and embedded production build.
- Demo seed data: teams Development, Interns, Operations and fake accounts
  covering every role.
- Project files: README, AGPL-3.0 license (as of this release), contributing guide, code of
  conduct, security policy, issue/PR templates, editor config.
- Taskfile, GitHub Actions CI (Go lint/vet/test, govulncheck, frontend
  lint/typecheck/test/build) and Dependabot.
- `docs/ARCHITECTURE.md` and the Phase 1 report.

