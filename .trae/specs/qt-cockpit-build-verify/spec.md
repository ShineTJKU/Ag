# Qt Cockpit Build & Run Verification Spec

## Why
Qt SDK 已安装（路径 `D:\Qt`），需要完成 `apps/qt-cockpit` 的 CMake 配置、编译、启动，并验证其通过 Gateway 与 Vehicle Simulator 的完整安全链路。

## What Changes
- 新增/修复 `scripts/check_qt_environment.ps1` — 自动检测 Qt SDK 路径
- 修复 `apps/qt-cockpit/CMakeLists.txt` — 适配实际 Qt 安装路径
- 可能修复 `apps/qt-cockpit/src/*` — 编译错误修复
- 可能修复 `apps/qt-cockpit/qml/*.qml` — 语法/引用错误修复
- 新增/修复 `scripts/run_qt_cockpit.ps1` — 启动脚本
- **不涉及** Cloud API、Besu、outbox worker、3D 场景、Console Web Vue

## Impact
- Affected specs: 无（新建）
- Affected code: `apps/qt-cockpit/`, `scripts/check_qt_environment.ps1`, `scripts/run_qt_cockpit.ps1`, `docs/qt_cockpit_setup_windows.md`

## ADDED Requirements

### Requirement: Qt SDK Auto-Detection
系统 SHALL 提供 `scripts/check_qt_environment.ps1` 脚本，能自动搜索 `D:\Qt` 和 `C:\Qt` 下的 qmake.exe、qtpaths.exe、cmake.exe、ninja.exe、MinGW g++，输出完整路径。

#### Scenario: Qt installed at D:\Qt
- **WHEN** 执行 `check_qt_environment.ps1`
- **THEN** 脚本输出 qmake/qtpaths/cmake/ninja/g++ 的完整路径和版本号

#### Scenario: Qt not on system PATH
- **WHEN** Qt SDK 安装但未加入系统 PATH
- **THEN** 脚本仍能通过目录扫描找到 Qt 工具

### Requirement: Qt Cockpit CMake Configuration
系统 SHALL 能通过 `cmake -S apps/qt-cockpit -B apps/qt-cockpit/build -G Ninja -DCMAKE_PREFIX_PATH=<Qt路径>` 完成 CMake 配置。

#### Scenario: Qt6 found via CMAKE_PREFIX_PATH
- **WHEN** 设置正确的 `CMAKE_PREFIX_PATH` 指向 Qt6 安装目录
- **THEN** CMake 配置成功，生成 build.ninja

### Requirement: Qt Cockpit Compilation
系统 SHALL 能通过 `cmake --build apps/qt-cockpit/build` 完成编译，生成 `aegisdrive_qt_cockpit.exe`。

#### Scenario: Source files compile without errors
- **WHEN** 所有 QML 和 C++ 源文件语法正确
- **THEN** 编译成功，生成可执行文件

### Requirement: Qt Cockpit Launch Script
系统 SHALL 提供 `scripts/run_qt_cockpit.ps1` 脚本，自动定位 exe、检查 Gateway 8200、检查 Simulator 8400、设置环境变量、启动 Qt Cockpit。

#### Scenario: All dependencies online
- **WHEN** Gateway 8200 和 Simulator 8400 均在线
- **THEN** Qt Cockpit 启动并显示完整 7 面板界面

### Requirement: Vehicle Control Signal Driving
Qt Cockpit SHALL 能通过 VehicleControlPanel 的点击按钮驱动 Vehicle Simulator 物理信号。

#### Scenario: Speed control
- **WHEN** 点击 Speed 40 按钮
- **THEN** `GET /simulator/cockpit/state` 返回 speed=40

#### Scenario: Scenario preset
- **WHEN** 点击 OTA Ready 场景
- **THEN** speed=0, gear=P, battery_soc=80

### Requirement: Security Flow Verification
Qt Cockpit 中的 Digital Key / OTA / V2X 按钮 SHALL 真实调用 Simulator API 并经过 Gateway 判定，不得是静态按钮。

#### Scenario: Digital Key UNLOCK ACTIVE
- **WHEN** 点击 UNLOCK ACTIVE 按钮
- **THEN** Gateway 返回 ALLOW，door_locked 状态变化

#### Scenario: Digital Key UNLOCK REVOKED
- **WHEN** 点击 UNLOCK REVOKED 按钮
- **THEN** Gateway 返回 DENY，door_locked 状态不变

#### Scenario: OTA Missing Package Hash
- **WHEN** 点击 Test Missing Package Hash
- **THEN** Gateway 返回 DENY / MISSING_package_hash

#### Scenario: OTA Moving Vehicle
- **WHEN** 点击 Test Moving Vehicle
- **THEN** Gateway 返回 DENY / VEHICLE_MOVING

#### Scenario: V2X Inject Normal
- **WHEN** 点击 Inject Normal Message
- **THEN** Gateway 返回 CANDIDATE

#### Scenario: V2X Inject Replay
- **WHEN** 点击 Inject Replay Message
- **THEN** Gateway 返回 REJECTED / REPLAY_DETECTED

### Requirement: Security Boundary Enforcement
Qt 代码 SHALL NOT 直接写入安全信号（IsLocked、InstallStatus、InstallProgress、LastDecision、LastReasonCode），仅能读取显示。

#### Scenario: grep for forbidden writes
- **WHEN** 搜索 `writeSignal` 调用
- **THEN** 仅存在物理信号写入（Speed/Gear/Battery/Brake/Steering/IsOpen）

### Requirement: Gateway Cloud Profile
Gateway SHALL 使用 Cloud API profile（`profile_source=CLOUD_API`），不得使用 default_profile 当正式验收。

#### Scenario: Cloud API reachable
- **WHEN** Cloud API 8000 在线
- **THEN** `GET /gateway/profile` 返回 `profile_source: "CLOUD_API"`

## REMOVED Requirements
无
