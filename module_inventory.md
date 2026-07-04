# Module Inventory

| 模块 | 目录 | 关键文件 | 主要职责 | 被谁调用 | 依赖组件 | 当前状态 | 报告写法 |
|---|---|---|---|---|---|---|---|
| Cloud API | `apps/cloud-api-go` | `cmd/cloud-api/main.go`; `internal/http/router.go`; `internal/http/handlers/*` | REST API、治理编排、OTA、Evidence、Gateway profile、链状态/链写代理 | Console Web、Gateway、脚本 | MySQL、MinIO、Besu、JWT、Gateway signature | 已验证 | 云端治理编排与链写代理，不是车辆动作最终裁决者。 |
| Cloud API OTA service | `apps/cloud-api-go/internal/application/otasvc` | `service.go` | 固件 release、manifest、chunk、加密元数据 | OTA handlers | MySQL、MinIO、crypto | 代码级存在/部分验证 | 支持 OTA release 和分片管理。 |
| Key Grant service | `apps/cloud-api-go/internal/application/keygrantsvc` | `service.go`; `*_test.go` | OTA key-grant、wrapped key、授权校验 | OTA handler、Gateway | DB、crypto、Gateway profile | 已验证 | key-grant 原型机制。 |
| Cloud API crypto | `apps/cloud-api-go/internal/infrastructure/crypto` | `aes_gcm.go`; `gateway_wrap.go`; `key_wrap.go`; `gateway_signature_test.go` | AES-GCM、key wrap、Gateway signature | OTA、keygrant、middleware | Go crypto | 已验证 | 具备密码学封装代码路径，不写生产 HSM/PKI。 |
| Besu adapter | `apps/cloud-api-go/internal/infrastructure/besu` | `*.go` | Besu RPC、交易、合约地址/状态 | Cloud API handlers、链写代理 | Besu | 代码级存在 | Cloud API 与链交互的适配层。 |
| Migrations | `apps/cloud-api-go/internal/infrastructure/migrations` | `migrations.go` | MySQL 表结构 | Cloud API startup/tests | MySQL | 代码级存在 | 数据模型证据来源。 |
| Vehicle Ingress | `apps/vehicle-ingress-go` | `cmd/vehicle-ingress/main.go`; `internal/ingress/server.go`; `internal/protocol/protocol.go` | 车辆消息 envelope 校验、反重放、限流、Redis Streams 分流 | Gateway/vehicle clients | Redis/Memory store、registry | 已验证 | 车辆侧高并发可信接入层。 |
| Ingress bus | `apps/vehicle-ingress-go/internal/bus` | `redis_streams.go`; tests | Redis Streams 发布 | Ingress server | Redis | 已验证 | 按业务域分流到 streams。 |
| Cloud Workers | `apps/cloud-workers-go` | `cmd/*-worker`; `internal/*/worker.go` | Redis Streams 消费、异步持久化、Evidence 批处理、Anchor | Redis Streams | MySQL、Besu | 已验证/部分完成 | 异步数据平面和审计处理层。 |
| Evidence worker | `apps/cloud-workers-go/internal/evidence` | `worker.go`; `raw.go`; tests | evidence 事件入库、批次生成、batch_root/merkle_root/proof | Redis Streams / DB | MySQL | 已验证 | 事件证据与批处理。 |
| Merkle protocol | `apps/cloud-workers-go/internal/protocol` | `merkle.go`; `merkle_test.go`; `states.go` | Merkle root/proof、状态常量 | Evidence/Anchor/API | Go crypto | 已验证 | 代码级 Merkle root/proof，需注明 legacy batch_root 兼容。 |
| Anchor worker | `apps/cloud-workers-go/internal/anchor` | `worker.go`; tests | 批次上链、receipt reconcile、状态机 | Evidence batch | Besu、GatewayEvidenceAnchorRegistry | 已验证/部分 live | 严格 receipt/block_number 后 ANCHORED。 |
| V2X worker | `apps/cloud-workers-go/internal/v2x` | `worker.go`; `policy.go`; tests | 云侧 V2X reputation、candidate、threshold、evidence | Redis Streams | MySQL | 已验证/部分完成 | 云侧权威运行时，真实多实例并发待补。 |
| DigitalKey worker | `apps/cloud-workers-go/internal/digitalkey` | `worker.go`; tests | 数字钥匙审计、任务持久化、evidence | Redis Streams | MySQL | 已验证/部分完成 | 数字钥匙异步审计。 |
| OTA worker | `apps/cloud-workers-go/internal/ota` | `worker.go`; `store.go`; tests | OTA install result 消费与持久化 | Redis Streams | MySQL | 已验证 | 记录回执，不伪造安装成功。 |
| Telemetry worker | `apps/cloud-workers-go/internal/telemetry` | `worker.go`; tests | 遥测摘要、runtime/evidence 更新 | Redis Streams | MySQL | 部分完成 | 遥测摘要处理，生产压测待补。 |
| Command worker | `apps/cloud-workers-go/internal/command` | `worker.go`; `worker_planned_test.go` | 命令 ACK/evidence；命令下发仍计划中 | Redis Streams | MySQL | 计划中/部分 | 命令下发 dispatcher 未实现。 |
| C++ Gateway | `apps/gateway-cpp` | `src/gateway_api_routes.cpp`; `src/*policy.cpp`; `src/gateway_ota_runtime.cpp` | 车辆侧策略评估和执行代理 | Simulator/Qt/Console/脚本 | Cloud API、Vehicle Simulator、runtime files | 代码级存在 | 车辆侧安全核心。 |
| Gateway OTA runtime | `apps/gateway-cpp/src` | `gateway_ota_runtime.cpp`; `ota_decryptor.cpp`; `linux_crypto.cpp` | manifest/chunk/keygrant/AES-GCM/hash/A-B slot/evidence | Gateway routes | Cloud API、crypto、filesystem | 代码级存在/部分验证 | OTA 安全闭环原型。 |
| Gateway Digital Key policy | `apps/gateway-cpp/src` | `digital_key_policy.cpp`; `gateway_api_routes.cpp` | 授权快照校验、拒绝客户端自报、ALLOW/DENY | Gateway API | Cloud profile | 代码级存在 | 授权源可信的 Gateway 判定。 |
| Gateway V2X policy | `apps/gateway-cpp/src` | `v2x_policy.cpp`; tests | freshness、nonce、防重放、sender trust/revoked、candidate threshold | Gateway API | Local profile/runtime file | 代码级存在 | 车辆侧快速 V2X 判定。 |
| Gateway evidence policy | `apps/gateway-cpp/src` | `evidence_policy.cpp`; `evidence_event_factory.cpp`; tests | hash chain、证据字段、策略检查 | Gateway routes/runtime | Hash utils | 代码级存在 | 车辆侧 evidence 生成与一致性检查。 |
| Vehicle Simulator | `apps/vehicle-simulator` | `src/main.py`; `src/ota_runtime.py` | 仿真车辆状态、OTA、V2X、钥匙场景 | Gateway/Console/scripts | Python runtime files | 仿真验证 | 演示/测试入口，不是生产安全服务。 |
| Qt Cockpit/HMI | `apps/qt-cockpit` | `qml/*`; `src/*` | HMI/驾驶舱展示与操作 | 人机交互 | Gateway/Simulator API | 代码级存在 | 演示界面。 |
| Console Web | `apps/console-web` | `src/router/index.ts`; `src/views/*`; `src/api/*`; `src/stores/*` | 管理、展示、数字孪生可视化 | 用户 | Cloud API | 已验证 | 可视化和管理，不参与安全判定。 |
| Contracts | `contracts` | `contracts/*.sol`; `scripts/deploy_hardhat.js` | 链上可信注册/锚定合约 | Cloud API/Workers deploy scripts | Hardhat/Besu | 代码级存在 | 合约代码和部署脚本存在，测试因依赖缺失未跑。 |
| Besu infra | `infra/besu`; `infra/docker` | `genesis.json`; `docker-compose.yml`; `qbft/*` | 本地 Besu 链配置、Docker Compose | Cloud API/Workers | Besu | 代码级存在 | 开发/演示链和 QBFT 配置基础。 |
| K8s infra | `infra/k8s` | manifests | 容器编排清单 | 运维 | Kubernetes | 代码级存在 | 部署方案，生产运行待验证。 |
| Testbench | `apps/testbench` | `aegisdrive_testbench/suites/*` | 系统测试套件框架 | 脚本/人工 | Cloud/Gateway/Besu | 代码级存在 | 测试框架存在，具体结果需看运行日志。 |
