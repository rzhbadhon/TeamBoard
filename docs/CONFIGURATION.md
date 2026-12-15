# Configuration

Teamboard is configured with environment variables prefixed with
`TEAMBOARD_`. Every variable is optional and has a sensible default.

In **development** an optional `.env` file in the working directory is loaded
first; real environment variables always win over `.env` values. In
**production** `.env` is ignored. Start from `.env.example`.

## Reference

| Variable | Default | Description |
| --- | --- | --- |
| `TEAMBOARD_ENV` | `development` | `development` or `production`. Production enables JSON logs and secure cookies by default. |
| `TEAMBOARD_APP_NAME` | `Teamboard` | Name shown in the UI and page title. |
| `TEAMBOARD_HOST` | `127.0.0.1` | Listen address. Keep localhost and use a reverse proxy in production. |
| `TEAMBOARD_PORT` | `8080` | Listen port (1-65535). |
| `TEAMBOARD_DB_PATH` | `./data/teamboard.db` | SQLite database file. Created on first start. |
| `TEAMBOARD_UPLOAD_DIR` | `./data/uploads` | Upload storage directory (used from Phase 4). |
| `TEAMBOARD_TIMEZONE` | `UTC` | IANA time zone used for weeks, due dates and display. |
| `TEAMBOARD_WEEK_START` | `sunday` | First day of the week (full English day name). |
| `TEAMBOARD_WORK_DAYS` | `sunday,monday,tuesday,wednesday,thursday` | Comma-separated working days (default Sun–Thu). |
| `TEAMBOARD_MAX_UPLOAD_MB` | `10` | Maximum attachment size in MB (used from Phase 4). |
| `TEAMBOARD_SESSION_TTL_HOURS` | `168` | Session lifetime (7 days). |
| `TEAMBOARD_SECURE_COOKIES` | `true` in production, `false` in development | Set the `Secure` flag on the session cookie. Keep `true` whenever you serve over HTTPS. |
| `TEAMBOARD_LOGIN_ATTEMPTS` | `10` | Failed logins allowed per IP + username within the window. |
| `TEAMBOARD_LOGIN_WINDOW_MINUTES` | `15` | Length of the login rate-limit window. |

Invalid values (unknown time zone, non-numeric port, unknown weekday, …) stop
the program at startup with a clear error.

## Examples

PowerShell:

```powershell
$env:TEAMBOARD_PORT = "9090"
$env:TEAMBOARD_TIMEZONE = "Asia/Dhaka"
go run ./cmd/teamboard serve
```

bash:

```sh
TEAMBOARD_PORT=9090 TEAMBOARD_TIMEZONE=Asia/Dhaka go run ./cmd/teamboard serve
```

## Files and backups

Uploaded attachments are written to `TEAMBOARD_UPLOAD_DIR` with random names;
`TEAMBOARD_MAX_UPLOAD_MB` limits each upload. `teamboard backup <dir>` writes a
consistent database snapshot (SQLite `VACUUM INTO`) plus the uploads folder and
a `manifest.json`; `scripts/restore.*` restores a snapshot after Teamboard has
been stopped. Keep the upload directory inside your backup plan.

## Admin bootstrap

There are no default credentials. `teamboard create-admin` creates the first
administrator; it accepts:

- flags `--username`, `--display-name`, `--password`, or
- env vars `TEAMBOARD_ADMIN_USERNAME`, `TEAMBOARD_ADMIN_DISPLAY_NAME`,
  `TEAMBOARD_ADMIN_PASSWORD`, or
- interactive prompts (password input is hidden).

```sh
go run ./cmd/teamboard create-admin --username owner --display-name "Owner"
```

After that, manage people from the **People** page in the UI.

## Development demo data

`teamboard seed` (or `task seed`) inserts fake demo teams (Development,
Interns, Operations) and six fake accounts covering every role. Each new
account gets a random password that is printed once; nothing is fixed in the
source. The command refuses to run when `TEAMBOARD_ENV=production`, and the
server logs a warning at startup if demo accounts are found in a production
database. `teamboard dev-reset` (development only) wipes and re-seeds the
local database.
