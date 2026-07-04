# AegisDrive CloudChain - Package Script (PowerShell)
# Creates dist/docker/cloud-chain-final/ with all necessary files and images

$ErrorActionPreference = "Stop"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive CloudChain - Package" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$packageDir = "dist\docker\cloud-chain-final"
$imagesDir = "$packageDir\images"

# Create directory structure
Write-Host "[INFO] Creating package directory structure..." -ForegroundColor Cyan
$dirs = @(
    $packageDir,
    $imagesDir,
    "$packageDir\configs\env",
    "$packageDir\configs\deployment",
    "$packageDir\scripts",
    "$packageDir\docs\deployment",
    "$packageDir\docs\security"
)
foreach ($d in $dirs) {
    New-Item -ItemType Directory -Force -Path $d | Out-Null
}
Write-Host "[OK] Directory structure created" -ForegroundColor Green

# Copy compose file
Write-Host "[INFO] Copying docker-compose..." -ForegroundColor Cyan
Copy-Item "infra\docker\docker-compose.cloud-chain.yml" "$packageDir\" -Force
Write-Host "  [OK] docker-compose.cloud-chain.yml" -ForegroundColor Green

# Copy env templates
Write-Host "[INFO] Copying env templates..." -ForegroundColor Cyan
Copy-Item "configs\env\cloud-chain.local.example.env" "$packageDir\configs\env\" -Force
Copy-Item "configs\env\cloud-chain.server.example.env" "$packageDir\configs\env\" -Force
Write-Host "  [OK] env templates" -ForegroundColor Green

# Copy deployment configs
Write-Host "[INFO] Copying deployment configs..." -ForegroundColor Cyan
Copy-Item "configs\deployment\cloud-chain.local.json" "$packageDir\configs\deployment\" -Force
Copy-Item "configs\deployment\cloud-chain.server.json" "$packageDir\configs\deployment\" -Force
Write-Host "  [OK] deployment configs" -ForegroundColor Green

# Copy scripts
Write-Host "[INFO] Copying scripts..." -ForegroundColor Cyan
$scripts = @(
    "scripts\aegis-cloud-chain-up.ps1",
    "scripts\aegis-cloud-chain-down.ps1",
    "scripts\aegis-cloud-chain-check.ps1",
    "scripts\aegis-cloud-chain-logs.ps1",
    "scripts\aegis-docker-clean-cloudchain.ps1",
    "scripts\aegis-cloud-chain-up.sh",
    "scripts\aegis-cloud-chain-down.sh",
    "scripts\aegis-cloud-chain-check.sh",
    "scripts\aegis-cloud-chain-logs.sh",
    "scripts\aegis-docker-clean-cloudchain.sh"
)
foreach ($s in $scripts) {
    if (Test-Path $s) {
        Copy-Item $s "$packageDir\scripts\" -Force
        Write-Host "  [OK] $(Split-Path $s -Leaf)" -ForegroundColor Green
    }
}

# Copy docs
Write-Host "[INFO] Copying docs..." -ForegroundColor Cyan
if (Test-Path "docs\deployment\cloud_chain_docker_product.md") {
    Copy-Item "docs\deployment\cloud_chain_docker_product.md" "$packageDir\docs\deployment\" -Force
}
if (Test-Path "docs\deployment\cloud_chain_final_release.md") {
    Copy-Item "docs\deployment\cloud_chain_final_release.md" "$packageDir\docs\deployment\" -Force
}
if (Test-Path "docs\security\cloud_api_chain_write_boundary.md") {
    Copy-Item "docs\security\cloud_api_chain_write_boundary.md" "$packageDir\docs\security\" -Force
}
if (Test-Path "docs\security\contract_access_control_audit.md") {
    Copy-Item "docs\security\contract_access_control_audit.md" "$packageDir\docs\security\" -Force
}
Write-Host "  [OK] docs" -ForegroundColor Green

# Tag and export Docker images
Write-Host "[INFO] Tagging Docker images..." -ForegroundColor Cyan

# Besu image
$besuId = docker images -q hyperledger/besu:24.5.2 2>$null
if (-not $besuId) {
    Write-Host "[INFO] Pulling hyperledger/besu:24.5.2..." -ForegroundColor Yellow
    docker pull hyperledger/besu:24.5.2
}
docker tag hyperledger/besu:24.5.2 aegisdrive/besu:24.5.2-cloudchain-final 2>$null
Write-Host "  [OK] aegisdrive/besu:24.5.2-cloudchain-final" -ForegroundColor Green

