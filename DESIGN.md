# AegisDrive Console — DESIGN.md v3.0
## 车联网安全指挥中心 · 整改设计系统

> **设计哲学：Quiet Power · 静默力量**
> 不靠粒子堆砌，不靠霓虹堆叠。**克制即高级，密度即专业，层次即现代。**
> 3D 数字孪生是 AegisDrive 的灵魂，但它只该在 Dashboard 主舞台出现，作为信任的视觉锚点；其他业务页面是 2D 数据界面，必要时通过**小型 3D 缩略卡**点睛。
>
> **参考品牌（混搭）**：Linear（深色精致 + 数据密度）、Vercel（黑白现代 + 几何精确）、Stripe（渐变克制 + 交互精度）、Tesla（未来感 + 极简）、SpaceX（任务控制台工程美学）。
>
> **核心目标**：让 AegisDrive 从"功能齐全的运维后台"升级为"可上服务器、面向外部评审的车联网安全指挥中心"。

---

## 1. Visual Theme & Atmosphere（视觉主题与氛围）

### 1.1 设计哲学

AegisDrive 控制台是**车联网安全数字孪生指挥中心**，所有视觉决策围绕三个核心：

- **Quiet Power** — 主色只出现在关键操作（按钮、激活态、链路状态），大面积留白给内容
- **Layered Depth** — 5 级背景 + 多层阴影 + 玻璃模糊，让信息有"距离感"
- **Data First** — 数字用等宽字体、状态可一眼识别、密度可调

### 1.2 视觉基调

| 基调维度 | 描述 |
|---------|------|
| 主基调 | 深空黑（#0B0F14 起步），模拟"指挥中心暗环境" |
| 信息密度 | 高密度（Bloomberg 风），关键信息一眼可见 |
| 空间感 | 纵深层次（5 级背景 + 玻璃模糊），面板"浮起来" |
| 装饰 | 极克制（≤5% 区域用渐变/动效），主色只点缀 |
| 3D 角色 | Dashboard 主舞台 1 处 + 业务页小窗缩略卡，绝不喧宾夺主 |

### 1.3 核心视觉特征关键词

```
# 精炼 · 纵深 · 数据 · 玻璃 · 指挥 · 可信 · 静默
```

### 1.4 光影与质感倾向

- **阴影**：实阴影（rgba 黑色 + 多层），**不用发光**（避免游戏化廉价感）
- **背景层次**：5 级（base → surface → raised → overlay → modal）
- **玻璃态**：导航/侧栏/HUD 用 `backdrop-filter: blur(12-20px)`
- **渐变**：仅主操作按钮、关键进度条用，135° 主色 → 主色深色
- **底纹**：极淡网格点阵（10% 透明度），仅 Dashboard 中央 3D 画布下方

---

## 2. Color Palette & Roles（调色板与角色）

### 2.1 主色（Primary · Electric Blue）

| 名称 | HEX | CSS 变量 | 用途 |
|------|-----|---------|------|
| Primary | `#4A9EFF` | `--color-primary` | 主操作按钮、激活态、链路、关键链接 |
| Primary Hover | `#3B8AE0` | `--color-primary-hover` | 按钮 hover |
| Primary Active | `#2E7AD0` | `--color-primary-active` | 按钮 active |
| Primary Muted | `rgba(74,158,255,0.12)` | `--color-primary-muted` | 选中背景、激活态填充 |
| Primary Subtle | `rgba(74,158,255,0.06)` | `--color-primary-subtle` | hover 态背景 |
| Gradient | `linear-gradient(135deg, #4A9EFF 0%, #3B8AE0 100%)` | `--gradient-primary` | 主按钮、关键进度条 |

### 2.2 语义色（Semantic）

| 名称 | HEX | CSS 变量 | 用途 |
|------|-----|---------|------|
| Success | `#22C55E` | `--color-success` | 成功、已授权、已锚定 |
| Success Muted | `rgba(34,197,94,0.12)` | `--color-success-muted` | 成功状态背景 |
| Warning | `#F59E0B` | `--color-warning` | 警告、即将过期、待处理 |
| Warning Muted | `rgba(245,158,11,0.12)` | `--color-warning-muted` | 警告状态背景 |
| Danger | `#EF4444` | `--color-danger` | 错误、已吊销、攻击告警 |
| Danger Muted | `rgba(239,68,68,0.12)` | `--color-danger-muted` | 错误状态背景 |
| Info | `#94A3B8` | `--color-info` | 提示、中性信息 |
| Info Muted | `rgba(148,163,184,0.12)` | `--color-info-muted` | 提示背景 |

