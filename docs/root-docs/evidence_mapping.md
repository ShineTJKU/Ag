# Evidence Mapping for Report Rewrite

| 报告章节 | 可写内容 | 源码证据 | 测试证据 | 截图证据 | 风险提示 |
|---|---|---|---|---|---|
| 摘要/作品定位 | AegisDrive 是竞赛级原型验证平台，采用车端可信网关、云端治理、链上可信注册、数字孪生仿真验证。 | `docs/architecture/*`; `apps/*`; `infra/*` | 多域测试日志 | 本次未截图 | 禁止写生产级车规系统。 |
| 绪论/背景 | 可围绕 OTA、V2X、Digital Key、Blockchain-IoT、证据审计的工程问题展开。 | `docs/architecture/*`; `docs/security/*` | 不适用 | 不适用 | 法规/文献需后续单独核验，不由源码证明。 |
| 需求与威胁模型 | 伪造消息、payload_hash 篡改、HMAC 错误、nonce 重放、seq 回退、scope 越权、伪造授权、自报链上锚定。 | `apps/vehicle-ingress-go/internal/ingress/server.go`; `protocol.go`; `gateway_api_routes.cpp`; `anchor/worker.go` | Ingress/worker Go tests | 无 | 不要把所有攻击面写成已系统性红队验证。 |
| 系统总体架构 | 管理平面：Console Web -> Cloud API -> MySQL/MinIO/Besu；运行平面：Simulator/Qt/Gateway -> Ingress -> Redis Streams -> Workers -> MySQL/Besu。 | `router.go`; `server.go`; `protocol.go`; `cloud-workers-go/internal/*`; `infra/docker/docker-compose.yml` | build/go tests | 本次未截图 | 图中不能画 Console 直接写链或 Besu 实时控制。 |
| 组件职责边界 | Console 展示/配置，Cloud API 治理编排/链写代理，Gateway 车辆侧最终判定，Ingress 入口认证和分流，Workers 异步持久化/锚定。 | `docs/security/cloud_api_chain_write_boundary.md`; `gateway_api_routes.cpp`; `server.go`; `anchor/worker.go` | Go tests | 无 | 不要把 Cloud API 写成车辆动作最终裁决者。 |
| Vehicle Ingress | schema/event_type/payload_hash/HMAC/timestamp/nonce/seq/binding/scope/rate limit/rejected stream。 | `apps/vehicle-ingress-go/internal/ingress/server.go`; `internal/protocol/protocol.go` | `reports/reconstruct_scan/test_vehicle_ingress_go.txt` | 无 | 通过 Ingress 不等于业务允许。 |
| OTA | 上传、release、manifest/chunks、AES-GCM、key grant、Gateway 解密校验、inactive slot、evidence、anchor。 | `handlers/ota.go`; `otasvc/service.go`; `keygrantsvc/service.go`; `gateway_ota_runtime.cpp`; `ota_decryptor.cpp` | Go tests; OTA scripts 存在 | 本次未截图 | Uptane 完整实现/硬件在环/生产 PKI 不能写。 |
| Digital Key | Gateway 使用 Cloud profile snapshot，拒绝客户端自报 authorization.status/scopes/valid_until/revoked；检查 subject/vehicle/gateway/scope/time/revoked/binding。 | `gateway_api_routes.cpp`; `digital_key_policy.cpp`; `digital_key_authorizations.go` | Go tests; C++ test 源码 | 本次未截图 | 不能写 CCC Digital Key 生产合规。 |
| V2X | Gateway 与 Go worker 均有 candidate pool、reputation、threshold、TTL、sender revoked、nonce replay；Python 为参考/黄金测试。 | `v2x_policy.cpp`; `cloud-workers-go/internal/v2x/policy.go`; `docs/architecture/aegisdrive_v2x_trust_runtime_boundary.md` | cloud-workers go tests | 本次未截图 | 多实例真实并发未找到日志。 |
| Evidence/Anchor | evidence event、prev_event_hash、seq、batch_root legacy、merkle_root/proof 代码级实现、receipt/block_number 后 ANCHORED。 | `evidence/worker.go`; `protocol/merkle.go`; `anchor/worker.go`; `evidence_merkle.go` | `reports/reconstruct_scan/test_cloud_workers_go.txt` | 本次未截图 | 不要把 legacy batch_root 说成 Merkle；不要无 live 证据写生产级证明系统。 |
| Besu/Contracts | Besu dev/Clique 默认链、QBFT 配置存在、合约源码/部署脚本存在、Cloud API 为链写代理。 | `infra/besu/genesis.json`; `infra/docker/docker-compose.yml`; `infra/besu/qbft/*`; `contracts/contracts/*.sol`; `docs/security/cloud_api_chain_write_boundary.md` | contracts npm skipped | 本次未截图 | 不写生产级 QBFT 已完成。 |
| Console Web | Dashboard/OTA/V2X/DigitalKey/Evidence/Besu/Deployment/Reports/3D Twin 页面存在且 build/typecheck 通过。 | `apps/console-web/src/router/index.ts`; `src/views/*`; `src/api/*` | `test_console_typecheck.txt`; `test_console_build.txt` | 本次未截图 | 页面存在不等于业务闭环完成。 |
| 工程实现 | 可按 Cloud API、Gateway、Ingress、Workers、Contracts、Console、Simulator、Infra 分模块写。 | `module_inventory.md` 中列出的源码路径 | 对应测试日志 | 本次未截图 | 正文不要堆长源码路径，放附录映射。 |
| 测试章节 | 应表格化列出 Go/pytest/frontend build PASS；contracts skipped；Gateway ctest no tests；OTA/high concurrency/live e2e 待补。 | `reports/reconstruct_scan/test_*.txt`; `scripts/*`; `tests/*` | 同左 | 本次未截图 | 没日志不能写 PASS。 |
| 创新点 | 车辆侧最终裁决、链下实时+链上最小可信注册、统一 evidence、Ingress+Workers 数据平面、工程化 Blockchain-IoT/IoV 原型、诚实成熟度矩阵。 | 多模块综合 | 多测试综合 | 后续可画图 | 每个创新点需写传统问题、AegisDrive 设计、实现位置、验证边界。 |
| 应用价值 | 竞赛展示、教学实验、工程验证、攻防演示。 | Console、Simulator、Gateway、Workers、docs/testing | 前端 build、pytest、Go tests | 本次未截图 | 价值不等于生产可用性。 |
| 局限性 | 真实 CAN/SOME-IP/KUKSA/QNX、生产 PKI/mTLS、生产 QBFT、大规模压测、CCC/Uptane 合规均未找到完整证据。 | `docs/architecture/high_concurrency_vehicle_cloud_design.md`; deployment docs | 无 | 无 | 必须显式写入报告。 |
