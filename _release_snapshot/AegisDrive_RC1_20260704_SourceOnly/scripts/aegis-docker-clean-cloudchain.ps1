# AegisDrive Besu compatibility clean script (PowerShell)
# Removes AegisDrive Besu/Cloud API containers and images only. Volumes preserved by default.
# Use -WithVolumes to also remove volumes.

param([switch]$WithVolumes)

$ErrorActionPreference = "Continue"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive Besu Compatibility - Docker Clean" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$containers = @(
    "aegisdrive-cloudchain-besu",
    "aegisdrive-cloudchain-besu-rpc-check",
    "aegisdrive-cloudchain-api",
    "aegisdrive-cloudchain-init",
    "aegisdrive-besu",
    "aegisdrive-cloud-api",
    "aegisdrive-besu-rpc",
    "aegisdrive-besu-rpc-check",
    "aegisdrive-besu-init",
    "aegisdrive-console-web",
    "aegisdrive-mysql",
    "aegisdrive-minio"
)

$images = @(
    "docker-cloud-api:latest",
    "docker-cloud-chain-init:latest",
    "aegisdrive-console-web:latest",
    "aegisdrive-cloud-api-go:latest",
    "aegisdrive/cloud-api:12.10-cloudchain-final",
    "aegisdrive/cloud-chain-init:12.10-cloudchain-final",
    "aegisdrive/besu:24.5.2-cloudchain-final"
)

$networks = @(
    "docker_cloud-chain-net",
    "aegisdrive-cloud-chain-net",
    "docker_aegisdrive-net",
    "aegisdrive-net"
)

$volumes = @(
    "docker_cloudchain-besu-data",
    "docker_cloudchain-api-runtime",
    "docker_cloudchain-api-reports",
    "docker_cloud-runtime",
    "docker_cloud-reports",
    "docker_cloud-besu-data",
    "docker_aegisdrive_besu_rpc_data",
    "docker_aegisdrive_cloud_api_runtime",
    "docker_aegisdrive_cloud_api_reports",
    "docker_aegisdrive_mysql_data",
    "docker_aegisdrive_minio_data"
)

# Stop and remove containers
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

# Remove images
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

# Remove networks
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

# Remove volumes (only with -WithVolumes)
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
Write-Host "[DONE] AegisDrive Besu cleanup complete." -ForegroundColor Green
