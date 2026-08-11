# AAOS OEM HMI 整改实施计划

Status: IN_IMPLEMENTATION / NATIVE_PRODUCT_BLOCKED

Parent: CR-006

Last updated: 2026-08-10

## 1. 整改结论

现状不是继续打磨 `apps/aaos-cockpit` 就能解决的问题。AegisDrive Home 已成为默认
Home，但 APK 默认 Home 仍不是原生产品镜像；上下栏仍属于样例 CarSystemUI，系统应用仍各自使用默认视觉。整改采用三条同步
收敛的工程线：

```text
OEM SystemUI 壳层 ─┐
Car UI 主题包 ─────┼─→ 统一的 AegisDrive AAOS product image
应用场景接入 ──────┘
```

真实 Gateway event service 与 VHAL/OVB 接线不在本轮提前实现；本轮先把可承载真实事件
的系统 UI 通道、应用入口和视觉反馈位做好。

## 2. 交付边界

原 TASK-044 的 APK 只作为视觉原型，不能作为本轮 native image 交付。原生交付必须经过
TASK-049 的 AOSP product build 门禁。

本轮原生交付目标：

- AegisDrive 顶部 Status Whisper 与底部 Control Shelf。
- Home、Maps、Media、Phone、Settings/Apps、Climate 的统一入口与返回路径。
- SystemUI、Home 和支持的系统应用共享设计 token、RRO/Car UI plugin。
- MediaSession mini player、Telecom/notification HUN 和受信车辆事件占位通道。
- 当前 AAOS AVD 的 product image、重启、多用户、多显示验收与回滚方式。

本轮不交付：

- 真实车速、挡位、车门和空调执行器接线。
- OTA 安装、Digital Key 开锁、V2X 信任判定的业务实现。
- Gateway 公共协议扩展、生产密钥或量产签名。

## 3. 任务链与释放规则

| Gate | Task | 工程意图 | 前置 | 计划状态 |
|---|---|---|---|---|
| H0 | TASK-043R1 | 通过目标镜像内置 immersive persistency overlay 消除双层系统栏 | CR-006 | VALIDATED / APPLIED |
| N0 | TASK-049 | 建立 AOSP checkout、AegisDrive product/device、平台签名和镜像构建入口 | CR-006 | IN_PROGRESS / SOURCE_SYNC_IN_PROGRESS |
| H1 | TASK-044 | 实现 Aegis Status Whisper、车辆首页与 Control Shelf 视觉原型 | TASK-043R1 VALIDATED | PROTOTYPE_ONLY |
| H2 | TASK-045 | 接入 Home/Maps/Media/Phone/Apps/Climate facets 与平台会话 | TASK-044 VALIDATED | HOLD |
| H3 | TASK-046 | 建立 shared tokens、per-target RRO 与必要 Car UI plugin | TASK-045 VALIDATED | HOLD |
| H4 | TASK-047 | 完成事件动效、昼夜/尺寸/旋钮/中文和驾驶限制表现 | TASK-046 VALIDATED | HOLD |
| H5 | TASK-048 | 构建产品镜像，完成重启、多用户、多显示和回滚验收 | TASK-047 VALIDATED | HOLD |

TASK-043 的探针工具链失败已封闭记录；TASK-043R1 使用目标镜像的官方 overlay 能力完成
等效前置并形成 dated evidence。TASK-044 已证明视觉方向，但未满足原生镜像定义。现按 CR-006
与产品负责人授权释放 TASK-049；H1/H2/H3/H4 必须在 native product gate 后重新验收。后续任务仍在
前置任务产生 dated evidence 后逐级释放，防止同时修改 Home、SystemUI 与所有应用。

## 4. 各阶段工作包

### H0：目标镜像与可定制面冻结

- 记录 AVD/product、Android 版本、build fingerprint、system user/foreground user。
- 导出 `com.android.systemui`、CarSystemUI 组件、system bar layout、overlayable resources、
  overlay 配置和窗口层级。
- 建立只改颜色/背景/尺寸的最小 RRO spike，证明目标资源能命中并能回滚。
- 记录 Maps/Media/Phone/Settings/Climate 实际 resolver 和是否使用 Car UI Library。
- 采集 build/boot/app-switch 基线；性能阈值只在测量方法确定后冻结。

退出条件：RRO spike 在 user 0 生效，重启仍生效；无效资源和不可覆盖项有明确清单；
原 SystemUI 可一键恢复。

### H1：持久系统壳层

- 在 SystemUI 官方扩展点上实现顶部 Status Whisper、底部 Control Shelf 与事件 overlay。
- 保留 notifications、Home/Back、HVAC、用户和安全窗口职责。
- 发布稳定 WindowInsetContract；Home 以实际 inset 修正遮挡。
- 不接 Gateway/VHAL 业务真值，只接平台时间、用户、网络和允许的系统状态。

退出条件：开机、Home、系统应用切换和重启均不出现样例黑条、双栏或内容遮挡。

### H2：应用场景接入

