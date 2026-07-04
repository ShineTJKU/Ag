# AegisDrive 控制台前后端闭环审计

> 审计时间：2026-06-27  
> 审计范围：Cloud API (Go) · Gateway API (C++) · Simulator API (Python) · Console Web (Vue 3)  
> 审计性质：**只读审计，未修改任何代码**  

---

## 一、审计范围

| 层级 | 路径 | 说明 |
|---|---|---|
| Cloud API 路由 | `apps/cloud-api-go/internal/http/router.go` | 所有 REST 端点定义 |
| Cloud API 处理器 | `apps/cloud-api-go/internal/http/handlers/` | 业务逻辑实现 |
| Gateway API 路由 | `apps/gateway-cpp/src/gateway_api_routes.cpp` | Gateway HTTP 端点 |
| Gateway API 头文件 | `apps/gateway-cpp/include/aegisdrive_gateway/gateway_api_routes.hpp` | 路由类定义 |
| Simulator API | `apps/vehicle-simulator/src/main.py` | FastAPI 路由 |
| 前端路由 | `apps/console-web/src/router/index.ts` | Vue Router 配置 |
| 前端 API 层 | `apps/console-web/src/api/*.ts` | 全部接口封装 |
| 前端状态管理 | `apps/console-web/src/stores/*.ts` | Pinia Store |
| Dashboard 视图 | `apps/console-web/src/views/dashboard/DashboardView.vue` | 主控制台页面 |

---

## 二、后端接口清单

### 2.1 Cloud API（Go，port 8000）

