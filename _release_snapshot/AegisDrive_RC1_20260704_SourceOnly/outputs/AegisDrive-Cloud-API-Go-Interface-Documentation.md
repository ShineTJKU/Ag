# AegisDrive 云 API（Go）接口文档

> **版本号**: v1.0.0  
> **文档生成日期**: 2026-06-23  
> **适用后端项目**: `apps/cloud-api-go`  
> **路由框架**: `github.com/go-chi/chi/v5`  
> **认证方式**: JWT Bearer Token (HS256)  

---

## 1. 基础信息

### 1.1 Base URL

```text
http://<host>:8000/api/v1
```

顶层健康检查接口位于：

```text
http://<host>:8000/health
```

服务默认监听端口 `8000`（可通过环境变量 `SERVER_PORT` 覆盖）。

### 1.2 全局请求头

| 名称 | 是否必填 | 说明 |
|------|----------|------|
| `Content-Type` | 视接口而定 | JSON 接口通常使用 `application/json`；文件上传使用 `multipart/form-data`；二进制下载使用 `application/octet-stream` |
| `Authorization` | 仅受保护接口 | 格式 `Bearer <jwt_token>` |
| `X-Request-ID` | 否 | 请求追踪 ID（Chi 中间件自动生成） |

### 1.3 全局认证说明

- 所有路由均通过 `Authorization: Bearer <token>` 头携带 JWT。
- JWT 使用 **HMAC-SHA256 (HS256)** 签名，密钥来自环境变量 `JWT_SECRET`（默认值为 `aegisdrive-jwt-secret-dev`，生产环境必须覆盖）。
- Token 默认有效期 **24 小时**。
- 注销后，Token 的 JTI 会被加入内存撤销列表；服务重启后该列表会清空（根据代码推断，多实例部署需要共享存储机制）。
- 权限码通过 `user_roles` → `role_permissions` 关系表授予，关键权限包括：
  - `user:manage` — 用户管理
  - `ota:publish` — 发布固件
  - `ota:revoke` — 撤销固件
  - `ota:anchor` — 链上锚定固件

### 1.4 统一响应格式

```json
{
  "success": true,
  "code": "OK",
  "message": "ok",
  "data": { ... },
  "request_id": "a1b2c3d4",
  "timestamp": "2026-06-23T21:56:48+08:00"
}
```

**错误响应**：

```json
{
  "success": false,
  "code": "UNAUTHORIZED",
  "message": "missing authorization header",
  "request_id": "a1b2c3d4",
  "timestamp": "2026-06-23T21:56:48+08:00"
}
```

### 1.5 通用错误码表

| 错误码 | HTTP 状态 | 含义 |
|--------|-----------|------|
| `OK` | 200 | 成功 |
| `VALIDATION_ERROR` | 400 | 请求参数非法或必填字段缺失 |
| `UNAUTHORIZED` | 401 | 未认证、Token 无效/过期/被撤销、用户名或密码错误 |
| `FORBIDDEN` | 403 | 已认证但缺少所需权限，或资源被撤销/无绑定关系 |
| `NOT_FOUND` | 404 | 资源不存在 |
| `CONFLICT` | 409 | 资源已存在（如 vehicle_id / gateway_id / release_id 重复） |
| `INTERNAL_ERROR` | 500 | 服务器内部错误 |
| `DB_UNAVAILABLE` | 503 | 数据库连接失败 |
| `STORAGE_UNAVAILABLE` | 503 | MinIO 存储不可用或桶不存在 |
| `CHAIN_UNAVAILABLE` | 503 | Besu 区块链 RPC 不可达 |
| `V2X_QUERY_FAILED` / `V2X_SCAN_FAILED` | 500 | V2X 候选查询/扫描失败 |
| `REPORT_DIR_ERROR` | 500 | 报告目录读取失败 |
| `REPORT_FILE_NOT_FOUND` | 404 | 报告文件不存在 |
| `INVALID_FILENAME` | 400 | 报告文件名不合法（路径穿越防护） |

### 1.6 接口变更日志

> 待补充：建议记录每次版本迭代新增、修改、废弃的接口及字段。

---

## 2. 接口分组速查

| 分组 | 接口数量 | 认证要求 |
|------|----------|----------|
| 系统与健康 | 10 | 公开 |
| 区块链查询 | 5 | 公开 |
| Besu 区块链客户端 | 11 | 公开 |
| 认证与授权 | 8 | 部分公开 |
| 车辆与车队 | 10 | 需 JWT |
| OTA 管理 | 17 | 需 JWT / 部分网关公开 |
| 证据管理 | 10 | 需 JWT / 事件提交公开 |
| 治理 | 17 | 需 JWT |
| 运行时矩阵 | 5 | 需 JWT |
| 测试报告 | 3 | 需 JWT |
| **合计** | **96** | — |

---

## 3. 系统与健康（System & Health）

### 3.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/health` | 顶层健康检查 | 公开 |
| GET | `/api/v1/system/health` | 系统健康详情 | 公开 |
| GET | `/api/v1/database/status` | 数据库状态 | 公开 |
| GET | `/api/v1/storage/status` | MinIO 存储状态 | 公开 |
| GET | `/api/v1/chain/status` | 区块链 RPC 状态 | 公开 |
| GET | `/api/v1/chain/contracts` | 已部署合约地址列表 | 公开 |
| GET | `/api/v1/chain/block/latest` | 最新区块详情 | 公开 |
| GET | `/api/v1/chain/tx/{txHash}` | 交易详情查询 | 公开 |
| GET | `/api/v1/chain/peers` | 链上对等节点 | 公开 |
| GET | `/api/v1/chain/metrics/summary` | 链上指标摘要 | 公开 |
| GET | `/api/v1/system/topology` | 系统拓扑统计 | 公开 |

---

### 3.2 GET `/health` — 顶层健康检查

**接口描述**：返回服务基础健康状态，供负载均衡器或监控探针使用。

**请求参数**：无

**成功响应**：

```json
{
  "success": true,
  "code": "OK",
  "message": "ok",
  "data": {
    "status": "healthy",
    "service_name": "AegisDrive Go Cloud API",
    "project": "AegisDrive",
    "platform": "Blockchain-Anchored Vehicle Security Platform",
    "chain_network": "AegisDrive Besu QBFT Permissioned Network"
  },
  "request_id": "...",
  "timestamp": "..."
}
```

**错误响应**：服务异常时可能返回 500 `INTERNAL_ERROR`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/health
```

---

### 3.3 GET `/api/v1/system/health` — 系统健康详情

**接口描述**：检查数据库、MinIO 存储、Besu 链、迁移表等子系统健康状态。

**请求参数**：无

**成功响应**：

```json
{
  "success": true,
  "code": "OK",
  "data": {
    "status": "healthy",
    "service_name": "AegisDrive Go Cloud API",
    "go_version": "go1.22.x",
    "uptime": "2h30m0s",
    "components": {
      "database": {"status": "healthy", "latency_ms": 2},
      "storage": {"status": "healthy", "bucket": "aegisdrive-ota", "latency_ms": 5},
      "chain": {"status": "healthy", "rpc_url": "http://127.0.0.1:8545", "chain_id": "20261209", "block_number": "0x...", "latency_ms": 10},
      "migrations": {"status": "healthy", "count": 26}
    }
  }
}
```

**错误响应**：当任一组件不可用时 `status` 为 `degraded`，对应组件携带 `error` 字段。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/system/health
```

---

### 3.4 GET `/api/v1/database/status` — 数据库状态

**接口描述**：执行 `SELECT 1` 验证 MySQL 连通性。

**成功响应**：`data` 包含 `status: "connected"` 和 `result: 1`。

**错误响应**：503 `DB_UNAVAILABLE`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/database/status
```

---

### 3.5 GET `/api/v1/storage/status` — 存储状态

**接口描述**：检查 MinIO 桶是否存在及可达。

**成功响应**：`data` 包含 `status: "connected"`、`bucket`、`exists: true`。

**错误响应**：503 `STORAGE_UNAVAILABLE`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/storage/status
```

---

### 3.6 GET `/api/v1/chain/status` — 区块链状态

**接口描述**：检查 Besu RPC 连通性并返回链 ID、最新区块号。

