$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$gateway = Join-Path $repo 'apps\aegistrust-gateway-go'
$mod = Get-ChildItem -Path $env:TEMP -Filter 'aegis-gateway-*.mod' -File -ErrorAction SilentlyContinue |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1
Push-Location $gateway
try {
    if ($null -ne $mod) { go test ("-modfile=" + $mod.FullName) -mod=mod ./internal/v2x/... -count=1 }
    else { go test ./internal/v2x/... -count=1 }
    if ($LASTEXITCODE -ne 0) { throw 'V2X tests failed' }
} finally { Pop-Location }
$v2x = Get-Content (Join-Path $gateway 'internal\v2x\v2x.go') -Raw
if ($v2x -notmatch 'SignatureVerifier' -or $v2x -notmatch 'LastCounter' -or $v2x -notmatch 'TrustScale') { throw 'V2X independent observation gates are incomplete' }
if ($v2x -match 'weight\s*:=.*SenderTrusted|weight\s*:=.*SupportCount|WeightSum\s*=.*SupportCount') { throw 'caller-supplied quorum/trust must not drive candidate' }
Write-Output 'V2X_PASS'
