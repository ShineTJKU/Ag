#!/usr/bin/env bash
# AegisDrive QBFT Final - Logs Script (Bash)

COMPOSE_CMD="docker compose"
if ! docker compose version &>/dev/null; then
    COMPOSE_CMD="docker-compose"
fi

ENV_FILE="configs/env/qbft-final.local.env"
if [ ! -f "$ENV_FILE" ]; then
    ENV_FILE="configs/env/qbft-final.local.example.env"
fi

echo ""
echo "=== Validator-1 Logs (last 20 lines) ==="
$COMPOSE_CMD -f "infra/docker/docker-compose.qbft-final.yml" --env-file "$ENV_FILE" logs --tail=20 qbft-validator-1

echo ""
echo "=== Validator-2 Logs (last 20 lines) ==="
$COMPOSE_CMD -f "infra/docker/docker-compose.qbft-final.yml" --env-file "$ENV_FILE" logs --tail=20 qbft-validator-2

echo ""
echo "=== RPC Node Logs (last 30 lines) ==="
$COMPOSE_CMD -f "infra/docker/docker-compose.qbft-final.yml" --env-file "$ENV_FILE" logs --tail=30 qbft-rpc

echo ""
echo "=== Cloud API Logs (last 30 lines) ==="
$COMPOSE_CMD -f "infra/docker/docker-compose.qbft-final.yml" --env-file "$ENV_FILE" logs --tail=30 qbft-cloud-api

echo ""
echo "[INFO] Use 'docker compose -f infra/docker/docker-compose.qbft-final.yml logs -f' for live logs"
