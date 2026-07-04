# AegisDrive CloudChain - Logs Script (PowerShell)

$ErrorActionPreference = "Continue"

$composeCmd = if (Get-Command "docker compose" -ErrorAction SilentlyContinue) { "docker compose" } else { "docker-compose" }
$envFile = "configs\env\cloud-chain.local.env"
if (-not (Test-Path $envFile)) { $envFile = "configs\env\cloud-chain.local.example.env" }

Write-Host ""
Write-Host "=== Besu Logs (last 30 lines) ===" -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.cloud-chain.yml" --env-file $envFile logs --tail=30 besu 2>&1

Write-Host ""
Write-Host "=== Cloud API Logs (last 30 lines) ===" -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.cloud-chain.yml" --env-file $envFile logs --tail=30 cloud-api 2>&1

Write-Host ""
Write-Host "[INFO] Use 'docker compose logs -f' for live logs" -ForegroundColor Yellow
