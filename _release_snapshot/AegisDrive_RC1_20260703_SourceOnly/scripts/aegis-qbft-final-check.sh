#!/usr/bin/env bash
# AegisDrive QBFT Final - Check Script (Bash)
# Verifies 4 validators + 1 rpc node + Cloud API are healthy and functional

ALL_PASS=true
PARTIAL_COUNT=0

echo "========================================"
echo " AegisDrive QBFT Final - Health Check"
echo "========================================"
echo ""

# 1. Validator Containers Running
echo "--- 1. Validator Container Status ---"
for i in 1 2 3 4; do
    RUNNING=$(docker ps --filter "name=aegisdrive-qbft-validator-$i" --format "{{.Status}}" 2>/dev/null)
    if [ -n "$RUNNING" ]; then
        echo "  [PASS] qbft-validator-$i Running: $RUNNING"
    else
        echo "  [FAIL] qbft-validator-$i NOT running"
        ALL_PASS=false
    fi
done
echo ""

# 2. RPC Node Container Running
echo "--- 2. RPC Node Container Status ---"
RPC_RUNNING=$(docker ps --filter "name=aegisdrive-qbft-rpc" --format "{{.Status}}" 2>/dev/null)
if [ -n "$RPC_RUNNING" ]; then
    echo "  [PASS] qbft-rpc Running: $RPC_RUNNING"
else
    echo "  [FAIL] qbft-rpc NOT running"
    ALL_PASS=false
fi
echo ""

# 3. Cloud API Container Running
echo "--- 3. Cloud API Container Status ---"
API_RUNNING=$(docker ps --filter "name=aegisdrive-qbft-cloud-api" --format "{{.Status}}" 2>/dev/null)
if [ -n "$API_RUNNING" ]; then
    echo "  [PASS] qbft-cloud-api Running: $API_RUNNING"
else
    echo "  [FAIL] qbft-cloud-api NOT running"
    ALL_PASS=false
fi
echo ""

# 4. RPC eth_blockNumber
echo "--- 4. RPC eth_blockNumber ---"
BLOCK=$(curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}' \
    http://127.0.0.1:8545 2>/dev/null | grep -o '"result":"[^"]*"' | cut -d'"' -f4)

if [ -n "$BLOCK" ]; then
    BLOCK_DEC=$(printf "%d" "$BLOCK" 2>/dev/null || echo "$BLOCK")
    echo "  [PASS] RPC eth_blockNumber: block=$BLOCK_DEC"
else
    echo "  [FAIL] RPC eth_blockNumber unreachable"
    ALL_PASS=false
fi
echo ""

# 5. chainId
echo "--- 5. RPC chainId ---"
CHAIN_ID=$(curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"jsonrpc":"2.0","method":"eth_chainId","params":[],"id":1}' \
    http://127.0.0.1:8545 2>/dev/null | grep -o '"result":"[^"]*"' | cut -d'"' -f4)

if [ -n "$CHAIN_ID" ]; then
    CHAIN_ID_DEC=$(printf "%d" "$CHAIN_ID" 2>/dev/null || echo "$CHAIN_ID")
    if [ "$CHAIN_ID_DEC" = "20261209" ]; then
        echo "  [PASS] chainId is 20261209"
    else
        echo "  [FAIL] chainId is $CHAIN_ID_DEC, expected 20261209"
        ALL_PASS=false
    fi
else
    echo "  [FAIL] chainId query failed"
    ALL_PASS=false
fi
echo ""

# 6. Peer Count
echo "--- 6. Peer Count ---"
PEERS=$(curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"jsonrpc":"2.0","method":"net_peerCount","params":[],"id":1}' \
    http://127.0.0.1:8545 2>/dev/null | grep -o '"result":"[^"]*"' | cut -d'"' -f4)

if [ -n "$PEERS" ]; then
    PEER_DEC=$(printf "%d" "$PEERS" 2>/dev/null || echo "$PEERS")
    echo "  [PASS] peerCount: $PEER_DEC"
else
    echo "  [FAIL] peerCount query failed"
    ALL_PASS=false
fi
echo ""

# 7. QBFT validators
echo "--- 7. QBFT Validators ---"
VALIDATORS=$(curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"jsonrpc":"2.0","method":"qbft_getValidatorsByBlockNumber","params":["latest"],"id":1}' \
    http://127.0.0.1:8545 2>/dev/null)

if echo "$VALIDATORS" | grep -q '"error"'; then
    echo "  [PARTIAL] qbft_getValidatorsByBlockNumber not available"
    PARTIAL_COUNT=$((PARTIAL_COUNT + 1))
