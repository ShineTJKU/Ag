<#
.SYNOPSIS
    Applies the AegisDrive MySQL schema migrations.
.DESCRIPTION
    GAP-R3 (WP8): previously this script called a removed Python entry
    (app.db.session.init_db) which no longer exists. It now delegates to the
    authoritative Go migration chain (apps/cloud-api-go/internal/infrastructure/
    migrations.RunMigrations) through cmd/migrate. MySQL is only ever a mirror
    of the chain-authoritative state; this script applies schema (DDL) only and
    never writes business state over the chain.
.INPUTS
    None
.PARAMETER ProjectRoot
    Repository root. Defaults to the parent of the script directory.
.PARAMETER Workspace
    If provided, runs migrations from this Go workspace instead of ProjectRoot.
.EXAMPLE
    $env:DATABASE_URL = "mysql+pymysql://root:pw@127.0.0.1:3306/aegisdrive"
    ./aegis-db-migrate.ps1
#>
param(
  [string]$ProjectRoot = (Resolve-Path "$PSScriptRoot\..").Path,
  [string]$Workspace = ""
)

$ErrorActionPreference = "Stop"
$goModDir = $Workspace
if (-not $goModDir) {
  $goModDir = Join-Path $ProjectRoot "apps/cloud-api-go"
}
if (-not (Test-Path (Join-Path $goModDir "go.mod"))) {
  throw "aegis-db-migrate: no go.mod at '$goModDir'; run from the repository root or pass -Workspace."
}

if (-not $env:DATABASE_URL) {
  # Test-grade default mirrors the isolated RM2 test DB (localhost tunnel).
  # Production operators must set DATABASE_URL explicitly.
  $env:DATABASE_URL = "mysql+pymysql://aegis_rm2_test:rm2_test_pw_2026@127.0.0.1:33308/aegisdrive_rm2_test"
}

Push-Location $goModDir
try {
  go run ./cmd/migrate
  if ($LASTEXITCODE -ne 0) {
    throw "aegis-db-migrate: go run ./cmd/migrate exited $LASTEXITCODE"
  }
}
finally {
  Pop-Location
}
Write-Output "AegisDrive MySQL schema migration complete."