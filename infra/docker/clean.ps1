#requires -Version 5.1
<#
.SYNOPSIS
  Clean AegisDrive Docker artifacts for the final stack (AUD-14). DRY-RUN by default.
.DESCRIPTION
  Without -Force, only reports what WOULD be removed (dry-run) and changes nothing.
  With -Force, removes stopped containers and (with -IncludeVolumes) named volumes.
  Requires explicit confirmation when -Force is used.
#>
param(
  [switch]$Force,
  [switch]$IncludeVolumes,
  [switch]$IncludeImages
)
$ErrorActionPreference = 'Stop'

$containers = @(
  'aegisdrive-console-web', 'aegisdrive-cloud-api', 'aegisdrive-vehicle-ingress',
  'aegisdrive-cloud-ota-worker', 'aegisdrive-cloud-evidence-worker', 'aegisdrive-cloud-anchor-worker',
  'aegisdrive-cloud-evidence-ingest-worker', 'aegisdrive-cloud-v2x-worker',
  'aegisdrive-cloud-digital-key-worker', 'aegisdrive-cloud-telemetry-worker',
  'aegisdrive-cloud-command-worker', 'aegisdrive-redis', 'aegisdrive-mysql',
  'aegisdrive-minio', 'aegisdrive-besu-rpc', 'aegisdrive-gateway-cpp', 'aegisdrive-vehicle-simulator'
)
$volumes = @('aegisdrive_mysql_data', 'aegisdrive_minio_data', 'aegisdrive_besu_rpc_data', 'aegisdrive_redis_data')

$mode = if ($Force) { 'EXECUTE' } else { 'DRY-RUN' }
Write-Host "[clean] mode=$mode" -ForegroundColor $(if ($Force) { 'Red' } else { 'Cyan' })

Write-Host "[clean] Target containers:" -ForegroundColor Cyan
foreach ($c in $containers) { Write-Host "  - $c" }
if ($IncludeVolumes) {
  Write-Host "[clean] Target volumes:" -ForegroundColor Yellow
  foreach ($v in $volumes) { Write-Host "  - $v" }
}

if (-not $Force) {
  Write-Host ""
  Write-Host "[clean] DRY-RUN: nothing was removed." -ForegroundColor Green
  Write-Host "[clean] Re-run with -Force to execute. Add -IncludeVolumes to also drop named volumes." -ForegroundColor Green
  return
}

$confirm = Read-Host "Type 'CLEAN' to remove the listed containers$(if ($IncludeVolumes) { ' and volumes' })"
if ($confirm -ne 'CLEAN') {
  Write-Host "[clean] Aborted. Nothing was removed." -ForegroundColor Yellow
  return
}

foreach ($c in $containers) { & docker rm -f $c 2>$null | Out-Null }
Write-Host "[clean] Containers removed." -ForegroundColor Green

if ($IncludeVolumes) {
  foreach ($v in $volumes) { & docker volume rm $v 2>$null | Out-Null }
  Write-Host "[clean] Volumes removed." -ForegroundColor Green
}
if ($IncludeImages) {
  & docker image prune -f 2>$null | Out-Null
  Write-Host "[clean] Dangling images pruned." -ForegroundColor Green
}
