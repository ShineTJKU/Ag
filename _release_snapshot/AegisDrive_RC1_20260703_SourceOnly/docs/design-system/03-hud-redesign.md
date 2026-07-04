# AegisDrive Dashboard HUD v3.0 · 整改方案
> TopHudBar + BottomHudBar 全面重构 · 玻璃态 · 紧凑指标 · 精炼排版

## 1. 现状问题分析

| 问题 | 现状 | 影响 |
|------|------|------|
| 玻璃态 | 无 backdrop-filter | HUD 与 3D 画布视觉割裂 |
| 状态指示 | 文字 + emoji 混合 | 不够专业、密度低 |
| 数字显示 | 普通字体 | 不对齐、难以扫读 |
| 间距 | 不统一 padding | 视觉凌乱 |
| 进度条 | 简单条形 | 缺少数值和状态色 |
| 颜色 | 单一蓝色 | 状态不可一眼识别 |
| 字体大小 | 多档混用 | 节奏不统一 |

---

## 2. TopHudBar 整改方案

### 2.1 视觉重构对比

**整改前**：平铺文字 + 简单状态点 + 标题栏
**整改后**：左中右三段式 + 玻璃态背景 + 紧凑数字 + 状态点

```
┌──────────────────────────────────────────────────────────────────┐
│  ⬢ AegisDrive   数字孪生  [●在线]  时延 32ms  区块 1383  │ ⏸ ⏭ ⟳ ⛶ │
│  (品牌+模式+状态)             (核心指标)              (操作按钮) │
└──────────────────────────────────────────────────────────────────┘
```

### 2.2 完整代码

