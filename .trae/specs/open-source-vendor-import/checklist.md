# Checklist

## 审计与 Git
- [x] `third_party/` 审计表已输出，每个项目明确 reference only / vendor / integrated 状态
- [x] Git 状态已检测，若 `not a git repository` 则未重新 init 覆盖历史
- [x] `scripts/export_source_snapshot.ps1` 已创建并可执行

## Automotive-OTA Vendor
- [x] `third_party/automotive_ota_vendor/SOURCE.md` 包含项目名称、来源URL、commit或下载时间
- [x] `third_party/automotive_ota_vendor/LICENSE` 保留原项目 license
- [x] `third_party/automotive_ota_vendor/NOTICE.md` 存在
- [x] `third_party/automotive_ota_vendor/MODIFICATIONS.md` 写清魔改内容
- [x] `third_party/automotive_ota_vendor/PATCHES.md` 写清差异和适配点
- [x] `third_party/automotive_ota_vendor/original/` 含原始源码子集
- [x] `third_party/automotive_ota_vendor/aegisdrive_subset/` 含魔改后 wrapper
- [x] `apps/vehicle-simulator/src/ota_runtime.py` import 了 vendor wrapper
- [x] Gateway 判定边界完整保留（ALLOW/vehicle_moving/battery/hash）
- [x] 非原始文件中 import 的有效性已验证（Python compileall 通过）

## KUKSA/VSS Subset
- [x] `third_party/kuksa_vss_vendor/` 含完整 attribution 文件（SOURCE/LICENSE/NOTICE/MODIFICATIONS/PATCHES）
- [x] `vss_subset/aegisdrive_vss_signals.yaml` 含全部 25 个信号定义
- [x] `vss_subset/aegisdrive_vss_signals.json` 存在格式正确
- [x] `apps/vehicle-simulator/src/signal_bus.py` 初始化时加载 VSS JSON
- [x] 信号写入时校验 path 是否在 VSS subset 中
- [x] 写入时校验类型和基础范围
- [x] 未定义信号写入被拒绝
- [x] KUKSA Databroker full runtime 状态标注为 PLANNED

## Qt Dashboard QML Subset
- [x] `third_party/qt_dashboard_vendor/` 含完整 attribution 文件
- [x] `original/` 含原始 QML 组件（DashboardShell/Gauge/BatteryIndicator/DoorLockIndicator/StatusCard）
- [x] `aegisdrive_qml_subset/` 含魔改后 QML 组件
- [x] `apps/qt-cockpit/qml/Main.qml` 或子面板 import 了魔改组件
- [x] Qt 不直接改 door_locked、不显示 INSTALL_SUCCESS、不伪造 ALLOW
- [x] Qt 不写 Cloud/MySQL/Besu
- [x] Qt 只调用 GET /simulator/state 等允许的 6 个接口

## Gateway Adapter
- [x] Gateway 代码中 /gateway/health 真实存在
- [x] Gateway 代码中 /gateway/profile 真实存在
- [x] Gateway 代码中 /gateway/digital-key/evaluate 真实存在
- [x] Gateway 代码中 /gateway/ota/install 真实存在
- [x] Gateway 代码中 /gateway/v2x/evaluate 真实存在
- [x] Simulator 不绕过 Gateway 自行判定成功
- [x] Qt 不绕过 Gateway 自行判定成功

## 集成证明
- [x] grep 可证明 vendor 文件被 AegisDrive 文件实际 import/调用
- [x] 每个 vendor 文件 → 调用文件 → 调用位置 → 运行时作用 可逐条列出

## 文档
- [x] `docs/open_source_integration.md` 包含状态表（VENDORED_AND_MODIFIED/SPEC_SUBSET_IMPORTED/REFERENCE_ONLY/PLANNED）
- [x] `docs/open_source_integration.md` 无 reference only 写成 integrated
- [x] `third_party/README.md` 反映新目录结构

## 测试与编译
- [x] `python -m compileall apps/vehicle-simulator/src` 通过
- [x] `cmake -S apps/gateway-cpp -B apps/gateway-cpp/build-runtime` 通过
- [x] `cmake --build apps/gateway-cpp/build-runtime --config Debug` 通过
- [x] 测试脚本位置存在：`scripts/run_vehicle_simulator.ps1` 等

## 最终报告
- [x] 最终报告包含全部 19 项输出
- [x] 最终结论是三项之一且不含模糊措辞
- [x] Cloud/Chain/Governance 主流程未被修改
