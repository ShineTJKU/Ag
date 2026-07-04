# AegisDrive QBFT Final - Logs Script (PowerShell)

$ErrorActionPreference = "Continue"

$composeCmd = if (Get-Command "docker compose" -ErrorAction SilentlyContinue) { "docker compose" } else { "docker-compose" }
$envFile = "configs\env\qbft-final.local.env"
if (-not (Test-Path $envFile)) { $envFile = "configs\env\qbft-final.local.example.env" }

Write-Host ""
Write-Host "=== Validator-1 Logs (last 20 lines) ===" -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.qbft-final.yml" --env-file $envFile logs --tail=20 qbft-validator-1 2>&1

Write-Host ""
Write-Host "=== Validator-2 Logs (last 20 lines) ===" -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.qbft-final.yml" --env-file $envFile logs --tail=20 qbft-validator-2 2>&1

Write-Host ""
Write-Host "=== RPC Node Logs (last 30 lines) ===" -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.qbft-final.yml" --env-file $envFile logs --tail=30 qbft-rpc 2>&1

Write-Host ""
Write-Host "=== Cloud API Logs (last 30 lines) ===" -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.qbft-final.yml" --env-file $envFile logs --tail=30 qbft-cloud-api 2>&1

Write-Host ""
Write-Host "[INFO] Use 'docker compose -f infra/docker/docker-compose.qbft-final.yml logs -f' for live logs" -ForegroundColor Yellow
