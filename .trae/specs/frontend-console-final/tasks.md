# Tasks: Frontend Console Final Refactor

- [X] Task 1: 补齐 Reports API 后端
  - [X] 1.1 修改 `reports.go`：`LatestReport` 读取 `reports/GO_FINAL/` 目录返回真实报告列表
  - [X] 1.2 修改 `reports.go`：`ListTestRuns` 返回验证脚本运行记录
  - [X] 1.3 添加 `GET /api/v1/reports/files/{filename}` 端点返回单个报告内容
  - [X] 1.4 `go build` + Docker 重建 + curl 验证

- [X] Task 2: 前端 API Client 统一
  - [X] 2.1 创建 `lib/api/client.ts` — 统一 fetch 封装（token、request_id、错误处理）
  - [X] 2.2 创建 `lib/api/auth.ts` — login, me, roles
  - [X] 2.3 创建 `lib/api/system.ts` — health, database, storage, chain
  - [X] 2.4 创建 `lib/api/ota.ts` — releases CRUD, upload, publish, revoke
  - [X] 2.5 创建 `lib/api/evidence.ts` — events, verify-chain, anchor
  - [X] 2.6 创建 `lib/api/audit.ts` — governance audit logs
  - [X] 2.7 创建 `lib/api/fleet.ts` — vehicles, gateways, topology
  - [X] 2.8 创建 `lib/api/reports.ts` — latest, runs, files

- [X] Task 3: 登录页面与 Auth 状态管理
  - [X] 3.1 创建/重构 Login 页面（`app/login/page.tsx`）
  - [X] 3.2 创建 Auth Store（Zustand）— token 持久化、自动恢复
  - [X] 3.3 创建 Auth Guard — 401 自动跳转登录、无权限隐藏按钮
  - [X] 3.4 创建 Shell/Layout 组件 — 侧边栏导航 + 用户信息

- [X] Task 4: Dashboard 总览页面
  - [X] 4.1 创建 Dashboard 页面（`app/(protected)/dashboard/page.tsx`）
  - [X] 4.2 系统健康卡片组（Go API、MySQL、MinIO、Besu、Gateway）
  - [X] 4.3 统计卡片组（OTA releases、Evidence events、Audit logs）
  - [X] 4.4 最新 anchor 信息（tx_hash、block_number）
  - [X] 4.5 Go Cloud API Migration 状态摘要

- [X] Task 5: Go Cloud API Migration 页面 + OTA 页面
  - [X] 5.1 创建 Migration 页面（`app/(protected)/migration/page.tsx`）
  - [X] 5.2 创建 OTA 加密发布页面（`app/(protected)/ota/page.tsx`）— 列表 + 上传 + 详情
  - [X] 5.3 Release 操作（publish、revoke、view manifest、view chunks）
  - [X] 5.4 加密元数据展示（plaintext vs encrypted hash 对比）

- [X] Task 6: A/B Slot + Gateway Pipeline 页面
  - [X] 6.1 创建 A/B Slot 可视化页面（`app/(protected)/slots/page.tsx`）
  - [X] 6.2 创建 Gateway Install Pipeline 页面（`app/(protected)/pipeline/page.tsx`）
  - [X] 6.3 Pipeline 步骤状态展示（KEY_GRANT → DECRYPT → SLOT → EVIDENCE → SUCCESS）

- [X] Task 7: Evidence + Key Management + Audit + Reports 页面
  - [X] 7.1 创建 Evidence & Anchor 页面（`app/(protected)/evidence/page.tsx`）
  - [X] 7.2 创建 Key Management Audit 页面（`app/(protected)/keys/page.tsx`）
  - [X] 7.3 创建 Audit Logs 页面（`app/(protected)/audit/page.tsx`）— 过滤/搜索
  - [X] 7.4 创建 Reports 页面（`app/(protected)/reports/page.tsx`）— 6 份报告列表 + 详情

- [X] Task 8: Fleet Topology 页面
  - [X] 8.1 创建 Fleet Topology 页面（`app/(protected)/fleet/page.tsx`）
  - [X] 8.2 车辆/网关列表 + 绑定关系 + 运行状态

- [X] Task 9: UI 风格统一与安全加固
  - [X] 9.1 深色科技风全局样式（卡片、状态颜色、等宽字体）
  - [X] 9.2 Loading/Error/Empty 状态组件
  - [X] 9.3 前端 Secret Scan — 确保无 token/key/password 泄露
  - [X] 9.4 移除所有硬编码 PASS/mock 数据

- [X] Task 10: 生成 API 文档
  - [X] 10.1 创建 `docs/API_REFERENCE.md` — 41 条 API 完整文档
  - [X] 10.2 包含请求/响应示例、认证要求、错误码

- [X] Task 11: 删除 Python 后端
  - [X] 11.1 确认所有功能已迁移到 Go Cloud API
  - [X] 11.2 删除 `apps/cloud-api/` 目录
  - [X] 11.3 更新 Docker compose 移除 Python 相关配置（10 个 compose 文件更新 + healthcheck 迁移）
  - [X] 11.4 修复 qbft-init / cloud-chain-init 使用 python:3.12-slim 独立镜像

- [X] Task 12: 前端构建验证 + 报告
  - [X] 12.1 `npm run build` 成功（30 pages, exit 0）
  - [X] 12.2 `npm run lint` 通过（tsc --noEmit, exit 0）
  - [X] 12.3 前端 API smoke test（FRONT-001 ~ FRONT-014 全部通过）
  - [X] 12.4 修复 Fleet API 表结构不匹配（vehicles/gateways 采用实际 DB schema）
  - [X] 12.5 生成 `FRONTEND_CONSOLE_FINAL_REPORT.md`

# Task Dependencies
- Task 2 → Task 3 → Task 4
- Task 1, 2 → Task 5, 6, 7, 8 (可并行)
- Task 5, 6, 7, 8 → Task 9
- Task 5, 6, 7, 8 → Task 10
- All above → Task 11 → Task 12
