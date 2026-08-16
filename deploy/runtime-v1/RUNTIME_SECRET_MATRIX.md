# AegisDrive Runtime V1 — Secret Matrix (REDACTED)

Task: AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1 · 2026-08-16

Every secret used by the runtime deployment is listed below with its source,
presence and derived public identity where safe. Secret VALUES are never
recorded in evidence (RUNTIME-CONFIG-01 §75).

## Rules in force

- Real secrets are never committed to git (deploy/runtime-v1/secrets/ is git-ignored).
- Required secret missing / empty / known-insecure-default → cloud-api startup FAIL.
- Application containers read secrets from mounted files (NAME_FILE) — never from shell exports.
- JWT secret must be stable across restarts; rotation is an explicit operation.
- Anchor signer private key derives EXPECTED_SIGNER_ADDRESS; mismatch → BLOCKED.

## Matrix

| SECRET | SERVICE | SOURCE (V1) | CURRENT LIVE SOURCE (pre-V1, being replaced) | FAIL_CLOSED |
|--------|---------|--------------|-----------------------------------------------|-------------|
| JWT_SECRET | cloud-api | file: secrets/jwt_secret (JWT_SECRET_FILE) | shell export in live worktree (unversioned) | yes |
| MYSQL_PASSWORD (aegis_v1) | mysql / cloud-api / workers / migration-runner | file: secrets/mysql_password | env file platform.local.env (committed value — P1) | yes |
| MYSQL_ROOT_PASSWORD | mysql | file: secrets/mysql_root_password | env file (committed value — P1) | yes |
| MINIO_ACCESS_KEY | minio / cloud-api | file: secrets/minio_access_key (MINIO_ACCESS_KEY_FILE) | env file minioadmin (insecure default → now rejected) | yes |
| MINIO_SECRET_KEY | minio / cloud-api | file: secrets/minio_secret_key (MINIO_SECRET_KEY_FILE) | env file minioadmin (insecure default → now rejected) | yes |
| ANCHOR_SIGNER_PRIVATE_KEY | cloud-api / anchor-worker / settlement-worker | file: secrets/anchor_signer_private_key | shell export (dev key cade718e..., derives 0x7e42dee4...) | yes |
| OTA_KEY_WRAP_SECRET | cloud-api | file: secrets/ota_key_wrap_secret | env file (committed value — P1) | yes |
| AEGIS_BOOTSTRAP_ADMIN_PASSWORD | migration-runner (apply only) | file: secrets/bootstrap_admin_password | start.ps1 export (AegisDrive@123456 — insecure default → now rejected) | yes |
| OTA_PERMIT_SIGNER_PRIVATE_KEY | cloud-api | file (optional) | configs/keys/ota_permit_signer_test.pem (test) | no |
| VALIDATOR_NODE_PRIVATE_KEYS x4 | besu validators | deploy/besu/validators/validator-{1..4}-key (frozen chain authority assets) | same files (chain identity must stay frozen) | yes (chain identity) |
| RPC_NODE_PRIVATE_KEY | besu rpc | deploy/besu/validators/rpc-node-key | same file | yes (chain identity) |
| CANONICAL_DEPLOYER_KEY (0xb415fa...) | contract deployment / anchor (live canonical chain) | NOT PRESENT in repo — owned by chain owner; required for live-canonical cutover | n/a | yes (documented in cutover plan) |
## Derived public identities (safe to record)

- V1 acceptance signer address (derived from generated key): 0x7243198fe3a1d024ba9bc846c3052ca92860c463
- Live dev key cade718e... derives 0x7e42dee45fb72d16e27b8b2f1f18427e85417813 (deployment-B signer, NOT canonical-anchor-role holder)
- Canonical deployer (holds ANCHOR_WRITER_ROLE on canonical GatewayEvidenceAnchorRegistry): 0xb415faf4139fa65032dff3482cfda7cabc42e15f
- Validator addresses (public): 0x068b8248..., 0xba94b1a2..., 0x254501a4..., 0x9a35e311...

## Known insecure defaults now REJECTED at startup (RM2-00A extended)

| secret | insecure value | behavior |
|--------|----------------|----------|
| JWT_SECRET | change-me-local-demo | startup FAIL |
| OTA_KEY_WRAP_SECRET | aegisdrive-kek-32-bytes-dev-key!! | startup FAIL |
| AEGIS_BOOTSTRAP_ADMIN_PASSWORD | AegisDrive@123456 | startup FAIL |
| MINIO_ACCESS_KEY | minioadmin | startup FAIL (unless AEGIS_DEV_ALLOW_INSECURE_SECRETS=true, dev only) |
| MINIO_SECRET_KEY | minioadmin | startup FAIL (dev-only escape) |
| ANCHOR_SIGNER_PRIVATE_KEY | cade718ebeee57f45196f2c9d8948815e472808c63bb8eb805e5b75ed67d14be | startup FAIL (dev-only escape) |
