# AegisDrive 可视化模拟数字驾驶舱 Spec

## Why
当前项目虽已完成 Cloud/Chain/Gateway/Simulator 后端闭环，但缺乏可视化、可点击、可演示的界面。评委无法通过界面按钮驱动车辆信号、观察 Gateway 安全判定过程、浏览 OTA/V2X/Digital Key 三大流程。必须做成一套浏览器可打开的 Console Web Runtime Cockpit。

## What Changes
- **新增** Console Web `RuntimeCockpit.vue` 可视化驾驶舱页面（7 个子面板）
- **新增** Simulator API：`/simulator/cockpit/state`（聚合状态）、`/simulator/scenarios/apply`（场景预设）、`/simulator/events/clear`、`/simulator/state/reset`
- **改造** Console Web 路由，添加驾驶舱入口
- **新增** API 层 `runtimeCockpit.ts` 封装所有 cockpit 相关调用
- **禁止**新增功能、修改 Cloud API 治理状态机、Besu 合约地址、Gateway 安全判定逻辑
- **禁止**在界面中直接写入安全结果（door_locked、OTA status、V2X decision 等）

## Impact
- Affected specs: `gateway-cloud-profile`, `runtime-vendor-verification`
- Affected code: `apps/vehicle-simulator/src/main.py`, `apps/console-web/src/views/runtime/`, `apps/console-web/src/router/`, `apps/console-web/src/api/`

## ADDED Requirements

### Requirement: Console Web Runtime Cockpit 页面
系统 SHALL 提供一个浏览器可打开的 `RuntimeCockpit.vue` 页面，包含 7 个可视化区域。

#### Scenario: 页面可打开
- **WHEN** 用户通过菜单或 URL 访问 Runtime Cockpit
- **THEN** 页面渲染完整的驾驶舱布局（顶部状态条 + 左侧控制台 + 中间流程面板 + 右侧 Gateway 面板 + 底部时间线）

#### Scenario: 页面每 2 秒轮询 cockpit/state
- **WHEN** 页面加载完成
- **THEN** 自动启动定时器轮询 `GET /simulator/cockpit/state`
- **AND** 所有面板根据返回数据刷新显示

### Requirement: Vehicle Control Panel 可点击
系统 SHALL 提供可点击的车辆控制台，包含 Speed/Gear/Battery/Brake/Steering/Door 控制。

#### Scenario: 点击 Speed 40 按钮
- **WHEN** 用户点击 Speed 40 按钮
- **THEN** 调用 `POST /simulator/signals {"Vehicle.Speed": 40}`
- **AND** 界面刷新显示 speed=40
- **AND** Timeline 增加 SIGNAL_UPDATE 事件

#### Scenario: 点击 Gear D 按钮
- **WHEN** 用户点击 D 按钮
- **THEN** 调用 `POST /simulator/signals {"Vehicle.Powertrain.Transmission.CurrentGear": "D"}`
- **AND** 界面刷新显示 gear=D

### Requirement: Scenario Presets 可点击
系统 SHALL 提供 9 个场景预设按钮（OTA_READY, OTA_BLOCKED_MOVING, 等）。

#### Scenario: 点击 OTA_READY
- **WHEN** 用户点击 [OTA Ready] 按钮
- **THEN** 调用 `POST /simulator/scenarios/apply {"scenario": "OTA_READY"}`
- **AND** Vehicle.Speed=0, Gear=P, Battery SOC=80
- **AND** 界面刷新显示新信号值
- **AND** Timeline 增加 SCENARIO_APPLIED 事件

### Requirement: OTA Process Panel 可点击可见
系统 SHALL 提供 OTA 过程面板，含 Load/Start/Rollback/Test 按钮。

#### Scenario: Start OTA Install
- **WHEN** 用户点击 [Start OTA Install]
- **THEN** 调用 Simulator `/simulator/ota/install` → Gateway 判定
- **AND** 面板显示 Gateway decision, reason_code, preconditions, install_status

#### Scenario: Test Moving Vehicle
- **WHEN** 先点 [OTA Blocked: Moving] 场景，再点 [Start OTA Install]
- **THEN** Gateway 返回 DENY VEHICLE_MOVING
- **AND** OTA 面板显示 speed_zero=FAIL

### Requirement: Digital Key Process Panel 可点击可见
系统 SHALL 提供 Digital Key 过程面板，含 ACTIVE/REVOKED/EXPIRED/MISSING 按钮。

#### Scenario: UNLOCK ACTIVE → ALLOW
- **WHEN** 用户点击 [UNLOCK ACTIVE]
- **THEN** 调用 `POST /simulator/digital-key/request` → Gateway ALLOW
- **AND** door_locked 从 true 变为 false
- **AND** Timeline 增加 DIGITAL_KEY_REQUEST + DIGITAL_KEY_DECISION

#### Scenario: UNLOCK REVOKED → DENY
- **WHEN** 用户点击 [UNLOCK REVOKED]
- **THEN** Gateway 返回 DENY AUTH_REVOKED
- **AND** door_locked 不变

### Requirement: V2X Process Panel 可点击可见
系统 SHALL 提供 V2X 过程面板，含 Normal/HighSupport/Replay/Expired/Unknown 按钮。

#### Scenario: Inject Normal Message → CANDIDATE
- **WHEN** 用户点击 [Inject Normal Message]
- **THEN** 调用 `POST /simulator/v2x/message` → Gateway CANDIDATE
- **AND** V2X 面板显示 decision=CANDIDATE, reason_code=THRESHOLD_NOT_MET

### Requirement: Gateway Decision Panel
系统 SHALL 显示 Gateway 当前状态：health, profile_source, binding_status, active_grants_count, last_decision, last_reason_code。

### Requirement: Runtime Timeline
系统 SHALL 在底部显示事件时间线，包含 Refresh/Clear 按钮。

#### Scenario: Clear Events
- **WHEN** 用户点击 [Clear Events]
- **THEN** 调用 `POST /simulator/events/clear`
- **AND** 时间线清空

### Requirement: 写入边界严格执行
系统 SHALL 禁止界面直接写入安全结果信号（door_locked, OTA InstallStatus, V2X decision 等）。

#### Scenario: 界面不直接写 door_locked
- **WHEN** 代码审查 VehicleControlPanel.vue
- **THEN** 不存在对 Vehicle.Body.Doors.*.IsLocked 的 POST /simulator/signals 调用
- **AND** door_locked 变化仅由 Digital Key → Gateway → Simulator 产生

### Requirement: Simulator API 补齐
Simulator SHALL 新增/确认以下端点：`/simulator/cockpit/state`, `/simulator/scenarios/apply`, `/simulator/events/clear`, `/simulator/state/reset`。

### Requirement: npm typecheck + build
系统 SHALL 通过 `npm --prefix apps/console-web run typecheck` 和 `npm run build`。

## MODIFIED Requirements
无。本轮不修改现有需求。

## REMOVED Requirements
无。