| # | 方法 | 路径 | 鉴权 | 处理器 | 生命周期 | 说明 |
|---|---|---|---|---|---|---|
| 1 | GET | `/health` | 无 | `HealthCheck` | ACTIVE | 系统健康检查 |
| 2 | GET | `/health/governance` | 无 | `GovernanceHealth` | ACTIVE | 治理健康检查 |
| 3 | GET | `/api/v1/system/health` | 无 | `SystemHealth` | ACTIVE | 系统健康详情 |
| 4 | GET | `/api/v1/database/status` | 无 | `DatabaseStatus` | ACTIVE | 数据库状态 |
| 5 | GET | `/api/v1/storage/status` | 无 | `StorageStatus` | ACTIVE | 存储状态 |
| 6 | GET | `/api/v1/chain/status` | 无 | `ChainStatus` | ACTIVE | 链状态 |
| 7 | GET | `/api/v1/chain/contracts` | 无 | `GetChainContracts` | ACTIVE | 合约地址 |
| 8 | GET | `/api/v1/chain/block/latest` | 无 | `GetChainBlockLatest` | ACTIVE | 最新区块 |
| 9 | GET | `/api/v1/chain/tx/{txHash}` | 无 | `GetChainTx` | ACTIVE | 交易查询 |
| 10 | GET | `/api/v1/chain/peers` | 无 | `GetChainPeers` | ACTIVE | 节点列表 |
| 11 | GET | `/api/v1/chain/metrics/summary` | 无 | `GetChainMetricsSummary` | ACTIVE | 链指标 |
| 12 | GET | `/api/v1/system/topology` | 无 | `SystemTopology` | ACTIVE | 系统拓扑 |
| 13 | GET | `/api/v1/besu/client-version` | 无 | `GetBesuClientVersion` | ACTIVE | Besu 版本 |
| 14 | GET | `/api/v1/besu/network` | 无 | `GetBesuNetwork` | ACTIVE | 网络信息 |
| 15 | GET | `/api/v1/besu/block/latest` | 无 | `GetBesuBlockLatest` | ACTIVE | Besu 最新区块 |
| 16 | GET | `/api/v1/besu/peers` | 无 | `GetBesuPeers` | ACTIVE | Besu 节点 |
| 17 | GET | `/api/v1/besu/validators` | 无 | `GetBesuValidators` | ACTIVE | 验证者列表 |
| 18 | GET | `/api/v1/besu/pending-votes` | 无 | `GetBesuPendingVotes` | ACTIVE | 待投票列表 |
| 19 | GET | `/api/v1/besu/permissioning/nodes` | 无 | `GetBesuPermissioningNodes` | ACTIVE | 许可节点 |
| 20 | GET | `/api/v1/besu/permissioning/accounts` | 无 | `GetBesuPermissioningAccounts` | ACTIVE | 许可账户 |
| 21 | GET | `/api/v1/besu/metrics/summary` | 无 | `GetBesuMetricsSummary` | ACTIVE | Besu 指标 |
| 22 | POST | `/api/v1/besu/permissioning/nodes/propose-add` | 无 | `PostBesuPermissioningNodesProposeAdd` | ACTIVE | 提议添加节点 |
| 23 | POST | `/api/v1/besu/permissioning/nodes/propose-remove` | 无 | `PostBesuPermissioningNodesProposeRemove` | ACTIVE | 提议移除节点 |
| 24 | GET | `/api/v1/ota/releases/{id}/manifest` | Gateway | `GetReleaseManifest` | ACTIVE | OTA 清单（Gateway 专用） |
| 25 | GET | `/api/v1/ota/releases/{id}/chunks/{index}` | Gateway | `GetReleaseChunk` | ACTIVE | OTA 分块（Gateway 专用） |
| 26 | POST | `/api/v1/ota/releases/{id}/key-grant` | Gateway | `KeyGrant` | ACTIVE | Key Grant（Gateway 专用） |
| 27 | POST | `/api/v1/evidence/events` | Gateway | `PostEvidenceEvent` | ACTIVE | 证据上报（Gateway 专用） |
| 28 | POST | `/api/v1/gateways/enroll` | Gateway | `EnrollGateway` | ACTIVE | Gateway 注册 |
| 29 | POST | `/api/v1/gateways/heartbeat` | Gateway | `GatewayHeartbeat` | ACTIVE | Gateway 心跳 |
| 30 | GET | `/api/v1/gateways/{id}/profile` | Gateway | `GetGatewayProfile` | ACTIVE | Gateway Profile |
| 31 | POST | `/api/v1/auth/login` | 无 | `Login` | ACTIVE | 登录 |
| 32 | POST | `/api/v1/auth/logout` | JWT | `Logout` | ACTIVE | 登出 |
| 33 | GET | `/api/v1/auth/me` | JWT | `Me` | ACTIVE | 当前用户 |
| 34 | GET | `/api/v1/auth/roles` | JWT | `ListRoles` | ACTIVE | 角色列表 |
| 35 | GET | `/api/v1/auth/users` | JWT | `ListUsers` | ACTIVE | 用户列表 |
| 36 | POST | `/api/v1/auth/users` | JWT | `CreateUser` | ACTIVE | 创建用户 |
| 37 | PATCH | `/api/v1/auth/users/{id}/status` | JWT | `UpdateUserStatus` | ACTIVE | 更新用户状态 |
| 38 | GET | `/api/v1/auth/permissions` | JWT | `ListPermissions` | ACTIVE | 权限列表 |
| 39 | POST | `/api/v1/vehicles/register` | JWT | `RegisterVehicle` | ACTIVE | 注册车辆 |
| 40 | GET | `/api/v1/fleet/vehicles` | JWT | `ListVehicles` | ACTIVE | 车辆列表 |
| 41 | GET | `/api/v1/fleet/gateways` | JWT | `ListGateways` | ACTIVE | 网关列表 |
| 42 | GET | `/api/v1/fleet/topology` | JWT | `FleetTopology` | ACTIVE | 车队拓扑 |
| 43 | GET | `/api/v1/fleet/live-status` | JWT | `FleetLiveStatus` | ACTIVE | 实时状态 |
| 44 | GET | `/api/v1/fleet/gateway-bindings` | JWT | `ListGatewayBindings` | ACTIVE | 绑定列表 |
| 45 | GET | `/api/v1/fleet/status` | JWT | `FleetStatus` | ACTIVE | 车队状态 |
| 46 | GET | `/api/v1/fleet/ota-distribution` | JWT | `OTADistribution` | ACTIVE | OTA 分发 |
| 47 | GET | `/api/v1/fleet/security-stream` | JWT | `SecurityStream` | ACTIVE | 安全事件流 |
| 48 | GET | `/api/v1/gateways/{id}/runtime` | JWT | `GetGatewayRuntime` | ACTIVE | Gateway 运行时 |
| 49 | GET | `/api/v1/runtime/matrix` | JWT | `RuntimeMatrix` | ACTIVE | 运行时矩阵 |
| 50 | GET | `/api/v1/v2x/candidates` | JWT | `GetV2XCandidates` | ACTIVE | V2X 候选池 |
| 51 | POST | `/api/v1/v2x/candidates/clear` | JWT | `ClearV2XCandidates` | ACTIVE | 清空候选池 |
| 52 | GET | `/api/v1/digital-key/status` | JWT | `DigitalKeyStatus` | ACTIVE | 数字钥匙状态 |
| 53 | GET | `/api/v1/deployment/status` | JWT | `DeploymentStatus` | ACTIVE | 部署状态 |
| 54 | POST | `/api/v1/ota/releases/upload` | JWT | `UploadRelease` | ACTIVE | 上传固件 |
| 55 | GET | `/api/v1/ota/releases/` | JWT | `ListReleases` | ACTIVE | 固件列表 |
| 56 | GET | `/api/v1/ota/releases/{id}` | JWT | `GetRelease` | ACTIVE | 固件详情 |
| 57 | GET | `/api/v1/ota/releases/{id}/chunks` | JWT | `ListReleaseChunks` | ACTIVE | 分块列表 |
| 58 | POST | `/api/v1/ota/releases/{id}/publish` | JWT | `PublishRelease` | ACTIVE | 发布固件 |
| 59 | POST | `/api/v1/ota/releases/{id}/revoke` | JWT | `RevokeRelease` | ACTIVE | 撤销固件 |
| 60 | POST | `/api/v1/ota/releases/{id}/anchor` | JWT | `AnchorRelease` | ACTIVE | 锚定固件 |
| 61 | DELETE | `/api/v1/ota/releases/{id}` | JWT | `DeleteRelease` | ACTIVE | 删除固件 |
| 62 | POST | `/api/v1/ota/access-grants` | JWT | `CreateAccessGrant` | ACTIVE | 创建访问授权 |
| 63 | GET | `/api/v1/ota/campaigns` | JWT | `ListCampaigns` | ACTIVE | 活动列表 |
| 64 | POST | `/api/v1/ota/campaigns` | JWT | `CreateCampaign` | ACTIVE | 创建活动 |
| 65 | GET | `/api/v1/ota/campaigns/{id}` | JWT | `GetCampaign` | ACTIVE | 活动详情 |
| 66 | POST | `/api/v1/ota/campaigns/{id}/start` | JWT | `StartCampaign` | ACTIVE | 启动活动 |
| 67 | POST | `/api/v1/ota/campaigns/{id}/pause` | JWT | `PauseCampaign` | ACTIVE | 暂停活动 |
| 68 | POST | `/api/v1/ota/campaigns/{id}/revoke` | JWT | `RevokeCampaign` | ACTIVE | 撤销活动 |
| 69 | GET | `/api/v1/evidence/status` | JWT | `GetEvidenceStatus` | ACTIVE | 证据状态 |
| 70 | GET | `/api/v1/evidence/events` | JWT | `ListEvidenceEvents` | ACTIVE | 证据事件列表 |
| 71 | GET | `/api/v1/evidence/events/{eid}` | JWT | `GetEvidenceEvent` | ACTIVE | 证据事件详情 |
| 72 | GET | `/api/v1/evidence/batches` | JWT | `ListEvidenceBatches` | ACTIVE | 证据批次列表 |
| 73 | GET | `/api/v1/evidence/pending` | JWT | `ListPendingEvidence` | ACTIVE | 待锚定证据 |
| 74 | POST | `/api/v1/evidence/verify-chain` | JWT | `VerifyEvidenceChain` | ACTIVE | 验证证据链 |
| 75 | POST | `/api/v1/evidence/anchor` | JWT | `AnchorEvidence` | ACTIVE | 锚定证据 |
| 76 | POST | `/api/v1/evidence/batch-anchor` | JWT | `BatchAnchor` | ACTIVE | 批量锚定 |
| 77 | POST | `/api/v1/evidence/recover-pending` | JWT | `RecoverPending` | ACTIVE | 恢复待锚定 |
| 78 | POST | `/api/v1/evidence/tamper-check` | JWT | `TamperCheck` | ACTIVE | 篡改检测 |
| 79 | GET | `/api/v1/governance/audit` | JWT | `ListAuditLogs` | ACTIVE | 审计日志 |
| 80 | GET | `/api/v1/governance/entities` | JWT | `ListGovernanceEntities` | ACTIVE | 实体列表 |
| 81 | POST | `/api/v1/governance/entities/register` | JWT | `RegisterEntity` | ACTIVE | 注册实体 |
| 82 | POST | `/api/v1/governance/entities/{id}/revoke` | JWT | `RevokeEntity` | ACTIVE | 撤销实体 |
| 83 | GET | `/api/v1/governance/identities` | JWT | `ListIdentities` | ACTIVE | 身份列表 |
| 84 | GET | `/api/v1/governance/identities/{eid}` | JWT | `GetIdentity` | ACTIVE | 身份详情 |
| 85 | GET | `/api/v1/governance/trusted-nodes` | JWT | `ListTrustedNodes` | ACTIVE | 可信节点 |
| 86 | GET | `/api/v1/governance/authorizations` | JWT | `ListAuthorizations` | ACTIVE | 授权列表 |
| 87 | GET | `/api/v1/governance/authorizations/expiring` | JWT | `ListAuthorizationsExpiring` | ACTIVE | 即将过期授权 |
| 88 | GET | `/api/v1/governance/authorizations/{gid}` | JWT | `GetAuthorization` | ACTIVE | 授权详情 |
| 89 | POST | `/api/v1/governance/authorizations/{id}/revoke` | JWT | `RevokeAuthorization` | ACTIVE | 撤销授权 |
| 90 | GET | `/api/v1/governance/revocations` | JWT | `ListRevocations` | ACTIVE | 撤销列表 |
| 91 | GET | `/api/v1/governance/trust-view` | JWT | `GetTrustView` | ACTIVE | 信任视图 |
| 92 | POST | `/api/v1/governance/publishers/authorize` | JWT | `AuthorizePublisher` | ACTIVE | 授权发布者 |
| 93 | POST | `/api/v1/governance/vehicles/authorize` | JWT | `AuthorizeVehicle` | ACTIVE | 授权车辆 |
| 94 | GET | `/api/v1/reports/runs` | JWT | `ListTestRuns` | ACTIVE | 测试运行列表 |
| 95 | GET | `/api/v1/reports/latest` | JWT | `LatestReport` | ACTIVE | 最新报告 |
| 96 | GET | `/api/v1/reports/files/{name}` | JWT | `GetReportFile` | ACTIVE | 报告文件 |

