# Frontend Console Final Refactor Spec

## Why
Go Cloud API 已完全接管后端（42 条 API 路由），但前端 `apps/console-web`（Next.js 14 + React 18 + TypeScript）尚未对接真实 API，且 Reports API 仍为占位符。需要完成前端工程化重构，实现完整的 AegisDrive 控制台，并生成 API 文档，最终删除 Python 后端。

## What Changes

### 前端改造（主要）
- 统一 API Client（`lib/api/` 模块化）
- 登录/权限页面（JWT + RBAC）
- Dashboard 总览页面（系统健康、迁移状态、OTA/Evidence/Audit 统计）
- Go Cloud API Migration 页面
- OTA AES-GCM 加密发布管理页面
- A/B Slot 可视化页面
- C++ Gateway Install Pipeline 页面
- Evidence & Anchor 页面
- Key Management Audit 页面
- Audit Logs 页面
- Final Reports 页面
- Fleet/Vehicle/Gateway Topology 页面
- 深色科技风 UI，卡片式布局，统一状态颜色

### 后端补齐（最小化）
- **Reports API**：`GET /api/v1/reports/latest` 读取 `reports/GO_FINAL/` 目录返回真实报告数据
- **Reports API**：`GET /api/v1/reports/runs` 返回真实运行记录
- 不修改核心业务逻辑（OTA、Evidence、Auth、Key Grant）

### API 文档
- 生成 `docs/API_REFERENCE.md` 完整 Go Cloud API 接口文档

### Python 后端清理
- 删除 `apps/cloud-api/` Python FastAPI 后端目录 **BREAKING**
- 保留 `scripts/` 中的 Python 测试脚本
- 保留 `apps/signal-hub/` 和 `apps/vehicle-digital-twin/`

## Impact
- Affected specs: frontend-console-final
- Affected code:
  - `apps/console-web/` — 前端主体改造
  - `apps/cloud-api-go/internal/http/handlers/reports.go` — Reports API 真实化
  - `apps/cloud-api/` — 删除
  - `docs/API_REFERENCE.md` — 新建

## ADDED Requirements

### Requirement: Unified API Client
前端 SHALL 拥有模块化 API Client，统一处理认证、错误、请求格式。

#### Scenario: All API calls go through unified client
- **WHEN** 任何页面发起 API 请求
- **THEN** 请求经过统一的 `apiGet/apiPost` 函数，自动附加 Bearer token、request_id，统一解析 `success/code/message/data` 响应格式

### Requirement: Login & RBAC
前端 SHALL 实现完整的登录认证和基于 RBAC 的权限控制。

#### Scenario: User login with valid credentials
- **WHEN** 用户输入正确的用户名和密码
- **THEN** 系统返回 JWT token，前端存储并跳转到 Dashboard

#### Scenario: Token expired or 401
- **WHEN** API 返回 401
- **THEN** 前端自动跳转到登录页

### Requirement: Dashboard
前端 SHALL 展示系统总览 Dashboard，所有数据来自真实 API。

#### Scenario: Dashboard loads with real-time health data
- **WHEN** 用户访问 Dashboard
- **THEN** 页面展示 Go Cloud API、MySQL、MinIO、Besu、C++ Gateway 健康状态，统计 OTA/Evidence/Audit 数量

### Requirement: OTA AES-GCM 页面
前端 SHALL 提供 OTA 加密发布管理页面。

#### Scenario: Upload and manage encrypted OTA releases
- **WHEN** 管理员上传固件并创建加密发布
- **THEN** 页面展示 plaintext/encrypted hash 对比、chunk 列表、key grant 状态

### Requirement: Evidence & Anchor 页面
前端 SHALL 展示完整的证据链和 Besu 锚定状态。

#### Scenario: View anchored evidence with real tx_hash
- **WHEN** 用户查看证据详情
- **THEN** tx_hash 可复制，block_number 真实显示，ANCHORED 仅在有真实 tx_hash 时显示

### Requirement: Reports API (Backend)
Go Cloud API SHALL 从 `reports/GO_FINAL/` 目录读取并返回真实报告数据。

#### Scenario: Get latest report
- **WHEN** 请求 `GET /api/v1/reports/latest`
- **THEN** 返回最新的 FINAL_BACKEND_GATEWAY_INTEGRATION_CLOSURE_REPORT.md 的解析摘要

### Requirement: Python Backend Removal
删除 `apps/cloud-api/` Python FastAPI 后端目录。

#### Scenario: Python backend no longer exists
- **WHEN** 检查 `apps/cloud-api/` 目录
- **THEN** 目录不存在，所有功能已由 Go Cloud API 接管
