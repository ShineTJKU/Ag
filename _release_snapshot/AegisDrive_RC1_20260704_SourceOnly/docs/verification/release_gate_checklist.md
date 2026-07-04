# Release Gate Checklist

> Authoritative pre-release gate for AegisDrive RC1. Every command below MUST be run; any blocking failure means NO release.
> Status: ACTIVE. Git metadata is BROKEN → see §5 for the snapshot-only deliverable.

## 1. Mandatory Commands (Must-Run, Cannot Skip)

| Phase | Command | Blocks release on fail? |
|-------|---------|-------------------------|
| Python (pytest) | `python -m pytest tests packages apps -q` | YES |
| Gateway identity (C++) | `.\apps\gateway-cpp\build\aegisdrive_gateway_identity_tests.exe` | YES |
| C++ build + all test exes | C++ build step + every `*_tests.exe` produced under `apps\gateway-cpp\build\` | YES |
| C++ check | `powershell -ExecutionPolicy Bypass -File .\scripts\aegis-cpp-check.ps1` | YES |
| verify_full | `powershell -ExecutionPolicy Bypass -File .\verify_full.ps1` | YES |
| OTA E2E | `python verify_ota_e2e.py` | YES |
| Live ingress | `powershell -ExecutionPolicy Bypass -File .\scripts\test_high_concurrency_ingress.ps1 -AutoEnrollFixture` | YES |
| Go (cloud-api-go) | `go test -buildvcs=false ./...` + `go vet ./...` + `go build ./...` | YES |
| Go (cloud-workers-go) | `go test -buildvcs=false ./...` + `go vet ./...` + `go build ./...` | YES |
| Go (vehicle-ingress-go) | `go test -buildvcs=false ./...` + `go vet ./...` + `go build ./...` | YES |
| Frontend | `npm ci && npm run typecheck && npm run build && npm test -- --run` | YES |
| Contracts | `cd contracts && npm ci && npm run compile && npm run test:compile` | YES (or `BLOCKED_BY_DEPENDENCY_INSTALL` if `npm ci` fails due to network — documented as a non-release-gate) |
| Docker final (config) | `docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --quiet` | YES |
| Docker final (up + ps + logs) | `docker compose -f infra/docker/docker-compose.aegisdrive-final.yml up -d` then `docker compose ps` then `docker compose logs --tail=200` | YES |
| Snapshot (secrets + missing) | snapshot script: no secrets present, `missing=0` | YES |

### 1.1 Notes on the Contracts phase

The Contracts phase is a release gate unless dependency installation fails purely due to network (`npm ci` cannot reach the registry). In that case the run is recorded as `BLOCKED_BY_DEPENDENCY_INSTALL` and treated as a non-release-gate (infra-only) blocker. The compiled contract artifacts and `npm run compile` / `npm run test:compile` MUST still succeed when dependencies are available.

## 2. Failures That Block Release

ANY of the following means NO release. No override, no "we'll fix it post-release".

- P0 pytest failures > 0.
- C++ identity test (`aegisdrive_gateway_identity_tests.exe`) fails.
- `verify_full.ps1` exits non-zero (any of its 6 steps fails).
- OTA E2E (`verify_ota_e2e.py`) exits non-zero.
- Live ingress (`test_high_concurrency_ingress.ps1 -AutoEnrollFixture`) exits non-zero — any of the 5 test cases fails:
  1. valid envelope accepted
  2. duplicate nonce rejected
  3. invalid signature rejected
  4. sequence regression rejected
  5. unregistered gateway rejected
- Go `test` / `vet` / `build` failure in any of the three modules (cloud-api-go, cloud-workers-go, vehicle-ingress-go).
- Frontend `typecheck`, `build`, or `test` failure.
- Docker compose `config --quiet` returns non-zero (invalid compose file).
- Docker final stack fails to start, `docker compose ps` shows an unexpected exited/unhealthy core service, or core service logs contain any of:
  - `panic`
  - `fatal`
  - `SQL unknown column`
  - `"expected N arguments got M"` (SQL parameter count mismatch)
  - `connection refused`
  - `PROFILE_FINGERPRINT_MISMATCH`
  - evidence 401 (auth failure on evidence ingest)
  - governance/audit 405 (method not allowed on governance/audit endpoints)
  - `tx failed` (blockchain transaction failure)
  - `degraded` (service entered degraded mode)
  - `missing env` (missing required environment variable)
  - `table not exists` recurring (schema migration failure)

## 3. Command PLANNED — Acceptable Conditions

The Command worker (audit items AUD-09 / AUD-10 / AUD-11) is PLANNED. It is NOT part of the default release stack.

- The Command worker is NOT required to be running in the default compose stack.
- `docker compose ps` missing `cloud-command-worker` is NOT a failure — it is isolated under the `planned-command` profile and is not started by default.
- The Command worker MUST NOT be reported as `PASS` anywhere in the release gate output. The only acceptable status for it is `PLANNED`.
- If `cloud-command-worker` logs show `cloud_commands table doesn't exist` while running under the default compose, that is a BUG (now fixed by profile isolation — the worker no longer starts by default). Under the `planned-command` profile, that table is expected to exist; if it does not, the profile start itself is failing and that is a Command-worker development issue, NOT a release gate failure.
- To start the Command worker for development only:
  ```
  docker compose --profile planned-command up -d cloud-command-worker
  ```

