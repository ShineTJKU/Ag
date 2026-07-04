#!/usr/bin/env bash
# AegisDrive CloudChain - Start Script (Bash)
# Starts Besu + Cloud API via docker-compose.cloud-chain.yml

set -e

echo "========================================"
echo " AegisDrive CloudChain - Start"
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

# Check env file
ENV_FILE="configs/env/cloud-chain.local.env"
ENV_EXAMPLE="configs/env/cloud-chain.local.example.env"

if [ ! -f "$ENV_FILE" ]; then
    echo "[INFO] cloud-chain.local.env not found. Creating from example..."
    cp "$ENV_EXAMPLE" "$ENV_FILE"
    echo "[INFO] Created: $ENV_FILE"
    echo ""
    echo "========================================"
    echo " IMPORTANT: Edit configs/env/cloud-chain.local.env"
    echo " to configure your signer (optional):"
    echo "   EVIDENCE_ANCHOR_CONTRACT=<contract address>"
    echo "   ANCHOR_SIGNER_ADDRESS=<signer address>"
    echo "   ANCHOR_SIGNER_PRIVATE_KEY=<private key>"
    echo "========================================"
    echo ""
    echo "[WARNING] Signer not configured - evidence anchor will be PARTIAL"
fi

# Start services
echo ""
echo "[INFO] Starting CloudChain (Besu + Cloud API)..."
$COMPOSE_CMD -f "infra/docker/docker-compose.cloud-chain.yml" --env-file "$ENV_FILE" up --build -d

echo ""
echo "========================================"
echo " CloudChain started!"
echo ""
echo " Services: Besu (:8545) + Cloud API (:8000)"
echo " Check status: ./scripts/aegis-cloud-chain-check.sh"
echo " View logs:   ./scripts/aegis-cloud-chain-logs.sh"
echo " Stop:        ./scripts/aegis-cloud-chain-down.sh"
echo "========================================"
