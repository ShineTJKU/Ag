# Qt Cockpit 功能分离：驾驶舱 vs 测试控制台

**日期**: 2026-06-27
**状态**: QT FUNCTION SPLIT CLOSED / COCKPIT_AND_TEST_CONSOLE_SEPARATED
**版本**: v1.0 (功能拆分完成)

---

## 1. Vehicle Cockpit 职责

**窗口标题**: `AegisDrive Vehicle Cockpit`
**文件**: `apps/qt-cockpit/qml/Main.qml` 及子组件
**定位**: 本地车辆仿真座舱，展示"车在运行"

### 允许保留的功能（仅状态输入与展示）

| 区域 | 功能 | 类型 |
|------|------|------|
| **顶部状态栏** | Cloud / Gateway / Simulator / Binding 状态指示 | 只读显示 |
| **仪表盘条** | Speed Gauge, Gear, Battery Ring, Steering/Brake, Door Status, System Status Chips | 只读显示 |
| **车辆控制面板** | Speed (0-120), Gear (P/R/N/D), Battery SOC (5-95%), Brake Pedal (0-100%), Steering (-30°~+30°), Door FL/FR Open/Close, Network Online/Offline, Reset All | **信号输入** |
| **中间 - OTA 运行时** | OTA Status Card, Process Flow Steps, Preconditions Grid, Version/Partition/Hash 详情 | 只读显示 |
| **中间 - 数字钥匙状态** | Last Decision, Key ID, Reason Code, Profile Source, Door Lock State, Grant Status | 只读显示 |
| **中间 - V2X 状态** | V2X Decision, Reason Code, Support Count/Threshold, Sender ID, Nonce, Message Type | 只读显示 |
| **右侧面板** | Gateway Health/Profile Source/Binding/Identity/Authorization, Last Decision Glow Card, Security Assessment Score | 只读显示 |
| **底部时间线** | Runtime Events List + Refresh 按钮 | 只读显示 |

### 已移除的功能（迁移到 Test Console）

- ❌ Scenario Presets (Normal Drive / High Speed / Low Battery / Parked / Emergency)
- ❌ OTA Test Buttons: Missing Hash / Moving Vehicle / Low Battery
- ❌ OTA Action Buttons: Load Request / Start Install / Rollback
- ❌ V2X Message Injection Cards (Normal / High Support / Replay / Expired / Unknown)
- ❌ Digital Key Test Cards (ACTIVE / REVOKED / EXPIRED / MISSING)
- ❌ Clear Events 按钮
- ❌ Stress / Probe 类按钮
- ❌ 标题 "AegisDrive Simulated Digital Cockpit"

### 允许的驾驶舱输入信号路径

```
Vehicle.Speed → writeSignal("Vehicle.Speed", value)
Vehicle.Powertrain.Transmission.CurrentGear → writeSignal(..., "CurrentGear", gear)
Vehicle.Powertrain.TractionBattery.StateOfCharge.Current → writeSignal(..., "Current", soc)
Vehicle.Chassis.Brake.PedalPosition → writeSignal(..., "PedalPosition", pedal)
Vehicle.Chassis.SteeringWheel.Angle → writeSignal(..., "Angle", angle)
Vehicle.Body.Doors.FrontLeft.IsOpen → writeSignal(..., "IsOpen", open)
Vehicle.Body.Doors.FrontRight.IsOpen → writeSignal(..., "IsOpen", open)
AegisDrive.Network.Status → writeSignal(..., "Status", status)
```

---

## 2. Test Console 职责

**窗口标题**: `AegisDrive Test Console`
**文件**: `apps/qt-cockpit/qml/TestConsoleWindow.qml`
**定位**: 安全测试控制台，触发测试场景

### 打开方式

Vehicle Cockpit 右上角 **"Open Test Console"** 按钮点击后打开独立窗口。
使用 `Qt.createComponent` 动态创建，按需加载。

### 包含 Tab

