param(
  [Parameter(Mandatory = $true)][string]$BackupDir,
  [string]$DbPath = "./data/teamboard.db",
  [string]$UploadDir = "./data/uploads"
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path (Join-Path $BackupDir "manifest.json"))) {
  throw "No manifest.json in $BackupDir - is this a Teamboard backup?"
}
if (-not (Test-Path (Join-Path $BackupDir "teamboard.db"))) {
  throw "No teamboard.db in $BackupDir"
}

Write-Host "This replaces $DbPath and $UploadDir with the contents of $BackupDir."
$answer = Read-Host "Stop Teamboard first. Type YES to continue"
if ($answer -ne "YES") { Write-Host "Cancelled"; exit 0 }

New-Item -ItemType Directory -Force -Path (Split-Path $DbPath) | Out-Null
Copy-Item -Force (Join-Path $BackupDir "teamboard.db") $DbPath
if (Test-Path (Join-Path $BackupDir "uploads")) {
  Copy-Item -Recurse -Force (Join-Path $BackupDir "uploads") $UploadDir
}
Write-Host "Restore complete. Start Teamboard and check the dashboard."
