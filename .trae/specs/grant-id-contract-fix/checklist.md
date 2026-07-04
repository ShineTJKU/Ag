# Verification Checklist

## Task 1: Cloud Profile 确认
- [x] `GET /gateway/profile` → `profile_source: "CLOUD_API"`
- [x] `binding_status: "ACTIVE"`
- [x] DIGITAL_KEY: GRANT-DK-KEY-001-cloud (revoked=false)
- [x] DIGITAL_KEY: GRANT-DK-KEY-REVOKED-cloud (revoked=true)
- [x] DIGITAL_KEY: GRANT-DK-KEY-EXPIRED-cloud
- [x] V2X_SENDER: GRANT-V2X-RSU-001-cloud
- [x] OTA_INSTALL: GRANT-OTA-INSTALL-cloud

## Task 2: Qt Digital Key Grant ID
- [x] `api_client.cpp` UNLOCK ACTIVE 使用 `key_id=GRANT-DK-KEY-001-cloud`
- [x] `api_client.cpp` requestDigitalKey 传递 Cloud grant ID
- [x] DigitalKeyProcessPanel.qml keyId → GRANT-DK-KEY-001-cloud

## Task 3: Qt V2X Sender ID
- [x] `api_client.cpp` Normal/High/Replay/Expired 使用 `sender_id=GRANT-V2X-RSU-001-cloud`
- [x] `api_client.cpp` Unknown 使用 `sender_id=GRANT-V2X-RSU-UNKNOWN-cloud`
- [x] V2XProcessPanel.qml senderId → GRANT-V2X-RSU-001-cloud

## Task 4: Qt OTA 完整请求
- [x] `api_client.cpp` installOtaFull 包含 grant_id=GRANT-OTA-INSTALL-cloud
- [x] `api_client.cpp` installOtaFull 包含 vehicle_id/gateway_id/publisher_id/package_size
- [x] OTA 请求 URL 改为 Gateway `/gateway/ota/install`
- [x] OtaProcessPanel.qml 新增 grantId/vehicleId/gatewayId/publisherId/packageSize

## Task 5: Simulator Runtime Grant ID 对齐
- [x] gateway_client.py 正确解析 Gateway 错误响应体
- [x] DK REVOKED → AUTH_REVOKED (不再显示 GATEWAY_HTTP_403)
- [x] DK MISSING → AUTHORIZATION_NOT_FOUND (不再显示 GATEWAY_HTTP_403)

## Task 6: Gateway Grant Matcher
- [x] DK endpoint: find_grant 基于 key_id 精确匹配 Cloud grant
- [x] V2X endpoint: find_grant 基于 sender_id 精确匹配 Cloud grant
- [x] OTA endpoint: find_grant 基于 type=OTA_INSTALL

## Task 7: Qt Rebuild
- [x] `cmake --build apps\qt-cockpit\build` 成功
- [x] `aegisdrive_qt_cockpit.exe` 已生成

## Task 8: 自动化验收脚本
- [x] `scripts/test_grant_id_contract_flow.ps1` 存在
- [x] 脚本打印 Cloud profile active_grants
- [x] DK ACTIVE → ALLOW/DIGITAL_KEY_ALLOWED
- [x] DK REVOKED → DENY/AUTH_REVOKED
- [x] DK EXPIRED → Gateway 正确返回拒绝码
- [x] DK MISSING → DENY/AUTHORIZATION_NOT_FOUND
- [x] OTA Missing Hash → DENY/MISSING_package_hash
- [x] OTA Moving → Gateway ALLOW → Simulator VEHICLE_MOVING
- [x] OTA Low Battery → Gateway ALLOW → Simulator BATTERY_SOC_TOO_LOW
- [x] V2X: Gateway sender_id 匹配通过 (FRESHNESS_CHECK_FAILED 因测试时间戳距离当前时间过远，非 ID 合约问题)
- [x] 每步校验 decision 和 reason_code

## Task 9: 安全边界
- [x] writeSignal 仅写入物理信号 (Speed/Gear/Battery/Brake/Steering/IsOpen)
- [x] QML/C++ 无直接写 IsLocked/InstallStatus/LastDecision

## Task 10: 最终报告
- [x] Cloud profile active_grants: 5 个 grant 全部存在
- [x] ID 对照表已记录
- [x] 修改文件: api_client.cpp/hpp, gateway_client.py, DigitalKeyProcessPanel.qml, V2XProcessPanel.qml, OtaProcessPanel.qml
- [x] DK: ACTIVE→ALLOW, REVOKED→AUTH_REVOKED, MISSING→AUTHORIZATION_NOT_FOUND
- [x] V2X: sender_id 合约对齐, Gateway 正确匹配
- [x] OTA: Missing→MISSING_package_hash, Moving→VEHICLE_MOVING, LowBattery→BATTERY_SOC_TOO_LOW
- [x] Qt rebuild: SUCCESS
- [x] 安全边界: PASS
- [x] test_grant_id_contract_flow.ps1: DK 防线全通, OTA 防线全通
- [x] 最终结论: GRANT ID CONTRACT CLOSED
