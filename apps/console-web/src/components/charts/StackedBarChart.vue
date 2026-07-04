<template>
  <div class="stacked-bar-chart">
    <div
      v-if="hasData"
      class="stacked-bar-chart__track"
      :style="{ height: `${height}px` }"
    >
      <div
        v-for="segment in normalizedSegments"
        :key="segment.key"
        class="stacked-bar-chart__segment"
        :title="`${segment.label} ${segment.value}`"
        :style="{
          width: `${segment.width}%`,
          background: segment.color,
        }"
      />
    </div>
    <div
      v-else
      class="stacked-bar-chart__empty"
    >
      {{ emptyText }}
    </div>

    <div class="stacked-bar-chart__legend">
      <div
        v-for="segment in segments"
        :key="segment.key"
        class="stacked-bar-chart__legend-item"
      >
        <span
          class="stacked-bar-chart__dot"
          :style="{ background: segment.color }"
        />
        <span class="stacked-bar-chart__legend-label">{{ segment.label }}</span>
        <span class="stacked-bar-chart__legend-value">{{ segment.value }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

export interface StackedBarSegment {
  key: string
  label: string
  value: number
  color: string
}

const props = withDefaults(defineProps<{
  segments: StackedBarSegment[]
  height?: number
  emptyText?: string
}>(), {
  height: 14,
  emptyText: '暂无数据',
})

const total = computed(() => props.segments.reduce((sum, item) => sum + Math.max(0, item.value), 0))
const hasData = computed(() => total.value > 0)
const normalizedSegments = computed(() => {
  if (total.value <= 0) return []
  return props.segments
    .filter(item => item.value > 0)
    .map(item => ({
      ...item,
      width: (item.value / total.value) * 100,
    }))
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.stacked-bar-chart {
  display: flex;
  flex-direction: column;
  gap: 10px;

  &__track {
    display: flex;
    overflow: hidden;
    border-radius: 999px;
    background: rgba(148, 163, 184, 0.08);
    border: 1px solid rgba(148, 163, 184, 0.08);
  }

  &__segment {
    min-width: 2px;
    transition: width 0.35s ease;
  }

  &__empty {
    min-height: 16px;
    font-size: 12px;
    color: $text-muted;
  }

  &__legend {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px 12px;
  }

  &__legend-item {
    display: grid;
    grid-template-columns: 10px 1fr auto;
    align-items: center;
    gap: 8px;
    font-size: 11px;
    color: $text-secondary;
  }

  &__dot {
    width: 10px;
    height: 10px;
    border-radius: 999px;
    box-shadow: 0 0 0 2px rgba(255, 255, 255, 0.03);
  }

  &__legend-label {
    min-width: 0;
  }

  &__legend-value {
    font-family: $font-family-mono;
    color: $text-primary;
  }
}
</style>
