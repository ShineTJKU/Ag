<template>
  <div class="metric-bars">
    <div
      v-for="item in items"
      :key="item.key"
      class="metric-bars__row"
    >
      <div class="metric-bars__meta">
        <span class="metric-bars__label">{{ item.label }}</span>
        <span class="metric-bars__value">{{ item.value }}</span>
      </div>
      <div
        class="metric-bars__track"
        :style="{ height: `${height}px` }"
      >
        <div
          class="metric-bars__fill"
          :style="{
            width: `${resolveWidth(item)}%`,
            background: item.color,
          }"
        />
      </div>
    </div>
    <div
      v-if="items.length === 0"
      class="metric-bars__empty"
    >
      {{ emptyText }}
    </div>
  </div>
</template>

<script setup lang="ts">
export interface HorizontalMetricBarItem {
  key: string
  label: string
  value: number | string
  amount: number
  max?: number
  color: string
}

const props = withDefaults(defineProps<{
  items: HorizontalMetricBarItem[]
  height?: number
  emptyText?: string
}>(), {
  height: 14,
  emptyText: '暂无数据',
})

function resolveWidth(item: HorizontalMetricBarItem): number {
  const max = item.max && item.max > 0
    ? item.max
    : Math.max(...props.items.map(entry => entry.amount), 0)
  if (max <= 0) return 0
  return Math.max(0, Math.min(100, (item.amount / max) * 100))
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.metric-bars {
  display: flex;
  flex-direction: column;
  gap: 10px;

  &__row {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  &__meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    font-size: 12px;
  }

  &__label {
    color: $text-secondary;
  }

  &__value {
    color: $text-primary;
    font-family: $font-family-mono;
  }

  &__track {
    width: 100%;
    background: rgba(148, 163, 184, 0.08);
    border-radius: 999px;
    overflow: hidden;
    border: 1px solid rgba(148, 163, 184, 0.06);
  }

  &__fill {
    height: 100%;
    min-width: 2px;
    border-radius: inherit;
    transition: width 0.35s ease;
  }

  &__empty {
    font-size: 12px;
    color: $text-muted;
  }
}
</style>
