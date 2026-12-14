# Deploying Teamboard

This guide assumes a fresh Linux server with `curl`, `systemd` and either a
binary or Docker. Replace `example.org` and `/opt/teamboard` with your own
values. No real domains, IPs or credentials appear here.

Teamboard is **one binary + one SQLite file**. It binds to `127.0.0.1:8080` by
default, so put it behind a reverse proxy (Caddy, nginx) for HTTPS.

## 1. Requirements

- Linux x86-64 or arm64, 1 GB RAM, 1 GB free disk (more for attachments).
- Go is **not** needed at runtime; download a release binary or use Docker.
- A reverse proxy for HTTPS is strongly recommended.

## 2. Install the binary

```sh
sudo useradd --system --home /var/lib/teamboard --shell /usr/sbin/nologin teamboard
sudo install -d -o teamboard -g teamboard -m 0750 /opt/teamboard /var/lib/teamboard
sudo install -m 0755 teamboard /opt/teamboard/teamboard
sudo install -m 0644 .env.example /opt/teamboard/.env.example
```

Create the first admin (no default credentials exist):

```sh
sudo -u teamboard env \
  TEAMBOARD_ENV=production \
  TEAMBOARD_DB_PATH=/var/lib/teamboard/teamboard.db \
  /opt/teamboard/teamboard create-admin \
  --username owner --display-name Owner
```

The command prompts for a password of at least 10 characters.

## 3. Run as a systemd service

Copy `deploy/systemd/teamboard.service` to `/etc/systemd/system/`, then:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now teamboard
sudo systemctl status teamboard
curl http://127.0.0.1:8080/healthz
```

The unit runs as `teamboard`, binds to `127.0.0.1`, keeps state under
`/var/lib/teamboard`, sets `NoNewPrivileges`, `ProtectSystem=strict`,
`ProtectHome`, `PrivateTmp`, `RestrictSUIDSGID` and `MemoryMax=256M`.

Logs:

```sh
journalctl -u teamboard -f
```

## 4. HTTPS with Caddy (example)

Copy `deploy/caddy/Caddyfile.example` to `/etc/caddy/Caddyfile`, replace
`example.org` with your domain, reload Caddy. The example proxies to
`127.0.0.1:8080` and sets `TEAMBOARD_SECURE_COOKIES=true` in the service.

For nginx, proxy to the same address and forward the original host and
scheme headers.

## 5. Docker alternative

From the repository root:

```sh
docker compose -f deploy/docker-compose.yml up -d --build
docker compose -f deploy/docker-compose.yml run --rm \
  -e TEAMBOARD_ADMIN_USERNAME=owner \
  -e TEAMBOARD_ADMIN_DISPLAY_NAME=Owner \
  -e TEAMBOARD_ADMIN_PASSWORD='a-long-password' teamboard create-admin
```

The database and uploads live in the `teamboard-data` volume. Set
`TEAMBOARD_SECURE_COOKIES=true` only when the app is reachable over HTTPS.

## 6. Configuration

All settings are `TEAMBOARD_*` env vars; see `docs/CONFIGURATION.md` and
`.env.example`. Production defaults: JSON logs, secure cookies on, binds to
`127.0.0.1`. Change the port with `TEAMBOARD_PORT`.

## 7. Backups

Teamboard has no external services, so a backup is just the SQLite file plus
the uploads directory.

Manual:

```sh
/opt/teamboard/teamboard backup /var/backups/teamboard/manual
```

Daily with systemd (both units are in `deploy/systemd/`):

```sh
sudo install -m 0644 deploy/systemd/teamboard-backup.service /etc/systemd/system/
sudo install -m 0644 deploy/systemd/teamboard-backup.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now teamboard-backup.timer
systemctl list-timers teamboard-backup.timer
```

Or with cron:

```cron
0 2 * * * /opt/teamboard/scripts/daily-backup.sh
```

`daily-backup.sh` writes a timestamped snapshot and deletes backups older
than 14 days. A snapshot contains `teamboard.db`, `uploads/` and
`manifest.json`.

Restore (stop Teamboard first):

```sh
sudo systemctl stop teamboard
sudo cp /var/backups/teamboard/2026-12-14/teamboard.db /var/lib/teamboard/teamboard.db
sudo cp -a /var/backups/teamboard/2026-12-14/uploads/. /var/lib/teamboard/uploads/
sudo systemctl start teamboard
```

`scripts/restore.sh <backup-dir> <db-path> <upload-dir>` automates this after
asking for confirmation.

## 8. Upgrades

1. Back up first (section 7) and note the current version.
2. Stop Teamboard: `sudo systemctl stop teamboard`.
3. Replace `/opt/teamboard/teamboard` with the new binary.
4. Start it: `sudo systemctl start teamboard`. Migrations run on startup.
5. Verify `curl http://127.0.0.1:8080/healthz` and log in; check the
   dashboard numbers against the board.
6. If it fails, restore the backup and the old binary, then start again.

## 9. Preflight checks (read-only)

```sh
./scripts/preflight.sh 8080
```

It reports RAM, disk, port availability and required tools, and changes
nothing. Run it before installing.

## 10. Verify a fresh install

`scripts/e2e-deploy.sh` performs the complete flow (admin creation, login,
health, API write, backup) against a temporary database. CI runs it inside a
clean Ubuntu container on every push.
