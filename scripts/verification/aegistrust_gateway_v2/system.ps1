$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$gateway = Join-Path $repo 'apps\aegistrust-gateway-go'
$mod = Get-ChildItem -Path $env:TEMP -Filter 'aegis-gateway-*.mod' -File -ErrorAction SilentlyContinue |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1

& (Join-Path $PSScriptRoot 'authority.ps1')
& (Join-Path $PSScriptRoot 'ota.ps1')
& (Join-Path $PSScriptRoot 'digitalkey.ps1')
& (Join-Path $PSScriptRoot 'v2x.ps1')
& (Join-Path $PSScriptRoot 'evidence.ps1')
& (Join-Path $PSScriptRoot 'aaos.ps1')
& (Join-Path $repo 'tests\contracts\gateway_v2\contract.ps1')

Push-Location $gateway
try {
    if ($null -ne $mod) { go test ("-modfile=" + $mod.FullName) -mod=mod ./... -count=1 }
    else { go test ./... -count=1 }
    if ($LASTEXITCODE -ne 0) { throw 'Gateway V2 full test failed' }
} finally { Pop-Location }

Push-Location $repo
try {
    docker compose -f infra/docker/docker-compose.aegisdrive-final.yml --profile gateway-v2 config --quiet
    if ($LASTEXITCODE -ne 0) { throw 'gateway-v2 compose config failed' }
} finally { Pop-Location }

Write-Output 'SYSTEM_PASS_WITH_EXTERNAL_AAOS_BUILD_SKIP'
