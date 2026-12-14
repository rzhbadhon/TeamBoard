#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ]; then
  echo "usage: $0 <backup-dir> [db-path] [upload-dir]" >&2
  exit 1
fi

BACKUP="$1"
DB="${2:-./data/teamboard.db}"
UPLOADS="${3:-./data/uploads}"

[ -f "$BACKUP/manifest.json" ] || { echo "No manifest.json in $BACKUP" >&2; exit 1; }
[ -f "$BACKUP/teamboard.db" ] || { echo "No teamboard.db in $BACKUP" >&2; exit 1; }

echo "This replaces $DB and $UPLOADS with the contents of $BACKUP."
echo "Stop Teamboard first. Type YES to continue:"
read -r answer
[ "$answer" = "YES" ] || { echo "Cancelled"; exit 0; }

mkdir -p "$(dirname "$DB")"
cp "$BACKUP/teamboard.db" "$DB"
if [ -d "$BACKUP/uploads" ]; then
  mkdir -p "$UPLOADS"
  cp -R "$BACKUP/uploads/." "$UPLOADS/"
fi
echo "Restore complete. Start Teamboard and check the dashboard."
