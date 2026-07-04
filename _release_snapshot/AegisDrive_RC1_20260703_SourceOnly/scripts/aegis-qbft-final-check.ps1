# AegisDrive QBFT Final - Check Script (PowerShell)
# Verifies 4 validators + 1 rpc node + Cloud API are healthy and functional

$ErrorActionPreference = "Continue"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive QBFT Final - Health Check" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$allPass = $true
$partialCount = 0

# 1. Validator Containers Running
Write-Host "--- 1. Validator Container Status ---" -ForegroundColor Cyan
for ($i = 1; $i -le 4; $i++) {
    $running = docker ps --filter "name=aegisdrive-qbft-validator-$i" --format "{{.Status}}" 2>$null
    if ($running) {
        Write-Host "  [PASS] qbft-validator-$i Running: $running" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] qbft-validator-$i NOT running" -ForegroundColor Red
        $allPass = $false
    }
}
Write-Host ""

# 2. RPC Node Container Running
Write-Host "--- 2. RPC Node Container Status ---" -ForegroundColor Cyan
$rpcRunning = docker ps --filter "name=aegisdrive-qbft-rpc" --format "{{.Status}}" 2>$null
if ($rpcRunning) {
    Write-Host "  [PASS] qbft-rpc Running: $rpcRunning" -ForegroundColor Green
} else {
    Write-Host "  [FAIL] qbft-rpc NOT running" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 3. Cloud API Container Running
Write-Host "--- 3. Cloud API Container Status ---" -ForegroundColor Cyan
$apiRunning = docker ps --filter "name=aegisdrive-qbft-cloud-api" --format "{{.Status}}" 2>$null
if ($apiRunning) {
    Write-Host "  [PASS] qbft-cloud-api Running: $apiRunning" -ForegroundColor Green
} else {
    Write-Host "  [FAIL] qbft-cloud-api NOT running" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 4. RPC eth_blockNumber
Write-Host "--- 4. RPC eth_blockNumber ---" -ForegroundColor Cyan
try {
    $body = '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}'
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 10
    $blockNum = [Convert]::ToInt64($resp.result, 16)
    Write-Host "  [PASS] RPC eth_blockNumber: block=$blockNum" -ForegroundColor Green
} catch {
    Write-Host "  [FAIL] RPC eth_blockNumber unreachable: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 5. chainId
Write-Host "--- 5. RPC chainId ---" -ForegroundColor Cyan
try {
    $body = '{"jsonrpc":"2.0","method":"eth_chainId","params":[],"id":1}'
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 5
    $chainId = [Convert]::ToInt64($resp.result, 16)
    if ($chainId -eq 20261209) {
        Write-Host "  [PASS] chainId is 20261209" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] chainId is $chainId, expected 20261209" -ForegroundColor Red
        $allPass = $false
    }
} catch {
    Write-Host "  [FAIL] chainId query failed: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 6. Peer Count
Write-Host "--- 6. Peer Count ---" -ForegroundColor Cyan
try {
    $body = '{"jsonrpc":"2.0","method":"net_peerCount","params":[],"id":1}'
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 5
    $peerCount = [Convert]::ToInt64($resp.result, 16)
    Write-Host "  [PASS] peerCount: $peerCount" -ForegroundColor Green
} catch {
    Write-Host "  [FAIL] peerCount query failed: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 7. QBFT validators
Write-Host "--- 7. QBFT Validators ---" -ForegroundColor Cyan
try {
    $body = '{"jsonrpc":"2.0","method":"qbft_getValidatorsByBlockNumber","params":["latest"],"id":1}'
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 5
    if ($resp.result -and $resp.result.Count -ge 4) {
        Write-Host "  [PASS] QBFT validators: $($resp.result.Count) nodes" -ForegroundColor Green
    } elseif ($resp.result) {
        Write-Host "  [PARTIAL] QBFT validators: $($resp.result.Count) nodes (expected >=4)" -ForegroundColor Yellow
        $partialCount++
    } elseif ($resp.error) {
        Write-Host "  [PARTIAL] qbft_getValidatorsByBlockNumber not available: $($resp.error.message)" -ForegroundColor Yellow
        $partialCount++
    }
} catch {
    Write-Host "  [PARTIAL] qbft_getValidatorsByBlockNumber query failed: $_" -ForegroundColor Yellow
    $partialCount++
}
Write-Host ""

# 8. Cloud API /health
Write-Host "--- 8. Cloud API /health ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8001/health" -Method Get -TimeoutSec 10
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

# 9. Cloud API /api/v1/chain/status
Write-Host "--- 9. Cloud API /api/v1/chain/status ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8001/api/v1/chain/status" -Method Get -TimeoutSec 10
    if ($resp.success) {
        Write-Host "  [PASS] Chain status connected" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] Chain status returned error" -ForegroundColor Red
        $allPass = $false
    }
} catch {
    Write-Host "  [FAIL] Chain status unreachable: $_" -ForegroundColor Red
    $allPass = $false
}
Write-Host ""

# 10. Cloud API /api/v1/evidence/status
Write-Host "--- 10. Cloud API /api/v1/evidence/status ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8001/api/v1/evidence/status" -Method Get -TimeoutSec 10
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

# 11. Cloud API /api/v1/governance/identities
Write-Host "--- 11. Cloud API /api/v1/governance/identities ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8001/api/v1/governance/identities" -Method Get -TimeoutSec 10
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

# 12. Cloud API /api/v1/governance/trust-view
Write-Host "--- 12. Cloud API /api/v1/governance/trust-view ---" -ForegroundColor Cyan
try {
    $resp = Invoke-RestMethod -Uri "http://127.0.0.1:8001/api/v1/governance/trust-view" -Method Get -TimeoutSec 10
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

# 13. Evidence Contract Target
Write-Host "--- 13. Evidence Contract Target ---" -ForegroundColor Cyan
$envFile = "configs\env\qbft-final.local.env"
$contract = ""
if (Test-Path $envFile) {
    Get-Content $envFile | ForEach-Object {
        if ($_ -match "EVIDENCE_ANCHOR_CONTRACT=(.+)" -and $_ -notmatch "^#") {
            $contract = $matches[1].Trim()
        }
    }
}
if ($contract -and $contract -notmatch "YOUR_") {
    Write-Host "  [PASS] Evidence contract target configured: $contract" -ForegroundColor Green
} else {
    Write-Host "  [PARTIAL] Evidence contract target NOT configured" -ForegroundColor Yellow
    $partialCount++
}
Write-Host ""

# 14. Signer Configuration
Write-Host "--- 14. Signer Configuration ---" -ForegroundColor Cyan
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
if ($signer -and $signer -notmatch "YOUR_" -and $pk) {
    Write-Host "  [PASS] Signer configured: $signer" -ForegroundColor Green
} else {
    Write-Host "  [PARTIAL] Signer NOT configured - evidence anchor will be PARTIAL" -ForegroundColor Yellow
    $partialCount++
}
Write-Host ""

# Summary
Write-Host "========================================" -ForegroundColor Cyan
if ($allPass) {
    Write-Host " QBFT Final Status: HEALTHY" -ForegroundColor Green
} else {
    Write-Host " QBFT Final Status: ISSUES DETECTED" -ForegroundColor Red
}
if ($partialCount -gt 0) {
    Write-Host " PARTIAL items: $partialCount (signer/contract not configured or QBFT API limited)" -ForegroundColor Yellow
}
Write-Host "========================================" -ForegroundColor Cyan
