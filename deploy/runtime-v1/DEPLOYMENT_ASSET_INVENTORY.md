# AegisDrive — Deployment Asset Inventory (Phase 1)

| Field | Value |
|---|---|
| Task | **AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1** |
| Date | 2026-08-16 |
| Document | Phase-1 deployment asset inventory |

> This is the **Phase-1 deployment asset inventory** for the Runtime Deployment V1 reproducibility effort. It enumerates every environment variable / config key collected across the AegisDrive runtime surface (apps, compose orchestration, infrastructure services, and committed env files) together with its current live runtime source. Live runtime source facts were recorded on 2026-08-16; see the footer (RUNTIME-CONFIG-01).

## 1. Summary

| Metric | Value |
|---|---|
| Services covered (distinct JSON service labels) | 27 |
| Total config items | 218 |
| Secret items (SECRET=true) | 35 |
| Grouped inventory sections | 8 (7 requested + 1 auxiliary for completeness) |

Covered service labels: `besu (infra)`, `chain-init (env file)`, `chain-init (orchestration)`, `cloud-api`, `cloud-api (tools)`, `cloud-workers`, `cloud-workers (deploy tools)`, `cloud-workers (keri-verifier)`, `cloud-workers (tools)`, `console-web`, `console-web (legacy)`, `gateway-cpp`, `gateway-v2`, `legacy (env file)`, `minio (infra)`, `mysql (infra)`, `orchestration`, `orchestration (compose)`, `orchestration (root .env)`, `orchestration (root/compose)`, `orchestration/compose`, `signal-hub (python)`, `template placeholder`, `vehicle-digital-twin (python)`, `vehicle-ingress`, `vehicle-ingress (env file)`, `vehicle-simulator (python)`.

## 2. Per-service inventory

Columns: `CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER`. For `SECRET=true` rows the key name only is shown and the value is redacted as `[REDACTED]`. Original JSON service labels are preserved in the SERVICE column; grouping into the sections below is a rendering convenience.

### 2.1 cloud-api-go

apps/cloud-api-go — API server plus command-line tools (smoke_governance, evidence-submit-tool, e2e/verify).

*61 items (19 secret) — JSON service labels: `cloud-api`, `cloud-api (tools)`.*

| CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CFG-001 | DATABASE_URL | cloud-api | YES | NO | [REDACTED] | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (parseDatabaseURL, mysql+pymysql:// DSN) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-002 | MINIO_ENDPOINT | cloud-api | NO | NO | 127.0.0.1:9000 | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-003 | MINIO_ACCESS_KEY | cloud-api | YES | YES | [REDACTED] | os.Getenv/secret() in apps/cloud-api-go/internal/config/config.go (Load) (ValidateRequiredSecrets) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | YES | cloud-api |
| CFG-004 | MINIO_SECRET_KEY | cloud-api | YES | YES | [REDACTED] | os.Getenv/secret() in apps/cloud-api-go/internal/config/config.go (Load) (ValidateRequiredSecrets) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | YES | cloud-api |
| CFG-005 | MINIO_BUCKET | cloud-api | NO | NO | aegisdrive-ota | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-006 | OTA_KEY_WRAP_SECRET | cloud-api | YES | NO | [REDACTED] | os.Getenv/secret() in apps/cloud-api-go/internal/config/config.go (Load); known insecure default rejected by ValidateSecrets (RM2-00A) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | YES | cloud-api |
| CFG-007 | JWT_SECRET | cloud-api | YES | YES | [REDACTED] | os.Getenv/secret() in apps/cloud-api-go/internal/config/config.go (Load); fatal if empty in cmd/cloud-api/main.go | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | YES | cloud-api |
| CFG-008 | BESU_RPC_URL | cloud-api | NO | NO | http://127.0.0.1:8545 | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (alias chain BESU_RPC_URL > CHAIN_RPC_URL > AEGIS_CHAIN_RPC_URL) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-009 | CHAIN_RPC_URL | cloud-api | NO | NO | http://127.0.0.1:8545 | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (alias fallback for BESU_RPC_URL) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-010 | AEGIS_CHAIN_RPC_URL | cloud-api | NO | NO | http://127.0.0.1:8545 | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (alias fallback for BESU_RPC_URL) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-011 | CHAIN_MODE | cloud-api | NO | NO | local | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-012 | CHAIN_ID | cloud-api | NO | NO | 20261209 | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (parsed to int64, fallback on error) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | NO | cloud-api |
| CFG-013 | AEGIS_CHAIN_ID | cloud-api | NO | NO | 20261209 | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (alias fallback for CHAIN_ID) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | NO | cloud-api |
| CFG-014 | CONTRACT_ADDRESSES_PATH | cloud-api | NO | NO | configs/chain/contract_addresses.besu.json | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load); config file loaded by besu.LoadContractAddresses (internal/infrastructure/besu/contracts.go) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-015 | AEGIS_CONTRACT_ADDRESSES_PATH | cloud-api | NO | NO | configs/chain/contract_addresses.besu.json | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (alias for CONTRACT_ADDRESSES_PATH) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-016 | DEPLOYMENT_MANIFEST_PATH | cloud-api | NO | NO | deploy/contracts/deployment-manifest.json | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load); JSON loaded by besu.LoadDeploymentManifest (internal/infrastructure/besu/deployment_manifest.go) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-017 | ANCHOR_SIGNER_PRIVATE_KEY | cloud-api | YES | YES | [REDACTED] | os.Getenv/secret() in apps/cloud-api-go/internal/config/config.go (Load); required when BESU_RPC_URL set (ValidateRequiredSecrets) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | YES | cloud-api |
| CFG-018 | OTA_PERMIT_SIGNER_PRIVATE_KEY | cloud-api | YES | NO | [REDACTED] | os.Getenv/secret() in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-019 | OTA_CHUNK_SIZE | cloud-api | NO | NO | 268435456 | os.Getenv (getEnvInt64) in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | NO | cloud-api |
| CFG-020 | OTA_MAX_UPLOAD_MB | cloud-api | NO | NO | 512 | os.Getenv (getEnvInt64) in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | NO | cloud-api |
| CFG-021 | SERVER_PORT | cloud-api | NO | NO | 8000 | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-022 | REPORTS_DIR | cloud-api | NO | NO | reports/GO_FINAL | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-023 | KERI_VERIFIER_URL | cloud-api | NO | NO | http://127.0.0.1:8600 | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-024 | MIGRATIONS_MODE | cloud-api | NO | NO | verify-only | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (normalizeMigrationMode; apply\\|verify-only\\|disabled) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | NO | cloud-api |
| CFG-025 | CONFIG_PROFILE | cloud-api | NO | NO | dev | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-026 | EXPECTED_SIGNER_ADDRESS | cloud-api | NO | NO | — | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (fail-closed signer identity check) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | YES | cloud-api |
| CFG-027 | AEGIS_REQUIRE_CHAIN_MANIFEST | cloud-api | NO | NO | true when chain configured && profile!=dev | os.Getenv (getEnvBool) in apps/cloud-api-go/internal/config/config.go (Load); also cmd/cloud-api/main.go os.Exit(1) on load failure | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | YES | cloud-api |
| CFG-028 | AEGIS_REQUIRE_CONTRACT_ADDRESSES | cloud-api | NO | NO | true when chain configured && profile!=dev | os.Getenv (getEnvBool) in apps/cloud-api-go/internal/config/config.go (Load); also internal/infrastructure/besu/contracts.go:147 | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | YES | cloud-api |
| CFG-029 | AEGIS_DEV_ALLOW_INSECURE_SECRETS | cloud-api | NO | NO | false | os.Getenv in apps/cloud-api-go/internal/config/config.go (Load) (devAllowsInsecureSecrets — bypasses RM2-00A) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | NO | cloud-api |
| CFG-030 | JWT_SECRET_FILE | cloud-api | YES | NO | [REDACTED] | os.Getenv(name+"_FILE") in apps/cloud-api-go/internal/config/config.go (Load) SecretValue() — docker-secret file source | env (mounted secret file) | NO | NO | NO | cloud-api |
| CFG-031 | MINIO_ACCESS_KEY_FILE | cloud-api | YES | NO | [REDACTED] | os.Getenv(name+"_FILE") in apps/cloud-api-go/internal/config/config.go (Load) SecretValue() — docker-secret file source | env (mounted secret file) | NO | NO | NO | cloud-api |
| CFG-032 | MINIO_SECRET_KEY_FILE | cloud-api | YES | NO | [REDACTED] | os.Getenv(name+"_FILE") in apps/cloud-api-go/internal/config/config.go (Load) SecretValue() — docker-secret file source | env (mounted secret file) | NO | NO | NO | cloud-api |
| CFG-033 | OTA_KEY_WRAP_SECRET_FILE | cloud-api | YES | NO | [REDACTED] | os.Getenv(name+"_FILE") in apps/cloud-api-go/internal/config/config.go (Load) SecretValue() — docker-secret file source | env (mounted secret file) | NO | NO | NO | cloud-api |
| CFG-034 | ANCHOR_SIGNER_PRIVATE_KEY_FILE | cloud-api | YES | NO | [REDACTED] | os.Getenv(name+"_FILE") in apps/cloud-api-go/internal/config/config.go (Load) SecretValue() — docker-secret file source | env (mounted secret file) | NO | NO | NO | cloud-api |
| CFG-035 | OTA_PERMIT_SIGNER_PRIVATE_KEY_FILE | cloud-api | YES | NO | [REDACTED] | os.Getenv(name+"_FILE") in apps/cloud-api-go/internal/config/config.go (Load) SecretValue() — docker-secret file source | env (mounted secret file) | NO | NO | NO | cloud-api |
| CFG-036 | GATEWAY_URL | cloud-api | NO | NO | http://gateway-cpp:8200 | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-037 | AEGIS_GATEWAY_URL | cloud-api | NO | NO | http://gateway-cpp:8200 | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go (alias of GATEWAY_URL) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-038 | SIGNAL_HUB_URL | cloud-api | NO | NO | http://signal-hub:8300 | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-039 | AEGIS_SIGNAL_HUB_URL | cloud-api | NO | NO | http://signal-hub:8300 | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go (alias) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-040 | VEHICLE_TWIN_URL | cloud-api | NO | NO | http://vehicle-digital-twin:8400 | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-041 | AEGIS_VEHICLE_TWIN_URL | cloud-api | NO | NO | http://vehicle-digital-twin:8400 | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go (alias) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-042 | CONSOLE_WEB_URL | cloud-api | NO | NO | — | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-043 | AEGIS_CONSOLE_WEB_URL | cloud-api | NO | NO | — | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go (alias) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-044 | SIMULATOR_URL | cloud-api | NO | NO | http://vehicle-simulator:8400 | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-045 | AEGIS_SIMULATOR_URL | cloud-api | NO | NO | http://vehicle-simulator:8400 | os.Getenv (getenvAny) in apps/cloud-api-go/internal/http/handlers/runtime.go (alias) | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-046 | AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK | cloud-api | NO | NO | disabled (must equal "1" to enable) | os.Getenv in apps/cloud-api-go/internal/application/keygrantsvc/service.go:222 | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-047 | AEGIS_BOOTSTRAP_ADMIN_PASSWORD | cloud-api | YES | YES | [REDACTED] | os.Getenv in apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:1886 (seed admin); known insecure default rejected | env (shell) / docker compose env_file configs/env/platform.local.env | NO | YES | YES | cloud-api |
| CFG-048 | ADMIN_BOOTSTRAP_PASSWORD | cloud-api | YES | NO | [REDACTED] | os.Getenv legacy alias in apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:1889 | env (shell) / docker compose env_file configs/env/platform.local.env | NO | NO | NO | cloud-api |
| CFG-049 | E2E_BASE_URL | cloud-api (tools) | NO | NO | http://127.0.0.1:8000\\|8100 | os.Getenv in apps/cloud-api-go/cmd/{accept-dk-verify,accept-keygrant-verify,dk-e2e-driver,evidence-submit-tool,ota-e2e-driver,v2x-e2e-driver}/main.go | env (shell) | NO | NO | NO | qa |
| CFG-050 | AEGIS_ADMIN_PASSWORD | cloud-api (tools) | YES | NO | [REDACTED] | os.Getenv in apps/cloud-api-go/cmd/**/*.go (e2e/verify tools) | env (shell) | NO | NO | NO | qa |
| CFG-051 | DK_KEY_FILE | cloud-api (tools) | NO | NO | — | os.Getenv in apps/cloud-api-go/cmd/dk-e2e-driver/main.go | env (shell) | NO | NO | NO | qa |
| CFG-052 | V2X_KEY_FILE | cloud-api (tools) | NO | NO | — | os.Getenv in apps/cloud-api-go/cmd/v2x-e2e-driver/main.go | env (shell) | NO | NO | NO | qa |
| CFG-053 | CHAIN_PRIVATE_KEY | cloud-api (tools) | YES | NO | [REDACTED] | os.Getenv in apps/cloud-api-go/cmd/e2e_checkpoint_chain/main.go (envOr CHAIN_PRIVATE_KEY, BESU_PRIVATE_KEY) | env (shell) | NO | NO | NO | qa |
| CFG-054 | BESU_PRIVATE_KEY | cloud-api (tools) | YES | NO | [REDACTED] | os.Getenv in apps/cloud-api-go/cmd/e2e_checkpoint_chain/main.go (alias) | env (shell) | NO | NO | NO | qa |
| CFG-055 | CKPT_ADDR | cloud-api (tools) | NO | NO | — | os.Getenv in apps/cloud-api-go/cmd/e2e_checkpoint_chain/main.go | env (shell) | NO | NO | NO | qa |
| CFG-056 | CKPT_DEPLOY_JSON | cloud-api (tools) | NO | NO | — | os.Getenv in apps/cloud-api-go/cmd/e2e_checkpoint_chain/main.go (config JSON path) | env (shell) | NO | NO | NO | qa |
| CFG-057 | CKPT_OUT | cloud-api (tools) | NO | NO | — | os.Getenv in apps/cloud-api-go/cmd/e2e_checkpoint_chain/main.go (output path) | env (shell) | NO | NO | NO | qa |
| CFG-058 | -besu (flag) | cloud-api (tools) | NO | NO | http://127.0.0.1:8545 | flag.String in apps/cloud-api-go/cmd/smoke_governance/main.go | flag (CLI) | NO | NO | NO | qa |
| CFG-059 | -signer-key (flag) | cloud-api (tools) | YES | NO | [REDACTED] | flag.String in apps/cloud-api-go/cmd/smoke_governance/main.go | flag (CLI) | NO | NO | NO | qa |
| CFG-060 | -config (flag) | cloud-api (tools) | NO | NO | configs/chain/contract_addresses.besu.json | flag.String in apps/cloud-api-go/cmd/smoke_governance/main.go (contract config JSON path) | flag (CLI) | NO | NO | NO | qa |
| CFG-061 | -resume-key (flag) | cloud-api (tools) | NO | NO | — | flag.String in apps/cloud-api-go/cmd/evidence-submit-tool/main.go (evidence_key.json path) | flag (CLI) | NO | NO | NO | qa |

### 2.2 cloud-workers-go

apps/cloud-workers-go — worker fleet (deploy_all / deploy_anchor_registry / p07-revoke-demo) plus keri-verifier and deploy tools.

