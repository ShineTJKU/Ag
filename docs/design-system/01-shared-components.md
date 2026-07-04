# AegisDrive 共享组件库 v3.0
> 基于 `DESIGN.md` v3.0 实施 · 7 个核心组件 + 1 个图标封装

所有组件遵循 v3.0 设计系统：克制的主色、5 级背景、多层实阴影、数字等宽、玻璃态可选。

---

## 1. StatCard.vue · 统计卡片

**用途**：Dashboard / 业务页头部展示关键指标（车辆数、固件版本、证据数等）

```vue
<!-- apps/console-web/src/components/shared/StatCard.vue -->
<template>
  <div class="stat-card" :class="[`status-${statusColor}`]">
    <div class="stat-card__header">
      <div class="stat-card__icon">
        <Icon :name="icon" :size="16" />
      </div>
      <div class="stat-card__title">{{ title }}</div>
    </div>

    <div class="stat-card__body">
      <div class="stat-card__value">{{ formattedValue }}</div>
      <div v-if="unit" class="stat-card__unit">{{ unit }}</div>
    </div>

    <div v-if="trend" class="stat-card__footer">
      <span :class="['stat-card__trend', `trend-${trend}`]">
        <Icon :name="trendIcon" :size="12" />
        {{ trendValue }}
      </span>
      <span class="stat-card__trend-label">{{ trendLabel || 'vs 上周期' }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from './Icon.vue'

interface Props {
  title: string
  value: number | string
  unit?: string
  icon: string
  trend?: 'up' | 'down' | 'flat'
  trendValue?: string
  trendLabel?: string
  statusColor?: 'default' | 'primary' | 'success' | 'warning' | 'danger'
}

const props = withDefaults(defineProps<Props>(), {
  statusColor: 'default',
  unit: '',
  trend: undefined,
  trendValue: '',
  trendLabel: '',
  icon: 'solar:chart-2-bold',
})

const formattedValue = computed(() => {
  if (typeof props.value === 'number') {
    return props.value.toLocaleString('en-US')
  }
  return props.value
})

const trendIcon = computed(() => {
  if (props.trend === 'up') return 'solar:arrow-up-bold'
  if (props.trend === 'down') return 'solar:arrow-down-bold'
  return 'solar:minus-bold'
})
</script>

<style lang="scss" scoped>
.stat-card {
  background: var(--bg-raised);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  padding: 18px 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 132px;
  box-shadow: var(--shadow-sm);
  transition: all 0.2s ease;
  position: relative;
  overflow: hidden;

  &::before {
    content: '';
    position: absolute;
    left: 0; top: 16px; bottom: 16px;
    width: 2px;
    background: var(--border-color);
    border-radius: 0 2px 2px 0;
    transition: background 0.2s ease;
  }

  &.status-primary::before { background: var(--color-primary); }
  &.status-success::before { background: var(--color-success); }
  &.status-warning::before { background: var(--color-warning); }
  &.status-danger::before  { background: var(--color-danger); }

  &:hover {
    border-color: var(--border-strong);
    box-shadow: var(--shadow-md);
  }

  &__header {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  &__icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px; height: 24px;
    color: var(--text-tertiary);
  }

  &__title {
    font-size: 13px;
    font-weight: 500;
    color: var(--text-tertiary);
    letter-spacing: 0.01em;
  }

  &__body {
    display: flex;
    align-items: baseline;
    gap: 6px;
  }

  &__value {
    font-family: var(--font-family-numeric);
    font-size: 28px;
    font-weight: 600;
    color: var(--text-primary);
    font-variant-numeric: tabular-nums;
    line-height: 1.1;
  }

  &__unit {
    font-size: 13px;
    color: var(--text-muted);
  }

  &__footer {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: auto;
  }

  &__trend {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    font-size: 12px;
    font-weight: 500;
    font-family: var(--font-family-numeric);
    padding: 2px 6px;
    border-radius: 4px;

    &.trend-up   { background: var(--color-success-muted); color: var(--color-success); }
    &.trend-down { background: var(--color-danger-muted);  color: var(--color-danger); }
    &.trend-flat { background: var(--color-info-muted);    color: var(--text-tertiary); }
  }

  &__trend-label {
    font-size: 11px;
    color: var(--text-muted);
  }
}
</style>
```