**成功响应**：

```json
{
  "success": true,
  "data": {
    "status": "connected",
    "chain_mode": "local",
    "chain_id": "20261209",
    "rpc_url": "http://127.0.0.1:8545",
    "block_number": "0x567"
  }
}
```

**错误响应**：503 `CHAIN_UNAVAILABLE`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/chain/status
```

---

### 3.7 GET `/api/v1/chain/contracts` — 已部署合约地址

**接口描述**：返回 Besu 上已部署的 10 个智能合约名称及地址。

**成功响应**：`data` 为合约对象数组，字段：`address`、`name`、`version`、`deployed_at`、`chain_id`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/chain/contracts
```

---

### 3.8 GET `/api/v1/chain/block/latest` — 最新区块详情

**接口描述**：查询最新区块的编号、哈希、时间戳、交易数、矿工等信息。

**成功响应**：`data` 包含 `number`、`hash`、`parent_hash`、`timestamp`、`tx_count`、`gas_used`、`gas_limit`、`miner`、`connected`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/chain/block/latest
```

---

### 3.9 GET `/api/v1/chain/tx/{txHash}` — 交易详情

**接口描述**：根据交易哈希查询交易详情。

**路径参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `txHash` | string | 是 | 交易哈希（0x 开头） |

**成功响应**：`data` 包含 `hash`、`block_number`、`from`、`to`、`value`、`gas`、`gas_used`、`gas_price`、`nonce`、`input`、`status`（success/pending/reverted）、`connected`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/chain/tx/0x...
```

---

### 3.10 GET `/api/v1/chain/peers` — 链上对等节点

**接口描述**：返回 Besu 网络的对等节点数量及模拟列表。

**成功响应**：`data` 包含 `peer_count`、`peers`（数组）、`connected`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/chain/peers
```

---

### 3.11 GET `/api/v1/chain/metrics/summary` — 链上指标摘要

**接口描述**：汇总区块数、交易数、对等节点数、验证者数、平均出块时间、gas price 等。

**成功响应**：`data` 包含 `avg_block_time`、`total_blocks`、`total_tx`、`peer_count`、`validator_count`、`avg_gas_price`、`connected`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/chain/metrics/summary
```

---

### 3.12 GET `/api/v1/system/topology` — 系统拓扑统计

**接口描述**：返回车辆、网关、发布包数量及存储后端信息。

**成功响应**：

```json
{
  "success": true,
  "data": {
    "vehicles": {"total": 3},
    "gateways": {"total": 2},
    "releases": {"total": 5},
    "storage": {"backend": "minio", "bucket": "aegisdrive-ota"},
    "chain": {"mode": "local"}
  }
}
```

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/system/topology
```

---

## 4. Besu 区块链客户端（Besu Blockchain Client）

### 4.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/v1/besu/client-version` | Besu 客户端版本 | 公开 |
| GET | `/api/v1/besu/network` | 网络信息 | 公开 |
| GET | `/api/v1/besu/block/latest` | 最新区块 | 公开 |
| GET | `/api/v1/besu/peers` | 对等节点 | 公开 |
| GET | `/api/v1/besu/validators` | QBFT 验证者列表 | 公开 |
| GET | `/api/v1/besu/pending-votes` | QBFT 待处理投票 | 公开 |
| GET | `/api/v1/besu/permissioning/nodes` | 节点权限列表 | 公开 |
| GET | `/api/v1/besu/permissioning/accounts` | 账户权限列表 | 公开 |
| GET | `/api/v1/besu/metrics/summary` | 指标摘要 | 公开 |
| POST | `/api/v1/besu/permissioning/nodes/propose-add` | 提议添加节点 | 公开 |
| POST | `/api/v1/besu/permissioning/nodes/propose-remove` | 提议移除节点 | 公开 |

---

### 4.2 GET `/api/v1/besu/client-version`

**接口描述**：返回 Besu 客户端版本号。

**成功响应**：`data` 包含 `version`、`connected`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/besu/client-version
```

---

### 4.3 GET `/api/v1/besu/network`

**接口描述**：返回链 ID、网络 ID、共识协议信息。

**成功响应**：`data` 包含 `chain_id`、`network_id`、`protocol`（eth）、`consensus`（QBFT）、`connected`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/besu/network
```

---

### 4.4 GET `/api/v1/besu/block/latest`

**接口描述**：查询最新区块。

**成功响应**：`data` 包含 `number`、`hash`、`parent_hash`、`timestamp`、`tx_count`、`gas_used`、`gas_limit`、`miner`、`connected`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/besu/block/latest
```

---

### 4.5 GET `/api/v1/besu/validators`

**接口描述**：返回 QBFT 验证者地址列表。

**成功响应**：`data` 为对象数组，字段 `address`、`status`（active）。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/besu/validators
```

---

### 4.6 GET `/api/v1/besu/pending-votes`

**接口描述**：返回 QBFT 待处理投票。

**成功响应**：`data` 为投票对象数组。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/besu/pending-votes
```

---

### 4.7 GET `/api/v1/besu/permissioning/nodes` / `accounts`

**接口描述**：返回当前签名账户的权限信息（根据代码推断，onchain permissioning 可能未启用）。

**成功响应**：`data` 为对象数组，字段 `address`、`status`（allowed）。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/besu/permissioning/nodes
```

---

### 4.8 POST `/api/v1/besu/permissioning/nodes/propose-add` / `propose-remove`

**接口描述**：提议添加/移除节点白名单（根据代码推断，实际执行需要 QBFT 多数投票）。

**请求体**：

```json
{
  "enode": "enode://..."
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `enode` | string | 否 | 节点 enode 地址 |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "status": "proposed",
    "enode": "enode://...",
    "message": "node allowlist update proposed (requires QBFT majority vote)"
  }
}
```

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/besu/permissioning/nodes/propose-add \
  -H "Content-Type: application/json" \
  -d '{"enode": "enode://..."}'
```

---

## 5. 认证与授权（Authentication & Authorization）

### 5.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | `/api/v1/auth/login` | 用户登录 | 公开 |
| POST | `/api/v1/auth/logout` | 注销当前 Token | 需 JWT |
| GET | `/api/v1/auth/me` | 当前用户详情 | 需 JWT |
| GET | `/api/v1/auth/roles` | 角色列表 | 需 JWT |
| GET | `/api/v1/auth/users` | 用户列表 | 需 JWT |
| POST | `/api/v1/auth/users` | 创建用户 | 需 JWT + `user:manage` |
| PATCH | `/api/v1/auth/users/{id}/status` | 更新用户状态 | 需 JWT + `user:manage` |
| GET | `/api/v1/auth/permissions` | 权限列表 | 需 JWT |

---

### 5.2 POST `/api/v1/auth/login` — 用户登录

**接口描述**：验证用户名密码，成功后返回 JWT 及用户基本信息。

**请求头**：`Content-Type: application/json`

**请求体**：

```json
{
  "username": "admin",
  "password": "AegisDrive@123456"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `username` | string | 是 | 用户名 |
| `password` | string | 是 | 密码 |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "token_type": "bearer",
    "user": {
      "id": 1,
      "username": "admin",
      "display_name": "Administrator",
      "email": "admin@aegisdrive.local",
      "phone": "",
      "status": "ACTIVE",
      "last_login_at": "2026-06-23T21:00:00+08:00",
      "permissions": ["ota:publish", "ota:revoke", "ota:anchor", "user:manage"]
    }
  }
}
```

**错误响应**：401 `UNAUTHORIZED`（用户名或密码错误）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"AegisDrive@123456"}'
```

**注意事项**：生产环境务必使用强密码并通过 HTTPS 传输。

---

### 5.3 POST `/api/v1/auth/logout` — 注销

**接口描述**：将当前 JWT 的 JTI 加入内存撤销列表，使该 Token 立即失效。

**请求头**：`Authorization: Bearer <token>`

**请求体**：无

**成功响应**：

```json
{
  "success": true,
  "data": {
    "message": "logged out",
    "revoked": true
  }
}
```

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/auth/logout \
  -H "Authorization: Bearer <token>"
