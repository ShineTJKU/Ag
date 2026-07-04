# Fix: Add --min-gas-price=0 to all Besu validators
$composeFile = "C:\Users\29170\Desktop\AegisDrive\infra\docker\docker-compose.qbft-final.yml"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Fixing Docker Compose (min-gas-price)" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

# Read file
$content = Get-Content $composeFile -Raw

# Check if already fixed
if ($content -match "--min-gas-price=0") {
    Write-Host "[SKIP] --min-gas-price=0 already present" -ForegroundColor Yellow
    exit 0
}

# Add --min-gas-price=0 after each --rpc-http-api=... line
$lines = $content -split "`n"
$newLines = @()
$fixed = 0

foreach ($line in $lines) {
    $newLines += $line
    # If line contains --rpc-http-api= and next line is NOT --min-gas-price=0
    if ($line -match "--rpc-http-api=ETH,NET,WE3,QBFT,TXPOOL,ADMIN") {
        $newLines += "      - --min-gas-price=0"
        $fixed++
    }
}

# Write back
$newContent = $newLines -join "`n"
Set-Content -Path $composeFile -Value $newContent -Encoding UTF8NoBOM

Write-Host "[OK] Fixed $fixed validator(s)" -ForegroundColor Green
Write-Host "  Added: --min-gas-price=0" -ForegroundColor Green
Write-Host ""
Write-Host "Next: Restart blockchain" -ForegroundColor Cyan
Write-Host "  .\scripts\aegis-qbft-final-down.ps1" -ForegroundColor Yellow
Write-Host "  .\scripts\aegis-qbft-final-up.ps1" -ForegroundColor Yellow
