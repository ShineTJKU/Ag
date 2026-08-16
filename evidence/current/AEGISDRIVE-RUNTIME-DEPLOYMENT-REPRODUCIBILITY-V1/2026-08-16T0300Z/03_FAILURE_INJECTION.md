# Failure Injection Evidence (Runtime V1)

Each test ran a throwaway cloud-api container (aegisdrive-cloud-api-go:v1-501fde37)
with the V1 secrets/configs mounted and one fault injected. All containers
failed closed with exit != 0 before serving business traffic.

| fault | observed gate | exit |
|-------|--------------|------|
| wrong genesis in manifest (0x1111...) | BLOCKED: genesis_hash mismatch | 1 |
| historical 10-contract manifest | BLOCKED: EXPECTED_CONTRACT_SET_MISMATCH (missing KeyStateCheckpointRegistry, TrustGovernanceRegistry, DigitalKeyGovernanceRegistry, IdentityLifecycleRegistry, ContractUpgradeProposal) | 1 |
| wrong chain instance (live chain + V1 manifest) | BLOCKED: CONTRACT_CODE_MISSING 15/15 | 1 |
| wrong signer (EXPECTED_SIGNER_ADDRESS mismatch) | BLOCKED: signer identity mismatch (SIGNER_ID) | 1 |
| missing JWT secret | startup FAIL: required secret JWT_SECRET missing/empty | 1 |
| insecure JWT default (change-me-local-demo) | startup FAIL: known insecure default (RM2-00A) | 1 |
| missing MinIO secret | startup FAIL: required secret MINIO_ACCESS_KEY missing/empty | 1 |
| MIGRATIONS_MODE=apply on cloud-api | refuses to start (migration owned by job) | 1 |
| verify-only on fresh/nonexistent DB | BLOCKED: schema_migrations does not exist (migration job must run) | 1 |

Semantics verified: ADDRESS-HAS-CODE != CANONICAL; TX-HASH != FINALITY;
SERVICE-START != MIGRATION-APPLY; ENV-EXISTS != REPRODUCIBLE-CONFIG.
