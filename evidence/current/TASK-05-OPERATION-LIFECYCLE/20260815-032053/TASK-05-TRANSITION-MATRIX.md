# TASK-05 转换矩阵（16×16，Canonical）

规则: `CanTransition(from,to) = idx(to) > idx(from) AND !IsTerminal(from)`（单调前移）。

| from \ to | RECEIVED | AUTHORIZING | AUTHORIZED | DENIED | EXECUTING | EXECUTED | EVIDENCED | ANCHOR_PENDING | ANCHORED | SETTLEMENT_PENDING | SETTLED | TRANSITION_PENDING | TRANSITIONED | COMPLETED | BLOCKED | FAILED |
|---|------|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| RECEIVED | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| AUTHORIZING | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| AUTHORIZED | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| DENIED | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| EXECUTING | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| EXECUTED | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| EVIDENCED | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| ANCHOR_PENDING | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| ANCHORED | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| SETTLEMENT_PENDING | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| SETTLED | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ | ✅ |
| TRANSITION_PENDING | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ | ✅ |
| TRANSITIONED | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✅ | ✅ | ✅ |
| COMPLETED | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✗ | ✗ |
| BLOCKED | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · | ✗ |
| FAILED | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | · |

✅ = 合法前移（含生产跳: RECEIVED→EVIDENCED, EVIDENCED→SETTLED, SETTLED→TRANSITIONED, TRANSITIONED→COMPLETED）
✗ = 非法（逆向 / 终态逃逸 / 同态 — 同态为 service 层幂等 no-op，非转换）
· = 同态（幂等 no-op）

关键断言（operationstate_test.go TestMatrix_StateXState 256 组合全覆盖）:
- 合法边 120 条（非终态 13 × 更后 15 = 195 理论，减去 BLOCKED/FAILED 后移不可达 75 → 实际矩阵如上）
- 逆向 / 终态逃逸全 ✗
