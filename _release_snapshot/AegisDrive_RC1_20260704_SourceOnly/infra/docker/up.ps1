#requires -Version 5.1
<#
.SYNOPSIS
  Start the AegisDrive final delivery stack (AUD-14).
.DESCRIPTION
  Brings up docker-compose.aegisdrive-final.yml. Demo/testbench services are
  opt-in via -Profile. Volumes are NEVER deleted by this script.
#>
param(
  [ValidateSet('demo', 'testbench')]
  [string[]]$Profile,
  [string[]]$Service,
  [switch]$Build
)
$ErrorActionPreference = 'Stop'
$scriptDir  = Split-Path -Parent $MyInvocation.MyCommand.Path
$composeFile = Join-Path $scriptDir 'docker-compose.aegisdrive-final.yml'
if (-not (Test-Path $composeFile)) { throw "Compose file not found: $composeFile" }

$composeArgs = @('-f', $composeFile)
foreach ($p in $Profile) { $composeArgs += @('--profile', $p) }
$composeArgs += 'up'
if ($Build) { $composeArgs += '--build' }
$composeArgs += '-d'
if ($Service) { $composeArgs += $Service }

Write-Host "[up] docker compose $($composeArgs -join ' ')" -ForegroundColor Cyan
& docker compose @composeArgs
if ($LASTEXITCODE -ne 0) { throw "docker compose up failed (exit $LASTEXITCODE)" }
Write-Host "[up] Final stack started. Volumes preserved (down.ps1 does not delete them)." -ForegroundColor Green
