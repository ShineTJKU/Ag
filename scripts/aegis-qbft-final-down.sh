#!/usr/bin/env bash
# AegisDrive QBFT Final - Stop Script (Bash)

echo "========================================"
echo " AegisDrive QBFT Final - Stop"
echo "========================================"

ENV_FILE="configs/env/qbft-final.local.env"

if [ ! -f "$ENV_FILE" ]; then
    echo "[WARN] qbft-final.local.env not found, using defaults"
    ENV_FILE="configs/env/qbft-final.local.example.env"
fi

if docker compose version &>/dev/null; then
    COMPOSE_CMD="docker compose"
elif docker-compose --version &>/dev/null; then
    COMPOSE_CMD="docker-compose"
else
    echo "[FAIL] docker compose not found."
    exit 1
fi

echo "[INFO] Stopping QBFT Final..."
$COMPOSE_CMD -f "infra/docker/docker-compose.qbft-final.yml" --env-file "$ENV_FILE" down

echo "[OK] QBFT Final stopped."