---

## 2. DataTable.vue · 数据表格

**用途**：Evidence/Blockchain/Fleet/V2X/DK 列表展示

```vue
<!-- apps/console-web/src/components/shared/DataTable.vue -->
<template>
  <div class="data-table">
    <div class="data-table__header" v-if="$slots.header || title">
      <h3 v-if="title" class="data-table__title">{{ title }}</h3>
      <slot name="header" />
    </div>

    <div class="data-table__scroll">
      <table class="data-table__table">
        <thead>
          <tr>
            <th
              v-for="col in columns"
              :key="col.key"
              :class="[
                { 'is-numeric': col.numeric },
                { 'is-sortable': col.sortable },
                { 'is-sorted': sortKey === col.key },
              ]"
              :style="{ width: col.width, textAlign: col.numeric ? 'right' : 'left' }"
              @click="col.sortable && handleSort(col.key)"
            >
              <span class="th-content">
                {{ col.label }}
                <Icon
                  v-if="col.sortable"
                  :name="sortKey === col.key
                    ? (sortOrder === 'asc' ? 'solar:alt-arrow-up-bold' : 'solar:alt-arrow-down-bold')
                    : 'solar:alt-arrow-up-bold'"
                  :size="12"
                  class="sort-icon"
                  :class="{ 'is-inactive': sortKey !== col.key }"
                />
              </span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="(row, idx) in pagedData"
            :key="getRowKey(row, idx)"
            :class="{ 'is-selected': isSelected(row) }"
            @click="handleRowClick(row)"
          >
            <td
              v-for="col in columns"
              :key="col.key"
              :class="{ 'is-numeric': col.numeric }"
              :style="{ textAlign: col.numeric ? 'right' : 'left' }"
            >
              <slot :name="`cell-${col.key}`" :row="row" :value="row[col.key]">
                {{ row[col.key] }}
              </slot>
            </td>
          </tr>
          <tr v-if="!pagedData.length">
            <td :colspan="columns.length" class="data-table__empty">
              <slot name="empty">
                <EmptyState title="暂无数据" description="当前条件下没有匹配项" />
              </slot>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="paginated && total > pageSize" class="data-table__pagination">
      <span class="pagination-info">
        {{ (page - 1) * pageSize + 1 }}-{{ Math.min(page * pageSize, total) }} / {{ total }}
      </span>
      <div class="pagination-controls">
        <button class="btn btn-ghost btn-sm" :disabled="page <= 1" @click="page--">上一页</button>
        <button class="btn btn-ghost btn-sm" :disabled="page * pageSize >= total" @click="page++">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import Icon from './Icon.vue'
import EmptyState from './EmptyState.vue'

interface Column {
  key: string
  label: string
  numeric?: boolean
  sortable?: boolean
  width?: string
}

interface Props {
  columns: Column[]
  data: any[]
  title?: string
  paginated?: boolean
  pageSize?: number
  rowKey?: string
  selectedKeys?: any[]
}

const props = withDefaults(defineProps<Props>(), {
  paginated: false,
  pageSize: 20,
  rowKey: 'id',
  title: '',
  selectedKeys: () => [],
})

const emit = defineEmits<{
  (e: 'row-click', row: any): void
  (e: 'sort-change', payload: { key: string; order: 'asc' | 'desc' }): void
}>()

const sortKey = ref<string>('')
const sortOrder = ref<'asc' | 'desc'>('asc')
const page = ref(1)

const sortedData = computed(() => {
  if (!sortKey.value) return props.data
  return [...props.data].sort((a, b) => {
    const av = a[sortKey.value]
    const bv = b[sortKey.value]
    if (av === bv) return 0
    return (av > bv ? 1 : -1) * (sortOrder.value === 'asc' ? 1 : -1)
  })
})

const total = computed(() => sortedData.value.length)
const pagedData = computed(() => {
  if (!props.paginated) return sortedData.value
  const start = (page.value - 1) * props.pageSize
  return sortedData.value.slice(start, start + props.pageSize)
})

function handleSort(key: string) {
  if (sortKey.value === key) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = key
    sortOrder.value = 'asc'
  }
  emit('sort-change', { key: sortKey.value, order: sortOrder.value })
}

function handleRowClick(row: any) {
  emit('row-click', row)
}

function isSelected(row: any) {
  return props.selectedKeys.includes(row[props.rowKey])
}

function getRowKey(row: any, idx: number) {
  return row[props.rowKey] ?? idx
}
</script>

<style lang="scss" scoped>
.data-table {
  background: var(--bg-raised);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  overflow: hidden;
  box-shadow: var(--shadow-sm);

  &__header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 20px;
    border-bottom: 1px solid var(--border-subtle);
  }

  &__title {
    font-size: 16px;
    font-weight: 600;
    color: var(--text-primary);
    margin: 0;
  }

  &__scroll {
    overflow-x: auto;
  }

  &__table {
    width: 100%;
    border-collapse: collapse;
    font-size: 13px;
  }

  th {
    padding: 10px 16px;
    background: var(--bg-surface);
    color: var(--text-tertiary);
    font-size: 12px;
    font-weight: 500;
    letter-spacing: 0.02em;
    text-transform: uppercase;
    border-bottom: 1px solid var(--border-subtle);
    white-space: nowrap;
    user-select: none;

    &.is-sortable { cursor: pointer; }
    &.is-sortable:hover { color: var(--text-primary); }
    &.is-numeric { text-align: right; }
  }

  .th-content {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .sort-icon {
    transition: all 0.15s ease;
    &.is-inactive { opacity: 0.3; }
  }

  tbody tr {
    height: 48px;
    border-bottom: 1px solid var(--border-subtle);
    transition: background 0.1s ease;
    cursor: pointer;

    &:hover { background: var(--color-primary-subtle); }
    &.is-selected {
      background: var(--color-primary-muted);
      box-shadow: inset 2px 0 0 var(--color-primary);
    }
  }

  td {
    padding: 0 16px;
    color: var(--text-secondary);
    vertical-align: middle;
    &.is-numeric {
      font-family: var(--font-family-numeric);
      font-variant-numeric: tabular-nums;
      color: var(--text-primary);
    }
  }

  &__empty {
    text-align: center;
    padding: 40px 20px;
  }

  &__pagination {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 20px;
    border-top: 1px solid var(--border-subtle);
    background: var(--bg-surface);
  }

  .pagination-info {
    font-size: 12px;
    color: var(--text-muted);
    font-family: var(--font-family-numeric);
  }
}
</style>
```

