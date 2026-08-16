# AegisDrive Runtime V1 — Deployment Runbook

Task: AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1 · 2026-08-16

This runbook rebuilds the AegisDrive runtime deployment from a clean checkout
using ONLY versioned deployment assets + approved secret injection. No shell
history, no remembered env, no manual DB edits, no copied contract addresses.

## 0. Prerequisites

- Windows host with Docker Desktop (compose v2), Go 1.24, git, node (ethers)
- Clean checkout of the AegisDrive repo at the frozen baseline commit
  (AEGISDRIVE_RUNTIME_DEPLOYMENT_V1 baseline)
- Ports free: 33310 (mysql), 6380 (redis), 9100/9101 (minio), 8601 (keri),
  9555 (besu rpc), 8100 (cloud-api), 8080 (console)
- Base images cached or Docker network working

## 1. Build (immutable image tags)

    $commit = git rev-parse --short HEAD
    $tag = "v1-$commit"
    docker build -f apps/cloud-api-go/Dockerfile --build-context packages=packages --build-arg GIT_COMMIT=$commit --build-arg VERSION=$tag -t aegisdrive-cloud-api-go:$tag apps/cloud-api-go
    docker build -f apps/cloud-workers-go/Dockerfile --build-arg GIT_COMMIT=$commit --build-arg VERSION=$tag -t aegisdrive-cloud-workers:$tag apps/cloud-workers-go
    docker build -f apps/cloud-workers-go/Dockerfile.keri-verifier --build-arg GIT_COMMIT=$commit --build-arg VERSION=$tag -t aegisdrive-keri-verifier-go:$tag apps/cloud-workers-go
    docker build -f apps/console-web/Dockerfile --build-arg GIT_COMMIT=$commit --build-arg VERSION=$tag -t aegisdrive-console-web:$tag apps/console-web

Every image carries OCI labels org.opencontainers.image.revision (git commit)
and .version (immutable tag). Never deploy :latest.

## 2. Secret setup

    powershell -ExecutionPolicy Bypass -File deploy/runtime-v1/scripts/generate-secrets.ps1
    # derive EXPECTED_SIGNER_ADDRESS from deploy/runtime-v1/secrets/anchor_signer_private_key

Secrets live in deploy/runtime-v1/secrets/ (git-ignored). Referenced in compose
via NAME_FILE=/run/secrets/<name>. Required secrets missing/empty/insecure ->
cloud-api startup FAIL (fail-closed).

## 3. Infra + chain start

    $env:AEGIS_IMAGE_TAG = $tag; $env:AEGIS_BUILD_COMMIT = $commit
    $env:EXPECTED_SIGNER_ADDRESS = '<derived>'
    docker compose -f deploy/runtime-v1/compose.yaml --profile besu up -d mysql-v1 redis-v1 minio-v1 keri-verifier-v1 besu-v1-validator-1 besu-v1-validator-2 besu-v1-validator-3 besu-v1-validator-4 besu-v1-rpc

Verify chain identity (must equal frozen values):
- eth_chainId = 0x1352959 (20261209)
- eth_getBlockByNumber(0x0).hash = 0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf
- latest block > 0, net_peerCount = 4

A fresh chain starts from block 0 with the SAME genesis hash. Contracts are
NOT deployed yet — that is the explicit next phase.

## 4. Migration (explicit apply — the ONLY schema writer)

    docker compose -f deploy/runtime-v1/compose.yaml --profile migration run --rm migration-runner-v1
    # expect: 'AegisDrive MySQL schema migration complete (max_applied=115 max_expected=115)'

Application containers NEVER apply migrations. cloud-api refuses to start with
MIGRATIONS_MODE=apply; it verifies only (verify-only).

## 5. Contract deployment (explicit phase, never auto)

    powershell -ExecutionPolicy Bypass -File deploy/runtime-v1/scripts/deploy-contracts.ps1
    # deploy_all_15 against http://127.0.0.1:9555 with the V1 signer
    # verify: 15/15 deployed, eth_getCode != 0x, manifest generated

deploy-contracts is an explicit DEPLOYMENT CHANGE (new DEPLOYMENT_ID). Normal
restarts NEVER redeploy contracts. A read failure NEVER triggers redeploy.

## 6. Application start

    $env:V1_GATEWAY_EVIDENCE_ANCHOR_REGISTRY = '<anchor registry from generated manifest>'
    docker compose -f deploy/runtime-v1/compose.yaml --profile besu up -d cloud-api-v1 evidence-ingest-worker-v1 evidence-worker-v1 anchor-worker-v1 settlement-feedback-worker-v1 projection-worker-v1 console-web-v1
    # optional domain workers: ota-worker-v1 v2x-worker-v1 digital-key-worker-v1 telemetry-worker-v1

## 7. Health verification

| check | command | expected |
|-------|---------|----------|
| liveness | curl http://127.0.0.1:8100/health | status healthy |
| readiness | curl http://127.0.0.1:8100/ready | ready=true |
| runtime identity | curl http://127.0.0.1:8100/runtime/info | build.git_commit=$commit, chain genesis 0xd39b74dc, contract_count 15, migration_mode verify-only |
| contract inventory | curl http://127.0.0.1:8100/api/v1/chain/contracts | exactly 15 canonical contracts, code_verified=true |
| migrations | max applied = 115 | unchanged by service start |

## 8. Real chain read / write smoke

- Post signed evidence (evidence-submit-tool), batch, anchor, read back via API
  and console — CHAIN / BACKEND / UI must agree.
- Direct contract read (eth_call) vs API result must match.

## 9. Restart / upgrade / rollback

- Restart any service: identity, contracts, migrations unchanged.
- Upgrade = new commit -> new immutable tag -> migration job (forward only) ->
  recreate containers. No chain reset, no contract redeploy.
- Rollback = previous tag + previous manifest + previous migration state.
- Backup: tools/chain-state/backup_chain_state.ps1 + mysqldump before any change.

## 10. Failure diagnosis

Follow CHAIN_DATA_TROUBLESHOOTING.md. NEVER redeploy-first. Fixed order:
BUILD -> CONFIG -> RPC -> CHAIN_ID -> GENESIS -> MANIFEST -> ADDRESS -> CODE ->
ABI -> EVENT/CALL -> PROJECTION -> API.
