# AegisDrive KERI–Besu 双最终性控制平面 — 文档索引

| 字段 | 值 |
|------|-----|
| 创建日期 | 2026-08-15 |
| 分支 | feature/rm2-01b-keri-go |
| HEAD | 17264f885c343d0b73ab6f065db6cc3e189036d5 |
| 关联 CR | CR-008（SUBMITTED，待授权） |
| 关联 ADR | ADR-012（PROPOSED） |
| 关联审计台账 | docs/audit/AUDIT_KERI_WITNESS_LEDGER.md（DRAFTED） |

本目录承载 AegisDrive KERI–Besu 双最终性控制平面的**目标基线**。四份文档全部为
**PROPOSED**（NOT IMPLEMENTED），任何内容在 CR-008 授权 + 独立 pre-audit PASS 之前
不得进入实现（见 AD-KB-PLAN-001 §2 与 DECISION_LOG D-011）。

## 文档索引

| AD-KB ID | 标题 | 状态 | 路径 |
|----------|------|------|------|
| AD-KB-ARCH-001 | KERI–Besu 双最终性控制平面设计文档（架构） | PROPOSED BASELINE — NOT IMPLEMENTED | `docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md` |
| AD-KB-SEC-001 | KERI–Besu 密码学与安全规范（MUST/MUST NOT） | PROPOSED NORMATIVE SPECIFICATION | `docs/keri-besu/02_AEGISDRIVE_KERI_BESU_SECURITY_SPEC.md` |
| AD-KB-PLAN-001 | KERI–Besu 改造任务规划与 Agent 工作流 | PROPOSED EXECUTION PLAN | `docs/keri-besu/03_AEGISDRIVE_KERI_BESU_TASK_PLAN.md` |
| AD-KB-VVP-001 | KERI–Besu 验证、验收与证据计划 | PROPOSED VERIFICATION BASELINE | `docs/keri-besu/04_AEGISDRIVE_KERI_BESU_VVP.md` |

## KB 工作包 → 仓库工件映射

每个 KB 工作包（AD-KB-PLAN-001）对应一组仓库工件。KB-00 已在本轮产生实际工件；
KB-01..KB-10 的工件为 **TBD**（待独立 pre-audit gate 通过后，由后续 gated 步骤
分配实际 ADR/CR/task ID 并创建卡片——本表不预占 ID）。

| 工作包 | 目标（摘要） | 对应仓库工件 | 状态 |
|--------|--------------|--------------|------|
| KB-00 | Baseline Re-Audit + Governance Freeze | `docs/audit/AUDIT_KERI_WITNESS_LEDGER.md`（DRAFTED）；`docs/keri-besu/`（四文档 + 本 README + ACCEPTANCE_MAPPING.md）；`docs/governance/change-requests/CR-008-aegisdrive-keri-besu-dual-finality.md`（SUBMITTED）；`docs/governance/decisions/ADR-012-keri-besu-dual-finality-control-plane.md`（PROPOSED）；`docs/project-management/DECISION_LOG.md` D-011；`tasks/active/KB-00-GOVERNANCE-BASELINE.md`（READY_FOR_REVIEW）；change-requests/README.md + decisions/README.md 注册行 | ✅ 本轮创建（2026-08-15） |
| KB-01 | Authority Bypass Remediation | TBD（任务卡、实现文件、证据目录，pre-audit gate 后分配） | ⏳ TBD — gated |
| KB-02 | KeriControlRegistry | TBD | ⏳ TBD — gated |
| KB-03 | Registrar Backer Service | TBD | ⏳ TBD — gated |
| KB-04 | KERI RB Profile Integration | TBD | ⏳ TBD — gated |
| KB-05 | Production KERI → Besu Bridge | TBD | ⏳ TBD — gated |
| KB-06 | Governance Projection + Dual Authorization | TBD | ⏳ TBD — gated |
| KB-07 | Besu → KERI Finality Seal | TBD | ⏳ TBD — gated |
| KB-08 | Settlement → KERI Remediation | TBD | ⏳ TBD — gated |
| KB-09 | Multi-Failure-Domain Deployment | TBD | ⏳ TBD — gated |
| KB-10 | Full E2E + Final Audit | TBD | ⏳ TBD — gated |

依赖链（AD-KB-PLAN-001 §1）：`00 → 01 → 02 → 03 → 04 → 05 → 06 → 07 → 08 → 09 → 10`。
KB-01..KB-10 的任务卡**不**在本轮创建（后续 gated 步骤创建）。

## 验收映射

KB 工作包 → VVP 验收标准 ID 的完整映射见
`docs/keri-besu/ACCEPTANCE_MAPPING.md`（AD-KB-VVP-001 派生）。

## 使用规则

1. 本目录四文档为 PROPOSED 基线；与已提交证据冲突时，以
   `docs/audit/AUDIT_KERI_WITNESS_LEDGER.md` 的 CURRENT FACTS 与仓库代码/证据为准
   （权威源优先级见 `docs/governance/policies/operating-policies.md` §一·五）。
2. 修改任一 AD-KB 文档须走 CR/ADR 变更控制（AD-KB-PLAN-001 §7）。
3. 任何「已实现」表述必须引用 `docs/audit/AUDIT_KERI_WITNESS_LEDGER.md` 之外的
   dated 代码/证据事实；TARGET 内容一律不得写成 IMPLEMENTED。
