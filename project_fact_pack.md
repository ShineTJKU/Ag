# AegisDrive 工程事实包

生成时间：2026-07-04  
扫描范围：`apps/`, `contracts/`, `infra/`, `configs/`, `scripts/`, `docs/`, `tests/`, `runtime/`。  
用途：供后续人工重写作品赛报告。本文只记录当前仓库能证明的工程事实；未找到证据的内容均标为“未找到证据”或“待补验证”。

## 1. 项目一句话定位

AegisDrive 是一个竞赛级原型与工程验证平台，真实定位是“车端可信网关 + 云端治理编排 + 链上可信注册 + 车辆数字孪生/仿真验证”的闭环系统；它不是量产级车规系统，不能写成生产级 CAN/SOME-IP/KUKSA/QNX、生产 PKI/mTLS 或生产级 QBFT 已完成。

## 2. 全局扫描摘要

| 扫描主题 | 关键结果 | 主要证据 |
|---|---|---|
| OTA / manifest / chunk / AES-GCM / slot | 命中 6918 处 / 453 文件；存在固件上传、release、manifest、chunk、key-grant、AES-GCM、Gateway 解密、A/B slot、evidence 相关源码和脚本。 | `apps/cloud-api-go/internal/http/handlers/ota.go`; `apps/cloud-api-go/internal/application/otasvc/service.go`; `apps/cloud-api-go/internal/application/keygrantsvc/service.go`; `apps/gateway-cpp/src/gateway_ota_runtime.cpp`; `apps/gateway-cpp/src/ota_decryptor.cpp`; `scripts/ota_gateway_ab_verify.py` |
| Vehicle Ingress / HMAC / nonce / seq / stream | 命中 3266 处 / 372 文件；存在 envelope、payload_hash、HMAC、timestamp、nonce、seq、binding、scope、rate limit、Redis Streams 分流和 rejected stream。 | `apps/vehicle-ingress-go/internal/ingress/server.go`; `apps/vehicle-ingress-go/internal/protocol/protocol.go` |
| Digital Key | 命中 6098 处 / 512 文件；Gateway 使用 Cloud profile snapshot 作为可信授权源，并拒绝客户端自报授权状态。 | `apps/gateway-cpp/src/gateway_api_routes.cpp`; `apps/gateway-cpp/src/digital_key_policy.cpp`; `apps/cloud-api-go/internal/http/handlers/digital_key_authorizations.go`; `apps/cloud-workers-go/internal/digitalkey/worker.go` |
| V2X | 命中 2900 处 / 349 文件；存在 C++ Gateway 本地策略和 Go v2x-worker 候选池、声誉、阈值机制；真实多实例并发验证未找到本次日志。 | `apps/gateway-cpp/src/v2x_policy.cpp`; `apps/cloud-workers-go/internal/v2x/policy.go`; `docs/architecture/aegisdrive_v2x_trust_runtime_boundary.md` |
| Evidence / Anchor | 命中 6217 处 / 474 文件；存在 evidence event、batch、legacy `batch_root`、新 `merkle_root/proof` 代码、receipt 约束的 anchor 状态机。 | `apps/cloud-workers-go/internal/evidence/worker.go`; `apps/cloud-workers-go/internal/protocol/merkle.go`; `apps/cloud-workers-go/internal/anchor/worker.go`; `apps/cloud-api-go/internal/http/handlers/evidence_merkle.go` |
| Besu / QBFT / Clique | 命中 1606 处 / 241 文件；默认本地链证据指向 Besu/Clique/dev 链，QBFT 配置存在但不能写生产级 QBFT 已完成。 | `infra/besu/genesis.json`; `infra/docker/docker-compose.yml`; `infra/besu/qbft/*`; `docs/security/cloud_api_chain_write_boundary.md` |
| Docker / K8s / Deploy | 命中 2136 处 / 286 文件；Docker Compose、Dockerfile、K8s 清单、部署脚本存在，未找到本次生产部署验收日志。 | `infra/docker/docker-compose.yml`; `infra/k8s/*`; `apps/*/Dockerfile`; `docs/deployment/*` |
| Tests / PASS / PARTIAL | 命中 2384 处 / 244 文件；已有 Go/pytest/frontend build 日志通过；contracts npm test 因依赖缺失跳过；Gateway ctest 日志显示未发现测试。 | `reports/reconstruct_scan/test_*.txt`; `tests/*.py`; `apps/*/*_test.go`; `contracts/test/*` |