```vue
<!-- apps/console-web/src/components/hud/TopHudBar.vue -->
<template>
  <header class="top-hud glass-md">
    <!-- 左侧：品牌 + 当前模式 -->
    <div class="top-hud__left">
      <div class="top-hud__brand">
        <div class="top-hud__logo">
          <svg viewBox="0 0 24 24" fill="none">
            <defs>
              <linearGradient id="topLogoGrad" x1="0" y1="0" x2="24" y2="24" gradientUnits="userSpaceOnUse">
                <stop offset="0%" stop-color="#4A9EFF" />
                <stop offset="100%" stop-color="#3B8AE0" />
              </linearGradient>
            </defs>
            <path
              d="M12 2L3 6v7c0 5.6 3.8 10.3 9 11.3 5.2-1 9-5.7 9-11.3V6L12 2z"
              fill="url(#topLogoGrad)"
              opacity="0.2"
            />
            <path
              d="M12 2L3 6v7c0 5.6 3.8 10.3 9 11.3 5.2-1 9-5.7 9-11.3V6L12 2z"
              stroke="url(#topLogoGrad)"
              stroke-width="1.5"
              fill="none"
            />
            <path
              d="M8 15l2-4 2 2 2-3 2 5"
              stroke="url(#topLogoGrad)"
              stroke-width="1.5"
              stroke-linecap="round"
              stroke-linejoin="round"
              fill="none"
            />
          </svg>
        </div>
        <div class="top-hud__brand-text">
          <div class="top-hud__brand-name">AegisDrive</div>
        </div>
      </div>

      <div class="top-hud__divider"></div>

      <div class="top-hud__mode">
        <span class="top-hud__mode-label">当前模式</span>
        <span class="top-hud__mode-value" :style="{ color: modeColor }">
          <Icon :name="modeIcon" :size="14" />
          {{ modeName }}
        </span>
      </div>
    </div>

    <!-- 中间：核心指标 -->
    <div class="top-hud__center">
      <div class="top-hud__metric">
        <Icon name="solar:radar-2-linear" :size="13" class="top-hud__metric-icon" />
        <span class="top-hud__metric-label">链路</span>
        <StatusBadge
          :status="connectionStatus"
          :label="connectionLabel"
          :pulsing="connectionStatus === 'success'"
        />
      </div>

      <div class="top-hud__metric">
        <Icon name="solar:bolt-linear" :size="13" class="top-hud__metric-icon" />
        <span class="top-hud__metric-label">时延</span>
        <span class="top-hud__metric-value">{{ latency }}<span class="top-hud__metric-unit">ms</span></span>
      </div>

      <div class="top-hud__metric">
        <Icon name="solar:link-circle-linear" :size="13" class="top-hud__metric-icon" />
        <span class="top-hud__metric-label">区块</span>
        <span class="top-hud__metric-value">{{ blockNumber.toLocaleString() }}</span>
      </div>

      <div class="top-hud__metric">
        <Icon name="solar:hourglass-linear" :size="13" class="top-hud__metric-icon" />
        <span class="top-hud__metric-label">运行</span>
        <span class="top-hud__metric-value">{{ uptime }}</span>
      </div>
    </div>

    <!-- 右侧：操作按钮组 -->
    <div class="top-hud__right">
      <button
        v-for="action in actions"
        :key="action.id"
        class="top-hud__action"
        :class="{ 'is-active': action.active }"
        :title="action.tooltip"
        @click="$emit('action', action.id)"
      >
        <Icon :name="action.icon" :size="14" />
        <span v-if="action.label" class="top-hud__action-label">{{ action.label }}</span>
      </button>

      <div class="top-hud__divider"></div>

      <div class="top-hud__user">
        <div class="top-hud__avatar">{{ userInitial }}</div>
        <div class="top-hud__user-info">
          <div class="top-hud__user-name">{{ userName }}</div>
          <div class="top-hud__user-role">{{ userRole }}</div>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/shared/Icon.vue'
import StatusBadge from '@/components/shared/StatusBadge.vue'

interface Action {
  id: string
  icon: string
  label?: string
  tooltip: string
  active?: boolean
}

interface Props {
  currentMode?: 'OTA' | 'V2X' | 'DK'
  connectionStatus?: 'success' | 'warning' | 'danger' | 'pending'
  connectionLabel?: string
  latency?: number
  blockNumber?: number
  uptime?: string
  actions?: Action[]
  userName?: string
  userRole?: string
}

const props = withDefaults(defineProps<Props>(), {
  currentMode: 'OTA',
  connectionStatus: 'success',
  connectionLabel: '在线',
  latency: 32,
  blockNumber: 1383,
  uptime: '00:42:18',
  actions: () => [
    { id: 'play',   icon: 'solar:play-bold',            tooltip: '播放' },
    { id: 'pause',  icon: 'solar:pause-bold',           tooltip: '暂停' },
    { id: 'reset',  icon: 'solar:restart-bold',         tooltip: '重置' },
    { id: 'fullscreen', icon: 'solar:maximize-linear',  tooltip: '全屏' },
  ],
  userName: '运维管理员',
  userRole: 'Admin',
})

defineEmits<{ (e: 'action', id: string): void }>()

const userInitial = computed(() => props.userName.slice(0, 1))

const modeName = computed(() => {
  return { OTA: 'OTA 安全升级', V2X: 'V2X 攻防', DK: '数字钥匙' }[props.currentMode]
})

const modeColor = computed(() => {
  return { OTA: 'var(--color-primary)', V2X: 'var(--scene-flow-purple)', DK: 'var(--scene-flow-gold)' }[props.currentMode]
})

const modeIcon = computed(() => {
  return { OTA: 'solar:cloud-upload-bold', V2X: 'solar:radar-2-bold', DK: 'solar:key-bold' }[props.currentMode]
})
</script>

<style lang="scss" scoped>
.top-hud {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  border-bottom: 1px solid var(--border-subtle);
  position: sticky;
  top: 0;
  z-index: var(--z-sticky);

  &__left, &__right {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  &__brand {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  &__logo {
    width: 26px; height: 26px;
    svg { width: 100%; height: 100%; }
  }

  &__brand-text {
    display: flex;
    flex-direction: column;
  }

  &__brand-name {
    font-size: 14px;
    font-weight: 700;
    color: var(--text-primary);
    letter-spacing: 0.01em;
  }

  &__divider {
    width: 1px;
    height: 24px;
    background: var(--border-color);
  }

  &__mode {
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  &__mode-label {
    font-size: 10px;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  &__mode-value {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 13px;
    font-weight: 600;
  }

  // ============ 中间指标 ============
  &__center {
    display: flex;
    align-items: center;
    gap: 24px;
  }

  &__metric {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  &__metric-icon { color: var(--text-muted); }

  &__metric-label {
    font-size: 11px;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  &__metric-value {
    font-family: var(--font-family-numeric);
    font-size: 13px;
    font-weight: 600;
    color: var(--text-primary);
    font-variant-numeric: tabular-nums;
  }

  &__metric-unit {
    margin-left: 1px;
    font-size: 10px;
    color: var(--text-muted);
    font-weight: 500;
  }

  // ============ 右侧操作 ============
  &__action {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
    width: 32px; height: 32px;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 6px;
    color: var(--text-tertiary);
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover {
      background: var(--color-primary-subtle);
      color: var(--text-primary);
      border-color: var(--border-color);
    }

    &.is-active {
      background: var(--color-primary-muted);
      color: var(--color-primary);
    }
  }

  &__user {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 8px 4px 4px;
    background: var(--bg-raised);
    border: 1px solid var(--border-color);
    border-radius: 6px;
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover { border-color: var(--border-strong); }
  }

  &__avatar {
    width: 24px; height: 24px;
    background: var(--gradient-primary);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 4px;
    font-size: 11px;
    font-weight: 600;
  }

  &__user-info {
    display: flex;
    flex-direction: column;
    line-height: 1.2;
  }

  &__user-name {
    font-size: 12px;
    font-weight: 500;
    color: var(--text-primary);
  }

  &__user-role {
    font-size: 10px;
    color: var(--text-muted);
  }
}

.glass-md {
  backdrop-filter: blur(12px) saturate(150%);
  -webkit-backdrop-filter: blur(12px) saturate(150%);
  background: rgba(11, 15, 20, 0.75);
  border-bottom: 1px solid rgba(148, 163, 184, 0.08);
}
</style>
```