*60 items (5 secret) — JSON service labels: `cloud-workers`, `cloud-workers (keri-verifier)`, `cloud-workers (tools)`, `cloud-workers (deploy tools)`.*

| CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CFG-062 | WORKER_NAME | cloud-workers | NO | NO | ota-worker | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-063 | REDIS_URL | cloud-workers | NO | NO | redis://127.0.0.1:6379/0 | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-064 | DATABASE_URL | cloud-workers | YES | YES | [REDACTED] | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (parseDatabaseURL; no default — empty DSN fails at startup) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-065 | WORKER_RUNTIME_DIR | cloud-workers | NO | NO | runtime/cloud-workers | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-066 | OTA_WORKER_STREAM | cloud-workers | NO | NO | vehicle.ota.result | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-067 | OTA_WORKER_GROUP | cloud-workers | NO | NO | ota-worker | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-068 | OTA_WORKER_CONSUMER | cloud-workers | NO | NO | <prefix>-<hostname> | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (hostnameFallback) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-069 | OTA_WORKER_BLOCK_MS | cloud-workers | NO | NO | 2000 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-070 | OTA_WORKER_BATCH_SIZE | cloud-workers | NO | NO | 16 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-071 | OTA_WORKER_RETRY_LIMIT | cloud-workers | NO | NO | 3 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-072 | OTA_WORKER_POLL_MS | cloud-workers | NO | NO | 500 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-073 | WORKER_RUN_ONCE | cloud-workers | NO | NO | false | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (bool "true") | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-074 | OTA_WORKER_STORAGE_MODE | cloud-workers | NO | NO | mysql | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (lowercased) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-075 | WORKER_DEAD_LETTER_STREAM | cloud-workers | NO | NO | vehicle.dead_letter | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-076 | CHAIN_RPC_URL | cloud-workers | NO | NO | — | os.Getenv (firstNonEmptyEnv CHAIN_RPC_URL > AEGIS_CHAIN_RPC_URL) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-077 | AEGIS_CHAIN_RPC_URL | cloud-workers | NO | NO | — | os.Getenv (firstNonEmptyEnv alias) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-078 | CHAIN_MODE | cloud-workers | NO | NO | cloudchain | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-079 | CHAIN_ID | cloud-workers | NO | NO | 20261209 | os.Getenv (getEnvInt64) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-080 | ANCHOR_SIGNER_PRIVATE_KEY | cloud-workers | YES | NO | [REDACTED] | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-081 | EVIDENCE_WORKER_BATCH_SIZE | cloud-workers | NO | NO | 64 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-082 | ANCHOR_WORKER_BATCH_SIZE | cloud-workers | NO | NO | 8 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-083 | ANCHOR_RECEIPT_TIMEOUT_MINUTES | cloud-workers | NO | NO | 60 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-084 | EVIDENCE_STREAM | cloud-workers | NO | NO | vehicle.evidence.raw | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-085 | EVIDENCE_GROUP | cloud-workers | NO | NO | evidence-ingest-group | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-086 | EVIDENCE_CONSUMER | cloud-workers | NO | NO | evidence-ingest-<hostname> | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (hostnameFallback) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-087 | EVIDENCE_DEAD_LETTER_STREAM | cloud-workers | NO | NO | vehicle.evidence.dead_letter | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-088 | DIGITAL_KEY_BATCH_SIZE | cloud-workers | NO | NO | 32 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-089 | DIGITAL_KEY_SCAN_INTERVAL_SEC | cloud-workers | NO | NO | 60 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-090 | DIGITAL_KEY_MAX_RETRIES | cloud-workers | NO | NO | 5 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-091 | V2X_STREAM | cloud-workers | NO | NO | vehicle.v2x.decision | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-092 | V2X_GROUP | cloud-workers | NO | NO | v2x-worker | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-093 | V2X_CONSUMER | cloud-workers | NO | NO | v2x-worker-<hostname> | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (hostnameFallback) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-094 | V2X_DEAD_LETTER_STREAM | cloud-workers | NO | NO | vehicle.v2x.dead_letter | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-095 | V2X_MAX_RETRIES | cloud-workers | NO | NO | 5 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-096 | V2X_AUTHENTICITY_REQUIRED | cloud-workers | NO | NO | true | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (bool; missing chain = startup FAIL) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | YES | cloud-workers |
| CFG-097 | TELEMETRY_STREAM | cloud-workers | NO | NO | vehicle.telemetry.raw | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-098 | TELEMETRY_GROUP | cloud-workers | NO | NO | telemetry-worker | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-099 | TELEMETRY_CONSUMER | cloud-workers | NO | NO | telemetry-worker-<hostname> | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (hostnameFallback) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-100 | TELEMETRY_DEAD_LETTER_STREAM | cloud-workers | NO | NO | vehicle.telemetry.dead_letter | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-101 | COMMAND_BATCH_SIZE | cloud-workers | NO | NO | 32 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-102 | COMMAND_POLL_MS | cloud-workers | NO | NO | 1000 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-103 | COMMAND_MAX_RETRIES | cloud-workers | NO | NO | 5 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-104 | COMMAND_TIMEOUT_SEC | cloud-workers | NO | NO | 300 | os.Getenv (getEnvInt) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-105 | PROJECTION_SOURCE_MODE | cloud-workers | NO | NO | archived | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (ProjectionConfig) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-106 | PROJECTION_ARCHIVE_PATH | cloud-workers | NO | NO | — | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) (config archive JSON path) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-107 | PROJECTION_CONTRACT | cloud-workers | NO | NO | — | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-108 | PROJECTION_FROM_BLOCK | cloud-workers | NO | NO | 0 | os.Getenv (getEnvInt64) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-109 | PROJECTION_FINALITY_DEPTH | cloud-workers | NO | NO | 1 | os.Getenv (getEnvInt64) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-110 | PROJECTION_BLOCK_WINDOW | cloud-workers | NO | NO | 4096 | os.Getenv (getEnvInt64) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-111 | PROJECTION_TOPIC0 | cloud-workers | NO | NO | — | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-112 | PROJECTION_QUERY_ADDR | cloud-workers | NO | NO | 127.0.0.1:8201 | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-113 | PROJECTION_CURSOR_NAME | cloud-workers | NO | NO | — | os.Getenv in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-114 | PROJECTION_GOVERNANCE_INTERVAL_SECONDS | cloud-workers | NO | NO | 30 | os.Getenv (getEnvInt64) in apps/cloud-workers-go/internal/config/config.go (Load) | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | YES | NO | cloud-workers |
| CFG-115 | AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY | cloud-workers | NO | NO | compiled fallback (contracts.json) | os.Getenv (ResolveContractAddress) in apps/cloud-workers-go/internal/chain/client.go + internal/anchor/finality_guard.go; falls back to contracts/contract_addresses.besu.json then compiled const | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) | NO | NO | NO | cloud-workers |
| CFG-116 | KERI_GO_DSN | cloud-workers (keri-verifier) | YES | YES | [REDACTED] | os.Getenv in apps/cloud-workers-go/cmd/keri-verifier-go/main.go (fatal if empty) | env (docker compose keri-verifier) | NO | NO | YES | cloud-workers |
| CFG-117 | LISTEN_ADDR | cloud-workers (keri-verifier) | NO | NO | :8600 | os.Getenv in apps/cloud-workers-go/cmd/keri-verifier-go/main.go | env (docker compose) | NO | NO | NO | cloud-workers |
| CFG-118 | MYSQL_DSN | cloud-workers (tools) | YES | NO | [REDACTED] | os.Getenv (env helper) in apps/cloud-workers-go/cmd/verify-onchain-merkle/main.go (contains DB password) | env (shell) | NO | NO | NO | qa |
| CFG-119 | -besu (flag) | cloud-workers (deploy tools) | NO | NO | http://127.0.0.1:8545\\|8555 | flag.String in cmd/{deploy_all,deploy_all_15,deploy_anchor_registry,p07-revoke-demo}/main.go | flag (CLI) | NO | NO | NO | qa |
| CFG-120 | -signer-key (flag) | cloud-workers (deploy tools) | YES | NO | [REDACTED] | flag.String in cmd/{deploy_all,deploy_all_15,deploy_anchor_registry,p07-revoke-demo}/main.go | flag (CLI) | NO | NO | NO | qa |
| CFG-121 | -artifacts-dir/-output-dir (flags) | cloud-workers (deploy tools) | NO | NO | ../../contracts/artifacts/contracts | flag.String in cmd/{deploy_all,deploy_all_15}/main.go | flag (CLI) | NO | NO | NO | qa |

