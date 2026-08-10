# AegisTrust AAOS Cockpit UI 工程设计

Status: DESIGN_BASELINE_CANDIDATE

Owner: Gateway V2 / AAOS workstream

Task: TASK-024

Last updated: 2026-08-10

本文定义 AegisTrust Gateway V2 的车机展示层。它是实现输入，不是实现或验收证据。
新增 Android 依赖、公共 Presentation API 字段和运行时环境必须先经 TASK-025/CR 批准。

## 1. 设计裁决

当前 `apps/aaos-cockpit` 只是可构建的 Android Studio 工程壳，单一文本界面不能满足
演示需求。目标形态是原生 Android Automotive OS 应用：页面使用 Android Views 或
Jetpack Compose，车辆属性和驾驶限制使用 `android.car` 平台 API，AegisTrust 业务
事实只从 Gateway Presentation API 获取。

| 官方能力 | 本项目裁决 | 原因 |
|----------|------------|------|
| Android for Cars App Library (`androidx.car.app`) | 条件性可选 | 模板跨 Android Auto/AAOS，但公开分发受支持应用类别约束；安全治理 Cockpit 暂未获得类别批准 |
| 原生 AAOS + `android.car` | 当前主线 | 能实现展示型车机控制台，并能直接消费 VHAL 和 CarUxRestrictions；适合私有演示/系统应用路线 |
| AOSP Car UI Library / Automotive System UI | 本轮不采用 | 面向 OEM/系统镜像和资源 overlay；当前范围明确不制作定制 AAOS 系统镜像 |

版本、BOM、最低 API 和系统权限不在本文自行决定，必须由 CR 锁定。无论选择 Views
还是 Compose，下面的状态语义和安全边界保持不变。

## 2. 用户与演示目标

### 2.1 角色

- 驾驶员：行驶中只看必要状态，不执行深层交互。
- 驻车操作员：查看完整时间线和三业务域细节，发起经批准的演示操作。
- 审计/讲解人员：证明 Authority、执行、Evidence、Anchor、Settlement 和 Transition
  是同一 `operation_id` 的真实闭环。

### 2.2 展示成功标准

1. 观众能在 30 秒内理解“Cloud Permit → Gateway 本地复核 → 车端执行 → Evidence
   回传 → 链上/治理反馈”的闭环。
2. OTA、Digital Key、V2X 都能显示相同的权威阶段语言，同时保留各自领域信息。
3. offline、stale、DENY、BLOCKED、部分完成和无回执不会被渲染成绿色成功。
4. 行驶中自动进入低分心模式；任何输入源冲突或未知均采取最严格限制。
5. 所有终态能追溯到 Gateway 返回的时间、来源、operation 和 receipt 信息。

## 3. 信息架构

### 3.1 全局框架

固定顶部状态条显示：车辆速度/挡位/电量、Gateway 连接状态、数据新鲜度和当前时间。
主导航由首页、操作时间线、OTA、数字钥匙、V2X、安全实验室、诊断组成。行驶模式只
保留首页摘要和不可交互的高优先级提示。

### 3.2 首页

- 车辆状态条：VHAL 车速、挡位、电量、车门；不可用时显示“未知”，不得填充模拟值。
- Gateway 就绪卡：Gateway ID、在线/降级/离线、观测时间、数据来源。
- Authority 摘要：最近决策、Permit 有效期、控制状态和能力 epoch。
- OTA、DK、V2X 三域卡：最近 operation、当前阶段、终态真实性和待处理风险。
- 闭环轨迹：最近一次操作的七阶段压缩时间线。

### 3.3 操作时间线

统一阶段为：

```text
REQUESTED → AUTHORIZED → RECHECKED → EXECUTED → EVIDENCED
          → ANCHORED → SETTLED → TRANSITIONED
```

并非所有业务都必须经过每个可选阶段，但 UI 不得跳过或伪造阶段。每个节点显示
`operation_id`、领域、状态、观测时间、来源、receipt ID/摘要和失败原因。没有 receipt
的 ANCHORED/SETTLED/TRANSITIONED 只能显示“待验证”，不能显示已验证终态。

