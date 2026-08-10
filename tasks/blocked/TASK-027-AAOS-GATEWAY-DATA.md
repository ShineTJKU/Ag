# TASK-027 AAOS Gateway Presentation Data

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | PROPOSED_FOR_AUTHORIZATION |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | READY_FOR_AUTHORIZATION |
| depends_on | TASK-026, TASK-031 |
| max_remediation_rounds | 2 |

## 目标

只消费现有 `/api/v2/gateway/presentation/snapshot`，实现 Gateway-only client、严格
DTO/parser、统一 repository state、生命周期、首页真实状态绑定与 offline/stale/错误降级。
本任务不扩展 Gateway schema，不冻结生产轮询/TTL/TLS，不新增依赖；这些进入 TASK-025。

## 当前授权条件

TASK-031 已接受。当前没有设计阻塞；进入 `tasks/authorized/` 时必须冻结最新 base commit
并再次确认工作树边界。它不再因 Presentation v2 而阻塞，但若实现发现必须新增
JSON/HTTP/协程/测试依赖或公共字段，应停止并退回 TASK-025。

## 允许路径（授权时按 CR 精确化）

```text
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/GatewayClient.kt
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/MainActivity.kt
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/data/gateway/**
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/domain/model/**
apps/aaos-cockpit/app/src/debug/res/values/gateway_endpoint.xml
scripts/verify_gateway_v2_aaos.ps1
evidence/current/TASK-027-AAOS-GATEWAY-DATA/**
tasks/authorized/TASK-027-AAOS-GATEWAY-DATA.md
```

禁止 Gateway Go/公共协议/API、依赖/build config、Cloud/DB/Simulator direct client、任意
URL、客户端 Authority、轮询/TTL/TLS 自行裁决和未批准字段。release 无 endpoint 必须
fail-closed；不得回退 Preview 成功数据。

## 验收

- 当前 schema 的 valid/missing/unknown/malformed/future/receipt-missing vectors PASS。
- online、timeout、refused、stale、offline、恢复、重复事件、进程重建 PASS。
- source 非 Gateway 或终态无 receipt 时禁止 VERIFIED。
- 首页明确呈现 Live/Historical/Not Connected，不在失败时回退 `DEMO PREVIEW`。
- 真实 Gateway 进程返回 snapshot，Android 展示同一 gateway_id/observed_at/event。
- release 配置无任意 endpoint、Cloud token、CEK 或私钥。
