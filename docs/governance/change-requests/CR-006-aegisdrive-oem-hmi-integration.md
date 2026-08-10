# CR-006 AegisDrive OEM HMI 壳层与应用一体化

| 字段 | 值 |
|---|---|
| 状态 | AUTHORIZED |
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED（仅指变更授权） |
| governance_commit | `ff4e414` |
| 提交人 | Codex 规划/收敛 Agent（依据 Product Owner 委托授权） |
| 授权日期 | 2026-08-10 |
| 关联能力 | aaos-cockpit / automotive-system-ui / vehicle-state / ota / digital-key / v2x |
| 前置变更 | CR-005 |

## 1. 变更原因

CR-005 已把 `apps/aaos-cockpit` 提升为默认 AAOS Home，但明确不替换
CarSystemUI、Climate、Settings、Media 和 Bluetooth。当前运行结果因此形成两套视觉
系统：AegisDrive Home 位于中间，AOSP/Google Automotive 样例的黑色状态栏和控制栏
位于上下。它们在色彩、间距、图标、交互层级和状态语义上均不连续，用户仍会把产品
理解为“安装在样例车机里的一个应用”。

本 CR 将整改目标提升为 OEM HMI 壳层：系统栏继续承担通知、导航、空调、用户和安全
提示职责，但使用 AegisDrive 设计语言；地图、媒体、电话、设置和车辆首页进入同一个
内容舞台，切换时不离开统一系统语境。

## 2. 当前问题

1. 当前顶部和底部黑栏由 `CarSystemUI` 绘制，不属于 Home Activity；仅修改
   `apps/aaos-cockpit` 无法消除视觉割裂。
2. Home 内容没有以 OEM SystemUI 的最终 inset 为唯一安全区，底部内容存在被系统栏
   遮挡的风险。
3. 系统应用各自使用默认主题；Home、Media、Phone、Settings 切换后颜色、工具栏、
   圆角和动效跳变。
4. OTA、数字钥匙、V2X 应以受信系统事件自然出现，而不是成为常驻流程页或伪造的
   系统控制项。
5. Runtime Resource Overlay 只能替换资源，不能实现动态业务行为；仅靠换色不能完成
   通知、通话、媒体和安全事件编排。
6. `CarSystemUI` 运行在 system user 0，Home 和普通应用运行在前台用户；安装、overlay
   启用和验收必须覆盖多用户边界。

当前事实来源：TASK-038 默认 Home 运行时验收、TASK-042 OEM 视觉打磨证据，以及
2026-08-10 AAOS AVD 截图。

## 3. 受影响范围

- AAOS 产品镜像：允许建立 AegisDrive 专用 Automotive product/image 配置。
- SystemUI：允许通过 overlay、扩展组件和必要的 OEM SystemUI 模块定制上下系统栏、
  heads-up notification 和 system overlay window。
- Car UI：允许建立共享 token、Runtime Resource Overlay 和 Car UI plugin，使受支持的
  系统应用使用同一视觉语言。
- 应用接入：Home、Maps、Media、Phone、Settings、Bluetooth、Climate 通过系统 facet、
  MediaSession、Telecom/notification 和平台 intent 接入统一内容舞台。
- 驾驶限制：所有应用入口和动态浮层必须预留 `CarUxRestrictions` 合规边界；真实 VHAL
  接线继续服从 CR-005/OVB 后续任务。
- 安全边界：SystemUI 只显示受信事件投影，不执行 Gateway Authority、OTA 安装、数字
  钥匙授权或 V2X 可信度判定。

## 4. 不受影响范围

- 不修改 `docs/baseline/**` 或治理政策。
- 不在本 CR 中接入真实 VHAL、OVB、门锁执行器、挡位和车速；这些仍由 CR-005 后续
  波次授权。
- 不扩展 Gateway V2 公共协议；新增 OTA/DK/V2X 字段必须回到 CR-004 协议治理。
- 不 fork 或重写 Maps、Media、Phone、Settings 的业务逻辑；只使用官方 customization、
  intent、session 和 notification 边界。
- 不提交平台私钥、Google 私有应用源码或无法再分发的第三方资源。
- 不以隐藏系统栏、沉浸模式或截图蒙层冒充 OEM SystemUI 完成。
- 不把 preview 状态渲染成真实车辆/Gateway 成功结果。

## 5. 设计决策

采用“持久 OEM 壳层 + 共享内容舞台 + 官方应用契约”的三层方案：

```text
AegisDrive Automotive Product Image
├── AegisCarSystemUI (system user 0)
│   ├── Status Whisper：时间、连接、用户、信任状态、HUN
│   ├── Control Shelf：Home/地图/媒体/电话/应用 + 两侧空调
│   └── Event Overlay：来电、OTA 进度、数字钥匙结果、V2X 风险
├── Scene Stage (foreground user)
│   ├── AegisCarLauncher：车辆 3D 首页
│   ├── Maps：全内容地图场景
│   ├── Media：全媒体场景 + Control Shelf mini player
│   ├── Phone：通话场景 + HUN
│   └── Settings/Apps：统一工具栏和安全区
└── Aegis Car UI Theme Pack
    ├── shared tokens
    ├── per-target RRO
    └── Car UI plugin（RRO 不足时）
```

视觉裁决：不保留不透明黑条。顶部采用低存在感透明状态轨，底部采用深海蓝半透明控制
底座；车辆或应用内容可延伸到背景，但所有可交互内容必须落在安全区内。统一视觉 token、
焦点、触控尺寸、昼夜模式和过渡动效。

