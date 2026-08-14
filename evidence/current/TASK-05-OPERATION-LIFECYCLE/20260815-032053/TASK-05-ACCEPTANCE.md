# TASK-05 验收（ACCEPTANCE）

## VERDICT: PASS

## 验收矩阵（用户 B1 规格）

| 要求 | 结果 | 证据 |
|---|---|---|
| state × state 完整组合 | PASS | packages/canonical/operationstate/operationstate_test.go（256 组合） |
| 合法 edge PASS | PASS | 单调前移 120+ 边全 ✅（矩阵测试） |
| 非法 edge FAIL | PASS | 逆向/终态逃逸全 ✗（矩阵测试 + ValidateTransition 单测） |
| 逆向 FAIL | PASS | EVIDENCED→RECEIVED 集成拒绝（TestOperationsCanonicalLifecycleRealDB） |
| terminal 不可推进 | PASS | COMPLETED→EXECUTING/BLOCKED/FAILED 全拒绝 |
| duplicate feedback idempotent | PASS | 同态 Transition 返回 nil 无错 |
| out-of-order fail closed | PASS | AUTHORIZING 回退拒绝；BOGUS 状态拒绝 |
| restart preserved | PASS | fresh pool GetByID 读回 COMPLETED + terminal_at |

## 生产路径修复实证

| 路径 | 修复前 | 修复后 |
|---|---|---|
| operationssvc.Create | 插 REQUESTED → 违反 up83 CHECK | 插 RECEIVED ✅ |
| evidence.go:118 (RECEIVED→EVIDENCED) | 旧 canAdvance 拒绝 RECEIVED → 断裂 | ✅ 合法前移 |
| settlement worker (EVIDENCED→SETTLED→TRANSITIONED→COMPLETED) | 独立 9 态 | ✅ canonical |
| DB CHECK 词汇 | 16 态 | == operationstate.AllStates()（集成断言） |

## 回归
- operationssvc 集成 3 测试 PASS（ServiceRealDB 49s / CanonicalLifecycle / RebuildFullOTAP11）
- migrations TestUp77RealDB + TestUp83RealDB PASS（up77 断言 canonical 16 态）
- handlers TestReconcileOfflineDKHTTP / TestExecutionResultIngress / TestAPIV2Projection PASS
- cloud-workers settlement 全套件 ok
- 双模块 build/vet 0
- 无残留 canAdvance / Order 定义；REQUESTED 仅存于"必须拒绝"断言

## 遗留（诚实）
- 中间态（AUTHORIZING..EXECUTED, ANCHOR_PENDING, SETTLEMENT_PENDING, TRANSITION_PENDING, BLOCKED, FAILED）当前无生产 producer（TASK-06 DK 在线将用 AUTHORIZING/AUTHORIZED/DENIED；未来锚定/结算阶段态由后续任务接入）——词汇与图已就绪
- DB CHECK 只把关词汇；边由 service 层把关（MySQL CHECK 限制，文档已记录）
