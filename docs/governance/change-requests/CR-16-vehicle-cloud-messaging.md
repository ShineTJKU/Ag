# CR-16 Vehicle-Cloud Messaging Architecture V1（车云消息通信架构授权）

| 字段 | 值 |
|------|-----|
| 状态 | **AUTHORIZED**（用户 2026-08-16 拍板） |
| 提交人 | 规划 Agent（依据用户 2026-08-16 架构指令） |
| 授权日期 | 2026-08-16 |
| 关联能力 | 新建切片：vehicle-cloud-messaging；接入改造：ota / digital-key / v2x / risk / telemetry / command |
| 决策附件 | ADR-014（消息架构）、ADR-015（消息信封 V1）、ADR-016（HTTP/MQTT 协议边界）、ADR-017（统一 Authority Engine） |

## 1. 变更原因

当前 AegisDrive 车云通道是**纯 HTTP 请求式**：

- `apps/vehicle-ingress-go` 只暴露 6 个 HTTP 端点（hello / messages/batch / evidence/batch / commands/poll / commands/ack），车辆侧数据只能轮询取命令；
- `apps/cloud-workers-go/internal/command/worker.go` 的 `processCommand` 注释明确：`simulates delivery of a command to the gateway. In a real system this would publish to the gateway's command channel (e.g. a Redis Stream or MQTT topic)`——**command worker 至今是 PLANNED，没有真实下行通道**；
- 无车辆在线状态（presence）、无 OTA 实时通知、无实时撤销推送、无 telemetry 流式上报；
- 业务域各自为政：OTA 靠轮询、DigitalKey 撤销无实时通道、V2X evidence 靠批量上传。

不改变的代价：AegisDrive 的连续信任（KERI/Besu 双权威）只存在于 HTTP API 层，无法延伸到持续在线的车云消息通道；无法演示 Web Console 点击 → 车辆实时执行 → 结果回传的闭环；`PLANNED` 的 command worker 永远无法通过真实验收。

## 2. 当前问题

- **无异步消息面**：仓库中 MQTT 仅有 `packages/adapters/mqtt/` 占位（README + placeholder py），`apps/cloud-workers-go/go.mod` 无任何 MQTT 客户端库；
- **command 无真实投递**：`processCommand` 只做 DB 状态流转（DELIVERED），注释自证是模拟；
- **HTTP 单通道语义不清**：vehicle-ingress envelope 为 `aegisdrive.vehicle.v1`（HMAC-SHA256、明确 certificate-free、不引入 X.509），无签名消息信封、无 topic 级隔离；
- **无可靠性机制**：无消息 Inbox/Outbox（仅 SOC evidence outbox 是同类先例，见 `internal/soc/outbox.go` 的 `FOR UPDATE SKIP LOCKED + worker_id`）；
- **无统一授权入口**：存在 HTTP/MQTT 双授权体系的现实风险，`internal/authorityruntime/ports.go` 已有 Port 边界（IdentityPort/TrustPort/LeasePort/UpgradePort）但无统一 `Authorize(ctx, AuthorizationContext)`。

## 3. 受影响范围

（公共边界清单，命中需 CR 类别）

- **新建消息契约**：MQTT Topic Namespace V1、SignedEnvelopeV1 信封、canonical hash 公式、MessageTypePolicy 注册表；
- **新建协议文档**：`docs/architecture/VEHICLE_CLOUD_PROTOCOL_BOUNDARY.md`；
- **数据模型新增**：`message_outbox`、`message_inbox`、`vehicle_messaging_identity`（新表，不动既有表结构）；
- **依赖新增**：Go MQTT 客户端库（版本需在任务包声明）；
- **部署拓扑新增**：mqtt-broker（Mosquitto）、mqtt-ingress、mqtt-publisher 三个服务（新增容器，不动既有容器）；
- **公共接口新增**：MQTT topic 集 + 信封结构；HTTP API **保留不变**（三阶段迁移，不删除）；
- **安全边界**：Broker ACL + TLS 客户端身份 + 统一 Authority Engine（KERI/Besu/Binding/Capability 决策码）。