### 2.3 背景层次（5 级纵深）

| 层级 | HEX | CSS 变量 | 用途 |
|------|-----|---------|------|
| Base | `#0B0F14` | `--bg-base` | 整个应用底色 |
| Surface | `#121821` | `--bg-surface` | 导航条、侧栏、Header |
| Raised | `#1A2230` | `--bg-raised` | 卡片、面板、输入框 |
| Overlay | `#222D3D` | `--bg-overlay` | 下拉菜单、Popover |
| Modal | `#2B3651` | `--bg-modal` | 模态弹窗、Toast |

### 2.4 边框（Border）

| 名称 | RGBA | CSS 变量 | 用途 |
|------|------|---------|------|
| Subtle | `rgba(148,163,184,0.08)` | `--border-subtle` | 卡片内分隔 |
| Default | `rgba(148,163,184,0.12)` | `--border-color` | 卡片/输入框边框 |
| Strong | `rgba(148,163,184,0.20)` | `--border-strong` | hover 态边框 |
| Active | `rgba(74,158,255,0.40)` | `--border-active` | 激活态边框 |

### 2.5 文字（Text）

| 名称 | HEX | CSS 变量 | 用途 |
|------|-----|---------|------|
| Primary | `#F1F5F9` | `--text-primary` | 标题、关键数据 |
| Secondary | `#CBD5E1` | `--text-secondary` | 正文 |
| Tertiary | `#94A3B8` | `--text-tertiary` | 标签、辅助说明 |
| Muted | `#64748B` | `--text-muted` | 时间戳、次要信息 |
| Disabled | `#475569` | `--text-disabled` | 禁用态 |

### 2.6 阴影色（Shadow · 实阴影，不用发光）

```css
--shadow-xs:  0 1px 2px rgba(0,0,0,0.25);
--shadow-sm:  0 2px 4px rgba(0,0,0,0.20), 0 1px 2px rgba(0,0,0,0.15);
--shadow-md:  0 4px 12px rgba(0,0,0,0.25), 0 2px 4px rgba(0,0,0,0.15);
--shadow-lg:  0 12px 32px rgba(0,0,0,0.35), 0 4px 8px rgba(0,0,0,0.20);
--shadow-xl:  0 24px 48px rgba(0,0,0,0.40), 0 8px 16px rgba(0,0,0,0.25);
--shadow-focus: 0 0 0 3px rgba(74,158,255,0.15);
```

### 2.7 3D 演示专用色（保留现有，不变）

```css
--scene-flow-blue:   #4A9EFF;   /* 查询流 */
--scene-flow-green:  #22C55E;   /* 校验通过流 */
--scene-flow-purple: #A78BFA;   /* 链上注册流 */
--scene-flow-red:    #EF4444;   /* 攻击告警 */
--scene-flow-gold:   #FBBF24;   /* 关键节点高亮 */
```

---

## 3. Typography Rules（排版规则）

### 3.1 字体族

```css
--font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI',
  Roboto, 'PingFang SC', 'Microsoft YaHei', sans-serif;
--font-family-mono: 'JetBrains Mono', 'Fira Code', 'Consolas', 'SF Mono', monospace;
```

### 3.2 字号层级（Type Scale · 11 级）

| 级别 | 名称 | Size | Weight | Line Height | Letter Spacing | 用途 |
|------|------|------|--------|-------------|----------------|------|
| Display Hero | Hero | 40px / 2.5rem | 700 | 1.15 | -0.02em | 登录页大标题 |
| Display | Display | 32px / 2rem | 700 | 1.2 | -0.02em | 营销页 H1 |
| H1 | Title XL | 28px / 1.75rem | 600 | 1.25 | -0.015em | 页面 H1 业务 |
| H2 | Title LG | 22px / 1.375rem | 600 | 1.3 | -0.01em | 区块 H2 |
| H3 | Title MD | 18px / 1.125rem | 600 | 1.4 | -0.005em | 卡片标题 |
| H4 | Title SM | 16px / 1rem | 600 | 1.5 | 0 | 小标题 |
| Body LG | Body Large | 16px / 1rem | 400 | 1.6 | 0 | 大正文 |
| Body | Body | 14px / 0.875rem | 400 | 1.55 | 0 | 正文 |
| Body SM | Body Small | 13px / 0.8125rem | 400 | 1.5 | 0 | 辅助正文 |
| Caption | Caption | 12px / 0.75rem | 500 | 1.4 | 0.01em | 标签、说明 |
| Nano | Nano | 11px / 0.6875rem | 500 | 1.3 | 0.02em | 时间戳、徽标 |

