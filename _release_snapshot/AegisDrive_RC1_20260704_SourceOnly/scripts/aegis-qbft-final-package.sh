#!/usr/bin/env bash
# AegisDrive QBFT Final - Package Script (Bash)
# Creates dist/docker/consortium-qbft-final/ with all necessary files and images

set -e

echo "========================================"
echo " AegisDrive QBFT Final - Package"
echo "========================================"

PACKAGE_DIR="dist/docker/consortium-qbft-final"
IMAGES_DIR="$PACKAGE_DIR/images"

# Create directory structure
echo "[INFO] Creating package directory structure..."
mkdir -p "$PACKAGE_DIR" "$IMAGES_DIR" \
    "$PACKAGE_DIR/infra/besu/qbft-final/validator-1" \
    "$PACKAGE_DIR/infra/besu/qbft-final/validator-2" \
    "$PACKAGE_DIR/infra/besu/qbft-final/validator-3" \
    "$PACKAGE_DIR/infra/besu/qbft-final/validator-4" \
    "$PACKAGE_DIR/infra/besu/qbft-final/rpc-node" \
    "$PACKAGE_DIR/configs/env" "$PACKAGE_DIR/configs/deployment" \
    "$PACKAGE_DIR/scripts" "$PACKAGE_DIR/docs/deployment" "$PACKAGE_DIR/docs/security"
echo "[OK] Directory structure created"

# Copy compose file
echo "[INFO] Copying docker-compose..."
cp "infra/docker/docker-compose.qbft-final.yml" "$PACKAGE_DIR/"
echo "  [OK] docker-compose.qbft-final.yml"

# Copy QBFT configs
echo "[INFO] Copying QBFT configs..."
cp "infra/besu/qbft-final/genesis.json" "$PACKAGE_DIR/infra/besu/qbft-final/"
cp "infra/besu/qbft-final/static-nodes.json" "$PACKAGE_DIR/infra/besu/qbft-final/"
[ -f "infra/besu/qbft-final/README.md" ] && cp "infra/besu/qbft-final/README.md" "$PACKAGE_DIR/infra/besu/qbft-final/"
echo "  [OK] genesis.json + static-nodes.json"

# Copy nodekeys
for nd in validator-1 validator-2 validator-3 validator-4 rpc-node; do
    if [ -f "infra/besu/qbft-final/$nd/nodekey" ]; then
        cp "infra/besu/qbft-final/$nd/nodekey" "$PACKAGE_DIR/infra/besu/qbft-final/$nd/"
        echo "  [OK] $nd/nodekey"
    else
        echo "  [WARN] $nd/nodekey not found - run aegis-qbft-generate.sh first"
    fi
done

# Copy env files
echo "[INFO] Copying env templates..."
cp "configs/env/qbft-final.local.example.env" "$PACKAGE_DIR/configs/env/"
cp "configs/env/qbft-final.server.example.env" "$PACKAGE_DIR/configs/env/"
echo "  [OK] env templates"

# Copy deployment config
cp "configs/deployment/qbft-final.json" "$PACKAGE_DIR/configs/deployment/"
echo "  [OK] deployment config"

# Copy scripts
echo "[INFO] Copying scripts..."
for s in \
    "scripts/aegis-qbft-final-up.ps1" \
    "scripts/aegis-qbft-final-down.ps1" \
    "scripts/aegis-qbft-final-check.ps1" \
    "scripts/aegis-qbft-final-logs.ps1" \
    "scripts/aegis-docker-clean-qbft.ps1" \
    "scripts/aegis-qbft-final-up.sh" \
    "scripts/aegis-qbft-final-down.sh" \
    "scripts/aegis-qbft-final-check.sh" \
    "scripts/aegis-qbft-final-logs.sh" \
    "scripts/aegis-docker-clean-qbft.sh"; do
    if [ -f "$s" ]; then
        cp "$s" "$PACKAGE_DIR/scripts/"
        echo "  [OK] $(basename "$s")"
    fi
done

# Copy docs
echo "[INFO] Copying docs..."
[ -f "docs/deployment/besu_qbft_final_release.md" ] && cp "docs/deployment/besu_qbft_final_release.md" "$PACKAGE_DIR/docs/deployment/"
[ -f "docs/security/cloud_api_chain_write_boundary.md" ] && cp "docs/security/cloud_api_chain_write_boundary.md" "$PACKAGE_DIR/docs/security/"
[ -f "docs/security/contract_access_control_audit.md" ] && cp "docs/security/contract_access_control_audit.md" "$PACKAGE_DIR/docs/security/"
echo "  [OK] docs"

# Tag and export Docker images
echo "[INFO] Tagging Docker images..."

# Besu image
if ! docker images -q hyperledger/besu:24.5.2 &>/dev/null; then
    echo "[INFO] Pulling hyperledger/besu:24.5.2..."
    docker pull hyperledger/besu:24.5.2