```

---

### 5.4 GET `/api/v1/auth/me` — 当前用户详情

**接口描述**：返回当前 JWT 对应的用户详情。

**请求头**：`Authorization: Bearer <token>`

**成功响应**：`data` 包含 `id`、`username`、`display_name`、`email`、`phone`、`status`、`permissions`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/auth/me \
  -H "Authorization: Bearer <token>"
```

---

### 5.5 GET `/api/v1/auth/roles` — 角色列表

**接口描述**：返回所有角色。

**成功响应**：`data` 为 `Role` 数组，字段：`id`、`role_code`、`role_name`、`status`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/auth/roles \
  -H "Authorization: Bearer <token>"
```

---

### 5.6 GET `/api/v1/auth/users` — 用户列表

**接口描述**：返回所有用户（不包含密码哈希）。

**成功响应**：`data` 为 `User` 数组，字段：`id`、`username`、`display_name`、`email`、`phone`、`status`、`last_login_at`、`created_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/auth/users \
  -H "Authorization: Bearer <token>"
```

---

### 5.7 POST `/api/v1/auth/users` — 创建用户

**接口描述**：创建新用户，密码使用 bcrypt 哈希存储。

**认证**：需 JWT + 权限 `user:manage`

**请求头**：`Content-Type: application/json`

**请求体**：

```json
{
  "username": "operator01",
  "password": "SecurePass123!",
  "display_name": "Operator 01",
  "email": "op01@aegisdrive.local"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `username` | string | 是 | 用户名，唯一 |
| `password` | string | 是 | 密码 |
| `display_name` | string | 否 | 显示名称 |
| `email` | string | 否 | 邮箱 |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "id": 2,
    "username": "operator01",
    "status": "ACTIVE"
  }
}
```

**错误响应**：400 `VALIDATION_ERROR`（用户名或密码为空）；500 `INTERNAL_ERROR`（数据库写入失败）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/auth/users \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"username":"operator01","password":"SecurePass123!","display_name":"Operator 01"}'
```

---

### 5.8 PATCH `/api/v1/auth/users/{id}/status` — 更新用户状态

**接口描述**：按用户 ID 更新用户状态。

**认证**：需 JWT + 权限 `user:manage`

**路径参数**：`id`（用户 ID，int64）

**请求体**：

```json
{
  "status": "INACTIVE"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `status` | string | 是 | 目标状态，如 ACTIVE / INACTIVE / REVOKED |

**成功响应**：`data` 包含 `user_id`、`status`。

**错误响应**：400 `VALIDATION_ERROR`（id 非法或 status 为空）；404 `NOT_FOUND`（用户不存在）。

**调用示例**：

```bash
curl -X PATCH http://localhost:8000/api/v1/auth/users/2/status \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"status":"INACTIVE"}'
```

---

### 5.9 GET `/api/v1/auth/permissions` — 权限列表

**接口描述**：返回所有权限定义。

**成功响应**：`data` 为对象数组，字段：`id`、`permission_code`、`description`（来自 `scope` 字段）。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/auth/permissions \
  -H "Authorization: Bearer <token>"
```

---

## 6. 车辆与车队（Vehicle & Fleet）

### 6.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | `/api/v1/vehicles/register` | 注册车辆 | 需 JWT |
| GET | `/api/v1/fleet/vehicles` | 车辆列表 | 需 JWT |
| GET | `/api/v1/fleet/topology` | 车队拓扑统计 | 需 JWT |
| GET | `/api/v1/fleet/live-status` | 实时状态 | 需 JWT |
| GET | `/api/v1/fleet/gateway-bindings` | 车辆-网关绑定列表 | 需 JWT |
| GET | `/api/v1/fleet/status` | 车队聚合状态 | 需 JWT |
| GET | `/api/v1/fleet/ota-distribution` | OTA 版本分布 | 需 JWT |
| GET | `/api/v1/fleet/security-stream` | 安全事件流 | 需 JWT |
| GET | `/api/v1/fleet/gateways` | 网关列表 | 需 JWT |

---

### 6.2 POST `/api/v1/vehicles/register` — 注册车辆

**接口描述**：将车辆注册到系统，默认状态 `ACTIVE`、风险等级 `LOW`、OTA 状态 `IDLE`。

**请求头**：`Content-Type: application/json`

**请求体**：

```json
{
  "vehicle_id": "VEH-001",
  "vin": "LSVXXX12345678901",
  "model": "AegisDrive-X1"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `vehicle_id` | string | 是 | 车辆唯一标识 |
| `vin` | string | 否 | 车架号 |
| `model` | string | 否 | 车型 |

**成功响应**：返回创建的 `Vehicle` 对象。

**错误响应**：400 `VALIDATION_ERROR`（vehicle_id 为空）；409 `CONFLICT`（vehicle_id 已存在）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/vehicles/register \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"vehicle_id":"VEH-001","vin":"LSVXXX12345678901","model":"AegisDrive-X1"}'
```

---

### 6.3 GET `/api/v1/fleet/vehicles` — 车辆列表

**接口描述**：返回所有已注册车辆详情。

**成功响应**：`data` 为 `Vehicle` 数组，字段：`id`、`vehicle_id`、`vin`、`model`、`owner`、`gateway_id`、`current_version`、`status`、`risk_level`、`ota_status`、`created_at`、`updated_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/fleet/vehicles \
  -H "Authorization: Bearer <token>"
```

---

### 6.4 GET `/api/v1/fleet/gateways` — 网关列表

**接口描述**：返回所有已注册网关详情。

**成功响应**：`data` 为 `Gateway` 数组，字段：`id`、`gateway_id`、`vehicle_id`、`ip_address`、`online_status`、`trust_status`、`software_version`、`risk_level`、`last_seen_at`、`enrollment_token`、`runtime_status`、`runtime_instance_id`、`status`、`created_at`、`updated_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/fleet/gateways \
  -H "Authorization: Bearer <token>"
```

---

### 6.5 GET `/api/v1/fleet/topology` — 车队拓扑统计

**接口描述**：返回车辆总数、网关总数、活跃绑定数。

**成功响应**：

```json
{
  "success": true,
  "data": {
    "vehicles": 3,
    "gateways": 2,
    "active_bindings": 2
  }
}
```

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/fleet/topology \
  -H "Authorization: Bearer <token>"
```

---

### 6.6 GET `/api/v1/fleet/live-status` — 实时状态

**接口描述**：返回车辆与网关的实时状态摘要。

**成功响应**：`data` 包含 `vehicles`（数组：vehicle_id, status, vin, model）和 `gateways`（数组：gateway_id, status, last_heartbeat）。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/fleet/live-status \
  -H "Authorization: Bearer <token>"
```

---

### 6.7 GET `/api/v1/fleet/status` — 车队聚合状态

**接口描述**：返回车队聚合统计，包括车辆在线/离线、网关在线、高风险车辆、OTA 各阶段数量及成功率。

**成功响应**：`data` 包含 `total_vehicles`、`online_vehicles`、`offline_vehicles`、`total_gateways`、`online_gateways`、`high_risk_vehicles`、`ota_pending`、`ota_received`、`ota_success_rate`、`status`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/fleet/status \
  -H "Authorization: Bearer <token>"
```

---

### 6.8 GET `/api/v1/fleet/ota-distribution` — OTA 版本分布

**接口描述**：按车辆 `current_version` 分组统计版本分布，并标记最新版本。

**成功响应**：`data` 为数组，字段：`version`、`count`、`percentage`、`status`（current/outdated/available）。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/fleet/ota-distribution \
  -H "Authorization: Bearer <token>"
```

---

### 6.9 GET `/api/v1/fleet/security-stream` — 安全事件流

**接口描述**：返回最近 50 条证据事件，并基于事件类型与结果推导风险等级和消息。

**成功响应**：`data` 为数组，字段：`event_type`、`vehicle_id`、`gateway_id`、`risk_level`、`result`、`message`、`timestamp`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/fleet/security-stream \
  -H "Authorization: Bearer <token>"
```

---

### 6.10 GET `/api/v1/fleet/gateway-bindings` — 车辆-网关绑定列表

**接口描述**：返回所有车辆-网关绑定记录。

**成功响应**：`data` 为 `VehicleGatewayBinding` 数组，字段：`id`、`vehicle_id`、`gateway_id`、`bound_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/fleet/gateway-bindings \
  -H "Authorization: Bearer <token>"
