param(
    [string]$ComposeFile = "infra/docker/docker-compose.aegisdrive-final.yml",
    [switch]$SkipUp
)

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$logsDir = Join-Path $root "logs"
Ensure-AegisDir $logsDir
$ts = Get-AegisTimestamp
$log = Join-Path $logsDir "docker_fullstack_$ts.log"

Push-Location $root
try {
    Write-AegisLog $log "Validating docker compose config: $ComposeFile"
    docker compose -f $ComposeFile config --quiet 2>&1 | Tee-Object -FilePath $log -Append | Out-Host
    if ($LASTEXITCODE -ne 0) {
        throw "DOCKER_COMPOSE_CONFIG_FAILED"
    }

    Write-AegisLog $log "Building docker compose stack"
    docker compose -f $ComposeFile build 2>&1 | Tee-Object -FilePath $log -Append | Out-Host
    if ($LASTEXITCODE -ne 0) {
        throw "DOCKER_COMPOSE_BUILD_FAILED"
    }

    if (-not $SkipUp) {
        Write-AegisLog $log "Starting docker compose stack"
        docker compose -f $ComposeFile up -d 2>&1 | Tee-Object -FilePath $log -Append | Out-Host
        if ($LASTEXITCODE -ne 0) {
            throw "DOCKER_COMPOSE_UP_FAILED"
        }
        & powershell -ExecutionPolicy Bypass -File (Join-Path $root "scripts\check_aegisdrive_fullstack.ps1") 2>&1 | Tee-Object -FilePath $log -Append | Out-Host
        if ($LASTEXITCODE -ne 0) {
            throw "FULLSTACK_HEALTH_CHECK_FAILED"
        }
    }
} finally {
    Pop-Location
}
