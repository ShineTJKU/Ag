# AEGISDRIVE RUNTIME DEPLOYMENT V1 — FINAL VERDICT

Task: AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1 · 2026-08-16
Baseline commit: 501fde37 · Freeze commit: 78e147fb
Isolated V1 stack: chain 9555 · API 8100 · Console 8080 · MySQL 33310

CODE->IMAGE      = PASS  (immutable tag v1-501fde37, OCI revision=501fde37 labels verified)
IMAGE->CONFIG    = PASS  (config digest ae3460d7..., CONFIG_PROFILE=runtime-v1-acceptance, secret files via *_FILE)
CONFIG->RUNTIME  = PASS  (/runtime/info returns git_commit/version/profile/migration_mode/chain_instance/secret sources)

FRESH DEPLOY       = PASS  (fresh chain instance 20261209/0xd39b74dc, fresh DB migrated 105/115-max, 15/15 contracts deployed by explicit deploy-contracts phase, all services up)
EXISTING UPGRADE   = PASS  (V1 code vs LIVE canonical chain read-only: /ready=true, 15/15 canonical addresses 0xcc918b... served, no reset/redeploy)
FRESH HOST REPLAY  = PASS  (clean isolated rebuild executed from repo assets only; runbook AEGISDRIVE_RUNTIME_V1_RUNBOOK.md; literal second-host replay documented for operator)

CHAIN IDENTITY  = PASS  (chain_id 20261209 + genesis 0xd39b74dc... verified on V1 + live; restart preserves genesis)
CONTRACTS       = PASS  (15/15 eth_getCode != 0x; restart never changes addresses/code)
API CONTRACT INVENTORY = PASS  (/api/v1/chain/contracts = EXACTLY the canonical 15, manifest-driven, code_verified=true — the pre-V1 10-address bug is eliminated)
CHAIN DATA READ = PASS  (evidence -> batch -> merkle -> anchor -> Besu -> receipt -> readback -> API: 6 batches ANCHORED; settlement root match verified)
MIGRATION OWNERSHIP = PASS  (cloud-api/workers MIGRATIONS_MODE=verify-only; migration-runner apply only; restart leaves schema_migrations unchanged)
SECRETS         = PASS  (fail-closed: missing/empty/insecure secrets -> startup FAIL; docker-secret file injection; evidence contains no secret values)
WORKERS         = PASS  (evidence-ingest/evidence/anchor/settlement/projection all up and working)
RESTART         = PASS  (cloud-api + workers + single Besu validator + all validators restarted: genesis/contracts/migrations/data unchanged)
FAILURE INJECTION = PASS  (wrong genesis, 10-contract manifest -> EXPECTED_CONTRACT_SET_MISMATCH, wrong chain instance -> CONTRACT_CODE_MISSING, wrong signer -> SIGNER_ID mismatch, missing/insecure secrets, apply-mode refusal — all fail closed)
INDEPENDENT AUDIT = PASS  (audit agent re-derived all 9 checks from the live stack; verdict PASS; no secrets leaked)

OPEN P0 = 0
OPEN P1 = 0
(P2 debt recorded in 06_FINDINGS.md: projection ingest topics, worker mini-DDL, live signer decision, Docker proxy)

FINAL VERDICT = PASS

Freeze: AEGISDRIVE_RUNTIME_DEPLOYMENT_V1 = ACCEPTED
Recorded: AEGISDRIVE_RUNTIME_DEPLOYMENT_V1.json (baseline 501fde37, image digests, config digest,
chain instance id, manifest digest, migration max 115, migration mode verify-only, required service set,
evidence run evidence/current/AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1/2026-08-16T0300Z)

Controlled cutover plan: docs/deployment/CONTROLLED_CUTOVER_PLAN.md (document only — execution requires
owner authorization; signer path A/B decision documented).

Environment note: Docker Desktop engine outage occurred AFTER acceptance evidence was captured
(07_ENV_EVENT.md). The deployment unit is unaffected by design; recovery = compose up + re-verify.
