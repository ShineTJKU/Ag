# AegisDrive Project Management

Last updated: 2026-08-09

This folder is the project-control layer for AegisDrive. It turns engineering
reports, release gates, repository cleanup, and open risks into one manageable
set of operating documents.

## Core Documents

| Document | Purpose |
|----------|---------|
| `STATUS.md` | Current project state, release readiness, blockers, and operating rules. |
| `ROADMAP.md` | Milestones from stabilization to RC1 release. |
| `BACKLOG.md` | Prioritized work items with owners, evidence, and exit criteria. |
| `RISK_REGISTER.md` | Active project risks and mitigation plans. |
| `DECISION_LOG.md` | Architecture and project-management decisions that should not be rediscovered. |
| `gateway-v2/` | AegisTrust Gateway V2 子项目章程、范围、WBS、RTM、门禁、RAID 与状态。 |

## Weekly Operating Loop

1. Update `STATUS.md` first.
2. Close or re-rank items in `BACKLOG.md`.
3. Review all high and critical risks in `RISK_REGISTER.md`.
4. Add decisions to `DECISION_LOG.md` when a direction becomes binding.
5. Run the applicable release-gate commands from
   `docs/verification/release_gate_checklist.md` before changing release status.

## Ground Rules

- Do not call a release ready unless every blocking gate has current evidence.
- Do not report capacity stress as PASS until the 100 / 500 / 1000 gateway runs
  have completed and the result files are linked.
- Do not treat archived evidence as current evidence unless the run date and
  commit/snapshot identity are explicit.
- Do not continue adding root-level reports, screenshots, test JSON, or one-off
  scripts. Use the placement guide in `docs/PROJECT_STRUCTURE.md`.
