# RM2-03 只读核对报告 — BLOCKED（无开发授权，未编码）
> run-id: evidence/rm2/rm2-03/20260809-180228 @2026-08-09T18:02 (+08:00)
> 角色: backend-dev | 任务: kanban RM2-03（assignee=backend-dev, status=running）

## 核对起点（声明）
- 权威范围来源: docs/project-history/RM2-00B_migration_plan.md + RM2-ROADMAP.md +
  RM2-00B_authority_model_protocol_state_machines.md + RM2-D2 baseline + tasks/active/ 现有卡片
- 最新 final_acceptance/evidence 核对:
  - evidence/rm2/rm2-04/20260809-175549/final-report.md（RM2-04 IMPLEMENTED_TESTED；明确列出
    eligibility=notWired，归 RM2-03——见其 BLOCKED/遗留段）
  - evidence/rm2/rm2-06/20260809-174051/final-report.md（RM2-06 BLOCKED —— P1 迁移门禁未获批）
  - evidence/rm2/rm2-00b/20260809-173628/（RM2-00B PASS，Migration 编号表为 PROPOSED）
- 仓库现状（实测）: 主仓库 C:\Users\29170\Desktop\AegisDrive, branch=main, HEAD=7bd6341（RM2-04 e2e evidence commit）

## 门禁裁定：RM2-03 尚无开发授权 → 不可编码

### 门禁因子 1：RM2-03 是 P2 占位卡，P1 G3 未 PASS
- RM2-ROADMAP.md §P2: "P2 任务卡（**占位，P1 G3 PASS 后细化冻结**）"。RM2-03-ELIGIBILITY 位于 P2 表。
- 依赖图: `00A → 00B → 04 → 06 → 06C/D/E → G3` 然后 `01/02(KERI) → 03 → 05 → 07/08/09 → 10 → 11 → G6 → FINAL`。
  即 RM2-03 在整个 P1 反馈闭环（G3）之后，且排在 KERI（01/02）之后。
- P1 现状（kanban list 实测）: RM2-06=blocked, RM2-06C/06D/06E=todo, RM2-G3=todo。
  **P1 G3 未 PASS。** RM2-03 前置链未闭合。

### 门禁因子 2：无权威任务卡
- tasks/active/ 只有 P1 卡片（00A/00B/04/06/06C/06D/06E/G3），**无 tasks/active/RM2-03-*.md**。
- kanban 卡 body 仅 "P2 占位: eligibility_profiles + 参与授权"，**不含开发授权字样、不含允许修改路径、
  不含 base_commit、不含验收命令**。按规则=未授权。

### 门禁因子 3：G2 门禁需多任务共同成立
- RM2-D2 §110 G2 = Typed Governance（Eligibility/Capability/Risk/TypedAuthorization **real**）。
  Capability 实证=RM2-06（blocked）、Risk=RM2-05（未开工）。RM2-03 无法单独满足 G2。

### 门禁因子 4：代码实证 —— eligibility 当前为 notWired 占位
- apps/cloud-api-go/internal/authorityruntime/notwired.go:
  `notWiredEligibility{}.Resolve → ErrAuthorityUnavailable → BLOCKED/DEPENDENCY_UNAVAILABLE`，
  注释明确 "eligibility=RM2-03"。
- ports.go 已冻结接口: `EligibilityPort.Resolve(ctx, subject, domain) (EligibilityState{Status,Profile,Version}, error)`；
  `EligibilityState.Status` 状态机（RM2-00B §3.3）: ACTIVE/RESTRICTED/PROBATION/SUSPENDED/REVOKED/EXPIRED。

### 门禁因子 5：迁移号 M3=82 为 PROPOSED
- RM2-00B_migration_plan.md: 状态=PROPOSED（待治理授权）。M3 建议号 82（eligibility_profiles + bindings 版本化）。
  任务卡都不存在，迁移授权更无从谈起。60/61/62 预留不可占。

## 结论
- 无开发授权 → 本报告未创建任何 migration、未修改业务代码、未改动接口/协议/依赖、未提交业务代码。
- 本报告为 RM2-03 的 read-only 核对 + PROPOSED 范围分析（companion doc），标记 PROPOSED，不编码。
- 需要的治理裁决（后续 P1 G3 PASS 后再审）：
  1) 细化冻结 tasks/active/RM2-03-*.md（含 base_commit=RM2-04/06 合并后 HEAD、允许路径、验收命令）；
  2) 批准 M3=82 迁移号（在合并基线上复核无撞号：主仓库 79 vs worktree 67 双线裁决）；
  3) 明确用真实 Eligibility adapter 替换 notWiredEligibility；并定义与 Capability(RM2-06)/KERI(01/02) 接线边界。

## 证据文件
- verification-report（本文件）/ proposed-scope（companion）
- 未调用任何 build/test/DB（无代码改动，无需运行验证）
