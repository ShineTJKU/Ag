# Runtime Vendor Flow Verification Spec

## Why
`open-source-vendor-import` 完成了 vendor subset 文件创建和静态代码集成（import、grep 证明），但未进行真实运行时验收。VSS JSON 是否真的被 signal_bus.py 加载、未知信号是否被拒绝、OTA install 是否实际调用 automotive_ota_vendor wrapper、Digital Key/OTA/V2X flow 脚本是否真实通过——这些都需要启动 Vehicle Simulator 进行运行时验证。同时 Qt SDK 缺失状态必须如实报告，不允许伪造 build PASS。

## What Changes
- 启动 Vehicle Simulator 进行运行时验收（非静态 grep）
- 验证 VSS JSON 真实加载：/simulator/state 信号来自 VSS JSON
- 验证未定义 VSS 信号写入被拒绝（HTTP 400）
- 验证 OTA install 实际调用 automotive_ota_vendor wrapper（日志/行为证据）
- 运行完整 Digital Key / OTA / V2X flow 脚本
- Qt build 如实标记 BLOCKED（若 SDK 缺失）
- 执行 `scripts/export_source_snapshot.ps1` 生成源码快照
- **禁止新增功能、禁止修改 Cloud/Chain/Governance**

## Impact
- Affected specs: `open-source-vendor-import` (verification closure)
- Affected code: 仅运行和验证，不修改代码

## ADDED Requirements

### Requirement: VSS JSON Runtime Loading
系统 SHALL 在 Vehicle Simulator 启动后通过 /simulator/state 证明 VSS JSON 信号定义已被实际加载。

#### Scenario: VSS signals from JSON on state endpoint
- **WHEN** 调用 `GET /simulator/state`
- **THEN** 返回的 signals 字段包含 VSS subset 定义的 25 个信号
- **AND** 信号默认值来自 aegisdrive_vss_signals.json

### Requirement: Undefined VSS Signal Rejection
系统 SHALL 拒绝写入 VSS subset 中不存在的信号路径。

#### Scenario: Write undefined signal
- **WHEN** `POST /simulator/signals` 写入 `{"Vehicle.Fake.Signal": 123}`
- **THEN** 返回 HTTP 400
- **AND** body 包含 `"success": false`
- **AND** failure_reason 包含 `"undefined VSS signal path"`

### Requirement: OTA Install Calls Vendor Wrapper
系统 SHALL 在 OTA install 请求处理中实际调用 automotive_ota_vendor wrapper。

#### Scenario: OTA install with valid Gateway decision
- **WHEN** `POST /simulator/ota/install` 传入 `{"gateway_decision": "ALLOW", ...}`
- **THEN** ota_runtime.py 中 AegisOtaPartitionModel、AegisOtaHashVerifier、AegisOtaInstallStateMachine 被实际调用
- **AND** runtime events 记录 OTA_INSTALL 事件

### Requirement: Flow Scripts Pass
系统 SHALL 通过 PowerShell flow 脚本的运行时验证。

#### Scenario: Vehicle simulator flow
- **WHEN** 运行 `scripts/test_vehicle_simulator_flow.ps1`
- **THEN** 所有断言通过（health、state、VSS signal readable/writable）

#### Scenario: Digital Key flow
- **WHEN** 运行 `scripts/test_digital_key_flow.ps1`
- **THEN** 通过或如实报告失败原因

### Requirement: Source Snapshot
系统 SHALL 生成源码快照防止 Git 损坏导致改动丢失。

#### Scenario: Snapshot export
- **WHEN** 执行 `scripts/export_source_snapshot.ps1`
- **THEN** 生成 `AegisDrive_source_snapshot_YYYYMMDD_HHMMSS.zip`
- **AND** 排除 node_modules/dist/build/__pycache__/.git/Docker volumes/*.log

### Requirement: Qt Build Status Truthful Report
系统 SHALL 如实报告 Qt Cockpit build 状态，不允许伪造 PASS。

#### Scenario: Qt SDK not available
- **WHEN** `qmake --version` 或 `cmake` 找不到 Qt 包
- **THEN** 标记为 **BLOCKED: Qt SDK not installed**
- **AND** 不可写 PASS 或"基本通过"
