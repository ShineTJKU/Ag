# TASK-05 状态盘点（STATE / DB / SERVICE / WORKER / PRODUCER / CONSUMER / TERMINAL）

## 16 态词汇（up83 chk_operations_status_16 = canonical）

| # | STATE | DB_ALLOWED | SERVICE_KNOWS | WORKER_KNOWS | PRODUCER | CONSUMER | TERMINAL |
|---|-------|-----------|---------------|--------------|----------|----------|----------|
| 0 | RECEIVED | ✅ | ✅(修复后) | ✅(修复后) | offline_reconcile.go:192 / gateway_execution_result.go:136 / operationssvc.Create | evidence.go:118 | 否 |
| 1 | AUTHORIZING | ✅ | ✅ | ✅ | (TASK-06 DK 在线) | (TASK-06) | 否 |
| 2 | AUTHORIZED | ✅ | ✅ | ✅ | (TASK-06) | (TASK-06) | 否 |
| 3 | DENIED | ✅ | ✅ | ✅ | (TASK-06) | — | 否 |
| 4 | EXECUTING | ✅ | ✅ | ✅ | (TASK-06) | (TASK-06) | 否 |
| 5 | EXECUTED | ✅ | ✅ | ✅ | (TASK-06) | — | 否 |
| 6 | EVIDENCED | ✅ | ✅ | ✅ | evidence.go:118 | settlement worker | 否 |
| 7 | ANCHOR_PENDING | ✅ | ✅ | ✅ | (future) | — | 否 |
| 8 | ANCHORED | ✅ | ✅ | ✅ | (future) | — | 否 |
| 9 | SETTLEMENT_PENDING | ✅ | ✅ | ✅ | (future) | — | 否 |
| 10 | SETTLED | ✅ | ✅ | ✅ | settlement/worker.go:191 | worker | 否 |
| 11 | TRANSITION_PENDING | ✅ | ✅ | ✅ | (future) | — | 否 |
| 12 | TRANSITIONED | ✅ | ✅ | ✅ | settlement/worker.go:212,219 | worker | 否 |
| 13 | COMPLETED | ✅ | ✅ | ✅ | settlement/worker.go:225 | — | ✅ |
| 14 | BLOCKED | ✅ | ✅ | ✅ | (future) | — | ✅ |
| 15 | FAILED | ✅ | ✅ | ✅ | (future) | — | ✅ |

## 修复前的不一致（TASK-05 消除）
1. operationssvc 常量只有 9 态且起始 REQUESTED（service.go:24-39）→ 违反 DB CHECK
2. operationssvc.canAdvance 不认 RECEIVED → evidence.go:118 Transition(→EVIDENCED) 对 RECEIVED 行失败
3. settlement/store.go 独立 9 态 canAdvance（REQUESTED 序）→ 与 DB/API 漂移
4. 三处词汇重复维护（DB / service / worker）

## 修复后
- packages/canonical/operationstate：16 态词汇 + 单调前移图 + IsTerminal + ValidateTransition（唯一权威）
- operationssvc / settlement store 全部委托 operationstate
- DB CHECK 词汇与 AllStates() 一致（集成断言）
