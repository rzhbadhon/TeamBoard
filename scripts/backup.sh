#!/usr/bin/env bash
set -euo pipefail

OUT="${1:-./data/backup}"
echo "Writing backup to $OUT"
go run ./cmd/teamboard backup "$OUT"
echo "Backup complete. Stop Teamboard before restoring it."
