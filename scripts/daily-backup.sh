#!/usr/bin/env bash
# Create a timestamped Teamboard backup and keep 14 days.
set -euo pipefail

BIN="${TEAMBOARD_BIN:-/opt/teamboard/teamboard}"
ROOT="${BACKUP_ROOT:-/var/backups/teamboard}"
KEEP_DAYS="${BACKUP_KEEP_DAYS:-14}"

stamp="$(date -u +%Y-%m-%d)"
out="$ROOT/$stamp"
mkdir -p "$ROOT"
"$BIN" backup "$out"

# Remove older snapshots. This is the only destructive step in the backup flow.
find "$ROOT" -mindepth 1 -maxdepth 1 -type d -mtime "+$KEEP_DAYS" -exec rm -rf {} +
echo "Backup complete: $out (keeping $KEEP_DAYS days)"
