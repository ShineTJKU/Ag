param(
    [string]$RepositoryRoot = (Resolve-Path (Join-Path $PSScriptRoot ".."))
)

$ErrorActionPreference = "Stop"
$activity = Join-Path $RepositoryRoot "apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/MainActivity.kt"
$client = Join-Path $RepositoryRoot "apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/GatewayClient.kt"
$parser = Join-Path $RepositoryRoot "apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/data/gateway/GatewaySnapshotParser.kt"

foreach ($path in @($activity, $client, $parser)) {
    if (-not (Test-Path -LiteralPath $path)) { throw "missing required file: $path" }
}

$activityText = Get-Content -Raw -LiteralPath $activity
$clientText = Get-Content -Raw -LiteralPath $client
$parserText = Get-Content -Raw -LiteralPath $parser

if ($activityText -match "DEMO PREVIEW") { throw "preview success badge must not remain" }
if ($activityText -notmatch "GATEWAY LIVE" -or $activityText -notmatch "HISTORICAL SNAPSHOT") {
    throw "live and historical states are not rendered"
}
if ($clientText -notmatch "/api/v2/gateway/presentation/snapshot") { throw "client endpoint drifted" }
if ($clientText -match '\b(POST|PUT|PATCH|DELETE)\b|Authorization|Bearer|cek|private[_-]?key') {
    throw "gateway client contains a forbidden write or secret boundary"
}
if ($parserText -notmatch 'source != "gateway-v2"' -or $parserText -notmatch 'observed_at is in the future') {
    throw "parser fail-closed checks are missing"
}

Write-Output "PASS: AAOS consumes only the Gateway V2 snapshot boundary and renders fail-closed states."
