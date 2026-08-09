# Gateway V2 Gates and Definition of Done

## Gate 模型

| Gate | 名称 | 进入条件 | 退出条件 | 当前结果 |
|------|------|----------|----------|----------|
| G0 | Governance Ready | 规划包完成 | CR-004 AUTHORIZED；设计/RTM/任务评审通过 | PASS 2026-08-09 |
| G1 | Foundation | G0 PASS | TASK-013 VALIDATED+COMMITTED+AUDIT_PASSED | NOT_RUN |
| G2 | Authority Trust | G1 PASS | TASK-014 KERI/Permit/hard-gate 全 PASS | PASS (`988897c`) |
| G3 | Domain Execution | G2 PASS | TASK-015/016/017 分别通过，不互相替代 | PASS (`fb42230`) |
| G4 | Feedback Closure | G3 PASS | 三域均到真实 settlement/transition/next auth | PASS (`0cbeea1`) |
| G5 | Presentation | G4 PASS | AAOS/VHAL/UX/状态真实性通过 | PASS (source/build); runtime AVD/VHAL evidence pending |
| G6 | System Acceptance | G5 PASS | fresh clone、攻击、崩溃、性能、独立审计通过 | BLOCKED (runtime AAOS/live E2E/performance/Docker) |

G0 的依据是 `GW-AUTH-20260809-001`。它只证明治理准备完成，不是产品验收证据。

## 通用 Definition of Done

一个任务只有同时满足以下条件才完成：

1. 只修改任务包允许路径。
2. 代码与测试共同提交，不能只写文档声称实现。
3. 所有验收命令退出码为 0，结果为 PASS。
4. 失败路径、依赖不可用、重放与崩溃场景有测试。
5. 没有 mock/fallback/default ALLOW 掩盖缺失能力。
6. evidence/current 归档完整，manifest.sha256 可验证。
7. 生成单一工程意图提交。
8. 审计 Agent 独立重放通过。
9. 收敛 Agent 才能依据证据更新状态。

## 展示完成定义

展示不是“页面能打开”，必须满足：

- 每个卡片声明 source、observed_at、stale_after。
- 绿色终态有真实后端状态和 operation_id。
- ANCHORED 同时有有效 tx_hash、block_number、verified receipt。
- SETTLED/TRANSITIONED 有对应记录且可查询。
- 断网、部分完成和失败都有明确非绿色状态。
- 演示场景通过正式入口产生，不允许直接改数据库或 Simulator 状态伪造业务成功。

## Gate 结果

只允许：PASS、FAIL、ERROR、BLOCKED、SKIPPED、DISABLED。SKIPPED/DISABLED 必须有批准理由，不能用于绕过
强制需求。

## 缺陷门槛

- P0/P1 未关闭：不得进入下一 Gate。
- P2：必须有 owner、修复任务或明确接受决定。
- 同一任务超过 2 轮 remediation：暂停并输出根因报告。
