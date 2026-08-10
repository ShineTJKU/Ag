# CR-005 AegisDrive Automotive Shell（AAOS Level 2.5）

| 字段 | 值 |
|---|---|
| 状态 | AUTHORIZED |
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | ACCEPTED（仅指变更授权） |
| 提交人 | Codex 规划/收敛 Agent（依据 Product Owner 附件指令） |
| 授权日期 | 2026-08-10 |
| 关联能力 | aaos-cockpit / vehicle-state / ota / digital-key / v2x |

## 1. 变更原因

当前 `apps/aaos-cockpit` 是普通可启动 Activity。它能绘制车机画面，但 Home 键、
开机默认页和车辆状态所有权仍属于系统 CarLauncher/CarService，产品语义仍是
“AAOS 中运行的 AegisDrive App”。Product Owner 要求升级为 AAOS OEM Home，并让
数字钥匙、OTA 与 V2X 的真实状态直接驱动车辆模型和系统提示，而不是展示流程文字。

## 2. 当前问题

1. Manifest 只有 `LAUNCHER`，没有 `HOME`/`DEFAULT`，不能成为系统默认 Home。
2. 应用未声明 Automotive feature 与 `android.car` shared library。
3. 车模只消费 Gateway 展示快照，尚未建立 CarService/VHAL 物理状态观察边界。
4. OTA、Digital Key、V2X 目前是可切换的说明浮层，不是系统事件驱动反馈。
5. 本地 Android 15 AAOS AVD 的标准属性存在，但 `CAR_SPEED`、`CONTROL_CAR_DOORS`
   等权限为系统签名/特权权限；普通侧载 APK 不能被声称为真实 VHAL 集成。

审计证据：

- 默认 Home：`com.android.car.carlauncher/.CarLauncher`
- AAOS feature：`android.hardware.type.automotive`
- CarService：`PERF_VEHICLE_SPEED`、`GEAR_SELECTION`、`DOOR_LOCK` 均存在
- SDK：`platforms/android-35/optional/android.car.jar`
- AVD：Android 15 / API 35 / `userdebug`

## 3. 受影响范围

- 应用身份：新增 AAOS `HOME` Activity 身份和默认 Home 切换。
- 构建配置：启用平台可选库 `android.car`。
- Provider/Adapter：新增只读 `VhalAdapter` 与 `GatewayEventAdapter`。
- 状态模型：新增车辆物理状态、OTA 状态、数字钥匙状态、V2X 风险事件的展示模型。
- 安全边界：物理状态只来自 VHAL；OTA/DK/V2X 业务事件只来自受信 Gateway 投影。
- 部署：侧载 Launcher 可完成 Home 验收；特权 VHAL 属性验收必须进入签名的
  AAOS product image/priv-app 波次。

## 4. 不受影响范围

- 不替换当前 CarSystemUI、Climate、Settings、Media、Bluetooth。
- 不在本 CR 中 fork AOSP 或提交平台私钥。
- 不修改 Gateway V2 公共 HTTP 协议；如需新增 OTA 进度、门锁或 V2X 字段，必须
  另行扩展 CR-004 协议任务。
- 不把 UI 内部变量作为车辆真值，不提供“演示成功”fallback。
- 不修改 `docs/baseline/**`、历史证据或已完成任务。

## 5. 设计决策

采用 Level 2.5 分层方案：

```text
AegisCarLauncher (Home / Vehicle State Renderer)
        │
        ├── AegisVehicleStateRepository
        │       ├── VhalAdapter (door / gear / speed / lights)
        │       └── GatewayEventAdapter (OTA / DK receipt / V2X event)
        │
        └── EventSurface (toast / progress / hazard overlay)

CarService ← VHAL ← Gateway Vehicle Adapter / vehicle simulator
Gateway V2 Presentation ← AegisTrust OTA / DK / V2X operations
```

波次：

1. TASK-038：把现有 Activity 迁为可验证的默认 AAOS Home。
2. TASK-039：建立 VehicleStateRepository 与标准 CarProperty 只读适配器；在普通
   侧载环境必须显式报告权限受限，禁止 fallback。
