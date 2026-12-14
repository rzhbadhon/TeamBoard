# Teamboard

[![CI](https://github.com/rzhbadhon/TeamBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/rzhbadhon/TeamBoard/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License: AGPL-3.0](https://img.shields.io/badge/license-AGPL--3.0-blue)](LICENSE)
[![Status](https://img.shields.io/badge/status-early%20development-orange)](docs/PLAN.md)

> Simple, fast, self-hosted task management for small teams: leads assign
> weekly tasks, members update them, leadership sees progress.

**Overview — leadership**

![Teamboard overview dashboard](docs/design/overview.png)

**Team board — leads**

![Teamboard team board](docs/design/board.png)

**My week — members**

![Teamboard My week](docs/design/week.png)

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

See [docs/PLAN.md](docs/PLAN.md) for the full spec and phase status.
Phases 1–4 (foundation, auth, people/teams, tasks and board, overview,
announcements, notifications, file uploads and packaging) are implemented.
The API is documented in [docs/API.md](docs/API.md).

## Quick start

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

`seed` creates fake accounts (password `DemoPass1234`):

| Username | Role | Team |
| --- | --- | --- |
| `admin` | Admin | – |
| `lead` | Lead | Development |
| `member` | Member | Development |
| `intern` | Member | Interns |
| `ops` | Member | Operations |
| `viewer` | Viewer | – |

Never use the seed data in production.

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
cmd/teamboard/   CLI entrypoint (serve, migrate, create-admin, seed)
internal/        config, db, store, auth, policy, service, http
migrations/      goose migrations (embedded)
web/             React + Vite frontend (embedded build)
docs/            plan, architecture, configuration, design, reports
```

More details in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Development

```sh
task lint    # golangci-lint + frontend lint + typecheck
task test    # go test ./... + vitest
task generate # regenerate sqlc code after query changes
```

## Roadmap

Email notifications, attendance and leave, time tracking, CSV/PDF reports,
translations (Bengali first), SSO/OIDC, mobile PWA.

## Contributing

Contributions are welcome: read [CONTRIBUTING.md](CONTRIBUTING.md) and the
[Code of Conduct](CODE_OF_CONDUCT.md). Security issues: see
[SECURITY.md](SECURITY.md) (please report privately).

## License

[AGPL-3.0](LICENSE). Hosted forks must stay open.
