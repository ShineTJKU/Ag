# Third-party Open Source Integration

AegisDrive 基于以下开源项目进行真实 vendor subset 引入与魔改集成。

## 目录结构

- `automotive_ota_vendor/` — CagriCatik Automotive-OTA (MIT) → **VENDORED_AND_MODIFIED**
  - 引入 OTA state machine, A/B partition model, hash verifier, rollback model 核心子集
  - 魔改为 AegisDrive OTA runtime wrapper，由 `apps/vehicle-simulator/src/ota_runtime.py` 实际调用
  
- `kuksa_vss_vendor/` — COVESA Vehicle Signal Specification (MPL-2.0) → **SPEC_SUBSET_IMPORTED**
  - 导入 25 个 VSS 风格信号定义（YAML + JSON）
  - 由 `apps/vehicle-simulator/src/signal_bus.py` 加载并用于信号校验
  - KUKSA Databroker full runtime: **PLANNED**

- `qt_dashboard_vendor/` — cppqtdev/Tesla Qt Dashboard (MIT) → **VENDORED_AND_MODIFIED**
  - 引入 DashboardShell, Gauge, BatteryIndicator, DoorLockIndicator, StatusCard 等 QML 组件子集
  - 魔改为 AegisDrive 暗色主题，由 `apps/qt-cockpit/qml/` 实际 import

- `automotive_ota/` — 旧 reference 目录（保留历史参考）
- `kuksa_reference/` — 旧 reference 目录（保留历史参考）
- `qt_dashboard_reference/` — 旧 reference 目录（保留历史参考）

## 引入规则
- 每个 vendor 目录必须包含 SOURCE.md / LICENSE / NOTICE.md / MODIFICATIONS.md / PATCHES.md
- `original/` 存放原始子集文件，`aegisdrive_subset/` 存放魔改后文件
- 不会将大型第三方项目整体塞入构建
- Gateway 仍然是唯一安全判定点
