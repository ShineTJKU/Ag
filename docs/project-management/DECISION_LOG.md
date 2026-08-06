# AegisDrive Decision Log

Last updated: 2026-07-13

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
