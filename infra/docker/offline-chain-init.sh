#!/bin/sh
set -eu

cd /workspace/contracts

mkdir -p /workspace/configs/chain /workspace/runtime/chain

# NOTE: contracts are pre-compiled at image build time (see Dockerfile.chain-init).
# Do NOT run `npx hardhat compile` here — it would require downloading the
# Solidity compiler at runtime, which breaks the offline requirement.

echo "[chain-init] deploying contracts to ${CHAIN_RPC_URL:-http://besu:8545}"
FORCE_REDEPLOY=true npx hardhat run scripts/deploy_besu.js --network besu

# Demo data initialization is best-effort. Contract deployment above MUST
# succeed (it is the critical step). If any demo data init fails, the system
# still starts — Cloud API reads the deployed contract addresses and verifies
# them on-chain. Demo entities/OTA/authorizations are convenience data.
echo "[chain-init] initializing demo entities"
npx hardhat run scripts/init_entities.js --network besu || echo "[chain-init] WARN: demo entities init failed (non-fatal)"

echo "[chain-init] initializing demo OTA releases"
npx hardhat run scripts/init_ota_releases.js --network besu || echo "[chain-init] WARN: demo OTA init failed (non-fatal)"

echo "[chain-init] initializing demo authorizations"
npx hardhat run scripts/init_authorizations.js --network besu || echo "[chain-init] WARN: demo authorizations init failed (non-fatal)"

echo "[chain-init] complete"
