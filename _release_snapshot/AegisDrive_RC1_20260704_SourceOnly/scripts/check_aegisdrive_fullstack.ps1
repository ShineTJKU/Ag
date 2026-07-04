param(
    [string]$CloudBaseUrl = "http://127.0.0.1:8000",
    [string]$IngressBaseUrl = "http://127.0.0.1:8010"
)

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$logsDir = Join-Path $root "logs"
Ensure-AegisDir $logsDir
$ts = Get-AegisTimestamp
$log = Join-Path $logsDir "fullstack_check_$ts.log"
$summary = Join-Path $logsDir "fullstack_check_$ts.md"

Write-AegisLog $log "Running fullstack checks"
Wait-AegisEndpoint -Url "$CloudBaseUrl/health" | Out-Null
Wait-AegisEndpoint -Url "$IngressBaseUrl/health" | Out-Null
Wait-AegisEndpoint -Url "http://127.0.0.1:8200/gateway/profile" | Out-Null
Wait-AegisEndpoint -Url "http://127.0.0.1:8400/simulator/health" | Out-Null

$token = Get-AegisAdminToken -BaseUrl $CloudBaseUrl
$auth = Get-AegisAuthHeaders -Token $token

$health = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/health"
$govHealth = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/health/governance"
$ingressHealth = Invoke-AegisJson -Method GET -Url "$IngressBaseUrl/health"
$dbStatus = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/database/status"
$storageStatus = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/storage/status"
$chainStatus = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/chain/status" -Headers $auth
$validators = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/besu/validators" -Headers $auth
$gatewayHealth = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:8200/gateway/health"
$gatewayProfile = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:8200/gateway/profile"
$simHealth = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:8400/simulator/health"
$simEvents = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:8400/simulator/events?limit=20"
$console = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:5173"

$qtProcess = Get-Process -Name "aegisdrive_qt_cockpit" -ErrorAction SilentlyContinue | Select-Object -First 1
$qtSdkPresent = Test-QtSdkPresent
$qtState = if ($qtProcess) { "RUNNING" } elseif (-not $qtSdkPresent) { "QT_COCKPIT BLOCKED_BY_MISSING_SDK" } else { "NOT_RUNNING" }

$gatewayState = "OFFLINE"
if ($gatewayHealth.ok) {
    $gatewayStatus = [string]$gatewayHealth.json.status
    $profileSource = [string]$gatewayProfile.json.profile_source
    $bindingStatus = [string]$gatewayProfile.json.binding_status
    if ($gatewayStatus -eq "degraded") {
        $gatewayState = "WARN"
    } elseif ($profileSource -eq "CLOUD_API" -and $bindingStatus -eq "ACTIVE") {
        $gatewayState = "CLOUD_API"
    } else {
        $gatewayState = "WARN"
    }
}

$consoleMode = Get-ConsoleWebMode

$latestBlock = if ($chainStatus.json) {
    if ($chainStatus.json.data.block_number) { $chainStatus.json.data.block_number }
    elseif ($chainStatus.json.latest_block) { $chainStatus.json.latest_block }
    else { $null }
} else { $null }
$validatorCount = if ($validators.json) {
    if ($validators.json.data) { @($validators.json.data).Count } else { @($validators.json).Count }
} else { 0 }

$checks = [ordered]@{
    cloud_health_ok = ($health.ok -and $health.json.data.status -eq "healthy")
    governance_health_ok = $govHealth.ok
    vehicle_ingress_health_ok = ($ingressHealth.ok -and $ingressHealth.json.ok -and $ingressHealth.json.data.status -eq "ok")
    database_status_ok = $dbStatus.ok
    storage_status_ok = $storageStatus.ok
    besu_block_present = (-not [string]::IsNullOrWhiteSpace([string]$latestBlock))
    validators_present = ($validatorCount -gt 0)
    gateway_reachable = $gatewayHealth.ok
    gateway_profile_cloud_api = ($gatewayProfile.ok -and $gatewayProfile.json.profile_source -eq "CLOUD_API")
    simulator_healthy = ($simHealth.ok -and $simHealth.json.status -eq "healthy")
    console_web_accessible = $console.ok
}

$allPassed = ($checks.Values | Where-Object { -not $_ }).Count -eq 0

$md = @(
    "# AegisDrive Fullstack Check Summary",
    "",
    "- Timestamp: $ts",
    "- Console Web mode: $consoleMode",
    "- Gateway state: $gatewayState",
    "- Qt Cockpit state: $qtState",
    "- Besu latest block: $latestBlock",
    "- Validator count: $validatorCount",
    "",
    "## Checks",
    "",
    "| Check | Result |",
    "|---|---|",
    "| Cloud API /health | $($checks.cloud_health_ok) |",
    "| Cloud API /health/governance | $($checks.governance_health_ok) |",
    "| Vehicle Ingress /health | $($checks.vehicle_ingress_health_ok) |",
    "| Database status | $($checks.database_status_ok) |",
    "| Storage status | $($checks.storage_status_ok) |",
    "| Besu latest block present | $($checks.besu_block_present) |",
    "| Besu validators present | $($checks.validators_present) |",
    "| Gateway reachable | $($checks.gateway_reachable) |",
    "| Gateway profile_source=CLOUD_API | $($checks.gateway_profile_cloud_api) |",
    "| Simulator healthy | $($checks.simulator_healthy) |",
    "| Console Web accessible | $($checks.console_web_accessible) |",
    "",
    "## Gateway",
    "",
    '```json',
    $gatewayProfile.body_text,
    '```',
    "",
    "## Simulator Health",
    "",
    '```json',
    $simHealth.body_text,
    '```',
    "",
    "## Recent Simulator Events",
    "",
    '```json',
    $simEvents.body_text,
    '```'
) -join "`r`n"

$md | Out-File -FilePath $summary -Encoding utf8
Write-AegisLog $log "Summary written to $summary"

if (-not $allPassed) {
    throw "FULLSTACK_CHECK_FAILED"
}
