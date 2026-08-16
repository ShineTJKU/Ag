# AegisDrive Runtime V1 — Controlled Cutover Plan (document only, NOT executed)

Task: AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1 · 2026-08-16

PURPOSE: This document describes how the CURRENT LIVE runtime (:8000 cloud-api,
live worktree AegisDrive-CLOUD-CHAIN-RUNTIME-V1-WT, live DB, live MinIO/Redis,
live Besu chain 20261209/0xd39b74dc) transitions to the Runtime V1 deployment.
EXECUTION REQUIRES SEPARATE OWNER AUTHORIZATION — this task does not switch live.

## 1. Preconditions (all must hold)

- AEGISDRIVE_RUNTIME_DEPLOYMENT_V1 isolated acceptance PASS (see evidence)
- Backup taken: tools/chain-state/backup_chain_state.ps1 (Besu data) + mysqldump
  of the live DB + MinIO bucket snapshot
- Live chain identity re-verified: chain_id 20261209, genesis 0xd39b74dc
- Canonical contract manifest frozen: deploy/contracts/deployment-manifest.json
  (15/15 code verified on live chain)

## 2. The live runtime's current state (facts recorded 2026-08-16)

- Live cloud-api process (PID 2404) runs from a SEPARATE worktree
  (AegisDrive-CLOUD-CHAIN-RUNTIME-V1-WT) with env from shell history (unversioned)
- Live API /api/v1/chain/contracts exposes 10 addresses (static ContractNames bug
  + old manifest loaded) — the V1 code fixes both
- Live runtime anchors via deployment-B signer 0x7e42dee4... which has NO
  ANCHOR_WRITER_ROLE on the canonical (deployment-A) contracts
- Canonical deployment-A contracts (0xcc918b... set) hold ANCHOR_WRITER_ROLE only
  for deployer 0xb415faf4... whose private key is NOT in the repo

## 3. Decision required from owner

The V1 cutover needs the owner to decide the canonical signer path:

Option A (recommended): inject the canonical deployer key (0xb415fa...) as the
runtime ANCHOR_SIGNER_PRIVATE_KEY secret for cloud-api/anchor/settlement workers.
- requires the key to be provided via approved secret injection (never committed)
- EXPECTED_SIGNER_ADDRESS=0xb415faf4139fa65032dff3482cfda7cabc42e15f
- anchor writes go to the canonical GatewayEvidenceAnchorRegistry (0x23c294...)

Option B: freeze deployment-B (0x85f5cb... set) as the runtime-canonical manifest
and update deploy/contracts/deployment-manifest.json accordingly.
- keeps the existing signer (0x7e42dee4...) working
- requires a DEPLOYMENT CHANGE (manifest digest change) + re-verification

## 4. Cutover steps (once authorized)

1. Backup (chain state, DB, MinIO)
2. Preflight: run V1 stack in "existing" mode against the live chain (read-only):
   cloud-api with live RPC 8545 + canonical manifest -> must pass 15/15 identity
3. Maintenance window (service impact documented)
4. Deploy new images (immutable tag from the cutover commit)
5. Migration job: MIGRATIONS_MODE=apply (forward only) on the live DB
6. Start migration-runner -> verify max applied = current
7. Stop old cloud-api/workers processes (clean shutdown)
8. Start V1 cloud-api/workers with:
   - same DB (aegisdrive live), same chain (8545), canonical manifest
   - secrets injected per the decision (signer path A or B)
   - MIGRATIONS_MODE=verify-only for all application containers
9. Post checks:
   - /health + /ready (ready=true)
   - /runtime/info (git_commit = cutover commit, config digest recorded)
   - /api/v1/chain/contracts = exactly the canonical 15
   - token continuity: existing JWTs still valid (same JWT_SECRET injected)
   - migration state unchanged after services start
   - evidence readback: existing anchored batches still readable
10. Rollback: stop V1 services, restore previous images/tag, restore DB backup if
    migrations changed schema unexpectedly (they must not)

## 5. Post-cutover freeze

Record in AEGISDRIVE_RUNTIME_DEPLOYMENT_V1.json:
- DEPLOYMENT_BASELINE_COMMIT (new)
- IMAGE_DIGESTS (new)
- RUNTIME_CONFIG_DIGEST (new)
- CHAIN_INSTANCE_ID (unchanged 20261209/0xd39b74dc)
- CONTRACT_MANIFEST_DIGEST (per decision A or B)
- MIGRATION_MAX (115)
- MIGRATION_MODE (verify-only for app containers)
- REQUIRED_SERVICE_SET
- EVIDENCE_RUN

## 6. Explicitly NOT covered

- No chain reset, no contract redeploy during cutover
- No schema mutation by application startup
- No changes to the frozen chain identity
