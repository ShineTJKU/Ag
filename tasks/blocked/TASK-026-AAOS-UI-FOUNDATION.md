# TASK-026 AAOS UI Foundation

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | PENDING_TASK_025 |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | BLOCKED |
| depends_on | TASK-025 |
| max_remediation_rounds | 2 |

## 目标

在批准技术栈上实现 design system、响应式 app scaffold、导航、统一页面状态、
无障碍/本地化与 touch/rotary 基础行为；只使用显式 preview/test fake，不声称 Gateway
或 VHAL 集成。

## 允许路径（授权时精确化）

```text
apps/aaos-cockpit/**
scripts/verify_gateway_v2_aaos.ps1
evidence/current/TASK-026-AAOS-UI-FOUNDATION/**
tasks/authorized/TASK-026-AAOS-UI-FOUNDATION.md
```

禁止 Gateway/Cloud/packages、公共协议、未批准依赖和构建升级。

## 验收

- clean assemble、lint、unit test PASS；归档 APK/hash/依赖。
- compact/standard/wide scaffold 和七个 destination 可达。
- Loading/Content/Empty/Stale/Offline/Error/UnsupportedSchema 统一呈现。
- 焦点顺序、语义标签、中英文资源和纯颜色禁用检查 PASS。
- fake 内容带显著 Preview/Test 标识，release 构建不能启用。
