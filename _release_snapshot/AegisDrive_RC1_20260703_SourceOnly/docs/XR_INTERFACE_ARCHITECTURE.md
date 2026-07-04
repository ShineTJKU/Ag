# AegisDrive XR 界面架构设计文档

> 版本：v1.0 | 日期：2026-06-21 | 面向：前端开发工程师、3D 引擎工程师、架构评审
> 作者：XR Interface Architect（空间界面架构师）
> 定位：在**不改变业务流程和工作逻辑**的前提下，从 XR 空间交互视角重构 3D 网页界面

---

## 目录

1. [设计哲学](#1-设计哲学)
2. [当前架构诊断](#2-当前架构诊断)
3. [四层空间架构](#3-四层空间架构)
4. [空间布局重构](#4-空间布局重构)
5. [相机与舒适度系统](#5-相机与舒适度系统)
6. [多模态交互范式](#6-多模态交互范式)
7. [视觉效果管线重构](#7-视觉效果管线重构)
8. [数据可视化层升级](#8-数据可视化层升级)
9. [TrustFlow 流程控制](#9-trustflow-流程控制)
10. [Manager 层改动清单](#10-manager-层改动清单)
11. [WebGPU 渐进迁移路径](#11-webgpu-渐进迁移路径)
12. [分阶段实施计划](#12-分阶段实施计划)
13. [不改什么（红线）](#13-不改什么红线)
14. [验收标准](#14-验收标准)

---

## 1. 设计哲学

### 1.1 核心原则：沉浸优先，信息按需

当前界面的根本问题是 **3D 场景被面板挤占**。在 XR 空间界面设计中，核心原则是：

- **沉浸优先**：3D 场景占据全视口，信息层浮于其上，而非挤占其旁
- **按需浮现**：信息面板仅在交互触发时出现，平时不遮挡空间
- **空间锚定**：UI 元素锚定在 3D 空间中的对象位置，而非固定在屏幕像素
- **渐进披露**：距离越近，信息越详细（proximity-based progressive disclosure）
- **舒适度约束**：所有相机运动必须遵守 XR 晕动症防护阈值

### 1.2 不改变业务逻辑

本设计**不改变**以下内容：
- TrustFlow 19 阶段流程的业务含义（含区块链前置注册 + Gateway 查链校验 4 阶段）
- API 调用和数据来源（Go Cloud API）
- Pinia Store 的数据模型
- 11 Manager 的初始化顺序和职责划分
- 路由结构和页面功能

**只改变**信息的呈现方式和交互体验。

---

## 2. 当前架构诊断

### 2.1 严重问题（Critical）

| # | 问题 | 影响 | XR 诊断 |
|---|------|------|---------|
| C1 | 3D 场景被 20/60/20 三列布局限制 | 空间沉浸感被面板切割，60% 宽度不足 | 空间存在感断裂 |
| C2 | 所有 TSL 着色器禁用（FLOW_ANIMATION_DISABLED） | hologram/scan/glow/aggregate 全关 | 核心视觉效果缺失，节点失去辨识度 |
| C3 | CSS2D 标签是平面 2D 覆盖层 | 标签不随深度变化，不随距离淡隐 | 空间一致性破坏 |
| C4 | ComponentDetailDialog 是模态覆盖层 | 点击热点弹出 2D 模态，切断 3D 场景 | 空间沉浸中断 |
| C5 | WebGPU 被硬编码禁用 | EffectComposer 依赖 WebGL ShaderMaterial | 性能上限被锁 |

### 2.2 需要改进（Warning）

| # | 问题 | 影响 | XR 诊断 |
|---|------|------|---------|
| W1 | 热点仅 3 个（gateway/tbox/adas） | 车辆部件交互点过少 | 发现性不足 |
| W2 | TrustFlow 仅自动循环（41s） | 用户无法控制进度 | 控制感缺失 |
| W3 | SSAO 在高质量档也禁用 | 深度感知弱 | 空间深度损失 |
| W4 | 粒子池仅 36 InstancedMesh | 数据视觉密度低 | 数据-视觉映射不足 |
| W5 | 6.5s 电影式启动序列 | 首次体验好，重复访问拖慢 | 需可跳过 |

### 2.3 做得好（保留）

| # | 优点 | 说明 |
|---|------|------|
| G1 | 域分组相机聚焦 | 19 phases → 4 domains，减少镜头飞行 |
| G2 | 11 Manager 模式 | 清晰关注点分离 |
| G3 | 质量 3档（high/medium/low） | 设备自适应 |
| G4 | OrbitControls 极角约束 | 0.16-0.46 PI 防晕动 |
| G5 | FlyTo easeInOutCubic | 1500ms 缓动 |
| G6 | 14 安全节点城域场景 | CityRoadDemoSceneManager |
| G7 | 可见性暂停 | document.hidden 停渲染 |

---

## 3. 四层空间架构

整个界面重构为 4 层叠加架构，从底层到顶层：

```
┌─────────────────────────────────────────────────────────┐
│ Layer 4: Comfort & Performance                          │
│   Camera limits, fly easing, quality tiers, lazy load   │
├─────────────────────────────────────────────────────────┤
│ Layer 3: Multimodal Interaction                         │
│   Click/hover, proximity focus, domain jump, flow ctrl  │
├─────────────────────────────────────────────────────────┤
│ Layer 2: Spatial HUD Overlay                            │
│   Floating metrics, status tags, flow strip, controls   │
├─────────────────────────────────────────────────────────┤
│ Layer 1: Immersive Canvas                               │
│   Full-viewport 3D scene, shader effects, environment   │
└─────────────────────────────────────────────────────────┘
```

### 3.1 Layer 1 — 沉浸画布层

- 3D 场景占据 **100% 视口**，无边栏挤压
- 车辆模型 + 14 安全节点 + 城域环境
- TSL 着色器驱动的视觉效果（hologram, scan, flow, glow）
- 粒子流系统升级（密度 ×4）
- 后处理链：Render → Bloom → SSAO(ON) → Outline → FXAA → Output

### 3.2 Layer 2 — 空间 HUD 覆盖层

- **不是固定面板**，而是 HTML 元素浮于 3D 场景之上
- 顶部 HUD 条：关键指标（在线车辆、活跃任务、Besu 状态）+ TrustFlow 进度条
- 底部 HUD 条：域选择器（4 个域图标）+ 流程控制（播放/暂停/步进/速度）
- 状态标签：锚定在 3D 节点位置，随相机运动保持位置，按距离淡隐
- 左侧边栏：鼠标悬停到屏幕左边缘时滑出，显示系统能力域卡片
- 右侧边栏：点击节点时在节点附近浮现，显示运行时指标

### 3.3 Layer 3 — 多模态交互层

- 点击 + 悬停（保留现有 Raycaster）
- 近距聚焦区：相机距离节点 <15 时自动高亮，<8 时自动浮现详情
- 域跳转：键盘 [1]-[4] 快捷键直接跳转到对应域
- 流程控制：用户可暂停/步进/跳域/调速 TrustFlow
- 空间详情面板：3D 位置锚定的浮动面板，替代模态对话框

### 3.4 Layer 4 — 舒适度与性能层

- 相机极角约束：0.1-0.5 PI（略放宽以增加俯仰自由度）
- FlyTo 缓动升级：easeInOutCubic → easeOutQuart（落地更柔和）
- 域切换 FlyTo 持续时间：2000ms（放慢以减少晕感）
- 质量 3档保留，SSAO 在高质量档启用
- 节点懒加载：远处节点使用简化几何体，近处才加载完整模型
- 启动序列可跳过：首次 6.5s，后续 2s 快速加载

---

## 4. 空间布局重构

### 4.1 当前布局 → 目标布局

**当前**（DashboardLayout.vue 三列布局）：
```
┌──────────────────────────────────────────┐
│              HeaderBar 60px               │
├────────┬──────────────────┬──────────────┤
│ Left   │   Center 60%     │  Right 20%   │
│ 20%    │   3D Scene       │  Ops Panel   │
│ Sys    │   (confined)     │  Runtime      │
│ Rail   │                  │  Metrics      │
├────────┴──────────────────┴──────────────┤
│           Flow Strip (bottom)             │
└──────────────────────────────────────────┘
```

**目标**（ImmersiveLayout.vue 全视口布局）：
```
┌──────────────────────────────────────────┐
│  Top HUD: Metrics + Flow Progress        │  ← 半透明，80px
├──────────────────────────────────────────┤
│                                          │
│         3D Scene — Full Viewport         │  ← 占满视口
│                                          │
│  ┌─────┐                     ┌──────┐   │
│  │Left │   (hover slide)     │Right │   │  ← 按需浮现
│  │Side │                     │Panel │   │
│  └─────┘                     └──────┘   │
│                                          │
├──────────────────────────────────────────┤
│  Bottom HUD: Domain Selector + Controls  │  ← 半透明，60px
└──────────────────────────────────────────┘
```

### 4.2 布局实现要点

1. **DashboardLayout.vue** 改为 ImmersiveLayout.vue
2. 3D 场景容器改为 `position: absolute; inset: 0` 全视口
3. 左侧边栏：`position: fixed; left: 0; transform: translateX(-100%)` → hover 时 `translateX(0)`，带 300ms transition
4. 右侧面板：点击节点时在节点 3D 投影位置附近浮现，不是固定右侧
5. 顶部 HUD：`position: fixed; top: 0; width: 100%` 半透明背景 `rgba(5,10,20,0.7)`
6. 底部 HUD：`position: fixed; bottom: 0; width: 100%` 半透明背景
7. Flow Strip 移入底部 HUD 中央

### 4.3 信息组织 — 渐进披露

| 层级 | 触发条件 | 显示内容 |
|------|----------|----------|
| L0 隐匿 | 默认状态 | 仅 3D 场景 + 顶部/底部 HUD |
| L1 近距 | 相机距节点 < 15 | 节点名称标签 + 状态色 |
| L2 聚焦 | 相机距节点 < 8 或悬停 | 节点指标摘要面板 |
| L3 详情 | 点击节点 | 完整详情浮动面板 |
| L4 系统 | 鼠标触及左边缘 | 系统能力域卡片（4域） |

---

## 5. 相机与舒适度系统

### 5.1 当前配置 vs 目标配置

| 参数 | 当前 | 目标 | 原因 |
|------|------|------|------|
| FOV | 45 | 50 | 45° 偏窄，50° 更自然但不超过 60°（XR 晕动阈值） |
| 初始位置 | (42,18,48) | (28,12,32) | 更近的初始位置增强即时存在感 |
| 极角范围 | 0.16-0.46 PI | 0.10-0.50 PI | 略放宽俯仰自由度，仍在安全区间 |
| FlyTo 持续时间 | 1500ms | 2000ms | 放慢域切换飞行，减少晕感 |
| FlyTo 缓动 | easeInOutCubic | easeOutQuart | 落地更柔和，起速一致 |
| OrbitControls damping | 0.05 | 0.08 | 略增阻尼感，更稳定的观察体验 |
| 距离范围 | 12-92 | 10-80 | 近距可更近（10）以触发近距聚焦 |

### 5.2 近距聚焦区定义

```
距离范围    行为
────────────────────────────────────────
> 20        无自动行为，仅 OrbitControls 自由浏览
10-20       Outline 高亮 + 节点名称 CSS2D 标签显现
5-10        指标摘要面板浮现（半透明，锚定节点投影位置）
< 5         完整详情面板浮现
```

### 5.3 域切换相机目标（保留现有）

| 域 | 相机目标 | 距离 | 高度 | 变化 |
|----|----------|------|------|------|
| idle | vehicle_gateway | 22 | 10 | 无 |
| cloud | cloud_service + frontend_console | 18 | 7 | 无 |
| vehicle | vehicle_gateway + vehicle_ecu | 14 | 5 | 无 |
| blockchain | evidence_hash_chain + merkle_root | 18 | 7 | 无 |

域切换目标位置**完全保留**，仅 FlyTo 参数调整（时间 2000ms + easeOutQuart）。

---

## 6. 多模态交互范式

### 6.1 保留的交互

- **Raycaster 拾取**：点击/悬停检测保留
- **Click vs Drag 区分**：5px² 阈值保留
- **OrbitControls**：旋转/平移/缩放保留（缩放禁用改为启用但限速）

### 6.2 新增交互

#### 6.2.1 近距自动聚焦

```typescript
// CameraManager 新增方法
updateProximityFocus(): void {
    const cameraPos = this.camera.position
    const focusTargets = this.sceneStore.focusTargets
    
    for (const target of focusTargets) {
        const distance = cameraPos.distanceTo(target.position)
        
        if (distance < 5) {
            this.sceneStore.setDetailLevel(target.id, 'full')
        } else if (distance < 10) {
            this.sceneStore.setDetailLevel(target.id, 'summary')
        } else if (distance < 20) {
            this.sceneStore.setDetailLevel(target.id, 'label')
        } else {
            this.sceneStore.setDetailLevel(target.id, 'none')
        }
    }
}
```

#### 6.2.2 域跳转快捷键

| 快捷键 | 域 | 相机目标 |
|--------|-----|---------|
| `[1]` | idle | vehicle_gateway |
| `[2]` | cloud | cloud_service + frontend_console |
| `[3]` | vehicle | vehicle_gateway + vehicle_ecu |
| `[4]` | blockchain | evidence + merkle + besu |
| `[Space]` | 播放/暂停 TrustFlow | — |
| `[→]` | 下一步 phase | — |
| `[←]` | 上一步 phase | — |
| `[Q]` | 降质量档 | — |
| `[E]` | 升质量档 | — |

#### 6.2.3 空间详情面板

替代 ComponentDetailDialog.vue 模态对话框：

- 面板位置锚定到被点击节点的 3D 投影位置
- 面板跟随相机轻微偏移（保持可见但不遮挡节点）
- 相机移动超过阈值时面板淡隐
- 面板内容：节点名称 + 状态 + 指标 + 关联数据
- 面板样式：半透明玻璃效果（`backdrop-filter: blur(12px)`）

#### 6.2.4 热点扩展

从 3 个热点扩展到 8+：

| # | 热点 | 位置 | 业务对应 |
|---|------|------|---------|
| 1 | gateway | 车顶中部 | 安全网关 |
| 2 | tbox | 车内中控 | TBOX 通信终端 |
| 3 | adas | 前方传感器组 | ECU 目标单元 |
| 4 | ecu | 车底电子控制 | 车辆 ECU |
| 5 | slot_a | 左侧 | A/B Slot A（active） |
| 6 | slot_b | 右侧 | A/B Slot B（inactive） |
| 7 | cloud_node | 上方云端 | Cloud API 服务 |
| 8 | besu_validator | 远侧 | Besu 验证者节点 |

每个热点保留呼吸动画（0.5Hz normal / 1.5Hz upgrading）和状态颜色。

---

## 7. 视觉效果管线重构

### 7.1 TSL 着色器重新启用计划

当前所有 TSL 着色器因 `FLOW_ANIMATION_DISABLED` 标记而被注释。重新启用需要解决 TypeScript 类型安全问题。

| 着色器文件 | 功能 | 启用条件 | 优先级 |
|------------|------|----------|--------|
| `hologram.tsl.ts` | 节点全息投影（扫描线+高亮带+边缘发光） | 类型安全修复 | P1 |
| `digitalScan.tsl.ts` | 启动扫描效果 | 类型安全修复 | P2 |
| `flowLight.tsl.ts` | 粒子流光路径 | 类型安全修复 | P1 |
| `breathingGlow.tsl.ts` | 热点呼吸发光 | 类型安全修复 | P1 |
| `particleAggregate.tsl.ts` | 粒子聚合效果 | 类型安全修复 | P2 |

### 7.2 类型安全修复策略

TSL 着色器在 Three.js 0.166 中使用 `Fn` / `tslFn` 模式。类型问题的根本原因是 TSL 节点类型与 TypeScript 严格模式的冲突。

**修复方案**：

1. 为每个着色器函数添加完整的 TSL 类型声明
2. 使用 `as any` 绕过不兼容的 TSL 内部类型（最小侵入）
3. 保留 WebGL2 兼容性 — 不依赖 WebGPU 特性
4. 着色器仅在高质量档启用，中低档使用简化替代

### 7.3 后处理链升级

| 档位 | 后处理链 | 变化 |
|------|----------|------|
| high | Render → Bloom → **SSAO(ON)** → Outline → **SMAA** → Output | SSAO 启用，FXAA→SMAA |
| medium | Render → Bloom → Outline → FXAA → Output | SSAO OFF（不变） |
| low | Render → Output | 无后处理（不变） |

### 7.4 SSAO 启用参数

```typescript
// EffectManager — high quality SSAO config
const ssaoPass = new SSAOPass(scene, camera, width, height)
ssaoPass.kernelRadius = 8        // 默认 8
ssaoPass.minDistance = 0.005     // 最小检测距离
ssaoPass.maxDistance = 0.1       // 最大检测距离
ssaoPass.output = SSAOPass.OUTPUT.Default
```

---

## 8. 数据可视化层升级

### 8.1 粒子系统升级

| 参数 | 当前 | 目标 | 原因 |
|------|------|------|------|
| 流光粒子数 | 100 | 400 | 数据密度 ×4 |
| 聚合粒子数 | 220 | 500 | 启动聚合更壮观 |
| InstancedMesh 池 | 36 | 150 | 同时激活更多数据包路径 |
| 粒子纹理 | Canvas径向渐变 | 保留 | 已够好 |
| 混合模式 | AdditiveBlending | 保留 | 发光效果好 |

### 8.2 数据驱动粒子颜色

```typescript
// DataMapper 新增方法
mapUpgradeFlowColor(flow: UpgradeFlowState): Color {
    switch (flow.stage) {
        case 'download':  return new Color('#00D4FF')  // cyan — 数据下载
        case 'install':   return new Color('#FFB800')  // amber — 安装中
        case 'verify':    return new Color('#00FF88')  // green — 验证
        case 'reboot':    return new Color('#FF3366')  // red — 重启
        default:          return new Color('#6b8aab')  // gray
    }
}
```

### 8.3 流光路径动态化

当前流光路径是固定 CatmullRomCurve3。升级为：

- 活跃 phase 的路径更亮、粒子更密
- 非活跃 phase 的路径暗淡、粒子稀疏
- 域切换时路径颜色过渡（300ms）
- FLOW_ANIMATION_DISABLED 标记移除，所有流光动画恢复

---

## 9. TrustFlow 流程控制

### 9.1 当前 vs 目标

| 特性 | 当前 | 目标 |
|------|------|------|
| 进度控制 | 仅自动循环 | 播放/暂停/步进/跳域 |
| 速度 | 固定 1x | 0.5x / 1x / 2x / 4x |
| 域跳转 | 仅通过相机聚焦 | 键盘快捷键 [1]-[6] |
| Phase 信息 | 仅 sceneStore.trustFlowMessage | Phase 名称 + 进度百分比 + 剩余时间 |

### 9.2 流程控制 UI

底部 HUD 中央区域：

```
┌──────────────────────────────────────────────────────────────┐
│  [1][2][3][4]   ◀ ▶ ▶▶  ⏯  1x▶2x▶4x   Phase: 7/19           │
│  idle cloud vehicle blockchain                                 │
│  ● ○ ○ ○                                                      │
└──────────────────────────────────────────────────────────────┘
```

- 域选择器：4 个图标按钮，当前域高亮
- 播放控制：暂停/播放、前进一步、跳到下一域
- 速度控制：循环切换 0.5x → 1x → 2x → 4x
- 进度指示：当前 phase 编号和域进度圆点

### 9.3 SceneStore 扩展

```typescript
// scene.store.ts 新增字段
interface SceneState {
    // ...existing fields...
    
    // 新增流程控制
    flowPlaybackState: 'playing' | 'paused' | 'stepping'
    flowSpeed: 0.5 | 1 | 2 | 4
    currentDomainIndex: number   // 0-3
    currentPhaseIndex: number    // 0-18
    phaseProgress: number        // 0-1
    phaseRemainingTime: number   // ms
}
```

---

## 10. Manager 层改动清单

### 10.1 改动映射

| Manager | 改动类型 | 详情 |
|---------|----------|------|
| RendererManager | 参数调整 | FOV 45→50，pixelRatio 上限不变 |
| SceneManager | 无改动 | 层级结构保留 |
| CameraManager | 参数+功能 | FOV/极角/缓动调整；新增 proximityFocus；FlyTo 时间/缓动调整 |
| LightManager | 无改动 | 灯光配置保留 |
| ModelManager | 无改动 | 加载器配置保留 |
| HotspotManager | 扩展 | 3→8+ 热点；CSS2D 标签加距离淡隐 |
| ParticleManager | 参数升级 | 粒子数 ×4；InstancedMesh 池 36→150 |
| AnimationManager | 功能扩展 | 启动序列可跳过；TrustFlow 速度控制 |
| EffectManager | 配置升级 | SSAO high档启用；FXAA→SMAA |
| EventManager | 功能扩展 | 新增键盘事件监听（域跳转快捷键） |
| DataMapper | 功能扩展 | 新增 flowColor 映射；移除 FLOW_ANIMATION_DISABLED |
| TrustFlowAnimationManager | 功能扩展 | 支持暂停/步进/调速/域跳转 |
| CityRoadDemoSceneManager | 无改动 | 14 节点配置保留 |

### 10.2 新增模块

| 模块 | 职责 |
|------|------|
| SpatialHUDManager | 管理 HTML HUD 元素的 3D 位置锚定和距离淡隐 |
| ProximityFocusManager | 计算相机与节点的距离，触发渐进披露层级 |
| FlowControlManager | 管理 TrustFlow 播放/暂停/步进/调速状态 |

---

## 11. WebGPU 渐进迁移路径

### 11.1 当前阻塞原因

WebGPU 被禁用是因为 EffectComposer 的 ShaderMaterial（FXAA/OutlinePass/SSAO）不兼容 WebGPU。

### 11.2 渐进迁移路径

| 阶段 | 目标 | 方法 |
|------|------|------|
| Phase 1 | WebGL2 + TSL 着色器修复 | 保持 WebGL2，修复 TSL 类型安全，重新启用着色器 |
| Phase 2 | WebGL2 + SSAO | 高质量档启用 SSAO，FXAA→SMAA |
| Phase 3 | WebGPU 渲染器测试 | 创建 WebGPU 分支，替换 EffectComposer 为 WebGPU 版本 |
| Phase 4 | WebGPU 生产就绪 | EffectComposer 完全迁移到 WebGPU Compute Pipeline |

**Phase 1-2 是本轮实施范围。Phase 3-4 是未来规划。**

---

## 12. 分阶段实施计划

### Phase 1：沉浸布局重构（1-2 天）

1. 修改 DashboardLayout.vue → ImmersiveLayout.vue
2. 3D 场景容器改为全视口定位
3. 创建 TopHUD / BottomHUD Vue 组件
4. 左侧边栏改为 hover 滑出
5. 右侧面板改为按需浮现（替代固定面板）

### Phase 2：交互升级（1 天）

1. CameraManager 参数调整（FOV/极角/缓动/距离）
2. 新增 ProximityFocusManager
3. 热点扩展 3→8+
4. 键盘快捷键域跳转
5. 空间详情面板替代模态对话框

### Phase 3：视觉效果修复（1-2 天）

1. TSL 着色器类型安全修复
2. 移除 FLOW_ANIMATION_DISABLED
3. 重新启用 hologram/flowLight/breathingGlow
4. SSAO high档启用
5. FXAA→SMAA 升级

### Phase 4：数据密度升级（1 天）

1. 粒子数量升级（×4）
2. InstancedMesh 池扩展
3. DataMapper flowColor 映射
4. 流光路径动态化

### Phase 5：流程控制（1 天）

1. SceneStore 新增流程控制字段
2. FlowControlManager 创建
3. TrustFlowAnimationManager 支持暂停/步进/调速
4. Bottom HUD 流程控制 UI

### Phase 6：启动优化（0.5 天）

1. 启动序列可跳过（首次完整，后续快速）
2. Boot progress 进度条优化

---

## 13. 不改什么（红线）

以下内容**绝不修改**：

| 类别 | 具体内容 |
|------|----------|
| 业务流程 | TrustFlow 19 阶段的业务含义和顺序（含区块链前置注册 + Gateway 查链校验 4 阶段） |
| 数据来源 | Go Cloud API 的接口和数据结构 |
| 后端逻辑 | Cloud API / Gateway / Besu 任何代码 |
| Store 数据模型 | Pinia Store 的数据字段和 API 调用 |
| Manager 初始化顺序 | 11 Manager 的固定初始化链 |
| 节点位置 | CityRoadDemoSceneManager 14 节点的 3D 位置 |
| 城域场景 | city_road_aegisdrive.glb 环境模型 |
| 安全要求 | 不展示 key_material / raw key / token 的红线 |
| 权限体系 | RBAC 权限码和前端权限判断逻辑 |
| 路由结构 | Vue Router 的页面路由定义 |
| 验收红线 | 下一步任务提示词中所有 20+ 验收红线 |

---

## 14. 验收标准

### 14.1 XR 界面验收

| # | 标准 | 量化指标 |
|---|------|----------|
| XR-1 | 3D 场景占满视口 | Canvas 容器 width=100%, height=100% |
| XR-2 | 信息面板按需浮现 | 左侧边栏默认隐藏，右侧面板仅点击时出现 |
| XR-3 | 近距聚焦生效 | 距离 < 15 节点自动高亮 |
| XR-4 | 域快捷键可用 | [1]-[4] 键跳转到对应域，相机 FlyTo 正确 |
| XR-5 | 空间详情替代模态 | 点击节点不弹模态，浮动面板在 3D 位置 |
| XR-6 | 着色器至少 3 个启用 | hologram + flowLight + breathingGlow |
| XR-7 | SSAO 高档启用 | high quality 配置 SSAO enabled=true |
| XR-8 | 粒子密度 ×2 以上 | InstancedMesh 池 ≥ 72 |
| XR-9 | TrustFlow 可暂停 | Space 键暂停/继续 |
| XR-10 | 启动可跳过 | 第二次访问加载 ≤ 3s |
| XR-11 | 相机舒适度达标 | 极角 0.1-0.5 PI，FlyTo ≥ 1500ms |
| XR-12 | 不破坏任何验收红线 | 所有原有验收标准仍通过 |

### 14.2 性能验收

| 档位 | FPS 目标 | 后处理 |
|------|----------|--------|
| high | ≥ 30 FPS (1920x1080) | Bloom + SSAO + Outline + SMAA |
| medium | ≥ 45 FPS | Bloom + Outline + FXAA |
| low | ≥ 60 FPS | 无后处理 |

---

*本架构设计遵循 AegisDrive 项目工作逻辑，在保留所有业务流程和数据来源的前提下，从 XR 空间界面设计视角优化信息呈现和交互体验。*