```

---

## 7. 网关（Gateway）

### 7.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | `/api/v1/gateways/enroll` | 注册网关 | 需 JWT |
| POST | `/api/v1/gateways/heartbeat` | 网关心跳 | 需 JWT |
| GET | `/api/v1/gateways/{gateway_id}/runtime` | 网关运行时状态 | 需 JWT |

---

### 7.2 POST `/api/v1/gateways/enroll` — 注册网关

**接口描述**：注册新网关，默认状态 `active`，在线状态 `OFFLINE`，信任状态 `UNTRUSTED`，风险等级 `LOW`。

**请求头**：`Content-Type: application/json`

**请求体**：

```json
{
  "gateway_id": "GW-001"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `gateway_id` | string | 是 | 网关唯一标识 |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "gateway_id": "GW-001",
    "status": "active",
    "enrolled_at": "2026-06-23T21:56:48+08:00"
  }
}
```

**错误响应**：400 `VALIDATION_ERROR`（gateway_id 为空）；409 `CONFLICT`（gateway_id 已存在）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/gateways/enroll \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"gateway_id":"GW-001"}'
```

---

### 7.3 POST `/api/v1/gateways/heartbeat` — 网关心跳

**接口描述**：网关上报心跳，更新 `last_seen_at` 和 `online_status` 为 `ONLINE`。

**请求体**：

```json
{
  "gateway_id": "GW-001",
  "runtime_instance_id": "run-abc123"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `gateway_id` | string | 是 | 网关唯一标识 |
| `runtime_instance_id` | string | 否 | 运行时实例 ID |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "gateway_id": "GW-001",
    "heartbeat": "2026-06-23T21:56:48+08:00"
  }
}
```

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/gateways/heartbeat \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"gateway_id":"GW-001","runtime_instance_id":"run-abc123"}'
```

---

### 7.4 GET `/api/v1/gateways/{gateway_id}/runtime` — 网关运行时状态

**接口描述**：查询网关运行时状态（AB 槽、加密模式、OTA 版本等）。

**路径参数**：`gateway_id`

**成功响应**：`data` 为 `GatewayRuntimeState` 对象，字段：`id`、`gateway_id`、`active_slot`、`encryption_mode`、`ota_version`、`updated_at`。

**错误响应**：404 `NOT_FOUND`（未找到运行时状态）。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/gateways/GW-001/runtime \
  -H "Authorization: Bearer <token>"
```

---

## 8. OTA 管理（Over-the-Air Update）

### 8.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | `/api/v1/ota/releases/upload` | 上传固件包 | 需 JWT |
| GET | `/api/v1/ota/releases/` | 发布列表 | 需 JWT |
| GET | `/api/v1/ota/releases/{release_id}` | 发布详情 | 需 JWT |
| GET | `/api/v1/ota/releases/{release_id}/chunks` | 分块列表 | 需 JWT |
| POST | `/api/v1/ota/releases/{release_id}/publish` | 发布固件 | 需 JWT + `ota:publish` |
| POST | `/api/v1/ota/releases/{release_id}/revoke` | 撤销发布 | 需 JWT + `ota:revoke` |
| POST | `/api/v1/ota/releases/{release_id}/anchor` | 链上锚定 | 需 JWT + `ota:anchor` |
| DELETE | `/api/v1/ota/releases/{release_id}` | 删除发布 | 需 JWT |
| GET | `/api/v1/ota/releases/{release_id}/manifest` | 下载 manifest（网关公开） | 无 JWT |
| GET | `/api/v1/ota/releases/{release_id}/chunks/{index}` | 下载分块（网关公开） | 无 JWT |
| POST | `/api/v1/ota/releases/{release_id}/key-grant` | 密钥授权（网关/控制台） | 无 JWT / 需 JWT |
| POST | `/api/v1/ota/access-grants` | 创建 OTA 访问授权 | 需 JWT |
| GET | `/api/v1/ota/campaigns` | 营销活动列表 | 需 JWT |
| POST | `/api/v1/ota/campaigns` | 创建营销活动 | 需 JWT |
| GET | `/api/v1/ota/campaigns/{campaignId}` | 活动详情 | 需 JWT |
| POST | `/api/v1/ota/campaigns/{campaignId}/start` | 启动活动 | 需 JWT |
| POST | `/api/v1/ota/campaigns/{campaignId}/pause` | 暂停活动 | 需 JWT |
| POST | `/api/v1/ota/campaigns/{campaignId}/revoke` | 撤销活动 | 需 JWT |

---

### 8.2 POST `/api/v1/ota/releases/upload` — 上传固件包

**接口描述**：上传固件包文件并生成发布记录、分块、清单和校验文件。支持明文或 AES-256-GCM 加密。

**请求头**：`Content-Type: multipart/form-data`

**表单字段**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `release_id` | string | 是 | 发布唯一标识 |
| `version` | string | 是 | 版本号 |
| `publisher` | string | 是 | 发布者 |
| `target_model` | string | 否 | 目标车型 |
| `target_vehicle` | string | 否 | 目标车辆 ID |
| `min_upgrade_version` | string | 否 | 最低升级版本 |
| `encryption_mode` | string | 否 | 加密模式，如 `AES-256-GCM`（空或 PLAINTEXT 表示不加密） |
| `file` | file | 是 | 固件文件，支持 `.bin`、`.img`、`.zip`、`.tar`、`.tar.gz` |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "release": { /* FirmwareRelease 对象 */ },
    "chunk_count": 4,
    "encryption_metadata": { /* OtaEncryptionMetadata 对象 */ }
  }
}
```

**错误响应**：400 `VALIDATION_ERROR`（必填字段缺失、文件后缀非法、大小超过 `OTAMaxUploadMB`）；409 `CONFLICT`（release_id 已存在）；500 `INTERNAL_ERROR`（上传失败）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/ota/releases/upload \
  -H "Authorization: Bearer <token>" \
  -F "release_id=REL-20260623-001" \
  -F "version=1.2.0" \
  -F "publisher=AegisDrive" \
  -F "target_model=AegisDrive-X1" \
  -F "file=@firmware_v1.2.0.bin"
```

**注意事项**：最大上传大小由环境变量 `OTA_MAX_UPLOAD_MB` 控制（默认 512 MB）。

---

### 8.3 GET `/api/v1/ota/releases/` — 发布列表

**接口描述**：返回所有固件发布记录。

**成功响应**：`data` 为 `FirmwareRelease` 数组。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/ota/releases/ \
  -H "Authorization: Bearer <token>"
```

---

### 8.4 GET `/api/v1/ota/releases/{release_id}` — 发布详情

**接口描述**：返回单个固件发布详情，包括加密元数据（如有）。

**路径参数**：`release_id`

**成功响应**：`data` 包含 `release` 和 `encryption_metadata`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/ota/releases/REL-20260623-001 \
  -H "Authorization: Bearer <token>"
```

---

### 8.5 GET `/api/v1/ota/releases/{release_id}/chunks` — 分块列表

**接口描述**：返回指定发布的分块信息列表。

**路径参数**：`release_id`

**成功响应**：`data` 为 `ChunkInfo` 数组，字段：`chunk_index`、`chunk_hash`、`size`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/ota/releases/REL-20260623-001/chunks \
  -H "Authorization: Bearer <token>"
```

---

### 8.6 POST `/api/v1/ota/releases/{release_id}/publish` — 发布固件

**接口描述**：将发布从 `draft` 状态转为 `published`，并触发链上 `FirmwareReleaseRegistry.releaseFirmware()`。

**认证**：需 JWT + 权限 `ota:publish`

**路径参数**：`release_id`

**请求体**：无

**成功响应**：

```json
{
  "success": true,
  "data": {
    "release_id": "REL-20260623-001",
    "status": "published"
  }
}
```

**错误响应**：400 `VALIDATION_ERROR`（业务校验失败，如已发布/已撤销）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/ota/releases/REL-20260623-001/publish \
  -H "Authorization: Bearer <token>"
```

---

### 8.7 POST `/api/v1/ota/releases/{release_id}/revoke` — 撤销发布