### 3.3 数据字体（Data Numeric · 等宽专用）

```css
--font-family-numeric: 'JetBrains Mono', 'Fira Code', 'Consolas', monospace;
.numeric-display { font-family: var(--font-family-numeric); font-variant-numeric: tabular-nums; }
```

### 3.4 排版哲学

- **字重**：标题 600-700，正文 400-500，数字 500-600
- **字距**：标题负字距（-0.005 ~ -0.02em）让标题更紧凑；正文 0；标签正字距（0.01em）增加可读性
- **行高**：标题 1.2-1.4（紧凑），正文 1.5-1.6（呼吸感）
- **数字**：所有统计、指标、时间统一用等宽字体 + `tabular-nums` 让数字对齐

---

## 4. Component Stylings（组件样式）

### 4.1 Buttons（按钮 · 4 变体 + 3 尺寸）

```css
/* Base */
.btn {
  display: inline-flex; align-items: center; gap: 6px;
  font-family: var(--font-family); font-weight: 500;
  border: 1px solid transparent; border-radius: 6px;
  cursor: pointer; transition: all 0.15s ease;
  user-select: none; white-space: nowrap;
}

/* Sizes */
.btn-sm { padding: 4px 10px; font-size: 12px; height: 28px; }
.btn-md { padding: 6px 14px; font-size: 14px; height: 34px; }
.btn-lg { padding: 10px 20px; font-size: 16px; height: 42px; }

/* Primary */
.btn-primary {
  background: var(--gradient-primary);
  color: #FFFFFF;
  box-shadow: var(--shadow-sm);
}
.btn-primary:hover { background: var(--color-primary-hover); box-shadow: var(--shadow-md); }
.btn-primary:active { background: var(--color-primary-active); transform: translateY(1px); }

/* Secondary */
.btn-secondary {
  background: var(--bg-raised);
  color: var(--text-primary);
  border-color: var(--border-color);
}
.btn-secondary:hover { background: var(--bg-overlay); border-color: var(--border-strong); }

/* Ghost */
.btn-ghost {
  background: transparent;
  color: var(--text-secondary);
}
.btn-ghost:hover { background: var(--color-primary-subtle); color: var(--text-primary); }

/* Danger */
.btn-danger {
  background: var(--color-danger);
  color: #FFFFFF;
}
.btn-danger:hover { background: #DC2626; }
```

### 4.2 Cards（卡片）

```css
.card {
  background: var(--bg-raised);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  padding: 20px;
  box-shadow: var(--shadow-sm);
  transition: all 0.2s ease;
}
.card:hover {
  border-color: var(--border-strong);
  box-shadow: var(--shadow-md);
}
.card-elevated {
  background: var(--bg-overlay);
  box-shadow: var(--shadow-md);
}
```

### 4.3 Inputs（输入框）

```css
.input {
  display: block; width: 100%;
  height: 36px; padding: 0 12px;
  background: var(--bg-base);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  color: var(--text-primary);
  font-size: 14px;
  transition: all 0.15s ease;
}
.input::placeholder { color: var(--text-muted); }
.input:hover { border-color: var(--border-strong); }
.input:focus {
  outline: none;
  border-color: var(--color-primary);
  box-shadow: var(--shadow-focus);
}
.input:disabled { background: var(--bg-surface); color: var(--text-disabled); cursor: not-allowed; }
```

### 4.4 Navigation（导航）

```css
.nav-link {
  display: flex; align-items: center; gap: 10px;
  padding: 8px 12px;
  font-size: 14px; font-weight: 500;
  color: var(--text-tertiary);
  border-radius: 6px;
  transition: all 0.15s ease;
}
.nav-link:hover { background: var(--color-primary-subtle); color: var(--text-primary); }
.nav-link.active {
  background: var(--color-primary-muted);
  color: var(--color-primary);
  font-weight: 600;
}
```

