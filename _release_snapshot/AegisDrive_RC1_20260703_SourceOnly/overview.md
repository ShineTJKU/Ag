# AegisDrive 前端整改方案 v3.0 · Quiet Power

> **一句话总结**：把 AegisDrive 从"功能齐全的运维后台"升级为"可上服务器、面向外部评审的车联网安全指挥中心"。**3D 数字孪生作为主舞台灵魂，业务页用 2D 数据 + 小窗缩略卡点睛。**

## 用户原话

> 帮我设计整改项目的前端方案，要求科技简洁大方美观。不能动我的 3D 演示动画，要想办法融入网页要求美观自然

> （后续澄清）**登录页粒子方案是先前旧版方案你不要受影响。**

## 设计决策

| 维度 | 决策 | 理由 |
|------|------|------|
| 设计哲学 | **Quiet Power · 静默力量** | 克制即高级，密度即专业，层次即现代 |
| 参考品牌 | Linear + Vercel + Tesla + Stripe + SpaceX | 深色精致 + 几何精确 + 工程美学 |
| 主色 | `#4A9EFF` Electric Blue | 现代、克制、信任感 |
| 背景层次 | 5 级（base → surface → raised → overlay → modal） | 纵深感而非平铺 |
| 阴影 | 实阴影（rgba 黑色 + 多层） | 不用发光，避免游戏化 |
| 3D 出现 | 1 主舞台（Dashboard） + N 缩略卡（业务页） | 不喧宾夺主 |
| 登录页背景 | **纯 CSS 径向光晕（去旧粒子方案）** | 性能秒开，企业级审美 |
| 字体 | Inter（英）+ PingFang/微软雅黑（中）+ JetBrains Mono（数字） | 等宽数字对齐，混合中英不串 |
| 主色占比 | ≤ 5% 画面 | 主色只点缀关键操作 |

## 交付清单（6 份文档）

### 📘 DESIGN.md（v3.0 完整规范 · 项目根目录）
- 9 章节标准结构
- 主色/语义色/5 级背景/6 级阴影 全部精确 HEX + CSS 变量
- 11 级字号层级表
- 8 个核心组件样式
- 5 业务页布局模板
- 5 个 AI 即用 Prompt

### 📗 docs/design-system/01-shared-components.md
- **StatCard** 统计卡片
- **DataTable** 数据表格
- **FilterTabs** 过滤标签
- **StatusBadge** 状态徽章
- **EmptyState** 空态
- **SkeletonLoader** 骨架屏
- **Mini3DSceneCard** 3D 缩略卡（核心新增）
- **Icon** Iconify 统一封装

### 📕 docs/design-system/02-login-page-v3.md
- 完整 LoginView.vue 代码（~400 行）
- 纯 CSS 径向光晕 + 网格点阵
- 中央 400×480px 卡片
- 顶部品牌 + 底部版权 + 卡片下方 3 特性
- 表单：账号 + 密码 + 记住我 + 错误提示
- **完全不沿用旧粒子星系方案**

### 📙 docs/design-system/03-hud-redesign.md
- **TopHudBar.vue** 完整代码
  - 玻璃态 + 紧凑数字 + 4 域 4 色
- **BottomHudBar.vue** 完整代码
  - 阶段进度条 + 19 步骤点 + 控制按钮
- 全部数字等宽字体

### 📓 docs/design-system/04-3d-integration.md
- 三种 3D 出现方式（Full + Thumb + Static）
- EvidenceView 完整集成示例
- V2X / DK / Fleet / Blockchain 适配清单
- DigitalTwinEngine 增加 `renderMode: 'mini'` 参数
- 性能预算（1 主 + 2 缩略 < 25ms/帧）

### 📒 docs/design-system/05-implementation-timeline.md
- 4 个 Sprint · 14 个工作日
- 1 名前端工程师
- 风险与缓解
- 验收标准

## 关键创新点

### 1. 3D 融入策略（替代粒子方案）

| 方式 | 旧方案 | v3.0 新方案 |
|------|--------|------------|
| 登录页 | 6000 粒子星系 GLSL | 纯 CSS 径向光晕（去粒子） |
| 业务页 | 0 粒子 | 0 粒子 + 2D 数据 |
| 3D 出现 | 1 处全屏（Dashboard） | **1 主 + N 缩略**（Mini3DSceneCard） |
| 移动端 | 粒子仍渲染（卡） | 缩略降级为静态图 |
| 性能 | 持续 GPU 16ms/帧 | 主 12ms + 缩略 5ms/帧 |

### 2. Mini3DSceneCard（核心新增组件）

```
业务页侧栏嵌入 240×160 缩略卡：
- 复用 DigitalTwinEngine 但 renderMode: 'mini'
- 30% 节点 + 200 粒子 + 静态相机
- 左上角状态点（链路状态）
- 右上角"展开"按钮 → 跳 Dashboard
- hover 阴影 sm → md
- 点击携带 query 跳到对应阶段
```

### 3. 5 级背景纵深

```
Base    #0B0F14   整个应用底色
Surface #121821   导航、Header
Raised  #1A2230   卡片、面板
Overlay #222D3D   下拉菜单
Modal   #2B3651   弹窗、Toast
```

### 4. 数字等宽系统

- 所有统计、指标、时间、ID、hash、阶段号 → JetBrains Mono + `font-variant-numeric: tabular-nums`
- 数字位宽一致，扫读友好

### 5. 状态点统一标识

```css
.status-dot { width: 6px; height: 6px; border-radius: 50%; }
.status-dot.pulsing { animation: dot-pulse 2s ease-in-out infinite; }
```

- 链路状态：success/warning/danger/info/pending
- 4 域状态：idle/cloud/vehicle/blockchain
- 所有状态用统一圆点 + pulsing 表示活跃

## 实施节奏

| Sprint | 时长 | 内容 |
|--------|------|------|
| Sprint 1 | 3 天 | DESIGN.md + 变量 + 8 组件 + HeaderBar |
| Sprint 2 | 3 天 | LoginView v3.0 + TopHudBar + BottomHudBar |
| Sprint 3 | 4 天 | DigitalTwinEngine mini 模式 + 5 业务页缩略卡 |
| Sprint 4 | 4 天 | 剩余 7 业务页整改 + 性能测试 + 收尾 |

**总计**：14 个工作日 · 1 名前端工程师

## 与现有系统的关系

- ✅ 兼容现有 sceneStore / evidence API / blockchain API
- ✅ 兼容现有 router 路由
- ✅ 兼容现有 Three.js / DigitalTwinEngine（仅增加 mini 模式）
- ✅ 兼容现有 variables.scss（v3.0 覆盖即可）
- ❌ **不沿用** LoginView 的 ParticleGalaxy 6000 粒子方案
- ❌ **不沿用** 旧 frontend-redesign-proposal.md 粒子背景

## 后续步骤

1. **确认方案** → 用户 review DESIGN.md v3.0
2. **Sprint 1 启动** → 1 名前端工程师开始写代码
3. **每 Sprint 末** → 截图对比 + 性能基准
4. **Sprint 4 末** → 验收 + 文档归档

## 文件位置

```
C:\Users\29170\Desktop\AegisDrive\
├── DESIGN.md                                    # v3.0 完整规范
├── docs\design-system\
│   ├── 01-shared-components.md                  # 8 核心组件
│   ├── 02-login-page-v3.md                      # 登录页重做
│   ├── 03-hud-redesign.md                       # HUD 整改
│   ├── 04-3d-integration.md                     # 3D 融入方案
│   └── 05-implementation-timeline.md            # 实施时间表
└── overview.md                                  # 本文件
```
