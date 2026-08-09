$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$cloud = Join-Path $repo 'apps\cloud-api-go'
$gateway = Join-Path $repo 'apps\aegistrust-gateway-go'
$gatewayModFile = Get-ChildItem -Path $env:TEMP -Filter 'aegis-gateway-*.mod' -File -ErrorAction SilentlyContinue |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1

Push-Location $cloud
try {
    go test ./internal/authorityruntime/... -count=1
    if ($LASTEXITCODE -ne 0) { throw 'cloud authorityruntime tests failed' }
} finally { Pop-Location }

Push-Location $gateway
try {
    if ($null -ne $gatewayModFile) {
        go test ("-modfile=" + $gatewayModFile.FullName) -mod=mod ./internal/authority/... -count=1
    } else {
        go test ./internal/authority/... -count=1
    }
    if ($LASTEXITCODE -ne 0) { throw 'gateway authority tests failed' }
    if ($null -ne $gatewayModFile) {
        go test ("-modfile=" + $gatewayModFile.FullName) -mod=mod ./internal/service/... -count=1
    } else {
        go test ./internal/service/... -count=1
    }
    if ($LASTEXITCODE -ne 0) { throw 'gateway authority integration tests failed' }
} finally { Pop-Location }

$runtime = Get-Content (Join-Path $cloud 'internal\authorityruntime\runtime.go') -Raw
if ($runtime -match 'func envelopeKeySeq[\s\S]*?return 0' -or $runtime -match 'func requestedEpoch[\s\S]*?return 0') {
    throw 'fixed zero sequence/epoch implementation remains'
}
$legacy = git -C $repo diff --name-only -- cockpit-runtime/gateway-cpp
if ($legacy.Count -gt 0) { throw 'unexpected legacy Gateway source change detected' }
Write-Output 'AUTHORITY_PASS'