fi
docker tag hyperledger/besu:24.5.2 aegisdrive/besu:24.5.2-qbft-final 2>/dev/null || true
echo "  [OK] aegisdrive/besu:24.5.2-qbft-final"

# Cloud API image
if ! docker images -q aegisdrive/cloud-api:12.10-qbft-final &>/dev/null; then
    echo "[INFO] Building aegisdrive/cloud-api:12.10-qbft-final..."
    docker build -t aegisdrive/cloud-api:12.10-qbft-final -f apps/cloud-api/Dockerfile .
fi
echo "  [OK] aegisdrive/cloud-api:12.10-qbft-final"

# Pull python:3.12-slim
docker pull python:3.12-slim 2>/dev/null || true

# Export images
echo "[INFO] Exporting Docker images..."
docker save -o "$IMAGES_DIR/aegisdrive-besu-24.5.2-qbft-final.tar" aegisdrive/besu:24.5.2-qbft-final
echo "  [OK] aegisdrive-besu-24.5.2-qbft-final.tar"

docker save -o "$IMAGES_DIR/aegisdrive-cloud-api-12.10-qbft-final.tar" aegisdrive/cloud-api:12.10-qbft-final
echo "  [OK] aegisdrive-cloud-api-12.10-qbft-final.tar"

docker save -o "$IMAGES_DIR/python-3.12-slim.tar" python:3.12-slim
echo "  [OK] python-3.12-slim.tar"

# Generate package manifest
CREATED_AT=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
cat > "$PACKAGE_DIR/package_manifest.json" << MANIFESTEOF
{
    "package": "consortium-qbft-final",
    "version": "12.10",
    "created_at": "$CREATED_AT",
    "images": [
        "aegisdrive/besu:24.5.2-qbft-final",
        "aegisdrive/cloud-api:12.10-qbft-final",
        "python:3.12-slim"
    ],
    "components": [
        "4 QBFT validators + 1 RPC node + 1 Cloud API",
        "Local single-machine multi-container consortium preview"
    ],
    "scripts": [
        "aegis-qbft-final-up.ps1/.sh",
        "aegis-qbft-final-down.ps1/.sh",
        "aegis-qbft-final-check.ps1/.sh",
        "aegis-qbft-final-logs.ps1/.sh",
        "aegis-docker-clean-qbft.ps1/.sh"
    ]
}
MANIFESTEOF
echo "  [OK] package_manifest.json"

# Generate SHA256SUMS
echo "[INFO] Generating SHA256SUMS..."
if command -v sha256sum &>/dev/null; then
    (cd "$IMAGES_DIR" && sha256sum *.tar) > "$PACKAGE_DIR/SHA256SUMS.txt"
elif command -v shasum &>/dev/null; then
    (cd "$IMAGES_DIR" && shasum -a 256 *.tar) > "$PACKAGE_DIR/SHA256SUMS.txt"
else
    echo "[INFO] sha256sum not found, skipping SHA256SUMS"
fi
echo "  [OK] SHA256SUMS.txt"

# Generate README
cat > "$PACKAGE_DIR/README_QBFT_FINAL.md" << 'READMEEOF'
# AegisDrive QBFT Final - Consortium Preview

## Overview
Local single-machine multi-container QBFT consortium preview.
- 4 validator nodes (QBFT consensus)
- 1 dedicated RPC node (exposes :8545)
- 1 Cloud API (FastAPI on :8001)

## Quick Start
1. Import images:
   docker load -i images/*.tar

2. Generate config:
   ./scripts/aegis-qbft-generate.sh -Force   (Linux/Mac)
   ./scripts/aegis-qbft-generate.ps1 -Force  (Windows)

3. Start:
   ./scripts/aegis-qbft-final-up.sh          (Linux/Mac)
   ./scripts/aegis-qbft-final-up.ps1          (Windows)

4. Check:
   ./scripts/aegis-qbft-final-check.sh
   ./scripts/aegis-qbft-final-check.ps1

5. Stop:
   ./scripts/aegis-qbft-final-down.sh
   ./scripts/aegis-qbft-final-down.ps1

## Cleanup:
   ./scripts/aegis-docker-clean-qbft.sh
   ./scripts/aegis-docker-clean-qbft.ps1

## Security
- Validators do NOT expose HTTP RPC to host
- Only RPC node exposes :8545
- Cloud API is the chain write proxy
- All nodekeys are LOCAL_DEMO_ONLY - DO NOT use in production
- Contract access control requires further enhancement for production

## IMPORTANT
This is a local preview only. For production multi-server deployment,
refer to docs/deployment/besu_qbft_final_release.md
READMEEOF
echo "  [OK] README_QBFT_FINAL.md"

echo ""
echo "========================================"
echo " QBFT Final package created!"
echo " Output: $PACKAGE_DIR/"
echo "========================================"
