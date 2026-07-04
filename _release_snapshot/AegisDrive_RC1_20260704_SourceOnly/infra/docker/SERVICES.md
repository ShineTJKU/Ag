# AegisDrive Services Manifest (AUD-14)

Source of truth: `infra/docker/docker-compose.aegisdrive-final.yml`

This manifest lists every service defined in the final delivery compose file,
split into **final services** (formal delivery, started by default) and
**demo/testbench services** (opt-in via `--profile demo` / `--profile testbench`).

## Profile separation

| Profile | Started by default? | How to launch |
|---------|---------------------|---------------|
| _(none — final)_ | Yes | `docker compose -f infra/docker/docker-compose.aegisdrive-final.yml up -d` |
| `demo` | No | `docker compose -f infra/docker/docker-compose.aegisdrive-final.yml --profile demo up -d` |
| `testbench` | No | `docker compose -f infra/docker/docker-compose.aegisdrive-final.yml --profile testbench up -d` |

> Demo/testbench services (`vehicle-simulator`) are scenario feeders only and
> are NOT part of the core security path. Authoritative security decisions are
> made by the C++ Gateway (`gateway-cpp`) and the Go workers (`cloud-*-worker`).

## Final services (formal delivery)

| # | Service | Container | Image | Host port | Role |
|---|---------|-----------|-------|-----------|------|
| 1 | `console-web` | aegisdrive-console-web | aegisdrive-console-web:latest | 5173 | Frontend console (Vite) |
| 2 | `cloud-api` | aegisdrive-cloud-api | aegisdrive-cloud-api-go:latest | 8000 | Go cloud API backend (REST + health) |
| 3 | `vehicle-ingress` | aegisdrive-vehicle-ingress | aegisdrive-vehicle-ingress:latest | 8010 | Vehicle ingress receiver (HMAC, rate-limited) |
| 4 | `cloud-ota-worker` | aegisdrive-cloud-ota-worker | aegisdrive-cloud-ota-worker:latest | — | OTA result worker (Redis stream → MySQL) |
| 5 | `cloud-evidence-worker` | aegisdrive-cloud-evidence-worker | aegisdrive-cloud-evidence-worker:latest | — | Evidence batch worker |
| 6 | `cloud-anchor-worker` | aegisdrive-cloud-anchor-worker | aegisdrive-cloud-anchor-worker:latest | — | On-chain evidence anchor worker (Besu receipts) |
| 7 | `cloud-evidence-ingest-worker` | aegisdrive-cloud-evidence-ingest-worker | aegisdrive-cloud-evidence-ingest-worker:latest | — | Evidence ingest worker (Redis stream consumer) |
| 8 | `cloud-v2x-worker` | aegisdrive-cloud-v2x-worker | aegisdrive-cloud-v2x-worker:latest | — | V2X decision worker |
| 9 | `cloud-digital-key-worker` | aegisdrive-cloud-digital-key-worker | aegisdrive-cloud-digital-key-worker:latest | — | Digital key lifecycle worker |
| 10 | `cloud-telemetry-worker` | aegisdrive-cloud-telemetry-worker | aegisdrive-cloud-telemetry-worker:latest | — | Telemetry worker (Redis stream consumer) |
| 11 | `cloud-command-worker` | aegisdrive-cloud-command-worker | aegisdrive-cloud-command-worker:latest | — | Command worker |
| 12 | `redis` | aegisdrive-redis | redis:7.4-alpine | 127.0.0.1:6379 | Message bus (appendonly enabled) |
| 13 | `mysql` | aegisdrive-mysql | mysql:8.4 | 127.0.0.1:3307 | Metadata store (utf8mb4) |
| 14 | `minio` | aegisdrive-minio | minio/minio:RELEASE.2025-04-22T22-12-26Z | 127.0.0.1:9000/9001 | Object storage (OTA artifacts) |
| 15 | `besu` | aegisdrive-besu-rpc | hyperledger/besu:24.12.0 | 127.0.0.1:8545 | Hyperledger Besu RPC node (miner-enabled) |
| 16 | `gateway-cpp` | aegisdrive-gateway-cpp | aegisdrive-gateway-cpp:latest | 8200 | C++ edge gateway (identity, OTA, V2X) |

**Count: 16 final services.**

## Demo / testbench services

| # | Service | Container | Image | Host port | Profiles | Role |
|---|---------|-----------|-------|-----------|----------|------|
| 1 | `vehicle-simulator` | aegisdrive-vehicle-simulator | python:3.12-slim | 8400 | `demo`, `testbench` | Scenario feeder for demos/testing; NOT a core security service |

**Count: 1 demo/testbench service.**

> `signal-hub` exists only as a Dockerfile (`infra/docker/Dockerfile.signal-hub`)
> and application source (`apps/signal-hub`); it is NOT defined in the final
> compose file and therefore is not listed as a service here.

## Named volumes

| Volume | Used by | Purpose |
|--------|---------|---------|
| `aegisdrive_mysql_data` | mysql | MySQL data directory |
| `aegisdrive_minio_data` | minio | MinIO object data |
| `aegisdrive_besu_rpc_data` | besu | Besu chain data |
| `aegisdrive_redis_data` | redis | Redis appendonly file |

Bind mounts (NOT Docker volumes, preserved across `down`):
- `configs/chain` → cloud-api (read-only chain config)
- `runtime` → cloud-api (runtime artifacts)
- `reports/GO_FINAL` → cloud-api (read-only reports)
- `runtime/gateway-cpp` → gateway-cpp (gateway identity, OTA, V2X — persists P-256 key + profile)
- `runtime/besu/nodekey.hex` → besu (read-only node key)
- `../..` (repo root) → vehicle-simulator (demo only)

## Image tag status (AUD-14: CLOSED)

AegisDrive-built images use `${AEGIS_IMAGE_TAG:-latest}`. By default this
resolves to `:latest` (local dev), but CI / production rollout MUST set the
`AEGIS_IMAGE_TAG` environment variable to a pinned version tag or git commit
SHA, e.g. `AEGIS_IMAGE_TAG=v1.2.0 docker compose -f ... up -d`.
Third-party images (redis, mysql, minio, besu, python) ARE pinned to explicit
versions.

## Management scripts

Located in `infra/docker/`:

| Script | Default behavior | Safety guard |
|--------|------------------|--------------|
| `up.ps1` | `docker compose up -d` (final services) | Never deletes volumes; demo opt-in via `-Profile` |
| `down.ps1` | `docker compose down` (no `-v`) | Volumes preserved; `-IncludeVolumes` requires confirmation |
| `check.ps1` | `docker compose ps` + health probes | Read-only |
| `reset.ps1` | `docker compose down -v` | Requires explicit `Read-Host` confirmation (`RESET`) |
| `clean.ps1` | Dry-run report only | `-Force` + confirmation required to execute |
| `doctor.ps1` | 7 read-only checks | Read-only; PASS/FAIL/WARN output, exits 1 on FAIL |
