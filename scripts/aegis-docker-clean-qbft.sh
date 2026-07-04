#!/usr/bin/env bash
# AegisDrive QBFT Clean Script
# Use: ./scripts/aegis-docker-clean-qbft.sh [--with-volumes]

WITH_VOLUMES=false
if [ "$1" = "--with-volumes" ] || [ "$1" = "-WithVolumes" ]; then
    WITH_VOLUMES=true
fi

echo "========================================"
echo " AegisDrive QBFT Final - Docker Clean"
echo "========================================"

CONTAINERS=(
    "aegisdrive-qbft-validator-1"
    "aegisdrive-qbft-validator-2"
    "aegisdrive-qbft-validator-3"
    "aegisdrive-qbft-validator-4"
    "aegisdrive-qbft-rpc"
    "aegisdrive-qbft-cloud-api"
    "aegisdrive-qbft-rpc-check"
    "aegisdrive-qbft-init"
)

IMAGES=(
    "aegisdrive/cloud-api:12.10-qbft-final"
    "aegisdrive/qbft-init:12.10-qbft-final"
    "aegisdrive/besu:24.5.2-qbft-final"
)

NETWORKS=(
    "docker_qbft-net"
    "aegisdrive-qbft-net"
)

VOLUMES=(
    "docker_qbft-validator-1-data"
    "docker_qbft-validator-2-data"
    "docker_qbft-validator-3-data"
    "docker_qbft-validator-4-data"
    "docker_qbft-rpc-data"
    "docker_qbft-api-runtime"
    "docker_qbft-api-reports"
)

echo ""
echo "--- Removing Containers ---"
for c in "${CONTAINERS[@]}"; do
    if docker ps -a --filter "name=$c" --format "{{.Names}}" | grep -q .; then
        docker stop "$c" 2>/dev/null
        docker rm -f "$c" 2>/dev/null
        echo "  [OK] Removed container: $c"
    else
        echo "  [SKIP] Container not found: $c"
    fi
done

echo ""
echo "--- Removing Images ---"
for img in "${IMAGES[@]}"; do
    if docker images -q "$img" 2>/dev/null | grep -q .; then
        docker rmi -f "$img" 2>/dev/null
        echo "  [OK] Removed image: $img"
    else
        echo "  [SKIP] Image not found: $img"
    fi
done

echo ""
echo "--- Removing Networks ---"
for net in "${NETWORKS[@]}"; do
    if docker network ls --filter "name=$net" --format "{{.Name}}" | grep -q .; then
        docker network rm "$net" 2>/dev/null
        echo "  [OK] Removed network: $net"
    else
        echo "  [SKIP] Network not found: $net"
    fi
done

if $WITH_VOLUMES; then
    echo ""
    echo "--- Removing Volumes (--with-volumes) ---"
    for vol in "${VOLUMES[@]}"; do
        if docker volume ls --filter "name=$vol" --format "{{.Name}}" | grep -q .; then
            docker volume rm "$vol" 2>/dev/null
            echo "  [OK] Removed volume: $vol"
        else
            echo "  [SKIP] Volume not found: $vol"
        fi
    done
else
    echo ""
    echo "[INFO] Volumes preserved. Use --with-volumes to remove volumes."
fi

echo ""
echo "[DONE] QBFT cleanup complete."
