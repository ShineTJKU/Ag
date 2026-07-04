#!/usr/bin/env bash
# AegisDrive CloudChain - Check Script (Bash)
# Verifies Besu + Cloud API are healthy and functional

ALL_PASS=true
PARTIAL_COUNT=0

echo "========================================"
echo " AegisDrive CloudChain - Health Check"
echo "========================================"
echo ""

# 1. Docker containers running
echo "--- 1. Container Status ---"
BESU_RUNNING=$(docker ps --filter "name=aegisdrive-besu-rpc" --format "{{.Status}}" 2>/dev/null)
API_RUNNING=$(docker ps --filter "name=aegisdrive-cloud-api" --format "{{.Status}}" 2>/dev/null)

if [ -n "$BESU_RUNNING" ]; then
    echo "  [PASS] Besu container running: $BESU_RUNNING"
else
    echo "  [FAIL] Besu container NOT running"
    ALL_PASS=false
fi

if [ -n "$API_RUNNING" ]; then
    echo "  [PASS] Cloud API container running: $API_RUNNING"
else
    echo "  [FAIL] Cloud API container NOT running"
    ALL_PASS=false
fi
echo ""

# 2. Besu RPC eth_blockNumber
echo "--- 2. Besu RPC eth_blockNumber ---"
BLOCK=$(curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}' \
    http://127.0.0.1:8545 2>/dev/null | grep -o '"result":"[^"]*"' | cut -d'"' -f4)

if [ -n "$BLOCK" ]; then
    BLOCK_DEC=$(printf "%d" "$BLOCK" 2>/dev/null || echo "$BLOCK")
    echo "  [PASS] Besu RPC responding. Block: $BLOCK_DEC"
else
    echo "  [FAIL] Besu RPC unreachable"
    ALL_PASS=false
fi
echo ""

# 3. Cloud API /health
echo "--- 3. Cloud API /health ---"
HEALTH=$(curl -s http://127.0.0.1:8000/health 2>/dev/null)
if echo "$HEALTH" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Cloud API /health: OK"
else
    echo "  [FAIL] Cloud API /health unreachable"
    ALL_PASS=false
fi
echo ""

# 4. Cloud API /api/v1/chain/status
echo "--- 4. Cloud API /api/v1/chain/status ---"
CHAIN=$(curl -s http://127.0.0.1:8000/api/v1/chain/status 2>/dev/null)
if echo "$CHAIN" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Chain status connected"
else
    echo "  [FAIL] Chain status returned error"
    ALL_PASS=false
fi
echo ""

# 5. Cloud API /api/v1/evidence/status
echo "--- 5. Cloud API /api/v1/evidence/status ---"
EVD=$(curl -s http://127.0.0.1:8000/api/v1/evidence/status 2>/dev/null)
if echo "$EVD" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Evidence status available"
else
    echo "  [FAIL] Evidence status returned error"
    ALL_PASS=false
fi
echo ""

# 6. Cloud API /api/v1/governance/identities
echo "--- 6. Cloud API /api/v1/governance/identities ---"
GOV=$(curl -s http://127.0.0.1:8000/api/v1/governance/identities 2>/dev/null)
if echo "$GOV" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Governance identities available"
else
    echo "  [FAIL] Governance identities returned error"
    ALL_PASS=false
fi
echo ""

# 7. Cloud API /api/v1/governance/trust-view
echo "--- 7. Cloud API /api/v1/governance/trust-view ---"
TRUST=$(curl -s http://127.0.0.1:8000/api/v1/governance/trust-view 2>/dev/null)
if echo "$TRUST" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Trust-view available"
else
    echo "  [FAIL] Trust-view returned error"
    ALL_PASS=false
fi
echo ""

# 8. Evidence contract target
echo "--- 8. Evidence Contract Target ---"
ENV_FILE="configs/env/cloud-chain.local.env"
CONTRACT=""
if [ -f "$ENV_FILE" ]; then
    CONTRACT=$(grep -E '^EVIDENCE_ANCHOR_CONTRACT=' "$ENV_FILE" | head -1 | cut -d'=' -f2- | tr -d '\r')
fi
if [ -n "$CONTRACT" ] && ! echo "$CONTRACT" | grep -q "YOUR_"; then
    echo "  [PASS] Evidence contract configured for AegisDrive Besu network: $CONTRACT"
else
    echo "  [PARTIAL] Evidence contract NOT configured"
    PARTIAL_COUNT=$((PARTIAL_COUNT + 1))
fi
echo ""

# 9 & 10. Signer check
echo "--- 9. Signer Configuration ---"
SIGNER=""
PK=""
if [ -f "$ENV_FILE" ]; then
    SIGNER=$(grep -E '^ANCHOR_SIGNER_ADDRESS=' "$ENV_FILE" | head -1 | cut -d'=' -f2- | tr -d '\r')
    PK=$(grep -E '^ANCHOR_SIGNER_PRIVATE_KEY=' "$ENV_FILE" | head -1 | cut -d'=' -f2- | tr -d '\r')
fi

if [ -n "$SIGNER" ] && ! echo "$SIGNER" | grep -q "YOUR_" && [ -n "$PK" ]; then
    echo "  [PASS] Signer configured: $SIGNER"

    echo ""
    echo "--- 10. Demo Evidence Submission ---"
    DEMO_ID="cloud-chain-demo-$(date +%Y%m%d%H%M%S)"
    ANCHOR=$(curl -s -X POST http://127.0.0.1:8000/api/v1/evidence/anchor \
        -H 'Content-Type: application/json' \
        -d "{\"evidence_id\":\"$DEMO_ID\",\"event_type\":\"cloud_chain_health_check\",\"domain\":\"system\",\"payload\":{\"check\":\"cloud-chain-demo\"},\"payload_hash\":\"demo-hash\"}" 2>/dev/null)

    if echo "$ANCHOR" | grep -q '"success"\s*:\s*true'; then
        if echo "$ANCHOR" | grep -q '"anchor_status"\s*:\s*"ANCHORED"'; then
            TXHASH=$(echo "$ANCHOR" | grep -o '"tx_hash"\s*:\s*"[^"]*"' | cut -d'"' -f4)
            BLOCK=$(echo "$ANCHOR" | grep -o '"block_number"\s*:\s*[0-9]*' | grep -o '[0-9]*')
            echo "  [PASS] Real anchor: tx_hash=$TXHASH block=$BLOCK"
        elif echo "$ANCHOR" | grep -q '"anchor_status"\s*:\s*"PENDING"'; then
            echo "  [PARTIAL] Anchor returned PENDING"
            PARTIAL_COUNT=$((PARTIAL_COUNT + 1))
        else
            echo "  [WARN] Anchor returned unexpected status"
        fi
    else
        echo "  [FAIL] Evidence anchor failed"
        ALL_PASS=false
    fi
else
    echo "  [PARTIAL] Signer NOT configured - evidence anchor will be PARTIAL"
    echo "  [INFO] Edit configs/env/cloud-chain.local.env to configure signer"
    PARTIAL_COUNT=$((PARTIAL_COUNT + 1))
fi
echo ""

# Summary
echo "========================================"
if $ALL_PASS; then
    echo " CloudChain Status: HEALTHY"
else
    echo " CloudChain Status: ISSUES DETECTED"
fi
if [ "$PARTIAL_COUNT" -gt 0 ]; then
    echo " PARTIAL items: $PARTIAL_COUNT (signer/contract not configured)"
fi
echo "========================================"