### 3.4 OTA 页面

- Release/manifest 标识、目标车辆和版本。
- Gate A（下载前）、Gate B（接受前）、Gate C（首次不可逆写前）状态。
- 包完整性、CEK/AEAD/hash 验证结果，只显示结果和摘要，不显示密钥。
- inactive slot、写入/校验/激活、rollback 与 install attestation。
- 撤销竞态或 Gate 失败时突出停止点，不能把下载完成等同于安装成功。

### 3.5 Digital Key 页面

- 在线/离线 lease 类型、动作、车辆/设备绑定、有效期。
- 离线 use-slot、单调 counter、剩余次数和最后 checkpoint。
- DeviceReceipt、GatewayReceipt、reconcile 与 settlement 状态。
- receipt 冲突显示 `DISPUTED`；lease `FROZEN` 时下一次动作显示被拒绝。

### 3.6 V2X 页面

- pseudonym、allocation epoch、counter 和有效期；默认脱敏显示。
- observation 数量、独立来源数、candidate/confirmed/expired 状态。
- 单源观察只能显示 candidate；调用者自报 trust/support count 不显示为可信事实。
- trust transition 及其对下一次权重的影响。

### 3.7 安全实验室

仅在驻车、CarUxRestrictions 允许、Gateway `interactive=true`、数据在线且新鲜、显式
demo profile 启用时可进入。所有演示动作必须走正式签名 operation 和 Gateway API；
禁止直写 Cloud、数据库、Simulator 或执行器。生产配置默认隐藏此入口。

### 3.8 诊断

只读显示 app/build 版本、Gateway endpoint 别名、配对证书指纹摘要、最近同步时间、
schema 版本、VHAL 属性可用性和最近错误。不得显示 token、私钥、CEK 或完整个人标识。

## 4. 驾驶限制与交互策略

交互许可使用三源合取，并采用最严格结果：

```text
can_interact = CarUxRestrictions 允许
               AND VHAL 确认驻车
               AND Gateway interactive=true
               AND Gateway online/fresh
```

安全实验室还需 `demo_profile=true`。任何源缺失、冲突、超时或解析错误均返回 false。
`CarUxRestrictionsManager` 是客户端 UX 限制的主来源；VHAL 车速/挡位是纵深防御；
Gateway `interactive` 是服务端边界，三者互不替代。

| 场景 | 内容 | 允许操作 |
|------|------|----------|
| 行驶 | 全局状态、三域摘要、关键告警 | 无深层导航、无滚动长列表、无业务动作 |
| 驻车且在线/新鲜 | 完整页面、筛选、详情、正式演示入口 | 仅任务明确授权的操作 |
| 驻车但 stale/offline | 缓存只读视图并显著标时 | 刷新/返回；禁止业务动作 |
| 状态未知或冲突 | “车辆状态不可确认”限制页 | 返回/诊断 |

旋钮、触控和返回键必须到达相同语义状态；关键操作需要清晰焦点和单次确认，禁止
依赖长按、隐藏手势或纯颜色表达。

## 5. 状态与视觉语言

### 5.1 状态真值

绿色“已验证”必须同时满足：`source=GATEWAY`、online、fresh、
`terminal_verified=true`，且终态拥有可追溯 receipt。客户端不基于事件名称自行推断
COMPLETED、ANCHORED 或 SETTLED。

| 状态 | 视觉语义 | 文案规则 |
|------|----------|----------|
| VERIFIED | 绿色 + 对勾 | “已验证”，附 receipt/时间 |
| IN_PROGRESS | 蓝色 + 进行图标 | 显示当前阶段，不预测成功 |
| PENDING/UNKNOWN | 灰色 + 空心图标 | 明确缺少什么事实 |
| BLOCKED/DENIED | 琥珀/红色 + 阻止图标 | 显示 Authority 或本地 gate 原因 |
| FAILED/DISPUTED | 红色 + 错误图标 | 显示失败阶段/冲突，不自动重写成功 |
| STALE/OFFLINE | 灰色遮罩 + 时间标记 | “历史快照”，任何成功状态降级为非实时 |