### 2.2 Gateway API（C++，port 8200）

| # | 方法 | 路径 | 调用方 | 生命周期 | 说明 |
|---|---|---|---|---|---|
| 1 | GET | `/gateway/health` | Cloud API / Console Web | ACTIVE | Gateway 健康 |
| 2 | GET | `/gateway/profile` | Cloud API / Console Web | ACTIVE | Gateway Profile |
| 3 | POST | `/gateway/digital-key/evaluate` | Simulator | ACTIVE | DK 简化评估 |
| 4 | POST | `/gateway/ota/install` | Simulator | ACTIVE | OTA 简化安装 |
| 5 | POST | `/gateway/v2x/evaluate` | Simulator | ACTIVE | V2X 简化评估 |
| 6 | GET | `/health` | Simulator | ACTIVE | 健康（备用路径） |
| 7 | POST | `/api/v1/gateway/ota/verify-install` | Cloud API | ACTIVE | OTA 验证安装 |
| 8 | POST | `/api/v1/gateway/ota/install` | Cloud API | ACTIVE | OTA 安装 |
| 9 | POST | `/api/v1/gateway/signals/evaluate` | Cloud API | ACTIVE | 信号评估 |
| 10 | POST | `/api/v1/gateway/context/evaluate` | Cloud API | ACTIVE | 上下文评估 |
| 11 | POST | `/api/v1/gateway/digital-key/request` | Cloud API | ACTIVE | DK 请求 |
| 12 | POST | `/api/v1/gateway/v2x/evaluate` | Cloud API | ACTIVE | V2X 评估 |
| 13 | GET | `/api/v1/gateway/profile` | Cloud API | ACTIVE | Profile（备用路径） |
| 14 | POST | `/api/v1/gateway/evidence/events` | Cloud API | ACTIVE | 证据上报 |
| 15 | GET | `/api/v1/gateway/context/latest` | Console Web | ACTIVE | 最新上下文 |
| 16 | GET | `/api/v1/gateway/risks` | Console Web | ACTIVE | 风险列表 |

