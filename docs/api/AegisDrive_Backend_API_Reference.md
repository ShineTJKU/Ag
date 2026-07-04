# AegisDrive 后端接口文档

## 1. 文档信息

- 文档版本：0.1.0-audit-20260622-221509
- 生成时间：2026-06-22T22:15:09+08:00
- 适用项目：AegisDrive 基于区块链的智能网联汽车多域认证、可信升级与安全审计防护平台
- 生成方式：扫描 `apps/cloud-api-go/internal/http/router.go`、`apps/gateway-cpp/src/gateway_api_routes.cpp`、Signal Hub FastAPI、Vehicle Twin FastAPI 源码。
- 鉴权方式：Cloud API 管理接口使用 JWT Bearer Token 与 RBAC 权限；Gateway/Signal Hub/Vehicle Twin 在当前工程中主要按内网服务调用建模。

## 2. 总体 API 规范

AegisDrive 后端接口采用服务分层设计。Cloud API 是云端控制面，对前端、测试平台和车端 Gateway 提供统一数据入口；Gateway C++ 是车端安全裁决入口；Signal Hub 和 Vehicle Digital Twin 是仿真与信号输入服务；Besu RPC 是联盟链底座。生产部署时应通过 Ingress/API Gateway 统一暴露 Console 与 Cloud API，其他服务默认仅在集群内访问。

统一响应建议结构如下：

```json
{"request_id":"req_xxx","success":true,"data":{},"error":null,"timestamp":"2026-06-22T00:00:00Z"}
```

统一错误结构如下：

```json
{"request_id":"req_xxx","success":false,"data":null,"error":{"code":"VALIDATION_ERROR","message":"字段校验失败","details":{}},"timestamp":"2026-06-22T00:00:00Z"}
```

- `request_id`：建议由前端或反向代理传入 `X-Request-Id`，服务端缺省生成。
- 时间格式：ISO-8601/RFC3339，统一使用 UTC 或明确时区。
- 分页：列表接口建议支持 `page`、`page_size`、`sort`、`order`。
- 幂等性：发布、授权、安装、证据写入等关键接口建议支持 `Idempotency-Key`。
- 安全：所有敏感字段不得出现在响应、日志与前端状态中，包括 KEK、data key、JWT secret、private key。

## 3. 服务清单

| 服务 | 默认端口 | Runtime | 职责 | 当前状态 |
|---|---:|---|---|---|
| Cloud API | 8080 | Go | 云端控制面、OTA、治理、证据、链状态 | IMPLEMENTED/PARTIAL，取决于外部 MySQL/MinIO/Besu 是否在线 |
| Gateway C++ | 8090 | C++/httplib | 车端策略裁决、OTA 安装、信号风控、证据代理 | IMPLEMENTED/PARTIAL |
| Signal Hub | 8010 | Python/FastAPI | VSS 信号、CSV replay、适配器状态 | IMPLEMENTED/PARTIAL |
| Vehicle Digital Twin | 8020 | Python/FastAPI | 车辆仿真、ECU Slot、OTA Agent | IMPLEMENTED/PARTIAL |
| TestBench | CLI/API planned | Python | 验收测试编排与报告 | PARTIAL |
| Besu RPC | 8545 | Hyperledger Besu | QBFT 链、合约交易、anchor 查询 | PARTIAL，依赖外部节点运行 |

## 4. 认证与权限

Cloud API 的 `/api/v1/auth/login` 负责签发 JWT。管理接口通过 `Authorization: Bearer <token>` 注入身份信息，RBAC 中间件根据权限字符串限制操作，例如 `user:manage`、`ota:publish`、`ota:revoke`、`ota:anchor`。Gateway 面向云端和车端本地仿真，当前源码未扫描到完整 JWT 中间件，因此文档将其鉴权标为内网/待增强，不把它写成生产级公网安全 API。

## 5. 接口总表

### Cloud API