## 3. 已实现能力总览

| 能力域 | 是否有源码 | 是否有测试 | 是否有运行日志 | 当前状态 | 允许写入报告的表述 | 禁止表述 |
|---|---|---|---|---|---|---|
| Cloud API | 是 | 是 | `reports/reconstruct_scan/test_cloud_api_go.txt` | 已验证 | 云端治理编排、OTA、Evidence、Gateway profile、Besu 状态和链写代理接口。 | Cloud API 替代车辆侧 Gateway 做最终动作裁决。 |
| C++ Gateway | 是 | 有测试源码 | `test_gateway_cpp_ctest.txt` 显示未发现 CTest | 代码级存在 | 车辆侧 OTA、数字钥匙、V2X、信号和 evidence 相关判定/执行代码存在。 | C++ Gateway 全量 ctest 已通过或生产级网关完成。 |
| Vehicle Ingress | 是 | 是 | `test_vehicle_ingress_go.txt` | 已验证 | 车辆侧可信接入、反重放、限流、分流层。 | Ingress 通过等于业务允许。 |
| Go Workers | 是 | 是 | `test_cloud_workers_go.txt` | 已验证/部分完成 | OTA、Evidence、Anchor、V2X、Digital Key、Telemetry 等异步 worker 存在；Command dispatcher 有计划边界。 | 所有 worker 生产级多实例压测完成。 |
| OTA | 是 | 部分 | Go 日志和脚本存在 | 部分完成 | 上传、manifest/chunk、key-grant、AES-GCM、Gateway 校验、A/B slot、evidence 和 anchor 代码级闭环。 | Uptane 完整实现、硬件在环 OTA 已完成。 |
| Digital Key | 是 | 是 | Go 日志；C++ 测试源码 | 部分完成 | Cloud profile snapshot 是可信授权源，Gateway 拒绝客户端自报授权状态并执行多字段校验。 | 达到 CCC Digital Key 生产规范。 |
| V2X | 是 | 是 | Go worker 日志；C++ 测试源码 | 部分完成 | Gateway 和 Go worker 有候选池、声誉、阈值、TTL、防重放代码。 | 生产级多实例 V2X trust management 已完成。 |
| Evidence / Anchor | 是 | 是 | Go worker 日志 | 已验证/部分完成 | evidence 入库、批处理、`batch_root` legacy、`merkle_root/proof` 代码、receipt 后 ANCHORED。 | 无 receipt/block_number 也可标 ANCHORED；所有原始数据上链。 |
| Besu / Contracts | 是 | 合约测试源码存在 | `test_contracts_npm.txt` 显示 SKIP | 代码级存在 | Besu、合约、部署脚本存在；默认本地链是开发/Clique 风格，QBFT 配置需另验。 | 生产级 QBFT 联盟链已完成。 |
| Console Web | 是 | typecheck/build | `test_console_typecheck.txt`; `test_console_build.txt` | 已验证 | 控制台提供 API 驱动展示和管理，不参与车辆侧安全执行。 | 前端直接写链或完成安全判定。 |
| Vehicle Twin / Simulator | 是 | pytest/脚本 | `test_root_pytest.txt` | 仿真验证 | 演示、测试和场景驱动入口。 | 仿真器是生产安全服务。 |
| Docker / Deploy | 是 | 部分 | 未找到完整部署通过日志 | 代码级存在 | 有 Compose、Dockerfile、部署文档和健康检查配置。 | 已完成生产部署验收。 |
| K8s | 是 | 未找到完整运行日志 | 未找到证据 | 代码级存在 | 可写为 K8s 部署清单/方案存在。 | K8s 生产集群已验收。 |
| High Concurrency Test | 是 | 脚本/设计文档 | 未找到 100/500/1000 本次通过日志 | 计划中/部分完成 | 有 Ingress loadtest 和高并发设计，容量实测待补。 | 100/500/1000 网关压测已通过。 |
| 真实 CAN/SOME-IP/KUKSA/QNX | 未找到完整证据 | 未找到 | 未找到 | 计划中 | 后续工作。 | 真实车规总线/QNX 已接入。 |
| 生产 PKI/mTLS | 未找到生产闭环 | 未找到 | 未找到 | 计划中 | 当前为 HMAC/signature/key wrapping 等原型级安全基础。 | 生产级 PKI/mTLS 已完成。 |
| 完整 Merkle tree | 有代码级实现 | 是 | Go worker 日志 | 代码级存在/部分完成 | 新批次 `merkle_root/proof` 与 legacy `batch_root` 兼容；生产级证明闭环需 live 证据。 | 把 legacy batch digest 写成完整生产级 Merkle 证明系统。 |
| 生产级 QBFT | 配置存在 | 未找到生产验证 | 未找到 | 计划中/代码级存在 | QBFT 配置基础存在，默认演示链不是生产 QBFT。 | 生产级 QBFT 已完成。 |

