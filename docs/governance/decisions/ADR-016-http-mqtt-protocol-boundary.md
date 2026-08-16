# ADR-016 — HTTP/MQTT 协议边界与 Topic Namespace V1

状态: **RATIFIED**（CR-16 AUTHORIZED 2026-08-16；实现未开始）
日期: 2026-08-16
关联 CR: **CR-16**（AUTHORIZED） · ADR-014（消息架构）· ADR-015（信封）
权威边界文档: `docs/architecture/VEHICLE_CLOUD_PROTOCOL_BOUNDARY.md`（本 ADR 的机器可查版本）

## 背景

若不给 HTTP 与 MQTT 划清边界，各模块会各发各的 JSON、各建各的 topic（ota/update、car/123、test/abc），最终无法统一验证与治理。本 ADR 一次冻结 V1 边界。

## 决策

1. **功能 × 传输矩阵**（完整版见 VEHICLE_CLOUD_PROTOCOL_BOUNDARY.md，摘要）：

| 功能 | HTTP/HTTPS | MQTT |
|---|---|---|
| 用户登录 / 管理后台 | ✅ | ❌ |
| 车辆信息 / KERI state / Binding / Capability 查询 | ✅ | 仅通知可用 |
| OTA campaign 创建 | ✅ | ❌ |
| OTA 通知 / progress 上报 / result | 查询用 HTTP | ✅ |
| OTA firmware 下载 | ✅ HTTPS | ❌（只传通知/metadata） |
| Remote command 创建 | ✅ | ✅ 下发 |
| command result | 查询用 HTTP | ✅ 上报 |
| Telemetry / 在线状态 | 查询聚合 | ✅ |
| Risk Event / V2X evidence metadata | 查询 | ✅ |
| 大体积 evidence | ✅ HTTPS | 只传引用 |
| Digital key 操作管理 | ✅ | 实时撤销/通知 |
| Besu RPC / KERI verify | internal | ❌ |

2. **Topic Namespace V1 冻结**：根 `aegisdrive/v1/vehicles/{vehicle_id}/...`，禁止出现 ota/update、car/123 等自由命名。

车辆 → 云（Publish 侧）：

```text
aegisdrive/v1/vehicles/{id}/telemetry
aegisdrive/v1/vehicles/{id}/presence
aegisdrive/v1/vehicles/{id}/events/risk
aegisdrive/v1/vehicles/{id}/events/security
aegisdrive/v1/vehicles/{id}/v2x/evidence
aegisdrive/v1/vehicles/{id}/commands/result
aegisdrive/v1/vehicles/{id}/ota/progress
aegisdrive/v1/vehicles/{id}/ota/result
```

云 → 车辆（Subscribe 侧）：

```text
aegisdrive/v1/vehicles/{id}/commands/request
aegisdrive/v1/vehicles/{id}/ota/notify
aegisdrive/v1/vehicles/{id}/policy/update
aegisdrive/v1/vehicles/{id}/credentials/revoke
aegisdrive/v1/vehicles/{id}/digital-key/notify
```

3. **Topic 规则**：
   - `{vehicle_id}` 来自信封 `vehicle_id`，但**禁止信任 topic 中的 vehicle_id**：必须验证 TLS identity、topic vehicle_id、payload vehicle_id、binding vehicle_id 四者一致；
   - 消息类型与 topic 必须匹配（`commands/result` topic 上出现 `ota.install.progress` = 拒绝）；
   - topic 中不允许含车队级/全量通配下发敏感命令（`vehicles/+/commands/request` 仅允许 broker 侧 ACL 内使用，见下）。

4. **Broker ACL（示例 VEH-001）**：
   - Publish 允许：`aegisdrive/v1/vehicles/VEH-001/telemetry`、`.../presence`、`.../events/#`、`.../v2x/#`、`.../commands/result`、`.../ota/#`
   - Subscribe 允许：`.../commands/request`、`.../ota/notify`、`.../policy/#`、`.../credentials/#`、`.../digital-key/#`
   - 明确拒绝：`aegisdrive/v1/vehicles/VEH-002/#`（跨车发布即 DENY_TOPIC_SCOPE）
   - **ACL 只负责 transport isolation，最终权限仍由 KERI/Besu/Binding/Capability 决定**（R5）。

5. **身份层级（VehicleMessagingIdentity，M1 落地表）**：

```text
vehicle_id | mqtt_client_id | tls_cert_fingerprint | keri_aid | besu_subject_id | binding_epoch | status | created_at | revoked_at
```

关系：TLS certificate → MQTT client_id → vehicle_id → KERI AID → Besu subject。
**TLS = 连接身份；KERI = 控制权身份；Besu = 治理资格；Capability = 当前动作权限**——四层不得混用。

6. **禁止事项（迁移红线）**：
   - 禁止把 KERI API MQTT 化（`keri/verify` topic 不存在）；KERI verifier 是内部 Authority dependency；
   - 禁止每条消息实时 eth_call（telemetry 走 cached/projected authority，见 ADR-017 §决策 6）；
   - 禁止 MQTT consumer 调 localhost HTTP 桥接业务，必须直接调用 Go application service；
   - 禁止 HTTP 与 MQTT 双写（两通道都进统一 service）；
   - 禁止把 retained message 当业务真值（R7）。

## 理由

- 边界一次冻结避免后续每个业务域各自发明 topic/JSON；
- ACL + 信封 + 四层身份校验组合，把"传输隔离"与"权威授权"职责分开，前者交给 broker，后者交给 Authority Engine；
- 大文件/查询留在 HTTP，MQTT 只做低延迟消息，符合行业实践与 OVB 现有能力。

## 后果

**正面**：topic 空间可审计、ACL 可自动化生成、跨车越权在传输层即可拦截；与 ADR-015 信封配合实现 topic/信封/绑定一致性校验。

**负面**：topic 命名变更成本高（V1 冻结后需版本升级）；broker ACL 配置与 vehicle 生命周期（注册/吊销）需要同步管理；多实例 broker 时 ACL 一致性需运维保障。
