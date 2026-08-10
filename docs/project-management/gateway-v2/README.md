# AegisTrust Gateway V2 项目控制中心

Last updated: 2026-08-10

本目录管理 Gateway V2 子项目。它是规划与控制视图，不替代受控基线、CR、任务包、代码或验收证据。

## 当前结论

| 项目 | 状态 |
|------|------|
| 产品方向 | 用户已要求基于 AegisTrust 重建 Gateway |
| 设计 | APPROVED UNDER CR-004 |
| CR-004 | AUTHORIZED（2026-08-09） |
| TASK-013 | ACCEPTED；commit `6a2820b`，证据 `6b6ca97` |
| TASK-014 | ACCEPTED；commit `988897c`，证据 `20260810T010000Z` |
| TASK-015 | ACCEPTED；commit `de0a70d`，证据 `20260810T013000Z` |
| TASK-016 | ACCEPTED；commit `e385d71`，证据 `20260810T020000Z` |
| TASK-017 | ACCEPTED；commit `fb42230`，证据 `20260810T023000Z` |
| TASK-018 | ACCEPTED；commit `0cbeea1`，证据 `20260810T030000Z` |
| TASK-019 | ACCEPTED；commit `70ad164`，证据 `20260809T183340Z` |
| TASK-020 | BLOCKED_FOR_CUTOVER；commit `70ad164`，审计 `20260809T183340Z` |
| TASK-023 | ACCEPTED；commit `2732a43`，证据 `20260809T190000Z` |
| TASK-024 AAOS 工程设计 | ACCEPTED；commit `ee5b620`，证据 `20260810T084617+0800`；不代表 UI 已实现 |
| TASK-026 AAOS UI foundation | ACCEPTED；commit `9640ce0`，证据 `20260810T091603+0800`；仅首页视觉壳 |
| TASK-031 AAOS live integration 规划 | ACCEPTED；commit `47ab59e`，证据 `20260810T094710+0800` |
| TASK-025 | BLOCKED；等待 UI/Presentation/权限治理 CR |
| TASK-027 | READY_FOR_AUTHORIZATION；仅接当前只读 snapshot，不等待 v2 schema |
| TASK-028..030 | BLOCKED；等待治理、VHAL、领域页面和运行时环境 |
| TASK-021 规划文档 | COMMITTED / 待独立审阅 |
| TASK-022 授权任务 | COMMITTED / 待独立审阅 |
| 生产实现 | FOUNDATION_COMPLETED / AUTHORITY_COMPLETED / OTA_COMPLETED / DIGITALKEY_COMPLETED / V2X_COMPLETED / EVIDENCE_COMPLETED / AAOS_CONTRACT_COMPLETED / SYSTEM_IMPLEMENTED |
| 验收 | FOUNDATION_ACCEPTED / AUTHORITY_ACCEPTED / OTA_ACCEPTED / DIGITALKEY_ACCEPTED / V2X_ACCEPTED / EVIDENCE_ACCEPTED / AAOS_CONTRACT_ACCEPTED / SYSTEM_BLOCKED_EXTERNAL |
| 旧 Gateway | 保留；未批准删除或切流 |

## 文档地图

| 文档 | 用途 | 更新触发 |
|------|------|----------|
| `PROJECT_CHARTER.md` | 目标、成功标准、治理边界 | 产品目标或授权变化 |
| `SCOPE_AND_DELIVERABLES.md` | 范围、非范围、交付物定义 | CR 变更 |
| `WBS.md` | 工作分解、依赖、产物 | 任务拆分变化 |
| `ROADMAP.md` | 相对周次、里程碑、演示增量 | 里程碑评审 |
| `RTM.md` | 需求→设计→任务→测试→证据 | 需求/任务/测试变化 |
| `GATES_AND_DOD.md` | 进入/退出门禁与完成定义 | 验收规则变化（需 CR） |
| `RAID_REGISTER.md` | 风险、假设、问题、依赖 | 每周评审 |
| `RACI.md` | 责任分工与审批权 | 团队分工变化 |
| `DECISIONS.md` | 子项目决策与待决问题 | 决策产生时 |
| `AUTHORIZATION_RECORD.md` | 授权依据、范围、条件和理由 | 授权或授权条件变化 |
| `STATUS.md` | 当前状态、下一动作、阻塞项 | 每次周评/门禁变化 |
| `WEEKLY_REVIEW.md` | 周会输入输出模板 | 每周使用 |
| `AAOS_IMPLEMENTATION_PLAN.md` | AAOS Cockpit 技术路线、任务链与验收矩阵 | AAOS Gate 变化 |
| `AAOS_LIVE_INTEGRATION_PLAN.md` | 真实 Gateway snapshot、VHAL/CarUx 顺序、DoR/DoD 与证据矩阵 | TASK-027/028 变化 |

## 权威优先级

```text
docs/baseline/**
→ 已授权 CR / 已批准 ADR
→ 治理政策
→ 当前任务包
→ 协议/API 契约
→ 测试与证据
→ 本目录管理视图
```

本目录与上级权威冲突时必须修正本目录，不得反向覆盖权威事实。

## 关联对象

- CR：`docs/governance/change-requests/CR-004-aegistrust-gateway-v2.md`
- 架构：`docs/architecture/aegistrust_gateway_v2_design.md`
- 实现任务：TASK-013..020
- 当前规划任务：TASK-021
- 当前授权任务：TASK-022
- 当前 AAOS 设计任务：TASK-024
- 当前 AAOS live integration 规划：TASK-031
- 后续 AAOS 任务：TASK-025、TASK-027..TASK-030（blocked）
- 设计依据：RM2-D2、RM2-00B Authority Model、RM2-ADR-001

## 维护规则

1. 状态只从任务和证据聚合，不手工宣称 PASS。
2. 每项需求必须有 RTM ID；每个任务必须有验收与证据位置。
3. CR-004 已 AUTHORIZED，TASK-013..TASK-019 已接受；TASK-020 已完成审计实现但因外部门禁缺失保持 BLOCKED，不切换旧 Gateway。
4. 任务状态变化后，同一评审周期内更新 `STATUS.md`、`WBS.md`、`RTM.md`。
5. 任何新增公共 API、数据模型、依赖或安全边界先修改 CR，不直接进入任务。
6. TASK-019 的 ACCEPTED 仅覆盖现有 AAOS 工程/构建和基础展示契约；完整图形界面、
   Presentation v2、VHAL/CarUx 运行时与系统截图由 TASK-024..030 管理，禁止状态混用。

## AAOS 设计入口

- UI 工程设计：`../../design/aaos_cockpit_ui_engineering_design.md`
- 运行时架构：`../../architecture/aaos_cockpit_runtime_architecture.md`
- 实施计划：`AAOS_IMPLEMENTATION_PLAN.md`
- 真实数据/VHAL 计划：`AAOS_LIVE_INTEGRATION_PLAN.md`
