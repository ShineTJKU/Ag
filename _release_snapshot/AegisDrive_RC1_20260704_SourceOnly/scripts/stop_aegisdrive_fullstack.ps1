param(
    [string]$ComposeFile = "infra/docker/docker-compose.platform-qbft.yml"
)

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$logsDir = Join-Path $root "logs"
Ensure-AegisDir $logsDir
$log = Join-Path $logsDir ("fullstack_stop_{0}.log" -f (Get-AegisTimestamp))

Write-AegisLog $log "Stopping Qt Cockpit"
Get-Process -Name "aegisdrive_qt_cockpit" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue

Write-AegisLog $log "Stopping Gateway"
Get-Process -Name "aegisdrive_gateway" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue

Write-AegisLog $log "Stopping Simulator on port 8400"
$simPort = Get-NetTCPConnection -LocalPort 8400 -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" } | Select-Object -First 1
if ($simPort) {
    Stop-Process -Id $simPort.OwningProcess -Force -ErrorAction SilentlyContinue
}

Write-AegisLog $log "Stopping Docker cloud-chain stack"
Push-Location $root
try {
    docker compose -f $ComposeFile down | Tee-Object -FilePath $log -Append | Out-Host
} finally {
    Pop-Location
}
