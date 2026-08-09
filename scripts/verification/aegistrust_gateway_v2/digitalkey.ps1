$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$gateway = Join-Path $repo 'apps\aegistrust-gateway-go'
$mod = Get-ChildItem -Path $env:TEMP -Filter 'aegis-gateway-*.mod' -File -ErrorAction SilentlyContinue |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1
Push-Location $gateway
try {
    if ($null -ne $mod) { go test ("-modfile=" + $mod.FullName) -mod=mod ./internal/digitalkey/... -count=1 }
    else { go test ./internal/digitalkey/... -count=1 }
    if ($LASTEXITCODE -ne 0) { throw 'Digital Key tests failed' }
} finally { Pop-Location }
$dk = Get-Content (Join-Path $gateway 'internal\digitalkey\digitalkey.go') -Raw
if ($dk -notmatch 'NextCounter' -or $dk -notmatch 'UsedNonces' -or $dk -notmatch 'LeaseFrozen') { throw 'offline lease hard gates are incomplete' }
if ($dk -match 'CloudURL|BearerToken|PrivateKeyPath') { throw 'Digital Key must not accept Cloud credentials' }
Write-Output 'DIGITALKEY_PASS'
