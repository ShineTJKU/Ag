#requires -Version 5.1
<#
.SYNOPSIS
  Stop the AegisDrive final delivery stack (AUD-14). Volumes preserved by default.
.DESCRIPTION
  Runs `docker compose down` WITHOUT -v. Named volumes (mysql/minio/besu/redis
  data) are kept. Use -IncludeVolumes to also remove volumes (requires
  interactive confirmation). Use reset.ps1 for a full wipe.
#>
param(
  [switch]$IncludeVolumes
)
$ErrorActionPreference = 'Stop'
$scriptDir  = Split-Path -Parent $MyInvocation.MyCommand.Path
$composeFile = Join-Path $scriptDir 'docker-compose.aegisdrive-final.yml'

$composeArgs = @('-f', $composeFile, 'down')
if ($IncludeVolumes) {
  Write-Host "[down] -IncludeVolumes requested. This will DELETE named volumes." -ForegroundColor Red
  $confirm = Read-Host "Type 'YES' to delete volumes (mysql/minio/besu/redis data)"
  if ($confirm -ne 'YES') {
    Write-Host "[down] Aborted. Volumes preserved." -ForegroundColor Yellow
    return
  }
  $composeArgs += '-v'
}

Write-Host "[down] docker compose $($composeArgs -join ' ')" -ForegroundColor Cyan
& docker compose @composeArgs
if ($LASTEXITCODE -ne 0) { throw "docker compose down failed (exit $LASTEXITCODE)" }
Write-Host "[down] Stack stopped. Volumes preserved by default." -ForegroundColor Green