### 4.5 Badges / Tags

```css
.badge {
  display: inline-flex; align-items: center; gap: 4px;
  padding: 2px 8px;
  font-size: 11px; font-weight: 500;
  border-radius: 4px;
  letter-spacing: 0.02em;
}
.badge-success { background: var(--color-success-muted); color: var(--color-success); }
.badge-warning { background: var(--color-warning-muted); color: var(--color-warning); }
.badge-danger  { background: var(--color-danger-muted);  color: var(--color-danger); }
.badge-info    { background: var(--color-info-muted);    color: var(--text-tertiary); }
.badge-primary { background: var(--color-primary-muted); color: var(--color-primary); }
```

### 4.6 Modals / Dialogs

```css
.modal-overlay {
  position: fixed; inset: 0;
  background: rgba(0,0,0,0.6);
  backdrop-filter: blur(4px);
  z-index: 1000;
  animation: fadeIn 0.15s ease;
}
.modal-content {
  background: var(--bg-modal);
  border: 1px solid var(--border-color);
  border-radius: 12px;
  padding: 24px;
  box-shadow: var(--shadow-xl);
  animation: scaleIn 0.2s ease;
}
@keyframes fadeIn  { from { opacity: 0; } to { opacity: 1; } }
@keyframes scaleIn { from { transform: scale(0.95); opacity: 0; } to { transform: scale(1); opacity: 1; } }
```

### 4.7 3D 画布容器（3D Canvas Container · v3.0 新增）

```css
.scene-canvas {
  position: relative;
  width: 100%; height: 100%;
  background: radial-gradient(ellipse at center,
    rgba(74,158,255,0.06) 0%,
    transparent 70%);
  overflow: hidden;
  border-radius: 12px;
  border: 1px solid var(--border-subtle);
}
.scene-canvas::before {
  content: '';
  position: absolute; inset: 0;
  background-image:
    radial-gradient(circle, rgba(148,163,184,0.08) 1px, transparent 1px);
  background-size: 24px 24px;
  pointer-events: none;
  z-index: 0;
}
.scene-canvas canvas { position: relative; z-index: 1; }
```

### 4.8 状态指示器（Status Indicator · 链路状态点）

```css
.status-dot {
  display: inline-block;
  width: 6px; height: 6px;
  border-radius: 50%;
  background: var(--color-success);
  box-shadow: 0 0 0 3px var(--color-success-muted);
}
.status-dot.pulsing { animation: pulse 2s ease-in-out infinite; }
@keyframes pulse {
  0%, 100% { box-shadow: 0 0 0 3px var(--color-success-muted); }
  50%      { box-shadow: 0 0 0 6px transparent; }
}
```

---

## 5. Layout Principles（布局原则）

### 5.1 Spacing System（8px 基数）

```css
--space-0:  0;
--space-1:  4px;    /* 极紧凑 */
--space-2:  8px;    /* 紧凑 */
--space-3:  12px;   /* 元素内边距 */
--space-4:  16px;   /* 卡片内边距 */
--space-5:  20px;   /* 区块内边距 */
--space-6:  24px;   /* 区块间距 */
--space-8:  32px;   /* 大区块间距 */
--space-10: 40px;   /* 页面章节间距 */
--space-12: 48px;   /* 重大分区 */
--space-16: 64px;   /* 留白 */
```

### 5.2 Grid System

- **桌面端**：12 列网格，列间距 16px
- **平板**：8 列网格，列间距 12px
- **移动端**：4 列网格，列间距 8px

### 5.3 Container（容器）

```css
.container { max-width: 1440px; margin: 0 auto; padding: 0 24px; }
.container-tight { max-width: 1200px; margin: 0 auto; padding: 0 24px; }
```

### 5.4 留白哲学

- **页面级留白**：主舞台 24px 边距，业务页 24-32px
- **区块内留白**：卡片 20px 内部 padding，区块间 24px
- **不堆砌**：内容居中或左对齐，**不用 justify-content: space-between 在所有地方**
- **3D 区域**：Dashboard 主舞台高度撑满 viewport - 64px，业务页 3D 缩略卡固定 240-320px

### 5.5 Dashboard 布局（核心舞台）