---

## 3. BottomHudBar 整改方案

### 3.1 视觉重构

**整改前**：阶段名称平铺 + 单条进度条
**整改后**：阶段进度条 + 数值 + 阶段描述 + 步骤导航

```
┌──────────────────────────────────────────────────────────────────────────────┐
│  [阶段 5/19]  GATEWAY_RELEASE_HASH_VERIFY                            ▶ 暂停  │
│  ━━━━━━━━━━●━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  26.3%   │
│  IDLE  1  2  3  4  [5]  6  7  8  9  10  11  12  13  14  15  16  17  18  19  │
│              校验发布哈希 · Gateway 正在从链上比对 FirmwareReleaseRegistry    │
└──────────────────────────────────────────────────────────────────────────────┘
```

### 3.2 完整代码

```vue
<!-- apps/console-web/src/components/hud/BottomHudBar.vue -->
<template>
  <footer class="bottom-hud glass-md">
    <!-- 左侧：阶段信息 -->
    <div class="bottom-hud__info">
      <div class="bottom-hud__phase-tag">
        <span class="bottom-hud__phase-label">阶段</span>
        <span class="bottom-hud__phase-number">{{ currentIndex + 1 }}<span class="bottom-hud__phase-total">/{{ totalPhases }}</span></span>
      </div>

      <div class="bottom-hud__divider"></div>

      <div class="bottom-hud__phase-content">
        <div class="bottom-hud__phase-name">
          <span class="bottom-hud__phase-dot pulsing" :style="{ background: phaseColor }"></span>
          {{ currentPhase.name }}
        </div>
        <div class="bottom-hud__phase-desc">{{ currentPhase.description }}</div>
      </div>
    </div>

    <!-- 中间：进度条 + 步骤点 -->
    <div class="bottom-hud__progress">
      <div class="bottom-hud__progress-bar">
        <div
          class="bottom-hud__progress-fill"
          :style="{ width: `${progressPercent}%`, background: phaseColor }"
        ></div>
      </div>

      <div class="bottom-hud__steps">
        <button
          v-for="(phase, idx) in phases"
          :key="phase.id"
          class="bottom-hud__step"
          :class="{
            'is-passed': idx < currentIndex,
            'is-current': idx === currentIndex,
            'is-pending': idx > currentIndex,
          }"
          :title="phase.name"
          @click="$emit('jump', idx)"
        >
          <span class="bottom-hud__step-dot"></span>
        </button>
      </div>
    </div>

    <!-- 右侧：进度数值 + 控制 -->
    <div class="bottom-hud__controls">
      <div class="bottom-hud__percent">
        <span class="bottom-hud__percent-value">{{ progressPercent.toFixed(1) }}</span>
        <span class="bottom-hud__percent-unit">%</span>
      </div>

      <div class="bottom-hud__divider"></div>

      <button
        class="bottom-hud__btn"
        :class="{ 'is-playing': isPlaying }"
        :title="isPlaying ? '暂停' : '播放'"
        @click="$emit('toggle-play')"
      >
        <Icon :name="isPlaying ? 'solar:pause-bold' : 'solar:play-bold'" :size="14" />
      </button>

      <button
        class="bottom-hud__btn"
        title="重置"
        @click="$emit('reset')"
      >
        <Icon name="solar:restart-bold" :size="14" />
      </button>

      <button
        class="bottom-hud__btn"
        title="下一步"
        @click="$emit('next')"
      >
        <Icon name="solar:skip-next-bold" :size="14" />
      </button>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/shared/Icon.vue'

interface Phase {
  id: string
  name: string
  description: string
  domain: 'idle' | 'cloud' | 'vehicle' | 'blockchain'
}

interface Props {
  phases: Phase[]
  currentIndex: number
  isPlaying: boolean
}

const props = defineProps<Props>()

defineEmits<{
  (e: 'jump', idx: number): void
  (e: 'toggle-play'): void
  (e: 'reset'): void
  (e: 'next'): void
}>()

const totalPhases = computed(() => props.phases.length)
const currentPhase = computed(() => props.phases[props.currentIndex])
const progressPercent = computed(() => ((props.currentIndex + 1) / totalPhases.value) * 100)

const phaseColor = computed(() => {
  const colorMap = {
    idle: 'var(--text-muted)',
    cloud: 'var(--color-primary)',
    vehicle: 'var(--scene-flow-green)',
    blockchain: 'var(--scene-flow-purple)',
  }
  return colorMap[currentPhase.value?.domain || 'idle']
})
</script>

<style lang="scss" scoped>
.bottom-hud {
  height: 64px;
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 0 20px;
  border-top: 1px solid var(--border-subtle);
  position: sticky;
  bottom: 0;
  z-index: var(--z-sticky);

  // ============ 左侧阶段信息 ============
  &__info {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 280px;
  }

  &__phase-tag {
    display: flex;
    flex-direction: column;
    align-items: center;
    line-height: 1.1;
  }

  &__phase-label {
    font-size: 10px;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  &__phase-number {
    font-family: var(--font-family-numeric);
    font-size: 18px;
    font-weight: 700;
    color: var(--text-primary);
    font-variant-numeric: tabular-nums;
  }

  &__phase-total {
    font-size: 12px;
    color: var(--text-muted);
    font-weight: 500;
  }

  &__phase-content {
    display: flex;
    flex-direction: column;
    gap: 2px;
    overflow: hidden;
  }

  &__phase-name {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 13px;
    font-weight: 600;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &__phase-dot {
    width: 6px; height: 6px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  &__phase-dot.pulsing { animation: dot-pulse 2s ease-in-out infinite; }

  &__phase-desc {
    font-size: 11px;
    color: var(--text-tertiary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 280px;
  }

  &__divider {
    width: 1px;
    height: 32px;
    background: var(--border-color);
  }

  // ============ 中间进度条 ============
  &__progress {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }

  &__progress-bar {
    position: relative;
    height: 4px;
    background: var(--bg-overlay);
    border-radius: 2px;
    overflow: hidden;
  }

  &__progress-fill {
    height: 100%;
    border-radius: 2px;
    transition: width 0.4s ease;
  }

  &__steps {
    display: flex;
    justify-content: space-between;
    align-items: center;
    height: 8px;
  }

  &__step {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    background: transparent;
    border: none;
    cursor: pointer;

    &-dot {
      width: 6px; height: 6px;
      border-radius: 50%;
      background: var(--border-strong);
      transition: all 0.15s ease;
    }

    &.is-passed &-dot { background: var(--color-success); }
    &.is-current &-dot {
      background: var(--color-primary);
      width: 10px; height: 10px;
      box-shadow: 0 0 0 3px var(--color-primary-muted);
    }

    &:hover &-dot {
      transform: scale(1.3);
      background: var(--color-primary);
    }
  }

  // ============ 右侧控制 ============
  &__controls {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  &__percent {
    display: flex;
    align-items: baseline;
    gap: 1px;
    font-family: var(--font-family-numeric);
  }

  &__percent-value {
    font-size: 14px;
    font-weight: 600;
    color: var(--text-primary);
    font-variant-numeric: tabular-nums;
  }

  &__percent-unit {
    font-size: 11px;
    color: var(--text-muted);
  }

  &__btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px; height: 32px;
    background: transparent;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    color: var(--text-tertiary);
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover {
      background: var(--color-primary-subtle);
      border-color: var(--color-primary);
      color: var(--color-primary);
    }

    &.is-playing {
      background: var(--color-primary-muted);
      border-color: var(--color-primary);
      color: var(--color-primary);
    }
  }
}

.glass-md {
  backdrop-filter: blur(12px) saturate(150%);
  -webkit-backdrop-filter: blur(12px) saturate(150%);
  background: rgba(11, 15, 20, 0.75);
  border-top: 1px solid rgba(148, 163, 184, 0.08);
}

@keyframes dot-pulse {
  0%, 100% { box-shadow: 0 0 0 2px rgba(74, 158, 255, 0.2); }
  50%      { box-shadow: 0 0 0 5px transparent; }
}
</style>
```

