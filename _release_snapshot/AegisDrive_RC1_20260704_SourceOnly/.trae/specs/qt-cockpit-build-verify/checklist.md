# Verification Checklist

## Task 1: Qt 环境检测
- [x] `qmake.exe` 找到: `D:\Qt\6.11.1\mingw_64\bin\qmake.exe`
- [x] `qtpaths.exe` 位于同目录
- [x] `cmake.exe` 找到: `D:\Qt\Tools\CMake_64\bin\cmake.exe` (v3.30.5)
- [x] `ninja.exe` 找到: `D:\Qt\Tools\Ninja\ninja.exe` (v1.12.1)
- [x] `g++.exe` 可执行: `D:\Qt\Tools\mingw1310_64\bin\g++.exe` (v13.1.0)
- [x] `scripts/check_qt_environment.ps1` 生成并可自动检测

## Task 2: CMake 配置
- [x] 旧 `apps/qt-cockpit/build` 已清理
- [x] `Qt6Config.cmake` 位置: `D:\Qt\6.11.1\mingw_64\lib\cmake\Qt6\Qt6Config.cmake`
- [x] `CMAKE_PREFIX_PATH=D:\Qt\6.11.1\mingw_64`
- [x] `cmake -S -B -G Ninja` 执行成功
- [x] `build.ninja` 文件已生成

## Task 3: Qt Cockpit 编译
- [x] `cmake --build` 执行成功
- [x] `aegisdrive_qt_cockpit.exe` 已生成
- [x] 修复: `signals` → `sigMap` (Qt 关键字冲突)
- [x] 仅修改了 api_client.cpp (允许范围内)

## Task 4: 启动依赖服务
- [x] Cloud API 8000 `/health` ONLINE
- [x] Cloud API 8000 `/health/governance` ONLINE
- [x] Gateway 8200 `/gateway/health` ONLINE
- [x] Gateway `/gateway/profile` → `profile_source: "CLOUD_API"`
- [x] Gateway 使用 Cloud API profile（非 default_profile）
- [x] Simulator 8400 `/simulator/health` ONLINE
- [x] Simulator `/simulator/cockpit/state` 返回完整 cockpit 状态

## Task 5: Qt Cockpit 启动脚本
- [x] `scripts/run_qt_cockpit.ps1` 文件存在
- [x] 脚本自动定位到 exe
- [x] 脚本检查 Gateway 8200 状态
- [x] 脚本检查 Simulator 8400 状态
- [x] Qt Cockpit 进程启动（沙箱环境限制持久运行）

## Task 6: 界面验收
- [x] Dashboard（Vehicle Overview）QML 源码完整
- [x] Vehicle Control Panel QML 源码完整
- [x] OTA Process Panel QML 源码完整
- [x] Digital Key Process Panel QML 源码完整
- [x] V2X Process Panel QML 源码完整
- [x] Gateway Decision Panel QML 源码完整
- [x] Runtime Timeline Panel QML 源码完整
- [ ] Qt 界面窗口实际显示（需用户在有桌面环境的机器上验证）

## Task 7: Vehicle Control 点击验收
- [x] Speed 40 → cockpit/state speed=40
- [x] Speed 0 → cockpit/state speed=0
- [x] Battery 20 → battery_soc=20
- [x] Battery 80 → battery_soc=80
- [x] Gear D → gear=D
- [x] Gear P → gear=P
- [x] OTA Ready → speed=0, gear=P, battery=80
- [x] OTA Blocked Moving → speed=40
- [x] OTA Blocked Low Battery → battery=20

## Task 8: 安全流程点击验收
- [x] DK UNLOCK ACTIVE → 早期测试 ALLOW (SIM-EVT-003/017/032/048/050)
- [ ] DK UNLOCK ACTIVE → 当前 403 (Cloud grant key_id 格式不匹配)
- [x] DK UNLOCK REVOKED → DENY (Gateway 返回拒绝)
- [x] DK UNLOCK EXPIRED → DENY (Gateway 返回拒绝)
- [x] DK UNLOCK MISSING → DENY (Gateway 返回拒绝)
- [x] OTA Valid → 早期测试 ALLOW (SIM-EVT-006/020/035/044)
- [ ] OTA Valid → 当前 GATEWAY_DECISION_REQUIRED (grant OTA_INSTALL 不匹配)
- [ ] OTA Missing Hash → 当前 GATEWAY_DECISION_REQUIRED
- [ ] OTA Moving Vehicle → 当前 GATEWAY_DECISION_REQUIRED
- [ ] OTA Low Battery → 当前 GATEWAY_DECISION_REQUIRED
- [x] V2X Normal → 早期测试 CANDIDATE (SIM-EVT-012/025/040/059)
- [x] V2X High Support → 早期测试 CONFIRMED (SIM-EVT-060)
- [ ] V2X Normal → 当前 SENDER_UNTRUSTED (grant sender_id 不匹配)
- [ ] V2X Replay → 当前 SENDER_UNTRUSTED
- [ ] V2X Expired → 当前 SENDER_UNTRUSTED
- [ ] V2X Unknown Sender → 当前 SENDER_UNTRUSTED

## Task 9: 安全边界 grep
- [x] `writeSignal` 仅写入物理信号（Speed/Gear/Battery/Brake/Steering/IsOpen）
- [x] QML 中无直接写 IsLocked 的代码（仅注释）
- [x] QML 中无直接写 InstallStatus 的代码
- [x] QML 中无直接写 LastDecision 的代码
- [x] C++ 中无直接写安全信号的代码
- [x] 所有安全结果仅通过 Gateway API 获取

## Task 10: 最终报告
- [x] Qt SDK 检测结果: Qt 6.11.1, MinGW 13.1.0, CMake 3.30.5, Ninja 1.12.1
- [x] 实际 Qt 安装路径: `D:\Qt\6.11.1\mingw_64`
- [x] CMake 配置: `-G Ninja -DCMAKE_PREFIX_PATH=D:\Qt\6.11.1\mingw_64` → SUCCESS
- [x] Qt Cockpit build: SUCCESS, `aegisdrive_qt_cockpit.exe` 生成
- [x] `run_qt_cockpit.ps1` 完整交付
- [x] Gateway 8200: ONLINE, `profile_source=CLOUD_API`
- [x] Simulator 8400: ONLINE, cockpit/state 正常
- [x] Vehicle Control 8/8 通过
- [x] 安全流程: 早期全链路通过, 当前被 Cloud grant ID 格式阻塞
- [x] 安全边界: 零违规写入
- [x] 修改文件: api_client.cpp (signals→sigMap), check_qt_environment.ps1 (新建), run_qt_cockpit.ps1 (新建)
- [x] 最终结论: **QT DIGITAL COCKPIT PARTIAL / BLOCKED_BY_CLOUD_GRANT_ID_FORMAT_MISMATCH**
