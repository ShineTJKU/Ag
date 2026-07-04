# Tasks: Replace Frontend with 3D Digital Twin Console

- [x] **Task 1: 删除旧前端并部署 3DFront**
  - [x] 1.1 删除 `apps/console-web/` 整个目录
  - [x] 1.2 解压 `3DFront.zip` 内容到 `apps/console-web/`
  - [x] 1.3 修复 `.env.development`：`VITE_API_BASE_URL=http://127.0.0.1:8000/api/v1`

- [x] **Task 2: 修复 Go 登录响应格式**
  - [x] 2.1 LoginResponse 增加 `access_token`、`token_type`、`permissions` 字段
  - [x] 2.2 `handlers/auth.go` Login handler 返回新格式

- [x] **Task 3: 补齐 Auth 模块缺失路由**（4 条）
  - [x] 3.1 `POST /api/v1/auth/logout` — 清除 token（stub 返回 `{message: "logged out"}`）
  - [x] 3.2 `GET /api/v1/auth/users` — 用户列表
  - [x] 3.3 `POST /api/v1/auth/users` — 创建用户
  - [x] 3.4 `GET /api/v1/auth/permissions` — 权限列表

- [x] **Task 4: 补齐 Fleet 模块缺失路由**（3 条）
  - [x] 4.1 `GET /api/v1/fleet/status` — 车队状态聚合（含车辆/网关在线统计、OTA 进度）
  - [x] 4.2 `GET /api/v1/fleet/ota-distribution` — OTA 分发状态列表
  - [x] 4.3 `GET /api/v1/fleet/security-stream` — 安全事件流

- [x] **Task 5: 补齐 Chain 模块缺失路由**（5 条）
  - [x] 5.1 `GET /api/v1/chain/contracts` — 合约列表（stub）
  - [x] 5.2 `GET /api/v1/chain/block/latest` — 最新区块（stub）
  - [x] 5.3 `GET /api/v1/chain/tx/{txHash}` — 交易详情（stub）
  - [x] 5.4 `GET /api/v1/chain/peers` — 节点列表（stub）
  - [x] 5.5 `GET /api/v1/chain/metrics/summary` — 链指标摘要（stub）

- [x] **Task 6: 补齐 Besu 联盟链模块缺失路由**（11 条，全部 stub）
  - [x] 6.1 `GET /api/v1/besu/client-version`
  - [x] 6.2 `GET /api/v1/besu/network`
  - [x] 6.3 `GET /api/v1/besu/block/latest`
  - [x] 6.4 `GET /api/v1/besu/peers`
  - [x] 6.5 `GET /api/v1/besu/validators`
  - [x] 6.6 `GET /api/v1/besu/pending-votes`
  - [x] 6.7 `GET /api/v1/besu/permissioning/nodes`
  - [x] 6.8 `GET /api/v1/besu/permissioning/accounts`
  - [x] 6.9 `GET /api/v1/besu/metrics/summary`
  - [x] 6.10 `POST /api/v1/besu/permissioning/nodes/propose-add`
  - [x] 6.11 `POST /api/v1/besu/permissioning/nodes/propose-remove`

- [x] **Task 7: 补齐 Governance 模块缺失路由**（11 条）
  - [x] 7.1 `GET /api/v1/governance/entities` — 治理实体列表
  - [x] 7.2 `GET /api/v1/governance/identities` — 身份列表
  - [x] 7.3 `GET /api/v1/governance/identities/{entityId}` — 身份详情
  - [x] 7.4 `GET /api/v1/governance/trusted-nodes` — 可信节点列表
  - [x] 7.5 `GET /api/v1/governance/authorizations` — 授权列表
  - [x] 7.6 `GET /api/v1/governance/authorizations/expiring` — 即将过期授权
  - [x] 7.7 `GET /api/v1/governance/authorizations/{grantId}` — 授权详情
  - [x] 7.8 `GET /api/v1/governance/revocations` — 吊销记录
  - [x] 7.9 `GET /api/v1/governance/trust-view` — 信任视图
  - [x] 7.10 `POST /api/v1/governance/publishers/authorize` — 授权发布者
  - [x] 7.11 `POST /api/v1/governance/vehicles/authorize` — 授权车辆

- [x] **Task 8: 补齐 Evidence 模块缺失路由**（6 条）
  - [x] 8.1 `GET /api/v1/evidence/status` — 证据链状态摘要
  - [x] 8.2 `GET /api/v1/evidence/batches` — 证据批次列表
  - [x] 8.3 `GET /api/v1/evidence/pending` — 待锚定事件
  - [x] 8.4 `POST /api/v1/evidence/batch-anchor` — 批量锚定
  - [x] 8.5 `POST /api/v1/evidence/recover-pending` — 恢复待锚定
  - [x] 8.6 `POST /api/v1/evidence/tamper-check` — 防篡改检测

- [x] **Task 9: 补齐 OTA 模块缺失路由**（8 条）
  - [x] 9.1 `POST /api/v1/ota/access-grants` — 创建访问授权
  - [x] 9.2 `GET /api/v1/ota/campaigns` — 活动列表
  - [x] 9.3 `POST /api/v1/ota/campaigns` — 创建活动
  - [x] 9.4 `GET /api/v1/ota/campaigns/{campaignId}` — 活动详情
  - [x] 9.5 `POST /api/v1/ota/campaigns/{campaignId}/start` — 启动活动
  - [x] 9.6 `POST /api/v1/ota/campaigns/{campaignId}/pause` — 暂停活动
  - [x] 9.7 `POST /api/v1/ota/campaigns/{campaignId}/revoke` — 撤销活动
  - [x] 9.8 `GET /api/v1/ota/releases/{releaseId}/chunks` — 分块列表（非 {index}）

- [x] **Task 10: Docker 配置更新**
  - [x] 10.1 更新 `infra/docker/docker-compose.platform-cloudchain.yml` 中 console-web 服务为 Vite dev
  - [x] 10.2 确保 console-web 的 nginx 正确转发 `/api` 到 Go 后端

- [x] **Task 11: 构建验证与 API smoke test**
  - [x] 11.1 编译 Go 后端 `go build ./...` — PASS
  - [x] 11.2 Docker 启动 cloud-api 并通过 health check
  - [x] 11.3 验证所有新增路由返回 200 — 47/47 PASS
  - [x] 11.4 验证登录接口返回新响应格式（access_token + token_type + permissions）— PASS

# Task Dependencies
- Task 1（前端替换）无依赖，可首先执行
- Task 2（登录响应格式）无依赖，和 Task 1 可并行
- Task 3-9（补齐路由）依赖 Task 2 了解 handler 注册模式，但彼此之间可并行
- Task 10（Docker）依赖 Task 1
- Task 11（构建验证）依赖 Task 1-10 全部完成