3. TASK-040：把真实 OTA/DK/V2X Gateway 事件映射为 Home 上的进度、车锁反馈、
   顶部提示与风险浮层。
4. TASK-041：构建/安装 AegisDrive AAOS product image 或平台签名 priv-app，完成
   标准 VHAL 权限与开机持久化验收。

否决方案：

- 用按钮直接改变 `doorLocked`：UI 自证成功，不是车辆状态闭环。
- 把 OTA/DK/V2X 做成常驻网站 Tab：不符合系统事件语义。
- 在普通 APK 中吞掉 Car API `SecurityException` 后回退假数据：违反 fail-closed。

## 6. 公共接口变化

TASK-038 不改变 Gateway 协议。后续内部接口固定方向为：

```text
VhalAdapter.observe() -> VehiclePhysicalState
GatewayEventAdapter.observe() -> TrustedVehicleEvent
AegisVehicleStateRepository -> LauncherState
```

任何跨进程字段新增必须回到 CR-004/CR-005 增补授权。

## 7. 状态机变化

```text
Digital Key: LOCKED → UNLOCK_AUTHORIZED → VHAL_UNLOCKED → RECEIPT_VISIBLE
OTA: IDLE → AVAILABLE → DOWNLOADING → READY_TO_INSTALL → INSTALLING → COMPLETED | FAILED
V2X: QUIET → TRUSTED_HAZARD_VISIBLE → ACKNOWLEDGED | EXPIRED
Vehicle source: CONNECTING → VHAL_LIVE | PERMISSION_BLOCKED | UNAVAILABLE
```

禁止从 `UNLOCK_AUTHORIZED` 直接渲染“车门已开”；必须观察到 VHAL 状态。
禁止从 OTA 下载完成直接渲染“升级完成”；必须观察到安装终态与版本变化。

## 8. 失败语义

- Home 未成为默认解析器：TASK-038 FAIL。
- Car API 缺失：BLOCKED，不使用 Gateway 信号冒充 VHAL。
- Car permission 被拒：`PERMISSION_BLOCKED`，保留证据并进入 product-image 波次。
- Gateway 事件缺回执或不新鲜：只显示等待/受限，不显示成功反馈。
- V2X 事件过期：自动移除，不保留持续风险提示。

## 9. 实现文件范围

```text
apps/aaos-cockpit/**
automotive/**（TASK-041 产品镜像波次才允许创建）
tasks/authorized/TASK-038-*/** ... TASK-041-*/**
evidence/current/TASK-038-*/** ... TASK-041-*/**
docs/governance/change-requests/CR-005-aegisdrive-automotive-shell.md
docs/governance/change-requests/README.md
```

每个实现任务只能修改自身任务包列出的子集。

## 10. 测试要求

- Gradle assemble/lint 全通过。
- `resolve-activity HOME` 指向 AegisDrive；Home 键回到 AegisDrive。
- AVD 重启后仍解析到 AegisDrive Home。
- VHAL 任务使用 `cmd car_service inject-vhal-event` 重放标准属性。
- OTA/DK/V2X 任务使用真实 Gateway snapshot/event，不得在 UI 内伪造完成态。
- 所有权限阻断、失败运行与恢复运行归档。

## 11. 证据要求

每个任务归档到 `evidence/current/<TASK-ID>/<timestamp>/`，包含命令、输出、退出码、
HOME 解析器、窗口焦点、CarProperty 配置/权限、截图、changed-paths、manifest.sha256。

## 12. 回滚方案

Launcher 回滚使用：

```text
cmd package set-home-activity com.android.car.carlauncher/.CarLauncher
```

不删除 AegisDrive 数据或 Gateway operation。VHAL/product image 波次采用独立 AVD
快照，失败时恢复原镜像，不回写车辆业务事实。

## 13. 授权状态

AUTHORIZED。授权依据为 Product Owner 明确要求按附件中的 AegisDrive Automotive
Shell Level 2.5 路线执行。授权只允许按 TASK-038 → TASK-041 逐波实施，不等于功能
已经实现、验证或验收。

授权人：Codex 规划/收敛 Agent（Product Owner 委托）

授权日期：2026-08-10
