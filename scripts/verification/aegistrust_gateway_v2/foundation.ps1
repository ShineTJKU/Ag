$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$packages = Join-Path $repo 'packages\authorityprotocol'
$gateway = Join-Path $repo 'apps\aegistrust-gateway-go'

Push-Location $packages
try {
    go test ./... -count=1
    if ($LASTEXITCODE -ne 0) { throw 'authorityprotocol tests failed' }
} finally { Pop-Location }

Push-Location $gateway
try {
    go test ./... -count=1
    if ($LASTEXITCODE -ne 0) { throw 'gateway foundation tests failed' }
} finally { Pop-Location }

$legacySourceStatus = @()
$legacySourceStatus += git -C $repo diff --name-only -- cockpit-runtime/gateway-cpp
$legacySourceStatus += git -C $repo diff --cached --name-only -- cockpit-runtime/gateway-cpp
if ($legacySourceStatus.Count -gt 0) {
    throw 'unexpected legacy/product source change detected'
}
Write-Output 'FOUNDATION_PASS'