## 4. 系统总体架构事实

| 组件 | 作用 | 输入 | 输出 | 是否做安全判定 | 是否写链 | 是否只是展示 | 对应源码路径 | 测试证据 |
|---|---|---|---|---|---|---|---|---|
| Console Web | 管理与可视化 | Cloud API 数据、用户操作 | 页面状态、管理请求 | 否 | 否 | 是，兼管理入口 | `apps/console-web/src/router/index.ts`; `apps/console-web/src/views/*` | `test_console_typecheck.txt`; `test_console_build.txt` |
| Cloud API | 治理编排、profile、对象/DB/链代理 | Console/Gateway 请求 | REST 响应、DB 更新、链写请求 | 云侧校验，不替代 Gateway | 是，代理链写 | 否 | `apps/cloud-api-go/internal/http/router.go`; `handlers/*` | `test_cloud_api_go.txt` |
| MySQL | 业务状态与证据存储 | API/Worker 写入 | 查询结果 | 否 | 否 | 否 | `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` | Go 测试日志 |
| MinIO | 固件对象存储 | OTA upload/chunk | 固件对象 | 否 | 否 | 否 | `apps/cloud-api-go/internal/infrastructure/minio/*`; `infra/docker/docker-compose.yml` | 未找到专项日志 |
| Besu | 低频可信注册与证据摘要锚定 | Cloud API/Anchor worker 交易 | receipt、block | 否 | 是 | 否 | `infra/besu/*`; `contracts/contracts/*` | 合约测试本次 skipped |
| Vehicle Ingress | 可信入口、反重放、限流、分流 | Gateway/vehicle envelope | Redis streams / rejected stream | 入口认证，不做业务最终判定 | 否 | 否 | `apps/vehicle-ingress-go/internal/ingress/server.go`; `protocol.go` | `test_vehicle_ingress_go.txt` |
| Redis Streams | 异步消息通道 | Ingress 发布 | Worker 消费 | 否 | 否 | 否 | `apps/vehicle-ingress-go/internal/bus/*`; `apps/cloud-workers-go/internal/bus/*` | Go 测试日志 |
| Go Workers | 异步持久化、证据批处理、上链、云侧 V2X/DigitalKey/Telemetry 处理 | Redis Streams、DB、Besu | DB 状态、evidence、链锚定 | 云侧异步校验 | Anchor worker 写链 | 否 | `apps/cloud-workers-go/internal/*` | `test_cloud_workers_go.txt` |
| C++ Gateway | 车辆侧 OTA/钥匙/V2X/信号判定与执行代理 | profile、车辆/仿真输入、V2X/钥匙请求 | ALLOW/DENY、安装结果、evidence | 是 | 否 | 否 | `apps/gateway-cpp/src/gateway_api_routes.cpp`; `src/*policy.cpp`; `gateway_ota_runtime.cpp` | C++ 测试源码存在；ctest 未注册 |
| Simulator / Qt HMI | 场景驱动、虚拟车辆状态、人机界面 | 控制台/脚本/Gateway | 仿真状态、安装状态、事件 | 否 | 否 | 仿真/展示 | `apps/vehicle-simulator/src/main.py`; `apps/qt-cockpit/*` | `test_root_pytest.txt`; 脚本存在 |
| Vehicle Twin | 数字孪生展示 | API/scene 状态 | 3D/状态可视化 | 否 | 否 | 是 | `apps/console-web/src/views/dashboard/ThreeScene.vue`; `src/composables/useDigitalTwin*` | 前端 build/typecheck |

## 5. 信任边界事实

