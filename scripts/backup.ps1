param(
  [string]$Out = "./data/backup"
)

$ErrorActionPreference = "Stop"
Write-Host "Writing backup to $Out"
go run ./cmd/teamboard backup $Out
if ($LASTEXITCODE -ne 0) { throw "backup command failed" }
Write-Host "Backup complete. Stop Teamboard before restoring it."
