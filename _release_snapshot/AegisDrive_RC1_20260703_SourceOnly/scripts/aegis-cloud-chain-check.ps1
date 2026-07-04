# AegisDrive CloudChain - Check Script (PowerShell)
# Verifies Besu + Cloud API are healthy and functional

$ErrorActionPreference = "Continue"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive CloudChain - Health Check" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$allPass = $true
$partialCount = 0

# 1. Docker containers running
Write-Host "--- 1. Container Status ---" -ForegroundColor Cyan
$besuRunning = docker ps --filter "name=aegisdrive-besu-rpc" --format "{{.Status}}" 2>$null
$apiRunning = docker ps --filter "name=aegisdrive-cloud-api" --format "{{.Status}}" 2>$null

if ($besuRunning) {
    Write-Host "  [PASS] Besu container running: $besuRunning" -ForegroundColor Green
} else {
    Write-Host "  [FAIL] Besu container NOT running" -ForegroundColor Red
    $allPass = $false
}

if ($apiRunning) {
    Write-Host "  [PASS] Cloud API container running: $apiRunning" -ForegroundColor Green
} else {
    Write-Host "  [FAIL] Cloud API container NOT running" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 2. Besu RPC eth_blockNumber
Write-Host "--- 2. Besu RPC eth_blockNumber ---" -ForegroundColor Cyan
try {
    $body = '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}'
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 5
    $blockNum = [Convert]::ToInt64($resp.result, 16)
    Write-Host "  [PASS] Besu RPC responding. Block: $blockNum" -ForegroundColor Green
} catch {
    Write-Host "  [FAIL] Besu RPC unreachable: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 3. Cloud API /health
Write-Host "--- 3. Cloud API /health ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8000/health" -Method Get -TimeoutSec 5
    if ($resp.success) {
        Write-Host "  [PASS] Cloud API /health: OK" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] Cloud API /health returned: $($resp | ConvertTo-Json)" -ForegroundColor Red
        $allPass = $false
    }
} catch {
    Write-Host "  [FAIL] Cloud API /health unreachable: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 4. Cloud API /api/v1/chain/status
Write-Host "--- 4. Cloud API /api/v1/chain/status ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8000/api/v1/chain/status" -Method Get -TimeoutSec 5
    if ($resp.success) {
        Write-Host "  [PASS] Chain status connected: $($resp.data | ConvertTo-Json -Depth 3)" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] Chain status returned error" -ForegroundColor Red
        $allPass = $false
    }
} catch {
    Write-Host "  [FAIL] Chain status unreachable: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 5. Cloud API /api/v1/evidence/status
Write-Host "--- 5. Cloud API /api/v1/evidence/status ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8000/api/v1/evidence/status" -Method Get -TimeoutSec 5
    if ($resp.success) {
        Write-Host "  [PASS] Evidence status available" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] Evidence status returned error" -ForegroundColor Red
        $allPass = $false
    }
} catch {
    Write-Host "  [FAIL] Evidence status unreachable: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 6. Cloud API /api/v1/governance/identities
Write-Host "--- 6. Cloud API /api/v1/governance/identities ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8000/api/v1/governance/identities" -Method Get -TimeoutSec 5
    if ($resp.success) {
        Write-Host "  [PASS] Governance identities available" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] Governance identities returned error" -ForegroundColor Red
        $allPass = $false
    }
} catch {
    Write-Host "  [FAIL] Governance identities unreachable: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 7. Cloud API /api/v1/governance/trust-view
Write-Host "--- 7. Cloud API /api/v1/governance/trust-view ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8000/api/v1/governance/trust-view" -Method Get -TimeoutSec 5
    if ($resp.success) {
        Write-Host "  [PASS] Trust-view available" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] Trust-view returned error" -ForegroundColor Red
        $allPass = $false
    }
} catch {
    Write-Host "  [FAIL] Trust-view unreachable: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 8. Evidence contract target
Write-Host "--- 8. Evidence Contract Target ---" -ForegroundColor Cyan
$envFile = "configs\env\cloud-chain.local.env"
$contract = ""
if (Test-Path $envFile) {
    Get-Content $envFile | ForEach-Object {
        if ($_ -match "EVIDENCE_ANCHOR_CONTRACT=(.+)") {
            $contract = $matches[1].Trim()
        }
    }
}
if ($contract -and $contract -notmatch "YOUR_") {
    Write-Host "  [PASS] Evidence contract configured for AegisDrive Besu network: $contract" -ForegroundColor Green
} else {
    Write-Host "  [PARTIAL] Evidence contract NOT configured" -ForegroundColor Yellow
    $partialCount++
}
Write-Host ""

# 9 & 10. Signer check and demo anchor
Write-Host "--- 9. Signer Configuration ---" -ForegroundColor Cyan
$signer = ""
$pk = ""
if (Test-Path $envFile) {
    Get-Content $envFile | ForEach-Object {
        if ($_ -match "ANCHOR_SIGNER_ADDRESS=(.+)" -and $_ -notmatch "^#") {
            $signer = $matches[1].Trim()
        }
        if ($_ -match "ANCHOR_SIGNER_PRIVATE_KEY=(.+)" -and $_ -notmatch "^#") {
            $pk = $matches[1].Trim()
        }
    }
}

$signerConfigured = $signer -and $signer -notmatch "YOUR_" -and $pk
if ($signerConfigured) {
    Write-Host "  [PASS] Signer configured: $signer" -ForegroundColor Green
    
    Write-Host ""
    Write-Host "--- 10. Demo Evidence Submission ---" -ForegroundColor Cyan
    try {
        $body = @{
            evidence_id = "cloud-chain-demo-$(Get-Date -Format 'yyyyMMddHHmmss')"
            event_type = "cloud_chain_health_check"
            domain = "system"
            payload = @{ check = "cloud-chain-demo" }
            payload_hash = "demo-hash"
        } | ConvertTo-Json
        
        $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8000/api/v1/evidence/anchor" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 10
        if ($resp.success) {
            $data = $resp.data
            if ($data.anchor_status -eq "ANCHORED" -and $data.tx_hash -and $data.block_number) {
                Write-Host "  [PASS] Real anchor: tx_hash=$($data.tx_hash) block=$($data.block_number)" -ForegroundColor Green
            } elseif ($data.anchor_status -eq "PENDING") {
                Write-Host "  [PARTIAL] Anchor returned PENDING" -ForegroundColor Yellow
                $partialCount++
            } else {
                Write-Host "  [WARN] Anchor returned: $($data | ConvertTo-Json)" -ForegroundColor Yellow
            }
        } else {
            Write-Host "  [FAIL] Evidence anchor failed: $($resp | ConvertTo-Json)" -ForegroundColor Red
            $allPass = $false
        }
    } catch {
        Write-Host "  [FAIL] Evidence anchor error: $_" -ForegroundColor Red
        $allPass = $false
    }
} else {
    Write-Host "  [PARTIAL] Signer NOT configured - evidence anchor will be PARTIAL" -ForegroundColor Yellow
    Write-Host "  [INFO] To enable anchoring, edit configs/env/cloud-chain.local.env and set:" -ForegroundColor Yellow
    Write-Host "    EVIDENCE_ANCHOR_CONTRACT=<contract address>" -ForegroundColor Yellow
    Write-Host "    ANCHOR_SIGNER_ADDRESS=<signer address>" -ForegroundColor Yellow
    Write-Host "    ANCHOR_SIGNER_PRIVATE_KEY=<private key>" -ForegroundColor Yellow
    $partialCount++
}
Write-Host ""

# Summary
Write-Host "========================================" -ForegroundColor Cyan
if ($allPass) {
    Write-Host " CloudChain Status: HEALTHY" -ForegroundColor Green
} else {
    Write-Host " CloudChain Status: ISSUES DETECTED" -ForegroundColor Red
}
if ($partialCount -gt 0) {
    Write-Host " PARTIAL items: $partialCount (signer/contract not configured)" -ForegroundColor Yellow
}
Write-Host "========================================" -ForegroundColor Cyan
