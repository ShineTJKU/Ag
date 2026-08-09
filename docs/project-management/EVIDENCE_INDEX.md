# AegisDrive Evidence Index

Last updated: 2026-08-09

This file is the single place to link current release evidence. Do not mark a
gate PASS unless the evidence is linked here or in a directly referenced report.

## Evidence Repository

Machine-readable acceptance evidence now lives in `evidence/` at the repository
root (`evidence/current/<TASK-ID>/<timestamp>/`), per
`docs/governance/policies/acceptance-evidence.md`. This file remains the
human-readable index of current gate evidence.

## Release Gate Evidence

| Gate | Status | Evidence Path | Date | Notes |
|------|--------|---------------|------|-------|
| Python pytest | UNKNOWN | TBD | TBD | Run `python -m pytest tests packages apps -q`. |
| C++ gateway identity tests | UNKNOWN | TBD | TBD | Run gateway identity test executable from current build output. |
| C++ build and test executables | UNKNOWN | TBD | TBD | Build and run all generated `*_tests.exe`. |
| C++ check | UNKNOWN | TBD | TBD | Run `scripts/aegis-cpp-check.ps1`. |
| Full verification | UNKNOWN | TBD | TBD | Run active `verify_full.ps1` path or archived equivalent if checklist is updated. |
| OTA E2E | UNKNOWN | TBD | TBD | Run active OTA E2E path and archive log. |
| Live ingress | UNKNOWN | TBD | TBD | Run `scripts/test_high_concurrency_ingress.ps1 -AutoEnrollFixture`. |
| Go cloud-api-go | UNKNOWN | TBD | TBD | `go test`, `go vet`, `go build`. |
| Go cloud-workers-go | UNKNOWN | TBD | TBD | `go test`, `go vet`, `go build`. |
| Go vehicle-ingress-go | UNKNOWN | TBD | TBD | `go test`, `go vet`, `go build`. |
| Frontend | UNKNOWN | TBD | TBD | `npm ci`, typecheck, build, tests. |
| Contracts | UNKNOWN | TBD | TBD | `npm ci`, compile, test compile. |
| Docker final config | UNKNOWN | TBD | TBD | Compose config quiet check. |
| Docker final startup/logs | UNKNOWN | TBD | TBD | Compose up/ps/log scan. |
| Snapshot secrets/missing check | UNKNOWN | TBD | TBD | Snapshot script output. |

## Governance Evidence

| Gate | Status | Evidence Path | Date | Notes |
|------|--------|---------------|------|-------|
| Gateway V2 CR-004 authorization | PASS | `evidence/current/TASK-022-GATEWAY-V2-AUTHORIZATION/20260809T150844Z/` | 2026-08-09 | Governance-only PASS; no product implementation or product acceptance claim. |
| Gateway V2 AAOS build gate (TASK-019) | PASS | `evidence/current/TASK-019-GATEWAY-V2-AAOS/20260809T183340Z/` | 2026-08-10 | Gradle 8.9 wrapper; presentation tests, lint and assembleDebug exit 0. Runtime AVD/VHAL evidence remains external pending. |
| Gateway V2 system audit update (TASK-020) | BLOCKED | `evidence/current/TASK-020-GATEWAY-V2-CUTOVER/20260809T183340Z/` | 2026-08-10 | AAOS build, Go tests and compose config pass; Docker build is closed by TASK-023; live E2E, emulator/VHAL and performance remain open. |
| Gateway V2 image build integrity (TASK-023) | PASS | `evidence/current/TASK-023-GATEWAY-V2-IMAGE-BUILD/20260809T190000Z/` | 2026-08-10 | Corrected verified go.sum entry; narrow contexts and non-root image build pass with normal checksum verification. |

## Current Report Candidates

These reports may contain useful historical or recent evidence, but they should
not be treated as current release evidence until the exact run date and source
state are confirmed.

| Report | Topic |
|--------|-------|
| `docs/reports/FINAL_ACCEPTANCE_FREEZE_REPORT.md` | Final acceptance freeze summary. |
| `docs/reports/final_engineering_closure_report.md` | Engineering closure summary. |
| `docs/reports/release_gate_final_fix_report.md` | Release-gate fix report. |
| `docs/reports/high_concurrency_refactor_validation.md` | High-concurrency refactor validation. |
| `docs/reports/frontend_business_workflow_refactor_report.md` | Frontend workflow refactor. |
| `docs/reports/business_state_machine_completion_report.md` | Business state-machine completion. |
| `docs/reports/ops_backend_aggregation_report.md` | Ops backend aggregation. |
| `docs/reports/evidence_merkle_full_migration_report.md` | Evidence Merkle migration. |
| `docs/reports/console_redesign_ops_acceptance_report.md` | Console redesign acceptance. |
| `docs/reports/ota_real_flow_validation.md` | OTA real-flow validation. |

## Evidence Storage Rules

- Logs go under `artifacts/logs/`.
- Screenshots go under `artifacts/reports/screenshots/`.
- Test-run reports go under `artifacts/reports/test-runs/`.
- Release snapshots and large source archives go under `archive/`.
- Historical root evidence remains under `docs/reports/root-archive/` unless a
  current release checklist explicitly references it.
