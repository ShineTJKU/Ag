# AegisDrive CloudChain - Start Script (PowerShell)
# Starts Besu + Cloud API via docker-compose.cloud-chain.yml

$ErrorActionPreference = "Stop"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive CloudChain - Start" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

# Check Docker
try {
    docker --version | Out-Null
    Write-Host "[OK] Docker available" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] Docker not found. Please install Docker." -ForegroundColor Red
    exit 1
}

# Check docker compose
$composeCmd = $null
try {
    docker compose version | Out-Null
    $composeCmd = "docker compose"
    Write-Host "[OK] docker compose available" -ForegroundColor Green
} catch {
    try {
        docker-compose --version | Out-Null
        $composeCmd = "docker-compose"
        Write-Host "[OK] docker-compose available" -ForegroundColor Green
    } catch {
        Write-Host "[FAIL] docker compose not found." -ForegroundColor Red
        exit 1
    }
}

# Check env file
$envFile = "configs\env\cloud-chain.local.env"
$envExample = "configs\env\cloud-chain.local.example.env"

if (-not (Test-Path $envFile)) {
    Write-Host "[INFO] cloud-chain.local.env not found. Creating from example..." -ForegroundColor Yellow
    Copy-Item $envExample $envFile
    Write-Host "[INFO] Created: $envFile" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "========================================" -ForegroundColor Magenta
    Write-Host " IMPORTANT: Edit configs\env\cloud-chain.local.env" -ForegroundColor Magenta
    Write-Host " to configure your signer (optional):" -ForegroundColor Magenta
    Write-Host "   EVIDENCE_ANCHOR_CONTRACT=<contract address>" -ForegroundColor Magenta
    Write-Host "   ANCHOR_SIGNER_ADDRESS=<signer address>" -ForegroundColor Magenta
    Write-Host "   ANCHOR_SIGNER_PRIVATE_KEY=<private key>" -ForegroundColor Magenta
    Write-Host "========================================" -ForegroundColor Magenta
    Write-Host ""
    Write-Host "[WARNING] Signer not configured - evidence anchor will be PARTIAL" -ForegroundColor Yellow
}

# Start services
Write-Host ""
Write-Host "[INFO] Starting CloudChain (Besu + Cloud API)..." -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.cloud-chain.yml" --env-file $envFile up --build -d 2>&1

if ($LASTEXITCODE -eq 0) {
    Write-Host ""
    Write-Host "========================================" -ForegroundColor Green
    Write-Host " CloudChain started!" -ForegroundColor Green
    Write-Host "" -ForegroundColor Green
    Write-Host " Services: Besu (:8545) + Cloud API (:8000)" -ForegroundColor Green
    Write-Host " Check status: .\scripts\aegis-cloud-chain-check.ps1" -ForegroundColor Green
    Write-Host " View logs:   .\scripts\aegis-cloud-chain-logs.ps1" -ForegroundColor Green
    Write-Host " Stop:        .\scripts\aegis-cloud-chain-down.ps1" -ForegroundColor Green
    Write-Host "========================================" -ForegroundColor Green
} else {
    Write-Host "[FAIL] docker compose up failed" -ForegroundColor Red
    exit 1
}
