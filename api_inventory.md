# API Inventory

证据来源：`apps/cloud-api-go/internal/http/router.go`、`apps/gateway-cpp/src/gateway_api_routes.cpp`、`apps/vehicle-ingress-go/internal/ingress/server.go`。只列源码中真实出现的接口；字段为从 handler/路由语义归纳，非接口规范全文。

| 服务 | 方法 | 路径 | 作用 | 输入字段 | 输出字段 | 鉴权方式 | 是否真实实现 | 源码路径 | 测试证据 |
|---|---|---|---|---|---|---|---|---|---|
| Cloud API | GET | `/health` | 服务健康 | 无 | health | 无 | 是 | `apps/cloud-api-go/internal/http/router.go` | `reports/reconstruct_scan/test_cloud_api_go.txt` |
| Cloud API | GET | `/health/governance` | 治理/链写健康 | 无 | health | 无 | 是 | `router.go` | `test_cloud_api_go.txt` |
| Cloud API | GET | `/api/v1/system/health` | 系统健康 | 无 | status | 无 | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/database/status` | DB 状态 | 无 | status | 无 | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/storage/status` | MinIO 状态 | 无 | status | 无 | 是 | `router.go` | 未找到专项日志 |
| Cloud API | GET | `/api/v1/chain/status` | 链状态 | 无 | chain status | 无 | 是 | `router.go`; `handlers/chain.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/chain/contracts` | 合约地址 | 无 | contract addresses | 无 | 是 | `router.go`; `handlers/chain.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/chain/block/latest` | 最新区块 | 无 | block | 无 | 是 | `router.go`; `handlers/chain.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/chain/tx/{txHash}` | 交易查询 | txHash | tx/receipt | 无 | 是 | `router.go`; `handlers/chain.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/chain/peers` | 链 peer | 无 | peers | 无 | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/chain/metrics/summary` | 链指标摘要 | 无 | metrics | 无 | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/system/topology` | 系统拓扑 | 无 | topology | 无 | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/besu/client-version` | Besu 版本 | 无 | version | 无 | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/besu/network` | Besu 网络 | 无 | network | 无 | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/besu/block/latest` | Besu 最新区块 | 无 | block | 无 | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/besu/peers` | Besu peers | 无 | peers | 无 | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/besu/validators` | validator 列表 | 无 | validators | 无 | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/besu/pending-votes` | QBFT/permissioning 投票展示 | 无 | pending votes | 无 | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/besu/permissioning/nodes` | permissioning nodes | 无 | nodes | 无 | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/besu/permissioning/nodes/propose-add` | 节点准入提案 | node fields | result | 路由未包 JWT | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/besu/permissioning/nodes/propose-remove` | 节点移除提案 | node fields | result | 路由未包 JWT | 是 | `handlers/besu.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/gateways/enroll` | Gateway 注册 | gateway identity | enrollment result | 无 | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/gateways/{gateway_id}/profile` | Gateway profile | gateway_id | profile snapshot | 无 | 是 | `router.go`; `handlers/vehicle.go` | `gateway_profile_digital_key_test.go` |
| Cloud API | GET | `/api/v1/ota/releases/{release_id}/manifest` | OTA manifest | release_id | manifest | 无 | 是 | `handlers/ota.go` | OTA 脚本存在 |
| Cloud API | POST | `/api/v1/gateways/heartbeat` | Gateway 心跳 | signed body | ack | Gateway signature | 是 | `middleware/gateway_signature.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/evidence/events` | Gateway evidence 上传 | signed evidence | evidence result | Gateway signature | 是 | `handlers/evidence.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/releases/{release_id}/key-grant` | OTA key grant | release_id, gateway headers/body | wrapped grant | Gateway signature | 是 | `handlers/ota.go`; `keygrantsvc` | keygrantsvc tests |
| Cloud API | GET | `/api/v1/ota/releases/{release_id}/chunks/{index}` | OTA chunk 下载 | release_id,index | bytes/chunk | Gateway signature | 是 | `handlers/ota.go` | OTA 脚本存在 |
| Cloud API | POST | `/api/v1/auth/login` | 登录 | username/password | JWT/user | 无 | 是 | `handlers/auth.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/auth/logout` | 登出 | token | result | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/auth/me` | 当前用户 | token | user | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/auth/roles` | 角色列表 | token | roles | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET/POST/PATCH/DELETE | `/api/v1/auth/users*` | 用户管理 | user fields | users/result | JWT + permission | 是 | `handlers/auth.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/fleet/vehicles` | 车辆列表 | query | vehicles | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/fleet/gateways` | 网关列表 | query | gateways | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/fleet/topology` | 车队拓扑 | query | topology | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/fleet/live-status` | 实时状态 | query | status | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/fleet/gateway-bindings` | 绑定列表 | query | bindings | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/fleet/status` | 车队汇总 | query | summary | JWT | 是 | `handlers/fleet.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/fleet/ota-distribution` | OTA 分发状态 | query | distribution | JWT | 是 | `handlers/fleet.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/fleet/security-stream` | 安全事件流 | query | events | JWT | 是 | `handlers/fleet.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/gateways/{gateway_id}/runtime` | Gateway runtime | gateway_id | runtime | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/runtime/matrix` | 运行矩阵 | query | runtime matrix | JWT | 是 | `handlers/runtime.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/v2x/candidates` | V2X 候选池 | query | candidates | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/v2x/candidates/clear` | 清空候选池 | body | result | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/v2x/reputation` | V2X 声誉 | query | reputation rows | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/digital-key/status` | 数字钥匙状态 | query | status | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/digital-key/authorizations` | 创建数字钥匙授权 | subject/vehicle/gateway/scope/time | authorization | JWT | 是 | `handlers/digital_key_authorizations.go` | `digital_key_authorizations_test.go` |
| Cloud API | GET | `/api/v1/digital-key/authorizations` | 列授权 | query | authorizations | JWT | 是 | `handlers/digital_key_authorizations.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/digital-key/authorizations/{key_id}/revoke` | 吊销授权 | key_id | result | JWT | 是 | `handlers/digital_key_authorizations.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/deployment/status` | 部署状态 | query | deployment status | JWT | 是 | `router.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/releases/upload` | 上传固件 | file/form fields | release | JWT | 是 | `handlers/ota.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/ota/releases/` | release 列表 | query | releases | JWT | 是 | `handlers/ota.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/ota/releases/{release_id}` | release 详情 | release_id | release | JWT | 是 | `handlers/ota.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/ota/releases/{release_id}/chunks` | chunk 列表 | release_id | chunks | JWT | 是 | `handlers/ota_extra.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/releases/{release_id}/publish` | 发布 release | release_id | result | JWT + `ota:publish` | 是 | `handlers/ota.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/releases/{release_id}/revoke` | 吊销 release | release_id | result | JWT + `ota:revoke` | 是 | `handlers/ota.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/releases/{release_id}/anchor` | release 上链锚定 | release_id | tx/result | JWT + `ota:anchor` | 是 | `handlers/ota.go` | Go 测试日志 |
| Cloud API | DELETE | `/api/v1/ota/releases/{release_id}` | 删除 release | release_id | result | JWT | 是 | `handlers/ota.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/access-grants` | OTA 访问授权 | grant fields | grant | JWT | 是 | `handlers/ota_extra.go` | Go 测试日志 |
| Cloud API | GET/POST | `/api/v1/ota/campaigns` | OTA 活动列表/创建 | query/body | campaigns/campaign | JWT | 是 | `handlers/ota_extra.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/ota/campaigns/{campaignId}` | OTA 活动详情 | campaignId | campaign | JWT | 是 | `handlers/ota_extra.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/campaigns/{campaignId}/start` | 启动活动 | campaignId | result | JWT | 是 | `handlers/ota_extra.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/campaigns/{campaignId}/pause` | 暂停活动 | campaignId | result | JWT | 是 | `handlers/ota_extra.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/ota/campaigns/{campaignId}/revoke` | 吊销活动 | campaignId | result | JWT | 是 | `handlers/ota_extra.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/evidence/status` | Evidence 状态 | query | summary | JWT | 是 | `handlers/evidence_extra.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/evidence/events` | Evidence 事件列表 | query | events | JWT | 是 | `handlers/evidence.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/evidence/events/{evidence_id}` | Evidence 详情 | evidence_id | event | JWT | 是 | `handlers/evidence.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/evidence/batches` | Evidence batch 列表 | query | batches | JWT | 是 | `handlers/evidence_extra.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/evidence/pending` | pending evidence | query | events | JWT | 是 | `handlers/evidence_extra.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/evidence/verify-chain` | Hash chain 校验 | body | result | JWT | 是 | `handlers/evidence.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/evidence/anchor` | 单 evidence 锚定入口 | body | result | JWT | 是 | `handlers/evidence.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/evidence/batch-anchor` | 批量锚定 | body | result | JWT | 是 | `handlers/evidence_extra.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/evidence/recover-pending` | pending 恢复 | body | result | JWT | 是 | `handlers/evidence_extra.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/evidence/tamper-check` | 篡改检测 | body | result | JWT | 是 | `handlers/evidence_extra.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/evidence/batches/{batchId}/verify-integrity` | Merkle/batch 完整性 | batchId | verified | JWT | 是 | `handlers/evidence_merkle.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof` | 获取 proof | ids | proof | JWT | 是 | `handlers/evidence_merkle.go` | Go 测试日志 |
| Cloud API | POST | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof` | proof 验证 | ids/proof | verified | JWT | 是 | `handlers/evidence_merkle.go` | Go 测试日志 |
| Cloud API | GET/POST | `/api/v1/governance/*` | 身份、授权、审计、trust-view、publisher/vehicle authorize | query/body | entities/audit/result | JWT/部分权限 | 是 | `handlers/governance*.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/reports/runs` | 测试运行列表 | query | runs | JWT | 是 | `handlers/reports.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/reports/latest` | 最新报告 | query | report | JWT | 是 | `handlers/reports.go` | Go 测试日志 |
| Cloud API | GET | `/api/v1/reports/files/{filename}` | 报告文件 | filename | file | JWT | 是 | `handlers/reports.go` | Go 测试日志 |
| Gateway | GET | `/gateway/health` | Gateway 健康 | 无 | status | 本地接口 | 是 | `apps/gateway-cpp/src/gateway_api_routes.cpp` | C++ 测试源码；ctest 未注册 |
| Gateway | GET | `/gateway/profile` | 本地 profile | 无 | profile | 本地接口 | 是 | `gateway_api_routes.cpp` | 未找到运行日志 |
| Gateway | POST | `/gateway/digital-key/evaluate` | 数字钥匙策略评估 | request | decision | 本地接口 | 是 | `gateway_api_routes.cpp`; `digital_key_policy.cpp` | `tests/test_digital_key_policy.cpp` |
| Gateway | POST | `/api/v1/gateway/digital-key/request` | 数字钥匙请求 | subject/action/key fields | ALLOW/DENY/evidence | 本地接口 | 是 | `gateway_api_routes.cpp` | C++ test 源码 |
| Gateway | POST | `/gateway/ota/install` | OTA 安装 | release/campaign/profile fields | install result | 本地接口 | 是 | `gateway_api_routes.cpp`; `gateway_ota_runtime.cpp` | OTA 脚本/测试源码 |
| Gateway | GET | `/gateway/ota/progress` | OTA 进度 | 无 | progress | 本地接口 | 是 | `gateway_api_routes.cpp` | 未找到运行日志 |
| Gateway | GET | `/gateway/ota/status` | OTA 状态 | 无 | status | 本地接口 | 是 | `gateway_api_routes.cpp` | 未找到运行日志 |
| Gateway | POST | `/gateway/v2x/evaluate` | V2X 评估 | sender/message fields | decision | 本地接口 | 是 | `gateway_api_routes.cpp`; `v2x_policy.cpp` | `tests/test_v2x_policy.cpp` |
| Gateway | POST | `/api/v1/gateway/signals/evaluate` | 信号风险评估 | signal/context | decision | 本地接口 | 是 | `gateway_api_routes.cpp` | C++ test 源码 |
| Gateway | POST | `/api/v1/gateway/context/evaluate` | 上下文评估 | context | decision | 本地接口 | 是 | `gateway_api_routes.cpp` | C++ test 源码 |
| Gateway | POST | `/api/v1/gateway/evidence/events` | 本地证据入口 | evidence | result | 本地接口 | 是 | `gateway_api_routes.cpp` | 未找到运行日志 |
| Gateway | GET | `/api/v1/gateway/context/latest` | 最新上下文 | 无 | context | 本地接口 | 是 | `gateway_api_routes.cpp` | 未找到运行日志 |
| Gateway | GET | `/api/v1/gateway/risks` | 风险列表 | query | risks | 本地接口 | 是 | `gateway_api_routes.cpp` | 未找到运行日志 |
| Vehicle Ingress | GET | `/health` | 健康检查 | 无 | status | 无 | 是 | `apps/vehicle-ingress-go/internal/ingress/server.go` | `test_vehicle_ingress_go.txt` |
| Vehicle Ingress | POST | `/vehicle/session/hello` | 车辆会话 hello | session/envelope fields | session result | Ingress 校验 | 是 | `server.go` | Go 测试日志 |
| Vehicle Ingress | POST | `/vehicle/messages/batch` | 车辆消息批量接入 | Envelope[] | accepted/rejected | HMAC/payload_hash/nonce/seq/scope/binding/rate | 是 | `server.go`; `protocol.go` | Go 测试日志 |
| Vehicle Ingress | POST | `/vehicle/evidence/batch` | 车辆 evidence 批量接入 | Envelope[] | accepted/rejected | 同上 | 是 | `server.go` | Go 测试日志 |
| Vehicle Ingress | GET | `/vehicle/commands/poll` | 车辆命令轮询 | gateway/vehicle auth | empty commands + `PLANNED` | Ingress 校验 | Stub/计划中 | `server.go` | Go 测试日志 |
| Vehicle Ingress | POST | `/vehicle/commands/ack` | 命令 ACK | ack envelope | stream ack | Ingress 校验 | 是，但 producer 未完整 | `server.go`; `protocol.go` | Go 测试日志 |
