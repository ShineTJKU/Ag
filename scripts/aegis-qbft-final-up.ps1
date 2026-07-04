# AegisDrive QBFT Final - Start Script (PowerShell)
# Starts 4 validators + 1 rpc node + Cloud API via docker-compose.qbft-final.yml

$ErrorActionPreference = "Stop"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive QBFT Final - Start" -ForegroundColor Cyan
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

# Check QBFT config
$genesisFile = "infra\besu\qbft-final\genesis.json"
$staticNodes = "infra\besu\qbft-final\static-nodes.json"

if (-not (Test-Path $genesisFile) -or -not (Test-Path $staticNodes)) {
    Write-Host "[WARN] QBFT config not found. Run generate script first:" -ForegroundColor Yellow
    Write-Host "  .\scripts\aegis-qbft-generate.ps1 -Force" -ForegroundColor Yellow
    exit 1
}

# Check that nodekeys are not placeholders
$nodekey1 = Get-Content "infra\besu\qbft-final\validator-1\nodekey" -Raw
if ($nodekey1 -match "LOCAL_DEMO_ONLY_PLACEHOLDER|# LOCAL_DEMO") {
    Write-Host "[WARN] QBFT nodekeys are placeholders. Run generate script:" -ForegroundColor Yellow
    Write-Host "  .\scripts\aegis-qbft-generate.ps1 -Force" -ForegroundColor Yellow
    exit 1
}

# Check env file
$envFile = "configs\env\qbft-final.local.env"
$envExample = "configs\env\qbft-final.local.example.env"

if (-not (Test-Path $envFile)) {
    Write-Host "[INFO] qbft-final.local.env not found. Creating from example..." -ForegroundColor Yellow
    Copy-Item $envExample $envFile
    Write-Host "[INFO] Created: $envFile" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "========================================" -ForegroundColor Magenta
    Write-Host " IMPORTANT: Edit configs\env\qbft-final.local.env" -ForegroundColor Magenta
    Write-Host " to configure your signer (optional):" -ForegroundColor Magenta
    Write-Host "   EVIDENCE_ANCHOR_CONTRACT=<contract address>" -ForegroundColor Magenta
    Write-Host "   ANCHOR_SIGNER_ADDRESS=<signer address>" -ForegroundColor Magenta
    Write-Host "   ANCHOR_SIGNER_PRIVATE_KEY=<private key>" -ForegroundColor Magenta
    Write-Host "========================================" -ForegroundColor Magenta
    Write-Host ""
    Write-Host "[WARNING] Signer not configured - evidence anchor will be PARTIAL" -ForegroundColor Yellow
}

# Tag Besu image
$besuId = docker images -q hyperledger/besu:24.5.2 2>$null
if ($besuId) {
    docker tag hyperledger/besu:24.5.2 aegisdrive/besu:24.5.2-qbft-final 2>$null
    Write-Host "[OK] Besu image tagged" -ForegroundColor Green
}

# Start services
Write-Host ""
Write-Host "[INFO] Starting QBFT Final (4 validators + 1 rpc + Cloud API)..." -ForegroundColor Cyan
Write-Host "[INFO] This may take 2-3 minutes for all validators to sync..." -ForegroundColor Cyan
& $composeCmd -f "infra\docker\docker-compose.qbft-final.yml" --env-file $envFile up --build -d 2>&1

if ($LASTEXITCODE -eq 0) {
    Write-Host ""
    Write-Host "========================================" -ForegroundColor Green
    Write-Host " QBFT Final started!" -ForegroundColor Green
    Write-Host "" -ForegroundColor Green
    Write-Host " Services: 4 Validators + RPC (:8545) + Cloud API (:8001)" -ForegroundColor Green
    Write-Host " Check status: .\scripts\aegis-qbft-final-check.ps1" -ForegroundColor Green
    Write-Host " View logs:   .\scripts\aegis-qbft-final-logs.ps1" -ForegroundColor Green
    Write-Host " Stop:        .\scripts\aegis-qbft-final-down.ps1" -ForegroundColor Green
    Write-Host "========================================" -ForegroundColor Green
} else {
    Write-Host "[FAIL] docker compose up failed" -ForegroundColor Red
    exit 1
}
