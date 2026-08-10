# AegisDrive OEM HMI 壳层与应用接入设计

Status: APPROVED_FOR_IMPLEMENTATION

Owner: AAOS / Automotive HMI workstream

Parent: CR-006

Last updated: 2026-08-10

## 1. 设计目标

这套界面服务的是驾驶员，而不是后台流程讲解员。驾驶员的核心任务只有三类：快速确认
车辆状态、进入常用车载应用、在安全时处理系统事件。AegisDrive 的可信能力通过车辆和
系统的自然反馈被感知，不把 OTA、数字钥匙、V2X 的协议步骤写在主屏幕上。

一句话原则：**车是视觉主角，应用进入同一个舞台，系统壳层始终不离场。**

成功体验：

- 开机直接进入 AegisDrive 车辆首页，看不到 AOSP/Google 样例车机黑栏。
- 打开地图、媒体、电话或设置时，上下系统壳层不变，只替换中央内容场景。
- OTA 下载与安装以短时进度/完成提示出现；数字钥匙成功后车门和车锁有反馈；V2X 风险
  以道路警示出现。真实事件未接入前只能显示清晰标注的视觉预演。
- 空调、Home、地图、媒体、电话、应用列表始终在可预期位置，不要求用户返回某个 App
  才能操作系统。

## 2. 当前界面为何违和

当前屏幕不是“多了两块装饰黑边”，而是两个产品层同时存在：

| 层 | 当前所有者 | 当前表现 | 问题 |
|---|---|---|---|
| 顶栏 | AOSP CarSystemUI | 黑底、样例图标/用户 | 与车辆场景断裂，品牌和信息层级不统一 |
| 内容 | AegisDrive Home | 蓝色车辆舞台 | 已有产品语言，但底部安全区未与最终壳层冻结 |
| 底栏 | AOSP CarSystemUI | 黑底 HVAC + launcher icons | 图标、温度、导航与 Home 不属于同一视觉系统 |
| 右屏 | ClusterHome | 样例仪表 | 属于独立 cluster 波次，不用裁剪主屏来掩盖 |

不能靠 Home Activity 自己画一套上下栏解决，因为系统应用打开后那套栏会消失；也不能
直接隐藏 CarSystemUI，因为会连同通知、HVAC、系统导航和安全窗口一起丢失。

## 3. 视觉方向：Horizon Glass

视觉不是 Tesla、小米或 Apple 的像素复制，而是吸收它们共同的产品原则：低噪声、以
内容为主、常用控制稳定、状态反馈短而明确。AegisDrive 的识别点是“地平线玻璃”：车身
所在的地平线贯穿 Home、系统栏和应用转场，系统栏像同一块玻璃上的功能层。

### 3.1 色彩 token

| Token | 色值 | 用途 |
|---|---:|---|
| Horizon Blue | `#4DB6D9` | 主场景、选中态和品牌识别 |
| Deep Ocean | `#052F55` | 深色玻璃、底座、夜间承托 |
| Ceramic | `#F4FBFF` | 主文字和明亮表面 |
| Signal Cyan | `#56E3F2` | 焦点、活跃连接、轻量强调 |
| Success Mint | `#68E1B0` | 已验证的成功反馈 |
| Hazard Amber | `#FFB54A` | 风险、受限和需要注意的事件 |

失败红色属于系统语义色，不作为常驻品牌色。绿色仅用于已验证终态；preview、stale、
offline 或缺 receipt 时不得使用真实成功语义。

### 3.2 字体角色

- Display：轻字重，用于时间、温度和场景标题。
- Control：中等字重，用于 HVAC、导航 facet 和可操作控件。
- Body/Data：常规字重，用于状态、二级信息和短提示。

首轮使用系统 sans-serif 家族，不增加字体依赖；产品镜像阶段只有在许可证清晰时才引入
OEM 字体。中文数字和英文缩写必须保持基线对齐。

### 3.3 形态与材质

- 顶部 Status Whisper：视觉高度 44dp，弱玻璃背景或与当前场景同色渐变，不使用纯黑
  实心条。
- 底部 Control Shelf：视觉高度 84dp；两侧 HVAC、中间五个 facet，深海蓝 72% 玻璃，
  选中项使用浅色浮岛而不是一排相同圆形图标。
