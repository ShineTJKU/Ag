$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$gateway = Join-Path $repo 'apps\aegistrust-gateway-go'
$mod = Get-ChildItem -Path $env:TEMP -Filter 'aegis-gateway-*.mod' -File -ErrorAction SilentlyContinue |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1
Push-Location $gateway
try {
    if ($null -ne $mod) { go test ("-modfile=" + $mod.FullName) -mod=mod ./internal/evidence/... ./internal/operation/... -count=1 }
    else { go test ./internal/evidence/... ./internal/operation/... -count=1 }
    if ($LASTEXITCODE -ne 0) { throw 'Evidence/operation tests failed' }
} finally { Pop-Location }
$evidence = Get-Content (Join-Path $gateway 'internal\evidence\evidence.go') -Raw
if ($evidence -notmatch 'VerifyAck' -or $evidence -notmatch 'PrevHash' -or $evidence -notmatch 'Outbox') { throw 'evidence chain/outbox gate is incomplete' }
Write-Output 'EVIDENCE_PASS'
