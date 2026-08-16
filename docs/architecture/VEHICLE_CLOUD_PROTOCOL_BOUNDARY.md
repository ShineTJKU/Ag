# Vehicle-Cloud Protocol Boundary V1（车云协议边界）

> 冻结文档。本文件是 ADR-016 的机器可查版本，经 CR-16 治理冻结。
> 变更必须走 ADR/CR 流程并升级版本号（V2、V3...）。

Last updated: 2026-08-16
关联: ADR-014 / ADR-015 / ADR-016 / ADR-017 · CR-16

## 1. 功能 × 传输矩阵

| 功能 | HTTP/HTTPS | MQTT | 备注 |
|---|---|---|---|
| 用户登录 | ✅ | ❌ | |
| 管理后台 | ✅ | ❌ | |
| 车辆信息查询 | ✅ | ❌ | GET /vehicles/{id} |
| KERI state 查询 | ✅ | ❌ | GET /keri/aids/{aid}/state |
| Binding 管理 | ✅ | 通知可用 | 撤销走 MQTT credentials/revoke |
| Capability 管理 | ✅ | 撤销通知 | |
| OTA campaign 创建 | ✅ | ❌ | POST /ota/campaigns |
| OTA 通知 | ❌ | ✅ | ota/notify |
| OTA firmware 下载 | ✅ HTTPS | ❌ | manifest/包走 HTTPS |
| OTA progress | 查询用 HTTP | ✅ | 上报 ota/progress |
| Remote command 创建 | ✅ | ✅ 下发 | POST commands → MQTT commands/request |
| command result | 查询用 HTTP | ✅ | 上报 commands/result |
| Telemetry | 查询聚合 | ✅ | telemetry |
| 在线状态 | 查询 | ✅ | presence + Last Will |
| Risk Event | 查询 | ✅ | events/risk |
| V2X evidence metadata | 查询 | ✅ | v2x/evidence（blob 走 HTTPS 引用） |
| 大体积 evidence | ✅ HTTPS | 只传引用 | |
| Digital key 操作管理 | ✅ | 实时撤销/通知 | digital-key/notify |
| Besu RPC | internal | ❌ | |
| KERI verify | internal | ❌ | |

## 2. Topic Namespace V1

根：`aegisdrive/v1/vehicles/{vehicle_id}/...`

### 车辆 → 云（Publish）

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

### 云 → 车辆（Subscribe）

```text
aegisdrive/v1/vehicles/{id}/commands/request
aegisdrive/v1/vehicles/{id}/ota/notify
aegisdrive/v1/vehicles/{id}/policy/update
aegisdrive/v1/vehicles/{id}/credentials/revoke
aegisdrive/v1/vehicles/{id}/digital-key/notify
```

### 规则

1. topic 中的 vehicle_id 不可信：必须验证 TLS identity ↔ topic vehicle_id ↔ payload vehicle_id ↔ binding vehicle_id 四者一致；
2. 消息类型必须与 topic 匹配；
3. 敏感命令禁止 retained；禁止车辆级通配下行敏感命令。

## 3. Broker ACL 模板

车辆 VEH-001（MQTT client_id = 由 VehicleMessagingIdentity 绑定）：

```text
# Publish（车辆）
aegisdrive/v1/vehicles/VEH-001/telemetry        allow
aegisdrive/v1/vehicles/VEH-001/presence         allow
aegisdrive/v1/vehicles/VEH-001/events/#         allow
aegisdrive/v1/vehicles/VEH-001/v2x/#            allow
aegisdrive/v1/vehicles/VEH-001/commands/result  allow
aegisdrive/v1/vehicles/VEH-001/ota/#            allow

# Subscribe（车辆）
aegisdrive/v1/vehicles/VEH-001/commands/request allow
aegisdrive/v1/vehicles/VEH-001/ota/notify       allow
aegisdrive/v1/vehicles/VEH-001/policy/#         allow
aegisdrive/v1/vehicles/VEH-001/credentials/#    allow
aegisdrive/v1/vehicles/VEH-001/digital-key/#    allow

# 拒绝
aegisdrive/v1/vehicles/VEH-002/#                deny
aegisdrive/v1/vehicles/+/commands/request       deny（车辆侧）
```

ACL 只负责 transport isolation；最终权限由 Authority Engine（KERI/Besu/Binding/Capability）决定。

## 4. QoS 与 Retained 策略

| 消息 | QoS | Retained |
|---|---|---|
| Telemetry | 0 或可配置 | 否 |
| Presence | 1 | 可（最新状态指针） |
| Remote Command | 1 | 否 |
| Command Result | 1 | 否 |
| OTA Notification | 1 | 否 |
| OTA Progress / Result | 1 | 否 |
| Risk Event | 1 | 否 |
| Security Evidence Metadata | 1 | 否 |
| Policy 版本指针 | 1 | 可 |

业务 exactly-once 由 Inbox + message_id + idempotency 保证，不依赖 QoS2。

## 5. 身份四层（VehicleMessagingIdentity）

```text
TLS certificate  → 连接身份（MQTT client_id）
MQTT client_id   → 绑定到 vehicle_id
vehicle_id       → 绑定到 KERI AID
KERI AID         → Besu subject（治理资格）
Capability       → 当前动作权限
```

## 6. 禁止事项

- 禁止 KERI API MQTT 化（keri/verify 不存在）；
- 禁止每条消息实时 eth_call；
- 禁止 MQTT consumer 调 localhost HTTP 桥接业务；
- 禁止 HTTP/MQTT 双写；
- 禁止把 retained message 当业务真值；
- 禁止把 QoS1 duplicate 当重复执行；
- 禁止信任 topic 中的 vehicle_id。

## 7. 附录：攻击测试矩阵（验收必跑）

```text
other vehicle topic publish
topic vehicle_id != envelope vehicle_id
forged AID
forged signature
old KERI key
forked KERI state
revoked Besu authority
stale control_epoch
expired capability
wrong capability scope
message replay
duplicate message_id
expired command
future timestamp
payload tamper
TLS cert mismatch
client_id spoof
retained sensitive command
```

## 8. 故障测试矩阵

```text
broker down
MySQL down
KERI verifier unavailable
projection stale
Besu unavailable
vehicle offline
vehicle reconnect
publisher crash after publish
publisher crash before mark-PUBLISHED
consumer crash after inbox insert
consumer crash after execution
```