- 圆角只用于浮岛、事件卡和可点击控件；不把每段文字都装进卡片。
- 3D 车辆保持首页中心，系统提示不得长期遮挡车身关键部位。
- 主屏所有内容以 SystemUI 发布的 inset 为准，不使用截图尺寸硬编码。

## 4. 整体布局

```text
┌────────────────────────────────────────────────────────────────────┐
│  09:41   P   76%             Aegis · 在线              🔔  驾驶员 │  Status Whisper
├────────────────────────────────────────────────────────────────────┤
│                                                                    │
│                    Scene Stage                                     │
│       车辆 3D / 地图 / 媒体 / 电话 / 设置 / 应用列表               │
│                                                                    │
│              [短时事件卡：进度 / 车锁 / 风险]                      │
│                                                                    │
├────────────────────────────────────────────────────────────────────┤
│  21°  −  +     车辆   地图   媒体   电话   应用      −  +  21°   │  Control Shelf
└────────────────────────────────────────────────────────────────────┘
```

Status Whisper 和 Control Shelf 由 SystemUI 所有；Scene Stage 由当前前台 Activity 所有。
技术上可以是不同窗口，视觉上必须共享背景色、inset、token 和过渡时间。

主显示和 ClusterHome 是两个显示域。主显示整改不得通过缩放或裁剪来隐藏右侧 cluster；
TASK-048 单独验证多显示器布局。

## 5. 应用如何自然接入

### 5.1 接入规则

1. 应用不被塞进 Home 的 WebView 或卡片容器；通过平台 intent/facet 作为正式前台场景。
2. 系统壳层持续存在；场景切换只替换中间内容。
3. 能通过 Car UI Library/RRO 定制的应用使用同一 Theme Pack；不能深度定制的第三方
   地图至少遵守安全区、系统栏颜色和转场合同。
4. 跨应用状态通过 MediaSession、Telecom、Notification、CarService 等平台合同传递，
   不读取应用私有数据库。
5. 驾驶中是否可交互由 CarUxRestrictions 决定，不用挡位或速度单独猜测。

### 5.2 应用矩阵

| 应用/能力 | 入口 | Home 上的自然呈现 | 全屏场景 | 跨应用系统反馈 |
|---|---|---|---|---|
| 车辆 Home | Home facet | 3D 车辆、续航、门锁、充电/照明 | 车辆控制详情（驻车） | 车锁 pulse、车门局部高亮 |
| Maps | 地图 facet / 导航 intent | 下一转向或目的地摘要 | 地图占满 Scene Stage | 顶栏导航提示、返回 Home 保留路线 |
| Media | 媒体 facet | 封面/曲名的轻量摘要 | AOSP/OEM Media 页面 | 底座 mini player、方向盘/旋钮控制 |
| Phone | 电话 facet / Telecom | 无常驻流程卡 | 联系人/拨号/通话页面 | 来电 HUN、通话 chip、静音/挂断 |
| Settings | 应用列表 / 快捷设置 | 仅必要快捷项 | 统一工具栏的系统设置 | 保存结果用轻提示，不复制设置状态 |
| Bluetooth | 快捷设置 / Settings | 连接设备摘要 | 系统 Bluetooth 设置 | 连接状态进入顶栏 |
| Climate | Control Shelf | 目标温度和风量摘要 | Climate overlay/详情 | 始终保留基本温度控制 |
| OTA | 系统事件，无常驻 facet | 有更新时显示短卡 | 仅驻车时进入详情 | 下载进度、安装预约、完成/失败通知 |
| Digital Key | 靠近/解锁事件 | 车门区域反馈 | 必要时进入钥匙管理 | 授权中、已解锁、被拒绝 HUN |
| V2X | 风险事件 | 道路方向琥珀提示 | 驻车时查看可信详情 | 到期自动消失，不形成常驻红色告警 |

### 5.3 应用切换动效

- facet 选中：180ms 颜色/位置过渡。
- 场景替换：260ms opacity + 轻微横向位移；不缩放整屏。
- 车辆事件：420ms 局部 pulse，随后回到稳定态。
- 驾驶中关闭非必要景深、背景漂移和循环动画。

