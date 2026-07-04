#requires -Version 5.1
<#
.SYNOPSIS
  Read-only status check for the AegisDrive final stack (AUD-14).
.DESCRIPTION
  Shows container state, named volumes, and HTTP health endpoints.
  Does not modify anything.
#>
$ErrorActionPreference = 'Continue'
$scriptDir  = Split-Path -Parent $MyInvocation.MyCommand.Path
$composeFile = Join-Path $scriptDir 'docker-compose.aegisdrive-final.yml'

Write-Host "=== Containers ===" -ForegroundColor Cyan
& docker compose -f $composeFile ps

Write-Host ""
Write-Host "=== Named volumes (aegisdrive_*) ===" -ForegroundColor Cyan
& docker volume ls --filter name=aegisdrive_

Write-Host ""
Write-Host "=== HTTP health endpoints ===" -ForegroundColor Cyan
foreach ($item in @(
  @{Name = 'cloud-api';       Url = 'http://127.0.0.1:8000/health'},
  @{Name = 'vehicle-ingress'; Url = 'http://127.0.0.1:8010/health'},
  @{Name = 'gateway-cpp';     Url = 'http://127.0.0.1:8200/health'}
)) {
  try {
    $resp = Invoke-WebRequest -Uri $item.Url -UseBasicParsing -TimeoutSec 3
    Write-Host ("  {0,-16} PASS ({1})" -f $item.Name, $resp.StatusCode) -ForegroundColor Green
  } catch {
    Write-Host ("  {0,-16} FAIL  {1}" -f $item.Name, $item.Url) -ForegroundColor Yellow
  }
}
