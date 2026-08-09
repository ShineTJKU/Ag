# TASK: RM2-00B 受控设计基线冻结（Design Baseline Freeze）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS |
| validation_status | UNTESTED（文档评审） |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | IN_PROGRESS |
| cr | RM2-ADR-001 |
| 能力切片 | 全部 RM2 能力（design/conformance） |
| base_commit | 2c2f6b93e90a343cf6740c32d5f2c886dd71ff56 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 2c2f6b93e90a343cf6740c32d5f2c886dd71ff56

## 任务目标（RM2-D2 §96 RM2-00B）

冻结以下受控设计文档（全部落盘 docs/project-history/）：

1. **RM2-D2 基线**（已落盘：2026-08-09_RM2_D2_design_and_implementation_baseline.md，120 节）
2. **RM2-ADR-001**（已落盘：capability_epoch_and_keri.md，DECISION-01/02 冻结）
3. **AUTHORITY_MODEL + PROTOCOL + STATE MACHINES**（已落盘：RM2-00B_authority_model_protocol_state_machines.md）
4. **RTM（RM2 Requirements Traceability Matrix）**——本任务必须产出：
   - 基于 V2.9.2 §63 的 120 项现状基线（复用 customer-acceptance/20260809-155600/03-rtm-120.md）
   - 追加 RM2 新增需求（Control Plane / Eligibility / Risk / TypedAuth / Feedback / OTA-DK-V2X 治理 / Propagation / Projection）
   - 每项: ID | Requirement | Work Package | Gate | Delivery | Conformance | Evidence
5. **Migration 规划**（RM2-D2 §95）：读取当前 schema_migrations 最大编号 → 按域拆 M1..M10 的编号分配表

## 允许修改

```text
docs/project-history/**（新增设计文档）
tasks/active/RM2-00B-*.md
evidence/rm2/rm2-00b/**（文档评审证据）
```

## 禁止修改

```text
产品源码、docs/baseline/**、docs/governance/policies/**
docs/protocols/**（协议冻结需 G0 批准后另开 CR）
```

## 验收命令

```text
git status --porcelain（确认设计文档新增、无源码改动）
# 人工/审计评审：
#   AUTHORITY_MODEL 每状态有唯一 Authority + Writer + Reader + 冲突规则
#   STATE MACHINES 与 ADR-001 一致（capability epoch records+heads）
#   RTM 覆盖 RM2-D2 全部工作包与 Gate
#   Migration 编号从当前最大+1 开始，无冲突
```

## 必须产生的证据

- 四份设计文档全文（基线/ADR/AUTHORITY_MODEL/RTM）
- Migration 编号分配表
- 评审记录（G0 冻结检查项勾选）

## 提交条件

- 四份文档冻结 + RTM 完整 → VALIDATED
- G0 检查项全 PASS → COMMITTED

## 审计要求

审计 Agent 核对：RTM 120 项基线 + RM2 新增项齐全；AUTHORITY_MODEL 无"MySQL 也是权威 Besu 也是权威"
冲突无裁决；Capability 双表与 ADR-001 一致。

## 停止条件

max_remediation_rounds = 2。
