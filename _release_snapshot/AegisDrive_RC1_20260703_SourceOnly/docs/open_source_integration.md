# Open Source Integration

## 1. 引入项目名称

- Eclipse KUKSA Databroker
- COVESA Vehicle Signal Specification
- CagriCatik Automotive-OTA / OTA
- cppqtdev Tesla Qt QML Dashboard

## 2. 来源

- https://github.com/eclipse-kuksa/kuksa-databroker
- https://github.com/COVESA/vehicle_signal_specification
- https://github.com/CagriCatik/OTA
- https://github.com/cppqtdev/Tesla

## 3. License

- KUKSA Databroker: Apache-2.0
- COVESA VSS: MPL-2.0
- CagriCatik OTA: MIT
- cppqtdev/Tesla: MIT

## 引入方式分类

| 项目 | License | 引入方式 | 是否复制源码 | 是否进入构建 | 是否被 runtime 调用 | 魔改文件 | 当前状态 |
|------|---------|----------|-------------|-------------|-------------------|---------|---------|
| CagriCatik Automotive-OTA | MIT | vendor subset | 是 (original/) | 否 (wrapper only) | 是 (ota_runtime.py import) | aegisdrive_subset/ (5个wrapper) | VENDORED_AND_MODIFIED |
| COVESA VSS | MPL-2.0 | spec subset import | 是 (信号定义) | 否 (data only) | 是 (signal_bus.py加载) | vss_subset/ (YAML+JSON) | SPEC_SUBSET_IMPORTED |
| cppqtdev/Tesla Qt Dashboard | MIT | vendor subset | 是 (original/ QML) | 否 (QML only) | 是 (qt-cockpit import) | aegisdrive_qml_subset/ (7个组件) | VENDORED_AND_MODIFIED |
| Eclipse KUKSA Databroker | Apache-2.0 | reference only | 否 | 否 | 否 | - | PLANNED |

## 4. 本项目使用方式

- **Automotive-OTA**: `third_party/automotive_ota_vendor/original/` 存放上游 OTA 状态机、A/B 分区模型、哈希校验、回滚模型等核心子集源码。`aegisdrive_subset/` 中的 wrapper 被 `apps/vehicle-simulator/src/ota_runtime.py` 直接 import，提供车辆侧 OTA 安装流程的运行时判定能力。

- **COVESA VSS**: `third_party/kuksa_vss_vendor/vss_subset/` 中的 YAML 和 JSON 信号定义文件（25 个信号）被 `apps/vehicle-simulator/src/signal_bus.py` 在启动时加载，用于信号路径校验和 VSS 风格的 state snapshot 管理。

- **Qt Dashboard**: `third_party/qt_dashboard_vendor/original/` 存放上游 QML 组件（DashboardShell、Gauge、BatteryIndicator、DoorLockIndicator、StatusCard）。`aegisdrive_qml_subset/` 中的魔改版本（含 OtaStatusCard、GatewayStatusCard 新增组件）被 `apps/qt-cockpit/qml/` 直接 import，渲染 AegisDrive 暗色主题 cockpit。

- **KUKSA Databroker**: 当前仅保留架构参考（`third_party/kuksa_reference/`），完整 Databroker runtime 集成处于 PLANNED 阶段。

## 5. 是否直接复制代码

是。本 round 已从上游项目复制核心子集源码至 `third_party/*_vendor/original/` 目录，并在对应的 `aegisdrive_subset/` / `aegisdrive_qml_subset/` 目录中进行魔改适配。原始源码与魔改版本共同保存在 vendor 目录下，版权与 license 信息完整保留。

## 6. 是否只参考架构

否。本 round 已超越纯架构参考阶段，对 Automotive-OTA、VSS 信号定义、Qt Dashboard QML 三个项目进行了真实的 vendor subset 源码引入与魔改集成。当前仅 KUKSA Databroker 仍处于架构参考阶段（PLANNED）。

## 7. 魔改文件列表

**third_party vendor wrapper:**
- `third_party/automotive_ota_vendor/aegisdrive_subset/__init__.py`
- `third_party/automotive_ota_vendor/aegisdrive_subset/ota_partition_model.py`
- `third_party/automotive_ota_vendor/aegisdrive_subset/ota_hash_verifier.py`
- `third_party/automotive_ota_vendor/aegisdrive_subset/ota_rollback_model.py`
- `third_party/automotive_ota_vendor/aegisdrive_subset/ota_install_state_machine.py`
- `third_party/kuksa_vss_vendor/vss_subset/aegisdrive_vss_signals.yaml`
- `third_party/kuksa_vss_vendor/vss_subset/aegisdrive_vss_signals.json`
- `third_party/qt_dashboard_vendor/aegisdrive_qml_subset/DashboardShell.qml`
- `third_party/qt_dashboard_vendor/aegisdrive_qml_subset/Gauge.qml`
- `third_party/qt_dashboard_vendor/aegisdrive_qml_subset/BatteryIndicator.qml`
- `third_party/qt_dashboard_vendor/aegisdrive_qml_subset/DoorLockIndicator.qml`
- `third_party/qt_dashboard_vendor/aegisdrive_qml_subset/StatusCard.qml`
- `third_party/qt_dashboard_vendor/aegisdrive_qml_subset/OtaStatusCard.qml`
- `third_party/qt_dashboard_vendor/aegisdrive_qml_subset/GatewayStatusCard.qml`