```
┌─────────────────────────────────────────────────────┐
│ TopHudBar (64px, glass blur 16px)                   │
├──────┬──────────────────────────────┬───────────────┤
│      │                              │               │
│ Left │   3D Scene (主舞台)          │  Right        │
│ Nav  │   自适应宽高                 │  Panel        │
│(64px)│   中心辐射渐变 + 网格点阵    │ (320-360px)   │
│      │                              │               │
├──────┴──────────────────────────────┴───────────────┤
│ BottomHudBar (48px, 阶段进度条 + 控制按钮)          │
└─────────────────────────────────────────────────────┘
```

---

## 6. Depth & Elevation（深度与层级）

### 6.1 Shadow System（6 级实阴影）

见 §2.6。

### 6.2 Surface Layers（5 级表面）

```
背景 (Base, #0B0F14)
  └─ 表面 (Surface, #121821)        → 导航、Header
      └─ 凸起 (Raised, #1A2230)     → 卡片、面板
          └─ 悬浮 (Overlay, #222D3D) → 下拉菜单
              └─ 模态 (Modal, #2B3651) → 弹窗、Toast
```

每级相对上一级：背景更亮 + 阴影更深 + 边框更明显

### 6.3 Z-index Scale

```css
--z-base: 0;
--z-raised: 10;
--z-sticky: 100;       /* Header */
--z-dropdown: 200;     /* 下拉菜单 */
--z-modal-overlay: 900;
--z-modal: 1000;
--z-toast: 1100;
--z-tooltip: 1200;
```

### 6.4 Backdrop Effects

```css
.glass-sm { backdrop-filter: blur(8px) saturate(150%);  -webkit-backdrop-filter: blur(8px) saturate(150%); background: rgba(18,24,33,0.7); }
.glass-md { backdrop-filter: blur(12px) saturate(150%); -webkit-backdrop-filter: blur(12px) saturate(150%); background: rgba(18,24,33,0.75); }
.glass-lg { backdrop-filter: blur(20px) saturate(180%); -webkit-backdrop-filter: blur(20px) saturate(180%); background: rgba(18,24,33,0.8); }
```

---

## 7. Do's and Don'ts（设计规范与禁忌）

### 7.1 Do's ✅