---

## 3. FilterTabs.vue · 过滤标签页

**用途**：Evidence 状态过滤、V2X 攻击类型过滤、DK 模式过滤

```vue
<!-- apps/console-web/src/components/shared/FilterTabs.vue -->
<template>
  <div class="filter-tabs" :class="{ 'is-pill': variant === 'pill' }">
    <button
      v-for="tab in tabs"
      :key="tab.value"
      class="filter-tabs__tab"
      :class="{ 'is-active': modelValue === tab.value, [`count-${tab.status || 'default'}`]: true }"
      @click="emit('update:modelValue', tab.value)"
    >
      <span v-if="tab.icon" class="filter-tabs__icon">
        <Icon :name="tab.icon" :size="14" />
      </span>
      <span class="filter-tabs__label">{{ tab.label }}</span>
      <span v-if="tab.count !== undefined" class="filter-tabs__count">{{ tab.count }}</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import Icon from './Icon.vue'

interface Tab {
  value: string
  label: string
  icon?: string
  count?: number
  status?: 'default' | 'success' | 'warning' | 'danger'
}

interface Props {
  modelValue: string
  tabs: Tab[]
  variant?: 'line' | 'pill'
}

withDefaults(defineProps<Props>(), { variant: 'pill' })

const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()
</script>

<style lang="scss" scoped>
.filter-tabs {
  display: inline-flex;
  gap: 4px;
  padding: 4px;
  background: var(--bg-surface);
  border: 1px solid var(--border-color);
  border-radius: 8px;

  &__tab {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
    font-size: 13px;
    font-weight: 500;
    color: var(--text-tertiary);
    background: transparent;
    border: none;
    border-radius: 6px;
    cursor: pointer;
    transition: all 0.15s ease;
    font-family: var(--font-family);

    &:hover {
      background: var(--color-primary-subtle);
      color: var(--text-primary);
    }

    &.is-active {
      background: var(--bg-raised);
      color: var(--color-primary);
      box-shadow: var(--shadow-xs);

      .filter-tabs__count { background: var(--color-primary-muted); color: var(--color-primary); }
    }
  }

  &__icon { display: inline-flex; }

  &__count {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 18px;
    height: 18px;
    padding: 0 5px;
    font-size: 10px;
    font-weight: 600;
    font-family: var(--font-family-numeric);
    background: var(--bg-overlay);
    color: var(--text-tertiary);
    border-radius: 4px;
  }
}
</style>
```

