# TASK-029 AAOS 领域页面

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | PENDING_TASK_025 |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | BLOCKED |
| depends_on | TASK-027, TASK-028 |
| max_remediation_rounds | 2 |

## 目标

实现 Home、Timeline、OTA、Digital Key、V2X、Safety Lab、Diagnostics。全部状态来自
approved repository model；UI 不做 Authority、不推断终态、不显示秘密。

## 允许路径（授权时精确化）

```text
apps/aaos-cockpit/app/src/**/ui/**
apps/aaos-cockpit/app/src/**/designsystem/**
apps/aaos-cockpit/app/src/**/domain/model/**
evidence/current/TASK-029-AAOS-DOMAIN-SCREENS/**
tasks/authorized/TASK-029-AAOS-DOMAIN-SCREENS.md
```

任何业务写接口、公共 schema、依赖或 build config 变更均需单独授权。

## 验收

- 七页面在三种布局、touch/rotary 和中英文下通过。
- driving 只保留摘要；stale/offline/unsupported/unknown 禁止业务动作。
- 绿色终态满足 Gateway source + fresh + terminal_verified + receipt。
- OTA 三 Gate、DK offline/FROZEN/DISPUTED、V2X candidate/quorum/transition 可解释。
- Safety Lab 生产默认隐藏，且不含 Cloud/DB/Simulator direct call。