**接口描述**：撤销已发布的固件，更新状态为 `revoked`。

**认证**：需 JWT + 权限 `ota:revoke`

**路径参数**：`release_id`

**请求体**：

```json
{
  "reason": "security vulnerability found"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `reason` | string | 否 | 撤销原因 |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "release_id": "REL-20260623-001",
    "status": "revoked"
  }
}
```

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/ota/releases/REL-20260623-001/revoke \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"reason":"security vulnerability found"}'
```

---

### 8.8 POST `/api/v1/ota/releases/{release_id}/anchor` — 链上锚定

**接口描述**：将发布包哈希、Merkle 根等信息写入链上 `FirmwareReleaseRegistry`。

**认证**：需 JWT + 权限 `ota:anchor`

**路径参数**：`release_id`

**请求体**：无

**成功响应**：

```json
{
  "success": true,
  "data": {
    "release": { /* FirmwareRelease */ },
    "anchor_status": "anchored",
    "tx_hash": "0x..."
  }
}
```

**错误响应**：500 `INTERNAL_ERROR`（锚定失败或写入 chain_anchors 失败）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/ota/releases/REL-20260623-001/anchor \
  -H "Authorization: Bearer <token>"
```

---

### 8.9 DELETE `/api/v1/ota/releases/{release_id}` — 删除发布

**接口描述**：删除发布记录及其关联分块、存储对象。

**路径参数**：`release_id`

**成功响应**：

```json
{
  "success": true,
  "data": {
    "release_id": "REL-20260623-001",
    "status": "deleted"
  }
}
```

**调用示例**：

```bash
curl -X DELETE http://localhost:8000/api/v1/ota/releases/REL-20260623-001 \
  -H "Authorization: Bearer <token>"
```

---

### 8.10 GET `/api/v1/ota/releases/{release_id}/manifest` — 下载 manifest

**接口描述**：从 MinIO 下载该发布的 `manifest.json` 文件。供 C++ Gateway 使用，无需 JWT。

**路径参数**：`release_id`

**成功响应**：直接返回 `application/json` 文件内容。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/ota/releases/REL-20260623-001/manifest
```

---

### 8.11 GET `/api/v1/ota/releases/{release_id}/chunks/{index}` — 下载分块

**接口描述**：从 MinIO 下载指定索引的固件分块。供 C++ Gateway 使用，无需 JWT。

**路径参数**：`release_id`、`index`（整数）

**成功响应**：返回 `application/octet-stream` 二进制数据。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/ota/releases/REL-20260623-001/chunks/0 \
  -o chunk_0000.bin
```

---

### 8.12 POST `/api/v1/ota/releases/{release_id}/key-grant` — 密钥授权

**接口描述**：为加密 OTA 发布向指定车辆/网关发放解密密钥。若发布为明文，则返回 `NOT_APPLICABLE`。

**路径参数**：`release_id`

**请求体**：

```json
{
  "vehicle_id": "VEH-001",
  "gateway_id": "GW-001"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `vehicle_id` | string | 是 | 车辆 ID |
| `gateway_id` | string | 是 | 网关 ID |

**成功响应（加密）**：

```json
{
  "success": true,
  "data": {
    "key_material_b64": "base64(...)",
    "algorithm": "AES-256-GCM",
    "key_grant_id": "KG-...",
    "iv_hex": "...",
    "auth_tag_hex": "..."
  }
}
```

**成功响应（明文）**：

```json
{
  "success": true,
  "data": {
    "key_decryption": "NOT_APPLICABLE",
    "message": "Release is not encrypted, no key grant needed",
    "algorithm": "NONE"
  }
}
```

**错误响应**：400 `VALIDATION_ERROR`（字段缺失或发布未发布）；403 `FORBIDDEN`（车辆/网关被撤销或无绑定关系）；404 `NOT_FOUND`（资源不存在）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/ota/releases/REL-20260623-001/key-grant \
  -H "Content-Type: application/json" \
  -d '{"vehicle_id":"VEH-001","gateway_id":"GW-001"}'
```

---

### 8.13 POST `/api/v1/ota/access-grants` — 创建 OTA 访问授权

**接口描述**：创建车辆对指定固件的访问授权，并可选上链到 `OtaAccessGrantRegistry`。

**请求体**：

