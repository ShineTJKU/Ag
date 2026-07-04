# Go Cloud API Phase 3 — Final Backend-Gateway Closure Spec

## Why
Phase 2 已完成 Go Cloud API 真实接管（健康检查、OTA AES-GCM 上传、Key Grant、Docker 部署），但 C++ Gateway 联调、Auth Tag Tamper 负向测试、A/B Slot 验证、Evidence/Anchor 收口、Audit Logs 收口、Secret Scan 尚未执行。Phase 3 必须一次性完成所有 Gateway 联调和最终封板，实现 43 项 GO-FINAL 检查全部 PASS。

## What Changes
- **C++ Gateway 编译并启动**，与 Go Cloud API 联调
- **AES-GCM 真实解密**：Gateway BCrypt 解密 → auth tag 验证 → SHA-256 校验
- **Auth Tag Tamper 负向测试**：篡改 auth_tag → 解密失败 → 不写 slot → 记录 evidence
- **A/B Slot 最终验证**：active slot 不覆盖、inactive slot hash = root bin hash
- **Evidence/Hash Chain/Anchor 收口**：主动触发 OTA install → 生成 evidence → anchor → 真实 tx_hash/block_number
- **Audit Logs 收口**：OTA upload/publish/key_grant/install evidence → operator_audit_logs > 0
- **Secret Scan**：全量扫描日志、报告、DB，确保无 key 泄露
- **Docker 打包更新**：SHA256SUMS + package_manifest
- **6 份最终报告重生成**：统一使用 FINAL-GO-ENCAB-001，结论一致

## Impact
- Affected specs: go-cloud-api-phase2 (已完成，本轮扩展到 Gateway 联调)
- Affected code: C++ Gateway (apps/gateway-cpp), Go handlers (ota, evidence, governance, audit)
- **BREAKING**: Phase 2 报告被 superseded，以 FINAL_BACKEND_GATEWAY_INTEGRATION_CLOSURE_REPORT.md 为准

## ADDED Requirements

### Requirement: C++ Gateway AES-GCM 真实解密
C++ Gateway SHALL 通过 Windows BCrypt API 实现 AES-256-GCM 解密，包括 auth tag 验证和 plaintext SHA-256 校验。

#### Scenario: 成功解密
- **WHEN** C++ Gateway 从 Go Cloud API 获取 manifest、chunks、key grant
- **THEN** BCrypt AES-256-GCM 解密成功，auth tag 验证通过，reassembled hash 等于主目录 1.bin SHA-256

#### Scenario: Auth Tag 篡改失败
- **WHEN** 上传 encrypted OTA 后篡改 manifest 中的 auth_tag
- **THEN** Gateway 报告 AES-GCM auth tag verification FAILED，不写入 inactive slot，latest_install.json 记录失败，evidence 记录失败原因

### Requirement: A/B Slot 最终验证
系统 SHALL 验证 active slot 不被 OTA 覆盖，inactive slot 写入正确固件。

#### Scenario: 正常 OTA 后的 Slot 状态
- **WHEN** C++ Gateway 成功解密并安装 OTA
- **THEN** active slot SHA-256 before/after 一致，inactive slot SHA-256 等于 root bin SHA-256，slot_state.json 正确更新

### Requirement: Evidence/Anchor 收口
Go Cloud API SHALL 在收到 Gateway evidence 上报后，计算 event_hash、维护 prev_event_hash、执行 anchor 到 Besu、获取真实 tx_hash 和 block_number。

#### Scenario: 完整证据链
- **WHEN** Gateway 上报 OTA install evidence
- **THEN** evidence_events 有记录、event_hash 计算正确、verify-chain 返回 valid=true、chain_anchors 有 tx_hash 和 block_number

### Requirement: Audit Logs 收口
Go Cloud API SHALL 在所有关键操作（auth.login, ota.upload.encrypted, ota.publish, ota.key_grant.*, ota.install.evidence.posted, evidence.event.created, evidence.anchor）写入 operator_audit_logs。

### Requirement: Secret Scan 全量扫描
系统 SHALL 扫描 runtime、reports、build、DB 字段、latest_install.json、ota-install.log、docker logs，确保无 key_material_b64、raw_key、key_hex、private_key、JWT、password 明文泄露。

### Requirement: 统一最终报告
6 份报告 SHALL 统一使用 release_id=FINAL-GO-ENCAB-001、同一 root bin hash、同一 evidence_id/tx_hash/block_number，结论一致。

## MODIFIED Requirements
None (all Phase 2 requirements remain, added Gateway integration)

## REMOVED Requirements
None
