# TASK: PRE-CPDL-OPTHREAD-06 — Operation Threading（治理型业务）

## 状态
| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户 2026-08-15 长任务流 B2） |
| implementation_status | IN PROGRESS |
| validation_status | PENDING |
| integration_status | PENDING |
| acceptance_status | PENDING |

## BASE / PARENT
- BASE = 17264f88（TASK-05 head）

## 1. Problem
治理型业务动作没有从开始就带稳定 operation_id（DK 在线无 operations 行；
V2X final decision 无 operation；Governance Authorize/Revoke 无 operation）。

## 2. Scope（第一批）
- DK Online Authorization: CreateRequest→创建 op→digital_key_requests.operation_id
  持久化→Decide 复用→Grant 复用→Evidence 同 op
- DK Revoke: 新治理 op
- V2X final decision（MARK_TRUSTED/MARK_REJECTED）: 创建/绑定 op 持久化到
  v2x_candidates（support vote 不建 op）
- Governance Authorize/Revoke: 进入 operation 主线（grant 持久化=TASK-09）
- KERI administrative Recovery: 需 Cloud API 治理门面（本任务记债务，后续）

## 3. 非范围
普通 GET / health / telemetry / reputation decay tick / 后台轮询不建 op

## 验收（用户规格）
operation_id→decision；operation_id→evidence（TASK-07 后完整）；restart 后仍一致