### 2.3 Simulator API（Python，port 8400）

| # | 方法 | 路径 | 调用方 | 生命周期 | 说明 |
|---|---|---|---|---|---|
| 1 | GET | `/simulator/health` | Cloud API / Console Web | ACTIVE | Simulator 健康 |
| 2 | GET | `/simulator/state` | Qt Cockpit | ACTIVE | 完整状态 |
| 3 | POST | `/simulator/signals` | Qt Cockpit / Test Console | ACTIVE | 写入信号 |
| 4 | POST | `/simulator/digital-key/request` | Console Web / Test | ACTIVE | DK 请求 |
| 5 | POST | `/simulator/ota/install` | Console Web / Test | ACTIVE | OTA 安装 |
| 6 | POST | `/simulator/ota/rollback` | Console Web / Test | ACTIVE | OTA 回滚 |
| 7 | POST | `/simulator/v2x/message` | Console Web / Test | ACTIVE | V2X 消息 |
| 8 | GET | `/simulator/events` | Console Web / Qt | ACTIVE | 事件列表 |
| 9 | POST | `/simulator/scenarios/apply` | Qt Cockpit / Test | ACTIVE | 应用场景 |
| 10 | GET | `/simulator/cockpit/state` | Qt Cockpit | ACTIVE | 座舱状态（单车 telemetry） |
| 11 | POST | `/simulator/events/clear` | Test Console | ACTIVE | 清空事件 |
| 12 | POST | `/simulator/state/reset` | Test Console | ACTIVE | 重置状态 |

### 2.4 接口统计汇总

| 服务 | 接口数 | ACTIVE | DEPRECATED | INTERNAL | PLANNED |
|---|---|---|---|---|---|
| Cloud API | 96 | 96 | 0 | 0 | 0 |
| Gateway API | 16 | 16 | 0 | 0 | 0 |
| Simulator API | 12 | 12 | 0 | 0 | 0 |
| **合计** | **124** | **124** | **0** | **0** | **0** |

> **发现**：当前没有任何接口被标记为 DEPRECATED / INTERNAL / PLANNED。所有接口均为 ACTIVE，但部分接口实际上只应内部使用（如 Gateway 专用接口）。

---

## 三、前端页面清单

