# Teamboard – Phase 5 report

## Summary

Teamboard reaches v1.0.0 with a complete self-hosting package. `deploy/DEPLOY.md`
takes a stranger from a fresh Linux server to a running, backed-up, upgradeable
install using either a binary with systemd/Caddy or Docker. A read-only
preflight script and a full install-to-backup E2E script verify the guide.

## Checklist

- [x] `deploy/DEPLOY.md`: generic Linux server guide (binary + systemd, and Docker options)
- [x] App binds to `127.0.0.1` by default; port configurable
- [x] `deploy/caddy/Caddyfile.example` (HTTPS, custom port example) — no real domains/IPs
- [x] `deploy/systemd/teamboard.service` with hardening (NoNewPrivileges, ProtectSystem, MemoryMax)
- [x] Daily backup example (systemd timer + cron), keep 14 days
- [x] `scripts/preflight.sh`: read-only checks (RAM, disk, port free) — changes nothing
- [x] Upgrade guide (backup → replace binary → migrations run → verify)
- [x] Full end-to-end test of the guide in a clean Linux container
- [x] README polished: features, screenshots, install, config, contributing, roadmap

## Advisor notes applied

- none received

## Decisions I made

- **Local-only by default** → `127.0.0.1:8080` stays the default; `TEAMBOARD_PORT` and `TEAMBOARD_HOST` are configurable. Caddy/nginx terminates TLS in front.
- **Systemd** → dedicated unprivileged `teamboard` user, `NoNewPrivileges`, `PrivateTmp`, `ProtectSystem=strict`, `ProtectHome`, `ProtectKernelTunables`, `ProtectControlGroups`, `RestrictSUIDSGID`, `ReadWritePaths=/var/lib/teamboard` and `MemoryMax=256M` (headroom above measured load).
- **HTTPS example** → `example.org` placeholder in the Caddyfile plus a commented custom-port variant; no real domains or IPs anywhere.
- **Backups** → daily systemd timer with randomized delay and a cron example; `daily-backup.sh` writes timestamped snapshots and deletes anything older than 14 days. Restore stops the service first and asks for confirmation.
- **Preflight is read-only** → reports OS, RAM, disk, port and required tools, then explicitly states nothing was changed. On Windows/Git Bash it skips Linux-only `netstat -ltn`.
- **E2E guide test** → `scripts/e2e-deploy.sh` runs migrate → interactive admin creation → serve → healthz → login → API team creation → backup → snapshot migration, all on a temporary database. CI runs it inside a clean `ubuntu:24.04` container.
- **Upgrade path** → documented as backup → stop → replace binary → start (migrations on startup) → verify → restore on failure.
- **README** → install, production deploy link, screenshots, configuration link, project layout, development, roadmap and contribution/security links.

## Tests and checks

- Go tests: 77 test functions, all passing; config test now asserts the default `127.0.0.1:8080` bind.
- `go vet`: clean. `golangci-lint`: 0 issues. `govulncheck`: no vulnerabilities.
- Frontend: eslint clean, `tsc --noEmit` clean, vitest 26/26, Vite build OK.
- E2E guide run locally under Git Bash with the built binary: preflight, admin creation, health, login, API write, backup and snapshot migration all passed.
- CI on the final commit: all four jobs green — Go lint/vet/tests, frontend
  lint/typecheck/tests/build, Docker compose config + image build +
  `goreleaser check`, and the deploy guide E2E inside a clean `ubuntu:24.04`
  container.
- Release at tag `v1.0.0`: both jobs green — GoReleaser produced all six
  platform archives plus `checksums.txt`, and the GHCR image was published as
  `ghcr.io/rzhbadhon/teamboard:v1.0.0` and `:latest`.

## How to check it myself (Windows)

1. `git clone https://github.com/rzhbadhon/TeamBoard.git` and read `deploy/DEPLOY.md`.
2. `bash scripts/preflight.sh 8080` → read-only report.
3. `task build` then `bash scripts/e2e-deploy.sh ./bin/teamboard.exe` → ends with `E2E OK`.
4. `task lint` and `task test` → all green.
5. On a Linux server: follow sections 2–4 of `deploy/DEPLOY.md`, then `curl http://127.0.0.1:8080/healthz`.

## Problems and risks

- Docker is not installed on this Windows machine; the clean-container guide test runs in CI instead of locally.
- Go heap grows under sustained load (14 MB idle, ~136 MB after 1000 dashboard requests); the <50 MB idle target is met, but a longer soak test is still recommended.
- No real production Linux host was available; the guide was validated locally and in the CI container, so a live systemd/Caddy run remains the final user-side check.

## Numbers

- Go test functions: 77. Frontend tests: 26.
- Binary: ~37.5 MiB; frontend bundle ~360 kB JS (109 kB gzipped).
- Go 1.26.12; no new modules in Phase 5.
- New self-hosting files: 1 guide, 3 systemd units, 1 Caddy example, 3 new scripts.

## Git

- Branch: `phase-5`
- Last code commit: `360e5d4`
- Tag: `v1.0.0`

## Next phase plan

No further phases are planned. Roadmap items from `docs/PLAN.md` §11:
email notifications, attendance/leave, time tracking, CSV/PDF exports,
Bengali translations, SSO/OIDC and a mobile PWA.
