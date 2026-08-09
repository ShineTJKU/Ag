# Gateway V2 Project Charter

## 1. 项目使命

构建一个以 AegisTrust 为信任基础、以 Gateway 为车辆侧安全执行核心、能完整展示 OTA、Digital Key、
V2X、Evidence/Anchor/Settlement/Transition 的新一代 Gateway，并通过 AAOS 提供不伪造状态的车机展示。

## 2. 业务结果

1. 评审者可通过一个 operation_id 追溯“谁、使用哪把有效密钥、基于哪些权威状态、为什么允许/拒绝、
   车辆是否真实执行、证据是否终局、反馈是否影响下一次授权”。
2. OTA、Digital Key、V2X 均有正向闭环和可演示的安全拒绝场景。
3. AAOS 页面展示真实阶段与失败原因，不依赖默认 grant、mock、静态成功数据或 UI 推断。
4. Gateway 在 Cloud、KERI、车辆适配器或链不可用时保持 fail-closed，并保留可恢复的本地事实。

## 3. 成功标准

| ID | 标准 | 判断依据 |
|----|------|----------|
| SC-01 | CR-004 获得授权且架构评审通过 | CR/ADR 状态 |
| SC-02 | SignedOperationEnvelope、AuthorityPermit、operation journal 契约验收 | TASK-013/014 证据 |
| SC-03 | KERI rotation/fork/recovery 与 hard-gate 顺序真实可达 | TASK-014 证据 |
| SC-04 | OTA 三 Gate 与两个 revoke race 全部通过 | TASK-015 证据 |
| SC-05 | DK 在线/离线、slot、防重放、双回执闭环 | TASK-016 证据 |
| SC-06 | V2X pseudonym、独立 observation、trust feedback 闭环 | TASK-017 证据 |
| SC-07 | 三域 operation 均到 Evidence→Anchor→Settlement→Transition | TASK-018 证据 |
| SC-08 | AAOS 驾驶限制、多分辨率、真实状态追溯通过 | TASK-019 证据 |
| SC-09 | fresh clone、攻击矩阵、崩溃恢复、系统验收通过 | TASK-020 证据 |
| SC-10 | 独立审计批准切换，旧 Gateway 的处置另有治理任务 | TASK-020 审计 |

## 4. 治理模式

- Product Owner：批准产品方向与 CR。
- 规划 Agent：维护范围、RTM、任务和依赖，不实现产品代码。
- 实现 Agent：只执行授权任务包。
- 审计 Agent：独立重放，不修代码。
- 收敛 Agent：处理根因、状态和下一任务，不替代审计。

## 5. 约束

- CR-004 已于 2026-08-09 授权；只有完成 base commit 冻结后才可进入 TASK-013。
- TASK-013..020 严格前置依赖；不得用“文件已存在”跳级。
- 当前脏工作树属于全项目风险，Gateway V2 提交必须使用明确 base commit 和隔离变更范围。
- AegisTrust 当前实现可能仍有占位/未接线代码，必须读代码和测试证明，不能按文档假设已完成。
- 量产 HSM、真实 ECU、PC5、AUTOSAR 不在本项目成功标准内。

## 6. 项目终止条件

满足任一条件时暂停并升级：

1. CR-004 被拒绝或撤回。
2. 连续两轮修复仍无法通过同一任务验收。
3. AegisTrust 权威模型出现互斥决策，需要新 ADR。
4. 为满足演示必须引入 mock/fallback 才能继续。
5. 无法提供可重复的 chain/settlement/transition 证据。