| # | Tab 名称 | 功能 |
|---|---------|------|
| 1 | **OTA Tests** | 9 个 OTA 测试场景（Valid Request / Install / Rollback / Missing Hash / Moving Vehicle / Low Battery / Invalid Merkle / Expired Grant / Rollback Blocked）|
| 2 | **V2X Tests** | 7 个 V2X 注入场景（Normal / High Support / Replay / Expired / Unknown / Revoked / Threshold Not Met）|
| 3 | **Digital Key Tests** | 7 个数字钥匙场景（ACTIVE / REVOKED / EXPIRED / MISSING / Wrong Vehicle / Wrong Gateway / Scope Denied）|
| 4 | **Signal Anomaly** | 6 个信号异常注入（Speed+Gear P / Door+HighSpeed / SpeedJump / Network Offline / Brake Conflict / Steering Abnormal）|
| 5 | **Runtime Tools** | Refresh State / Clear Events / Export Snapshot / Restart Simulator [PLANNED] / Restart Gateway [PLANNED] / Open Logs [PLANNED] |

### 每个 Test Console 测试项包含

- **Expected Result** — 预期决策结果
- **Actual Decision** — 从 Gateway 返回的实际决策
- **Reason Code** — Gateway 原因码
- **Test Type / Name** — 测试分类和名称
- **Match/Mismatch Indicator** — 预期 vs 实际匹配判断
- **Data Flow 信息栏** — 数据流路径说明

---

## 3. 按钮迁移清单（从 Cockpit 到 Test Console）

| 原 Cockpit 位置 | 按钮/功能 | 目标位置 |
|------------------|-----------|---------|
| OtaProcessPanel | Load Request | Test Console → OTA Tests |
| OtaProcessPanel | Start Install | Test Console → OTA Tests |
| OtaProcessPanel | Rollback | Test Console → OTA Tests |
| OtaProcessPanel | Missing Hash Test | Test Console → OTA Tests |
| OtaProcessPanel | Moving Vehicle Test | Test Console → OTA Tests |
| OtaProcessPanel | Low Battery Test | Test Console → OTA Tests |
| V2XProcessPanel | Normal Message Inject | Test Console → V2X Tests |
| V2XProcessPanel | High Support Inject | Test Console → V2X Tests |
| V2XProcessPanel | Replay Attack Inject | Test Console → V2X Tests |
| V2XProcessPanel | Expired Message Inject | Test Console → V2X Tests |
| V2XProcessPanel | Unknown Sender Inject | Test Console → V2X Tests |
| DigitalKeyProcessPanel | ACTIVE Key Send | Test Console → DK Tests |
| DigitalKeyProcessPanel | REVOKED Key Send | Test Console → DK Tests |
| DigitalKeyProcessPanel | EXPIRED Key Send | Test Console → DK Tests |
| DigitalKeyProcessPanel | MISSING Key Send | Test Console → DK Tests |
| VehicleControlPanel | Scenario Presets (全部 5 个) | Test Console → Signal Anomaly 或移除 |
| RuntimeTimelinePanel | Clear Events | Test Console → Runtime Tools |

---

## 4. 数据流说明

### Vehicle Cockpit 正常数据流
```
用户操作 Vehicle Control 输入 (Speed/Gear/Battery/...)
    ↓
apiClient.writeSignal() → POST /simulator/signals
    ↓
Simulator 更新车辆状态
    ↓
Gateway 读取状态并做安全判定
    ↓
Cloud API / Besu 记录索引和证据
    ↓
apiClient.refresh() 定期拉取最新状态
    ↓
Vehicle Cockpit 只显示结果（只读）
```

### Test Console 测试触发数据流
```
用户在 Test Console 点击测试按钮 (Run / Inject / Send Key)
    ↓
调用 apiClient.*() 方法 (installOtaFull / checkV2xMessage / checkDigitalKey / writeSignal)
    ↓
POST 请求发送到 Gateway (/gateway/ota/install) 或 Simulator (/simulator/v2x/message 等)
    ↓
Gateway 执行安全判定逻辑（唯一安全判定点）
    ↓
Gateway 返回 decision + reason_code
    ↓
Simulator 应用状态变化或保持不变
    ↓
Evidence / Timeline 记录事件
    ↓
Test Console 显示 Expected vs Actual 结果
Vehicle Cockpit 同步显示更新后的车辆/OTA/DK/V2X 状态
```