| 问题 | 回答 | 证据路径 |
|---|---|---|
| 谁是车辆侧最终安全判定点？ | C++ Gateway 是 OTA、Digital Key、V2X 等车辆侧动作的核心判定/执行点；Go Workers 承担云侧异步处理和部分权威运行时。 | `apps/gateway-cpp/src/gateway_api_routes.cpp`; `digital_key_policy.cpp`; `v2x_policy.cpp`; `gateway_ota_runtime.cpp` |
| Cloud API 是否能替代 Gateway 判定？ | 不能。Cloud API 负责治理编排、授权发布、profile、对象存储和链写代理；Gateway 仍在车辆侧执行绑定、授权、上下文和安装校验。 | `apps/cloud-api-go/internal/http/router.go`; `docs/security/cloud_api_chain_write_boundary.md`; `gateway_api_routes.cpp` |
| Console Web 是否能直接写链？ | 未找到前端直接调用 Besu JSON-RPC 的证据；文档明确 Cloud API 是链写代理边界。 | `docs/security/cloud_api_chain_write_boundary.md`; `apps/console-web/src/api/*` |
| Besu 是否参与实时控制？ | 不参与。Besu 用于低频可信对象、合约状态和 evidence 摘要锚定，不作为实时控制数据库。 | `docs/security/cloud_api_chain_write_boundary.md`; `apps/cloud-workers-go/internal/anchor/worker.go` |
| Vehicle Ingress 通过是否等于业务允许？ | 不等于。Ingress 通过只表示 envelope 认证、反重放、绑定、scope、限流和分流通过。 | `apps/vehicle-ingress-go/internal/ingress/server.go`; `protocol.go` |
| Python 仿真器是否是生产安全服务？ | 不是。Simulator/Vehicle Twin 是演示、场景驱动和测试入口。 | `apps/vehicle-simulator/src/main.py`; `docs/architecture/aegisdrive_ota_e2e_interaction_protocol_contract.md` |

## 6. OTA 真实实现

| 项目 | 证据文件 | 测试脚本/日志 | 当前状态 | 允许报告表述 | 禁止报告表述 |
|---|---|---|---|---|---|
| firmware upload | `apps/cloud-api-go/internal/http/handlers/ota.go`; `internal/application/otasvc/service.go` | `test_cloud_api_go.txt` | 代码级存在 | 云侧支持固件上传和 release 生成。 | 车规 OTA 供应链已完成。 |
| manifest | `handlers/ota.go`; `gateway_ota_runtime.cpp` | `scripts/ota_gateway_ab_verify.py` | 代码级存在 | Gateway 可拉取 manifest。 | Uptane metadata 全角色已完成。 |
| chunk | `handlers/ota.go`; `gateway_ota_runtime.cpp` | `scripts/ota_gateway_ab_verify.py` | 代码级存在 | 支持 chunk 下载和 hash 校验。 | 大规模弱网分发已验收。 |
| AES-GCM | `apps/cloud-api-go/internal/infrastructure/crypto/aes_gcm.go`; `apps/gateway-cpp/src/ota_decryptor.cpp`; `apps/gateway-cpp/src/linux_crypto.cpp` | `scripts/test_aes_gcm.py`; Go 日志 | 代码级存在 | 源码包含 AES-256-GCM 加解密/校验路径。 | 等同 Uptane 完整实现。 |
| key grant | `handlers/ota.go`; `keygrantsvc/service.go`; `gateway_ota_runtime.cpp` | `keygrantsvc/*_test.go` | 已验证/代码级存在 | key-grant 与网关 key wrapping 代码存在。 | 明文 CEK 可直接返回给前端或 Gateway。 |
| Gateway 解密 | `gateway_ota_runtime.cpp`; `ota_decryptor.cpp` | C++ 测试需补本次日志 | 代码级存在 | Gateway 本地解包/解密路径存在。 | 生产 HSM/PKI 已完成。 |
| chunk hash verify | `gateway_ota_runtime.cpp`; `scripts/ota_gateway_ab_verify.py` | 脚本存在 | 代码级存在 | 下载分片后进行 hash 对比。 | 所有异常场景均 live 验证。 |
| plaintext hash verify | `gateway_ota_runtime.cpp`; OTA 架构文档 | 脚本存在 | 代码级存在 | 重组/明文 hash 校验存在。 | 已完成真实 ECU 可靠性验证。 |
| A/B slot | `gateway_ota_runtime.cpp`; `scripts/ota_gateway_ab_verify.py`; simulator | 脚本存在 | 代码级存在/仿真验证 | 写入 inactive slot 并记录 slot 状态。 | 真实 ECU A/B 分区已接入。 |
| rollback | `gateway_ota_runtime.cpp` 中存在 `rollback_available` 字段 | 未找到完整回滚 live 日志 | 部分完成 | 保留回滚状态/能力字段，完整回滚验证待补。 | 回滚闭环已生产验证。 |
| 安装前置条件 | `gateway_api_routes.cpp`; `gateway_ota_runtime.cpp`; `ota_policy.cpp` | `tests/test_p0_runtime_closed.py` | 部分验证 | Gateway 在安装前检查 profile、binding、target 等条件。 | 云端单独决定车辆安装。 |
| evidence | `gateway_ota_runtime.cpp`; `apps/cloud-workers-go/internal/ota/worker.go`; `evidence/worker.go` | workers Go 日志 | 已验证/代码级存在 | 安装结果可形成 evidence 并进入异步处理。 | 单次 evidence 即证明链上已锚定。 |
| anchor | `apps/cloud-workers-go/internal/anchor/worker.go`; `contracts/contracts/GatewayEvidenceAnchorRegistry.sol` | anchor worker 测试日志 | 代码级存在/部分完成 | receipt 成功且 block_number 可解析后标 ANCHORED。 | 无 receipt/block_number 也可标 ANCHORED。 |

