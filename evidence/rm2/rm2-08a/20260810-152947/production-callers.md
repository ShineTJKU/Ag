# RM2-08A — lease 签发生产链（production-callers.md）

## 入口
POST /api/v1/digital-key/offline-lease/issue  (ops，受 API 鉴权保护)

## 调用链
1. IssueOfflineDKLease (apps/cloud-api-go/internal/http/handlers/digital_key_offline_lease.go)
   - 路由注册: apps/cloud-api-go/internal/http/router.go
     .Post("/digital-key/offline-lease/issue", h.IssueOfflineDKLease) （位于 ops 受保护区，与
     digital-key/authorizations 路由并列）
2. 校验与签发（全部落在 cloud-api-go，同一 repo 的 handler 直接持 h.DB）：
   - authority_checkpoint_id 非空（空 -> 403 CHECKPOINT_REQUIRED）
   - offlineCheckpointValid() 查 key_state_checkpoints（RM2-02 §11 表，checkpoint_id BINARY(32)，
     UNHEX(?) 匹配），要求 status IN (FINALIZED, VERIFIED) —— B3 门禁
   - binding_digest 缺失时按
     sha256("AEGIS-OFFLINE-DK-LEASE\\n" + device_id + "\\n" + vehicle_id + "\\n" + gateway_id + "\\n" + checkpoint_hex)
     确定性计算（离线 verifier 可重算）
   - INSERT INTO offline_dk_leases ... status='ACTIVE', use_slot_counter=0
3. 落库表: offline_dk_leases（up90），authority_checkpoint_id 存 UNHEX(hex) 即 BINARY(32)

## 消费方（08B-H 接入点，本卡不实现）
- 08B Go ReferenceOfflineGateway: 读取 lease 绑定字段 + checkpoint 重验
- 08C C++ Gateway Offline DK Verifier: 断网本地校验（不经 Cloud API/DB/链）
- 08D 本地 anti-replay / slot consumption：offline_dk_use_slots UNIQUE(lease,seq)/UNIQUE(lease,counter)
- 08E DeviceReceipt/GatewayReceipt: use_slots.device_receipt/gateway_receipt
- 08F Reconnect Reconciliation
- 08H 全链路 E2E + Settlement

## 鉴权与密钥
- 本接口为 ops 管理端点，受现有 API 认证保护（与 digital-key/authorizations 一致，admin JWT）。
- 不签发签名 lease（签名/Signing 是 08B Gateway 验签依赖，card scope 外）。