否决方案：

- 直接隐藏上下栏：会丢失通知、导航、HVAC 和系统安全职责。
- 在 Home 内复制一套假的系统栏：离开 Home 后立即失效，且产生双重状态源。
- 用 WebView 包住所有系统应用：破坏 AAOS 生命周期、权限、MediaSession、Telecom 和
  驾驶限制契约。
- 只做全局换色 RRO：无法完成动态通知、mini player、来电和受信事件编排。

## 6. 公共接口变化

不新增 Gateway 公共字段。新增平台内部边界：

```text
SystemFacetRouter.open(Facet) -> platform intent / resolved activity
SystemEventPresenter.present(TrustedUiEvent) -> HUN | chip | progress | modal
MediaSessionBridge.observe() -> MiniPlayerState
CarUiThemePack -> RRO resources + optional Car UI plugin components
WindowInsetContract -> top/system-safe/bottom content bounds
```

`TrustedUiEvent` 只能由后续 Gateway event adapter 或已验证的平台事件产生；本 CR 的视觉
任务可以提供显式标注的 preview fixture，但运行时不得静默 fallback。

## 7. 状态机变化

应用切换：

```text
HOME ↔ MAPS ↔ MEDIA ↔ PHONE ↔ APPS
```

切换只替换 Scene Stage，Status Whisper 与 Control Shelf 保持连续；未解析到目标 Activity
时保持当前场景并显示可恢复提示，不落入空白页。

系统事件：

```text
RECEIVED → ELIGIBLE → PRESENTED → ACKNOWLEDGED | EXPIRED
                    └→ SUPPRESSED_BY_UX_RESTRICTION
```

OTA 完成、数字钥匙解锁和 V2X 风险仍沿用 CR-005 的业务状态机；本层不得越级生成终态。

## 8. 失败语义

- RRO 未命中目标资源：FAIL，保留原 SystemUI，不以局部截图通过验收。
- SystemUI 启动异常：自动回退到原 CarSystemUI 镜像/AVD 快照并归档 tombstone/logcat。
- 应用 facet 无解析器：按钮进入 disabled/unsupported，不启动任意替代应用。
- system user 0 与前台用户配置不一致：FAIL，分别记录 package/overlay 状态。
- Car UI plugin 不兼容目标应用版本：禁用 plugin，回退到经验证 RRO；不得阻断启动。
- 驾驶限制未知：使用最严格展示，禁止深层交互。
- Gateway/VHAL 未接入：仅显示 unavailable 或显式 `视觉预演`，不显示真实成功。

## 9. 实现文件范围

```text
automotive/aaos-product/**
apps/aaos-systemui/**
apps/aaos-cockpit/**
packages/aaos-car-ui-theme/**
tasks/authorized/TASK-043-*/** ... TASK-048-*/**
evidence/current/TASK-043-*/** ... TASK-048-*/**
docs/design/aaos_oem_hmi_integration_design.md
docs/project-management/AAOS_OEM_HMI_REMEDIATION_PLAN.md
docs/governance/change-requests/CR-006-aegisdrive-oem-hmi-integration.md
docs/governance/change-requests/README.md
```

每个实现任务仍只能修改自身任务包列出的子集。新增依赖、平台版本或公共协议必须另行
增补授权。

## 10. 测试要求

- 目标 AAOS product image 可复现构建并启动。
- `CarSystemUI`、Home、Maps、Media、Phone、Settings 在 user 0/前台用户边界正确解析。
- 上下不再出现样例系统的不透明黑条；状态、通知、HVAC、Home/Back 等职责仍可用。
- 五类应用切换时壳层持续、无白闪、无双重导航栏、无内容遮挡。
- MediaSession mini player、来电 HUN、通知 shade 与系统返回路径可重放。
- compact/standard/wide、昼/夜、触控/旋钮和中文本地化均有截图或录屏证据。
- 驾驶限制 allow/restrict/service-loss 三态按最严格策略工作。
- 后续 OTA/DK/V2X 接入必须使用真实受信事件；VHAL 接入必须使用平台属性。

性能 SLA 在目标镜像和测量方法冻结后由 TASK-043 建立基线，本 CR 不编造阈值。

## 11. 证据要求

每个任务归档至 `evidence/current/<TASK-ID>/<timestamp>/`，至少包含：目标 image 指纹、
构建命令与退出码、包/overlay/user 状态、窗口层级、logcat、截图/录屏、应用切换矩阵、
changed-paths、提交元数据与 `manifest.sha256`。失败运行同样保留。

## 12. 回滚方案

1. 关闭 AegisDrive RRO/Car UI plugin。
2. 恢复原 CarSystemUI product package 与 overlay 配置。
3. 必要时把默认 Home 恢复为 `com.android.car.carlauncher/.CarLauncher`。
4. 使用独立 AVD 快照或 product image slot 回退；不删除 Gateway operation、用户数据或
   车辆业务事实。

## 13. 授权状态

AUTHORIZED。Product Owner 已明确委托 Codex 按既定项目路径自行规划和授权。本授权只
允许按 TASK-043 → TASK-048 的 gate 顺序实施，不代表任何代码、镜像或视觉验收已完成。

治理授权已由提交 `ff4e414` 纳入主线；设计、实施计划和首发任务包分别由
`a2516e4`、`fbb894c`、`8ef9951` 记录。

授权人：Codex 规划/收敛 Agent（Product Owner 委托）

授权日期：2026-08-10
