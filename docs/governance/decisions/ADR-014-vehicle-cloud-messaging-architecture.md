# ADR-014 — Vehicle-Cloud Messaging Architecture V1（HTTP/MQTT 双通道消息架构）

状态: **RATIFIED**（CR-16 AUTHORIZED 2026-08-16；实现未开始）
日期: 2026-08-16
关联 CR: **CR-16**（AUTHORIZED）（SUBMITTED）
关联现状: `docs/architecture/high_concurrency_vehicle_cloud_design.md`、`docs/architecture/aegisdrive_vehicle_ingress_architecture.md`、`apps/cloud-workers-go/internal/command/worker.go`（PLANNED）、`apps/cloud-workers-go/internal/bus/bus.go`（Redis Streams MessageBus）

## 背景

AegisDrive 车云通道目前为纯 HTTP 请求式：vehicle-ingress-go 暴露 6 个 HTTP 端点，车辆轮询取命令；command worker 标注 PLANNED（`processCommand` 仅模拟投递）；无 presence、无实时通知、无流式 telemetry。仓库内 MQTT 仅有占位符。与此同时，KERI（DurableKELStore）、Besu（QBFT + projection）、Binding、Capability、OTA、DigitalKey、V2X、Risk 已具备真实实现，需要**只重构它们进入车云通信层的方式，不推倒重写**。

本 ADR 冻结消息架构层的总体决策；协议边界与信封分别由 ADR-016 / ADR-015 冻结。

## 决策

1. **四层模型**：HTTPS = 同步控制面（查询、管理、大文件）；MQTT 5 = 异步消息面（命令、通知、遥测、事件）；KERI + Besu = 统一权威验证；MySQL / KEL / Chain = 唯一真值。**MQTT 不成为新真值**。
2. **十条架构铁律 R1-R10**（本 ADR 及后续任务包强制约束）：

   - R1：HTTP 与 MQTT 都只是 Transport Adapter，一律汇聚到 ApplicationService；禁止任一传输自带业务逻辑副本；
   - R2：Query 默认 HTTP（`GET /vehicles/{id}`、`GET /commands/{id}`、`GET /keri/aids/{aid}/state`、`GET /risk/events`），禁止 MQTT 查询 RPC；
   - R3：异步通知/命令/事件默认 MQTT（remote command、OTA notification/progress/result、presence、telemetry、risk event、revocation、policy update）；
   - R4：大数据仍走 HTTPS（OTA firmware、大体积 evidence、日志包），MQTT 只传通知/metadata/引用；
   - R5：KERI/Besu 只有一个统一 Authority Engine（见 ADR-017），禁止 HTTPAuthorization / MQTTAuthorization 双体系；
   - R6：Broker PUBACK ≠ 业务成功（≠ executed / ≠ installed / ≠ verified / ≠ authorized）；
   - R7：Broker 不是状态数据库，禁止把 retained message 当业务真值；canonical state = MySQL / KEL / Besu；
   - R8：QoS1（at least once）必须配合业务幂等；重复消息是正常现象；
   - R9：DB → MQTT 必须走 Outbox（事务内写 outbox，独立 publisher 投递），避免 DB COMMIT 成功但 publish 失败导致状态与消息脱节；
   - R10：MQTT → DB 必须走 Inbox / Dedup，避免 QoS1 重投导致命令执行两遍。

3. **QoS 策略**（冻结）：Telemetry QoS0/可配置；Presence / Remote Command / Command Result / OTA Notification / OTA Progress / Risk Event / Security Evidence Metadata = QoS1；不追 QoS2，业务 exactly-once 交给 Inbox + message_id + idempotency。
4. **Retained 策略**（冻结）：可 retained：vehicle presence、最新 policy version pointer；禁止 retained：unlock/OTA install/digital key/security-sensitive 命令（防止重连后旧命令复活）。
5. **Presence 六态**：`CONNECTED → AUTHENTICATED → AUTHORIZED / DEGRADED / REVOKED → OFFLINE`；ONLINE ≠ TRUSTED；断开由 Last Will 置 OFFLINE。
6. **部署形态**：新增 `aegisdrive-mqtt-broker`（先 Mosquitto，规模大再评估 EMQX/HiveMQ）、`aegisdrive-mqtt-ingress`（MQTT→Inbox→Authority→ApplicationService）、`aegisdrive-mqtt-publisher`（Outbox→MQTT）；既有容器不动。
7. **代码层边界**：`internal/messaging/mqtt/**` 内禁止直接 UPDATE 业务表 / INSERT 控制状态 / Besu 交易；只能调用 application service（禁止 MQTT consumer → localhost HTTP 的桥接模式）。
8. **迁移**：三阶段（HTTP primary + MQTT shadow → MQTT primary + HTTP fallback → MQTT canonical + legacy deprecated）；禁止 Big Bang；禁止双写。
9. **OVB 接入**：OpenVehicleBench 作为 reference vehicle（MQTT5/TLS/QoS1/Subscribe/Reconnect/TelemetryAgent/RemoteCommandAgent/ConnectivitySession 已具备），经 AegisDrive Vehicle Connectivity Adapter 接入，演示 Web Console → Cloud → MQTT → OVB → CAN/SOME-IP/VHAL 真实闭环。

## 理由

- 当前 HTTP 单通道无法支撑实时命令/通知/遥测，command worker 因无真实通道长期 PLANNED；MQTT 是车联网行业事实标准，OVB 已有 MQTT5 能力可直接复用；
- 四层模型把"传输"与"业务/权威/真值"彻底分离，使 KERI/Besu/Binding/Capability 现有实现零重写地接入新通道；
- Outbox/Inbox 保证可靠性语义与 QoS1 匹配，避免 exactly-once 神话；
- 三阶段迁移控制风险，既有 HTTP 功能任何时刻可独立运行。

## 后果

**正面**：实时车云闭环（命令、OTA 推送、撤销、telemetry、presence）；权威验证延伸到持续在线通道；command worker 从 PLANNED 走向真实验收；可演示攻击面（KERI rotate 后重放旧命令 → DENY_STALE_CONTROL_EPOCH）。

**负面**：新增 broker/TLS/ACL 运维面；消息语义冻结后业务接入必须遵守统一信封与 topic 规范（学习成本）；MQTT 通道性能取决于 broker 与 ingress 能力，需要容量证据；Mosquitto 单点需 HA 方案（后续里程碑评估）。