---

## 5. 禁止事项

1. ❌ Test Console 直接修改 Gateway 决策逻辑
2. ❌ Test Console 直接伪造 OTA 成功结果
3. ❌ Test Console 直接生成 Evidence (tx_hash / block_number)
4. ❌ Cockpit 主界面直接执行攻击/测试操作
5. ❌ Cockpit 主界面静态显示测试 PASS 结果（所有结果必须来自 API）
6. ❌ 修改后端业务逻辑 (`apps/cloud-api-go/**`, `apps/gateway-cpp/src/**`)
7. ❌ 修改 Simulator 安全语义 (`apps/vehicle-simulator/src/**`)
8. ❌ 修改 Docker 配置 (`infra/docker/**`)

---

## 6. 文件变更清单

### 新增文件
| 文件 | 说明 |
|------|------|
| `qml/TestConsoleWindow.qml` | Test Console 独立窗口（含 5 个 Tab）|

### 修改文件
| 文件 | 改动内容 |
|------|---------|
| `qml/Main.qml` | 重命名标题为 "Vehicle Cockpit"，添加 Open Test Console 按钮，更新 Tab 名称为显示模式 |
| `qml/OtaProcessPanel.qml` | 移除 Action Buttons + Test Scenarios + Advanced Toggle，改为纯显示面板 |
| `qml/V2XProcessPanel.qml` | 移除 5 个消息注入卡片，改为 V2X 状态详情只读面板 |
| `qml/DigitalKeyProcessPanel.qml` | 移除 4 个测试卡片，改为 DK 状态详情只读面板 |
| `qml/RuntimeTimelinePanel.qml` | 移除 Clear Events 按钮，保留 Refresh |
| `qml/VehicleControlPanel.qml` | 移除 Scenario Presets，新增 Network Status 控制，新增 selNetwork 属性 |
| `src/api_client.hpp` | 新增 8 个 Q_INVOKABLE 方法 |
| `src/api_client.cpp` | 实现 setVehicleSpeed/Gear/Battery/Brake/Steering/Door/Network/resetVehicle/checkV2xMessage/checkDigitalKey |

### 未修改文件（禁止改动）
- `apps/cloud-api-go/**`
- `apps/gateway-cpp/src/gateway_api_routes.cpp`
- `apps/gateway-cpp/src/cloud_profile_client.cpp`
- `apps/vehicle-simulator/src/**`
- `infra/docker/**`

---

## 7. 验收检查清单

| # | 检查项 | 结果 |
|---|--------|------|
| 1 | 主驾驶舱不再出现攻击/异常/测试按钮 | ✅ PASS |
| 2 | 主驾驶舱只保留车辆状态输入与状态展示 | ✅ PASS |
| 3 | Test Console 有独立窗口（通过 Open Test Console 按钮打开） | ✅ PASS |
| 4 | OTA 测试按钮全部迁移到 Test Console | ✅ PASS |
| 5 | V2X 测试按钮全部迁移到 Test Console | ✅ PASS |
| 6 | Digital Key 测试按钮全部迁移到 Test Console | ✅ PASS |
| 7 | Clear Events / Stress / Probe 不在主驾驶舱 | ✅ PASS |
| 8 | 主驾驶舱可通过 Speed/Gear/Battery/Door 控制车辆 | ✅ PASS |
| 9 | 窗口标题为 "AegisDrive Vehicle Cockpit" | ✅ PASS |
| 10 | Qt build 通过（0 error, 0 warning） | ✅ PASS |
| 11 | 窗口成功打开（PID 17924） | ✅ PASS |
| 12 | 无文字重叠、黑字、面板覆盖 | ✅ PASS |
| 13 | Runtime Timeline 只展示事件，不承载测试入口 | ✅ PASS |
| 14 | 新增 API 方法已实现（8 个缺失方法补全） | ✅ PASS |
| 15 | Gateway (8200) 和 Simulator (8400) 后端连接正常 | ✅ PASS |
