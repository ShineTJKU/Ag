#!/usr/bin/env bash
# AegisDrive CloudChain - Package Script (Bash)
# Creates dist/docker/cloud-chain-final/ with all necessary files and images

set -e

echo "========================================"
echo " AegisDrive CloudChain - Package"
echo "========================================"

PACKAGE_DIR="dist/docker/cloud-chain-final"
IMAGES_DIR="$PACKAGE_DIR/images"

# Create directory structure
echo "[INFO] Creating package directory structure..."
mkdir -p "$PACKAGE_DIR" "$IMAGES_DIR" "$PACKAGE_DIR/configs/env" "$PACKAGE_DIR/configs/deployment" "$PACKAGE_DIR/scripts" "$PACKAGE_DIR/docs/deployment" "$PACKAGE_DIR/docs/security"
echo "[OK] Directory structure created"

# Copy compose file
echo "[INFO] Copying docker-compose..."
cp "infra/docker/docker-compose.cloud-chain.yml" "$PACKAGE_DIR/"
echo "  [OK] docker-compose.cloud-chain.yml"

# Copy env templates
echo "[INFO] Copying env templates..."
cp "configs/env/cloud-chain.local.example.env" "$PACKAGE_DIR/configs/env/"
cp "configs/env/cloud-chain.server.example.env" "$PACKAGE_DIR/configs/env/"
echo "  [OK] env templates"

# Copy deployment configs
echo "[INFO] Copying deployment configs..."
cp "configs/deployment/cloud-chain.local.json" "$PACKAGE_DIR/configs/deployment/"
cp "configs/deployment/cloud-chain.server.json" "$PACKAGE_DIR/configs/deployment/"
echo "  [OK] deployment configs"

# Copy scripts
echo "[INFO] Copying scripts..."
for s in \
    "scripts/aegis-cloud-chain-up.ps1" \
    "scripts/aegis-cloud-chain-down.ps1" \
    "scripts/aegis-cloud-chain-check.ps1" \
    "scripts/aegis-cloud-chain-logs.ps1" \
    "scripts/aegis-docker-clean-cloudchain.ps1" \
    "scripts/aegis-cloud-chain-up.sh" \
    "scripts/aegis-cloud-chain-down.sh" \
    "scripts/aegis-cloud-chain-check.sh" \
    "scripts/aegis-cloud-chain-logs.sh" \
    "scripts/aegis-docker-clean-cloudchain.sh"; do
    if [ -f "$s" ]; then
        cp "$s" "$PACKAGE_DIR/scripts/"
        echo "  [OK] $(basename "$s")"
    fi
done

# Copy docs
echo "[INFO] Copying docs..."
[ -f "docs/deployment/cloud_chain_docker_product.md" ] && cp "docs/deployment/cloud_chain_docker_product.md" "$PACKAGE_DIR/docs/deployment/"
[ -f "docs/deployment/cloud_chain_final_release.md" ] && cp "docs/deployment/cloud_chain_final_release.md" "$PACKAGE_DIR/docs/deployment/"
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
docker tag hyperledger/besu:24.5.2 aegisdrive/besu:24.5.2-cloudchain-final 2>/dev/null || true
echo "  [OK] aegisdrive/besu:24.5.2-cloudchain-final"

# Cloud API image (build if needed)
if ! docker images -q aegisdrive/cloud-api:12.10-cloudchain-final &>/dev/null; then
    echo "[INFO] Building aegisdrive/cloud-api:12.10-cloudchain-final..."
    docker build -t aegisdrive/cloud-api:12.10-cloudchain-final -f apps/cloud-api/Dockerfile .
fi
echo "  [OK] aegisdrive/cloud-api:12.10-cloudchain-final"

# Pull python:3.12-slim if needed
docker pull python:3.12-slim 2>/dev/null || true

# Export images
echo "[INFO] Exporting Docker images..."
docker save -o "$IMAGES_DIR/aegisdrive-besu-24.5.2-cloudchain-final.tar" aegisdrive/besu:24.5.2-cloudchain-final
echo "  [OK] aegisdrive-besu-24.5.2-cloudchain-final.tar"

docker save -o "$IMAGES_DIR/aegisdrive-cloud-api-12.10-cloudchain-final.tar" aegisdrive/cloud-api:12.10-cloudchain-final
echo "  [OK] aegisdrive-cloud-api-12.10-cloudchain-final.tar"

docker save -o "$IMAGES_DIR/python-3.12-slim.tar" python:3.12-slim
echo "  [OK] python-3.12-slim.tar"

# Generate package manifest
CREATED_AT=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
cat > "$PACKAGE_DIR/package_manifest.json" << MANIFESTEOF
{
    "package": "cloud-chain-final",
    "version": "12.10",
    "created_at": "$CREATED_AT",
    "images": [
        "aegisdrive/besu:24.5.2-cloudchain-final",
        "aegisdrive/cloud-api:12.10-cloudchain-final",
        "python:3.12-slim"
    ],
    "components": [
        "Single-node Besu (Clique consensus)",
        "Cloud API (FastAPI)"
    ],
    "scripts": [
        "aegis-cloud-chain-up.ps1/.sh",
        "aegis-cloud-chain-down.ps1/.sh",
        "aegis-cloud-chain-check.ps1/.sh",
        "aegis-cloud-chain-logs.ps1/.sh",
        "aegis-docker-clean-cloudchain.ps1/.sh"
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
cat > "$PACKAGE_DIR/README_CLOUDCHAIN_FINAL.md" << 'READMEEOF'
# AegisDrive CloudChain Final

## Overview
Single-node Besu (Clique consensus) + Cloud API (FastAPI).
Simple and lightweight chain backend for AegisDrive.

## Quick Start
1. Import images:
   docker load -i images/*.tar

2. Start:
   ./scripts/aegis-cloud-chain-up.sh          (Linux/Mac)
   ./scripts/aegis-cloud-chain-up.ps1          (Windows)

3. Check:
   ./scripts/aegis-cloud-chain-check.sh
   ./scripts/aegis-cloud-chain-check.ps1

4. Stop:
   ./scripts/aegis-cloud-chain-down.sh
   ./scripts/aegis-cloud-chain-down.ps1

## Cleanup:
   ./scripts/aegis-docker-clean-cloudchain.sh
   ./scripts/aegis-docker-clean-cloudchain.ps1

## Services
- Besu RPC: http://localhost:8545
- Cloud API: http://localhost:8000

## Security
- Cloud API is the ONLY chain write interface
- Frontend must NOT connect to Besu directly
- Signer/contract configuration is required for evidence anchoring
READMEEOF
echo "  [OK] README_CLOUDCHAIN_FINAL.md"

echo ""
echo "========================================"
echo " CloudChain Final package created!"
echo " Output: $PACKAGE_DIR/"
echo "========================================"
