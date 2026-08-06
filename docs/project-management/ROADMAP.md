# AegisDrive Roadmap

Last updated: 2026-08-06

## Gate Model (G0–G4)

里程碑按门禁组织。Gate 的进入/退出条件定义在 `PROJECT.yaml`（gates 段）。

```text
G0 治理基线建立   → G1 现状与工作树收敛 → G2 核心信任链验证
                 → G3 业务闭环验证      → G4 系统级场景与发布验收
```

- G0：CR-002 APPLIED + `tools/governance/` 验证器 PASS
- G1：脏工作树分类完成、无 unknown-origin 变更、能力清单逐项核查
- G2：波次 1 能力 VALIDATED、链上回执验证、无 fallback 绕过
- G3：波次 2 能力 VALIDATED、业务工作流端到端通过
- G4：release gate 证据 dated、RC1 候选

未通过 Gate 不进入下一批大规模功能开发。

## Milestone M0: Project Control Baseline

Goal: Make the project manageable before more engineering changes land.

Target outcome:
- Project-management folder exists and is used as the operating source.
- Repository placement rules are documented.
- Current blockers, risks, and backlog are visible.

Exit criteria:
- `docs/project-management/STATUS.md` is current.
- `docs/project-management/BACKLOG.md` has prioritized work.
- `docs/project-management/RISK_REGISTER.md` lists high-risk items.
- Root clutter policy is linked from README.

## Milestone M1: Repository Hygiene Freeze

Goal: Convert the current large working-tree delta into a reviewed, intentional
state.

Exit criteria:
- All deleted tracked paths are classified.
- All untracked replacements are classified.
- Local-only tool/runtime state is ignored.
- Large binaries, screenshots, logs, and generated reports are under
  `archive/` or `artifacts/`.
- A reviewer can inspect the remaining diff by domain.

## Milestone M2: Gate Evidence Refresh

Goal: Refresh release evidence from the current workspace or a clean clone.

Exit criteria:
- Every mandatory command in `docs/verification/release_gate_checklist.md` has a
  dated result.
- Failures are linked to backlog items.
- Network/dependency blockers are separated from product blockers.
- The release status is updated only after evidence exists.

## Milestone M3: Capacity Validation

Goal: Replace READY_FOR_LOADTEST with real capacity evidence.

Exit criteria:
- 100 gateway run completed and archived.
- 500 gateway run completed and archived.
- 1000 gateway run completed or explicitly capped with a documented limit.
- Metrics include throughput, error rate, p95/p99 latency, CPU/memory, and
  service logs.

## Milestone M4: RC1 Candidate

Goal: Produce a release candidate from a controlled repository state.

Exit criteria:
- Repository hygiene freeze is complete.
- Blocking release gates pass.
- Planned Command worker items remain marked PLANNED.
- RC package has manifest and checksums.
- Release notes include known limitations and evidence links.

## Milestone M5: Post-RC Hardening

Goal: Move planned and non-blocking items into the next cycle.

Candidate scope:
- Command worker AUD-09/AUD-10/AUD-11 implementation.
- Broader hardware-in-loop validation.
- Long-running soak tests.
- Deployment automation hardening.
- Documentation consolidation and stale report pruning.