颜色必须配合图标和文字。时间统一显示本地可读时间，并保留 UTC/epoch 供详情复制。

### 5.2 新鲜度

客户端尊重 Gateway 返回的 `fresh_until`；旧 schema 缺少该字段时使用 CR 批准的保守
阈值。系统时钟异常、未来时间、逆序事件或 schema 不支持均进入 degraded/stale，
禁止业务交互。

## 6. 布局、无障碍与本地化

- Compact：约 1024×600，单列摘要，详情全屏切换。
- Standard：约 1280×720，主列表 + 详情双区。
- Wide：约 1920×1080，三域卡 + 时间线，限制最大阅读宽度。
- 不以固定像素假设屏幕；支持系统 density、窗口 inset、左右舵和横向主场景。
- 文本采用可缩放样式；焦点顺序、语义标签、对比度和 48dp 级可触目标在实现任务中
  通过自动化与人工检查验证。
- 首发中英文；业务状态码保留英文 canonical 值，并配本地化说明。
- 动画只用于状态连续性，驾驶中关闭非必要动画。

## 7. 页面状态模型

每页统一消费 `Loading | Content | Empty | Stale | Offline | Error | UnsupportedSchema`
状态，不能由各页面自行解释网络错误。切换页面保留已选 operation，但数据源更新时
必须重新验证 selection；已不存在的 operation 回到列表并提示。

| Connectivity | Vehicle mode | UI 模式 | Terminal rendering |
|--------------|--------------|---------|--------------------|
| ONLINE/FRESH | PARKED | 完整只读/授权操作 | 可显示 VERIFIED |
| ONLINE/FRESH | DRIVING | 低分心摘要 | 可显示 VERIFIED，但不可深交互 |
| STALE | 任意 | 历史快照 | 不显示实时绿色终态 |
| OFFLINE | 任意 | 缓存/无数据页 | 不显示实时绿色终态 |
| UNKNOWN/CONFLICT | 任意 | 最严格限制 | 禁止交互 |

## 8. 失败和恢复体验

- Gateway timeout：保留最近成功快照，立即标 stale，指数退避，不弹出循环对话框。
- 解析/schema 错误：显示“不支持的数据版本”，记录诊断，不局部猜测字段。
- VHAL 属性不可用：字段显示未知，交互策略视为不安全。
- CarUx service 不可用：进入行驶限制模式。
- receipt 缺失/不一致：显示待验证或争议，保留原始摘要供审计。
- App 进程恢复：先显示 loading/degraded，重新获取 Gateway 和车辆状态后才恢复交互。

## 9. 原型与实现边界

本设计不授权：升级 Gradle/AndroidX、引入 Compose/Car App Library、扩展公共 JSON、申请
系统级车辆权限、制作 OEM 系统镜像或向 Google Play 发布。TASK-025 必须先锁定这些
决策。预览/单元测试可用 fake repository；运行时验收必须使用真实 Gateway 进程、AAOS
AVD/设备和可审计的 VHAL 注入，不能用假数据截图冒充闭环。

## 10. 官方参考

- Android for Cars App Library 模板与类别：<https://developer.android.com/design/ui/cars/guides/templates/overview>
- Car App Library：<https://developer.android.com/training/cars/apps/library>
- AAOS templated app：<https://developer.android.com/training/cars/apps/automotive-os>
- Car hardware API：<https://developer.android.com/training/cars/apps/library/car-hardware-api>
- `CarUxRestrictionsManager`：<https://developer.android.com/reference/android/car/drivingstate/CarUxRestrictionsManager>
- `CarPropertyManager`：<https://developer.android.com/reference/android/car/hardware/property/CarPropertyManager>
- AOSP Car UI Library：<https://source.android.com/docs/automotive/hmi/car_ui>
- Automotive System UI：<https://source.android.com/docs/automotive/hmi/system_ui>
