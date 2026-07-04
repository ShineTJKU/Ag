#!/usr/bin/env bash
# AegisDrive Besu compatibility clean script
# Use: ./scripts/aegis-docker-clean-cloudchain.sh [--with-volumes]

WITH_VOLUMES=false
if [ "$1" = "--with-volumes" ] || [ "$1" = "-WithVolumes" ]; then
    WITH_VOLUMES=true
fi

echo "========================================"
echo " AegisDrive Besu Compatibility - Docker Clean"
echo "========================================"

CONTAINERS=(
    "aegisdrive-cloudchain-besu"
    "aegisdrive-cloudchain-besu-rpc-check"
    "aegisdrive-cloudchain-api"
    "aegisdrive-cloudchain-init"
    "aegisdrive-besu"
    "aegisdrive-cloud-api"
    "aegisdrive-besu-rpc"
    "aegisdrive-besu-rpc-check"
    "aegisdrive-besu-init"
    "aegisdrive-console-web"
    "aegisdrive-mysql"
    "aegisdrive-minio"
)

IMAGES=(
    "docker-cloud-api:latest"
    "docker-cloud-chain-init:latest"
    "aegisdrive-console-web:latest"
    "aegisdrive-cloud-api-go:latest"
    "aegisdrive/cloud-api:12.10-cloudchain-final"
    "aegisdrive/cloud-chain-init:12.10-cloudchain-final"
    "aegisdrive/besu:24.5.2-cloudchain-final"
)

NETWORKS=(
    "docker_cloud-chain-net"
    "aegisdrive-cloud-chain-net"
    "docker_aegisdrive-net"
    "aegisdrive-net"
)

VOLUMES=(
    "docker_cloudchain-besu-data"
    "docker_cloudchain-api-runtime"
    "docker_cloudchain-api-reports"
    "docker_cloud-runtime"
    "docker_cloud-reports"
    "docker_cloud-besu-data"
    "docker_aegisdrive_besu_rpc_data"
    "docker_aegisdrive_cloud_api_runtime"
    "docker_aegisdrive_cloud_api_reports"
    "docker_aegisdrive_mysql_data"
    "docker_aegisdrive_minio_data"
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
echo "[DONE] AegisDrive Besu cleanup complete."