**apps 调用方:**
- `apps/vehicle-simulator/src/signal_bus.py`
- `apps/vehicle-simulator/src/ota_runtime.py`
- `apps/vehicle-simulator/src/digital_key_runtime.py`
- `apps/vehicle-simulator/src/v2x_runtime.py`
- `apps/vehicle-simulator/src/gateway_client.py`
- `apps/gateway-cpp/src/simulator_client.cpp`
- `apps/gateway-cpp/src/cloud_profile_client.cpp`
- `apps/gateway-cpp/src/ota_runtime_client.cpp`
- `apps/gateway-cpp/src/digital_key_runtime_client.cpp`
- `apps/gateway-cpp/src/v2x_runtime_client.cpp`
- `apps/qt-cockpit/qml/*.qml`
- `apps/qt-cockpit/src/api_client.*`

## 8. 与 AegisDrive Gateway / Qt / Cloud 的关系

Qt Cockpit calls only readonly state APIs plus simulator/Gateway action APIs.
Simulator owns local vehicle state and never confirms trust itself. Gateway owns
Digital Key, OTA, and V2X decisions and marks evidence with
`source=GATEWAY_REPORTED`. Cloud/Chain/Governance flows are not modified.

Vendor wrapper 边界：`aegisdrive_subset/` 和 `aegisdrive_qml_subset/` 中的魔改文件是 vendor 源码与 AegisDrive runtime 之间的适配层。所有安全判定仍然由 Gateway 独占，vendor wrapper 不引入独立的信任路径。

## 9. 不进入生产路径的 demo 文件

- `third_party/*_vendor/original/` 中的上游子集源码为参考实现，不直接进入构建产物；仅 `aegisdrive_subset/` wrapper 被 runtime import。
- `third_party/automotive_ota/`、`third_party/kuksa_reference/`、`third_party/qt_dashboard_reference/` 为旧 reference 目录，保留历史参考。
- `apps/qt-cockpit` is a runtime cockpit prototype, not Cloud admin UI.
- `scripts/test_*_flow.ps1` are acceptance helpers, not production services.

## 10. 版权与署名保留说明

上游项目名称、URL、License 文件均完整保留在对应 `third_party/*_vendor/` 目录下（SOURCE.md、LICENSE、NOTICE.md）。每个 vendor 目录包含 MODIFICATIONS.md 和 PATCHES.md 记录魔改内容。`original/` 中的原始源码保留完整的上游文件头和版权声明。任何对上游源码的修改均在 `aegisdrive_subset/` 中独立进行，不覆写 `original/`。

## 11. Vendor Subset 目录树

### Automotive-OTA
```
third_party/automotive_ota_vendor/
├── SOURCE.md, LICENSE, NOTICE.md, MODIFICATIONS.md, PATCHES.md
├── original/
│   ├── ota_state_machine.py
│   ├── ota_partition_model.py
│   ├── ota_hash_verifier.py
│   ├── ota_install_preconditions.py
│   └── ota_rollback_model.py
└── aegisdrive_subset/
    ├── __init__.py
    ├── ota_partition_model.py (AegisOtaPartitionModel)
    ├── ota_hash_verifier.py (AegisOtaHashVerifier)
    ├── ota_rollback_model.py (AegisOtaRollbackModel)
    └── ota_install_state_machine.py (AegisOtaInstallStateMachine)
```

### KUKSA/VSS
```
third_party/kuksa_vss_vendor/
├── SOURCE.md, LICENSE, NOTICE.md, MODIFICATIONS.md, PATCHES.md
└── vss_subset/
    ├── aegisdrive_vss_signals.yaml (25 signals)
    └── aegisdrive_vss_signals.json (25 signals)
```

### Qt Dashboard
```
third_party/qt_dashboard_vendor/
├── SOURCE.md, LICENSE, NOTICE.md, MODIFICATIONS.md, PATCHES.md
├── original/
│   ├── DashboardShell.qml
│   ├── Gauge.qml
│   ├── BatteryIndicator.qml
│   ├── DoorLockIndicator.qml
│   └── StatusCard.qml
└── aegisdrive_qml_subset/
    ├── DashboardShell.qml
    ├── Gauge.qml
    ├── BatteryIndicator.qml
    ├── DoorLockIndicator.qml
    ├── StatusCard.qml
    ├── OtaStatusCard.qml
    └── GatewayStatusCard.qml
```