```json
{
  "firmware_id": "REL-20260623-001",
  "vehicle_id": "VEH-001"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `firmware_id` | string | 是 | 固件/发布 ID |
| `vehicle_id` | string | 是 | 车辆 ID |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "grant_id": "AG-1719150000",
    "firmware_id": "REL-20260623-001",
    "vehicle_id": "VEH-001",
    "status": "granted",
    "created_at": "2026-06-23T21:56:48+08:00",
    "on_chain_status": "anchored",
    "tx_hash": "0x..."
  }
}
```

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/ota/access-grants \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"firmware_id":"REL-20260623-001","vehicle_id":"VEH-001"}'
```

---

### 8.14 OTA Campaigns 接口

#### 8.14.1 GET `/api/v1/ota/campaigns` — 营销活动列表

**成功响应**：`data` 为数组，字段：`campaign_id`、`release_id`、`name`、`status`、`strategy`、`target_count`、`completed_count`、`failed_count`、`created_at`、`started_at`、`completed_at`。

#### 8.14.2 POST `/api/v1/ota/campaigns` — 创建营销活动

**请求体**：

```json
{
  "name": "Campaign-X1-2026Q3",
  "firmware_id": "REL-20260623-001",
  "release_id": "REL-20260623-001",
  "strategy": "IMMEDIATE"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 活动名称 |
| `firmware_id` | string | 否 | 固件 ID（若 release_id 为空则作为 fallback） |
| `release_id` | string | 否 | 发布 ID |
| `strategy` | string | 否 | 默认 `IMMEDIATE` |

**成功响应**：`data` 包含 `campaign_id`、`release_id`、`name`、`status`（CREATED）、`strategy` 等。

#### 8.14.3 GET `/api/v1/ota/campaigns/{campaignId}` — 活动详情

**路径参数**：`campaignId`

**成功响应**：返回活动详情对象。

#### 8.14.4 POST `/api/v1/ota/campaigns/{campaignId}/start` — 启动活动

**成功响应**：`data` 包含 `campaign_id`、`status`（STARTED）、`started_at`。

#### 8.14.5 POST `/api/v1/ota/campaigns/{campaignId}/pause` — 暂停活动

**成功响应**：`data` 包含 `campaign_id`、`status`（PAUSED）。

#### 8.14.6 POST `/api/v1/ota/campaigns/{campaignId}/revoke` — 撤销活动

**成功响应**：`data` 包含 `campaign_id`、`status`（REVOKED）、`completed_at`。

**调用示例（创建）**：

```bash
curl -X POST http://localhost:8000/api/v1/ota/campaigns \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Campaign-X1-2026Q3","release_id":"REL-20260623-001","strategy":"IMMEDIATE"}'
```

---

## 9. 证据管理（Evidence）

### 9.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | `/api/v1/evidence/events` | 提交证据事件（Gateway 公开） | 无 JWT |
| GET | `/api/v1/evidence/status` | 证据状态汇总 | 需 JWT |
| GET | `/api/v1/evidence/events` | 证据事件列表 | 需 JWT |
| GET | `/api/v1/evidence/events/{evidence_id}` | 单个证据事件 | 需 JWT |
| GET | `/api/v1/evidence/batches` | 证据批次列表 | 需 JWT |
| GET | `/api/v1/evidence/pending` | 待锚定证据 | 需 JWT |
| POST | `/api/v1/evidence/verify-chain` | 验证哈希链完整性 | 需 JWT |
| POST | `/api/v1/evidence/anchor` | 锚定单个证据到链上 | 需 JWT |
| POST | `/api/v1/evidence/batch-anchor` | 批量锚定证据 | 需 JWT |
| POST | `/api/v1/evidence/recover-pending` | 恢复待锚定证据 | 需 JWT |
| POST | `/api/v1/evidence/tamper-check` | 防篡改检测 | 需 JWT |

---

### 9.2 POST `/api/v1/evidence/events` — 提交证据事件

**接口描述**：由 C++ Gateway 调用，将证据事件写入数据库，并可选构建哈希链。无需 JWT。

**请求体**（`EvidenceEvent`）：

```json
{
  "event_type": "ota.install.complete",
  "entity_type": "vehicle",
  "entity_id": "VEH-001",
  "actor": "GW-001",
  "data": "{\"slot\":\"B\",\"version\":\"1.2.0\"}",
  "previous_hash": "0x...",
  "current_hash": "0x...",
  "timestamp": "2026-06-23T21:56:48+08:00"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `event_type` | string | 是 | 事件类型 |
| `entity_type` | string | 否 | 实体类型 |
| `entity_id` | string | 否 | 实体 ID |
| `actor` | string | 否 | 行为者 |
| `data` | string | 否 | 事件数据（JSON 字符串） |
| `previous_hash` | string | 否 | 前一事件哈希 |
| `current_hash` | string | 否 | 当前事件哈希 |
| `timestamp` | string | 否 | 事件时间戳 |

**成功响应**：

```json
{
  "success": true,
  "data": {
    "evidence_id": "EV-..."
  }
}
```

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/evidence/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "ota.install.complete",
    "entity_type": "vehicle",
    "entity_id": "VEH-001",
    "actor": "GW-001",
    "data": "{\"slot\":\"B\"}",
    "current_hash": "0xabc..."
  }'
```

---

### 9.3 GET `/api/v1/evidence/status` — 证据状态汇总

**接口描述**：返回证据事件总数、待锚定数、已锚定数、批次总数及最后锚定时间。

**成功响应**：

```json
{
  "success": true,
  "data": {
    "total_events": 120,
    "pending_anchor": 10,
    "anchored": 110,
    "total_batches": 5,
    "last_anchor_time": "2026-06-23T21:00:00+08:00",
    "chain_connected": true
  }
}
```

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/evidence/status \
  -H "Authorization: Bearer <token>"
```

---

### 9.4 GET `/api/v1/evidence/events` — 证据事件列表

**成功响应**：`data` 为 `EvidenceEvent` 数组，字段：`id`、`evidence_id`、`event_type`、`entity_type`、`entity_id`、`actor`、`data`、`previous_hash`、`current_hash`、`anchor_status`、`tx_hash`、`block_number`、`block_hash`、`timestamp`、`created_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/evidence/events \
  -H "Authorization: Bearer <token>"
```

---

### 9.5 GET `/api/v1/evidence/events/{evidence_id}` — 单个证据事件

**路径参数**：`evidence_id`

**成功响应**：`data` 为 `EvidenceEvent` 对象。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/evidence/events/EV-... \
  -H "Authorization: Bearer <token>"
```

---

### 9.6 POST `/api/v1/evidence/verify-chain` — 验证哈希链完整性

**接口描述**：验证所有证据事件之间的 `previous_hash` 链条是否连续。

**成功响应**：

```json
{
  "success": true,
  "data": {
    "valid": true,
    "chain_valid": true,
    "mismatches": []
  }
}
```

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/evidence/verify-chain \
  -H "Authorization: Bearer <token>"
```

---

### 9.7 POST `/api/v1/evidence/anchor` — 锚定单个证据

**接口描述**：将证据事件的 `current_hash` 通过原始交易发送到 Besu 链上，并写入 `evidence_anchors` 与 `chain_anchors`。

**请求体**：

```json
{
  "evidence_id": "EV-..."
}
```

**成功响应**：`data` 包含 `evidence_id`、`anchor_status`（PENDING/FAILED/ANCHORED）、`tx_hash`、`block_number`、`block_hash`、`receipt_status`。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/evidence/anchor \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"evidence_id":"EV-..."}'
```

---

### 9.8 POST `/api/v1/evidence/batch-anchor` — 批量锚定证据

**接口描述**：批量将待锚定（PENDING）证据标记为已锚定，并记录链上审计日志。

**请求体**：

```json
{
  "evidence_ids": ["EV-001", "EV-002"]
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `evidence_ids` | string[] | 否 | 为空时自动选择所有 PENDING 事件 |

**成功响应**：`data` 包含 `batch_id`、`event_count`、`status`、`on_chain_status`、`tx_hash`、`block_number`、`anchored_at`。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/evidence/batch-anchor \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"evidence_ids":["EV-001","EV-002"]}'
```

---

### 9.9 POST `/api/v1/evidence/recover-pending` — 恢复待锚定证据

**接口描述**：尝试重新提交所有待锚定证据的链上审计，成功后将状态更新为 ANCHORED。

**成功响应**：`data` 包含 `recovered`、`pending_before`、`recovered_at`、`on_chain_status`、`tx_hash`。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/evidence/recover-pending \
  -H "Authorization: Bearer <token>"
```

---

### 9.10 POST `/api/v1/evidence/tamper-check` — 防篡改检测

**接口描述**：检查 `previous_hash` 链条是否断裂（即当前事件的 `previous_hash` 找不到对应事件）。

**成功响应**：

```json
{
  "success": true,
  "data": {
    "tampered": false,
    "event_count": 0,
    "events": [],
    "checked_at": "2026-06-23T21:56:48+08:00"
  }
}
```

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/evidence/tamper-check \
  -H "Authorization: Bearer <token>"
```

---

## 10. 治理（Governance）

### 10.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/v1/governance/audit` | 操作审计日志 | 需 JWT |
| GET | `/api/v1/governance/entities` | 治理实体列表 | 需 JWT |
| POST | `/api/v1/governance/entities/register` | 注册治理实体 | 需 JWT |
| POST | `/api/v1/governance/entities/{id}/revoke` | 撤销实体 | 需 JWT |
| GET | `/api/v1/governance/identities` | 身份列表 | 需 JWT |
| GET | `/api/v1/governance/identities/{entityId}` | 单个身份 | 需 JWT |
| GET | `/api/v1/governance/trusted-nodes` | 可信节点 | 需 JWT |
| GET | `/api/v1/governance/authorizations` | 授权列表 | 需 JWT |
| GET | `/api/v1/governance/authorizations/expiring` | 即将过期授权 | 需 JWT |
| GET | `/api/v1/governance/authorizations/{grantId}` | 单个授权 | 需 JWT |
| POST | `/api/v1/governance/authorizations/{id}/revoke` | 撤销授权 | 需 JWT |
| GET | `/api/v1/governance/revocations` | 撤销记录 | 需 JWT |
| GET | `/api/v1/governance/trust-view` | 信任视图 | 需 JWT |
| POST | `/api/v1/governance/publishers/authorize` | 授权发布者 | 需 JWT |
| POST | `/api/v1/governance/vehicles/authorize` | 授权车辆 | 需 JWT |

---

### 10.2 GET `/api/v1/governance/audit` — 操作审计日志

**接口描述**：返回最多 500 条操作审计日志。

**成功响应**：`data` 为 `AuditLogEntry` 数组，字段：`id`、`action`、`status`、`actor_id`、`actor_username`、`target_type`、`target_id`、`reason`、`request_ip`、`request_method`、`request_path`、`created_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/governance/audit \
  -H "Authorization: Bearer <token>"
```

---

### 10.3 POST `/api/v1/governance/entities/register` — 注册治理实体

**接口描述**：注册车辆或网关实体，并尝试在 `EntityIdentityRegistry` 上链注册。

**请求体**：

```json
{
  "entity_type": "vehicle",
  "entity_id": "VEH-001",
  "public_key": "-----BEGIN PUBLIC KEY-----...",
  "details": "Initial registration"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `entity_type` | string | 是 | 仅支持 `vehicle` 或 `gateway` |
| `entity_id` | string | 是 | 实体唯一标识 |
| `public_key` | string | 否 | 公钥（用于链上注册哈希） |
| `details` | string | 否 | 备注 |

**成功响应**：`data` 包含 `entity_type`、`entity_id`、`status`（registered）、`on_chain_status`、`tx_hash`。

**错误响应**：400 `VALIDATION_ERROR`（类型或 ID 为空，类型不合法）；409 `CONFLICT`（实体已存在）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/governance/entities/register \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"entity_type":"vehicle","entity_id":"VEH-001","public_key":"..."}'
```

---

### 10.4 POST `/api/v1/governance/entities/{id}/revoke` — 撤销实体

**接口描述**：撤销车辆或网关实体，并尝试在链上 `EntityIdentityRegistry` 撤销。

**路径参数**：`id`

**请求体**：

```json
{
  "reason": "compromised"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `reason` | string | 否 | 默认 `manual revocation` |

**成功响应**：`data` 包含 `entity_id`、`status`（revoked）、`on_chain_status`、`tx_hash`。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/governance/entities/VEH-001/revoke \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"reason":"compromised"}'
```

---

### 10.5 GET `/api/v1/governance/identities` / `/{entityId}` — 身份列表 / 详情

**接口描述**：返回 vehicle/gateway 身份列表或单个身份，包含 `did:aegis:<type>:<id>` 格式的标识符。

**成功响应**：`data` 包含 `entity_id`、`entity_type`、`subject_name`、`chain_address`、`status`、`latest_tx_hash`、`identifier`、`verified`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/governance/identities \
  -H "Authorization: Bearer <token>"
```

---

### 10.6 GET `/api/v1/governance/trusted-nodes` — 可信节点

**接口描述**：返回 `trust_status = 'TRUSTED'` 的网关节点。

**成功响应**：`data` 为数组，字段：`node_id`、`node_type`、`endpoint`、`status`、`trust_status`、`software_version`、`last_seen_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/governance/trusted-nodes \
  -H "Authorization: Bearer <token>"
```

---

### 10.7 GET `/api/v1/governance/authorizations` — 授权列表

**接口描述**：返回车辆-网关绑定和 OTA 密钥授权。

**成功响应**：`data` 为数组，字段：`grant_id`、`entity_id`、`domain`、`status`、`granted_at`、`expires_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/governance/authorizations \
  -H "Authorization: Bearer <token>"
```

---

### 10.8 GET `/api/v1/governance/authorizations/expiring` — 即将过期授权

**接口描述**：返回 `valid_until` 在 30 天内的固件发布（domain 为 `firmware_validity`）。

**成功响应**：`data` 为数组，字段：`grant_id`、`entity_id`、`domain`、`status`、`granted_at`、`expires_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/governance/authorizations/expiring \
  -H "Authorization: Bearer <token>"
```

---

### 10.9 POST `/api/v1/governance/authorizations/{id}/revoke` — 撤销授权

**接口描述**：按 ID 撤销授权。ID 可能是绑定表主键（删除绑定）、`ota_key_grants.key_grant_id`（撤销密钥授权）或用户 ID（更新用户状态为 REVOKED）。

**路径参数**：`id`

**成功响应**：`data` 包含 `authorization_id`、`status`（revoked）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/governance/authorizations/AG-.../revoke \
  -H "Authorization: Bearer <token>"
```

---

### 10.10 GET `/api/v1/governance/trust-view` — 信任视图

**接口描述**：根据网关/车辆的信任状态、风险等级、在线状态计算 reputation（0-100）和 trust_level。

**成功响应**：`data` 为数组，字段：`entity_id`、`reputation`、`trust_level`（TRUSTED/NEUTRAL/SUSPICIOUS/BLOCKED）、`risk_penalty`、`last_updated`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/governance/trust-view \
  -H "Authorization: Bearer <token>"
```

---

### 10.11 POST `/api/v1/governance/publishers/authorize` / `vehicles/authorize` — 授权发布者/车辆

**接口描述**：创建发布者或车辆授权记录，并写入审计日志。

**请求体**：

```json
{
  "entity_id": "PUB-001",
  "domain": "ota_publish"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `entity_id` | string | 是 | 实体 ID |
| `domain` | string | 是 | 授权域 |

**成功响应**：`data` 包含 `grant_id`、`entity_id`、`domain`、`granted_at`、`expires_at`（1 年后）、`status`（ACTIVE）。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/governance/publishers/authorize \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"entity_id":"PUB-001","domain":"ota_publish"}'
```

---

## 11. 运行时矩阵（Runtime Matrix）

### 11.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/v1/runtime/matrix` | 运行时服务矩阵 | 需 JWT |
| GET | `/api/v1/v2x/candidates` | V2X 候选事件 | 需 JWT |
| POST | `/api/v1/v2x/candidates/clear` | 清除 V2X 候选 | 需 JWT |
| GET | `/api/v1/digital-key/status` | 数字钥匙授权状态 | 需 JWT |
| GET | `/api/v1/deployment/status` | 部署状态检查 | 需 JWT |

---

### 11.2 GET `/api/v1/runtime/matrix` — 运行时服务矩阵

**接口描述**：探测 Cloud API、MySQL、MinIO、Besu、Gateway、Signal Hub、Vehicle Twin、Console Web 等组件健康状态。

**成功响应**：`data` 包含 `status`（PASS/PARTIAL/FAIL）、`profile`、`services`（`serviceProbe` 数组）、`checked_at`、`reports_dir`。

`serviceProbe` 字段：`name`、`kind`、`status`、`url`、`latency_ms`、`http_status`、`error`、`details`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/runtime/matrix \
  -H "Authorization: Bearer <token>"
```

---

### 11.3 GET `/api/v1/v2x/candidates` — V2X 候选事件

**接口描述**：从证据事件中查询 V2X/hazard 相关事件作为候选。

**成功响应**：`data` 包含 `status`、`candidates`（数组）、`support_count`、`node_count`、`threshold`、`cleared_at`。

`candidate` 字段：`candidate_id`、`event_type`、`support_count`、`node_count`、`threshold`、`status`、`sources`、`last_seen_at`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/v2x/candidates \
  -H "Authorization: Bearer <token>"
```

---

### 11.4 POST `/api/v1/v2x/candidates/clear` — 清除 V2X 候选

**接口描述**：设置清除时间戳，后续 `v2x/candidates` 查询将过滤掉该时间之前的事件。

**成功响应**：`data` 包含 `status`（CLEARED）、`cleared_at`。

**调用示例**：

```bash
curl -X POST http://localhost:8000/api/v1/v2x/candidates/clear \
  -H "Authorization: Bearer <token>"
```

---

### 11.5 GET `/api/v1/digital-key/status` — 数字钥匙授权状态

**接口描述**：返回 OTA 密钥授权、车辆-网关绑定及撤销记录的综合状态。

**成功响应**：`data` 包含 `status`、`grants`、`bindings`、`revocations`、`summary`（authorized/revoked/expired/bindings）。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/digital-key/status \
  -H "Authorization: Bearer <token>"
```

---

### 11.6 GET `/api/v1/deployment/status` — 部署状态检查

**接口描述**：检查关键部署文件是否存在（Docker Compose、K8s、审计报告等）。

**成功响应**：`data` 包含 `status`（PASS/PARTIAL）、`checks`（文件检查数组）、`reports_dir`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/deployment/status \
  -H "Authorization: Bearer <token>"
```

---

## 12. 测试报告（Reports）

### 12.1 接口列表

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/v1/reports/runs` | 测试运行列表 | 需 JWT |
| GET | `/api/v1/reports/latest` | 最新测试报告 | 需 JWT |
| GET | `/api/v1/reports/files/{filename}` | 报告文件下载 | 需 JWT |

---

### 12.2 GET `/api/v1/reports/runs` — 测试运行列表

**接口描述**：扫描 `reports/test-runs` 目录下的 `summary.json`，汇总测试运行状态。

**成功响应**：`data` 包含 `status`、`runs`（`testRun` 数组）、`source_dirs`。

`testRun` 字段：`name`、`status`（PASS/FAIL/PARTIAL/SKIPPED/EMPTY）、`checks`、`passed`、`failed`、`partial`、`skipped`、`report_path`、`evidence_path`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/reports/runs \
  -H "Authorization: Bearer <token>"
```

---

### 12.3 GET `/api/v1/reports/latest` — 最新测试报告

**接口描述**：读取 `REPORTS_DIR`（默认 `reports/GO_FINAL`）下的 `.md` 报告文件，解析元数据。

**成功响应**：`data` 包含 `reports`（`reportMeta` 数组）。

`reportMeta` 字段：`name`、`report_id`、`release_id`、`verdict`、`status`、`date`、`tx_hash`、`block_number`、`checks`、`passed`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/reports/latest \
  -H "Authorization: Bearer <token>"
```

---

### 12.4 GET `/api/v1/reports/files/{filename}` — 报告文件下载

**接口描述**：下载指定 Markdown 报告文件内容。

**路径参数**：`filename`（必须以 `.md` 结尾，且不能包含路径穿越）

**成功响应**：返回 `text/markdown` 原始内容。

**错误响应**：400 `INVALID_FILENAME`；404 `REPORT_FILE_NOT_FOUND`。

**调用示例**：

```bash
curl -X GET http://localhost:8000/api/v1/reports/files/GO-FINAL-report.md \
  -H "Authorization: Bearer <token>"
```

---

## 13. 数据模型参考

以下仅列出与接口输入输出相关的核心字段，用于快速查阅。

### 13.1 User

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 用户 ID |
| `username` | string | 用户名 |
| `display_name` | string | 显示名称 |
| `email` | string | 邮箱 |
| `phone` | string | 电话 |
| `status` | string | 状态 |
| `last_login_at` | datetime | 最后登录时间 |
| `created_at` | datetime | 创建时间 |

### 13.2 Vehicle

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 自增 ID |
| `vehicle_id` | string | 车辆唯一标识 |
| `vin` | string | 车架号 |
| `model` | string | 车型 |
| `owner` | string | 所有者 |
| `gateway_id` | string | 关联网关 ID |
| `current_version` | string | 当前固件版本 |
| `status` | string | 状态 |
| `risk_level` | string | 风险等级 |
| `ota_status` | string | OTA 状态 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

### 13.3 Gateway

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 自增 ID |
| `gateway_id` | string | 网关唯一标识 |
| `vehicle_id` | string | 关联车辆 ID |
| `ip_address` | string | IP 地址 |
| `online_status` | string | 在线状态 |
| `trust_status` | string | 信任状态 |
| `software_version` | string | 软件版本 |
| `risk_level` | string | 风险等级 |
| `last_seen_at` | datetime | 最后心跳时间 |
| `enrollment_token` | string | 注册 Token |
| `runtime_status` | string | 运行时状态 |
| `runtime_instance_id` | string | 运行时实例 ID |
| `status` | string | 状态 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

### 13.4 FirmwareRelease

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 自增 ID |
| `release_id` | string | 发布唯一标识 |
| `version` | string | 版本号 |
| `publisher` | string | 发布者 |
| `target_model` | string | 目标车型 |
| `target_vehicle` | string | 目标车辆 |
| `min_upgrade_version` | string | 最低升级版本 |
| `package_name` | string | 包名 |
| `original_file_name` | string | 原始文件名 |
| `package_size` | int64 | 包大小 |
| `package_hash` | string | 包哈希 |
| `manifest_hash` | string | 清单哈希 |
| `merkle_root` | string | Merkle 根 |
| `chunk_size` | int | 分块大小 |
| `chunk_count` | int | 分块数量 |
| `storage_backend` | string | 存储后端 |
| `storage_bucket` | string | 存储桶 |
| `package_storage_key` | string | 包存储键 |
| `manifest_storage_key` | string | 清单存储键 |
| `checksum_storage_key` | string | 校验文件存储键 |
| `status` | string | 状态（draft/published/revoked） |
| `valid_from` | datetime | 生效时间 |
| `valid_until` | datetime | 失效时间 |
| `created_by` | int64 | 创建者用户 ID |
| `created_at` | datetime | 创建时间 |
| `published_at` | datetime | 发布时间 |
| `revoked_at` | datetime | 撤销时间 |
| `revocation_reason` | string | 撤销原因 |

### 13.5 EvidenceEvent

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 自增 ID |
| `evidence_id` | string | 证据唯一标识 |
| `event_type` | string | 事件类型 |
| `entity_type` | string | 实体类型 |
| `entity_id` | string | 实体 ID |
| `actor` | string | 行为者 |
| `data` | string | 数据（JSON 字符串） |
| `previous_hash` | string | 前一哈希 |
| `current_hash` | string | 当前哈希 |
| `anchor_status` | string | 锚定状态 |
| `tx_hash` | string | 交易哈希 |
| `block_number` | int64 | 区块号 |
| `block_hash` | string | 区块哈希 |
| `timestamp` | datetime | 事件发生时间 |
| `created_at` | datetime | 创建时间 |

---

## 14. 配置与环境变量

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| `DATABASE_URL` | `mysql+pymysql://root:root@127.0.0.1:3307/aegisdrive` | MySQL DSN |
| `MINIO_ENDPOINT` | `127.0.0.1:9000` | MinIO 端点 |
| `MINIO_ACCESS_KEY` | `minioadmin` | MinIO 访问密钥 |
| `MINIO_SECRET_KEY` | `minioadmin` | MinIO 秘密密钥 |
| `MINIO_BUCKET` | `aegisdrive-ota` | MinIO 桶名 |
| `OTA_KEY_WRAP_SECRET` | `''` | OTA 密钥封装口令 |
| `JWT_SECRET` | `aegisdrive-jwt-secret-dev` | JWT 签名密钥 |
| `BESU_RPC_URL` / `CHAIN_RPC_URL` / `AEGIS_CHAIN_RPC_URL` | `http://127.0.0.1:8545` | Besu RPC 地址 |
| `CHAIN_MODE` | `local` | 链模式 |
| `CHAIN_ID` / `AEGIS_CHAIN_ID` | `20261209` | 链 ID |
| `ANCHOR_SIGNER_PRIVATE_KEY` | `''` | 链上锚定签名者私钥 |
| `OTA_CHUNK_SIZE` | `268435456` (256 MB) | OTA 分块大小 |
| `OTA_MAX_UPLOAD_MB` | `512` | OTA 最大上传大小 |
| `SERVER_PORT` | `8000` | HTTP 服务端口 |
| `REPORTS_DIR` | `reports/GO_FINAL` | 报告目录 |

---

## 15. 注意事项与约束

1. **JWT 撤销**：Token 撤销列表保存在内存中，服务重启后失效；多实例部署需外接 Redis 等共享存储（根据代码推断）。
2. **链上锚定**：所有链上写操作（OTA 发布、证据锚定、访问授权等）均通过 `AuthorizationAuditRegistry` 或专用合约完成，若 Besu 不可用则状态为 `skipped`。
3. **文件上传**：OTA 上传文件大小受 `OTA_MAX_UPLOAD_MB` 限制，默认 512 MB；支持 `.bin`、`.img`、`.zip`、`.tar`、`.tar.gz`。
4. **幂等性**：发布 ID、活动 ID、授权 ID 等基于时间戳生成，重复调用可能产生重复记录；业务侧需保证唯一性约束。
5. **错误处理**：中间件直接返回的错误响应不经过 `response.Error` 包装，但仍保持 `{success, code, message}` 结构。
6. **权限管理**：创建用户、修改用户状态、发布/撤销/锚定固件等操作需要特定权限，控制台需先完成权限分配。
7. **数据一致性**：车辆/网关撤销、授权撤销等操作会同步写审计日志，但链上交易失败不会回滚 MySQL 状态。

---

## 16. 附录：根据代码推断 / 待确认事项

1. **根据代码推断**：`internal/application/chainsvc/`、`auditsvc/`、`gatewaysvc/`、`vehiclesvc/` 目录为空，相关逻辑在 handler 中直接实现。
2. **根据代码推断**：Besu 权限节点添加/移除端点目前仅返回 "proposed" 状态，实际执行需要 QBFT 多数投票。
3. **根据代码推断**：Token 撤销存储在内存中，多实例部署需要共享存储机制。
4. **待确认**：项目中没有 `.yaml`/`.env` 配置文件，全部通过环境变量配置。
5. **根据代码推断**：V2X 候选事件基于 `evidence_events` 表匹配 `event_type` 包含 `v2x` 或 `hazard` 的记录，阈值固定为 3。
6. **根据代码推断**：`GetV2XCandidates` 中 `node_count` 为网关数与阈值 3 的较大值，`support_count` 固定为 1。

---

*本文档基于 `apps/cloud-api-go` 实际代码扫描生成，所有接口、字段、错误码均来自代码中的实际定义。*
