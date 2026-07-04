#requires -Version 5.1
<#
.SYNOPSIS
  Clean AegisDrive local runtime artifacts (AUD-14 safety guard). DRY-RUN by default.
.DESCRIPTION
  Without -Force, only reports what WOULD be removed. With -Force, removes the
  bind-mount runtime/ tree and reports/test-runs after explicit confirmation.
  This does NOT touch Docker named volumes (use infra/docker/reset.ps1 for that).
  Gateway identity, Besu nodekey, and vehicle profiles live under runtime/ —
  deleting them is destructive, so confirmation is always required.
#>
param(
  [switch]$Force
)
$ErrorActionPreference = 'Stop'
$repoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$targets = @(
  (Join-Path $repoRoot 'runtime'),
  (Join-Path $repoRoot 'reports\test-runs')
)

$mode = if ($Force) { 'EXECUTE' } else { 'DRY-RUN' }
Write-Host "[clean] mode=$mode" -ForegroundColor $(if ($Force) { 'Red' } else { 'Cyan' })
Write-Host "[clean] Target paths (bind-mount data, NOT docker volumes):" -ForegroundColor Cyan
foreach ($t in $targets) {
  $exists = Test-Path $t
  Write-Host ("  - {0} {1}" -f $t, $(if ($exists) { '(exists)' } else { '(absent)' }))
}

if (-not $Force) {
  Write-Host ""
  Write-Host "[clean] DRY-RUN: nothing was removed." -ForegroundColor Green
  Write-Host "[clean] Re-run with -Force to actually delete runtime/ and reports/test-runs." -ForegroundColor Green
  return
}

$confirm = Read-Host "Type 'DELETE' to remove runtime/ and reports/test-runs (destroys gateway identity, nodekey, vehicle profiles)"
if ($confirm -ne 'DELETE') {
  Write-Host "[clean] Aborted. Nothing was removed." -ForegroundColor Yellow
  return
}

foreach ($t in $targets) {
  if (Test-Path $t) { Remove-Item -Recurse -Force $t -ErrorAction SilentlyContinue }
  New-Item -ItemType Directory -Force -Path $t | Out-Null
}
Write-Host "[clean] runtime/ and reports/test-runs cleared and recreated." -ForegroundColor Green
