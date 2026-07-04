# Tasks

## Phase 1: 审计与 Git 处理
- [x] Task 1: 输出审计结果 + 处理 Git 损坏
  - [x] 1.1 输出完整 third_party 审计表（项目名/目录/文件数量/是否含源码/是否仅有README/是否进入构建/是否被调用/是否仍是reference only）
  - [x] 1.2 检测 Git 状态（`git rev-parse --show-toplevel`）
  - [x] 1.3 如 Git 不可用，创建 `scripts/export_source_snapshot.ps1`

## Phase 2: Automotive-OTA Vendor Subset 引入
- [x] Task 2: 创建 Automotive-OTA vendor subset 目录结构与 wrapper
  - [x] 2.1 创建 `third_party/automotive_ota_vendor/` 目录及 SOURCE.md/LICENSE/NOTICE.md/MODIFICATIONS.md/PATCHES.md
  - [x] 2.2 创建 `third_party/automotive_ota_vendor/original/` 放置原始 OTA 子集源码（ota_partition_model.py, ota_state_machine.py, ota_hash_verifier.py, ota_rollback_model.py, ota_install_preconditions.py）
  - [x] 2.3 创建 `third_party/automotive_ota_vendor/aegisdrive_subset/` 放置魔改后 wrapper（ota_partition_model.py, ota_hash_verifier.py, ota_rollback_model.py, ota_install_state_machine.py）

- [x] Task 3: 修改 Vehicle Simulator ota_runtime.py 接入 vendor subset
  - [x] 3.1 修改 `apps/vehicle-simulator/src/ota_runtime.py` import vendor wrapper
  - [x] 3.2 保留 Gateway 判定边界（gateway_decision/vehicle_moving/battery_soc/hash_missing）

## Phase 3: KUKSA/VSS Subset 引入
- [x] Task 4: 创建 VSS signal subset 文件并修改 signal_bus.py
  - [x] 4.1 创建 `third_party/kuksa_vss_vendor/` 目录及 SOURCE.md/LICENSE/NOTICE.md/MODIFICATIONS.md/PATCHES.md
  - [x] 4.2 创建 `third_party/kuksa_vss_vendor/vss_subset/aegisdrive_vss_signals.yaml` 含全部 25 个信号定义
  - [x] 4.3 创建 `third_party/kuksa_vss_vendor/vss_subset/aegisdrive_vss_signals.json`
  - [x] 4.4 修改 `apps/vehicle-simulator/src/signal_bus.py`，初始化时加载 VSS JSON，写入时校验信号路径和类型范围

## Phase 4: Qt Dashboard QML Subset 引入
- [x] Task 5: 创建 Qt Dashboard QML vendor subset 并接入 qt-cockpit
  - [x] 5.1 创建 `third_party/qt_dashboard_vendor/` 目录及 SOURCE.md/LICENSE/NOTICE.md/MODIFICATIONS.md/PATCHES.md
  - [x] 5.2 创建 `third_party/qt_dashboard_vendor/original/` 放置原始 QML 组件（DashboardShell.qml, Gauge.qml, BatteryIndicator.qml, DoorLockIndicator.qml, StatusCard.qml）
  - [x] 5.3 创建 `third_party/qt_dashboard_vendor/aegisdrive_qml_subset/` 放置魔改后 QML 组件（DashboardShell.qml, Gauge.qml, BatteryIndicator.qml, DoorLockIndicator.qml, StatusCard.qml, OtaStatusCard.qml, GatewayStatusCard.qml）
  - [x] 5.4 修改 `apps/qt-cockpit/qml/` 子面板 import 魔改组件（Dashboard/OtaPanel/GatewayStatusPanel/DigitalKeyPanel 均已使用 vendor 组件）
  - [x] 5.5 Qt 禁止直接改车辆状态、伪造 ALLOW/SUCCESS、写 Cloud/MySQL/Besu

## Phase 5: 文档更新
- [x] Task 6: 更新 open_source_integration.md 及其他文档
  - [x] 6.1 更新 `docs/open_source_integration.md` 添加 VENDORED_AND_MODIFIED / SPEC_SUBSET_IMPORTED / REFERENCE_ONLY / PLANNED 状态表
  - [x] 6.2 更新 `docs/open_source_integration.md` 添加 vendor 目录树、如实区分四种状态
  - [x] 6.3 更新 `third_party/README.md` 反映新目录结构

## Phase 6: 验证
- [x] Task 7: 运行所有验证
  - [x] 7.1 `python -m compileall apps/vehicle-simulator/src` 编译检查 — PASS
  - [x] 7.2 cmake gateway-cpp 编译检查 — PASS
  - [x] 7.3 grep 证明 vendor 文件被 AegisDrive 文件实际调用（输出 vendor 文件/调用文件/调用位置/运行时作用）— PASS (11 条映射)
  - [x] 7.4 确认 Simulator 不绕过 Gateway、Qt 不伪造成功 — PASS
  - [x] 7.5 `scripts/export_source_snapshot.ps1` 已创建可执行

## Phase 7: 最终报告
- [x] Task 8: 输出最终报告（19 项），结论为三项之一

# Task Dependencies
- Task 3 依赖 Task 2（先创建 vendor subset，再修改 ota_runtime.py）
- Task 4 独立，可与其他 Phase 并行
- Task 5.4 依赖 Task 5.2 和 5.3（先创建 QML subset，再修改 cockpit）
- Task 6 依赖 Task 2-5（文档反映实际集成的结果）
- Task 7 依赖 Task 2-6（在所有代码修改后验证）
- Task 8 依赖全部任务完成