# Cloud API image (build if needed)
$apiId = docker images -q aegisdrive/cloud-api:12.10-cloudchain-final 2>$null
if (-not $apiId) {
    Write-Host "[INFO] Building aegisdrive/cloud-api:12.10-cloudchain-final..." -ForegroundColor Yellow
    docker build -t aegisdrive/cloud-api:12.10-cloudchain-final -f apps\cloud-api\Dockerfile .
}
Write-Host "  [OK] aegisdrive/cloud-api:12.10-cloudchain-final" -ForegroundColor Green

# Pull python:3.12-slim if needed
$pythonId = docker images -q python:3.12-slim 2>$null
if (-not $pythonId) {
    docker pull python:3.12-slim
}

# Export images
Write-Host "[INFO] Exporting Docker images..." -ForegroundColor Cyan
docker save -o "$imagesDir\aegisdrive-besu-24.5.2-cloudchain-final.tar" aegisdrive/besu:24.5.2-cloudchain-final
Write-Host "  [OK] aegisdrive-besu-24.5.2-cloudchain-final.tar" -ForegroundColor Green

docker save -o "$imagesDir\aegisdrive-cloud-api-12.10-cloudchain-final.tar" aegisdrive/cloud-api:12.10-cloudchain-final
Write-Host "  [OK] aegisdrive-cloud-api-12.10-cloudchain-final.tar" -ForegroundColor Green

docker save -o "$imagesDir\python-3.12-slim.tar" python:3.12-slim
Write-Host "  [OK] python-3.12-slim.tar" -ForegroundColor Green

# Generate package manifest
$manifest = @{
    package = "cloud-chain-final"
    version = "12.10"
    created_at = (Get-Date -Format "yyyy-MM-ddTHH:mm:ssK")
    images = @(
        "aegisdrive/besu:24.5.2-cloudchain-final",
        "aegisdrive/cloud-api:12.10-cloudchain-final",
        "python:3.12-slim"
    )
    components = @(
        "Single-node Besu (Clique consensus)",
        "Cloud API (FastAPI)"
    )
    scripts = @(
        "aegis-cloud-chain-up.ps1/.sh",
        "aegis-cloud-chain-down.ps1/.sh",
        "aegis-cloud-chain-check.ps1/.sh",
        "aegis-cloud-chain-logs.ps1/.sh",
        "aegis-docker-clean-cloudchain.ps1/.sh"
    )
}
$manifest | ConvertTo-Json -Depth 5 | Set-Content -Path "$packageDir\package_manifest.json" -Encoding UTF8
Write-Host "  [OK] package_manifest.json" -ForegroundColor Green

# Generate SHA256SUMS
Write-Host "[INFO] Generating SHA256SUMS..." -ForegroundColor Cyan
$hashes = Get-ChildItem -Path $imagesDir -Filter "*.tar" | ForEach-Object {
    $hash = (Get-FileHash -Path $_.FullName -Algorithm SHA256).Hash
    "$hash  $($_.Name)"
}
$hashes -join "`n" | Set-Content -Path "$packageDir\SHA256SUMS.txt"
Write-Host "  [OK] SHA256SUMS.txt" -ForegroundColor Green

# Generate README
$readme = @"
# AegisDrive CloudChain Final

## Overview
Single-node Besu (Clique consensus) + Cloud API (FastAPI).
Simple and lightweight chain backend for AegisDrive.

## Quick Start
1. Import images:
   docker load -i images/*.tar

2. Start:
   ./scripts/aegis-cloud-chain-up.sh          (Linux/Mac)
   .\scripts\aegis-cloud-chain-up.ps1          (Windows)

3. Check:
   ./scripts/aegis-cloud-chain-check.sh
   .\scripts\aegis-cloud-chain-check.ps1

4. Stop:
   ./scripts/aegis-cloud-chain-down.sh
   .\scripts\aegis-cloud-chain-down.ps1

## Cleanup:
   ./scripts/aegis-docker-clean-cloudchain.sh
   .\scripts\aegis-docker-clean-cloudchain.ps1

## Services
- Besu RPC: http://localhost:8545
- Cloud API: http://localhost:8000

## Security
- Cloud API is the ONLY chain write interface
- Frontend must NOT connect to Besu directly
- Signer/contract configuration is required for evidence anchoring
"@
Set-Content -Path "$packageDir\README_CLOUDCHAIN_FINAL.md" -Value $readme -Encoding UTF8
Write-Host "  [OK] README_CLOUDCHAIN_FINAL.md" -ForegroundColor Green

Write-Host ""
Write-Host "========================================" -ForegroundColor Green
Write-Host " CloudChain Final package created!" -ForegroundColor Green
Write-Host " Output: $packageDir\" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Green
