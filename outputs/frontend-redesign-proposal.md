# AegisDrive 前端重新设计方案

> **设计哲学：Refined Command Center**
> 不是更暗，而是更有层次。不是更花哨，而是更克制。
> 参考 Linear 的深度层次、Bloomberg 的数据密度、Stripe 的交互精度。

---

## 一、当前问题诊断

| 问题 | 严重度 | 说明 |
|------|--------|------|
| 视觉层次扁平 | 高 | 所有面板同一明度，没有纵深区分，像一张平铺的纸 |
| 无共享组件 | 高 | 每个业务页面 copy-paste 表格/筛选器/统计卡片，结构一致但视觉细节漂移 |
| 颜色硬编码在 JS | 中 | 6 个页面各自维护 `colorMap` 对象，通过 `:style` 传入模板，脱离设计系统 |
| 无图标系统 | 中 | BottomHudBar 用 emoji（📦📡🔑），其他页面有的有 SVG 有的没有 |
| 间距不统一 | 中 | 出现 `gap: 2px/3px/6px/10px` 等不在 4/8 间距体系内的值 |
| 数字不用等宽 | 中 | 数据列表中数字宽度跳动，没有 `font-variant-numeric: tabular-nums` |
| 无微交互 | 低 | 卡片无 hover 反馈、Tab 切换无指示器动画、按钮无 press 效果 |
| 登录页太素 | 低 | 一张卡片放在纯黑背景上，缺少品牌感 |

---

## 二、设计原则

### 2.1 层次纵深（Layered Depth）

当前：`base → surface → raised → overlay` 四层背景，但实际使用中明度差太小（#0B0F14 → #121821 → #1A2230 → #222D3D），视觉上几乎看不出层次。

改进：拉开明度差，并引入**微妙渐变**让面板有"浮起来"的感觉：

```
面板背景：linear-gradient(180deg, rgba(74,158,255,0.02), transparent) + $bg-raised
卡片 hover：border-color 从 $border-color → $border-strong + translateY(-1px)
弹窗/浮层：box-shadow: $shadow-xl + backdrop-filter: blur(20px)
```

### 2.2 等宽数字（Tabular Numbers）

所有数据展示场景启用 `font-variant-numeric: tabular-nums` + `$font-family-mono`：
- StatCard 的数字
- DataTable 的 ID、时间戳、数值列
- HUD 指标芯片的计数
- 链上区块号、交易数

### 2.3 克制色彩（Restrained Color）

主色 `#4A9EFF` 只出现在：
- 主操作按钮
- 当前激活态（active tab、选中行）
- 关键链接
- 进度条填充

不在以下场景使用：
- 面板背景（用中性灰）
- 大面积装饰
- 普通文字（用 $text-secondary）

### 2.4 微交互（Micro-Interactions）

| 元素 | 交互 |
|------|------|
| Card | hover: border-strong + translateY(-1px) + shadow-sm |
| Table Row | hover: bg-selected + cursor pointer |
| Tab | 切换: sliding indicator 0.25s ease |
| Button | press: scale(0.98) + shadow 收缩 |
| Badge | hover: border 加深 + 轻微 bg 加深 |

---

## 三、具体改动清单

### 3.1 登录页 — 分屏品牌体验

**改动：** 从"居中单卡片"改为"左 55% 品牌区 + 右 45% 表单区"

- 左侧：品牌 Logo + 产品定位标题 + 3 个系统状态徽章（Besu Live / QBFT v1 / API v12）
- 右侧：表单卡片，带 `backdrop-filter: blur(20px)` 玻璃质感
- 背景：极淡径向渐变（`radial-gradient(ellipse, rgba(74,158,255,0.06), transparent)`），不用粒子、不用 3D
- 底部：版权信息用 mono 字体

### 3.2 Dashboard HUD — 毛玻璃指挥栏

**TopHudBar 改动：**
- 高度从 72px → 56px（更紧凑）
- 指标芯片改为：`label(9px, $text-muted) + value(16px, mono, tabular-nums, $color-primary) + unit(9px, $text-tertiary)`
- 进度条从 4px → 3px，增加阶段名文本
- 链状态改为 pill badge（`ON` 绿色 / `OFF` 红色）
- 用户区：名字 + Logout 按钮合并为一个紧凑组

**BottomHudBar 改动：**
- 模式切换：emoji → 文字 pill tabs（OTA / V2X / DK），active 态有 `$color-primary-muted` 背景
- 域跳转：从文字按钮 → 圆点指示器（实心=当前域，空心=可达域）
- 播放控制：SVG 图标替代 emoji（◀ ▶ ▶▶ ⏸）
- 速度选择：`2x` 文字 + 可点击切换
- 进度点：3 个圆点表示当前阶段位置

**Phase Caption 改动：**
- 增加 domain 元信息行：`domain: blockchain · 1.2s elapsed`
- 状态徽章更大更醒目
- 攻击态：整个面板 border 变红 + 警告文案

### 3.3 业务页面 — 共享组件系统

**新建 `src/components/shared/` 目录，包含 7 个组件：**

