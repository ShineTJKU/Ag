# TASK-031 AAOS 真实 Gateway Snapshot 与 VHAL/驾驶限制实施规划

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | 47ab59e604a27ffb8ac323f806bddeca8023f1f6 |
| evidence | evidence/current/TASK-031-AAOS-LIVE-INTEGRATION-PLANNING/20260810T094710+0800/ |
| parent | CR-004 / TASK-024 / TASK-026 |
| base_commit | 0cea304 |
| max_remediation_rounds | 2 |

## 授权来源

Product Owner 于 2026-08-10 要求在首页屏幕完成后，先规划真实 Gateway snapshot 接入，
再规划 VHAL 与驾驶限制，并做好项目管理文档设计。本任务只建立实施治理与封闭任务包，
不修改 Android/Gateway 产品代码、公共协议、依赖或车辆权限。

## 目标

1. 将 TASK-027 拆成“现有 snapshot 最小真实接入”和“CR 后增强契约”两层。
2. 定义 Gateway snapshot 的 endpoint、解析、状态、新鲜度、缓存、失败和演示验收路径。
3. 定义 VHAL 与 CarUxRestrictions 的信号矩阵、权限、冲突和最严格交互策略。
4. 冻结任务依赖、里程碑、验收矩阵、证据、风险、RACI 和停止条件。
5. 明确哪些工作可立即授权，哪些必须等待 TASK-025/CR 或 AAOS AVD/设备。

## 允许修改

```text
docs/project-management/gateway-v2/AAOS_LIVE_INTEGRATION_PLAN.md
docs/project-management/gateway-v2/AAOS_IMPLEMENTATION_PLAN.md
docs/project-management/gateway-v2/README.md
docs/project-management/gateway-v2/STATUS.md
docs/project-management/gateway-v2/WBS.md
docs/project-management/gateway-v2/RTM.md
docs/project-management/gateway-v2/RAID_REGISTER.md
docs/project-management/gateway-v2/DECISIONS.md
tasks/authorized/TASK-031-AAOS-LIVE-INTEGRATION-PLANNING.md
tasks/blocked/TASK-025-AAOS-UI-GOVERNANCE.md
tasks/blocked/TASK-027-AAOS-GATEWAY-DATA.md
tasks/blocked/TASK-028-AAOS-VHAL-UX.md
evidence/current/TASK-031-AAOS-LIVE-INTEGRATION-PLANNING/**
```

## 禁止修改

```text
apps/**
packages/**
docs/baseline/**
docs/governance/**
docs/protocols/**
docs/api_interface_registry.md
依赖版本、公共 API、Presentation schema、VHAL 权限、构建配置
evidence/archive/**
tasks/completed/**
```

## 验收命令

```powershell
git diff --check
rg -n "Gateway snapshot|source|observed_at|stale|offline|terminal_verified|receipt" docs/project-management/gateway-v2/AAOS_LIVE_INTEGRATION_PLAN.md
rg -n "VHAL|CarPropertyManager|CarUxRestrictions|unknown|conflict|fail-closed" docs/project-management/gateway-v2/AAOS_LIVE_INTEGRATION_PLAN.md
rg -n "TASK-025|TASK-027|TASK-028|TASK-029|TASK-030" docs/project-management/gateway-v2/AAOS_LIVE_INTEGRATION_PLAN.md tasks/blocked
```

## 交付边界

本任务通过只表示实施计划可执行，不表示 Gateway data、VHAL、CarUx 或运行时验收已经
完成。任何公共字段、transport、权限或依赖变化仍必须先进入 TASK-025/CR。

## 收敛结果（2026-08-10）

- 授权提交：`25d9263`
- 设计提交：`47ab59e`
- 证据提交：`2d5d159`
- 文档完整性、snapshot/VHAL/CarUx 语义、任务追溯和路径白名单：PASS
- TASK-027：READY_FOR_AUTHORIZATION（只消费现有 snapshot）
- TASK-025、TASK-028：继续 BLOCKED
