# TASK-10 DK Status Truth（ACCEPTANCE）

## VERDICT: PASS（TestDigitalKeyStatusUsesDKTruth_RealDB）

## 变更
- runtime.go DigitalKeyStatus：
  - 删除 ota_key_grants 来源（OTA 真值 ≠ DK 状态）
  - grants ← digital_key_grants（grant_id/request_id/vehicle/gateway/status/valid_from/until/revoked_at/revoke_reason/evidence_id/anchor_status）
  - 新增 leases ← offline_dk_leases
  - summary: revoked 按 status='REVOKED' 或 revoked_at 非空；expired 按 valid_until

## 验收
- seed 真实 digital_key_grants → 响应含 dkg-t10
- seed ota_key_grants → 响应**不含** otakg-t10（不再寄生）
