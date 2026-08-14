# CPDL-0 边界契约（E1，设计交付）

## CPDL 做
Resolve / Normalize / Aggregate / Project / Trace / Authorize facade

## CPDL 不做（权威不动）
- 重新做 KERI（kel_* 唯一权威，E1 已验收）
- 重新做 DK 授权（digital_key_grants/authorizations/requests）
- 重新做 Evidence（evidence_events 链，TASK-07/08 已归一）
- 重新做 Settlement（settlement_record + up79 硬锚）
- 重新做 Besu（合约 15 部署 RM2-DEPLOY15）

## 每个产品字段必须携带
authority（AUTHORITATIVE / DERIVED_READ_MODEL / AGGREGATED / CONFIG_METADATA / UNKNOWN）
origin（FILE:TABLE:COLUMN 或权威 API）
freshness（LIVE / CURRENT / DELAYED / STALE / UNKNOWN）

## Error 契约（不许猜）
后端没数据 → UNKNOWN / UNAVAILABLE / STALE（绝不 CPDL 编造正常状态）
