# TASK-027 AAOS Gateway Snapshot 真实只读接入

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | BLOCKED_GATEWAY_SCHEMA_DRIFT |
| integration_status | BLOCKED |
| acceptance_status | BLOCKED |
| final_status | BLOCKED |
| parent | TASK-031 / CR-004 |
| base_commit | d651aff |
| max_remediation_rounds | 2 |
| implementation_commit | e404ef3 |
| evidence | evidence/current/TASK-027-AAOS-GATEWAY-DATA/20260810-133841/ |

## 授权来源

TASK-031 已接受，Product Owner 要求“开始实现 1”。本任务只消费现有
`GET /api/v2/gateway/presentation/snapshot`，把 AAOS 首页的 Preview 状态替换为真实
只读 Gateway 数据。当前不扩展公共 schema，不新增 Android 依赖，不实施生产 TLS/client
identity、轮询/TTL、VHAL 或 CarUxRestrictions。

## 目标

1. 严格解析当前字段：gateway_id/source/observed_at/connectivity/signals/events/
   interactive/terminal_verified。
2. 建立 `Loading | Online | Stale | Offline | InvalidPayload | NoEndpoint | Error` 状态。
3. 失败、stale、offline、错误来源、未来时间、无 receipt 时 fail-closed。
4. 首页显示 `GATEWAY LIVE`、`HISTORICAL SNAPSHOT` 或 `NOT CONNECTED`，不回退
   `DEMO PREVIEW` 成功数据。
5. 保留 Gateway-only 边界，禁止 Cloud/DB/Simulator/write/secret。

## 允许修改

```text
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/GatewayClient.kt
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/MainActivity.kt
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/data/gateway/**
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/domain/model/**
apps/aaos-cockpit/app/src/debug/res/values/gateway_endpoint.xml
scripts/verify_gateway_v2_aaos.ps1
tasks/authorized/TASK-027-AAOS-GATEWAY-DATA.md
evidence/current/TASK-027-AAOS-GATEWAY-DATA/**
```

## 禁止修改

```text
apps/aegistrust-gateway-go/**
packages/**
docs/baseline/**
docs/governance/**
docs/protocols/**
docs/api_interface_registry.md
依赖版本、build.gradle、公共 API、VHAL/CarUx、生产 TLS/轮询/TTL
evidence/archive/**
tasks/completed/**
```

## 验收命令

```powershell
./gradlew.bat --no-daemon --console=plain assembleDebug
./gradlew.bat --no-daemon --console=plain lintDebug
go test ./internal/presentation
git diff --check
```

## 验收要求

- current schema valid/missing/unknown/malformed/future/receipt-missing vectors 可重放。
- online/timeout/refused/stale/offline/recovery/repeated-event 生命周期可重放。
- 真实 Gateway 进程返回的 gateway_id/observed_at/events 能进入首页；失败不显示 Preview。
- release 无 endpoint 时 NoEndpoint；不接受任意 URL、Cloud token、CEK、私钥或写接口。
- AVD 不可用时可完成构建/契约验证，但 runtime screenshot 由 TASK-030 继续负责。

## 停止条件

若需要新增依赖、公共字段、transport、TLS/client identity、轮询/TTL、VHAL/CarUx 或
修改 Gateway Go，立即停止并退回 TASK-025/新 CR。

## 实施结果（2026-08-10）

AAOS 侧已完成并验证：严格 Gateway V2 snapshot 解析、Loading/Online/Stale/Offline/
InvalidPayload/NoEndpoint/Error 状态、只读首页绑定、debug-only emulator endpoint，以及
Gateway-only 静态边界检查。`assembleDebug`、`lintDebug`、`go test ./internal/presentation`
和 `git diff --check` 均通过。

集成验收被阻塞：当前 `apps/aegistrust-gateway-go/internal/service/service.go` 的 snapshot
handler 仍返回旧的 `gateway-journal` 载荷，缺少本任务约定的 `source=gateway-v2`、
`connectivity`、`signals`、`events`、`interactive` 和 `terminal_verified`。AAOS 按设计拒绝该
载荷，不显示 LIVE 或 Preview 成功状态。该路径不在本任务授权范围内，需由 TASK-025 或新 CR
对齐 Gateway 公共实现后再重放集成与验收。