### 2.3 aegistrust-gateway-go

apps/aegistrust-gateway-go (gateway-v2) — fail-closed by design.

*9 items (1 secret) — JSON service labels: `gateway-v2`.*

| CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CFG-122 | AEGIS_GATEWAY_LISTEN_ADDR | gateway-v2 | NO | NO | 127.0.0.1:8080 | getenv("AEGIS_GATEWAY_LISTEN_ADDR") in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | NO | NO | gateway-v2 |
| CFG-123 | AEGIS_GATEWAY_DATABASE_PATH | gateway-v2 | NO | YES | — | getenv in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) (Validate() fail-closed; SQLite journal path) | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | YES | YES | gateway-v2 |
| CFG-124 | AEGIS_GATEWAY_ID | gateway-v2 | NO | YES | — | getenv in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) (Validate() fail-closed) | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | YES | YES | gateway-v2 |
| CFG-125 | AEGIS_AUTHORITY_TRUST_ANCHOR | gateway-v2 | NO | YES | — | getenv in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) (Validate() fail-closed) | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | YES | YES | gateway-v2 |
| CFG-126 | AEGIS_KERI_VERIFIER_URL | gateway-v2 | NO | YES | — | getenv in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) (Validate() fail-closed) | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | YES | YES | gateway-v2 |
| CFG-127 | AEGIS_VEHICLE_ADAPTER | gateway-v2 | NO | YES | — | getenv in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) (Validate() rejects "none") | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | YES | YES | gateway-v2 |
| CFG-128 | AEGIS_GATEWAY_KEY_PROVIDER | gateway-v2 | NO | YES | — | getenv in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) (Validate() rejects "none") | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | YES | YES | gateway-v2 |
| CFG-129 | AEGIS_CLOUD_BASE_URL | gateway-v2 | NO | NO | — | getenv in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) (optional; disables cloud reporting when empty) | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | NO | NO | gateway-v2 |
| CFG-130 | AEGIS_GATEWAY_EXECUTION_SIGNER_PRIVATE_KEY_PATH | gateway-v2 | YES | NO | [REDACTED] | getenv in apps/aegistrust-gateway-go/internal/config/config.go (Load(getenv)) (P-256 PEM path; optional) | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) | NO | NO | NO | gateway-v2 |

### 2.4 console-web

apps/console-web — frontend plus legacy variant.

*10 items (0 secret) — JSON service labels: `console-web`, `console-web (legacy)`.*

| CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CFG-131 | VITE_API_BASE_URL | console-web | NO | NO | /api/v1 | Vite env (.env.development/.env.production); import.meta.env.VITE_API_BASE_URL in apps/console-web/src/config/app.config.ts | env file (.env.development / .env.production) | NO | NO | NO | console-web |
| CFG-132 | VITE_API_PROXY_TARGET | console-web | NO | NO | http://127.0.0.1:8000 | process.env in apps/console-web/vite.config.ts (dev proxy; alias PROXY_API_TARGET) | env (dev shell) | NO | NO | NO | console-web |
| CFG-133 | PROXY_API_TARGET | console-web | NO | NO | http://127.0.0.1:8000 | process.env in apps/console-web/vite.config.ts (dev proxy; set by compose console-web) | env (docker compose console-web) | NO | NO | NO | console-web |
| CFG-134 | VITE_GATEWAY_PROXY_TARGET | console-web | NO | NO | http://127.0.0.1:8200 | process.env in apps/console-web/vite.config.ts (alias PROXY_GATEWAY_TARGET) | env (dev shell) | NO | NO | NO | console-web |
| CFG-135 | PROXY_GATEWAY_TARGET | console-web | NO | NO | http://127.0.0.1:8200 | process.env in apps/console-web/vite.config.ts (set by compose console-web) | env (docker compose console-web) | NO | NO | NO | console-web |
| CFG-136 | VITE_SIMULATOR_PROXY_TARGET | console-web | NO | NO | http://127.0.0.1:8400 | process.env in apps/console-web/vite.config.ts (alias PROXY_SIMULATOR_TARGET) | env (dev shell) | NO | NO | NO | console-web |
| CFG-137 | PROXY_SIMULATOR_TARGET | console-web | NO | NO | http://127.0.0.1:8400 | process.env in apps/console-web/vite.config.ts (set by compose console-web) | env (docker compose console-web) | NO | NO | NO | console-web |
| CFG-138 | NODE_ENV | console-web | NO | NO | development | process.env.NODE_ENV fallback in apps/console-web/src/utils/logger.ts (import.meta.env.PROD preferred) | env (build shell) | NO | NO | NO | console-web |
| CFG-139 | VITE_API_BASE | console-web (legacy) | NO | NO | — | Passed in legacy compose files (chain/console/edge-gateway/server/docker-compose.yml console-web); not referenced by current src | env (docker compose, legacy) | NO | NO | NO | console-web |
| CFG-140 | NEXT_PUBLIC_API_BASE_URL | console-web (legacy) | NO | NO | /api | docker-compose.platform-production.yml console-web; not referenced by current src (dead key) | env (docker compose) | NO | NO | NO | console-web |

### 2.5 gateway-cpp

apps/gateway-cpp — native gateway (std::getenv based).

*23 items (3 secret) — JSON service labels: `gateway-cpp`.*

| CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CFG-141 | AEGIS_GATEWAY_HOST | gateway-cpp | NO | NO | 0.0.0.0 | std::getenv in apps/gateway-cpp/src/main.cpp | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-142 | AEGIS_GATEWAY_PORT | gateway-cpp | NO | NO | 8200 | std::getenv in apps/gateway-cpp/src/main.cpp (std::stoi; unvalidated) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-143 | AEGIS_CLOUD_BASE_URL | gateway-cpp | NO | NO | http://cloud-api-go:8001 | std::getenv in apps/gateway-cpp/src/{cloud_profile_client.cpp:136,gateway_api_routes.cpp:65,gateway_identity_manager.cpp:326} | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-144 | AEGIS_GATEWAY_ID | gateway-cpp | NO | NO | GATEWAY_001 | std::getenv in apps/gateway-cpp/src/gateway_identity_manager.cpp:327 | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-145 | AEGIS_GATEWAY_PROFILE_PATH | gateway-cpp | NO | NO | runtime/gateway/identity/profile.json | std::getenv in apps/gateway-cpp/src/gateway_identity_manager.cpp:325 (config JSON file) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-146 | AEGIS_GATEWAY_PRIVATE_KEY_PATH | gateway-cpp | YES | NO | [REDACTED] | std::getenv in apps/gateway-cpp/src/gateway_identity_manager.cpp:328 (private key file path) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-147 | AEGIS_GATEWAY_ENROLLMENT_TOKEN | gateway-cpp | YES | NO | [REDACTED] | std::getenv in apps/gateway-cpp/src/gateway_identity_manager.cpp:336,425 (enrollment token) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-148 | AEGIS_GATEWAY_VEHICLE_ID | gateway-cpp | NO | NO | — | std::getenv in apps/gateway-cpp/src/gateway_identity_manager.cpp:437 | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-149 | AEGIS_GATEWAY_SOFTWARE_VERSION | gateway-cpp | NO | NO | gateway-cpp-local | std::getenv in apps/gateway-cpp/src/gateway_identity_manager.cpp:449 | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-150 | AEGIS_GATEWAY_RUNTIME_DIR | gateway-cpp | NO | NO | runtime/gateway/ota | std::getenv in apps/gateway-cpp/src/{gateway_ota_runtime.cpp:540,548,ingress_client.cpp:25} | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-151 | AEGIS_GATEWAY_RUNTIME_PROFILE_JSON | gateway-cpp | NO | NO | — | std::getenv in apps/gateway-cpp/src/cloud_profile_client.cpp:116 (inline profile JSON) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-152 | AEGIS_GATEWAY_RUNTIME_PROFILE_PATH | gateway-cpp | NO | NO | — | std::getenv in apps/gateway-cpp/src/cloud_profile_client.cpp:126 (profile JSON file) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-153 | AEGIS_GATEWAY_PROFILE_TTL_SECONDS | gateway-cpp | NO | NO | 300 | std::getenv in apps/gateway-cpp/src/gateway_identity_manager.cpp:57 (stoll with fallback) | env (shell) / docker compose gateway-cpp | NO | YES | NO | gateway-cpp |
| CFG-154 | AEGIS_V2X_CANDIDATE_POOL_PATH | gateway-cpp | NO | NO | runtime/gateway/v2x/candidate_pool.json | std::getenv in apps/gateway-cpp/src/v2x_policy.cpp:16 (config JSON file) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-155 | AEGIS_VEHICLE_SIM_URL | gateway-cpp | NO | NO | http://127.0.0.1:8400 | std::getenv in apps/gateway-cpp/src/{simulator_client.cpp:11,vehicle_sim_client.cpp:12} | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-156 | AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL | gateway-cpp | NO | NO | http://127.0.0.1:8400 | std::getenv in apps/gateway-cpp/src/{simulator_client.cpp:13,vehicle_sim_client.cpp:14} (alias) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-157 | AEGIS_VEHICLE_INGRESS_URL | gateway-cpp | NO | NO | http://127.0.0.1:8010 | std::getenv in apps/gateway-cpp/src/ingress_client.cpp:35 | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-158 | VEHICLE_INGRESS_URL | gateway-cpp | NO | NO | http://127.0.0.1:8010 | std::getenv in apps/gateway-cpp/src/ingress_client.cpp:35 (alias) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-159 | INGRESS_HMAC_SECRET | gateway-cpp | YES | NO | [REDACTED] | std::getenv in apps/gateway-cpp/src/ingress_client.cpp:36 (empty secret disables ingress) | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-160 | INGRESS_HMAC_KEY_VERSION | gateway-cpp | NO | NO | kv-1 | std::getenv in apps/gateway-cpp/src/message_envelope.cpp:46 | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |
| CFG-161 | VEHICLE_INGRESS_ENABLED | gateway-cpp | NO | NO | false | std::getenv in apps/gateway-cpp/src/ingress_client.cpp:37 (env_enabled "1\\|true\\|yes") | env (shell) / docker compose gateway-cpp | NO | YES | NO | gateway-cpp |
| CFG-162 | AEGIS_VEHICLE_INGRESS_ENABLED | gateway-cpp | NO | NO | false | std::getenv in apps/gateway-cpp/src/ingress_client.cpp:37 (alias) | env (shell) / docker compose gateway-cpp | NO | YES | NO | gateway-cpp |
| CFG-163 | AEGIS_GATEWAY_BOOT_ID | gateway-cpp | NO | NO | gateway-boot-local | std::getenv in apps/gateway-cpp/src/message_envelope.cpp:45 | env (shell) / docker compose gateway-cpp | NO | NO | NO | gateway-cpp |

### 2.6 compose/infra

docker-compose orchestration and infrastructure services (mysql, minio, besu, chain-init, orchestration).

*17 items (4 secret) — JSON service labels: `mysql (infra)`, `minio (infra)`, `besu (infra)`, `orchestration`, `orchestration (compose)`, `orchestration (root/compose)`, `orchestration/compose`, `chain-init (orchestration)`.*

| CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CFG-164 | MYSQL_ROOT_PASSWORD | mysql (infra) | YES | NO | [REDACTED] | environment block in infra/docker/docker-compose*.yml: audit-test, platform-production, qbft-final, test (MYSQL_ROOT_PASSWORD) | env (docker compose service environment) | NO | NO | NO | infra |
| CFG-165 | MYSQL_DATABASE | mysql (infra) | NO | NO | aegisdrive | environment block in infra/docker/docker-compose*.yml: audit-test, platform-production, qbft-final, test | env (docker compose service environment) | NO | NO | NO | infra |
| CFG-166 | MYSQL_USER | mysql (infra) | NO | NO | aegisdrive_app | environment block in infra/docker/docker-compose*.yml: platform-production, qbft-final, test | env (docker compose service environment) | NO | NO | NO | infra |
| CFG-167 | MYSQL_PASSWORD | mysql (infra) | YES | NO | [REDACTED] | environment block in infra/docker/docker-compose*.yml: platform-production, qbft-final, test | env (docker compose service environment) | NO | NO | NO | infra |
| CFG-168 | MINIO_ROOT_USER | minio (infra) | YES | NO | [REDACTED] | environment block in infra/docker/docker-compose*.yml: aegisdrive-final, platform-cloudchain, platform-production, platform-qbft, qbft-final (maps to MINIO_ACCESS_KEY) | env (docker compose service environment) | NO | NO | NO | infra |
| CFG-169 | MINIO_ROOT_PASSWORD | minio (infra) | YES | NO | [REDACTED] | environment block in infra/docker/docker-compose*.yml: aegisdrive-final, platform-cloudchain, platform-production, platform-qbft, qbft-final (maps to MINIO_SECRET_KEY) | env (docker compose service environment) | NO | NO | NO | infra |
| CFG-170 | BESU_OPTS | besu (infra) | NO | NO | --rpc-http-enabled=true | environment block in infra/docker/docker-compose*.yml: chain, console, edge-gateway, server (besu flags) | env (docker compose service environment) | NO | NO | NO | infra |
| CFG-179 | AEGIS_PROFILE | orchestration (root/compose) | NO | NO | local | environment block in infra/docker/docker-compose*.yml: chain, cloud-chain, cloud, console, edge-gateway, qbft-final, server, root .env; consumed by python configs + compose selection | env (root .env / compose) | NO | NO | NO | orchestration |
| CFG-181 | AEGIS_CLOUD_API_HOST | orchestration | NO | NO | 0.0.0.0 | environment block in infra/docker/docker-compose*.yml: cloud-chain, qbft-final; root .env.example | env (docker compose service environment) | NO | NO | NO | orchestration |
| CFG-182 | AEGIS_CLOUD_API_PORT | orchestration | NO | NO | 8000 | environment block in infra/docker/docker-compose*.yml: cloud-chain, qbft-final; configs/env/*.example.env; root .env.example | env (docker compose service environment) | NO | NO | NO | orchestration |
| CFG-183 | AEGIS_RUNTIME_DIR | orchestration | NO | NO | runtime | environment block in infra/docker/docker-compose*.yml: cloud-chain, qbft-final (signal-hub/cloud-api); root .env.example | env (docker compose service environment) | NO | NO | NO | orchestration |
| CFG-184 | AEGIS_REPORTS_DIR | orchestration | NO | NO | reports | environment block in infra/docker/docker-compose*.yml: cloud-chain, qbft-final; root .env.example | env (docker compose service environment) | NO | NO | NO | orchestration |
| CFG-187 | AEGIS_GATEWAY_PORT | orchestration/compose | NO | NO | 8200 | environment block in infra/docker/docker-compose*.yml: aegisdrive-final, qbft-final, runtime, server, root; matches gateway-cpp AEGIS_GATEWAY_PORT | env (docker compose service environment) | NO | NO | NO | gateway-cpp |
| CFG-188 | AEGIS_IMAGE_TAG | orchestration (compose) | NO | NO | latest | ${AEGIS_IMAGE_TAG:-latest} interpolation in docker-compose.aegisdrive-final.yml image tags | env (shell before docker compose) | YES | NO | NO | orchestration |
| CFG-189 | ANCHOR_PROVIDER | chain-init (orchestration) | NO | NO | besu-real | environment block in infra/docker/docker-compose*.yml: cloud-chain, cloud, qbft-final (cloud-api + aegisdrive-chain-init); configs/env/*.example.env | env (docker compose service environment) | NO | NO | NO | chain-init |
| CFG-190 | EVIDENCE_ANCHOR_CONTRACT | chain-init (orchestration) | NO | NO | — | environment block in infra/docker/docker-compose*.yml: cloud-chain, qbft-final; configs/env/*.example.env | env (docker compose service environment) | NO | NO | NO | chain-init |
| CFG-191 | ANCHOR_SIGNER_ADDRESS | chain-init (orchestration) | NO | NO | — | environment block in infra/docker/docker-compose*.yml: cloud-chain, qbft-final; configs/env/*.example.env | env (docker compose service environment) | NO | NO | NO | chain-init |

### 2.7 env files

Committed .env / example env files consumed by compose or entrypoints.

*28 items (3 secret) — JSON service labels: `orchestration (root .env)`, `chain-init (env file)`, `legacy (env file)`, `vehicle-ingress (env file)`.*

| CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CFG-180 | AEGIS_ROOT | orchestration (root .env) | NO | NO | — | root .env.example | env (root .env) | NO | NO | NO | orchestration |
| CFG-185 | AEGIS_CONSOLE_PORT | orchestration (root .env) | NO | NO | — | root .env.example | env (root .env) | NO | NO | NO | orchestration |
| CFG-186 | AEGIS_GATEWAY_HOST | orchestration (root .env) | NO | NO | 0.0.0.0 | root .env.example | env (root .env) | NO | NO | NO | orchestration |
| CFG-192 | AEGIS_CHAIN_PROVIDER | chain-init (env file) | NO | NO | — | configs/env/cloud-chain*.example.env | env (env file) | NO | NO | NO | chain-init |
| CFG-193 | MYSQL_HOST | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services (MySQL reached via DATABASE_URL) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-194 | MYSQL_PORT | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-195 | JWT_EXPIRE_MINUTES | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-196 | JWT_ALGORITHM | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-197 | CORS_ALLOW_ORIGINS | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-198 | OTA_STORAGE_BACKEND | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-199 | MINIO_PUBLIC_ENDPOINT | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-200 | AEGIS_DEV_ALLOW_ANON_FLEET_READ | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-201 | AEGIS_GATEWAY_TRUST_ANCHOR | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); gateway-v2 reads AEGIS_AUTHORITY_TRUST_ANCHOR instead | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-202 | OTA_PERMIT_SIGNER_PRIVATE_KEY_PATH | legacy (env file) | YES | NO | [REDACTED] | configs/env/platform.local.env (env_file for cloud-api); cloud-api reads OTA_PERMIT_SIGNER_PRIVATE_KEY (value, not path) — path key unused by Go | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-203 | AEGIS_OTA_PERMIT_SIGNER_PRIVATE_KEY_PATH | legacy (env file) | YES | NO | [REDACTED] | configs/env/platform.local.env (env_file for cloud-api); unused by audited Go services | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-204 | GWV2_EXEC_RESULT_SIGNER_PRIVATE_KEY_PATH | legacy (env file) | YES | NO | [REDACTED] | configs/env/platform.local.env (env_file for cloud-api); gateway-v2 reads AEGIS_GATEWAY_EXECUTION_SIGNER_PRIVATE_KEY_PATH instead | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-205 | INGRESS_POLICY_VERSION | vehicle-ingress (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | vehicle-ingress |
| CFG-206 | INGRESS_TIMESTAMP_SKEW_SECONDS | vehicle-ingress (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | vehicle-ingress |
| CFG-207 | INGRESS_RATE_LIMIT_PER_MINUTE | vehicle-ingress (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); not read by audited Go services | env (env_file platform.local.env) | NO | NO | NO | vehicle-ingress |
| CFG-208 | AEGIS_AUTHORIZATION_AUDIT_REGISTRY | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-209 | AEGIS_EVENT_AUDIT_LOG | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-210 | AEGIS_V2X_EVENT_EVIDENCE_REGISTRY | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-211 | AEGIS_DIGITAL_KEY_ACCESS_EVIDENCE_REGISTRY | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-212 | AEGIS_FIRMWARE_RELEASE_REGISTRY | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-213 | AEGIS_OTA_ACCESS_GRANT_REGISTRY | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-214 | AEGIS_DIGITAL_KEY_REGISTRY | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-215 | AEGIS_V2X_TRUST_REGISTRY | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |
| CFG-216 | AEGIS_ENTITY_IDENTITY_REGISTRY | legacy (env file) | NO | NO | — | configs/env/platform.local.env (env_file for cloud-api); contract-address override not read by audited Go services (only AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY is read, by cloud-workers) | env (env_file platform.local.env) | NO | NO | NO | legacy |

### 2.8 additional runtime services (auxiliary)

Auxiliary runtime services (vehicle-ingress, python services) and template placeholders — section added beyond the requested seven to keep the inventory exhaustive; original JSON service labels are preserved in the SERVICE column.

*10 items (0 secret) — JSON service labels: `vehicle-ingress`, `signal-hub (python)`, `vehicle-digital-twin (python)`, `vehicle-simulator (python)`, `template placeholder`.*

| CONFIG_ID | NAME | SERVICE | SECRET? | REQUIRED? | DEFAULT | SOURCE | CURRENT_RUNTIME_SOURCE | VERSIONED? | VALIDATED? | FAIL_CLOSED? | OWNER |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CFG-171 | VEHICLE_INGRESS_PORT | vehicle-ingress | NO | NO | 8010 | environment block in infra/docker/docker-compose*.yml: aegisdrive-final vehicle-ingress | env (docker compose service environment) | NO | NO | NO | vehicle-ingress |
| CFG-172 | MESSAGE_BUS_MODE | vehicle-ingress | NO | NO | redis | environment block in infra/docker/docker-compose*.yml: aegisdrive-final vehicle-ingress | env (docker compose service environment) | NO | NO | NO | vehicle-ingress |
| CFG-173 | INGRESS_STRICT_CONFIG | vehicle-ingress | NO | NO | true | environment block in infra/docker/docker-compose*.yml: aegisdrive-final vehicle-ingress | env (docker compose service environment) | NO | NO | NO | vehicle-ingress |
| CFG-174 | AEGIS_SIGNAL_HUB_HOST | signal-hub (python) | NO | NO | 0.0.0.0 | environment block in infra/docker/docker-compose*.yml: qbft-final signal-hub; os.getenv in apps/signal-hub/app/config.py | env (docker compose service environment) | NO | NO | NO | signal-hub |
| CFG-175 | AEGIS_SIGNAL_HUB_PORT | signal-hub (python) | NO | NO | 8300 | environment block in infra/docker/docker-compose*.yml: chain, cloud, console, edge-gateway, qbft-final, server, root; os.getenv in apps/signal-hub/app/config.py | env (docker compose service environment) | NO | NO | NO | signal-hub |
| CFG-176 | AEGIS_VEHICLE_TWIN_HOST | vehicle-digital-twin (python) | NO | NO | 0.0.0.0 | environment block in infra/docker/docker-compose*.yml: qbft-final vehicle-digital-twin; os.getenv in apps/vehicle-digital-twin/app/config.py | env (docker compose service environment) | NO | NO | NO | vehicle-digital-twin |
| CFG-177 | AEGIS_VEHICLE_TWIN_PORT | vehicle-digital-twin (python) | NO | NO | 8400 | environment block in infra/docker/docker-compose*.yml: qbft-final vehicle-digital-twin; os.getenv in apps/vehicle-digital-twin/app/config.py | env (docker compose service environment) | NO | NO | NO | vehicle-digital-twin |
| CFG-178 | PYTHONPATH | vehicle-simulator (python) | NO | NO | /workspace | environment block in infra/docker/docker-compose*.yml: aegisdrive-final vehicle-simulator | env (docker compose service environment) | NO | NO | NO | vehicle-simulator |
| CFG-217 | YOUR_SERVER_IP | template placeholder | NO | NO | — | configs/env/{server,consortium-preview}.example.env — deployment doc placeholder | env (env file) | NO | NO | NO | orchestration |
| CFG-218 | YOUR_DOMAIN | template placeholder | NO | NO | — | configs/env/{server,consortium-preview}.example.env — deployment doc placeholder | env (env file) | NO | NO | NO | orchestration |

## 3. Configuration drift risks

The inventory collection recorded **21** drift notes (verbatim from the collected JSON). Each represents a reproducibility risk between source defaults, committed configs, and live runtime sources.

- **DRIFT-RISK-01** — DRIFT: BESU_RPC_URL / CHAIN_RPC_URL / AEGIS_CHAIN_RPC_URL are a 3-key alias chain in cloud-api config.Load (default http://127.0.0.1:8545). docker-compose.cloud.yml sets all three to ${AEGIS_CHAIN_RPC_URL:-http://besu:8545}; qbft-final.yml sets them to http://qbft-rpc:8545. A mismatch between the three in one environment silently wins in priority order.
- **DRIFT-RISK-02** — DRIFT: alias pairs — CHAIN_ID vs AEGIS_CHAIN_ID; CONTRACT_ADDRESSES_PATH vs AEGIS_CONTRACT_ADDRESSES_PATH; GATEWAY_URL vs AEGIS_GATEWAY_URL; SIGNAL_HUB_URL vs AEGIS_SIGNAL_HUB_URL; VEHICLE_TWIN_URL vs AEGIS_VEHICLE_TWIN_URL; CONSOLE_WEB_URL vs AEGIS_CONSOLE_WEB_URL; SIMULATOR_URL vs AEGIS_SIMULATOR_URL (cloud-api runtime.go getenvAny); AEGIS_VEHICLE_SIM_URL vs AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL; AEGIS_VEHICLE_INGRESS_URL vs VEHICLE_INGRESS_URL; VEHICLE_INGRESS_ENABLED vs AEGIS_VEHICLE_INGRESS_ENABLED (gateway-cpp).
- **DRIFT-RISK-03** — DRIFT/FAIL-CLOSED GAP: docker-compose.cloud.yml hardcodes JWT_SECRET=change-me-local-demo and AEGIS_BOOTSTRAP_ADMIN_PASSWORD=AegisDrive@123456; docker-compose.qbft-final.yml defaults OTA_KEY_WRAP_SECRET to the known insecure KEK; docker-compose.v24-drill.yml defaults JWT_SECRET/ADMIN password (Admin123!). All are rejected by cloud-api ValidateSecrets (RM2-00A) — cloud-api refuses to start under those files unless overridden.
- **DRIFT-RISK-04** — DRIFT: MINIO credential namespace — app consumes MINIO_ACCESS_KEY/MINIO_SECRET_KEY; compose minio service consumes MINIO_ROOT_USER/MINIO_ROOT_PASSWORD interpolated as ${MINIO_ACCESS_KEY:-...}/${MINIO_SECRET_KEY:-...}. Two key namespaces for the same credential.
- **DRIFT-RISK-05** — DRIFT: configs/env/platform.local.env (66 keys, real, contains values) vs platform.local.example.env (25 keys) — example omits 41 keys incl. ANCHOR_PROVIDER, AEGIS_*_REGISTRY overrides, INGRESS_HMAC_*, OTA_PERMIT_SIGNER_PRIVATE_KEY_PATH, AEGIS_BOOTSTRAP_ADMIN_PASSWORD. platform.qbft.local.env (32 keys) vs example (25). Real env files are committed beside examples.
- **DRIFT-RISK-06** — DRIFT: DATABASE_URL defaults differ — cloud-api config default mysql+pymysql://root:root@127.0.0.1:3307/aegisdrive (default password); compose cloud.yml passes aegisdrive_app:...@mysql:3306; start.ps1 sets root:root@127.0.0.1:3307; workers default to empty (fail at startup).
- **DRIFT-RISK-07** — DRIFT: KERI_VERIFIER_URL (cloud-api, default http://127.0.0.1:8600) vs AEGIS_KERI_VERIFIER_URL (gateway-v2 required; compose default http://keri-verifier:8600) — same semantic under different key names.
- **DRIFT-RISK-08** — DRIFT: gateway-v2 AEGIS_GATEWAY_LISTEN_ADDR default 127.0.0.1:8080 vs compose 0.0.0.0:8080; gateway-cpp AEGIS_GATEWAY_PORT default 8200 re-passed by compose; gateway-cpp AEGIS_CLOUD_BASE_URL default http://cloud-api-go:8001 vs compose cloud-api:8000.
- **DRIFT-RISK-09** — DRIFT: console-web VITE_API_BASE_URL default /api/v1 vs qbft-final.yml absolute http://127.0.0.1:8001/api/v1; legacy compose passes VITE_API_BASE (unused); platform-production.yml passes NEXT_PUBLIC_API_BASE_URL (dead key).
- **DRIFT-RISK-10** — DRIFT: ANCHOR_SIGNER_PRIVATE_KEY — cloud-api secret() no default (fail-closed when chain configured); cloud-workers verify-onchain-merkle embeds a hardcoded dev key default in source; start.ps1 sets a dev key.
- **DRIFT-RISK-11** — SECRET FILE PATTERN: cloud-api supports docker-secret NAME_FILE mounts for JWT_SECRET, MINIO_ACCESS_KEY, MINIO_SECRET_KEY, OTA_KEY_WRAP_SECRET, ANCHOR_SIGNER_PRIVATE_KEY, OTA_PERMIT_SIGNER_PRIVATE_KEY (SecretValue in internal/config/config.go); file source wins over env.
- **DRIFT-RISK-12** — AEGIS_DEV_ALLOW_INSECURE_SECRETS=true bypasses the RM2-00A known-insecure-secret startup guard — documented dev escape hatch; risk if set in prod.
- **DRIFT-RISK-13** — gateway-v2 (aegistrust-gateway-go) is fail-closed by design: AEGIS_GATEWAY_DATABASE_PATH, AEGIS_GATEWAY_ID, AEGIS_AUTHORITY_TRUST_ANCHOR, AEGIS_KERI_VERIFIER_URL, AEGIS_VEHICLE_ADAPTER, AEGIS_GATEWAY_KEY_PROVIDER required + validated (Validate() rejects 'none' providers).
- **DRIFT-RISK-14** — cloud-workers contract address resolution chain: AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY env > contracts/contract_addresses.besu.json > configs/chain/contract_addresses.besu.json > compiled const (internal/chain/abi.go ResolveContractAddress).
- **DRIFT-RISK-15** — cloud-api config-file loads: CONTRACT_ADDRESSES_PATH (besu.LoadContractAddresses tries CWD, /app/configs/chain/..., configs/chain/...) and DEPLOYMENT_MANIFEST_PATH (besu.LoadDeploymentManifest) with fail-closed chain-identity check when AEGIS_REQUIRE_CHAIN_MANIFEST=true.
- **DRIFT-RISK-16** — No viper / kelseyhightower-envconfig / godotenv / caarlos0-env found in any audited Go service — all config is plain os.Getenv/LookupEnv + hand-rolled helpers (getEnv/getEnvInt/getEnvInt64/getEnvBool/firstNonEmptyEnv/getenvAny/env_or/envOr) plus flag in cmd tools.
- **DRIFT-RISK-17** — Compose interpolation vars (consumed by compose itself, not app env): AEGIS_IMAGE_TAG, AEGIS_GATEWAY_ID, AEGIS_AUTHORITY_TRUST_ANCHOR, AEGIS_KERI_VERIFIER_URL, AEGIS_VEHICLE_ADAPTER, AEGIS_GATEWAY_KEY_PROVIDER, AEGIS_CLOUD_BASE_URL, KERI_GO_DSN, MINIO_ACCESS_KEY, MINIO_SECRET_KEY, MYSQL_USER, MYSQL_PASSWORD, AEGIS_CHAIN_ID, AEGIS_PROFILE, ANCHOR_PROVIDER, ANCHOR_SIGNER_ADDRESS, ANCHOR_SIGNER_PRIVATE_KEY, EVIDENCE_ANCHOR_CONTRACT, JWT_SECRET, AEGIS_BOOTSTRAP_ADMIN_PASSWORD, CONSOLE_WEB_URL, OTA_KEY_WRAP_SECRET, MINIO_BUCKET, MYSQL_DATABASE, MYSQL_ROOT_PASSWORD.
- **DRIFT-RISK-18** — cloud-api flags: smoke_governance -besu/-signer-key/-config; evidence-submit-tool -resume-key. cloud-workers flags: deploy_all/deploy_all_15/deploy_anchor_registry -besu/-signer-key/-artifacts-dir/-output-dir; p07-revoke-demo -besu/-signer-key/-contract/-dsn/-grant-id. aegistrust gwv2-live-e2e flags: -permit-signer-key/-gateway-url/-actor-aid/-domain/-action/-resource/-vehicle-id/-gateway-id (TEST-ONLY).
- **DRIFT-RISK-19** — scripts/acceptance/start.ps1 SETS (not reads): DATABASE_URL, JWT_SECRET, BESU_RPC_URL, CHAIN_ID, ANCHOR_SIGNER_PRIVATE_KEY, SERVER_PORT, MINIO_ENDPOINT, MINIO_ACCESS_KEY, MINIO_SECRET_KEY, MINIO_BUCKET, AEGIS_BOOTSTRAP_ADMIN_PASSWORD, ENVIRONMENT. scripts/entrypoints/* contain no env config reads (only echo color vars).
- **DRIFT-RISK-20** — docker-compose.aegisdrive-final.yml passes WORKER_NAME + per-worker knobs to 10 cloud-*-worker services and uses env_file configs/env/platform.local.env for cloud-api; qbft-final.yml passes GATEWAY_URL/SIGNAL_HUB_URL/VEHICLE_TWIN_URL/CONSOLE_WEB_URL to cloud-api matching runtime.go getenvAny keys.
- **DRIFT-RISK-21** — KERI_GO_DSN (keri-verifier-go) is a required MySQL DSN containing credentials; compose default passes an rm2 test user — production must override (fatal if empty).

## 4. Secret items appendix

Every inventory item with `SECRET=true` (**35** keys). Values are redacted — the VALUE column is `[REDACTED]` for every row; only the key name and its current runtime source are listed.

| KEY NAME | SERVICE | VALUE | CURRENT RUNTIME SOURCE |
| --- | --- | --- | --- |
| DATABASE_URL | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| MINIO_ACCESS_KEY | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| MINIO_SECRET_KEY | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| OTA_KEY_WRAP_SECRET | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| JWT_SECRET | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| ANCHOR_SIGNER_PRIVATE_KEY | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| OTA_PERMIT_SIGNER_PRIVATE_KEY | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| JWT_SECRET_FILE | cloud-api | [REDACTED] | env (mounted secret file) |
| MINIO_ACCESS_KEY_FILE | cloud-api | [REDACTED] | env (mounted secret file) |
| MINIO_SECRET_KEY_FILE | cloud-api | [REDACTED] | env (mounted secret file) |
| OTA_KEY_WRAP_SECRET_FILE | cloud-api | [REDACTED] | env (mounted secret file) |
| ANCHOR_SIGNER_PRIVATE_KEY_FILE | cloud-api | [REDACTED] | env (mounted secret file) |
| OTA_PERMIT_SIGNER_PRIVATE_KEY_FILE | cloud-api | [REDACTED] | env (mounted secret file) |
| AEGIS_BOOTSTRAP_ADMIN_PASSWORD | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| ADMIN_BOOTSTRAP_PASSWORD | cloud-api | [REDACTED] | env (shell) / docker compose env_file configs/env/platform.local.env |
| AEGIS_ADMIN_PASSWORD | cloud-api (tools) | [REDACTED] | env (shell) |
| CHAIN_PRIVATE_KEY | cloud-api (tools) | [REDACTED] | env (shell) |
| BESU_PRIVATE_KEY | cloud-api (tools) | [REDACTED] | env (shell) |
| -signer-key (flag) | cloud-api (tools) | [REDACTED] | flag (CLI) |
| DATABASE_URL | cloud-workers | [REDACTED] | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) |
| ANCHOR_SIGNER_PRIVATE_KEY | cloud-workers | [REDACTED] | env (shell) / docker compose environment (aegisdrive-final.yml cloud-*-worker) |
| KERI_GO_DSN | cloud-workers (keri-verifier) | [REDACTED] | env (docker compose keri-verifier) |
| MYSQL_DSN | cloud-workers (tools) | [REDACTED] | env (shell) |
| -signer-key (flag) | cloud-workers (deploy tools) | [REDACTED] | flag (CLI) |
| AEGIS_GATEWAY_EXECUTION_SIGNER_PRIVATE_KEY_PATH | gateway-v2 | [REDACTED] | env (shell) / docker compose gateway-v2 (aegisdrive-final.yml) |
| AEGIS_GATEWAY_PRIVATE_KEY_PATH | gateway-cpp | [REDACTED] | env (shell) / docker compose gateway-cpp |
| AEGIS_GATEWAY_ENROLLMENT_TOKEN | gateway-cpp | [REDACTED] | env (shell) / docker compose gateway-cpp |
| INGRESS_HMAC_SECRET | gateway-cpp | [REDACTED] | env (shell) / docker compose gateway-cpp |
| MYSQL_ROOT_PASSWORD | mysql (infra) | [REDACTED] | env (docker compose service environment) |
| MYSQL_PASSWORD | mysql (infra) | [REDACTED] | env (docker compose service environment) |
| MINIO_ROOT_USER | minio (infra) | [REDACTED] | env (docker compose service environment) |
| MINIO_ROOT_PASSWORD | minio (infra) | [REDACTED] | env (docker compose service environment) |
| OTA_PERMIT_SIGNER_PRIVATE_KEY_PATH | legacy (env file) | [REDACTED] | env (env_file platform.local.env) |
| AEGIS_OTA_PERMIT_SIGNER_PRIVATE_KEY_PATH | legacy (env file) | [REDACTED] | env (env_file platform.local.env) |
| GWV2_EXEC_RESULT_SIGNER_PRIVATE_KEY_PATH | legacy (env file) | [REDACTED] | env (env_file platform.local.env) |

---

## 5. Footer

- Generated for **Runtime Deployment V1** (task AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1, Phase-1 deployment asset inventory).
- Live runtime source facts recorded **2026-08-16**: the live cloud-api runs from a separate worktree with env sourced from shell history — **RUNTIME-CONFIG-01**.