| 方法 | 路径 | 鉴权 | 实现状态 | 源码位置 |
|---|---|---|---|---|
| GET | `/api/v1/` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:100` |
| POST | `/api/v1/anchor` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:126` |
| GET | `/api/v1/audit` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:134` |
| POST | `/api/v1/auth/logout` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:75` |
| GET | `/api/v1/auth/me` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:76` |
| GET | `/api/v1/auth/permissions` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:81` |
| GET | `/api/v1/auth/roles` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:77` |
| GET | `/api/v1/auth/users` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:78` |
| POST | `/api/v1/auth/users` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:79` |
| PATCH | `/api/v1/auth/users/{id}/status` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:80` |
| GET | `/api/v1/authorizations` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:149` |
| GET | `/api/v1/authorizations/expiring` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:150` |
| GET | `/api/v1/authorizations/{grantId}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:151` |
| POST | `/api/v1/authorizations/{id}/revoke` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:152` |
| POST | `/api/v1/batch-anchor` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:127` |
| GET | `/api/v1/batches` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:123` |
| GET | `/api/v1/block/latest` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:46` |
| GET | `/api/v1/chain/block/latest` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:36` |
| GET | `/api/v1/chain/contracts` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:35` |
| GET | `/api/v1/chain/metrics/summary` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:39` |
| GET | `/api/v1/chain/peers` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:38` |
| GET | `/api/v1/chain/status` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:34` |
| GET | `/api/v1/chain/tx/{txHash}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:37` |
| GET | `/api/v1/client-version` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:44` |
| GET | `/api/v1/database/status` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:32` |
| GET | `/api/v1/entities` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:137` |
| POST | `/api/v1/entities/register` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:138` |
| POST | `/api/v1/entities/{id}/revoke` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:139` |
| GET | `/api/v1/events` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:121` |
| GET | `/api/v1/events/{evidence_id}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:122` |
| POST | `/api/v1/evidence/events` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:63` |
| GET | `/api/v1/files/{filename}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:169` |
| GET | `/api/v1/fleet/gateway-bindings` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:89` |
| GET | `/api/v1/fleet/gateways` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:86` |
| GET | `/api/v1/fleet/live-status` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:88` |
| GET | `/api/v1/fleet/ota-distribution` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:91` |
| GET | `/api/v1/fleet/security-stream` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:92` |
| GET | `/api/v1/fleet/status` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:90` |
| GET | `/api/v1/fleet/topology` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:87` |
| GET | `/api/v1/fleet/vehicles` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:85` |
| POST | `/api/v1/gateways/enroll` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:93` |
| POST | `/api/v1/gateways/heartbeat` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:94` |
| GET | `/api/v1/gateways/{gateway_id}/runtime` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:95` |
| GET | `/api/v1/identities` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:142` |
| GET | `/api/v1/identities/{entityId}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:143` |
| GET | `/api/v1/latest` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:168` |
| POST | `/api/v1/login` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:67` |
| GET | `/api/v1/metrics/summary` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:52` |
| GET | `/api/v1/network` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:45` |
| POST | `/api/v1/ota/access-grants` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:110` |
| GET | `/api/v1/ota/campaigns` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:111` |
| POST | `/api/v1/ota/campaigns` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:112` |
| GET | `/api/v1/ota/campaigns/{campaignId}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:113` |
| POST | `/api/v1/ota/campaigns/{campaignId}/pause` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:115` |
| POST | `/api/v1/ota/campaigns/{campaignId}/revoke` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:116` |
| POST | `/api/v1/ota/campaigns/{campaignId}/start` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:114` |
| GET | `/api/v1/ota/releases/{release_id}/chunks/{index}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:61` |
| POST | `/api/v1/ota/releases/{release_id}/key-grant` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:62` |
| GET | `/api/v1/ota/releases/{release_id}/manifest` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:60` |
| GET | `/api/v1/peers` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:47` |
| GET | `/api/v1/pending` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:124` |
| GET | `/api/v1/pending-votes` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:49` |
| GET | `/api/v1/permissioning/accounts` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:51` |
| GET | `/api/v1/permissioning/nodes` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:50` |
| POST | `/api/v1/permissioning/nodes/propose-add` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:53` |
| POST | `/api/v1/permissioning/nodes/propose-remove` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:54` |
| POST | `/api/v1/publishers/authorize` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:161` |
| POST | `/api/v1/recover-pending` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:128` |
| GET | `/api/v1/revocations` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:155` |
| GET | `/api/v1/runs` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:167` |
| GET | `/api/v1/status` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:120` |
| GET | `/api/v1/storage/status` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:33` |
| GET | `/api/v1/system/health` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:31` |
| GET | `/api/v1/system/topology` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:40` |
| POST | `/api/v1/tamper-check` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:129` |
| GET | `/api/v1/trust-view` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:158` |
| GET | `/api/v1/trusted-nodes` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:146` |
| POST | `/api/v1/upload` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:99` |
| GET | `/api/v1/validators` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:48` |
| POST | `/api/v1/vehicles/authorize` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:162` |
| POST | `/api/v1/vehicles/register` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:84` |
| POST | `/api/v1/verify-chain` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:125` |
| DELETE | `/api/v1/{release_id}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:106` |
| GET | `/api/v1/{release_id}` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:101` |
| POST | `/api/v1/{release_id}/anchor` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:105` |
| GET | `/api/v1/{release_id}/chunks` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:102` |
| POST | `/api/v1/{release_id}/publish` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:103` |
| POST | `/api/v1/{release_id}/revoke` | JWT/RBAC | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:104` |
| GET | `/health` | None | IMPLEMENTED | `apps/cloud-api-go/internal/http/router.go:26` |

