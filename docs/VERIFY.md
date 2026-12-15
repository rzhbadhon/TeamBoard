# What only CI (or a Linux/Docker machine) can verify

The local Windows loop covers everything except the few checks that need Linux
or Docker. This page lists exactly those, and the commands to run them yourself.

## Run locally on Windows (no Docker)

These are the same commands CI runs, in order. They all work on Windows with
Git Bash or PowerShell.

```bash
# Go
go vet ./cmd/... ./internal/... ./migrations/... ./web
go test ./cmd/... ./internal/... ./migrations/... ./web

# Frontend
cd web
npm ci
npm run lint
npm run typecheck
npm test
npm run build
```

Two notes:

- `go test -race` needs CGO and a C toolchain. On Windows use
  **`go test -race ./...` from WSL** (see below); the plain `go test` above is
  what runs locally.
- `npm audit --audit-level=high` needs the network and a current advisory DB;
  it is CI-only by design.

## What only CI verifies

| Check | Why it needs CI/Linux | Where |
| --- | --- | --- |
| `go test -race ./...` | race detector needs CGO + gcc | `.github/workflows/ci.yml` → "Go lint, vet and tests" |
| `golangci-lint run` | installed by CI, pinned version | same job |
| `govulncheck ./...` | network + advisory DB | same job |
| `npm audit --audit-level=high` | network + advisory DB | "Frontend" job |
| Docker image build (distroless, non-root) | needs a Docker daemon | "Compose config, image build and release config" |
| `docker compose config` | needs Docker Compose v2 | same job |
| `goreleaser check` / release build | GoReleaser binary is CI-installed | same job and `release.yml` |
| Deploy-guide e2e in a clean Linux container | needs Linux + Docker | "Deploy guide in a clean Linux container" job, script `scripts/e2e-deploy.sh` |

## Run the Linux-only checks yourself (WSL2 or Docker Desktop)

### Option A — WSL2 (Ubuntu)

```bash
# inside WSL, from the repository on /mnt/c/... or a native path
sudo apt-get update && sudo apt-get install -y build-essential golang-go nodejs npm
cd /mnt/c/Users/<you>/Desktop/TeamBoard

# race detector
go test -race ./cmd/... ./internal/... ./migrations/... ./web

# deploy guide end to end (builds a Linux binary, installs it in a container,
# creates an admin, logs in, writes through the API, takes a backup)
bash scripts/e2e-deploy.sh
```

### Option B — Docker Desktop (PowerShell)

```powershell
# race tests inside a Go container (read-only source mount)
docker run --rm -v ${PWD}:/src -w /src golang:1.26 go test -race ./cmd/... ./internal/... ./migrations/... ./web

# production image + compose sanity
docker compose -f deploy/docker-compose.yml config --quiet
docker build -f deploy/docker/Dockerfile -t teamboard:local .
docker run --rm -p 8080:8080 -e TEAMBOARD_SECURE_COOKIES=false teamboard:local
# then: curl http://127.0.0.1:8080/healthz  -> {"status":"ok"}
```

### Release build (Linux/macOS binaries)

```bash
# needs the GoReleaser CLI; without it the CI workflow is the only place the
# five target binaries are produced
goreleaser build --snapshot --clean
```

## How to confirm each result

- Race tests: the job/test output must end with `ok` for every package and no
  `WARNING: DATA RACE`.
- Docker image: `docker run` answers `/healthz` and the process runs as
  `nonroot` (`docker inspect --format '{{.Config.User}}' teamboard:local`
  prints `65532`).
- e2e deploy: the script exits 0 and prints the backup path it verified.
- Release: `dist/` contains five `teamboard_*` archives.