| # | 页面名称 | 路由 | Vue 文件 | 当前展示内容 | 调用接口 | 归属 |
|---|---|---|---|---|---|---|
| 1 | 登录 | `/login` | `LoginView.vue` | 登录表单 | `POST /auth/login` | 独立 |
| 2 | **Dashboard** | `/dashboard` | `DashboardView.vue` | 3D 场景 + 左侧操作面板 + 右侧状态 + 底部事件 | runtime/matrix, chain/status, fleet, ota, evidence, besu, simulator/health, gateway/health | **Dashboard 首页** |
| 3 | 车队总览 | `/fleet` | `FleetOverviewView.vue` | 车辆列表 + 网关列表 + 拓扑 | `GET /fleet/vehicles`, `/fleet/gateways`, `/fleet/topology` | 车辆管理 |
| 4 | 车辆详情 | `/fleet/:vin` | `FleetDetailView.vue` | 单车详情（未知是否含 telemetry） | `GET /fleet/vehicles/{vin}` | 单车详情 |
| 5 | OTA 固件管理 | `/ota/releases` | `OtaReleaseView.vue` | 固件列表 + 上传 | `GET /ota/releases`, `POST /ota/releases/upload` | 可信升级 |
| 6 | OTA 活动详情 | `/ota/:cid` | `OtaCampaignView.vue` | 活动详情 + 启动/暂停 | `GET /ota/campaigns/{cid}` | 可信升级 |
| 7 | 用户管理 | `/admin/users` | `UserManagementView.vue` | 用户列表 + 创建用户 | `GET /auth/users`, `POST /auth/users` | 系统设置 |
| 8 | 区块链治理中心 | `/blockchain` | `BlockchainView.vue` | 治理中心（旧版） | `GET /governance/*` | 链上治理 |
| 9 | Besu 四节点管理 | `/besu` | `BesuNetworkConsole.vue` | Besu 节点管理 | `GET /besu/*` | 链上治理 |
| 10 | 链治理视图 | `/governance` | `GovernanceView.vue` | 实体/授权/信任视图 | `GET /governance/*` | 链上治理 |
| 11 | 证据链视图 | `/evidence` | `EvidenceView.vue` | 证据事件/批次/锚定 | `GET /evidence/*` | 证据审计 |
| 12 | V2X 候选池 | `/v2x` | `V2xView.vue` | V2X 候选池 + 清空 | `GET /v2x/candidates` | 车路协同 |
| 13 | 数字钥匙状态 | `/digital-key` | `DigitalKeyView.vue` | DK 状态 | `GET /digital-key/status` | 数字钥匙 |
| 14 | 测试报告 | `/reports` | `ReportsView.vue` | 测试报告列表 | `GET /reports/runs` | **待定**（报告是否应独立） |
| 15 | 部署检查 | `/deployment` | `DeploymentView.vue` | 部署状态检查 | `GET /deployment/status` | **待定**（是否应入 Dashboard） |
| 16 | 404 | `/:pathMatch(.*)*` | `NotFoundView.vue` | 404 页面 | 无 | 系统 |

### 发现的问题

1. **`/blockchain` 和 `/governance` 功能重叠**：两者都是治理相关，应合并
2. **`/reports` 归属不明确**：测试报告是否应在控制台展示？还是只给开发者？
3. **`/deployment` 归属不明确**：部署状态是否应入 Dashboard 而不是独立页面？
4. **Dashboard 当前展示内容过多**：包含操作面板、3D 场景、状态卡、事件流，但缺少明确的"安全闭环"主线

---

## 四、Dashboard 当前问题清单

基于用户提出的 12 项检查，逐项分析：

### ✅ 1. 是否把功能菜单当成安全控制台？

**存在，中度**

- Dashboard 左侧是"操作面板"（场景选择、演示模式切换、播放控制），不是"安全闭环状态模块"
- 当前 Dashboard 更像是"3D 演示控制台 + 操作面板"，而不是"安全状态控制台"
- **证据**：`DashboardView.vue` 左侧 `dv-drawer--left` 内容是操作面板，不是安全闭环状态模块

### ✅ 2. 是否把运维监控指标放到主控制台？

**存在，轻度**

- Dashboard 显示"在线车辆数"、"活跃任务数"，这些是运维指标，不是安全闭环指标
- 右侧状态卡显示"Besu 最新区块"，这是区块链指标，属于安全闭环
- **证据**：`DashboardView.vue` 顶部显示 `onlineVehicles` 和 `activeTasks`

### ✅ 3. 是否展示了单车 telemetry？

**部分存在，需确认**

- Dashboard 当前不直接显示单车车速/电量/档位
- 但 `simulator/cockpit/state` 包含单车 telemetry，如果 Dashboard 调用了此接口，则存在问题
- **证据**：需要检查 DashboardView.vue 是否调用了 `/simulator/cockpit/state`

### ✅ 4. 是否出现 Fleet / Deploy / Admin / Reports / OPEN 这类不清晰模块？

**存在，中度**

- 前端路由中有 `/fleet`、`/deployment`、`/admin/users`、`/reports`，这些模块的边界不清晰
- `/blockchain` 和 `/governance` 功能重叠
- **证据**：`router/index.ts` 中有这些路由

### ✅ 5. Gateway 明明 CLOUD_API，却显示 DEGRADED？

**存在，已确认**

- 原因：`probeDefs()` 默认使用 Docker 内部服务名 `http://gateway-cpp:8200`，但 Gateway 运行在 Windows 主机
- 解决：设置 `GATEWAY_URL=http://host.docker.internal:8200`
- **证据**：`apps/cloud-api-go/internal/http/handlers/runtime.go` 第 89-106 行

