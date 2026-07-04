#!/usr/bin/env bash
# AegisDrive QBFT Final - Start Script (Bash)
# Starts 4 validators + 1 rpc node + Cloud API via docker-compose.qbft-final.yml

set -e

echo "========================================"
echo " AegisDrive QBFT Final - Start"
echo "========================================"

# Check Docker
if ! docker --version &>/dev/null; then
    echo "[FAIL] Docker not found. Please install Docker."
    exit 1
fi
echo "[OK] Docker available"

# Check docker compose
if docker compose version &>/dev/null; then
    COMPOSE_CMD="docker compose"
    echo "[OK] docker compose available"
elif docker-compose --version &>/dev/null; then
    COMPOSE_CMD="docker-compose"
    echo "[OK] docker-compose available"
else
    echo "[FAIL] docker compose not found."
    exit 1
fi

# Check QBFT config
GENESIS_FILE="infra/besu/qbft-final/genesis.json"
STATIC_NODES="infra/besu/qbft-final/static-nodes.json"

if [ ! -f "$GENESIS_FILE" ] || [ ! -f "$STATIC_NODES" ]; then
    echo "[WARN] QBFT config not found. Run generate script first:"
    echo "  ./scripts/aegis-qbft-generate.sh -Force"
    exit 1
fi

# Check that nodekeys are not placeholders
NODEKEY1=$(head -1 "infra/besu/qbft-final/validator-1/nodekey" 2>/dev/null || true)
if echo "$NODEKEY1" | grep -qE "LOCAL_DEMO_ONLY_PLACEHOLDER|# LOCAL_DEMO"; then
    echo "[WARN] QBFT nodekeys are placeholders. Run generate script:"
    echo "  ./scripts/aegis-qbft-generate.sh -Force"
    exit 1
fi

# Check env file
ENV_FILE="configs/env/qbft-final.local.env"
ENV_EXAMPLE="configs/env/qbft-final.local.example.env"

if [ ! -f "$ENV_FILE" ]; then
    echo "[INFO] qbft-final.local.env not found. Creating from example..."
    cp "$ENV_EXAMPLE" "$ENV_FILE"
    echo "[INFO] Created: $ENV_FILE"
    echo ""
    echo "========================================"
    echo " IMPORTANT: Edit configs/env/qbft-final.local.env"
    echo " to configure your signer (optional):"
    echo "   EVIDENCE_ANCHOR_CONTRACT=<contract address>"
    echo "   ANCHOR_SIGNER_ADDRESS=<signer address>"
    echo "   ANCHOR_SIGNER_PRIVATE_KEY=<private key>"
    echo "========================================"
    echo ""
    echo "[WARNING] Signer not configured - evidence anchor will be PARTIAL"
fi

# Tag Besu image
if docker images -q hyperledger/besu:24.5.2 &>/dev/null; then
    docker tag hyperledger/besu:24.5.2 aegisdrive/besu:24.5.2-qbft-final 2>/dev/null || true
    echo "[OK] Besu image tagged"
fi

# Start services
echo ""
echo "[INFO] Starting QBFT Final (4 validators + 1 rpc + Cloud API)..."
echo "[INFO] This may take 2-3 minutes for all validators to sync..."
$COMPOSE_CMD -f "infra/docker/docker-compose.qbft-final.yml" --env-file "$ENV_FILE" up --build -d

echo ""
echo "========================================"
echo " QBFT Final started!"
echo ""
echo " Services: 4 Validators + RPC (:8545) + Cloud API (:8001)"
echo " Check status: ./scripts/aegis-qbft-final-check.sh"
echo " View logs:   ./scripts/aegis-qbft-final-logs.sh"
echo " Stop:        ./scripts/aegis-qbft-final-down.sh"
echo "========================================"