## 7. Vehicle Ingress 真实实现

已验证机制：HMAC、payload_hash、timestamp、nonce、seq、seq rollback、rate limit、gateway binding、scope、rejected stream、Redis Streams 分流。证据为 `apps/vehicle-ingress-go/internal/ingress/server.go` 与 `apps/vehicle-ingress-go/internal/protocol/protocol.go`，测试日志为 `reports/reconstruct_scan/test_vehicle_ingress_go.txt`。

实际存在错误码包括：`OK`, `SCHEMA_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`, `REVOKED`, `REPLAY_DETECTED`, `SEQ_ROLLBACK`, `INVALID_PAYLOAD_HASH`, `INVALID_SIGNATURE`, `DUPLICATE`, `RATE_LIMITED`, `SCOPE_MISMATCH`, `INTERNAL_ERROR`, `IDENTITY_MISMATCH`, `VEHICLE_ID_MISMATCH`, `GATEWAY_ID_MISMATCH`。

Redis Streams 分流：`vehicle.telemetry.raw`, `vehicle.ota.result`, `vehicle.v2x.decision`, `vehicle.digital_key.audit`, `vehicle.evidence.raw`, `vehicle.command.ack`, `vehicle.ingress.rejected`, `vehicle.dead_letter`。

## 8. Digital Key 真实实现

| 问题 | 回答 | 证据路径 |
|---|---|---|
| 授权来源是什么？ | Gateway 使用 Cloud API 下发的 gateway profile snapshot 中的授权记录。 | `apps/gateway-cpp/src/gateway_api_routes.cpp`; `apps/cloud-api-go/internal/http/handlers/vehicle.go`; `gateway_profile_digital_key_test.go` |
| 是否拒绝客户端自报 authorization.status？ | 是。请求体中出现 `authorization.status/scopes/valid_until/valid_from/revoked` 会被拒绝。 | `gateway_api_routes.cpp` |
| 是否检查 subject_id / vehicle_id / gateway_id / scope / valid_until / revoked？ | 均有策略检查。 | `apps/gateway-cpp/src/digital_key_policy.cpp` |
| 是否生成 evidence？ | DigitalKey worker 和 Gateway audit/evidence 路径存在。 | `apps/cloud-workers-go/internal/digitalkey/worker.go`; `gateway_api_routes.cpp` |
| 是否达到 CCC Digital Key 生产规范？ | 未找到规范符合性、证书体系、真实移动端/车端互操作测试证据。 | 未找到证据；只能写原型验证。 |

## 9. V2X 真实实现

Go v2x-worker 存在，证据为 `apps/cloud-workers-go/internal/v2x/worker.go`、`policy.go` 和相关测试。C++ Gateway V2X 策略存在，证据为 `apps/gateway-cpp/src/v2x_policy.cpp` 与 `apps/gateway-cpp/tests/test_v2x_policy.cpp`。文档 `docs/architecture/aegisdrive_v2x_trust_runtime_boundary.md` 说明 Python V2X 包是参考/黄金测试路径，不是 Go worker 生产依赖。

已找到代码级机制：candidate pool、reputation、threshold、support_count、weight、TTL、sender revoked、sender untrusted、nonce replay。未找到本次真实多实例数据库并发测试日志，不能写生产级 V2X trust management。