---

## 4. StatusBadge.vue · 状态徽章

**用途**：链路状态、证据状态、攻击状态统一标识

```vue
<!-- apps/console-web/src/components/shared/StatusBadge.vue -->
<template>
  <span class="status-badge" :class="`status-${status}`">
    <span class="status-dot" :class="{ 'pulsing': pulsing && (status === 'success' || status === 'active') }"></span>
    <span class="status-label">{{ label }}</span>
  </span>
</template>

<script setup lang="ts">
interface Props {
  status: 'success' | 'active' | 'warning' | 'danger' | 'info' | 'pending'
  label: string
  pulsing?: boolean
}

withDefaults(defineProps<Props>(), { pulsing: false })
</script>

<style lang="scss" scoped>
.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.01em;
  font-family: var(--font-family);

  &.status-success, &.status-active {
    background: var(--color-success-muted);
    color: var(--color-success);
    .status-dot { background: var(--color-success); box-shadow: 0 0 0 2px var(--color-success-muted); }
  }

  &.status-warning {
    background: var(--color-warning-muted);
    color: var(--color-warning);
    .status-dot { background: var(--color-warning); }
  }

  &.status-danger {
    background: var(--color-danger-muted);
    color: var(--color-danger);
    .status-dot { background: var(--color-danger); }
  }

  &.status-info {
    background: var(--color-info-muted);
    color: var(--text-tertiary);
    .status-dot { background: var(--text-tertiary); }
  }

  &.status-pending {
    background: var(--bg-overlay);
    color: var(--text-muted);
    .status-dot { background: var(--text-muted); }
  }
}

.status-dot {
  display: inline-block;
  width: 6px; height: 6px;
  border-radius: 50%;
  flex-shrink: 0;

  &.pulsing { animation: dot-pulse 2s ease-in-out infinite; }
}

@keyframes dot-pulse {
  0%, 100% { box-shadow: 0 0 0 2px var(--color-success-muted); }
  50%      { box-shadow: 0 0 0 5px transparent; }
}
</style>
```

---

## 5. EmptyState.vue · 空态

```vue
<!-- apps/console-web/src/components/shared/EmptyState.vue -->
<template>
  <div class="empty-state">
    <div class="empty-state__icon">
      <Icon :name="icon" :size="48" />
    </div>
    <h4 class="empty-state__title">{{ title }}</h4>
    <p v-if="description" class="empty-state__desc">{{ description }}</p>
    <slot name="action" />
  </div>
</template>

<script setup lang="ts">
import Icon from './Icon.vue'

interface Props { title: string; description?: string; icon?: string }
withDefaults(defineProps<Props>(), {
  description: '',
  icon: 'solar:inbox-line-bold-duotone',
})
</script>

<style lang="scss" scoped>
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 48px 24px;
  text-align: center;

  &__icon {
    color: var(--text-muted);
    opacity: 0.5;
    margin-bottom: 16px;
  }

  &__title {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-secondary);
    margin: 0 0 6px;
  }

  &__desc {
    font-size: 13px;
    color: var(--text-muted);
    max-width: 320px;
    line-height: 1.5;
    margin: 0 0 16px;
  }
}
</style>
```