---

## 4. 关键设计决策

### 4.1 为什么玻璃态用 rgba(11,15,20,0.75)？
- 基础色 #0B0F14，alpha 75% 让背景透出
- 上面再加 `backdrop-filter: blur(12px) saturate(150%)` 双倍玻璃感
- 避免 HUD 与 3D 画布"硬边"分割

### 4.2 为什么数字都用等宽字体？
- 5/19、26.3%、32ms、1383 这些数字需要列对齐
- 等宽字体 + `font-variant-numeric: tabular-nums` 让数字位宽一致
- 区块链高度、时延等运维数据"扫读友好"

### 4.3 为什么步骤点用 6px 圆点 + current 放大到 10px？
- 19 个步骤挤在一行，6px 圆点不挤
- 当前步骤放大到 10px + 蓝色光晕，**视觉重心明确**
- 点击 hover 时 scale(1.3) 给反馈

### 4.4 为什么阶段描述限制 280px？
- 19 阶段描述可能很长
- 限制宽度 + ellipsis 避免打破布局
- 完整描述可通过 tooltip 展示

### 4.5 为什么 TopHudBar 高度 64px，BottomHudBar 高度 64px？
- 64 = 黄金 8 倍数（8 × 8）
- 总占 128px，Dashboard 主舞台 viewport - 128px ≈ 720px（典型笔记本）
- 移动端 56 + 56 = 112px（响应式调整）

