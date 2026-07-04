# Data Model Inventory

证据来源主要为 `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go`、`apps/vehicle-ingress-go/internal/protocol/protocol.go`、`apps/cloud-workers-go/internal/*`、`apps/gateway-cpp/src/*`。

| 数据对象 | 字段 | 来源 | 用途 | 是否入库 | 是否上链 | 是否敏感 | 源码/迁移文件 |
|---|---|---|---|---|---|---|---|
| Vehicle | `vehicle_id`, `vin`, `model`, `status`, timestamps | Cloud API / migrations | 车辆资产 | 是 | 低频身份可注册/审计 | 是 | `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` |
| Gateway | `gateway_id`, `status`, `last_seen_at`, identity/fingerprint fields | Cloud API / migrations | 网关资产与状态 | 是 | 身份/可信状态可注册/审计 | 是 | `migrations.go`; `gateway_identities` |
| Vehicle-Gateway Binding | `binding_id`, `vehicle_id`, `gateway_id`, `status`, timestamps | Cloud API / migrations | Gateway/Ingress/Gateway profile 绑定校验 | 是 | 可作为治理对象 | 是 | `migrations.go`; `vehicle_gateway_bindings` |
| Gateway Profile | gateway identity, binding, vehicle, OTA grants, digital key grants, trust flags | Cloud API handler | Gateway 本地判定输入 | 部分来自 DB | profile 本身不上链 | 是 | `apps/cloud-api-go/internal/http/handlers/vehicle.go`; `gateway_profile_digital_key_test.go` |
| OTA Release | `release_id`, publisher, version, status, package_hash, plaintext_hash, manifest_hash, encryption metadata | OTA upload/service | 固件发布 | 是 | release 注册/锚定可上链 | 是 | `migrations.go`; `firmware_releases`; `otasvc/service.go` |
| OTA Chunk | release_id, chunk_index, chunk_hash, size, object key | OTA service | 固件分片 | 是 | 否 | 是 | `migrations.go`; `firmware_chunks`; `handlers/ota.go` |
| OTA Encryption Metadata | release_id, algorithm, iv/tag, wrapped key metadata | OTA service/crypto | 固件加密解密 | 是 | 否 | 高敏感 | `migrations.go`; `ota_encryption_metadata`; `crypto/aes_gcm.go` |
| OTA Key Grant | grant_id, release_id, vehicle_id, gateway_id, wrapped key fields, validity/status | keygrantsvc | Gateway 获得封装密钥 | 是 | 可审计 | 高敏感 | `migrations.go`; `ota_key_grants`; `keygrantsvc/service.go` |
| OTA Access Grant | grant_id, release_id/campaign_id, vehicle_id, gateway_id, scopes, validity, status | Cloud API | OTA 授权 | 是 | 可审计/可链上注册 | 是 | `migrations.go`; `ota_access_grants`; `handlers/ota_extra.go` |
| OTA Campaign | campaign_id, release_id, status, strategy, target vehicles | Cloud API | OTA 活动编排 | 是 | 通常不上链/可审计 | 是 | `migrations.go`; `ota_campaigns`; `handlers/ota_extra.go` |
| OTA Install Result | release_id, vehicle_id, gateway_id, install_status, hashes, evidence_id, anchor fields | Gateway/ota worker | 安装结果审计 | 是 | evidence 摘要可上链 | 是 | `apps/gateway-cpp/src/gateway_ota_runtime.cpp`; `apps/cloud-workers-go/internal/ota/store.go` |
| Digital Key Authorization | key_id, subject_id, vehicle_id, gateway_id, scopes, valid_from, valid_until, revoked/status | Cloud API | 数字钥匙授权可信来源 | 是 | 可链上注册/审计 | 是 | `migrations.go`; `digital_key_authorizations`; `handlers/digital_key_authorizations.go` |
| Digital Key Task/Audit | task_id/event fields, decision, evidence | worker | 数字钥匙异步审计 | 是 | evidence 摘要可上链 | 是 | `migrations.go`; `digital_key_tasks`; `cloud-workers-go/internal/digitalkey/worker.go` |
| V2X Candidate | event/message key, supporters, support_count, total_weight, TTL, decision | Worker/Gateway runtime | 候选池阈值确认 | Cloud worker 事件入库；Gateway 本地 JSON | 事件摘要可上链 | 是 | `cloud-workers-go/internal/v2x/policy.go`; `gateway-cpp/src/v2x_policy.cpp` |
| V2X Reputation | `entity_id`, `score`, `event_count`, `consecutive_rejected`, `service_status` | v2x-worker | 声誉权重与服务状态 | 是 | 可治理审计 | 是 | `migrations.go`; `v2x_reputation`; `v2x/worker.go` |
| V2X Event | message/sender fields, reason_code, identity_status, decision | v2x-worker | V2X 事件审计 | 是 | evidence 摘要可上链 | 是 | `migrations.go`; `v2x_events`; `v2x/worker.go` |
| Evidence Event | `evidence_id`, `event_id`, `module`, `event_type`, `event_hash`, `prev_event_hash`, `seq`, `payload`, `anchor_status` | API/Gateway/Workers | 统一证据事件 | 是 | 摘要/批次根上链 | 是 | `migrations.go`; `evidence_events`; `evidence/raw.go` |
| Evidence Batch | `batch_id`, `batch_root`, `merkle_root`, `merkle_levels_json`, `event_count`, `status`, `tx_hash`, `block_number`, retry fields | evidence/anchor worker | 批次摘要和锚定状态 | 是 | batch root / merkle root 上链 | 是 | `migrations.go`; `evidence/worker.go`; `anchor/worker.go` |
| Anchor Transaction | contract_name/address, tx_hash, block_number, block_hash, status, anchor_root | Anchor worker/API | 链上交易回执审计 | 是 | 是 | 是 | `migrations.go`; `chain_anchors`; `evidence_anchors`; `anchor/worker.go` |
| Governance Anchor Outbox | outbox id, payload, worker_id, status, retry fields | Cloud API migrations/outbox | 链写异步化与并发锁 | 是 | 写链队列 | 是 | `migrations.go`; `internal/infrastructure/outbox/*` |
| Trust Event | subject_id, event_type, score/status fields | governance/v2x/digitalkey | 信任事件记录 | 是 | 可链上/审计 | 是 | `migrations.go`; `trust_events`; worker code |
| Ingress Envelope | `envelope_version`, `message_id`, `idempotency_key`, `flow_id`, `request_id`, `correlation_id`, `vehicle_id`, `gateway_id`, `boot_id`, `seq`, `nonce`, `timestamp`, `event_type`, `payload_hash`, `signature`, `key_version`, `policy_version`, `payload` | Gateway/Vehicle -> Ingress | 可信接入协议 | 部分入 stream/DB | 否 | 是 | `apps/vehicle-ingress-go/internal/protocol/protocol.go` |
| Redis Stream: telemetry | `vehicle.telemetry.raw` | Ingress event_type mapping | 遥测原始消息 | Redis；worker 后入库摘要 | 否 | 是 | `protocol.go` |
| Redis Stream: OTA | `vehicle.ota.result` | Ingress event_type mapping | OTA 结果 | Redis/worker 入库 | evidence 摘要可上链 | 是 | `protocol.go`; `cloud-workers-go/internal/ota/worker.go` |
| Redis Stream: V2X | `vehicle.v2x.decision` | Ingress event_type mapping | V2X 决策 | Redis/worker 入库 | evidence 摘要可上链 | 是 | `protocol.go`; `v2x/worker.go` |
| Redis Stream: Digital Key | `vehicle.digital_key.audit` | Ingress event_type mapping | 数字钥匙审计 | Redis/worker 入库 | evidence 摘要可上链 | 是 | `protocol.go`; `digitalkey/worker.go` |
| Redis Stream: Evidence | `vehicle.evidence.raw` | Ingress event_type mapping | evidence 原始事件 | Redis/worker 入库 | 摘要上链 | 是 | `protocol.go`; `evidence/raw.go` |
| Redis Stream: Rejected | `vehicle.ingress.rejected` | Ingress reject path | 拒绝消息审计 | Redis | 否 | 是 | `server.go` |
| Redis Stream: Command Ack | `vehicle.command.ack` | Ingress command ACK | 命令 ACK | Redis/worker | evidence 摘要可上链 | 是 | `protocol.go`; `command/worker.go` |
