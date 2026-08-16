# ADR-015 — SignedMessageEnvelope V1 + Canonical Hash（车云消息信封）

状态: **RATIFIED**（CR-16 AUTHORIZED 2026-08-16；实现未开始）
日期: 2026-08-16
关联 CR: **CR-16**（AUTHORIZED） · ADR-014（消息架构）· ADR-017（Authority Engine 消费本信封）
关联现状: `apps/vehicle-ingress-go` 现有 `aegisdrive.vehicle.v1`（HMAC-SHA256、certificate-free）；KERI Ed25519 control key（`internal/keri/durable.go`）

## 背景

MQTT 通道需要一个与传输无关、可被 KERI 权威验证的签名消息信封。直接对"不稳定 JSON"签名不可行（字段顺序/空白/额外字段会破坏签名可复现性），必须冻结 canonical hash。信封同时承载 authority 上下文（kel_seq / kel_event_digest / control_epoch / capability_id），使 Authority Engine 无需访问外部状态即可完成第一步验证。

## 决策

1. **信封结构 SignedEnvelopeV1**（JSON，字段冻结）：

```json
{
  "version": "1",
  "message_id": "01J...",
  "correlation_id": "01J...",
  "message_type": "ota.install.progress",
  "vehicle_id": "VEH-001",
  "issuer": { "aid": "D...", "subject_id": "..." },
  "authority": {
    "kel_seq": 18,
    "kel_event_digest": "E...",
    "control_epoch": 42,
    "capability_id": "CAP-..."
  },
  "freshness": {
    "created_at": "2026-08-16T15:30:00+08:00",
    "expires_at": "2026-08-16T15:35:00+08:00",
    "nonce": "..."
  },
  "payload_digest": "...",
  "payload": {},
  "signature": { "algorithm": "Ed25519", "signer_index": 0, "value": "..." }
}
```

字段语义：`message_id`（UUIDv7，Inbox 去重键）；`correlation_id`（端到端追踪，命令场景复用 command_id）；`issuer.aid`（KERI 控制标识）；`authority`（签名时刻的 KERI/Besu 权威快照，HISTORICAL 模式校验时以该快照为准）；`freshness`（TTL 窗口 + 防重放 nonce）；`payload_digest`（SHA-256 of canonical payload，防篡改且允许 payload 分块处理）。

2. **Canonical Hash V1 冻结公式**（对以下字段按序拼接，字段缺失或类型不符 = 非法信封）：

```text
message_hash_v1 =
HASH(
    version
 || message_id
 || correlation_id
 || message_type
 || vehicle_id
 || issuer_aid
 || kel_seq
 || kel_event_digest
 || control_epoch
 || capability_id
 || created_at
 || expires_at
 || nonce
 || payload_digest
)
```

- 拼接规则：各字段以 UTF-8 字符串形式按上表顺序直接连接（长度前缀编码，见实现规范 `internal/messaging/canonical`）；`HASH = SHA-256`；
- 签名内容 = `message_hash_v1`，**禁止**对包含 `signature` 字段的完整 JSON 直接签名；
- 签名算法 = `Ed25519`，私钥为签名者当前 KERI control key（`signer_index` 标注多签索引）；
- 本公式是 ADR 冻结常量，任何变更（加字段/换 hash）必须升级 `version` 并重新冻结。

3. **MessageTypePolicy 注册表**（每类 `message_type` 登记，Authority Engine 消费）：

```text
MessageTypePolicy {
    authority_mode:    CURRENT | HISTORICAL
    ttl:               duration
    replay_policy:     allow_once | windowed | none
    required_capability: string
    allowed_direction: vehicle_to_cloud | cloud_to_vehicle | both
}
```

- **CURRENT**：远程控制类（door.unlock / ota.install / digitalkey.revoke / policy.apply）——要求当前 KERI 状态 + 当前 control epoch；
- **HISTORICAL**：v2x.evidence / security.event / ota.execution.receipt / 断网补传的历史观测——按信封内 authority 快照校验历史 KERI 状态，禁止用新 key 否决旧事件；
- 注册表初始条目在 `internal/messaging/envelope/registry.go` 落地，新增 message_type 必须先登记。

4. **payload 规则**：`payload` 内容由业务域定义，但必须满足 `payload_digest` 校验；大 payload（firmware/evidence blob）不随信封传输，信封只携带引用 + 摘要（R4）。

## 理由

- 冻结 canonical hash 使签名可复现、可独立验证，任何传输层（MQTT/HTTPS/离线文件）可用同一验证路径；
- authority 快照随信封携带，支撑 HISTORICAL 模式，避免断网补传证据被错误拒绝；
- 与现有 `aegisdrive.vehicle.v1`（HMAC、certificate-free）形成明确边界：legacy HTTP 通道继续用旧信封，新 MQTT 通道用 SignedEnvelopeV1，两通道最终都进 ApplicationService（R1）。

## 后果

**正面**：签名/验证路径统一且可审计；重放、过期、篡改、跨车混用可在验证层拦截；HISTORICAL 模式解决离线补传难题。

**负面**：所有 MQTT 消息必须携带 authority 快照（带宽略增）；新增字段/改公式必须走 version 升级流程；旧 HTTP 信封与新信封并存期存在两套验证代码，必须在 M2/M5 任务包中明确收口计划。
