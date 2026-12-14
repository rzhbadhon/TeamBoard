#!/usr/bin/env bash
# Full deploy-guide smoke test against a temporary database.
# Usage: e2e-deploy.sh [path-to-teamboard-binary]
set -euo pipefail

BIN="${1:-./teamboard}"
PORT="${E2E_PORT:-18080}"
ROOT="$(mktemp -d)"
PID=""

cleanup() {
  if [ -n "$PID" ]; then kill "$PID" 2>/dev/null || true; fi
  rm -rf "$ROOT"
}
trap cleanup EXIT

export TEAMBOARD_ENV=production
export TEAMBOARD_HOST=127.0.0.1
export TEAMBOARD_PORT="$PORT"
export TEAMBOARD_DB_PATH="$ROOT/teamboard.db"
export TEAMBOARD_UPLOAD_DIR="$ROOT/uploads"
export TEAMBOARD_SECURE_COOKIES=false

echo "Preflight (read-only):"
./scripts/preflight.sh "$PORT"

echo "Migrate and create admin:"
"$BIN" migrate
"$BIN" create-admin --username owner --display-name Owner --password 'long-password-1'

echo "Start server:"
"$BIN" serve >"$ROOT/server.log" 2>&1 &
PID=$!

ready=0
i=0
while [ "$i" -lt 100 ]; do
  if curl -fsS "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then ready=1; break; fi
  i=$((i + 1))
  sleep 0.2
done
[ "$ready" -eq 1 ] || { cat "$ROOT/server.log"; echo "server did not become ready" >&2; exit 1; }

echo "Login and create a team through the API:"
login="$(curl -fsS -c "$ROOT/cookies" -H 'Content-Type: application/json' \
  -d '{"username":"owner","password":"long-password-1"}' \
  "http://127.0.0.1:$PORT/api/v1/auth/login")"
csrf="$(printf '%s' "$login" | sed -n 's/.*"csrf_token":"\([^"]*\)".*/\1/p')"
[ -n "$csrf" ] || { echo "no csrf token in login response" >&2; exit 1; }
teams="$(curl -fsS -b "$ROOT/cookies" -H "X-CSRF-Token: $csrf" -H 'Content-Type: application/json' \
  -d '{"name":"Development"}' "http://127.0.0.1:$PORT/api/v1/teams")"
printf '%s' "$teams" | grep -q Development

kill "$PID"
wait "$PID" 2>/dev/null || true
PID=""

echo "Backup and verify the snapshot:"
"$BIN" backup "$ROOT/backup"
[ -f "$ROOT/backup/manifest.json" ]
[ -f "$ROOT/backup/teamboard.db" ]
TEAMBOARD_DB_PATH="$ROOT/backup/teamboard.db" "$BIN" migrate

echo "E2E OK: install, login, API write, backup and snapshot migration all passed."