## 4. High Concurrency — Code PASS vs Capacity Stress Test

These two are DIFFERENT. Do NOT confuse them.

### 4.1 Code refactor = PASS

- High-concurrency code refactor status: **PASS**.
- Evidence: `go test` passes for cloud-api-go / cloud-workers-go / vehicle-ingress-go.
- Implementation present:
  - `FOR UPDATE SKIP LOCKED` (row-level concurrent dequeue without contention).
  - Redis connection pool.
  - Distributed state stores (no in-process state for cross-instance data).
- Meaning: the code is correct; the concurrency primitives are in place; unit/integration tests pass.

### 4.2 Capacity stress test = READY_FOR_LOADTEST

- Real capacity stress test status: **READY_FOR_LOADTEST**.
- The 100 / 500 / 1000-gateway load tests have NOT yet been run.
- Meaning: the test harness and fixtures are ready, but the actual load numbers have not been collected.

### 4.3 Forbidden

- Writing "capacity PASS" without running the 100 / 500 / 1000-gateway tests is FORBIDDEN.
- Writing "high concurrency PASS" to imply capacity PASS is FORBIDDEN. Always qualify: code PASS vs capacity READY_FOR_LOADTEST.
- Promoting the stress test to PASS on the basis of the code refactor PASS alone is FORBIDDEN.

## 5. Git BROKEN → Release Tag BLOCKED

- Git metadata in the current workspace is BROKEN (corrupted `.git`).
- A release tag (e.g. `AegisDrive_RC1_YYYYMMDD`) CANNOT be created in this workspace — `git tag` will fail.
- A clean snapshot (`AegisDrive_RC1_YYYYMMDD_SourceOnly`) IS available as a temporary deliverable.
- The clean snapshot is NOT a Git release — it is a source-only archive with `MANIFEST.txt` and `SHA256SUMS.txt`. See `docs/release/release_snapshot_plan.md`.
- Recovery plan (canonical release path):
  1. Re-clone the original AegisDrive repository from its remote (remote URL obtained from the user or CI config; do NOT `git init` a fake repo).
  2. Copy the clean snapshot into the fresh clone.
  3. Run `diff -r fresh_clone aegisdrive_snapshot` to identify every change.
  4. Create a release branch: `git checkout -b release/rc1`.
  5. Commit the fixes with conventional commit messages.
  6. Tag: `git tag -a AegisDrive_RC1_YYYYMMDD -m "Release Candidate 1"`.
  7. Push the branch and tag to the remote.

## 6. AUD Status (Must Maintain)

- AUD-01 through AUD-16: **CLOSED 13 / PARTIAL 0 / PLANNED 3**.
- The three PLANNED items are the Command worker items:
  - AUD-09 — PLANNED
  - AUD-10 — PLANNED
  - AUD-11 — PLANNED
- The Command worker items MUST NEVER be reported as PASS. Their only acceptable status is PLANNED.
- Any release-gate report that shows AUD-09/10/11 as PASS or CLOSED is invalid and must be corrected before release.