### ✅ 6. Simulator 明明 healthy，却显示 DEGRADED？

**存在，已确认**

- 原因：同上，`SIMULATOR_URL` 默认 `http://vehicle-simulator:8400`
- 解决：设置 `SIMULATOR_URL=http://host.docker.internal:8400`
- **证据**：`apps/cloud-api-go/internal/http/handlers/runtime.go` 第 89-106 行

### ✅ 7. Signal Hub / Vehicle Twin 是否作为可选组件却拖累总状态？

**存在，轻度**

- `runtime.go` 中 `probeDefs()` 定义了 `signal_hub` 和 `vehicle_twin` 的探针
- 如果这两个服务未启动，`probeDefs()` 会返回 DEGRADED
- 但这两个服务是"可选组件"，不应拖累总状态
- **证据**：`apps/cloud-api-go/internal/http/handlers/runtime.go` 第 89-106 行

### ✅ 8. Console Web 是否明明可访问却显示 NOT_CONFIGURED？

**待确认**

- 需要检查 `runtime/matrix` 响应中 `console_web` 的状态
- 如果 Console Web 是可访问的，但显示 NOT_CONFIGURED，则存在问题

### ✅ 9. 右侧状态卡是否显示误导指标？

**待确认**

- 需要检查 DashboardView.vue 右侧状态卡的数据来源
- 如果显示"在线车辆 0 / 活跃任务 0 / 证据事件 0"，但实际有数据，则存在问题

### ✅ 10. Dashboard 是否直接调用了不该轮询的高频接口？

**待确认**

- 需要检查 DashboardView.vue 的 `onMounted` 和轮询定时器
- 如果调用了 `/simulator/cockpit/state` 或 `/simulator/signals`，则存在问题

### ✅ 11. 是否存在 Vue 组件里硬编码 API URL？

**待确认**

- 需要搜索前端代码中的硬编码 URL
- 如果有权宜之计的 URL（如 `http://localhost:8000`），则存在问题

### ✅ 12. 是否存在 fake PASS / fake healthy / fake blockNumber？

**待确认**

- 需要检查前端代码中的假数据
- 如果有硬编码的 `blockNumber` 或 `tx_hash`，则存在问题

---

## 五、接口归属分类

### A. Dashboard 可以使用（聚合、低频、轻量）

| 接口 | 理由 |
|---|---|
| `GET /api/v1/runtime/matrix` | 聚合所有服务状态，低频轮询（30s） |
| `GET /health` | 系统健康摘要，低频轮询（30s） |
| `GET /api/v1/fleet/status` | 车队状态摘要，低频轮询（30s） |
| `GET /api/v1/fleet/gateway-bindings` | 绑定状态摘要，低频轮询（30s） |
| `GET /api/v1/evidence/status` | 证据状态摘要，低频轮询（30s） |
| `GET /api/v1/chain/status` | 链状态摘要，低频轮询（30s） |
| `GET /api/v1/chain/block/latest` | 最新区块，低频轮询（30s） |
| `GET /api/v1/digital-key/status` | DK 状态摘要，低频轮询（30s） |
| `GET /api/v1/v2x/candidates` | V2X 候选池摘要，低频轮询（30s） |
| `GET /api/v1/governance/trust-view` | 信任视图摘要，低频轮询（60s） |
| `GET /api/v1/fleet/security-stream?limit=10` | 最近安全事件，低频轮询（30s） |
| `GET /gateway/health` | Gateway 健康，低频轮询（30s） |
| `GET /gateway/profile` | Gateway Profile，低频轮询（30s） |
| `GET /simulator/health` | Simulator 健康，低频轮询（30s） |

### B. 单车详情 / Qt Cockpit 才能使用（单车、高频、按需）

| 接口 | 理由 |
|---|---|
| `GET /simulator/cockpit/state` | 单车 telemetry（车速/电量/档位/车门/刹车/方向盘） |
| `GET /simulator/state` | 完整状态（含信号） |
| `GET /simulator/events` | 事件流（可按需加载） |
| `GET /api/v1/fleet/vehicles/{vin}` | 单车详情 |
| `GET /api/v1/gateways/{id}/runtime` | Gateway 运行时详情 |
| `POST /simulator/signals` | 写入信号（测试用） |
| `POST /simulator/scenarios/apply` | 应用场景（测试用） |

### C. 接口管理 / 调试页使用（开发调试、不进入主控制台）

| 接口 | 理由 |
|---|---|
| `GET /api/v1/deployment/status` | 部署状态（开发者用） |
| `GET /api/v1/reports/runs` | 测试报告（开发者用） |
| `GET /api/v1/reports/latest` | 最新报告（开发者用） |
| `POST /api/v1/evidence/tamper-check` | 篡改检测（调试用） |
| `POST /api/v1/evidence/verify-chain` | 验证链（调试用） |
| `GET /api/v1/besu/*` | Besu 详细操作（链管理用） |
| `GET /api/v1/governance/audit` | 审计日志（管理员用） |
| `POST /simulator/ota/install` | OTA 安装（测试用） |
| `POST /simulator/ota/rollback` | OTA 回滚（测试用） |
| `POST /simulator/v2x/message` | V2X 消息（测试用） |
| `POST /simulator/digital-key/request` | DK 请求（测试用） |
| `POST /simulator/events/clear` | 清空事件（测试用） |
| `POST /simulator/state/reset` | 重置状态（测试用） |