### Gateway C++

| 方法 | 路径 | 鉴权 | 实现状态 | 源码位置 |
|---|---|---|---|---|
| POST | `/api/v1/gateway/context/evaluate` | None | IMPLEMENTED | `apps/gateway-cpp/src/gateway_api_routes.cpp:127` |
| GET | `/api/v1/gateway/context/latest` | None | IMPLEMENTED | `apps/gateway-cpp/src/gateway_api_routes.cpp:169` |
| POST | `/api/v1/gateway/evidence/events` | None | IMPLEMENTED | `apps/gateway-cpp/src/gateway_api_routes.cpp:145` |
| POST | `/api/v1/gateway/ota/install` | None | IMPLEMENTED | `apps/gateway-cpp/src/gateway_api_routes.cpp:79` |
| POST | `/api/v1/gateway/ota/verify-install` | None | IMPLEMENTED | `apps/gateway-cpp/src/gateway_api_routes.cpp:58` |
| GET | `/api/v1/gateway/risks` | None | IMPLEMENTED | `apps/gateway-cpp/src/gateway_api_routes.cpp:173` |
| POST | `/api/v1/gateway/signals/evaluate` | None | IMPLEMENTED | `apps/gateway-cpp/src/gateway_api_routes.cpp:108` |
| GET | `/health` | None | IMPLEMENTED | `apps/gateway-cpp/src/gateway_api_routes.cpp:38` |

### Signal Hub

| 方法 | 路径 | 鉴权 | 实现状态 | 源码位置 |
|---|---|---|---|---|
| GET | `/api/v1/signals` | None/internal network | IMPLEMENTED | `apps/signal-hub/app/api/signals.py:9` |
| GET | `/api/v1/signals/adapters/status` | None/internal network | IMPLEMENTED | `apps/signal-hub/app/api/signals.py:47` |
| GET | `/api/v1/signals/catalog` | None/internal network | IMPLEMENTED | `apps/signal-hub/app/api/signals.py:13` |
| POST | `/api/v1/signals/replay/csv` | None/internal network | IMPLEMENTED | `apps/signal-hub/app/api/signals.py:36` |
| POST | `/api/v1/signals/replay/stop` | None/internal network | IMPLEMENTED | `apps/signal-hub/app/api/signals.py:43` |
| GET | `/api/v1/signals/snapshot/latest` | None/internal network | IMPLEMENTED | `apps/signal-hub/app/api/signals.py:17` |
| POST | `/api/v1/signals/update` | None/internal network | IMPLEMENTED | `apps/signal-hub/app/api/signals.py:21` |
| GET | `/health` | None/internal network | IMPLEMENTED | `apps/signal-hub/app/main.py:56` |

### Vehicle Digital Twin

