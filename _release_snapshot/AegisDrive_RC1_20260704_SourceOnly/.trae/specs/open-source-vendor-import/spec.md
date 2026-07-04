# 开源底座真实引入与魔改接入 Spec

## Why
当前 `third_party/` 下三个子目录（automotive_ota, kuksa_reference, qt_dashboard_reference）仅包含 LICENSE/README/SOURCE 三个文件，无任何源码。`docs/open_source_integration.md` 明确写着"No upstream source file is copied directly"和"Yes for this round"(reference only)。Vehicle Simulator 的 `ota_runtime.py` 完全自写逻辑，`signal_bus.py` 将 VSS 信号全集硬编码在 Python 文件中，Qt Cockpit 的 QML 全部手写，未 import 任何 vendor 组件。这不符合"真实引入开源底座"的要求。

## What Changes
- **BREAKING**: `third_party/` 目录结构重构为 vendor subset 模式（新增 original/aegisdrive_subset 子目录及 SOURCE/LICENSE/NOTICE/MODIFICATIONS/PATCHES 文件）
- 将 Automotive-OTA 核心子集 vendor 引入并魔改为 AegisDrive OTA runtime wrapper
- 将 KUKSA/VSS 信号规范子集作为 YAML/JSON 引入，接入 signal_bus.py
- 将 Qt Dashboard QML 组件子集 vendor 引入，接入 qt-cockpit
- Vehicle Simulator `ota_runtime.py` 改为调用 vendor subset wrapper
- Vehicle Simulator `signal_bus.py` 改为加载 VSS subset 文件
- Qt Cockpit QML 改为实际 import/reuse 魔改后的 DashboardShell/Gauge/BatteryIndicator/DoorLockIndicator/StatusCard 等组件
- 更新 `docs/open_source_integration.md` 如实区分 VENDORED_AND_MODIFIED / SPEC_SUBSET_IMPORTED / REFERENCE_ONLY / PLANNED
- 处理 Git 损坏问题：生成源码快照脚本
- **禁止**：修改 Cloud API 治理状态机、Besu 合约地址、outbox worker 主流程、数据库状态、伪造 tx_hash/block_number

## Impact
- Affected specs: none (new capability)
- Affected code: `third_party/`, `apps/vehicle-simulator/src/`, `apps/qt-cockpit/qml/`, `docs/open_source_integration.md`, `scripts/`

## ADDED Requirements

### Requirement: Automotive-OTA Vendor Subset
系统 SHALL 从 CagriCatik Automotive-OTA 开源项目中 vendor 核心 OTA 子集源码，魔改为 AegisDrive 可调用组件，并在 Vehicle Simulator 中实际调用。

#### Scenario: OTA runtime uses vendor model
- **WHEN** Vehicle Simulator 执行 OTA install
- **THEN** `ota_runtime.py` import `AegisOtaPartitionModel`、`AegisOtaHashVerifier`、`AegisOtaRollbackModel` 等 vendor wrapper
- **AND** Gateway 判定边界不受影响（gateway_decision!=ALLOW/speed>0/battery<30/hash缺失 → 拒绝安装）

#### Scenario: Vendor attribution preserved
- **WHEN** 检查 `third_party/automotive_ota_vendor/`
- **THEN** 存在 SOURCE.md、LICENSE、NOTICE.md、MODIFICATIONS.md、PATCHES.md
- **AND** original/ 目录保留原始子集文件
- **AND** aegisdrive_subset/ 目录包含魔改后可调用文件

### Requirement: VSS Signal Subset Import
系统 SHALL 从 COVESA VSS 规范中导入信号定义子集（YAML + JSON），由 SignalBus 加载并用于信号校验。

#### Scenario: SignalBus loads VSS subset
- **WHEN** SignalBus 初始化
- **THEN** 加载 `third_party/kuksa_vss_vendor/vss_subset/aegisdrive_vss_signals.json`
- **AND** 信号写入时必须校验 path 是否在 VSS subset 中
- **AND** 未定义信号写入被拒绝

#### Scenario: VSS subset covers required signals
- **WHEN** 检查 `aegisdrive_vss_signals.yaml`
- **THEN** 包含所有 25 个要求信号路径（Vehicle.Speed 到 Vehicle.Security.LastDecision）

### Requirement: Qt Dashboard QML Subset
系统 SHALL 从 cppqtdev/Tesla Qt Dashboard 项目中 vendor QML 组件子集，魔改后由 qt-cockpit 实际 import。

#### Scenario: Cockpit uses vendor QML components
- **WHEN** Qt Cockpit 渲染仪表盘
- **THEN** Main.qml 或子面板 import 来自 vendor subset 的 DashboardShell/Gauge/BatteryIndicator/DoorLockIndicator/StatusCard 等魔改组件
- **AND** Qt 仍然只调用 GET /simulator/state、POST /simulator/digital-key/request、POST /gateway/ota/install、POST /simulator/v2x/message、GET /simulator/events、GET /gateway/profile

### Requirement: Gateway Adapter Boundary Verification
Gateway SHALL 继续作为唯一安全判定点，Simulator 和 Qt 不得越权。

#### Scenario: Digital Key evaluation
- **WHEN** Gateway 收到 digital-key/evaluate 请求
- **THEN** 校验 ACTIVE binding + ACTIVE identity + active_grants 中 ACTIVE/not expired/not revoked/chain confirmed
- **AND** 否则返回 DENY

#### Scenario: OTA install gated by Gateway
- **WHEN** Gateway 收到 ota/install 请求
- **THEN** 校验 OTA active grant + manifest/package/merkle/chunk hash + 车辆状态
- **AND** Simulator 不得在 Gateway 未 ALLOW 时安装

### Requirement: Git Damage Handling & Source Snapshot
系统 SHALL 检测 Git 仓库状态并在不可修复时提供源码快照备份。

#### Scenario: Git not a repository
- **WHEN** `git rev-parse --show-toplevel` 返回 fatal
- **THEN** 不删除项目、不重新 init 覆盖历史
- **AND** 生成 `scripts/export_source_snapshot.ps1` 导出源码 zip（排除 node_modules/dist/build/__pycache__/.git 等）

### Requirement: Documentation Update
`docs/open_source_integration.md` SHALL 如实区分四种状态并新增完整状态表。

#### Scenario: Integration status table
- **WHEN** 阅读 `docs/open_source_integration.md`
- **THEN** 包含状态表（项目/License/引入方式/是否复制源码/是否进入构建/是否被runtime调用/魔改文件/当前状态）
- **AND** 每个项目标记为 VENDORED_AND_MODIFIED / SPEC_SUBSET_IMPORTED / REFERENCE_ONLY / PLANNED 之一
