# AegisDrive Project Structure

This document is the maintenance map for the repository. Keep the root small:
top-level documentation, workspace manifests, environment examples, and a few
well-known entry points only.

## Source Areas

| Path | Purpose |
|------|---------|
| `apps/` | Cloud/control-plane applications and service implementations. |
| `cockpit-runtime/` | Local cockpit, C++ gateway, and simulator runtime bundle. |
| `contracts/` | Solidity contracts, deployment scripts, ABI/artifact outputs, and contract tests. |
| `packages/` | Shared libraries, reference implementations, and golden-test sources. |
| `src/` | Root Python package metadata/source used by repository-level tooling. |
| `tests/` | Repository-level Python tests that cut across packages or apps. |
| `hardware/` | Hardware-facing notes, interface contracts, and device integration material. |

## Operations And Infrastructure

| Path | Purpose |
|------|---------|
| `configs/` | Local and environment configuration templates. Secrets stay out of Git. |
| `infra/` | Docker, Kubernetes, Besu, nginx, and deployment infrastructure. |
| `scripts/` | Build, run, verification, packaging, and operational scripts. |
| `scripts/entrypoints/` | User-facing start/stop/status wrappers. |
| `scripts/verification/` | Verification scripts that were moved out of the repository root. |
| `tools/` | Developer utilities that are not normal runtime entry points. |

## Documentation And Design

| Path | Purpose |
|------|---------|
| `docs/architecture/` | Runtime boundaries, protocol contracts, and system architecture. |
| `docs/api/` | API-facing documentation and generated API notes. |
| `docs/audit/` | Security and engineering audit records. |
| `docs/baseline/` | Controlled baseline index: authoritative sources and product boundary. Change only via CR. |
| `docs/governance/` | Multi-agent governance: policies, change requests, decisions (ADR), audits. |
| `docs/deployment/` | Deployment and release setup notes. |
| `docs/design/` | Product, UI, and workflow design documentation. |
| `docs/reports/` | Current engineering reports and acceptance summaries. |
| `docs/reports/root-archive/` | Historical reports that previously lived at repository root. |
| `docs/project-management/` | Status, roadmap, backlog, risk register, decisions, and review checklist. |
| `design/` | Static design prototypes and visual design exports. |

## Agent Workflow Layers

| Path | Purpose |
|------|---------|
| `tasks/` | Closed task packages: `authorized/`, `active/`, `blocked/`, `completed/`, `templates/`. Agents only work inside an authorized task package. |
| `evidence/` | Acceptance evidence: `current/` (unarchived runs) and `archive/` (immutable). See `docs/governance/policies/acceptance-evidence.md`. |

## Generated, Local, And Historical Material

| Path | Purpose |
|------|---------|
| `artifacts/` | Generated build output, screenshots, test reports, and other local evidence. |
| `runtime/` | Local runtime state. This should stay disposable. |
| `logs/` | Local logs. This should stay disposable. |
| `archive/` | Historical backups, snapshots, and release snapshots retained for traceability. |
| `references/` | Third-party or visual reference material used for comparison, not runtime source. |
| `third_party/` | Vendored source subsets with license, source, and modification notes. |

## Placement Rules

- New production services go under `apps/`.
- New shared code goes under `packages/` unless it belongs to one app only.
- New one-off validation scripts go under `scripts/verification/` or
  `scripts/test_only/`, not the repository root.
- New screenshots, logs, temporary JSON, generated reports, and packaged output
  go under `artifacts/`.
- New historical backups or large source snapshots go under `archive/`.
- New visual or upstream UI references go under `references/`.
- New task packages go under `tasks/` (authorized/active/blocked/completed).
- New acceptance evidence goes under `evidence/` per the evidence policy.
- Root-level files should be limited to README/runbook files, manifests, lock
  files, environment examples, workspace configuration, `AGENTS.md`, and
  `INDEX.md`.

## Current Root Exceptions

- `1.bin` is retained as a root binary artifact for now. If it is not required by
  an active workflow, move it to `archive/backups/root-archive/`.
- `ota_signing_debug.log` is a local debug log and can be moved to
  `artifacts/logs/` or removed after the related investigation is complete.