不使用启动页白闪。无法控制启动 window 的应用，通过 product theme/RRO 提供匹配的
window background；无法覆盖时使用上一场景保持帧，直到新窗口首帧就绪。

## 6. SystemUI 设计

### 6.1 Status Whisper

左侧是驾驶必要状态（时间、挡位、续航/电量），中间是导航或 Aegis trust 状态的单一
上下文槽，右侧是连接、通知和用户。顶栏不展示完整 Gateway 协议、operation ID 或证据
链；详细审计信息只在驻车诊断页出现。

Heads-up notification 优先级：

1. 车辆/道路安全与来电。
2. Digital Key 访问结果。
3. OTA 安装结果或需要用户预约。
4. 普通媒体/连接通知。

同一时刻只出现一个主 HUN，低优先级事件进入 notification shade。

### 6.2 Control Shelf

固定区域：左温度、中央 facets、右温度/语音。中央默认五项：车辆、地图、媒体、电话、
应用。当前应用以连续浮岛标识；没有解析器的 facet 不出现，不用失效按钮占位。

Home/Back/Recents 的平台职责必须保留，可映射到产品图标或旋钮动作，但不得移除 Android
可恢复路径。Climate 快捷控制继续由 CarSystemUI/CarService 边界实现，Home 不保有第二份
温度真值。

## 7. Car UI Theme Pack

主题包分三层：

1. Shared tokens：颜色、尺寸、字体角色、圆角、焦点环、inset 与 motion。
2. Per-target RRO：CarSystemUI、CarLauncher、Media、Settings 等目标包的资源覆盖。
3. Car UI plugin：仅当 RRO 无法改变组件结构且目标应用通过 Car UI plugin contract 时
   使用；作为 product package 预装，不做运行时下载。

RRO 只改资源值，不能承载业务代码。动态 mini player、HUN 编排和 facet routing 位于
SystemUI extension；Gateway/VHAL 状态转换位于各自 adapter/repository。

## 8. 安全、驾驶限制与真实性

- SystemUI 是展示与路由层，不是 Authority 或车辆执行器。
- 物理真值（车门、挡位、车速）后续只从 VHAL 获得。
- OTA、Digital Key、V2X 只从受信 Gateway event service 获得。
- `CarUxRestrictions` 不可用时进入最严格模式：仅保留必要信息和返回路径。
- preview fixture 必须显示 `视觉预演`，不能触发系统 success 色或改变物理真值。
- 通知内容不显示密钥、token、完整设备标识或未经脱敏的 pseudonym。

## 9. 多显示、尺寸与本地化

首要验收尺寸是当前 1408×792 主显示；同时覆盖 compact、standard、wide。ClusterHome
由独立 display area 管理，不作为主屏布局的一部分。所有尺寸使用 dp、window inset 和
资源维度，不从截图像素推导。

首发中文，状态码可保留英文 canonical 值。触控目标至少 48dp；颜色必须有图标/文字
冗余；旋钮焦点顺序遵循视觉顺序。左右舵通过资源 overlay 改变优先控件位置。

## 10. 验收画面清单

每个画面都要有 parked、restricted（如果适用）、day、night 证据：

1. 车辆 Home 默认态。
2. 地图导航态。
3. 媒体播放态及 mini player。
4. 来电和通话态。
5. Settings/应用列表。
6. OTA 下载、待安装、完成/失败。
7. Digital Key 授权中、解锁、拒绝。
8. V2X 风险出现、确认、过期。
9. offline/stale/unsupported。
10. user 0/前台用户重启与多显示器。

## 11. 官方实现依据

- Automotive System UI：<https://source.android.com/docs/automotive/hmi/system_ui>
- Runtime Resource Overlay：<https://source.android.com/docs/core/runtime/rros>
- Car UI Library：<https://source.android.com/docs/automotive/hmi/car_ui>
- Car UI plugins：<https://source.android.com/docs/automotive/hmi/car_ui/plugins>
- Car UI customization：<https://source.android.com/docs/automotive/hmi/car_ui/customize>
- AAOS Media customization：<https://source.android.com/docs/automotive/hmi/media>
- CarUxRestrictions：<https://developer.android.com/reference/android/car/drivingstate/CarUxRestrictions>

