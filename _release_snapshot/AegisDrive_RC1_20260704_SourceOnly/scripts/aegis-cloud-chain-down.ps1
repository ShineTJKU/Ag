# AegisDrive CloudChain - Stop Script (PowerShell)

$ErrorActionPreference = "Continue"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive CloudChain - Stop" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$envFile = "configs\env\cloud-chain.local.env"

if (-not (Test-Path $envFile)) {
    Write-Host "[WARN] cloud-chain.local.env not found, using defaults" -ForegroundColor Yellow
    $envFile = "configs\env\cloud-chain.local.example.env"
}

$composeCmd = if (Get-Command "docker compose" -ErrorAction SilentlyContinue) { "docker compose" } else { "docker-compose" }

Write-Host "[INFO] Stopping CloudChain..." -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.cloud-chain.yml" --env-file $envFile down 2>&1

Write-Host "[OK] CloudChain stopped." -ForegroundColor Green