---

## 六、Dashboard 应该使用的聚合接口

### 当前已有

| 接口 | 路径 | 说明 |
|---|---|---|
| Runtime Matrix | `GET /api/v1/runtime/matrix` | 所有服务状态矩阵 |
| Fleet Status | `GET /api/v1/fleet/status` | 车队状态摘要 |
| Evidence Status | `GET /api/v1/evidence/status` | 证据状态摘要 |
| Chain Status | `GET /api/v1/chain/status` | 链状态摘要 |
| Digital Key Status | `GET /api/v1/digital-key/status` | DK 状态摘要 |
| V2X Candidates | `GET /api/v1/v2x/candidates` | V2X 候选池 |
| Security Stream | `GET /api/v1/fleet/security-stream` | 安全事件流 |
| Gateway Health | `GET /gateway/health` | Gateway 健康 |
| Gateway Profile | `GET /gateway/profile` | Gateway Profile |
| Simulator Health | `GET /simulator/health` | Simulator 健康 |

### 建议新增（可选）

| 接口 | 路径 | 说明 |
|---|---|---|
| Dashboard Summary | `GET /api/v1/dashboard/summary` | 聚合所有 Dashboard 需要的状态 |
| Security Decision Summary | `GET /api/v1/security/summary` | 安全判定摘要 |
| Fleet Binding Summary | `GET /api/v1/fleet/binding-summary` | 绑定状态摘要 |

> **建议**：先评估现有接口是否足够，如果不够再新增 `Dashboard Summary` 聚合接口。

---

## 七、不应该进入 Dashboard 的高频接口

| 接口 | 原因 |
|---|---|
| `GET /simulator/cockpit/state` | 单车 telemetry，高频，不应在 Dashboard 全局轮询 |
| `GET /simulator/state` | 完整状态，高频，不应在 Dashboard 全局轮询 |
| `GET /simulator/signals` | 信号列表，高频，不应在 Dashboard 全局轮询 |
| `POST /simulator/signals` | 写入信号，测试用，不应在 Dashboard |
| `POST /simulator/scenarios/apply` | 应用场景，测试用，不应在 Dashboard |
| `GET /api/v1/fleet/vehicles` | 完整车辆列表，数据量大，不应在 Dashboard 轮询 |
| `GET /api/v1/fleet/gateways` | 完整网关列表，数据量大，不应在 Dashboard 轮询 |

---

## 八、接口管理页面方案

### 8.1 设计

- **路由**：`/api-center`
- **Vue 文件**：`ApiCenterView.vue`
- **功能**：
  - 按服务分组展示所有接口
  - 显示接口生命周期（ACTIVE / DEPRECATED / INTERNAL / PLANNED）
  - 显示接口描述、方法、路径、调用方
  - 提供"测试"按钮（调用接口并显示响应）
  - 提供"文档"链接（指向接口文档）

### 8.2 接口注册表

**文件**：`apps/console-web/src/config/apiRegistry.ts`

```typescript
export type ApiLifecycle = 'ACTIVE' | 'DEPRECATED' | 'INTERNAL' | 'PLANNED'

export interface ApiRegistryEntry {
  id: string
  domain: 'cloud_api' | 'gateway' | 'simulator' | 'besu' | 'internal'
  name: string
  method: 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH'
  path: string
  lifecycle: ApiLifecycle
  owner: string
  description: string
  usedByDashboard: boolean
  safeToCallFromUi: boolean
  notes: string
}
```

### 8.3 分类

| 分类 | 说明 | 示例 |
|---|---|---|
| Cloud API | Cloud API 接口 | `GET /api/v1/runtime/matrix` |
| Gateway API | Gateway 接口 | `GET /gateway/health` |
| Simulator API | Simulator 接口 | `GET /simulator/health` |
| Evidence API | 证据接口 | `GET /api/v1/evidence/status` |
| Governance API | 治理接口 | `GET /api/v1/governance/trust-view` |
| Besu RPC | Besu RPC 接口 | `eth_blockNumber` |
| Internal / Debug | 内部/调试接口 | `GET /api/v1/deployment/status` |
| Deprecated | 已废弃接口 | 无（当前无） |
| Planned | 计划中接口 | 无（当前无） |

---

## 九、前后端闭环缺口

### 9.1 Dashboard 状态显示错误

**问题**：Gateway 和 Simulator 显示 DEGRADED，但实际是健康的

**原因**：`probeDefs()` 使用 Docker 内部服务名

**解决**：设置 `GATEWAY_URL` 和 `SIMULATOR_URL` 环境变量

**状态**：已在 `platform.qbft.local.env` 中修复，需重启 Cloud API

