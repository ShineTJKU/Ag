# Backend Crash Root Cause Analysis & Stability Fix Spec

## Why
AegisDrive 运行一段时间后后端会崩溃或部分服务不可用。Console Web 出现 API_FAILED / TIMEOUT。Gateway / Simulator / Cloud API 可能某个服务掉线。目前根因未找到，不能仅靠重启服务临时绕过。

## What Changes
- 定位具体崩溃服务、时间点、崩溃前最后请求、崩溃日志
- 排查 Simulator event_log 无限增长
- 排查 Gateway Cloud profile 拉取阻塞
- 排查 Cloud API health 过重
- 排查 Console Web 高频轮询拖垮后端
- 排查 PowerShell 启动方式导致服务假运行
- 新增带日志的启动脚本（Gateway / Simulator / Runtime）
- 新增崩溃复现脚本（20 分钟长稳）
- 新增端口检查脚本
- 修复所有已发现的根因
- 补 watchdog / health / 日志

## Impact
- Affected specs: fix-frontend-functionality, frontend-console-final（依赖后端稳定性）
- Affected code:
  - `apps/cloud-api-go/internal/http/handlers/` — health 轻量化
  - `apps/gateway-cpp/src/cloud_profile_client.cpp` — Cloud profile cache + timeout
  - `apps/gateway-cpp/src/gateway_api_routes.cpp` — health 轻量化
  - `apps/vehicle-simulator/src/event_log.py` — event 上限
  - `apps/vehicle-simulator/src/main.py` — events limit + state 瘦身
  - `apps/console-web/src/views/dashboard/` — 轮询频率降低
  - `apps/console-web/src/stores/` — 请求去重 + allSettled
  - `scripts/run_gateway_with_logs.ps1` — **NEW**
  - `scripts/run_simulator_with_logs.ps1` — **NEW**
  - `scripts/reproduce_backend_crash.ps1` — **NEW**
  - `scripts/check_runtime_ports.ps1` — **NEW**

## ADDED Requirements

### Requirement: 后端服务状态可观测
系统 SHALL 通过日志文件和端口检查快速定位哪一个服务崩溃。

#### Scenario: 服务崩溃可观测
- **WHEN** 任何后端服务（Cloud API / Gateway / Simulator / Besu / MySQL）异常退出
- **THEN** 对应的日志文件记录退出码和最后 20 个请求
- **AND** `check_runtime_ports.ps1` 可快速输出端口占用/进程存活状态表

### Requirement: 崩溃复现与长稳验证
系统 SHALL 提供自动化脚本在 20 分钟内复现后端崩溃。

#### Scenario: 长稳测试通过
- **WHEN** 执行 `reproduce_backend_crash.ps1 -DurationMinutes 20`
- **THEN** 每 5 秒轮询所有服务 health + 执行轻量业务操作
- **AND** 输出 CSV 日志和 summary 报告
- **AND** 若 20 分钟无崩溃，输出 LONGRUN_SMOKE_PASS

### Requirement: Simulator events 不无限增长
Simulator event_log SHALL 限制最大事件数量，防止响应体无限增大。

#### Scenario: Events 上限
- **WHEN** Simulator 运行超过 2000 个事件
- **THEN** event_log 保留最近 500 条（旧事件自动丢弃）
- **AND** `/simulator/events` 默认 limit=100
- **AND** `/simulator/cockpit/state` 只返回最近 30 条事件
- **AND** 响应时间 < 500ms

### Requirement: Gateway Cloud profile 不阻塞
Gateway Cloud profile 拉取 SHALL 有超时和缓存，不可用时不阻塞请求。

#### Scenario: Cloud 不可用降级
- **WHEN** Cloud API 响应超时或不可达
- **THEN** Gateway 返回 DEGRADED 状态（不伪造 ACTIVE）
- **AND** 请求在 2 秒内返回（不卡死）
- **AND** profile 缓存 TTL 5 秒

#### Scenario: Health 轻量
- **WHEN** `/gateway/health` 被调用
- **THEN** 不同步拉取 Cloud profile
- **AND** 返回 profile_source、profile_age_ms、cloud_latency_ms、last_error

### Requirement: Cloud API health 轻量化
Cloud API health 端点 SHALL 快速返回，不因单个依赖慢而整体超时。

#### Scenario: 依赖部分降级
- **WHEN** Besu RPC 或 MySQL 响应慢
- **THEN** `/health` 在 2 秒内返回（标记对应依赖为 degraded）
- **AND** `/health/governance` 每个依赖有独立 timeout（2 秒）
- **AND** 健康检查结果缓存 3 秒

### Requirement: 前端轮询不拖垮后端
Console Web SHALL 以合理频率轮询后端，避免高频请求。

#### Scenario: 轮询频率控制
- **WHEN** Dashboard 页面处于活跃状态
- **THEN** 健康检查轮询间隔 >= 5 秒
- **AND** 同类请求未完成时不重复发送
- **AND** 页面隐藏时暂停轮询
- **AND** 多接口使用 Promise.allSettled 而非 Promise.all

### Requirement: 启动脚本可靠
启动脚本 SHALL 确保服务正确启动并传递环境变量，失败时有明确提示。

#### Scenario: 启动前检查
- **WHEN** 执行 `run_gateway_with_logs.ps1`
- **THEN** 先杀掉旧进程、检查端口占用
- **AND** 明确设置 AEGIS_CLOUD_BASE_URL=http://127.0.0.1:8000
- **AND** 启动后轮询 health 确认可用
- **AND** 失败时打印日志而非静默失败

## MODIFIED Requirements

### Requirement: Gateway profile 诊断信息
`GET /gateway/profile` SHALL 返回诊断字段：`profile_source`, `profile_age_ms`, `cloud_latency_ms`, `last_error`。

#### Scenario: Profile 诊断
- **WHEN** 前端调用 `/gateway/profile`
- **THEN** 返回 profile_source（CLOUD_API / PROFILE_PATH / DEGRADED）
- **AND** 返回 cloud_latency_ms（最近一次 Cloud 请求耗时）
- **AND** 返回 last_error（最近一次 Cloud 请求错误信息，无则为 null）