## 4. 不受影响范围

- **KERI 工作线**：KEL / DurableKELStore / KERI verifier（`apps/cloud-workers-go/internal/keri/durable.go`）不重写，只新增消费其 frozen output 的 provider；
- **Besu 工作线**：QBFT / Control Registry / Governance Contracts / projection（`internal/projection*`）不重写，只消费 projected authority；
- **Binding / Capability 业务语义**不重写，仅重构进入车云通信层的调用方式；
- **既有 HTTP API 与 Redis Streams 内部总线**（`internal/bus/bus.go` MessageBus）保留，MQTT 作为新传输面接入，不做双写；
- **本 CR（M0）只冻结治理文档，不实现任何生产代码**。

## 5. 设计决策

1. **四层模型**：HTTPS 同步控制面（查询/管理/大文件）+ MQTT 5 异步消息面（命令/通知/遥测/事件）+ KERI/Besu 统一权威验证 + DB/KEL/Chain 唯一真值；MQTT 不成为新真值（R7）；
2. **十条架构铁律 R1-R10**（详见 ADR-014）：Transport Adapter 化 / Query 走 HTTP / 异步走 MQTT / 大数据走 HTTPS / 单一 AuthorityEngine / PUBACK≠业务成功 / Broker 非状态库 / QoS1+幂等 / DB→MQTT 走 Outbox / MQTT→DB 走 Inbox 去重；
3. **SignedEnvelopeV1 + canonical hash 冻结**（ADR-015）：对稳定字段拼装 hash 再 Ed25519（KERI control key）签名，禁止对不稳定 JSON 直接签名；
4. **Topic Namespace V1 一次定死**（ADR-016）：`aegisdrive/v1/vehicles/{id}/...`，车→云 8 类、云→车 5 类；ACL 只做 transport isolation，最终权限由 Authority Engine 决定；
5. **统一 Authority Engine**（ADR-017）：HTTP/MQTT 共用 `Authorize(ctx, AuthorizationContext)`，返回结构化决策码（`AUTHORIZED / DENY_* / ERROR_*`），区分 CURRENT / HISTORICAL 权威模式；
6. **Inbox/Outbox 可靠消息**：业务事务内写 outbox，独立 publisher 投递；MQTT 入站先入 inbox 去重再授权执行；
7. **三阶段迁移**：Phase 1 HTTP primary + MQTT shadow → Phase 2 MQTT primary + HTTP fallback → Phase 3 MQTT canonical + legacy HTTP deprecated；禁止 Big Bang；
8. **实施顺序**：M0 Governance → M1 Transport → M2 Envelope/Authority → M3 Inbox/Outbox → M4 Telemetry/Presence → M5 Remote Command → M6 OTA → M7 Risk/V2X/DigitalKey → Final E2E；禁止从 OTA 直接硬接 MQTT。

## 6. 公共接口变化

- **新增**：MQTT 5 连接（TLS + client_id + ACL）、Topic Namespace V1（见 ADR-016 §Topic）、SignedEnvelopeV1（见 ADR-015）、`POST /v1/vehicles/{id}/commands` 语义扩展（返回 QUEUED，见 M5）；
- **保留**：既有 HTTP API 全部不变（三阶段迁移期并存）；
- **兼容策略**：旧 HTTP envelope（`aegisdrive.vehicle.v1`）在 legacy 通道继续有效；新 SignedEnvelopeV1 仅用于 MQTT 通道，两通道都汇聚到 ApplicationService。

## 7. 状态机变化

- **Remote Command**：`QUEUED → DELIVERED → ACCEPTED → EXECUTING → SUCCEEDED/FAILED/EXPIRED/DENIED`（新增 DELIVERED/ACCEPTED 语义，替换现有模拟流转）；
- **Presence**：`CONNECTED → AUTHENTICATED → AUTHORIZED / DEGRADED / REVOKED → OFFLINE`（六态，替换在线/离线二态）；
- **Outbox**：`PENDING → PUBLISHED / FAILED`（对齐 SOC evidence outbox 先例）；
- **Inbox**：`RECEIVED → VERIFIED → PROCESSED / REJECTED`。

