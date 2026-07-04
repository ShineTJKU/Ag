#requires -Version 5.1
<#
.SYNOPSIS
  Reset the AegisDrive final stack (AUD-14). Wipes containers AND named volumes.
.DESCRIPTION
  DANGEROUS: runs `docker compose down -v`, removing all named volumes
  (mysql/minio/besu/redis data). Requires explicit interactive confirmation.
  Bind-mount runtime/ and configs/ directories are NOT touched.
#>
param(
  [switch]$Yes
)
$ErrorActionPreference = 'Stop'
$scriptDir  = Split-Path -Parent $MyInvocation.MyCommand.Path
$composeFile = Join-Path $scriptDir 'docker-compose.aegisdrive-final.yml'

Write-Host "===============================================" -ForegroundColor Red
Write-Host " RESET will DELETE all containers and volumes:" -ForegroundColor Red
Write-Host "   aegisdrive_mysql_data"    -ForegroundColor Red
Write-Host "   aegisdrive_minio_data"    -ForegroundColor Red
Write-Host "   aegisdrive_besu_rpc_data" -ForegroundColor Red
Write-Host "   aegisdrive_redis_data"    -ForegroundColor Red
Write-Host " Bind-mounts (runtime/, configs/) are NOT touched." -ForegroundColor Yellow
Write-Host "===============================================" -ForegroundColor Red

if (-not $Yes) {
  $confirm = Read-Host "Type 'RESET' to wipe all named volumes (cannot be undone)"
  if ($confirm -ne 'RESET') {
    Write-Host "[reset] Aborted. Nothing was deleted." -ForegroundColor Yellow
    return
  }
}

$composeArgs = @('-f', $composeFile, 'down', '-v')
Write-Host "[reset] docker compose $($composeArgs -join ' ')" -ForegroundColor Cyan
& docker compose @composeArgs
if ($LASTEXITCODE -ne 0) { throw "docker compose down -v failed (exit $LASTEXITCODE)" }
Write-Host "[reset] Containers and named volumes removed." -ForegroundColor Green
Write-Host "[reset] Bind-mount runtime/ and configs/ preserved." -ForegroundColor Yellow