| 方法 | 路径 | 鉴权 | 实现状态 | 源码位置 |
|---|---|---|---|---|
| GET | `/api/v1/vehicle-twin/status` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:7` |
| GET | `/api/v1/vehicle-twin/vehicles` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:11` |
| GET | `/api/v1/vehicle-twin/vehicles/{vehicle_id}` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:15` |
| GET | `/api/v1/vehicle-twin/vehicles/{vehicle_id}/ecus` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:43` |
| GET | `/api/v1/vehicle-twin/vehicles/{vehicle_id}/ecus/{ecu_id}` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:47` |
| POST | `/api/v1/vehicle-twin/vehicles/{vehicle_id}/ecus/{ecu_id}/rollback` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:52` |
| POST | `/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/activate` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:35` |
| POST | `/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/check-campaign` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:20` |
| POST | `/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/download` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:24` |
| POST | `/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/install` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:31` |
| POST | `/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/report` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/api/vehicle_twin.py:39` |
| GET | `/health` | None/internal network | IMPLEMENTED | `apps/vehicle-digital-twin/app/main.py:31` |

## 6. 每类接口业务规则

### 6.1 Cloud API / Auth

登录接口必须校验用户名、密码和用户状态；成功后返回 token、用户信息、角色和权限。登出接口建议使 token 进入服务端 denylist 或缩短 token 生命周期。`/auth/me` 用于前端恢复会话，不应返回密码散列、JWT secret、私钥等敏感字段。

### 6.2 Cloud API / OTA

OTA 上传必须真实计算固件 SHA-256，生成 manifest、chunk 元数据和加密对象；发布、吊销、anchor 操作必须进入审计日志。Key Grant 需要绑定 `vehicle_id`、`gateway_id`、`release_id`、授权状态、过期时间和吊销状态；错误车辆或吊销网关不能获取解密材料。当前是否真实完成 AES-GCM 和 KEK wrap 以源码与测试报告为准，无法运行的环境项标为 PARTIAL。

### 6.3 Gateway C++ / OTA 与信号策略

Gateway 是车端最终安全裁决者。`/api/v1/gateway/ota/verify-install` 与 `/api/v1/gateway/ota/install` 应解析 manifest、校验 hash、版本、授权、slot 状态和解密结果。信号接口应校验范围、单位、时间戳、重放、洪泛和跨域一致性。Cloud API 只能汇聚、展示、审计与上链，不能绕过 Gateway 做车端最终放行。

### 6.4 Evidence / Anchor

Evidence event 应包含 `event_id`、`seq`、`timestamp`、`domain`、`action`、`decision`、`payload_hash`、`prev_hash`、`event_hash`。只有拿到真实 `tx_hash` 与 `block_number` 才能标记 `ANCHORED`。Besu RPC 失败、节点离线或 pending 未清理时必须显示 `PENDING/PARTIAL`，禁止假装成功。

### 6.5 V2X 与 Digital Key

V2X 消息需包含 `sender_id`、`message_id`、`timestamp`、`geo`、`event_type`、`risk_level`、签名或信誉字段。合法身份恶意上报不能只凭身份放行，必须通过 CandidatePool、阈值投票和事件一致性校验。Digital Key 必须绑定车辆、车主、设备、网关、授权状态、吊销状态和有效期，并提供 replay 防护或明确 PARTIAL。

## 7. 错误码表

| 错误码 | HTTP | 含义 | 处理建议 |
|---|---:|---|---|
| VALIDATION_ERROR | 400 | 请求字段缺失、类型错误或非法值 | 前端提示字段错误，测试记录原始请求 |
| UNAUTHORIZED | 401 | 未登录或 token 无效 | 重新登录 |
| FORBIDDEN | 403 | 权限不足 | 检查 RBAC 角色 |
| NOT_FOUND | 404 | 资源不存在 | 检查 ID 与环境 |
| CONFLICT | 409 | 状态冲突、重复请求、并发冲突 | 使用幂等键或刷新状态 |
| CHAIN_UNAVAILABLE | 503 | Besu RPC 不可用 | 标记 pending，等待恢复 |
| STORAGE_UNAVAILABLE | 503 | MinIO 或对象存储不可用 | 重试或检查存储服务 |
| DATABASE_UNAVAILABLE | 503 | MySQL 不可用 | 检查连接池和迁移 |
| POLICY_DENY | 200/403 | Gateway 策略拒绝 | 展示 DENY 原因并写证据 |
| PARTIAL_IMPLEMENTATION | 501 | 当前仅部分实现 | 不参与生产验收 |

## 8. 调用示例

```bash
curl -s http://localhost:8080/health
curl -s -X POST http://localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' -d '{"username":"admin","password":"AegisDrive@123456"}'
curl -s -H 'Authorization: Bearer <token>' http://localhost:8080/api/v1/fleet/vehicles
curl -s -X POST http://localhost:8090/api/v1/gateway/signals/evaluate -H 'Content-Type: application/json' -d '{"vehicle_id":"veh-001","signals":[]}'
```

PowerShell 示例：

```powershell
Invoke-RestMethod -Uri http://localhost:8080/health
$login = Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/auth/login -ContentType 'application/json' -Body '{"username":"admin","password":"AegisDrive@123456"}'
Invoke-RestMethod -Uri http://localhost:8080/api/v1/fleet/vehicles -Headers @{ Authorization = "Bearer $($login.data.token)" }
```

前端 TypeScript 示例：

```ts
const res = await cloudApi.get('/api/v1/fleet/vehicles')
if (!res.success) throw new Error(res.error?.message ?? 'request failed')
```

## 9. OpenAPI / Swagger

当前源码扫描未发现稳定 OpenAPI/Swagger 输出端点。本轮生成静态接口表；后续建议 Go Cloud API 增加 OpenAPI 注解或通过 route metadata 导出 `openapi.json`。

## 10. 接口验收结果

本文件完成了源码级接口扫描和文档生成。由于当前生成环境未同时启动 MySQL、MinIO、Besu、Gateway、Signal Hub、Vehicle Twin，运行态接口验收标记为 SKIPPED/PARTIAL；实际联调结果以 `reports/test-runs/*/summary.md` 为准。