## 8. 失败语义

- **Broker 不可用**：outbox 保留 PENDING，重试不丢消息；业务事务不因 broker 失败回滚（R9）；
- **QoS1 重复投递**：inbox 按 message_id 去重，重复消息 ACK 但不重复执行（R10）；
- **授权失败**：返回结构化 DENY 决策码并记录 inbox decision_code；禁止 fallback 到乐观放行（fail-closed）；
- **KERI/Besu 不可用**：新控制状态只能 PENDING_GOVERNANCE，不得 optimistic ACTIVE（对齐 ADR-012 §决策 6）；
- **车辆离线**：云端命令保留 QUEUED 直至 timeout 过期；Presence 经 Last Will 置 OFFLINE。

## 9. 实现文件范围

**M0（本 CR）**：只允许修改/新增

```text
docs/governance/change-requests/CR-16-*.md
docs/governance/decisions/ADR-014..017-*.md
docs/governance/decisions/README.md
docs/project-management/DECISION_LOG.md
docs/architecture/VEHICLE_CLOUD_PROTOCOL_BOUNDARY.md
```

**M1..M7**：每个里程碑单开任务包（`tasks/authorized/`），各自声明精确路径（新增 `internal/messaging/**`、`internal/authority/**`、迁移 SQL 等），禁止在本 CR 授权范围外改任何生产代码。

## 10. 测试要求

每个里程碑任务包必须包含真实环境验收（禁止只用单元测试）：

- M1：real broker + real TLS + wrong cert DENY + wrong topic DENY + reconnect PASS；
- M2：canonical hash 冻结用例 + 伪造签名 DENY + 旧 KERI key DENY + fork 检测；
- M3：broker down 不丢消息 + QoS1 duplicate 不重复执行（真实 broker 注入）；
- M4：OVB → MQTT → TLS → broker → inbox → authority → telemetry → DB → UI 全链；
- M5：Web 点击 → command → outbox → MQTT → OVB 执行 → result 回传 → 状态回写；
- M6：campaign 创建 → notify → HTTPS 下载 → progress → result 全链；
- M7：risk/v2x/dk 通知与撤销全链；
- 攻击矩阵：topic 越权、envelope/topic/payload vehicle_id 不一致、重放、过期、retained 敏感命令等（见 ADR-016 附录）。

## 11. 证据要求

每次验收归档 `evidence/current/<TASK-ID>/<时间戳>/`；里程碑级证据：

```text
evidence/mqtt/m1-transport/...（broker 配置、cert 指纹、ACL、packet 观察）
evidence/mqtt/m2-authority/...（envelope、决策码、伪造/重放用例）
evidence/mqtt/m3-reliability/...（故障注入、duplicate、broker down）
evidence/mqtt/m4-telemetry/...、m5-command/...、m6-ota/...、m7-v2x-dk/...
```

必须包含：manifest、commit digest、config digest、broker config、cert 指纹（不含私钥）、topic ACL、packet observations、DB observations、失败路径证据。

## 12. 回滚方案

- 三阶段迁移保证任一时刻 HTTP 通道可独立工作；MQTT 出问题不影响既有 HTTP 功能；
- 回滚顺序：停 mqtt-ingress/publisher → 保留 broker → HTTP 恢复 primary；数据侧 inbox/outbox 表可保留不删（幂等）；
- 本 CR 为文档冻结，无代码回滚负担。

## 13. 授权状态

**AUTHORIZED（2026-08-16 用户拍板）**。按 M1 开始，每个里程碑独立任务包与验收；ADR-014..017 随之 RATIFIED。

授权人（收敛 Agent / 人工）签名与日期：用户拍板 · 2026-08-16
