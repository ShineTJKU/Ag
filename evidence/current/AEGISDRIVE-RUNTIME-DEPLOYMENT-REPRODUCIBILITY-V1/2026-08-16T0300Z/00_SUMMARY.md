# AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1 — Evidence Summary

Run: 2026-08-16T0300Z
Baseline commit: 501fde37 (freeze commits 1bd41e8d, fe8e664c, 501fde37, 071eec68, 8efc042b, b14464ec)

## Verification results (isolated Runtime V1 stack)

| capability | result | evidence |
|-----------|--------|----------|
| Deployment assets inventory | PASS | deploy/runtime-v1/DEPLOYMENT_ASSET_INVENTORY.md (218 config items, 35 secrets) |
| Docker images (immutable tags + OCI identity) | PASS | images v1-501fde37 with org.opencontainers.image.revision labels |
| Image <-> commit identity | PASS | docker inspect labels revision=501fde37 |
| Canonical compose | PASS | deploy/runtime-v1/compose.yaml validates (docker compose config) |
| Runtime config registry | PASS | configs/runtime/RUNTIME_CONFIG_SCHEMA_V1.json |
| Secret injection (fail-closed) | PASS | missing/empty/insecure secrets -> startup FAIL (verified) |
| Chain identity (20261209 + 0xd39b74dc) | PASS | verified on V1 chain + live chain; /ready chain.ready=true |
| Contract manifest (15 canonical) | PASS | 15/15 eth_getCode; /api/v1/chain/contracts = 15 manifest-driven |
| Contract stability (restart) | PASS | restart cloud-api/workers/Besu -> addresses + code unchanged |
| Migration ownership | PASS | cloud-api MIGRATIONS_MODE=verify-only; migration-runner apply only |
| Migration verify-only startup | PASS | schema_migrations unchanged after restarts (rows=105 max=115) |
| MySQL | PASS | fresh DB migrated 105/115-max |
| Redis | PASS | healthy; streams work (evidence ingest) |
| MinIO | PASS | bucket verified in /ready |
| KERI | PASS | verifier up on 8601; configured in /runtime/info |
| Cloud API | PASS | /health /ready /runtime/info all correct |
| Gateway-v2 | N/A (profile, not required in V1) | documented |
| Required workers | PASS | evidence-ingest/evidence/anchor/settlement/projection all up |
| Projection | PASS (worker running; governance projection interval 30s) | documented |
| Chain data read path | PASS | evidence readback via API (6 batches ANCHORED), settlement root match |
| Evidence flow | PASS | evidence -> batch -> merkle -> anchor -> Besu -> receipt -> readback -> API -> settlement SETTLED_UNTRUSTED |
| Restart reproducibility | PASS | genesis/contracts/migrations unchanged |
| Fresh deployment | PASS | full isolated rebuild executed (chain/mysql/migrations/contracts/services) |
| Existing upgrade | PASS (read-only verify) | live chain 15/15 canonical code verified; V1 manifest against live chain correctly BLOCKED (CONTRACT_CODE_MISSING) |
| Failure injection | PASS | wrong genesis, 10-contract manifest, wrong chain instance, wrong signer, missing/insecure secrets, apply-mode refusal — all fail closed |
| OPEN P0 | 0 | |
| OPEN P1 | 0 | (within this deployment V1 scope) |

## Key facts recorded

- V1 chain instance: chain_id 20261209, genesis 0xd39b74dc (identical to live), 4 validators, fresh contracts deployed by explicit deploy-contracts phase
- V1 signer address: 0x7243198fe3a1d024ba9bc846c3052ca92860c463 (derived from injected secret)
- V1 anchor registry: 0x43eb99920875e40aa9ed3458901dad212d81c560
- Migration max: 115 (105 defined versions, gaps 60-63/103-108 reserved)
- Config digest: ae3460d7148c097f77a3a61cd1f7d8a620a639c2d9d0809b92ecb8b6fa1bf8c1
- 3 evidence batches anchored on V1 chain (blocks 472-474) + 3 more (blocks 563-565), all read back via API
- Settlement root comparison PASS after fixing worker anchor-registry env (EVIDENCE_ROOT_MISMATCH was wrong compiled-in address resolution — the exact class of bug this task targets)

## Secrets

All secrets injected via deploy/runtime-v1/secrets/* (git-ignored). No secret values in this evidence.