#### StatCard.vue
```
props: { icon, label, value, unit?, trend?, trendDirection?, color? }
```
- 左上：圆形图标背景（语义色 10% 透明度）
- 右上：label（9px, $text-muted）
- 底部：value（20px, mono, tabular-nums）+ unit（9px）+ trend（9px, 绿/红）

#### DataTable.vue
```
slots: { columns (header), rows (body) }
props: { hoverable?, zebra?, selectable? }
```
- 表头行：`bg: rgba(148,163,184,0.04)`，10px 字号，500 字重
- 斑马纹：偶数行 `rgba(148,163,184,0.02)`
- hover 行：`rgba(74,158,255,0.04)`
- 列分隔线：无（靠间距区分）
- 行高：36px

#### FilterTabs.vue
```
props: { tabs: [{key, label, count?}], modelValue }
emits: { 'update:modelValue' }
```
- pill 样式，active 态 `$color-primary-muted` + border-active
- 非活跃态透明背景 + border-color
- 切换时 sliding indicator 动画（0.25s ease）
- 可选 count badge

#### StatusBadge.vue
```
props: { status, variant: 'success'|'warning'|'danger'|'info'|'neutral' }
```
- dot + label 组合
- 变体映射到语义色 + 透明背景 + 0.25 透明度边框

#### EmptyState.vue
```
props: { icon, title, description, actionLabel?, @action }
```
- 居中布局，图标 48px + 标题 14px + 描述 12px + 可选 CTA 按钮

#### SkeletonLoader.vue
```
props: { type: 'table'|'cards'|'text', rows?, columns? }
```
- 统一 shimmer 动画名：`@keyframes skeleton-shimmer`
- 骨架布局匹配实际内容布局

#### IconSystem
```
src/components/shared/icons/
├── play.svg       ▶
├── pause.svg      ⏸
├── forward.svg    ▶▶
├── backward.svg   ◀◀
├── speed.svg      2x
├── shield.svg     🛡
├── vehicle.svg    🚗
├── key.svg        🔑
├── cloud.svg      ☁
├── chain.svg      ⛓
├── search.svg     🔍
├── refresh.svg    ⟳
└── index.ts       统一导出
```

### 3.4 色彩精炼

**新增 token：**
```scss
// 渐变主色（用于按钮、进度条）
$color-primary-gradient: linear-gradient(135deg, #4A9EFF, #3B8AE0);

// 面板微妙渐变
$gradient-panel: linear-gradient(180deg, rgba(74,158,255,0.02), transparent);

// 表头背景
$bg-table-header: rgba(148,163,184,0.04);
// 斑马纹
$bg-table-zebra: rgba(148,163,184,0.02);
// hover 行
$bg-table-hover: rgba(74,158,255,0.04);
```

### 3.5 排版精炼

**全局规则：**
```scss
// 数据数字
.data-numeric {
  font-family: $font-family-mono;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.02em;
}

// 标题
.heading {
  letter-spacing: -0.02em;
}

// 标签/辅助文字
.label-text {
  text-transform: uppercase;
  letter-spacing: 0.05em;
  font-size: $font-size-xs;
  color: $text-muted;
}
```

### 3.6 间距统一

清理所有不在间距体系内的值：

| 旧值 | 新值 | 说明 |
|------|------|------|
| 2px | 4px ($spacing-xs) | 最小间距 |
| 3px | 4px ($spacing-xs) | 最小间距 |
| 6px | 8px ($spacing-sm) | 小间距 |
| 10px | 8px ($spacing-sm) 或 12px ($spacing-md) | 视上下文 |

---

## 四、实施计划

### Phase 1: 共享组件层（核心基础）
1. 创建 `src/components/shared/` 目录
2. 实现 StatCard / DataTable / FilterTabs / StatusBadge / EmptyState / SkeletonLoader
3. 创建 IconSystem（13 个 SVG 图标）
4. 新增色彩/排版/间距 token

### Phase 2: 登录页重设计
5. 改为分屏布局
6. 品牌区 + 状态徽章
7. 表单区玻璃质感

### Phase 3: Dashboard HUD 精炼
8. TopHudBar 重构（紧凑指标 + tabular-nums）
9. BottomHudBar 重构（SVG 图标 + pill tabs + 圆点指示器）
10. Phase Caption 增强（domain meta）

### Phase 4: 业务页面迁移
11. FleetOverviewView → 使用共享组件
12. OtaReleaseView → 使用共享组件
13. BesuNetworkConsole → 统一设计语言
14. GovernanceView → 拆分子组件 + 使用共享组件
15. UserManagementView → 使用共享组件
16. 其他页面统一迁移

### Phase 5: 微交互 & 清理
17. 全局微交互（hover/press/focus）
18. JS 硬编码颜色迁移到 CSS class
19. 间距统一
20. 编译验证

---

## 五、不改动的内容

- **3D 场景引擎**：DigitalTwinEngine / ThreeScene / DemoModeManager 等完全保留
- **3D 节点设计**：车辆模型、全息人物、信号节点等保留
- **3D 特效**：护盾、攻击粒子、投票指示器等保留
- **后端 API**：不涉及后端改动
- **路由结构**：不改变页面路由
- **状态管理**：Pinia store 结构不变
