# RM2-01 只读核对报告 — BLOCKED（无开发授权，未编码）
> run-id: evidence/rm2/rm2-01/20260809-192025 @2026-08-09T19:20 (+08:00)
> 角色: chain-dev | 任务: kanban RM2-01（assignee=chain-dev, status=running）

## 核对起点（声明）
- 权威范围来源: docs/project-history/RM2-ROADMAP.md + RM2-ADR-001_capability_epoch_and_keri.md
  (DECISION-02 OPTION A) + 2026-08-09_RM2_D2_design_and_implementation_baseline.md (§6-9/§118/§119/§120)
  + RM2-00B_migration_plan.md (M1=80/M2=81) + tasks/ 现有卡片。
- 最新 final_acceptance/evidence 核对（实施历史）:
  - evidence/rm2/rm2-06/20260809-191144/（RM2-06 cap-epoch 生产化 + Settlement->Transition CAS，P1 卡）
  - evidence/rm2/rm2-04/20260809-175549/（RM2-04 TypedAuthorization IMPLEMENTED_TESTED）
  - evidence/rm2/rm2-03/20260809-180228/（RM2-03 P2 无授权 fail-closed 前例：无卡、P1 G3 未 PASS → BLOCKED 不编码）
  - RM2-G3 FEEDBACK GATE 尚无任何 evidence（grep G3 evidence 为空）。
- 仓库现状（实测）: 主仓库 C:\Users\29170\Desktop\AegisDrive, branch=main, HEAD=3d8d03f
  （RM2-06 seven-piece evidence commit），34 个未提交变更（既有 legacy，未触碰）。

## 门禁裁定：RM2-01 尚无开发授权 → 不可编码

### 门禁因子 1：RM2-01 是 P2 占位卡，P1 G3 未 PASS
- RM2-ROADMAP.md §P2: "P2 任务卡（**占位，P1 G3 PASS 后细化冻结**）"。RM2-01-KERI 位于 P2 表。
- 依赖图: `00A → 00B → 04 → 06 → 06C/D/E → G3` 然后 `01/02(KERI) → 03 → 05 → ...`。
  即 RM2-01 在整个 P1 反馈闭环（G3）之后。
- kanban 实测: RM2-G3 = **todo**，其三个依赖卡 RM2-06C/06D/06E 均 **running**（未完成），
  RM2-03 前例亦确认 "RM2-06C/06D/06E=todo, RM2-G3=todo" 在先，本轮仍全部 running。
  **P1 G3 未 PASS。RM2-01 前置链未闭合。**

### 门禁因子 2：无权威任务卡
- tasks/active/ 只有 P1 卡片（00A/00B/04/06/06C/06D/06E/G3），**无 tasks/active/RM2-01-*.md**；
  全仓 grep 亦无 *RM2-01* 文件。
- kanban 卡 body 仅 "P2 占位: KERI = OPTION A（keripy 独立服务）。P1 G3 PASS 后细化任务卡。"，
  **不含开发授权字样、不含允许修改路径、不含 base_commit、不含验收命令**。按规则=未授权。
- team-lead 评论明确: "P2 placeholder guard: this card must not be dispatched before RM2-G3 PASS.
  Detailed card to be authored at P2 freeze."

### 门禁因子 3：G1 门禁依赖的多任务均未成立
- RM2-D2 §110 G1 = Control/KERI（Inception/Rotation/Old key DENY/Fork/Recovery PASS），
  需 RM2-01（verifier）+ RM2-02（ControlState DB/KeyStateCheckpoint/合约/live QBFT E2E）共同成立。
- RM2-02 是 RM2-01 的 **child**（依赖父卡未完成），同样 todo。G1 无法单独满足。

### 门禁因子 4：迁移号 M1=80 / M2=81 为 PROPOSED
- RM2-00B_migration_plan.md: M1=80（control_states/control_events，RM2-02A）、M2=81
  （key_state_checkpoints + KeyStateCheckpointRegistry.sol，RM2-02B/02C）状态=PROPOSED（待治理授权）。
  任务卡都不存在，迁移授权更无从谈起。60/61/62 预留不可占（RM2-D2 迁移纪律）。

## 结论
- 无开发授权 → 本报告未创建任何 migration、未修改业务代码、未改动接口/协议/依赖、未提交业务代码。
- 本报告为 RM2-01 的 read-only 核对 + PROPOSED 范围分析（companion doc），标记 PROPOSED，不编码。
- 需要的治理裁决（后续 P1 G3 PASS + RM2-02 前置审后再审）：
  1) 细化冻结 tasks/active/RM2-01-*.md（含 base_commit、允许路径、验收命令、与 RM2-02 边界）；
  2) 批准 M1=80 / M2=81 迁移号（在 G3 PASS 后的合并基线上复核无撞号；Keripy 服务本身不占用 MySQL 迁移，
     control_states 落库归 RM2-02，本卡只做 verifier service + Go adapter + E2E-01 前半段）；
  3) 明确 keri-verifier 服务的进程/端口/依赖版本与"keriverifier 不可用→BLOCKED（D2 §90）"接线。

## 证据文件
- verification-report（本文件）/ proposed-scope（companion）
- 未调用任何 build/test/DB（无代码改动，无需运行验证）

— chain-dev | 2026-08-09
