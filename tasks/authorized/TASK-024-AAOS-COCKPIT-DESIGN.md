# TASK: TASK-024 AAOS Cockpit UI 工程设计与实施拆分

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | DESIGN_COMPLETED |
| validation_status | VERIFIED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | ee5b620f210aa9fc8dee56ecd72508c8487f3ec3 |
| evidence | evidence/current/TASK-024-AAOS-COCKPIT-DESIGN/20260810T084617+0800/ |
| cr | CR-004（仅设计；新增依赖/API 仍需后续 CR） |
| 能力切片 | console/aaos-cockpit / project-management |
| base_commit | bf0f3805fe6fba2b6cab1354a898bb7942437c26 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = bf0f3805fe6fba2b6cab1354a898bb7942437c26

## 授权来源

Product Owner 于 2026-08-10 同意采用官方 AAOS 能力路线，并要求形成设计、工程
文档和实现细节。本任务只建立可执行设计和封闭任务包，不修改产品代码、公共 API
或依赖版本，不将设计文档冒充实现完成。

## 任务目标

1. 形成 AAOS Cockpit 页面、状态、交互、视觉与驾驶限制设计。
2. 定义 Gateway Presentation、VHAL、Android UI 的运行时边界与失败语义。
3. 对官方 Car App Library、AOSP Car UI Library、平台 `android.car` API 做适用性裁决。
4. 拆分后续 CR 与实现/运行时验收任务，明确路径、命令、证据和停止条件。

## 允许修改

```text
docs/design/aaos_cockpit_ui_engineering_design.md
docs/architecture/aaos_cockpit_runtime_architecture.md
docs/project-management/gateway-v2/AAOS_IMPLEMENTATION_PLAN.md
docs/project-management/gateway-v2/README.md
docs/project-management/gateway-v2/STATUS.md
docs/project-management/gateway-v2/WBS.md
docs/project-management/gateway-v2/RTM.md
docs/project-management/gateway-v2/RAID_REGISTER.md
docs/project-management/gateway-v2/DECISIONS.md
tasks/authorized/TASK-024-AAOS-COCKPIT-DESIGN.md
tasks/blocked/TASK-025-AAOS-UI-GOVERNANCE.md
tasks/blocked/TASK-026-AAOS-UI-FOUNDATION.md
tasks/blocked/TASK-027-AAOS-GATEWAY-DATA.md
tasks/blocked/TASK-028-AAOS-VHAL-UX.md
tasks/blocked/TASK-029-AAOS-DOMAIN-SCREENS.md
tasks/blocked/TASK-030-AAOS-RUNTIME-ACCEPTANCE.md
evidence/current/TASK-024-AAOS-COCKPIT-DESIGN/**
```

## 禁止修改

```text
apps/**
packages/**
docs/baseline/**
docs/governance/policies/**
docs/governance/change-requests/**
evidence/archive/**
tasks/completed/**
公共 API、协议、依赖版本、构建配置
```

## 验收命令

```text
git diff --check
rg -n "Authority|Gateway|VHAL|CarUxRestrictions|stale|offline|terminal_verified" docs/design/aaos_cockpit_ui_engineering_design.md docs/architecture/aaos_cockpit_runtime_architecture.md
rg -n "TASK-025|TASK-026|TASK-027|TASK-028|TASK-029|TASK-030" docs/project-management/gateway-v2/AAOS_IMPLEMENTATION_PLAN.md tasks/blocked
```

## 必须产生的证据

changed-paths、验收命令与退出码、文档链接检查、任务边界检查、环境、
manifest.sha256、final-report.md。

## 提交条件

设计、架构、实施计划与封闭任务包齐全，验收命令全部 PASS 后才允许提交。

## 审计要求

独立审阅确认：UI 不成为 Authority；Gateway 是 AegisTrust 唯一展示事实源；VHAL
只提供车辆属性；新增 API/依赖没有绕过 CR；任务允许路径互不重叠或有明确前置关系。

## 停止条件

max_remediation_rounds = 2。

## 收敛结果（2026-08-10）

- 授权提交：`91dfb4f`
- 设计提交：`ee5b620f210aa9fc8dee56ecd72508c8487f3ec3`
- 证据提交：`be08a9e`，格式补正 `3ae38a3`
- 验收：PASS（文档差异、必备安全语义、任务追溯、路径白名单、manifest）
- 边界：未修改产品代码、公共 API、依赖、车辆权限或构建配置。
- 后续：TASK-025..030 保持 BLOCKED；本任务接受不代表 Cockpit 已实现。
