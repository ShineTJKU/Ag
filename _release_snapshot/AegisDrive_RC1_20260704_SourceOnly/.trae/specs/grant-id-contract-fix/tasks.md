# Tasks

- [x] Task 1: 确认 Cloud profile 当前 active_grants
  - profile_source=CLOUD_API, binding=ACTIVE, identity=ACTIVE
  - DK: GRANT-DK-KEY-001-cloud (ACTIVE), GRANT-DK-KEY-REVOKED-cloud (REVOKED), GRANT-DK-KEY-EXPIRED-cloud (EXPIRED)
  - V2X: GRANT-V2X-RSU-001-cloud (ACTIVE)
  - OTA: GRANT-OTA-INSTALL-cloud (ACTIVE)

- [x] Task 2: 修复 Qt api_client + QML — Digital Key grant ID
  - `api_client.cpp`: requestUnlock → GRANT-DK-KEY-001-cloud, requestDigitalKey 使用 Cloud grant ID
  - `DigitalKeyProcessPanel.qml`: keyId 默认值 → GRANT-DK-KEY-001-cloud

- [x] Task 3: 修复 Qt api_client + QML — V2X sender ID
  - `api_client.cpp`: injectV2x → GRANT-V2X-RSU-001-cloud, Unknown → GRANT-V2X-RSU-UNKNOWN-cloud
  - `V2XProcessPanel.qml`: senderId 默认值 → GRANT-V2X-RSU-001-cloud

- [x] Task 4: 修复 Qt api_client + QML — OTA 完整请求
  - `api_client.cpp`: installOtaFull 新增 grant_id/vehicle_id/gateway_id/publisher_id/package_size/chunk_hash
  - OTA URL 从 Simulator 改为 Gateway (`/gateway/ota/install`)
  - `api_client.hpp`: 签名更新
  - `OtaProcessPanel.qml`: 新增 grantId/vehicleId/gatewayId/publisherId/packageSize 字段

- [x] Task 5: 修复 Simulator runtime — grant ID 对齐
  - `gateway_client.py`: 修复 _post 方法，解析 Gateway 错误响应体以获取正确的 reason_code
  - 其他 runtime 文件无需改动（forward 方式无需 ID 匹配）

- [x] Task 6: 确认 Gateway grant matcher
  - `find_grant(profile, "DIGITAL_KEY", key_id)` — key_id 精确匹配
  - `find_grant(profile, "V2X_SENDER", sender_id)` — sender_id 精确匹配
  - `find_grant(profile, "OTA_INSTALL")` — 找到任意未吊销/未过期的 OTA grant
  - grant_usable 检查：status==ACTIVE, !revoked, chain_confirmed, !expired

- [x] Task 7: Qt 重新构建
  - 修复 QVariantMap brace-initializer 限制 (改为逐字段赋值)
  - cmake --build → SUCCESS, aegisdrive_qt_cockpit.exe 已生成

- [x] Task 8: 创建自动化验收脚本 test_grant_id_contract_flow.ps1
  - 15 步自动化测试：profile → DK×4 → V2X×5 → OTA×4 → cockpit/state
  - 每步校验 decision 和 reason_code

- [x] Task 9: 安全边界 grep 验证
  - writeSignal: 仅 Speed/Gear/Battery/Brake/Steering/IsOpen
  - IsLocked/InstallStatus/LastDecision: 仅注释，零写入

- [x] Task 10: 最终报告 — 见下方