elif echo "$VALIDATORS" | grep -q '"result"'; then
    VAL_COUNT=$(echo "$VALIDATORS" | grep -o '"result"' -A 1 | wc -l 2>/dev/null || echo "0")
    echo "  [PASS] QBFT validators query successful"
else
    echo "  [PARTIAL] qbft_getValidatorsByBlockNumber query failed"
    PARTIAL_COUNT=$((PARTIAL_COUNT + 1))
fi
echo ""

# 8. Cloud API /health
echo "--- 8. Cloud API /health ---"
HEALTH=$(curl -s http://127.0.0.1:8001/health 2>/dev/null)
if echo "$HEALTH" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Cloud API /health: OK"
else
    echo "  [FAIL] Cloud API /health unreachable"
    ALL_PASS=false
fi
echo ""

# 9. Cloud API /api/v1/chain/status
echo "--- 9. Cloud API /api/v1/chain/status ---"
CHAIN=$(curl -s http://127.0.0.1:8001/api/v1/chain/status 2>/dev/null)
if echo "$CHAIN" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Chain status connected"
else
    echo "  [FAIL] Chain status returned error"
    ALL_PASS=false
fi
echo ""

# 10. Cloud API /api/v1/evidence/status
echo "--- 10. Cloud API /api/v1/evidence/status ---"
EVD=$(curl -s http://127.0.0.1:8001/api/v1/evidence/status 2>/dev/null)
if echo "$EVD" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Evidence status available"
else
    echo "  [FAIL] Evidence status returned error"
    ALL_PASS=false
fi
echo ""

# 11. Cloud API /api/v1/governance/identities
echo "--- 11. Cloud API /api/v1/governance/identities ---"
GOV=$(curl -s http://127.0.0.1:8001/api/v1/governance/identities 2>/dev/null)
if echo "$GOV" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Governance identities available"
else
    echo "  [FAIL] Governance identities returned error"
    ALL_PASS=false
fi
echo ""

# 12. Cloud API /api/v1/governance/trust-view
echo "--- 12. Cloud API /api/v1/governance/trust-view ---"
TRUST=$(curl -s http://127.0.0.1:8001/api/v1/governance/trust-view 2>/dev/null)
if echo "$TRUST" | grep -q '"success"\s*:\s*true'; then
    echo "  [PASS] Trust-view available"
else
    echo "  [FAIL] Trust-view returned error"
    ALL_PASS=false
fi
echo ""

# 13. Evidence Contract Target
echo "--- 13. Evidence Contract Target ---"
ENV_FILE="configs/env/qbft-final.local.env"
CONTRACT=""
if [ -f "$ENV_FILE" ]; then
    CONTRACT=$(grep -E '^EVIDENCE_ANCHOR_CONTRACT=' "$ENV_FILE" | head -1 | cut -d'=' -f2- | tr -d '\r')
fi
if [ -n "$CONTRACT" ] && ! echo "$CONTRACT" | grep -q "YOUR_"; then
    echo "  [PASS] Evidence contract target configured: $CONTRACT"
else
    echo "  [PARTIAL] Evidence contract target NOT configured"
    PARTIAL_COUNT=$((PARTIAL_COUNT + 1))
fi
echo ""

# 14. Signer Configuration
echo "--- 14. Signer Configuration ---"
SIGNER=""
PK=""
if [ -f "$ENV_FILE" ]; then
    SIGNER=$(grep -E '^ANCHOR_SIGNER_ADDRESS=' "$ENV_FILE" | head -1 | cut -d'=' -f2- | tr -d '\r')
    PK=$(grep -E '^ANCHOR_SIGNER_PRIVATE_KEY=' "$ENV_FILE" | head -1 | cut -d'=' -f2- | tr -d '\r')
fi
if [ -n "$SIGNER" ] && ! echo "$SIGNER" | grep -q "YOUR_" && [ -n "$PK" ]; then
    echo "  [PASS] Signer configured: $SIGNER"
else
    echo "  [PARTIAL] Signer NOT configured - evidence anchor will be PARTIAL"
    PARTIAL_COUNT=$((PARTIAL_COUNT + 1))
fi
echo ""

# Summary
echo "========================================"
if $ALL_PASS; then
    echo " QBFT Final Status: HEALTHY"
else
    echo " QBFT Final Status: ISSUES DETECTED"
fi
if [ "$PARTIAL_COUNT" -gt 0 ]; then
    echo " PARTIAL items: $PARTIAL_COUNT (signer/contract not configured or QBFT API limited)"
fi
echo "========================================"
