# TASK: PRE-CPDL-OPLIFECYCLE-05 — Canonical Operation Lifecycle

## 状态
| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户 2026-08-15 长任务流 B1） |
| implementation_status | IN PROGRESS |
| validation_status | PENDING |
| integration_status | PENDING |
| acceptance_status | PENDING |

## BASE / PARENT
- BASE = 217e784c（Wave-1 Freeze head）
- PARENT = 217e784c

## 1. Problem
DB 16 态（up83 chk_operations_status_16, entry RECEIVED）vs
operationssvc 9 态（REQUESTED 起, 旧 canAdvance）vs settlement worker 9 态
（REQUESTED 起）。operationssvc.Create 插 REQUESTED 违反 DB CHECK；
operationssvc.Transition 对 RECEIVED 起始行无法推进（evidence.go:118 断裂）。

## 2. Repository Truth（盘点）
- DB: up83.go chk_operations_status_16 = 16 态
- API: operationssvc/service.go（9 态 REQUESTED..COMPLETED, canAdvance 索引比较）
- Worker: cloud-workers-go/internal/settlement/store.go（9 态, 独立 canAdvance）
- 生产写入: offline_reconcile.go:192（RECEIVED 起）、gateway_execution_result.go:136（RECEIVED 起）
- 生产推进: evidence.go:118（→EVIDENCED）、settlement/worker.go:191,212,219,225（→SETTLED/TRANSITIONED/COMPLETED）
- 迁移版本: 最新 100；本任务无需新迁移（DB 词汇已是 16 态）

## 3. Target Invariants
- 唯一 canonical 状态集 = 16 态（packages/canonical/operationstate）
- 唯一迁移图：单调前移 + 终态（COMPLETED/BLOCKED/FAILED）不可推进
- DB CHECK 词汇 == operationstate.AllStates()
- 幂等同态：duplicate feedback 同态 no-op
- 乱序/逆向/未知态/终态逃逸 fail-closed
- restart 后状态保持

## 4-5. Scope / Non-Scope
- 范围：operationstate 包 + operationssvc + settlement store + 相关测试
- 非范围：不加新状态；不改 up83 CHECK 语义（词汇已一致）；不碰 DK/V2X 业务逻辑

## 18-20. 测试
- state×state 矩阵单测（256 组合）
- 集成：Create→RECEIVED；RECEIVED→EVIDENCED（生产跳）；EVIDENCED→SETTLED→TRANSITIONED→COMPLETED（worker 路径）；幂等/乱序/未知/终态；restart 保持；DB CHECK 词汇一致

## 21-30. 证据
- evidence/current/TASK-05-OPERATION-LIFECYCLE/<ts>/
- PASS = 矩阵全过 + 集成全过 + 双模块 build/vet + 受影响 handler 回归
