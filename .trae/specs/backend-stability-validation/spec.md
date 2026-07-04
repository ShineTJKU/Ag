# Backend Stability Validation Spec

## Why
上一轮修复了 5 个根因并通过了 5 分钟 smoke，但结论 `BACKEND CRASH ROOT CAUSE CLOSED` 为时过早。核心问题 `/api/v1/runtime/matrix` 仍是串行探测（8 个服务串行调用 `http.DefaultClient.Do`），无并发、无 per-service timeout、无缓存，这是 18.5 秒延迟的根因。本轮严格验证所有修复项并修复剩余问题，目标是 20 分钟长稳 + runtime/matrix p95 < 1000ms。

## What Changes
- **修复 `runtime/matrix` 串行探测** → 并发 goroutine + 独立 timeout + 短缓存，子服务慢不拖死整体
- **新增 `probe_runtime_matrix.ps1`** → 连续 100 次探测，输出 p50/p95/max/slow/timeout/fail
- **新增 `stress_simulator_events.ps1`** → 注入 2000 事件后验证 events/cockpit/state 延迟和体量
- **更新 `reproduce_backend_crash.ps1`** → 加入 runtime/matrix 和 Besu eth_blockNumber 探测
- **修复 Console Web 状态分类** → core/runtime 分开，runtime timeout 不显示为 API_FAILED
- **20 分钟长稳验证** → 替代 5 分钟 smoke

## Impact
- Affected specs: backend-crash-root-cause（补充验证）
- Affected code:
  - `apps/cloud-api-go/internal/http/handlers/runtime.go` — RuntimeMatrix 并发化 + timeout + 缓存
  - `apps/console-web/src/views/dashboard/DashboardView.vue` — 状态分类修复
  - `scripts/probe_runtime_matrix.ps1` — **NEW**
  - `scripts/stress_simulator_events.ps1` — **NEW**
  - `scripts/reproduce_backend_crash.ps1` — 更新探测范围

## ADDED Requirements

### Requirement: Runtime Matrix 并发探测
`GET /api/v1/runtime/matrix` SHALL 使用并发 goroutine 探测所有子服务，每个子服务有独立 2s timeout，结果缓存 3s。单个子服务慢不拖死整体。

#### Scenario: 子服务超时不阻塞
- **WHEN** Gateway 或 Simulator 响应超过 2 秒
- **THEN** runtime/matrix 在 2.5s 内返回（标记超时服务为 degraded）
- **AND** p95 latency < 1000ms
- **AND** max latency < 3000ms

#### Scenario: 缓存命中
- **WHEN** 连续两次请求 runtime/matrix 间隔 < 3 秒
- **THEN** 第二次直接返回缓存结果

### Requirement: Runtime Matrix 探测脚本
系统 SHALL 提供 `probe_runtime_matrix.ps1` 连续探测 runtime/matrix 100 次并输出统计。

#### Scenario: 100 次探测通过
- **WHEN** 执行 `probe_runtime_matrix.ps1`
- **THEN** 输出 p50/p95/max latency、slow count (>3000ms)、timeout count (>8000ms)、fail count
- **AND** body_size_kb 稳定

### Requirement: Simulator 事件压力测试
系统 SHALL 提供 `stress_simulator_events.ps1` 注入 2000 个事件后验证性能。

#### Scenario: 2000 事件后性能稳定
- **WHEN** 注入 2000 个 SIGNAL_UPDATE 事件后
- **THEN** `/simulator/events?limit=50` < 500ms
- **AND** `/simulator/cockpit/state` < 500ms
- **AND** event_log 保留数不超过 MAX_EVENTS(500)
- **AND** 响应体大小稳定

### Requirement: 长稳脚本覆盖 runtime/matrix
`reproduce_backend_crash.ps1` SHALL 增加 `/api/v1/runtime/matrix` 和 Besu `eth_blockNumber` 探测。

#### Scenario: 长稳覆盖所有关键接口
- **WHEN** 执行 20 分钟长稳
- **THEN** 每轮包含 Cloud health/governance/runtime-matrix + Gateway health/profile + Simulator health/cockpit + Besu eth_blockNumber
- **AND** 输出每个接口的 p50/p95/max latency 和响应体 min/max

### Requirement: Console Web 状态分类
Console Web SHALL 正确区分 Core 和 Runtime 状态，runtime timeout 不显示为 API_FAILED。

#### Scenario: Runtime 超时单独显示
- **WHEN** Simulator 响应慢但 Cloud API 正常
- **THEN** 状态显示为 `CORE_PASS_RUNTIME_DEGRADED`
- **AND** 不显示全局 `API_FAILED`

#### Scenario: Core 故障正确显示
- **WHEN** Cloud API /health 失败
- **THEN** 状态显示为 `API_FAILED`
- **WHEN** Besu 失败
- **THEN** 状态显示为 `CHAIN_DEGRADED`

## MODIFIED Requirements

### Requirement: Runtime Matrix 返回诊断字段
`GET /api/v1/runtime/matrix` SHALL 每个子服务返回 `latency_ms` 和 `last_error` 字段。

#### Scenario: 诊断透明
- **WHEN** 前端调用 runtime/matrix
- **THEN** 每个 service 条目包含 `latency_ms`（最近一次探测耗时）
- **AND** 包含 `last_error`（最近一次错误，无则为 null）
