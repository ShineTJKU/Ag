# TASK-026 AAOS Cockpit UI Foundation（首页屏幕切片）

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | 9640ce0b9d2e93b2e415bc8e7b5cdb8d6d313f9f |
| evidence | evidence/current/TASK-026-AAOS-UI-FOUNDATION/20260810T091603+0800/ |
| cr | CR-004（沿用现有 AndroidX；不新增依赖/API） |
| base_commit | a990a93 |
| max_remediation_rounds | 2 |

## 授权来源

Product Owner 于 2026-08-10 要求“先做屏幕”。本切片只使用当前 Android Studio 工程已有
的 Views、AndroidX Core/AppCompat 和现有构建配置，交付可运行的 Cockpit 首页视觉壳。
由于不新增外部依赖、不改变 Presentation API、不接入 VHAL/网络，本切片不等待 TASK-025
的公共边界审批；真实数据接入仍由 TASK-027 负责。

## 目标

实现一个可在 AAOS 横屏展示的首页：车辆状态条、Gateway 就绪卡、三域状态卡、Trust Spine
闭环时间线、只读演示标识和底部导航。演示数据必须显式标注为 Preview，不能伪装成真实
Gateway/VHAL 数据。

## 允许修改

```text
apps/aaos-cockpit/**
tasks/authorized/TASK-026-AAOS-UI-FOUNDATION.md
evidence/current/TASK-026-AAOS-UI-FOUNDATION/**
```

禁止修改 Gateway、Cloud、packages、公共 API、协议、依赖版本、VHAL adapter、
`docs/baseline/**`、`docs/governance/**`、`evidence/archive/**`、`tasks/completed/**`。

## 验收命令

```powershell
./gradlew.bat --no-daemon assembleDebug
./gradlew.bat --no-daemon lintDebug
git diff --check
```

## 验收要求

- 首页可构建，深色 AAOS 横屏布局可读；预览内容带 `DEMO PREVIEW` 明确标识。
- 屏幕包含 Gateway/车辆/OTA/DK/V2X/Trust Spine 的首屏展示骨架。
- 不出现 Cloud、Simulator、私钥、CEK、token 或伪造“已完成”终态。
- 不引入新依赖，不改变 GatewayClient 或公共 Presentation 契约。

## 后续边界

真实 Gateway snapshot、VHAL/CarUxRestrictions、领域详情页和 runtime 截图分别由
TASK-027..030 处理；本任务完成不代表 AAOS Cockpit 已实现闭环。

## 收敛结果（2026-08-10）

- 授权提交：`1eededb`
- 实现提交：`9640ce0`
- 证据提交：`3c4bb6b`
- assembleDebug：PASS
- lintDebug：PASS
- 静态边界检查：PASS
- 运行时 AVD/VHAL/截图：未执行，留给 TASK-030
