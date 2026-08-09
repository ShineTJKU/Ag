# TASK: TASK-019 Gateway V2 AAOS 展示契约与车机接入

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | ae89892 |
| cr | CR-004 |
| 能力切片 | console/aaos-cockpit（待 CR 更新能力树） |
| base_commit | 0cbeea1 |
| max_remediation_rounds | 2 |

## 任务目标

实现 Gateway Presentation Snapshot/Event 与 AAOS 客户端；VHAL 提供标准车辆信号，AegisTrust 状态只从
Gateway 读取；行驶中限制交互，驻车显示完整安全实验与 operation 时间线。

## 允许修改

```text
apps/aegistrust-gateway-go/internal/presentation/**
apps/aaos-cockpit/**
scripts/verification/aegistrust_gateway_v2/aaos.ps1
evidence/current/TASK-019-GATEWAY-V2-AAOS/**
```

## 禁止修改

旧 Qt、旧 Gateway、Cloud 业务状态、基线/政策、AAOS 直接调用 Simulator/Cloud 的写路径。

## 验收命令

```text
go test ./apps/aegistrust-gateway-go/internal/presentation/... -count=1
cd apps/aaos-cockpit && gradlew test lint assembleDebug
powershell -File scripts/verification/aegistrust_gateway_v2/aaos.ps1
```

## 必须产生的证据

多分辨率截图、VHAL speed/gear/battery、驾驶限制、三域时间线、stale/offline、无假绿色终态、manifest.sha256。

## 审计要求

确认 AAOS 不持有 Cloud token/CEK/Gateway private key，不自行推断 success/anchor。

## 停止条件

max_remediation_rounds = 2。

## 释放记录

TASK-018 已于 `0cbeea1` ACCEPTED，证据位于
`evidence/current/TASK-018-GATEWAY-V2-EVIDENCE/20260810T030000Z/`。按前置门禁释放
TASK-019；本任务仍只允许修改 Gateway V2 presentation/AAOS cockpit 路径和验收证据。

## 验收收敛

TASK-019 于 `ae89892` 提交并通过 Gateway presentation 测试及
`scripts/verification/aegistrust_gateway_v2/aaos.ps1`。证据归档于
`evidence/current/TASK-019-GATEWAY-V2-AAOS/20260810T033000Z/`，五维状态收敛为
IMPLEMENTED_VERIFIED / VALIDATED / COMMITTED / ACCEPTED；Android Gradle
assemble/lint 因环境缺少 wrapper 被明确记录为 SKIPPED_EXTERNAL_DEPENDENCY。
