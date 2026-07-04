# AegisDrive QBFT Final - Stop Script (PowerShell)

$ErrorActionPreference = "Continue"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive QBFT Final - Stop" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$envFile = "configs\env\qbft-final.local.env"

if (-not (Test-Path $envFile)) {
    Write-Host "[WARN] qbft-final.local.env not found, using defaults" -ForegroundColor Yellow
    $envFile = "configs\env\qbft-final.local.example.env"
}

$composeCmd = if (Get-Command "docker compose" -ErrorAction SilentlyContinue) { "docker compose" } else { "docker-compose" }

Write-Host "[INFO] Stopping QBFT Final..." -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.qbft-final.yml" --env-file $envFile down 2>&1

Write-Host "[OK] QBFT Final stopped." -ForegroundColor Green
