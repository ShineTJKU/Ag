# AegisDrive 工程事实核对表

本文件先于正文生成，来源包括 `rg` 扫描结果、核心源码、工程文档、配置文件和本次测试日志。若未找到证据，报告正文不得写成已完成能力。

|功能点|源码文件|配置文件|测试脚本|当前状态|允许表述|禁止表述|
|---|---|---|---|---|---|---|
|作品定位|docs/architecture/api_contract.md; docs/architecture/high_concurrency_vehicle_cloud_design.md|infra/docker/docker-compose.yml|tests/test_p0_no_fake_success.py; tests/test_p0_runtime_closed.py|已验证|AegisDrive 是车端可信网关、云端治理编排、链上可信注册和车辆数字孪生验证构成的竞赛级原型。|量产级车规系统或真实车辆全量接入已完成。|
|双平面架构|docs/architecture/high_concurrency_vehicle_cloud_design.md|infra/docker/docker-compose.yml|无单项测试；由部署配置与文档核对|代码级存在|管理平面和车辆运行平面在工程上被分离。|Cloud API 是车辆高频入口。|
|Vehicle Ingress 可信接入|apps/vehicle-ingress-go/internal/ingress/server.go; apps/vehicle-ingress-go/internal/protocol/protocol.go; apps/vehicle-ingress-go/internal/ingress/redis_state.go|apps/vehicle-ingress-go/internal/config/config.go|apps/vehicle-ingress-go/internal/ingress/server_test.go; apps/vehicle-ingress-go/internal/ingress/redis_state_test.go|已验证|实现 schema、event_type、payload_hash、HMAC、timestamp、nonce、seq、binding、scope、rate limit、rejected stream 和域分流。|Ingress 直接执行 OTA、V2X、数字钥匙业务决策。|
|Redis Streams 与 Workers|apps/vehicle-ingress-go/internal/protocol/protocol.go; apps/cloud-workers-go/internal/*|docs/architecture/high_concurrency_vehicle_cloud_design.md|apps/cloud-workers-go/internal/*/*_test.go|已验证/部分完成|OTA、Evidence、Anchor 等 Workers 已有可运行测试；V2X、Telemetry、Digital Key 的真实多实例或端到端能力仍需补测。|所有 worker 均已生产级闭环。|
|OTA 加密分发与安装闭环|apps/cloud-api-go/internal/http/handlers/ota.go; apps/cloud-api-go/internal/application/keygrantsvc/service.go; apps/gateway-cpp/src/gateway_ota_runtime.cpp; apps/gateway-cpp/src/ota_decryptor.cpp|docs/architecture/aegisdrive_ota_e2e_interaction_protocol_contract.md|apps/cloud-api-go/internal/application/keygrantsvc/*_test.go; tests/test_p0_runtime_closed.py|代码级存在/仿真演示|源码包含 manifest/chunk、AES-256-GCM、key-grant、hash 校验、inactive slot 与 evidence 投递路径，当前按原型验证表述。|达到 Uptane 完整实现或量产 OTA。|
|Digital Key 网关判定|apps/gateway-cpp/src/digital_key_policy.cpp; apps/cloud-api-go/internal/http/handlers/digital_key_authorizations.go; apps/cloud-workers-go/internal/digitalkey/*|docs/audit/authorization_lifecycle_audit.md; docs/architecture/aegisdrive_protocol_contract_v1.md|apps/cloud-api-go/internal/http/handlers/digital_key_authorizations_test.go; tests/test_p0_no_fake_success.py|部分完成|Gateway 策略检查绑定、状态、有效期、吊销、主体、车辆、网关和 scope；独立授权表与 worker 存在，端到端链路仍需补验。|达到 CCC Digital Key 生产规范。|
|V2X 候选池与声誉权重|apps/gateway-cpp/src/v2x_policy.cpp; apps/cloud-workers-go/internal/v2x/policy.go|docs/architecture/aegisdrive_v2x_trust_runtime_boundary.md|apps/cloud-workers-go/internal/v2x/*_test.go|部分完成|候选池、TTL、sender trust/revoked、阈值和声誉权重在源码和单测中存在；真实多实例并发未完成。|生产级多实例 V2X 信任管理已完成。|
|Evidence / Anchor|apps/cloud-workers-go/internal/evidence/worker.go; apps/cloud-workers-go/internal/anchor/worker.go; apps/cloud-workers-go/internal/protocol/merkle.go; contracts/contracts/GatewayEvidenceAnchorRegistry.sol|docs/architecture/evidence_model.md|apps/cloud-workers-go/internal/evidence/*_test.go; apps/cloud-workers-go/internal/anchor/*_test.go; apps/cloud-workers-go/internal/protocol/merkle_test.go|已验证/保守表述|批次状态机、交易回执对账和 Merkle root/proof 代码级能力存在；报告不写成生产级完整证明系统。|无回执也锚定成功或所有证据已生产级链上证明。|
|Besu 与链写边界|apps/cloud-api-go/internal/http/handlers/system.go; contracts/contracts/*.sol|infra/besu/genesis.json; infra/besu/qbft/genesis.json; docs/security/cloud_api_chain_write_boundary.md|contracts/package.json; 本次 contracts/node_modules 缺失未运行|代码级存在/部分完成|默认可运行开发链采用 clique；QBFT 配置存在但不能等同生产级验收。|生产级 QBFT 联盟链已完成。|
|Console Web|apps/console-web/src/views/*; apps/console-web/src/stores/dashboard.store.ts|apps/console-web/package.json|npm run typecheck; npm run build|已验证|控制台提供展示、配置和演示入口，不替代 Gateway 判定。|前端直接完成安全判定或直连 Besu 写链。|

## 扫描文件

- OTA: `reports/reconstruct_scan/ota.txt`
- Vehicle Ingress: `reports/reconstruct_scan/ingress.txt`
- Evidence / Anchor: `reports/reconstruct_scan/evidence_anchor.txt`
- V2X: `reports/reconstruct_scan/v2x.txt`
- Digital Key: `reports/reconstruct_scan/digital_key.txt`
- Besu/QBFT: `reports/reconstruct_scan/besu_qbft.txt`
- 测试脚本与结果检索: `reports/reconstruct_scan/tests_results.txt`