#!/usr/bin/env bash
# AegisDrive CloudChain - Logs Script (Bash)

if docker compose version &>/dev/null; then
    COMPOSE_CMD="docker compose"
else
    COMPOSE_CMD="docker-compose"
fi

ENV_FILE="configs/env/cloud-chain.local.env"
if [ ! -f "$ENV_FILE" ]; then ENV_FILE="configs/env/cloud-chain.local.example.env"; fi

echo ""
echo "=== Besu Logs (last 30 lines) ==="
$COMPOSE_CMD -f "infra/docker/docker-compose.cloud-chain.yml" --env-file "$ENV_FILE" logs --tail=30 besu

echo ""
echo "=== Cloud API Logs (last 30 lines) ==="
$COMPOSE_CMD -f "infra/docker/docker-compose.cloud-chain.yml" --env-file "$ENV_FILE" logs --tail=30 cloud-api

echo ""
echo "[INFO] Use 'docker compose logs -f' for live logs"
