#!/usr/bin/env bash
# AegisDrive CloudChain - Stop Script (Bash)

set -e

echo "========================================"
echo " AegisDrive CloudChain - Stop"
echo "========================================"

ENV_FILE="configs/env/cloud-chain.local.env"
if [ ! -f "$ENV_FILE" ]; then
    echo "[WARN] cloud-chain.local.env not found, using defaults"
    ENV_FILE="configs/env/cloud-chain.local.example.env"
fi

if docker compose version &>/dev/null; then
    COMPOSE_CMD="docker compose"
else
    COMPOSE_CMD="docker-compose"
fi

echo "[INFO] Stopping CloudChain..."
$COMPOSE_CMD -f "infra/docker/docker-compose.cloud-chain.yml" --env-file "$ENV_FILE" down

echo "[OK] CloudChain stopped."
