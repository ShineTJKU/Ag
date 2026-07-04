# Checklist

## Gateway 代码改造
- [x] Cloud URL 设置但不可达时返回 DEGRADED（binding_status 不为 ACTIVE）
- [x] default_profile() 仅在 Cloud URL 为空时使用
- [x] Gateway 日志打印实际 profile_source

## Docker 栈
- [x] Cloud API 8000 health 返回 200
- [x] MySQL 中有 gateway 记录 (GW-FLEET-001)
- [x] MySQL 中有 binding 记录 (ACTIVE)
- [x] MySQL 中有 active/revoked/expired grant 记录

## Gateway → Cloud 联动
- [x] Gateway `/gateway/profile` profile_source = "CLOUD_API"
- [x] profile 包含 binding_status (ACTIVE)
- [x] profile 包含 identity_status (ACTIVE)
- [x] profile 包含 active_grants (5 grants: 3 DK + 1 V2X + 1 OTA)

## DEGRADED 行为
- [x] Cloud 停止后 Gateway profile 为 DEGRADED
- [x] Digital Key evaluate 返回 409 PROFILE_NOT_ACTIVE
- [x] Cloud 恢复后 Gateway profile 恢复为 CLOUD_API

## Digital Key Flow（Cloud profile）
- [x] ACTIVE grant → 200 ALLOW DIGITAL_KEY_ALLOWED
- [x] REVOKED grant → 403 DENY AUTH_REVOKED
- [x] EXPIRED grant → 403 DENY AUTH_EXPIRED
- [x] MISSING grant → 403 DENY AUTHORIZATION_NOT_FOUND

## V2X Flow（Cloud profile）
- [x] Normal → CANDIDATE THRESHOLD_NOT_MET
- [x] High support → CONFIRMED V2X_THRESHOLD_CONFIRMED
- [x] Replay → REJECTED REPLAY_DETECTED
- [x] Expired → REJECTED FRESHNESS_CHECK_FAILED
- [x] Unknown → REJECTED SENDER_UNTRUSTED

## OTA Flow（Cloud profile）
- [x] OTA install 经 Gateway 判定（返回 MISSING_package_hash — 需额外参数，非授权问题）

## 最终报告
- [x] 输出 profile_source: CLOUD_API
- [x] 结论：GATEWAY_CLOUD_PROFILE VERIFIED
