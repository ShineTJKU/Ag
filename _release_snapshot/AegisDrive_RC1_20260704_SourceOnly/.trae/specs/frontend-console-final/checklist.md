# Checklist: Frontend Console Final Refactor

## 后端补齐
- [X] Reports API GET /api/v1/reports/latest 返回真实数据
- [X] Reports API GET /api/v1/reports/runs 返回真实记录
- [X] Reports API GET /api/v1/reports/files/{filename} 返回报告内容
- [X] go build + Docker 重建成功

## API Client
- [X] `lib/api/client.ts` 统一 fetch 封装
- [X] `lib/api/auth.ts` 认证 API
- [X] `lib/api/system.ts` 系统健康 API
- [X] `lib/api/ota.ts` OTA API
- [X] `lib/api/evidence.ts` Evidence API
- [X] `lib/api/audit.ts` Audit API
- [X] `lib/api/fleet.ts` Fleet API
- [X] `lib/api/reports.ts` Reports API

## 登录与权限
- [X] Login 页面可用（POST /api/v1/auth/login → 存储 token）
- [X] Token 持久化，刷新页面保持登录
- [X] 401 自动跳转登录页
- [X] RBAC 权限按钮控制
- [X] 密码输入框 type=password

## 页面完整性
- [X] Dashboard 页面（系统健康 + 统计 + anchor 信息）
- [X] Go Cloud API Migration 页面
- [X] OTA 加密发布页面（列表/上传/详情/操作）
- [X] A/B Slot 可视化页面
- [X] Gateway Install Pipeline 页面
- [X] Evidence & Anchor 页面
- [X] Key Management Audit 页面
- [X] Audit Logs 页面（过滤/搜索）
- [X] Reports 页面（6 份报告）
- [X] Fleet Topology 页面

## UI 质量
- [X] 深色科技风，卡片式布局
- [X] 状态颜色统一（PASS=绿, FAIL=红, PARTIAL=黄, PLANNED=蓝）
- [X] Loading/Error/Empty 状态处理
- [X] hash 字段等宽字体，tx_hash 可复制
- [X] 所有数据来自真实 API，无 mock/硬编码

## 安全
- [X] 无 console.log token
- [X] 无页面展示 key_material_b64
- [X] 无页面展示 raw AES key/private key
- [X] 前端源码无硬编码 token/password/key

## API 文档
- [X] `docs/API_REFERENCE.md` 存在且完整（41 条路由）

## Python 后端清理
- [X] `apps/cloud-api/` 目录已删除
- [X] 所有功能已由 Go Cloud API 接管
- [X] Docker compose 无 Python 残留（10 个 compose 文件已更新）
- [X] qbft-init / cloud-chain-init 改用 python:3.12-slim 独立镜像

## 构建验证
- [X] `npm run build` 成功（exit 0, 30 pages）
- [X] `npm run lint` 通过（tsc --noEmit, exit 0）
- [X] 前端 API smoke test 通过（FRONT-001 ~ FRONT-014）
- [X] Fleet API 表结构修复（vehicles/gateways 使用实际 DB schema）
- [X] `FRONTEND_CONSOLE_FINAL_REPORT.md` 已生成