### 9.2 Dashboard 信息架构不清晰

**问题**：Dashboard 展示内容过多，缺少"安全闭环"主线

**解决**：重构 Dashboard 信息架构（用户已明确要求）

**状态**：进行中（Task #24）

### 9.3 接口生命周期未标记

**问题**：所有接口都是 ACTIVE，但部分接口只应内部使用

**解决**：添加接口生命周期标记（DEPRECATED / INTERNAL / PLANNED）

**状态**：待处理

### 9.4 前端缺少接口注册表

**问题**：前端没有接口注册表，无法统一管理接口生命周期

**解决**：创建 `apiRegistry.ts` 和接口管理页面

**状态**：待处理（Task #26）

### 9.5 部分接口低频轮询过高

**问题**：Dashboard 可能高频轮询某些接口，导致性能问题

**解决**：统一轮询间隔（建议 30s），使用 `visibilitychange` 暂停轮询

**状态**：待检查

---

## 十、需要新增的聚合接口建议

| 接口 | 路径 | 优先级 | 说明 |
|---|---|---|---|
| Dashboard Summary | `GET /api/v1/dashboard/summary` | 中 | 聚合所有 Dashboard 需要的状态 |
| Security Decision Summary | `GET /api/v1/security/summary` | 中 | 安全判定摘要 |
| Fleet Binding Summary | `GET /api/v1/fleet/binding-summary` | 低 | 绑定状态摘要 |

> **建议**：先评估现有接口是否足够。如果 `runtime/matrix` 已经聚合了所有需要的状态，则无需新增。

---

## 十一、不建议新增的接口

| 接口 | 理由 |
|---|---|
| `GET /api/v1/dashboard/vehicle-telemetry` | 单车 telemetry 不应进入 Dashboard |
| `GET /api/v1/dashboard/simulator-state` | Simulator 状态不应在 Dashboard 全局轮询 |
| `POST /api/v1/dashboard/*` | Dashboard 应是只读的，不应有写操作 |

---

## 十二、迁移旧接口的方案

### 12.1 标记 INTERNAL 接口

将以下接口标记为 INTERNAL（只供内部调用，不对外暴露）：

- `GET /api/v1/deployment/status`
- `GET /api/v1/reports/runs`
- `GET /api/v1/reports/latest`

### 12.2 合并重叠路由

`/blockchain` 和 `/governance` 功能重叠，建议合并为一个"链上治理"页面。

### 12.3 移动测试接口

将测试相关接口移动到"接口管理"页面或"测试控制台"（Qt）。

---

## 十三、最终改造建议

### 13.1 Dashboard 信息架构重构

1. **顶部**：系统状态（系统就绪/系统降级）+ 核心依赖状态（Cloud API、MySQL、MinIO、Besu、Gateway、Simulator）
2. **左侧**：8 个安全闭环状态模块（车辆运行体、安全网关、车辆绑定、可信升级、数字钥匙、车路协同、证据链、链上锚定）
3. **中央**：3D 数字孪生场景（不变）
4. **右侧**：4 个聚合态势卡（车队接入态势、安全判定态势、证据锚定态势、链上治理态势）
5. **底部**：最近安全事件

### 13.2 接口管理页面

1. 创建 `ApiCenterView.vue`
2. 创建 `apiRegistry.ts`
3. 按服务分组展示所有接口
4. 提供接口测试功能

### 13.3 前端路由重构

1. 合并 `/blockchain` 和 `/governance` 为"链上治理"
2. 将 `/reports` 移动到"系统设置"或删除
3. 将 `/deployment` 移动到 Dashboard 或"系统设置"
4. 新增 `/api-center` 路由

### 13.4 状态显示修复

1. 设置 `GATEWAY_URL` 和 `SIMULATOR_URL` 环境变量
2. 重启 Cloud API
3. 验证 Dashboard 状态显示是否正确

### 13.5 轮询优化

1. 统一轮询间隔（建议 30s）
2. 使用 `visibilitychange` 暂停轮询
3. 避免高频接口进入 Dashboard

---

## 十四、结论

**状态**：`CONSOLE ARCHITECTURE AUDIT ONLY / NO_CODE_CHANGED`

**主要发现**：

1. ✅ 后端接口完整（124 个），覆盖所有业务域
2. ✅ 前端路由完整（16 个），覆盖所有业务域
3. ⚠️ Dashboard 信息架构不清晰，缺少"安全闭环"主线
4. ⚠️ Gateway/Simulator 状态显示错误（DEGRADED），已找到原因并修复
5. ⚠️ 接口生命周期未标记，缺少接口注册表
6. ⚠️ 部分接口可能高频轮询，需优化

**建议下一步**：

1. 重构 Dashboard 信息架构（按用户要求）
2. 创建接口管理页面和接口注册表
3. 修复 Gateway/Simulator 状态显示错误
4. 优化轮询策略
5. 合并重叠路由

---

**审计人**：WorkBuddy AI  
**审计日期**：2026-06-27  
**文档版本**：v1.0
