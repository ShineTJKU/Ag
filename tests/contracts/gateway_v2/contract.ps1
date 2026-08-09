$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$service = Get-Content (Join-Path $repo 'apps\aegistrust-gateway-go\internal\service\service.go') -Raw
$runtime = Get-Content (Join-Path $repo 'apps\cloud-api-go\internal\authorityruntime\runtime.go') -Raw
$compose = Get-Content (Join-Path $repo 'infra\docker\docker-compose.aegisdrive-final.yml') -Raw
$aaos = Get-Content (Join-Path $repo 'apps\aaos-cockpit\app\src\main\java\com\aegisdrive\cockpit\GatewayClient.kt') -Raw
if ($service -notmatch 'AUTHORITY_PERMIT_REQUIRED' -or $service -notmatch 'VerifyAndConsume') { throw 'service permit gate missing' }
if ($runtime -match 'func envelopeKeySeq[\s\S]*?return 0' -or $runtime -match 'func requestedEpoch[\s\S]*?return 0') { throw 'fixed-zero authority binding remains' }
if ($compose -notmatch 'gateway-v2:' -or $compose -notmatch 'profiles: \["gateway-v2"\]') { throw 'gateway-v2 compose profile missing' }
if ($aaos -match 'Bearer|Authorization:|privateKey|CEK|cloud-api|simulator') { throw 'AAOS direct authority path detected' }
$legacyDiff = git -C $repo diff --name-only -- cockpit-runtime/gateway-cpp
if ($legacyDiff.Count -gt 0) { throw 'legacy Gateway changed in working tree' }
Write-Output 'CONTRACT_PASS'
