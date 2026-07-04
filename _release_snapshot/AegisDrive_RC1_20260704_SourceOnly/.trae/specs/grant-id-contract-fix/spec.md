# Grant ID Contract Fix Spec

## Why
Cloud profile 中 grant 使用正式 ID（`GRANT-DK-KEY-001-cloud` 等），但 Qt/Simulator 仍使用简写 ID（`KEY-001` 等），导致 Gateway Cloud profile 匹配失败，DK/OTA/V2X 安全流程全线阻塞。

## What Changes
- Qt QML 按钮 payload: `key_id`/`sender_id` 改为 Cloud 正式 grant ID
- `api_client.cpp`: 更新 DigitalKey/V2X/OTA 请求参数为完整 Cloud ID
- Simulator runtime: digital_key/v2x/ota endpoint 校验与 Gateway 的 grant 匹配
- Gateway: 确认 grant matcher 能基于 Cloud grant ID 正确匹配（可能需要 alias map）
- 新增 `scripts/test_grant_id_contract_flow.ps1` 自动化验收脚本
- Qt 重新构建

## Impact
- Affected specs: `qt-cockpit-build-verify`, `gateway-cloud-profile`
- Affected code: 
  - `apps/qt-cockpit/qml/DigitalKeyProcessPanel.qml`
  - `apps/qt-cockpit/qml/V2XProcessPanel.qml`
  - `apps/qt-cockpit/qml/OtaProcessPanel.qml`
  - `apps/qt-cockpit/src/api_client.cpp`
  - `apps/vehicle-simulator/src/digital_key_runtime.py`
  - `apps/vehicle-simulator/src/v2x_runtime.py`
  - `apps/vehicle-simulator/src/ota_runtime.py`
  - `apps/gateway-cpp/src/gateway_api_routes.cpp`

## ADDED Requirements

### Requirement: Unified Grant ID for Digital Key
Qt DigitalKeyProcessPanel 和 api_client 发出的 `key_id` SHALL 使用 Cloud grant 正式 ID。

#### Scenario: ACTIVE grant match
- **WHEN** Qt 发送 `key_id=GRANT-DK-KEY-001-cloud`
- **THEN** Gateway 返回 ALLOW/DIGITAL_KEY_ALLOWED，door_locked 状态变化

#### Scenario: REVOKED grant match
- **WHEN** Qt 发送 `key_id=GRANT-DK-KEY-REVOKED-cloud`
- **THEN** Gateway 返回 DENY/AUTH_REVOKED

#### Scenario: EXPIRED grant match
- **WHEN** Qt 发送 `key_id=GRANT-DK-KEY-EXPIRED-cloud`
- **THEN** Gateway 返回 DENY/AUTH_EXPIRED

#### Scenario: MISSING grant match
- **WHEN** Qt 发送 `key_id=GRANT-DK-KEY-MISSING-cloud`
- **THEN** Gateway 返回 DENY/AUTHORIZATION_NOT_FOUND

### Requirement: Unified Grant ID for V2X
Qt V2XProcessPanel 和 api_client 发出的 `sender_id` SHALL 使用 Cloud grant 正式 ID。

#### Scenario: Normal message → CANDIDATE
- **WHEN** `sender_id=GRANT-V2X-RSU-001-cloud, support_count=1, threshold=2`
- **THEN** Gateway 返回 CANDIDATE/THRESHOLD_NOT_MET

#### Scenario: High support → CONFIRMED
- **WHEN** `sender_id=GRANT-V2X-RSU-001-cloud, support_count=3, threshold=2`
- **THEN** Gateway 返回 CONFIRMED/V2X_THRESHOLD_CONFIRMED

#### Scenario: Replay → REJECTED
- **WHEN** 使用已用过的 nonce
- **THEN** Gateway 返回 REJECTED/REPLAY_DETECTED

#### Scenario: Expired → REJECTED
- **WHEN** timestamp 超出 freshness_seconds
- **THEN** Gateway 返回 REJECTED/FRESHNESS_CHECK_FAILED

#### Scenario: Unknown sender → REJECTED
- **WHEN** `sender_id=GRANT-V2X-RSU-UNKNOWN-cloud`
- **THEN** Gateway 返回 REJECTED/SENDER_UNTRUSTED

### Requirement: Unified OTA Full Request
Qt OtaProcessPanel 和 api_client 发出的 OTA 请求 SHALL 包含完整参数字段并匹配 Cloud OTA grant。

#### Scenario: Full valid OTA → INSTALL_SUCCESS
- **WHEN** 发送完整 OTA 请求含 `grant_id=GRANT-OTA-INSTALL-cloud`
- **THEN** install_status=INSTALL_SUCCESS, current_version=1.1.0, partition switched

#### Scenario: Missing package_hash → DENY
- **WHEN** `package_hash=""`
- **THEN** Gateway 返回 DENY/MISSING_package_hash

#### Scenario: Moving vehicle → DENY
- **WHEN** speed > 0
- **THEN** Gateway 返回 DENY/VEHICLE_MOVING

#### Scenario: Low battery → DENY
- **WHEN** battery_soc < 30
- **THEN** Gateway 返回 DENY/BATTERY_SOC_TOO_LOW

### Requirement: Automated Contract Test Script
系统 SHALL 提供 `scripts/test_grant_id_contract_flow.ps1`，自动执行完整 grant ID 合约验证流程并逐步校验字段。

### Requirement: Security Boundary Preservation
修复过程中 SHALL NOT 打破安全边界：Qt 仅写物理信号，安全结果仍由 Gateway 返回。

## REMOVED Requirements
无
