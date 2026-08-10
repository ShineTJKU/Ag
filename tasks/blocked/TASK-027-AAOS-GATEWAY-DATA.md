# TASK-027 AAOS Gateway Presentation Data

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

实现 Gateway-only client、严格 DTO/parser、schema/freshness、缓存、timeout/retry/backoff
和统一 repository state；若 TASK-025 批准 schema 扩展，同步实现 Gateway projection 与
Go/Android golden contract。

## 允许路径（授权时按 CR 精确化）

```text
apps/aaos-cockpit/app/src/**/data/gateway/**
apps/aaos-cockpit/app/src/**/domain/model/**
apps/aegistrust-gateway-go/internal/presentation/**   # 仅 CR 批准时
docs/protocols/<approved-presentation-contract>.md  # 仅 CR 批准时
scripts/verify_gateway_v2_aaos.ps1
evidence/current/TASK-027-AAOS-GATEWAY-DATA/**
tasks/authorized/TASK-027-AAOS-GATEWAY-DATA.md
```

禁止 Cloud/DB/Simulator direct client、客户端 Authority、未批准公共字段。

## 验收

- current/previous/unsupported/malformed/receipt-missing vectors PASS。
- offline、stale、未来时间、逆序、恢复、重复事件、进程重建 PASS。
- source 非 Gateway 或终态无 receipt 时禁止 VERIFIED。
- release 配置无任意 endpoint、Cloud token、CEK 或私钥。
