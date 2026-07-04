# Checklist: Replace Frontend with 3D Digital Twin Console

## 前端替换
- [x] `apps/console-web/` 已被删除并替换为 3DFront 内容
- [x] `apps/console-web/.env.development` 中 `VITE_API_BASE_URL` 包含 `/api/v1` 后缀
- [x] `apps/console-web/package.json` 存在且可运行 `npm run dev`
- [x] 旧 Next.js 文件（next.config.js, pages/, .next/）已不存在

## 登录接口对齐
- [x] `POST /api/v1/auth/login` 响应 data 包含 `access_token`（不是 `token`）
- [x] 响应 data 包含 `token_type: "bearer"`
- [x] 响应 data.user 包含 `permissions` 数组字段
- [x] 前端使用 `aegisdrive_3d_token` localStorage key 存储 token

## 缺失路由 — Auth
- [x] `POST /api/v1/auth/logout` 返回 200
- [x] `GET /api/v1/auth/users` 返回 200
- [x] `POST /api/v1/auth/users` 返回 200
- [x] `GET /api/v1/auth/permissions` 返回 200

## 缺失路由 — Fleet
- [x] `GET /api/v1/fleet/status` 返回 200 含聚合统计数据
- [x] `GET /api/v1/fleet/ota-distribution` 返回 200
- [x] `GET /api/v1/fleet/security-stream` 返回 200

## 缺失路由 — Chain
- [x] `GET /api/v1/chain/contracts` 返回 200
- [x] `GET /api/v1/chain/block/latest` 返回 200
- [x] `GET /api/v1/chain/tx/{txHash}` 返回 200
- [x] `GET /api/v1/chain/peers` 返回 200
- [x] `GET /api/v1/chain/metrics/summary` 返回 200

## 缺失路由 — Besu
- [x] `GET /api/v1/besu/client-version` 返回 200
- [x] `GET /api/v1/besu/network` 返回 200
- [x] `GET /api/v1/besu/block/latest` 返回 200
- [x] `GET /api/v1/besu/peers` 返回 200
- [x] `GET /api/v1/besu/validators` 返回 200
- [x] `GET /api/v1/besu/pending-votes` 返回 200
- [x] `GET /api/v1/besu/permissioning/nodes` 返回 200
- [x] `GET /api/v1/besu/permissioning/accounts` 返回 200
- [x] `GET /api/v1/besu/metrics/summary` 返回 200
- [x] `POST /api/v1/besu/permissioning/nodes/propose-add` 返回 200
- [x] `POST /api/v1/besu/permissioning/nodes/propose-remove` 返回 200

## 缺失路由 — Governance
- [x] `GET /api/v1/governance/entities` 返回 200
- [x] `GET /api/v1/governance/identities` 返回 200
- [x] `GET /api/v1/governance/identities/{entityId}` 返回 200
- [x] `GET /api/v1/governance/trusted-nodes` 返回 200
- [x] `GET /api/v1/governance/authorizations` 返回 200
- [x] `GET /api/v1/governance/authorizations/expiring` 返回 200
- [x] `GET /api/v1/governance/authorizations/{grantId}` 返回 200
- [x] `GET /api/v1/governance/revocations` 返回 200
- [x] `GET /api/v1/governance/trust-view` 返回 200
- [x] `POST /api/v1/governance/publishers/authorize` 返回 200
- [x] `POST /api/v1/governance/vehicles/authorize` 返回 200

## 缺失路由 — Evidence
- [x] `GET /api/v1/evidence/status` 返回 200
- [x] `GET /api/v1/evidence/batches` 返回 200
- [x] `GET /api/v1/evidence/pending` 返回 200
- [x] `POST /api/v1/evidence/batch-anchor` 返回 200
- [x] `POST /api/v1/evidence/recover-pending` 返回 200
- [x] `POST /api/v1/evidence/tamper-check` 返回 200

## 缺失路由 — OTA
- [x] `POST /api/v1/ota/access-grants` 返回 200
- [x] `GET /api/v1/ota/campaigns` 返回 200
- [x] `POST /api/v1/ota/campaigns` 返回 200
- [x] `GET /api/v1/ota/campaigns/{campaignId}` 返回 200
- [x] `POST /api/v1/ota/campaigns/{campaignId}/start` 返回 200
- [x] `POST /api/v1/ota/campaigns/{campaignId}/pause` 返回 200
- [x] `POST /api/v1/ota/campaigns/{campaignId}/revoke` 返回 200
- [x] `GET /api/v1/ota/releases/{releaseId}/chunks` 返回 200

## Docker & 构建
- [x] `go build ./...` 编译通过
- [x] Docker compose 启动后 cloud-api 服务健康
- [x] 前端 Vite dev server Dockerfile 已创建
- [x] 前端可通过 nginx 转发访问 Go 后端 API（console-web VITE_API_BASE_URL=/api/v1 相对路径）
