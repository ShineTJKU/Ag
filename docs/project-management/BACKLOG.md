# AegisDrive Backlog

Last updated: 2026-08-09

Priority scale:
- P0: blocks release or project control.
- P1: needed for RC confidence.
- P2: important after RC or for maintainability.

Status values:
- TODO, IN_PROGRESS, BLOCKED, DONE, DEFERRED.

Closed task packages live in `tasks/` (authorized/active/blocked/completed);
this backlog is the planning view over those packages.

## P0

| ID | Title | Status | Owner | Evidence / Source | Exit Criteria |
|----|-------|--------|-------|-------------------|---------------|
| PM-001 | Classify the huge Git working-tree delta | DONE | TBD | `git status` shows thousands of deleted tracked files and many modified/untracked paths. | Inventory groups are marked keep/archive/ignore/restore; no unexplained mass deletion remains. Task: TASK-002-HYGIENE-S1（分类完成，矩阵在 evidence/；处置执行转入 TASK-004/005/006/012）。 |
| PM-002 | Refresh release-gate evidence | IN_PROGRESS | TBD | `docs/verification/release_gate_checklist.md` | Every mandatory command has a dated PASS/FAIL/BLOCKED record. Task: TASK-003-GATES-S1（治理门禁已建，release 门禁执行待排）。 |
| PM-003 | Resolve release branch/tag path | TODO | TBD | Release checklist §5 says release tag is blocked by Git metadata/snapshot path. | Clean clone or controlled repo path exists; release branch/tag procedure is executable. |
| PM-004 | Run capacity load tests | TODO | TBD | Release checklist says capacity is READY_FOR_LOADTEST, not PASS. | 100/500/1000 gateway results are archived and summarized. |
| PM-005 | Keep AUD-09/10/11 reporting accurate | TODO | TBD | Release checklist §6 | Command worker items remain PLANNED in all release/status docs. |
| PM-006 | Governance framework rollout | DONE | TBD | CR-002 + audit report | Baseline/governance/tasks/evidence layers exist; PROJECT.yaml and capabilities.yaml live. Task: TASK-001-GOVFRAMEWORK. |
| PM-007 | Gateway V2 project planning and authorization | DONE | Planner / Product Owner | CR-004, TASK-021, GW-AUTH-20260809-001 | Planning package established; CR-004 authorized; TASK-013 released separately after base commit freeze. |

## P1

| ID | Title | Status | Owner | Evidence / Source | Exit Criteria |
|----|-------|--------|-------|-------------------|---------------|
| PM-101 | Produce release evidence index | TODO | TBD | Current reports are spread across `docs/reports/` and archives. | One index links current gate logs, reports, screenshots, and package manifests. |
| PM-102 | Validate frontend contract closure | TODO | TBD | Frontend/business workflow reports exist. | `npm run typecheck`, `npm run build`, and test run results are current and linked. |
| PM-103 | Validate Go service closure | TODO | TBD | Go apps exist under `apps/`. | `go test`, `go vet`, and `go build` results for each module are current and linked. |
| PM-104 | Validate contracts closure | TODO | TBD | `contracts/` workspace exists. | `npm ci`, compile, and test compile status is recorded. |
| PM-105 | Validate Docker final compose | TODO | TBD | Release gate mandates final compose config/up/log review. | Compose config passes; stack starts; logs have no blocking signatures. |
| PM-106 | Review root exceptions | TODO | TBD | `docs/PROJECT_STRUCTURE.md` lists `1.bin` and `ota_signing_debug.log`. | Each exception is archived, ignored, or documented as required. |

## P2

| ID | Title | Status | Owner | Evidence / Source | Exit Criteria |
|----|-------|--------|-------|-------------------|---------------|
| PM-201 | Consolidate stale reports | TODO | TBD | Many historical reports exist. | Current reports are indexed; stale reports are moved under archive with README notes. |
| PM-202 | Add issue template for release-gate failures | TODO | TBD | Manual tracking is currently document-based. | Template captures command, environment, log path, owner, and resolution. |
| PM-203 | Add weekly project review checklist | TODO | TBD | Project-management loop exists. | Checklist is used to update status, risks, and backlog. |
| PM-204 | Document package reproducibility | TODO | TBD | Packaging scripts exist in `scripts/`. | Package command, inputs, outputs, manifest, and checksum process are documented. |

## Done

| ID | Title | Completed | Evidence |
|----|-------|-----------|----------|
| PM-000 | Create project-management control folder | 2026-07-13 | `docs/project-management/` |
| PM-006 | Governance framework rollout | 2026-08-06 | CR-002、`docs/governance/`、`tasks/`、`evidence/`、`docs/audit/2026-08-06_governance_framework_audit.md` |
| PM-007 | Gateway V2 project planning and authorization | 2026-08-09 | CR-004、`docs/project-management/gateway-v2/`、GW-AUTH-20260809-001 |
