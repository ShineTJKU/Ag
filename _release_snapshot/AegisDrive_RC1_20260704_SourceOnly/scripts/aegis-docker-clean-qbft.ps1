# AegisDrive QBFT Clean Script (PowerShell)
# Removes QBFT containers and images only. Volumes preserved by default.
# Use -WithVolumes to also remove volumes.

param([switch]$WithVolumes)

$ErrorActionPreference = "Continue"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive QBFT Final - Docker Clean" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$containers = @(
    "aegisdrive-qbft-validator-1",
    "aegisdrive-qbft-validator-2",
    "aegisdrive-qbft-validator-3",
    "aegisdrive-qbft-validator-4",
    "aegisdrive-qbft-rpc",
    "aegisdrive-qbft-cloud-api",
    "aegisdrive-qbft-rpc-check",
    "aegisdrive-qbft-init"
)

$images = @(
    "aegisdrive/cloud-api:12.10-qbft-final",
    "aegisdrive/qbft-init:12.10-qbft-final",
    "aegisdrive/besu:24.5.2-qbft-final"
)

$networks = @(
    "docker_qbft-net",
    "aegisdrive-qbft-net"
)

$volumes = @(
    "docker_qbft-validator-1-data",
    "docker_qbft-validator-2-data",
    "docker_qbft-validator-3-data",
    "docker_qbft-validator-4-data",
    "docker_qbft-rpc-data",
    "docker_qbft-api-runtime",
    "docker_qbft-api-reports"
)

Write-Host ""
Write-Host "--- Removing Containers ---" -ForegroundColor Cyan
foreach ($c in $containers) {
    $exists = docker ps -a --filter "name=$c" --format "{{.Names}}" 2>$null
    if ($exists) {
        docker stop $c 2>$null | Out-Null
        docker rm -f $c 2>$null | Out-Null
        Write-Host "  [OK] Removed container: $c" -ForegroundColor Green
    } else {
        Write-Host "  [SKIP] Container not found: $c" -ForegroundColor DarkGray
    }
}

Write-Host ""
Write-Host "--- Removing Images ---" -ForegroundColor Cyan
foreach ($img in $images) {
    $exists = docker images -q $img 2>$null
    if ($exists) {
        docker rmi -f $img 2>$null | Out-Null
        Write-Host "  [OK] Removed image: $img" -ForegroundColor Green
    } else {
        Write-Host "  [SKIP] Image not found: $img" -ForegroundColor DarkGray
    }
}

Write-Host ""
Write-Host "--- Removing Networks ---" -ForegroundColor Cyan
foreach ($net in $networks) {
    $exists = docker network ls --filter "name=$net" --format "{{.Name}}" 2>$null
    if ($exists) {
        docker network rm $net 2>$null | Out-Null
        Write-Host "  [OK] Removed network: $net" -ForegroundColor Green
    } else {
        Write-Host "  [SKIP] Network not found: $net" -ForegroundColor DarkGray
    }
}

if ($WithVolumes) {
    Write-Host ""
    Write-Host "--- Removing Volumes (WithVolumes) ---" -ForegroundColor Yellow
    foreach ($vol in $volumes) {
        $exists = docker volume ls --filter "name=$vol" --format "{{.Name}}" 2>$null
        if ($exists) {
            docker volume rm $vol 2>$null | Out-Null
            Write-Host "  [OK] Removed volume: $vol" -ForegroundColor Green
        } else {
            Write-Host "  [SKIP] Volume not found: $vol" -ForegroundColor DarkGray
        }
    }
} else {
    Write-Host ""
    Write-Host "[INFO] Volumes preserved. Use -WithVolumes to remove volumes." -ForegroundColor Yellow
}

Write-Host ""
Write-Host "[DONE] QBFT cleanup complete." -ForegroundColor Green
