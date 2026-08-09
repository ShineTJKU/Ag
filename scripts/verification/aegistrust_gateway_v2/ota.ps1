$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$gateway = Join-Path $repo 'apps\aegistrust-gateway-go'
$mod = Get-ChildItem -Path $env:TEMP -Filter 'aegis-gateway-*.mod' -File -ErrorAction SilentlyContinue |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1

Push-Location $gateway
try {
    if ($null -ne $mod) {
        go test ("-modfile=" + $mod.FullName) -mod=mod ./internal/ota/... -count=1
    } else {
        go test ./internal/ota/... -count=1
    }
    if ($LASTEXITCODE -ne 0) { throw 'OTA tests failed' }
} finally { Pop-Location }

$ota = Get-Content (Join-Path $gateway 'internal\ota\ota.go') -Raw
if ($ota -match 'CloudURL|PrivateKeyPath|BearerToken') { throw 'OTA package must not accept Cloud URL/token/private-key path' }
if ($ota -notmatch 'PhaseCommit' -or $ota -notmatch 'VerifyAndConsume') { throw 'three-gate sequence is incomplete' }
Write-Output 'OTA_PASS'