## 10. Evidence / Anchor 真实实现

事件字段来自 `migrations.go`、`evidence/raw.go` 和 Gateway evidence 代码，包含 evidence_id/event_id、module、event_type、risk_level、vehicle_id、gateway_id、event_hash、prev_event_hash、seq、payload、timestamp、anchor_status 等。

`apps/cloud-workers-go/internal/evidence/worker.go` 显示当前兼容两类摘要：`batch_root` 是 legacy 线性 concat-hash；新批次 `merkle_root` 由 `apps/cloud-workers-go/internal/protocol/merkle.go` 中 `BuildMerkleTree` 计算，并有 `leaf_hash`、`merkle_index`、`merkle_proof`。因此报告可写“代码级 Merkle root/proof 实现与 legacy batch_root 兼容”，但在缺少本次 live proof + anchor 全链路日志时，不应写成生产级完整 Merkle 证明系统。

`apps/cloud-workers-go/internal/anchor/worker.go` 显示 ANCHORED 必须满足 receipt status 成功且 block_number 可解析。无 receipt、无 block_number、receipt 失败或链不可达时进入 PENDING_RECEIPT、RETRYABLE_FAILED 或 FAILED。测试 `anchor/worker_p1_5_test.go` 和 `anchor/worker_integration_test.go` 覆盖了不伪造 ANCHORED 的约束。

## 11. Besu / Blockchain 真实实现

当前仓库同时存在 Hardhat 合约开发/测试配置和 Besu 运行配置：`contracts/hardhat.config.js`、`contracts/contracts/*.sol`、`contracts/scripts/deploy_hardhat.js`、`infra/besu/genesis.json`、`infra/docker/docker-compose.yml`。默认 Docker 链使用 Besu 与 Clique/dev 风格配置，`infra/besu/qbft/*` 存在 QBFT 配置基础，但未找到本次生产级 QBFT 验收日志。

合约包括 `FirmwareReleaseRegistry.sol`, `OtaAccessGrantRegistry.sol`, `GatewayEvidenceAnchorRegistry.sol`, `EntityIdentityRegistry.sol`, `AuthorizationAuditRegistry.sol`, `V2XTrustRegistry.sol`, `V2XEventEvidenceRegistry.sol`, `DigitalKeyRegistry.sol`, `DigitalKeyAccessEvidenceRegistry.sol`, `EventAuditLog.sol` 等。

`docs/security/cloud_api_chain_write_boundary.md` 明确 Cloud API 是白名单链写代理；未找到 Console Web 直接调用 Besu JSON-RPC 写链的证据。`infra/besu/genesis.json` 与 Docker compose 中存在 `zeroBaseFee`, `min-gas-price`, `CLIQUE`, gas 配置等证据。

## 12. Console Web 真实实现

| 页面 | 路由/源码 | API 驱动还是静态展示 | 是否空页面 | 是否有截图证据 | 是否参与安全判定 |
|---|---|---|---|---|---|
| Dashboard | `/dashboard`, `DashboardView.vue`, `dashboard.store.ts` | API + store + 3D 展示 | 否 | 本次未截图 | 否 |
| OTA | `/ota/releases`, `/ota/:campaignId` | API 驱动 | 否 | 本次未截图 | 否 |
| V2X | `/v2x`, `V2xView.vue` | API 驱动；候选池为空时页面明确不能显示 PASS | 否 | 本次未截图 | 否 |
| Digital Key | `/digital-key`, `DigitalKeyView.vue` | API 驱动 | 否 | 本次未截图 | 否 |
| Evidence / Audit | `/evidence`, `/logs` | API 驱动 | 否 | 本次未截图 | 否 |
| Blockchain / Besu | `/blockchain`, `/besu` | API 驱动 | 否 | 本次未截图 | 否 |
| Deployment / K8s | `/deployment`, `/dev/diagnostics` | API 驱动 | 页面存在 | 本次未截图 | 否 |
| Reports / TestBench | `/reports`, `/dev/reports` | API/报告文件读取 | 页面存在 | 本次未截图 | 否 |
| 3D / Digital Twin | `ThreeScene.vue`, `useDigitalTwin` | 前端可视化/仿真 | 否 | 本次未截图 | 否 |

## 13. 测试事实