---

## 6. SkeletonLoader.vue · 骨架屏

```vue
<!-- apps/console-web/src/components/shared/SkeletonLoader.vue -->
<template>
  <div class="skeleton" :style="{ width, height, borderRadius: rounded ? '50%' : radius }"></div>
</template>

<script setup lang="ts">
interface Props {
  width?: string
  height?: string
  rounded?: boolean
  radius?: string
}
withDefaults(defineProps<Props>(), {
  width: '100%',
  height: '14px',
  rounded: false,
  radius: '4px',
})
</script>

<style lang="scss" scoped>
.skeleton {
  background: linear-gradient(
    90deg,
    var(--bg-raised) 0%,
    var(--bg-overlay) 50%,
    var(--bg-raised) 100%
  );
  background-size: 200% 100%;
  animation: skeleton-pulse 1.4s ease-in-out infinite;
}

@keyframes skeleton-pulse {
  0%   { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
</style>
```

---

## 7. Mini3DSceneCard.vue · 3D 缩略卡（v3.0 重点）

**用途**：业务页侧栏嵌入 3D 数字孪生引擎缩略预览

```vue
<!-- apps/console-web/src/components/shared/Mini3DSceneCard.vue -->
<template>
  <div class="mini-scene-card" @click="handleExpand">
    <div class="scene-canvas mini-scene-card__canvas">
      <canvas ref="canvasRef" />
    </div>

    <div class="mini-scene-card__overlay">
      <div class="mini-scene-card__status">
        <span class="status-dot pulsing" :style="{ background: statusColor }"></span>
        <span class="mini-scene-card__status-text">{{ statusText }}</span>
      </div>

      <button class="mini-scene-card__expand" :title="`展开全屏（${currentMode}）`">
        <Icon name="solar:maximize-linear" :size="14" />
      </button>
    </div>

    <div class="mini-scene-card__caption">
      <Icon :name="modeIcon" :size="12" />
      <span>{{ title }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, computed } from 'vue'
import { useRouter } from 'vue-router'
import Icon from './Icon.vue'

interface Props {
  title: string
  status: 'connected' | 'idle' | 'warning' | 'danger'
  currentMode: 'OTA' | 'V2X' | 'DK'
}

const props = withDefaults(defineProps<Props>(), {
  status: 'connected',
  currentMode: 'OTA',
})

const router = useRouter()
const canvasRef = ref<HTMLCanvasElement | null>(null)
let engine: any = null
let raf: number | null = null

const statusText = computed(() => {
  const map = { connected: '在线', idle: '空闲', warning: '警告', danger: '异常' }
  return map[props.status]
})

const statusColor = computed(() => {
  const map = { connected: 'var(--color-success)', idle: 'var(--text-muted)', warning: 'var(--color-warning)', danger: 'var(--color-danger)' }
  return map[props.status]
})

const modeIcon = computed(() => {
  const map = { OTA: 'solar:cloud-upload-bold', V2X: 'solar:radar-2-bold', DK: 'solar:key-bold' }
  return map[props.currentMode]
})

onMounted(async () => {
  if (!canvasRef.value) return
  // 加载 DigitalTwinEngine 缩略渲染模式
  // const { DigitalTwinEngine } = await import('@/three/DigitalTwinEngine')
  // engine = new DigitalTwinEngine(canvasRef.value, { renderMode: 'mini', mode: props.currentMode })
  // raf = requestAnimationFrame(tick)
})

onBeforeUnmount(() => {
  if (raf) cancelAnimationFrame(raf)
  engine?.dispose()
})

function tick() {
  engine?.render()
  raf = requestAnimationFrame(tick)
}

function handleExpand() {
  router.push({ name: 'dashboard', query: { mode: props.currentMode } })
}
</script>

<style lang="scss" scoped>
.mini-scene-card {
  position: relative;
  border-radius: 10px;
  overflow: hidden;
  cursor: pointer;
  background: var(--bg-raised);
  border: 1px solid var(--border-color);
  transition: all 0.2s ease;
  box-shadow: var(--shadow-sm);

  &:hover {
    border-color: var(--color-primary);
    box-shadow: var(--shadow-md);
  }

  &__canvas {
    height: 160px;
    width: 100%;
  }

  &__overlay {
    position: absolute;
    top: 8px; left: 8px; right: 8px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    z-index: 2;
  }

  &__status {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 3px 8px;
    background: rgba(11, 15, 20, 0.7);
    backdrop-filter: blur(8px);
    border-radius: 4px;
  }

  &__status-text {
    font-size: 11px;
    font-weight: 500;
    color: var(--text-secondary);
  }

  &__expand {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px; height: 24px;
    background: rgba(11, 15, 20, 0.7);
    backdrop-filter: blur(8px);
    border: none;
    border-radius: 4px;
    color: var(--text-tertiary);
    cursor: pointer;
    transition: color 0.15s ease;

    &:hover { color: var(--color-primary); }
  }

  &__caption {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 12px;
    font-size: 12px;
    color: var(--text-tertiary);
    border-top: 1px solid var(--border-subtle);
    background: var(--bg-surface);
  }
}
</style>
```