1. **主色克制** — 蓝色 (#4A9EFF) 只用于关键操作，**占比 ≤ 5%** 画面面积
2. **数字用等宽** — 所有统计、指标、时间、ID 用 `font-family-numeric`
3. **状态可识别** — 链路/区块/凭证状态用统一状态点（绿/黄/红 + pulsing）
4. **阴影分层** — 卡片 hover 时阴影从 sm 升到 md，不要直接跳到 xl
5. **空态友好** — 每个数据列表都提供 EmptyState 组件，不显示空白页
6. **Loading 优雅** — 骨架屏用 `var(--bg-overlay)` 脉动，**不用旋转 spinner**
7. **3D 画布点睛** — Dashboard 1 个主舞台 + 业务页 ≤ 2 个小窗缩略卡
8. **键盘可访问** — 焦点环用 `--shadow-focus`，**不要 outline: none**

### 7.2 Don'ts ❌

1. **不要大面积主色** — 按钮和激活态除外，禁止背景铺蓝色
2. **不要发光阴影** — 用 rgba 黑色实阴影，不用 `0 0 20px #4A9EFF`（游戏化）
3. **不要用 emoji 当图标** — 用 SVG Iconify（lineicons / solar 线性图标集）
4. **不要炫技动画** — 过渡 150-250ms 为佳，**不要 > 500ms 的弹跳/旋转**
5. **不要全屏粒子背景** — 业务页禁止放粒子星系，登录页单独设计（见 v3.0 方案）
6. **不要混用 Inter/思源** — 中文用 PingFang/微软雅黑，英文 Inter，**不要混排不同字体**
7. **不要在表头用粗体大字** — 表头用 Caption（12px, 500, tertiary）
8. **不要让 Toast 阻塞** — 自动消失 3-4s，最多同时 2 个

---

## 8. Responsive Behavior（响应式行为）

### 8.1 Breakpoints

```css
--bp-sm: 640px;   /* 手机横屏 */
--bp-md: 768px;   /* 平板竖屏 */
--bp-lg: 1024px;  /* 平板横屏 / 小桌面 */
--bp-xl: 1280px;  /* 桌面 */
--bp-2xl: 1536px; /* 大屏 */
```

### 8.2 Touch Targets

- **移动端按钮**：最小 44×44px（iOS 标准）
- **桌面端按钮**：最小 28px 高度（紧凑感）
- **图标按钮**：24×24px 图标 + 8px padding = 40×40px 触达区

### 8.3 折叠策略

| 页面 | 桌面端 | 平板 | 移动端 |
|------|--------|------|--------|
| Dashboard | 3D 主舞台 + 左导航 + 右面板 + 顶/底 HUD | 3D 满屏 + 浮动工具条 | 3D 满屏 + 抽屉式面板 |
| Evidence | 三栏（过滤/列表/详情） | 二栏（列表+详情） | 单栏，详情全屏 |
| Fleet | 表格为主 | 表格 + 卡片切换 | 卡片列表 |
| Login | 左右分屏（品牌+表单） | 单栏 | 单栏 |

### 8.4 Font Scaling

```css
html { font-size: 16px; }
@media (max-width: 1024px) { html { font-size: 15px; } }
@media (max-width: 640px)  { html { font-size: 14px; } }
```

---

## 9. Agent Prompt Guide（AI 代理提示指南）

### 9.1 Quick Reference（AI 必读）

```
AegisDrive v3.0 设计系统：
- 主色 #4A9EFF，主色占比 ≤ 5%，背景 #0B0F14
- 5 级背景（base → modal），6 级实阴影（不用发光）
- 字体 Inter + PingFang/微软雅黑，数字用 JetBrains Mono
- 3D 画布用 .scene-canvas 容器，业务页禁止粒子星系
- 状态点用 .status-dot，pulsing 表示活跃
- 按钮 4 变体（Primary/Secondary/Ghost/Danger），3 尺寸
- 玻璃态用 .glass-md，backdrop-filter: blur(12px)
- 数据表格用 .numeric-display 等宽数字
- 圆角：按钮 6px、卡片 10px、模态 12px
- 间距基数 8px，栅格 12 列 16px 间距
```

### 9.2 Component Prompts（5 个即用模板）

#### Prompt 1：业务页面（Evidence/Blockchain/Fleet）
```
基于 AegisDrive DESIGN.md v3.0 创建一个 [页面名]View 页面：
- 顶部 64px HeaderBar（标题 + 面包屑 + 操作按钮）
- 三栏布局：240px 左侧过滤栏 + 自适应中间列表 + 360px 右侧详情
- 列表用 DataTable，数字列用 .numeric-display
- 状态列用 .status-dot + 文字（success/warning/danger/info）
- 空态用 EmptyState 组件，loading 用 SkeletonLoader
- 严禁粒子背景、3D 画布
```

#### Prompt 2：StatCard 统计卡片
```
基于 DESIGN.md v3.0 创建 StatCard 组件：
- Props: title, value, unit, trend(up/down/flat), trendValue, icon, statusColor
- 布局：顶部 icon + 标题，中部大字数字（font-family-numeric, 28px），底部趋势 chip
- 趋势 chip 颜色：up=success, down=danger, flat=info
- hover 卡片阴影从 sm 升到 md
- 高度 132px，宽自适应
```

#### Prompt 3：DataTable 数据表格
```
基于 DESIGN.md v3.0 创建 DataTable 组件：
- Props: columns[], data[], selectable, sortable, paginated
- 表头 12px caption 字号、tertiary 色；行高 48px
- 数字列用 .numeric-display 右对齐
- hover 行背景 var(--color-primary-subtle)
- 选中行背景 var(--color-primary-muted) + 左侧 2px 蓝色 border
- 排序用 SVG chevron 图标，禁用态用 text-disabled
```

#### Prompt 4：3D Scene Card（小窗 3D 缩略卡 · 业务页用）
```
基于 DESIGN.md v3.0 创建 Mini3DSceneCard 组件：
- 容器 .scene-canvas，240x160 像素
- 内部嵌入 Three.js canvas（DigitalTwinEngine 缩略渲染模式）
- 左下角 1 行说明文字 + .status-dot
- 右上角 SVG icon 按钮"展开全屏"
- hover 时阴影从 sm 升到 md，边框变 active 蓝色
- 点击展开跳到 /dashboard 路由
```

#### Prompt 5：LoginView 登录页（v3.0 新方案）
```
基于 DESIGN.md v3.0 创建 AegisDrive LoginView（重做，不要旧粒子方案）：
- 整体单栏 100vh 居中布局，不分屏
- 背景：纯色 #0B0F14 + 极淡（5% opacity）径向蓝色光晕，**不要粒子**
- 中央登录卡片 400x480px：
  - 顶部 Logo（SVG）+ 品牌名 AegisDrive + 副标题"车联网安全指挥中心"
  - 中部表单：账号 + 密码（Input 36px 高）+ 记住我 checkbox
  - 底部 Primary 按钮"登录"+ 链接"忘记密码"
- 卡片背景 var(--bg-raised)，边框 var(--border-color)，阴影 shadow-lg
- 焦点态用 shadow-focus 蓝色光晕
```

### 9.3 Iteration Guide（8 条迭代建议）

1. **先颜色后组件** — 先定调色板，再做组件，最后拼页面
2. **先静态后动效** — 静态视觉通过后再加 hover/transition
3. **先桌面后移动** — 主舞台是桌面 1280px+，移动端单独适配
4. **数字用等宽** — 任何数字（统计、ID、时间、hash）都用 numeric 字体
5. **状态用色点** — 链路/区块/凭证状态用 6px 圆点 + pulsing，不用大色块
6. **3D 画布点睛** — Dashboard 1 个 + 业务页 ≤ 2 个小窗，其他地方纯 2D
7. **阴影分层** — 卡片 sm→md→lg，模态 xl，禁止用发光阴影
8. **可访问性** — 焦点环、aria-label、对比度 4.5:1，键盘导航

---

## 10. 3D 演示融入网页策略（v3.0 重点 · 替代旧粒子方案）

> **核心原则**：3D 是 AegisDrive 灵魂，但只在 1 个主舞台完整呈现；业务页用 2D 数据界面 + 小窗缩略卡点睛。

### 10.1 三种 3D 出现方式

| 方式 | 位置 | 规格 | 用途 |
|------|------|------|------|
| **主舞台 Full** | `/dashboard` 中心 | 撑满 viewport - 64px | 完整数字孪生演示，OTA/V2X/DK 三模式 |
| **缩略卡 Thumb** | Evidence/Blockchain/V2X 页面侧栏 | 240×160px mini canvas | 节点关系、链路状态的可视化缩略 |
| **静态截图 Static** | LoginView/营销页 | 静态 PNG/WebP | 品牌展示，**不用 3D 实时渲染** |

### 10.2 缩略卡实现（关键新增）

复用 `DigitalTwinEngine` 但增加 `renderMode: 'mini'` 参数：
- 降低相机 FOV（30°）+ 减少实例数（节点 30%、粒子 10%）
- 关闭 hover 交互、关闭动画过渡
- 静态视角固定（45° 俯视）
- 每 5s 自动轮播三模式预览

### 10.3 登录页 v3.0 新方案

**不沿用旧版 6000 粒子星系方案**，改为：
- 极简：纯色背景 + 5% 径向蓝色光晕（CSS 实现）
- 中央聚焦：登录卡片为主，光晕装饰为辅
- 品牌感：Logo + 名称 + 副标题，不靠粒子堆砌
- 性能：登录页 0 粒子、0 Canvas，秒开

详见 Prompt 5 / LoginView 设计。

---

## 附录：交付物清单

1. ✅ `DESIGN.md`（本文件，280 行）
2. ⏳ `components/shared/StatCard.vue`
3. ⏳ `components/shared/DataTable.vue`
4. ⏳ `components/shared/FilterTabs.vue`
5. ⏳ `components/shared/StatusBadge.vue`
6. ⏳ `components/shared/EmptyState.vue`
7. ⏳ `components/shared/SkeletonLoader.vue`
8. ⏳ `components/shared/Mini3DSceneCard.vue`（v3.0 重点）
9. ⏳ `components/icons/Icon.vue`（Iconify 统一封装）
10. ⏳ `styles/variables.scss`（v3.0 变量覆盖）
11. ⏳ `styles/glass.scss`（玻璃态工具类）
12. ⏳ `views/auth/LoginView.vue`（v3.0 重做）
13. ⏳ `components/hud/TopHudBar.vue`（v3.0 重做）
14. ⏳ `components/hud/BottomHudBar.vue`（v3.0 重做）
15. ⏳ `components/layout/HeaderBar.vue`（v3.0 重做）