- 解析并接入车辆、地图、媒体、电话、应用五个 facets。
- Media 通过 MediaSession 投影 mini player；Phone 通过 Telecom/notification 投影来电和
  通话状态；Settings/Bluetooth 使用平台 intent。
- Climate 基本控制继续由 CarSystemUI/CarService 管理，不复制状态到 Home。
- resolver 缺失时 fail closed，并保证用户能返回 Home。

退出条件：五类应用可重复切换 20 轮，无白页、错误返回栈、重复导航栏或孤立页面。

### H3：跨应用 Theme Pack

- 将 Horizon Glass tokens 固化为共享资源。
- 为 SystemUI、Home、Media、Settings 等已确认目标建立独立 RRO。
- 只有 RRO 不能满足结构定制且目标支持时才引入 Car UI plugin。
- 对不可控制的第三方应用至少统一 system bar、launch background、inset 和转场。

退出条件：应用切换的颜色、工具栏、字体角色、焦点和启动背景连续；禁用任何单个 overlay
时都能恢复，不导致目标应用崩溃。

### H4：体验收敛与安全表现

- 完成 day/night、compact/standard/wide、中文、触控和旋钮焦点。
- 建立 OTA/DK/V2X `TrustedUiEvent` 的展示状态机与 preview fixture。
- 对 allow/restrict/service-loss 验证 CarUxRestrictions 的最严格表现。
- 系统事件不遮挡关键驾驶信息，不把 preview/stale/offline 显示为真实成功。

退出条件：设计文档中的十类画面矩阵完整，截图/录屏与状态来源一一对应。

### H5：产品镜像与系统验收

- 将 SystemUI extension、RRO、Car UI plugin、Aegis Home 纳入可复现 product image。
- 验证 system user 0 与前台用户、重启、默认 Home、overlay persistence。
- 验证主显示与 ClusterHome 独立布局，不用缩放主屏掩盖 cluster。
- 演练 overlay disable、CarSystemUI restore、default Home restore 和 AVD snapshot rollback。

退出条件：完整 release gate PASS、证据归档、实现/证据/状态提交分离并通过独立审计。

## 5. Definition of Done

| 维度 | 完成条件 |
|---|---|
| 品牌连续 | 顶/底样例黑栏消失，Home 与应用共享 Horizon Glass 语言 |
| 系统职责 | 通知、HVAC、Home/Back、用户、来电与安全提示未丢失 |
| 应用连续 | Maps/Media/Phone/Settings/Apps 只替换 Scene Stage，壳层持续 |
| 状态真实 | preview 明示；Gateway/VHAL 未接入时不声称真实成功 |
| 驾驶安全 | restriction 未知时最严格；行驶中无深层交互和无关动画 |
| 平台稳定 | 重启、多用户、多显示和 20 轮切换均通过 |
| 可回滚 | overlay、plugin、SystemUI、Home 和 image 均有独立回滚路径 |
| 可审计 | 每个任务有 dated evidence、manifest、changed paths 和独立重放 |

## 6. 风险与处理

| 风险 | 影响 | 处理 |
|---|---|---|
| RRO 目标资源不可覆盖 | 只能局部换肤 | H0 先冻结 overlayable 清单；动态部分使用官方 extension/plugin |
| SystemUI 运行在 user 0 | 前台用户看见错误状态 | user 0/前台用户分别验收 package、overlay 和 resolver |
| Google/第三方应用不可深度换肤 | 页面仍有风格跳变 | 不侵入业务；统一 system bars、inset、launch background 与转场 |
| SystemUI 崩溃影响整机 | 黑屏或失去导航 | 独立 product/AVD 快照、最小任务切片、原 SystemUI 回退 |
| Car UI plugin 版本耦合 | 系统应用启动失败 | 目标版本锁定、兼容性测试、plugin 可单独禁用 |
| 视觉层伪造业务完成 | 演示可信度受损 | 来源标签、状态机 guard、真实接线前仅显式 preview |
| 脏工作树并发变更 | 提交混入无关代码 | 每次只 stage 白名单路径；实现 Agent 使用任务 base commit |

## 7. Git 与项目管理规则

- 提交序列固定为：CR 授权 → 设计/计划 → 单任务实现 → 证据 → 状态更新。
- 不把 SystemUI、主题包和应用接入塞进一个 feature commit。
- 每个任务 `max_remediation_rounds = 2`；第三轮仍失败即暂停并输出根因报告。
- 当前 RM2、cloud-api、contracts 和 evidence 的并发脏改动均不属于本计划，不得 stage。
- 只有 dated evidence 才能把任务从 IMPLEMENTED 提升到 VALIDATED/ACCEPTED。

## 8. 与 OVB/Gateway 后续接线的关系

本计划先交付“可用的系统展示通道”，后续接线不会重做界面：

```text
OVB/VHAL ── door / gear / speed / HVAC ──→ VehicleStateRepository ──→ 车辆与系统壳层
Gateway Event Service ── OTA / DK / V2X ─→ TrustedUiEvent ──────────→ HUN/进度/风险反馈
```

这保证现在可以把前端打磨到 OEM 级，同时不拿模拟数据冒充真实车端闭环。
