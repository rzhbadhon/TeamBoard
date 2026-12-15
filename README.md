# Teamboard

[![CI](https://github.com/rzhbadhon/TeamBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/rzhbadhon/TeamBoard/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License: PolyForm Noncommercial](https://img.shields.io/badge/license-PolyForm--Noncommercial--1.0.0-blue)](LICENSE)
[![Status](https://img.shields.io/badge/status-v1.1.0-brightgreen)](docs/PLAN.md)

> Simple, fast, self-hosted task management for small teams: leads assign
> weekly tasks, members update them, leadership sees progress.

![Teamboard overview dashboard](docs/screenshots/overview.png)

## Screenshots

| Team board — leads | Task drawer |
| --- | --- |
| ![Teamboard team board](docs/screenshots/board.png) | ![Task drawer](docs/screenshots/task.png) |
| **My week — members** | **Sign in** |
| ![My week](docs/screenshots/myweek.png) | ![Login](docs/screenshots/login.png) |
| **Mobile board (390px)** | |
| ![Mobile board](docs/screenshots/mobile.png) | |
## Why

- **Easy UI** for people who are not developers.
- **Low footprint**: one Go binary, one SQLite file, no external services.
- **Self-hosted**: your team's data stays on your server.
- **Roles that make sense**: admin, team lead, member and a read-only viewer
  (CEO) with a per-team permission matrix.

## Features (v1 scope)

- Username/password auth, forced password change on first login, 7-day
  sessions.
- My Week for members, a five-column team board for leads, an overview
  dashboard for viewers.
- Tasks with priority, due dates, comments, attachments and activity history.
- Announcements, in-app notifications and carry-over of unfinished work.
- People and team management for admins.
- English UI; UTF-8 everywhere (Bengali works), strings centralized for
  translations.

Teamboard is at **v1.1.0**. The API is documented in
[docs/API.md](docs/API.md), the full spec and roadmap in
[docs/PLAN.md](docs/PLAN.md).

## Install

The easiest production install is one binary plus a reverse proxy:

```sh
curl -L -o teamboard https://github.com/rzhbadhon/TeamBoard/releases/latest/download/teamboard_linux_amd64.tar.gz
tar -xzf teamboard_linux_amd64.tar.gz teamboard
./teamboard create-admin          # interactive; no default credentials
./teamboard serve                 # binds to 127.0.0.1:8080
```

For a permanent install with systemd, Caddy HTTPS, daily backups and an
upgrade procedure, follow **[deploy/DEPLOY.md](deploy/DEPLOY.md)**. Check the
server first with `./scripts/preflight.sh 8080` (read-only).

Docker users: `docker compose -f deploy/docker-compose.yml up -d --build`.

## Development quick start

Requirements: [Go 1.26+](https://go.dev/dl/), [Node 22+](https://nodejs.org/)
and optionally [Task](https://taskfile.dev/) and
[golangci-lint](https://golangci-lint.run/).

```sh
git clone https://github.com/rzhbadhon/TeamBoard.git
cd TeamBoard

# Windows: copy .env.example .env
cp .env.example .env

npm --prefix web install

# Create the first admin (interactive) and demo data
go run ./cmd/teamboard create-admin
go run ./cmd/teamboard seed

# Run the API and the Vite dev server together
task dev
```

Without Task, run both processes in two terminals:

```sh
go run ./cmd/teamboard serve
cd web && npm run dev
```

Open <http://localhost:5173> and log in.

### Demo accounts

`seed` creates six fake accounts. It **prints a fresh random password for
each account once** and refuses to run when `TEAMBOARD_ENV=production`:

| Username | Role | Team |
| --- | --- | --- |
| `admin` | Admin | – |
| `lead` | Lead | Development |
| `member` | Member | Development |
| `intern` | Member | Interns |
| `ops` | Member | Operations |
| `viewer` | Viewer | – |

Copy the passwords from the `seed` output; they are never stored in plain text
and are not in this repository. `teamboard dev-reset` (development only) wipes
the local database, re-migrates and re-seeds it with new random passwords.
Never use the seed data in production: the server logs a warning at startup if
demo accounts exist while running in production.

## Docker

```sh
# from deploy/ - binds to 127.0.0.1:8080, data lives in a named volume
docker compose -f deploy/docker-compose.yml up -d --build
# create the first admin inside the container
docker compose -f deploy/docker-compose.yml run --rm \
  -e TEAMBOARD_ADMIN_USERNAME=owner \
  -e TEAMBOARD_ADMIN_DISPLAY_NAME=Owner \
  -e TEAMBOARD_ADMIN_PASSWORD='a-long-password' teamboard create-admin
```

Set `TEAMBOARD_SECURE_COOKIES=true` only when serving over HTTPS (e.g. behind
a reverse proxy).

## Backup and restore

```sh
task backup                       # writes ./data/backup (DB + uploads)
./scripts/backup.sh /path/to/out # Linux/macOS equivalent
./scripts/restore.sh /path/to/backup   # stop Teamboard first; asks for YES
```

## Production build

```sh
task build   # frontend + Go binary into bin/
# or
npm --prefix web run build
go build -o bin/ ./cmd/teamboard
```

The React build is embedded into the binary, so you deploy a single file.

## Configuration

All settings are `TEAMBOARD_*` environment variables (time zone, week start,
work days, port, database path, session lifetime, …). See
[docs/CONFIGURATION.md](docs/CONFIGURATION.md) and `.env.example`.

## Project layout

```
cmd/teamboard/   CLI entrypoint (serve, migrate, create-admin, seed, backup)
internal/        config, db, store, auth, policy, service, http, files, week
migrations/      goose migrations (embedded)
web/             React + Vite frontend (embedded build)
deploy/          DEPLOY.md, systemd units, Caddy example, compose file
scripts/         backup, restore, preflight, daily backup, deploy E2E
docs/            plan, architecture, configuration, API, design, reports
```

More details in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Development

```sh
task lint    # golangci-lint + frontend lint + typecheck
task test    # go test on project packages + vitest
task generate # regenerate sqlc code after query changes
```

## Roadmap

Email notifications, attendance and leave, time tracking, CSV/PDF reports,
Bengali translations, SSO/OIDC and mobile PWA. Details in
[docs/PLAN.md §11](docs/PLAN.md#11-roadmap-not-now---list-in-readme-only).


## Contributing

Contributions are welcome: read [CONTRIBUTING.md](CONTRIBUTING.md) and the
[Code of Conduct](CODE_OF_CONDUCT.md). Security issues: see
[SECURITY.md](SECURITY.md) (please report privately).

## License

Teamboard is **source-available** under the
[PolyForm Noncommercial License 1.0.0](LICENSE):

- **Free** for personal, educational and non-profit use.
- **Commercial use** — selling it, hosting it as a paid service, or using it
  inside a for-profit company — needs a separate license. Contact the author
  on GitHub: [@rzhbadhon](https://github.com/rzhbadhon).
- Versions released before v1.1.0 remain under **AGPL-3.0**.

## Author

**Razibul Hasan Badhon** — GitHub: <https://github.com/rzhbadhon>
