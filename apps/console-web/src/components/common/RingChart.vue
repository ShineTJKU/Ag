<template>
  <div
    class="ring-chart"
    :style="{ width: px + 'px', height: px + 'px' }"
  >
    <svg
      :width="px"
      :height="px"
      :viewBox="`0 0 ${px} ${px}`"
      class="ring-chart__svg"
    >
      <!-- Background track -->
      <circle
        :cx="cx"
        :cy="cy"
        :r="radius"
        fill="none"
        :stroke="trackColor"
        :stroke-width="strokeWidth"
      />
      <!-- Progress arc -->
      <circle
        v-if="hasData"
        :cx="cx"
        :cy="cy"
        :r="radius"
        fill="none"
        :stroke="arcColor"
        :stroke-width="strokeWidth"
        :stroke-dasharray="circumference"
        :stroke-dashoffset="dashOffset"
        stroke-linecap="round"
        :transform="`rotate(-90 ${cx} ${cy})`"
        class="ring-chart__arc"
      />
    </svg>
    <div class="ring-chart__center">
      <template v-if="hasData">
        <span
          class="ring-chart__pct"
          :style="{ color: arcColor, fontSize: pctFontSize + 'px' }"
        >{{ displayPct }}<small v-if="size === 'md'">%</small></span>
        <span
          v-if="size === 'md' && label"
          class="ring-chart__label"
        >{{ label }}</span>
      </template>
      <template v-else>
        <span class="ring-chart__nodata">暂无数据</span>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  /** 0~100 的百分比，null/undefined 表示无数据 */
  percentage?: number | null
  /** sm = 40px, md = 80px, lg = 120px, xl = 144px */
  size?: 'sm' | 'md' | 'lg' | 'xl'
  /** 中心标签（仅 md 显示） */
  label?: string
  /** 自定义弧色，不传则按百分比自动着色 */
  color?: string
  /** 显式指定直径，优先级高于 size */
  diameter?: number
}>(), {
  size: 'md',
})

const px = computed(() => {
  if (typeof props.diameter === 'number' && props.diameter > 0) return props.diameter
  if (props.size === 'sm') return 40
  if (props.size === 'md') return 80
  if (props.size === 'lg') return 120
  return 144
})
const strokeWidth = computed(() => {
  if (props.size === 'sm') return 3.5
  if (props.size === 'md') return 5
  if (props.size === 'lg') return 8
  return 10
})
const radius = computed(() => (px.value - strokeWidth.value) / 2 - 1)
const cx = computed(() => px.value / 2)
const cy = computed(() => px.value / 2)
const circumference = computed(() => 2 * Math.PI * radius.value)

const hasData = computed(() => props.percentage != null && !isNaN(props.percentage))
const displayPct = computed(() => hasData.value ? Math.round(props.percentage!) : 0)

const dashOffset = computed(() => {
  if (!hasData.value) return circumference.value
  const pct = Math.max(0, Math.min(100, props.percentage!))
  return circumference.value * (1 - pct / 100)
})

const trackColor = 'rgba(148, 163, 184, 0.10)'

const arcColor = computed(() => {
  if (props.color) return props.color
  if (!hasData.value) return '#64748b'
  const pct = props.percentage!
  if (pct >= 80) return '#26D969'
  if (pct >= 50) return '#F5A623'
  if (pct > 0) return '#F0475B'
  return '#94a3b8'
})

const pctFontSize = computed(() => {
  if (props.size === 'sm') return 10
  if (props.size === 'md') return 18
  if (props.size === 'lg') return 28
  return 34
})
</script>

<style lang="scss" scoped>
.ring-chart {
  position: relative; display: inline-flex; align-items: center; justify-content: center;
  flex-shrink: 0;

  &__svg { display: block; }

  &__arc { transition: stroke-dashoffset 0.5s cubic-bezier(0.16, 1, 0.3, 1); }

  &__center {
    position: absolute; inset: 0;
    display: flex; flex-direction: column; align-items: center; justify-content: center;
    pointer-events: none;
  }

  &__pct {
    font-weight: 700; font-family: 'JetBrains Mono', monospace; line-height: 1;
    small { font-size: 10px; font-weight: 500; opacity: 0.7; margin-left: 1px; }
  }

  &__label {
    font-size: 9px; color: #94a3b8; margin-top: 2px; white-space: nowrap;
  }

  &__nodata {
    font-size: 8px; color: #64748b; text-align: center; line-height: 1.2;
  }
}

.ring-chart:deep(.ring-chart__pct) {
  small {
    font-size: clamp(10px, 22%, 14px);
  }
}
</style>