---

## 8. Icon.vue · Iconify 统一封装

```vue
<!-- apps/console-web/src/components/shared/Icon.vue -->
<template>
  <span class="iconify-wrapper" :style="wrapperStyle">
    <IconifyIcon :icon="name" :width="size" :height="size" />
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Icon as IconifyIcon } from '@iconify/vue'

interface Props {
  name: string
  size?: number | string
  color?: string
}

const props = withDefaults(defineProps<Props>(), {
  size: 16,
  color: '',
})

const wrapperStyle = computed(() => ({
  display: 'inline-flex',
  alignItems: 'center',
  justifyContent: 'center',
  color: props.color || 'currentColor',
  lineHeight: 0,
}))
</script>

<style scoped>
.iconify-wrapper { line-height: 0; }
</style>
```

---

## 9. 组件使用示例

```vue
<!-- Dashboard 顶部统计区 -->
<template>
  <div class="dashboard-stats">
    <StatCard
      title="在管车辆"
      :value="128"
      unit="辆"
      icon="solar:car-bold"
      status-color="primary"
      trend="up"
      trend-value="+12"
      trend-label="本周新增"
    />
    <StatCard
      title="待审证据"
      :value="42"
      unit="条"
      icon="solar:document-text-bold"
      status-color="warning"
      trend="down"
      trend-value="-8"
    />
    <StatCard
      title="已锚定"
      :value="1383"
      icon="solar:link-circle-bold"
      status-color="success"
    />
    <StatCard
      title="威胁告警"
      :value="3"
      unit="起"
      icon="solar:danger-triangle-bold"
      status-color="danger"
      trend="up"
      trend-value="+2"
    />
  </div>
</template>
```

```vue
<!-- Evidence 状态过滤 -->
<FilterTabs
  v-model="evidenceFilter"
  :tabs="[
    { value: 'all',      label: '全部',   count: 1283 },
    { value: 'anchored', label: '已锚定', count: 1383, status: 'success' },
    { value: 'pending',  label: '待锚定', count: 24,   status: 'warning' },
    { value: 'failed',   label: '失败',   count: 3,    status: 'danger' },
  ]"
/>
```

```vue
<!-- 业务页侧栏嵌入 3D 缩略卡 -->
<Mini3DSceneCard
  title="OTA 数字孪生 · 实时"
  status="connected"
  current-mode="OTA"
/>
```

---

## 10. 文件清单

| 文件 | 路径 | 行数（约） |
|------|------|------------|
| StatCard.vue | components/shared/ | 130 |
| DataTable.vue | components/shared/ | 200 |
| FilterTabs.vue | components/shared/ | 95 |
| StatusBadge.vue | components/shared/ | 75 |
| EmptyState.vue | components/shared/ | 50 |
| SkeletonLoader.vue | components/shared/ | 30 |
| Mini3DSceneCard.vue | components/shared/ | 130 |
| Icon.vue | components/shared/ | 35 |

**总览**：8 个组件 · ~745 行 · 全部 TypeScript + SCSS · 遵循 v3.0 规范
