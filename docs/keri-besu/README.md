# AegisDrive KERI–Besu 双最终性控制平面 — 文档索引

> ## ⚠️ HISTORICAL KB-00 SNAPSHOT（2026-08-15 治理冻结时点）
>
> 本 README 顶部字段与 KB 映射表记录的是 **KB-00 治理冻结时点**的文档状态
> （README 创建时 HEAD=17264f885c，CR-008 曾记录为 SUBMITTED，KB-01..10 当时 TBD）。
> **当前实现与证据状态以最新来源为准：**
> - 完成报告：`docs/keri-besu/05_AEGISDRIVE_KERI_BESU_COMPLETION_REPORT.md`
>   （v1.1，2026-08-15 终审整改后；FINAL REVIEW = FAIL — REMEDIATION REQUIRED）
> - 总报告与 SEC 矩阵：`evidence/current/KERI-BESU-FINAL/`
> - 每 KB 证据包：`evidence/current/KERI-BESU/KB-01..10/<ts>/`
> - 最新 CURRENT STATUS 见本文「## 当前状态（CURRENT STATUS）」节。

| 字段 | 值（KB-00 快照） |
|------|-----|
| 创建日期 | 2026-08-15 |
| 分支 | feature/rm2-01b-keri-go |
| HEAD（快照时点） | 17264f885c343d0b73ab6f065db6cc3e189036d5 |
| 关联 CR | CR-008（**AUTHORIZED**，2026-08-15 KB-00 治理冻结批准；快照 README 曾误写 SUBMITTED，已更正） |
| 关联 ADR | ADR-012（**PROPOSED** 基线，NOT RATIFIED——真实状态） |
| 关联审计台账 | docs/audit/AUDIT_KERI_WITNESS_LEDGER.md（DRAFTED） |

本目录承载 AegisDrive KERI–Besu 双最终性控制平面的**目标基线**。四份文档在
KB-00 时点为 **PROPOSED**（NOT IMPLEMENTED）。实现已按 CR-008 AUTHORIZED
逐 KB 执行（KB-01..KB-10，各自独立 branch+worktree+证据包），
**实际状态见下方 CURRENT STATUS 与完成报告**——本文表不再代表当前状态。

## 文档索引

| AD-KB ID | 标题 | 状态（KB-00 快照） | 路径 |
|----------|------|------|------|
| AD-KB-ARCH-001 | KERI–Besu 双最终性控制平面设计文档（架构） | PROPOSED BASELINE — NOT IMPLEMENTED | `docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md` |
| AD-KB-SEC-001 | KERI–Besu 密码学与安全规范（MUST/MUST NOT） | PROPOSED NORMATIVE SPECIFICATION | `docs/keri-besu/02_AEGISDRIVE_KERI_BESU_SECURITY_SPEC.md` |
| AD-KB-PLAN-001 | KERI–Besu 改造任务规划与 Agent 工作流 | PROPOSED EXECUTION PLAN | `docs/keri-besu/03_AEGISDRIVE_KERI_BESU_TASK_PLAN.md` |
| AD-KB-VVP-001 | KERI–Besu 验证、验收与证据计划 | PROPOSED VERIFICATION BASELINE | `docs/keri-besu/04_AEGISDRIVE_KERI_BESU_VVP.md` |

## 当前状态（CURRENT STATUS）

> 2026-08-15 FINAL INDEPENDENT REVIEW = FAIL — REMEDIATION REQUIRED（round-1），
> **round-1/2 整改完成**：KB-09 降级 PARTIAL / NOT ACCEPTED、PRODUCTION_WIRED +
> RUNTIME_VERIFIED = ACHIEVED（E3/E4 PASS）、治理对齐；**终审第二轮 PENDING**。
> 统一状态与依据见 `05_AEGISDRIVE_KERI_BESU_COMPLETION_REPORT.md`（v1.4）与
> `evidence/current/KERI-BESU-FINAL/`（FINAL-REPORT / FINAL-REVIEW-RESUBMISSION /
> EVIDENCE-INDEX / SEC-01..12-matrix）。

| 工作包 | 当前状态（2026-08-15 整改后） | 冻结/依据 |
|--------|------------------------------|-----------|
| KB-00 | Governance Freeze（历史快照） | 基线 e310e8fb |
| KB-01 | **PASS（冻结）** | `940024dc` + evidence/KB-01 |
| KB-02 | **PASS（冻结）** | `c31fafd4` + evidence/KB-02 |
| KB-03 | **PASS（冻结）** | `9ddb1543` + evidence/KB-03 |
| KB-04 | **PASS（冻结）** | `d6f4a894` + evidence/KB-04 |
| KB-05 | **IMPLEMENTED + REAL_CHAIN_E2E_VERIFIED + NEGATIVE_TESTED，但 NOT YET PRODUCTION_SERVICE_WIRED**（终审） | `c96e67c9` + evidence/KB-05 |
| KB-06 | **CONDITIONAL（需正式服务切链后 E3/E4 补 PRODUCTION_WIRED/RUNTIME_VERIFIED）** | `8daafb5d` + evidence/KB-06 |
| KB-07 | **CONDITIONAL（实景 seal 证据需独立重放确认）** | `76b102fb` + evidence/KB-07 |
| KB-08 | **CONDITIONAL PASS CLAIM（原始 evidence 供终审重放）** | `4bef3aef` + evidence/KB-08 |
| KB-09 | **PARTIAL / NOT ACCEPTED（V-FD-01 = FAIL，E5 = NOT ACHIEVED）** | `10c67e54` + evidence/KB-09（已降级） |
| KB-10 | **整改完成（PRODUCTION_WIRED+RUNTIME_VERIFIED = ACHIEVED，E3/E4 PASS）；终审第二轮 PENDING** | `ede7d559`/`405fadfc` + 整改 `1d642311`/`835db75c` + evidence/KB-10 |

依赖链（AD-KB-PLAN-001 §1）：`00 → 01 → 02 → 03 → 04 → 05 → 06 → 07 → 08 → 09 → 10`。

## 验收映射

KB 工作包 → VVP 验收标准 ID 的完整映射见
`docs/keri-besu/ACCEPTANCE_MAPPING.md`（AD-KB-VVP-001 派生；KB-00 快照为
PROPOSED，实际执行状态以 evidence/current/KERI-BESU/ 为准）。

## 使用规则

1. 本目录四文档为 PROPOSED 基线；与已提交证据冲突时，以
   `docs/audit/AUDIT_KERI_WITNESS_LEDGER.md` 的 CURRENT FACTS 与仓库代码/证据为准
   （权威源优先级见 `docs/governance/policies/operating-policies.md` §一·五）。
2. 修改任一 AD-KB 文档须走 CR/ADR 变更控制（AD-KB-PLAN-001 §7）。
3. 任何「已实现」表述必须引用 dated 代码/证据事实；TARGET 内容一律不得写成
   IMPLEMENTED；未过终审 Gate 的能力（PRODUCTION_WIRED / 多 failure-domain /
   程序 FINAL PASS）一律不得提前宣称。


