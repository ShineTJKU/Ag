# Replace Frontend with 3D Digital Twin Console Spec

## Why
用户提供了新的 Vue 3 + Three.js 数字孪生前端（3DFront.zip），需要替换现有的 Next.js 前端（apps/console-web）。新前端包含丰富的 3D 可视化、ECharts 图表和车队管理界面，但 API 接口调用了许多 Go 后端尚未实现的端点，需要补齐后端路由。

## What Changes
- **BREAKING**: 删除 `apps/console-web`（Next.js），替换为 3DFront（Vue 3 + Vite）
- 修复前端环境配置（API base URL 对齐）
- 修改 Go 登录接口返回格式（`token` → `access_token`，增加 `token_type`、`permissions` 字段）
- 补齐 Go 后端缺失的 50+ 条 API 路由（stub/代理实现）
- 更新 Docker compose（console-web 服务改用 Vite dev/build）

## Impact
- Affected specs: frontend-console-final（被替换）
- Affected code:
  - `apps/console-web/` → 替换为 3DFront
  - `apps/cloud-api-go/internal/http/handlers/auth.go` — 修改登录响应格式
  - `apps/cloud-api-go/internal/http/router.go` — 新增 50+ 路由
  - `apps/cloud-api-go/internal/http/handlers/` — 新增 chain.go, besu.go, fleet_status.go, governance.go, ota_extra.go, evidence_extra.go
  - `infra/docker/docker-compose.platform-cloudchain.yml` — 更新 console-web 配置
  - `.env.development` — 修复 API base URL

## ADDED Requirements

### Requirement: 前端替换
系统 SHALL 使用新的 Vue 3 + Vite + Three.js 前端替换现有 Next.js 前端。

#### Scenario: 前端启动
- **WHEN** 用户执行 `npm run dev` 在 3DFront 目录
- **THEN** Vite dev server 启动在 5173 端口，代理 `/api` 到 Go 后端

### Requirement: API 接口对齐
Go 后端 SHALL 返回前端期望的响应格式，并提供所有前端调用的 API 端点。

#### Scenario: 登录接口对齐
- **WHEN** 前端调用 `POST /api/v1/auth/login` 携带 `{username, password}`
- **THEN** 响应 data 包含 `access_token`（不是 `token`）、`token_type: "bearer"`、`user.permissions` 字段

#### Scenario: 缺失路由补齐
- **WHEN** 前端调用任意在 API 文档中定义的端点
- **THEN** Go 后端返回 200 且包含合理的 stub 数据（非 404）