| 测试脚本/日志 | 测试对象 | 命令 | 结果 | 日志路径 | 证明了什么 | 不能证明什么 |
|---|---|---|---|---|---|---|
| Vehicle Ingress Go tests | Ingress/protocol/bus/loadtest | `go test ./...` | PASS | `reports/reconstruct_scan/test_vehicle_ingress_go.txt` | Ingress 单元测试通过。 | 生产容量和真实车辆接入。 |
| Cloud Workers Go tests | workers | `go test ./...` | PASS | `reports/reconstruct_scan/test_cloud_workers_go.txt` | 多个 worker 单测通过。 | 所有 worker 多实例生产压测。 |
| Cloud API Go tests | API/handlers/crypto/outbox/protocol | `go test ./...` | PASS | `reports/reconstruct_scan/test_cloud_api_go.txt` | API 层和若干服务测试通过。 | 全链路生产部署。 |
| Root pytest | P0 runtime guard | `python -m pytest tests -q` | PASS, 18 passed | `reports/reconstruct_scan/test_root_pytest.txt` | P0 guard 测试通过。 | 所有业务 e2e。 |
| Console typecheck | Vue/TS | `npm run typecheck` | PASS | `reports/reconstruct_scan/test_console_typecheck.txt` | TS 类型检查通过。 | 页面业务数据真实。 |
| Console build | Vue/Vite | `npm run build` | PASS with chunk warning | `reports/reconstruct_scan/test_console_build.txt` | 前端可构建。 | 所有页面在线可用。 |
| Contracts npm | Hardhat contracts | `npm test` | SKIP, node_modules not found | `reports/reconstruct_scan/test_contracts_npm.txt` | 合约测试未执行。 | 合约测试已通过。 |
| Gateway ctest | C++ Gateway | `ctest` | No tests were found | `reports/reconstruct_scan/test_gateway_cpp_ctest.txt` | 本次 ctest 不可作为 PASS 证据。 | C++ 全量测试通过。 |
| high_concurrency_ingress | 高并发 Ingress | `scripts/test_high_concurrency_ingress.ps1` | 未找到本次运行日志 | 未找到 | 脚本存在。 | 100/500/1000 网关压测完成。 |
| OTA e2e | OTA AB/安装 | `scripts/ota_gateway_ab_verify.py`, `scripts/test_ota_*` | 脚本存在，未找到本次完整 live 日志 | 未找到 | OTA 验证工具存在。 | 硬件在环 OTA 已通过。 |
| Digital Key test | 数字钥匙 | `scripts/test_digital_key_flow.ps1`; Go/C++ tests | 部分覆盖 | 部分 | 授权/worker/API 测试存在。 | CCC 合规。 |
| V2X test | V2X | Go tests; C++ test 源码; `scripts/test_v2x_simulator_flow.ps1` | Go worker PASS；C++ ctest 未跑通 | 部分 | 候选池/声誉逻辑有测试。 | 生产多实例 V2X 已验证。 |
| Evidence recovery/anchor | Evidence/Anchor | Go tests | PASS | `reports/reconstruct_scan/test_cloud_workers_go.txt` | receipt guard、状态机、批处理有测试。 | 当前 Besu live 链全部已锚定。 |

## 14. 已知局限

| 局限项 | 当前证据状态 | 可写法 |
|---|---|---|
| 真实 CAN/SOME-IP/KUKSA/QNX | 未找到完整接入证据 | 后续工作：接入真实车载总线和车规 OS。 |
| 生产 PKI/mTLS | 未找到生产闭环证据 | 后续工作：生产级 PKI/mTLS 与硬件密钥。 |
| 完整 Merkle tree | 代码级实现存在，live 证明闭环需补证 | 代码级 Merkle root/proof 与 legacy batch_root 兼容。 |
| 生产级 QBFT | QBFT 配置存在，默认链为开发/Clique | 具备 QBFT 配置基础，生产部署待验证。 |
| 100/500/1000 网关容量测试 | 脚本/设计存在，未找到本次通过日志 | 待进行容量测试。 |
| 多实例 worker 并发测试 | 部分源码守护测试，未找到真实多实例 DB 压测 | 部分完成。 |
| 硬件在环 OTA | 未找到证据 | 仿真/原型验证。 |
| CCC Digital Key 生产规范 | 未找到符合性证据 | 参考数字钥匙授权模型，不声称 CCC 合规。 |
| Uptane 完整实现 | 未找到完整 Uptane 角色/元数据闭环证据 | 借鉴安全 OTA 思路，不声称 Uptane 完整实现。 |
