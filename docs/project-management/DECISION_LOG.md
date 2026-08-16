# AegisDrive Decision Log

Last updated: 2026-08-16

Use this file for decisions that affect release scope, architecture, repository
organization, or project reporting.

| ID | Date | Decision | Context | Consequence |
|----|------|----------|---------|-------------|
| D-001 | 2026-07-13 | Use `docs/project-management/` as the project-control source. | Status, risks, backlog, and roadmap were spread across reports and ad hoc notes. | Project management updates should happen here first. |
| D-002 | 2026-07-13 | Keep root-level files limited to entry docs, manifests, lock files, env examples, and workspace config. | The root had accumulated reports, scripts, screenshots, temp files, and archives. | New one-off outputs should go to `artifacts/`, `archive/`, `references/`, or `scripts/verification/`. |
| D-003 | 2026-07-13 | Treat capacity as `READY_FOR_LOADTEST` until actual 100/500/1000 gateway evidence exists. | Release checklist distinguishes high-concurrency code readiness from capacity validation. | Release notes must not claim capacity PASS without load-test evidence. |
| D-004 | 2026-07-13 | Keep AUD-09, AUD-10, and AUD-11 as PLANNED for RC1 reporting. | Command worker is isolated under a planned profile and not part of the default release stack. | Status and release docs that mark these items PASS/CLOSED must be corrected. |
| D-005 | 2026-07-13 | Do not delete or restore mass-changed paths until the Git delta is classified. | Current working tree contains thousands of deletions and many additions. | Repository hygiene must proceed through inventory and review, not blind cleanup. |
| D-006 | 2026-08-06 | Adopt the six-layer governance framework (baseline / status / change / task / evidence / gates). | Multi-agent development needs fixed boundaries, closed task packages, and replayable acceptance. | New authoritative rules live under `docs/governance/`; agents must read them first (AGENTS.md). |
| D-007 | 2026-08-06 | Track capability progress in machine-readable files, not prose. | `IMPLEMENTED` was being conflated with acceptance. | `PROJECT.yaml` + `capabilities.yaml` are the single source; 0 capabilities are ACCEPTED until dated evidence exists. |
| D-008 | 2026-08-06 | Put task packages in `tasks/` and acceptance evidence in `evidence/` at the repository root. | Closed task packages and replayable evidence are the unit of agent work. | See `tasks/README.md` and `docs/governance/policies/acceptance-evidence.md`. |
| D-009 | 2026-08-09 | Manage the proposed AegisTrust Gateway V2 as a separate controlled subproject. | The proposed Gateway changes public protocols, data, topology, dependencies, security boundaries, and AAOS presentation. | `docs/project-management/gateway-v2/` is the planning view; CR-004 remains the authorization boundary and TASK-013..020 remain BLOCKED until approved. |
| D-010 | 2026-08-09 | Authorize CR-004 and release Gateway V2 work sequentially. | Product Owner delegated planning and authorization; sequential release preserves evidence gates and prevents approval from being confused with implementation. | GW-AUTH-20260809-001 ratifies TASK-013..020 scope; only TASK-013 is released after base commit freeze. |
| D-011 | 2026-08-15 | Lock KERI-Besu dual-finality PROPOSED baseline (CR-008/ADR-012); KB-01..KB-10 gated by independent pre-audit | Current KERI and Besu trust chains never converge at control-state activation; witness network not distributed; checkpoint bridge has no production caller | Round-1 governance freeze; implementation may not start before pre-audit PASS. |
| D-012 | 2026-08-16 | Freeze Vehicle-Cloud Messaging Architecture V1 (CR-16 AUTHORIZED + ADR-014..017 RATIFIED): HTTP/MQTT dual-channel, SignedEnvelopeV1, unified Authority Engine, Inbox/Outbox, topic namespace v1 | Vehicle-cloud channel is HTTP request-only; command worker PLANNED with no real downstream; no presence/telemetry/real-time notify | M0 docs-only freeze; M1..M7 proceed per milestone task packages (base = M0 commit); HTTP kept with 3-phase migration. |
