# TASK-05 实现记录

## 变更文件

| 文件 | 变更 |
|---|---|
| packages/canonical/operationstate/operationstate.go（新增） | 16 态词汇 + Order + CanTransition + IsTerminal + IsEntry + IsValidState + ValidateTransition + IllegalTransitionError |
| packages/canonical/operationstate/operationstate_test.go（新增） | state×state 256 组合矩阵 + ValidateTransition 关键边 |
| apps/cloud-api-go/internal/application/operationssvc/service.go | 删除 9 态常量/Order/canAdvance/isTerminal；Create 插 RECEIVED；Transition 用 operationstate（幂等同态 + ValidateTransition + IsTerminal）；保留兼容别名常量 |
| apps/cloud-api-go/internal/application/operationssvc/service_integration_test.go | REQUESTED→RECEIVED；新增 TestOperationsCanonicalLifecycleRealDB（幂等/乱序/未知/终态/restart/DB CHECK 词汇）；Rebuild 测试补 ANCHORED batch seed |
| apps/cloud-api-go/internal/infrastructure/migrations/up77_integration_test.go | 断言 chk_operations_status_16 + AllStates 词汇 + REQUESTED 拒绝 |
| apps/cloud-workers-go/internal/settlement/store.go | canAdvance → operationstate.CanTransition；COMPLETED 判定 → IsTerminal；删除本地 9 态函数 |

## 关键语义决策

1. **词汇 = up83 16 态**：DB 已有 chk_operations_status_16，无需新迁移版本（101 留待后续）
2. **单调前移**：保留 P0-1 forward-only 语义（生产依赖跳变），词汇从 9 扩到 16
3. **终态 = COMPLETED/BLOCKED/FAILED**：terminal_at 现对三个终态统一落戳（原来只 COMPLETED）
4. **幂等同态**：Transition(cur→cur) 返回 nil（duplicate feedback idempotent）
5. **REQUESTED 移除**：不在 16 态词汇内；operationssvc 测试改为 RECEIVED 期望

## 不变量
- 三处（DB / service / worker）唯一词汇源 = operationstate.AllStates()
- 无第二个 canAdvance / Order 定义残留（grep 验证）