---

## 5. 与 v3.0 设计系统的对齐

| 设计系统项 | HUD 应用 |
|-----------|---------|
| 主色 #4A9EFF | 用户头像渐变、当前模式、激活按钮 |
| 5 级背景 | HUD 用 rgba base 75% 玻璃层 |
| 数字等宽 | 阶段号、百分比、时延、区块号、运行时间 |
| 状态点 | 链路状态（绿/黄/红）+ 阶段圆点（4 域 4 色） |
| 阴影分层 | 无（用 1px border 替代） |
| 玻璃态 | backdrop-filter: blur(12px) |
| 圆角 | 按钮 6px、avatar 4px |
| 间距 | gap 16-24px，padding 20px |

---

## 6. 响应式

```scss
@media (max-width: 1024px) {
  .top-hud__center { gap: 16px; }       // 中间指标缩小间距
  .top-hud__user-info { display: none; } // 移动端隐藏用户详情
  .top-hud__mode-label { display: none; } // 移动端隐藏"当前模式"文字
}

@media (max-width: 768px) {
  .top-hud { height: 56px; padding: 0 12px; }
  .bottom-hud { height: 56px; padding: 0 12px; }
  .bottom-hud__info { min-width: 180px; }
  .bottom-hud__steps { display: none; }  // 移动端隐藏步骤点（信息密度）
  .top-hud__action { width: 28px; height: 28px; }
}
```

---

## 7. 文件路径

| 文件 | 路径 | 行数 |
|------|------|------|
| TopHudBar.vue | components/hud/ | ~280 |
| BottomHudBar.vue | components/hud/ | ~280 |

**总计**：~560 行 · 全部 v3.0 规范 · 与现有 sceneStore 兼容
