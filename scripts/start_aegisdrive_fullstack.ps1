param(
    [string]$CloudBaseUrl = "http://127.0.0.1:8000",
    [string]$ComposeFile = "infra/docker/docker-compose.aegisdrive-final.yml",
    [string]$ComposeProject = "docker"
)

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$logsDir = Join-Path $root "logs"
Ensure-AegisDir $logsDir
$ts = Get-AegisTimestamp
$mainLog = Join-Path $logsDir "fullstack_start_$ts.log"
$gatewayLog = Join-Path $logsDir "gateway_$ts.log"
$simLog = Join-Path $logsDir "simulator_$ts.log"
$consoleLog = Join-Path $logsDir "console_web_$ts.log"
$qtLog = Join-Path $logsDir "qt_cockpit_$ts.log"

Write-AegisLog $mainLog "AEGISDRIVE fullstack start begin"
Write-AegisLog $mainLog "Compose file: $ComposeFile"

Push-Location $root
try {
    Write-AegisLog $mainLog "Starting Docker cloud-chain stack"
    docker compose -p $ComposeProject -f $ComposeFile --profile demo up -d --build --remove-orphans | Tee-Object -FilePath $consoleLog -Append | Out-Host

    Write-AegisLog $mainLog "Starting Gateway with AEGIS_CLOUD_BASE_URL=$CloudBaseUrl"
    & python (Join-Path $root "scripts\start_gateway.py") 2>&1 | Tee-Object -FilePath $gatewayLog -Append | Out-Host

    Write-AegisLog $mainLog "Starting Vehicle Simulator on port 8400"
    & powershell -ExecutionPolicy Bypass -File (Join-Path $root "scripts\run_simulator_with_logs.ps1")
    Write-AegisLog $simLog "Vehicle Simulator started via run_simulator_with_logs.ps1"

    $qtReady = Test-QtSdkPresent
    if ($qtReady) {
        Write-AegisLog $mainLog "Qt SDK found; starting Qt Cockpit"
        & powershell -ExecutionPolicy Bypass -File (Join-Path $root "scripts\run_qt_cockpit.ps1") 2>&1 | Tee-Object -FilePath $qtLog -Append | Out-Host
    } else {
        Write-AegisLog $qtLog "QT_COCKPIT BLOCKED_BY_MISSING_SDK"
        Write-AegisLog $mainLog "QT_COCKPIT BLOCKED_BY_MISSING_SDK"
    }

    $mode = Get-ConsoleWebMode
    Write-AegisLog $mainLog "Console Web mode: $mode"
    Write-AegisLog $consoleLog "Console Web mode: $mode"
    Write-AegisLog $mainLog "AEGISDRIVE fullstack start completed"
} finally {
    Pop-Location
}
