# TASK-028 AAOS VHAL 与驾驶限制

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | PENDING_TASK_025 |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | BLOCKED |
| depends_on | TASK-025, TASK-026 |
| max_remediation_rounds | 2 |

## 目标

实现 `CarPropertyManager` 与 `CarUxRestrictionsManager` adapter、生命周期重连、属性状态
模型和最严格交互策略。VHAL 只提供车辆属性，不提供 Authority 或业务终态。

## 允许路径（授权时精确化）

```text
apps/aaos-cockpit/app/src/**/data/vehicle/**
apps/aaos-cockpit/app/src/**/data/restrictions/**
apps/aaos-cockpit/app/src/**/domain/policy/**
apps/aaos-cockpit/app/src/**/domain/model/**
scripts/verify_gateway_v2_aaos.ps1
evidence/current/TASK-028-AAOS-VHAL-UX/**
tasks/authorized/TASK-028-AAOS-VHAL-UX.md
```

禁止修改 Gateway Authority/执行逻辑、使用零值伪装未知属性、扩大车辆权限。

## 验收

- P/0、D/速度、UX restricted、属性 unavailable/error、权限失败、service loss/reconnect。
- UX/VHAL/Gateway 任一 unknown、false 或冲突时 `interactive=false`。
- 回到前台先重新取状态，不能沿用旧 allow。
- AVD/设备属性注入命令、回调 trace、退出码和环境完整归档。
