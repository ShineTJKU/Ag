<template>
  <div class="reputation-score-bar">
    <div class="reputation-score-bar__header">
      <span class="reputation-score-bar__score">{{ score }}</span>
      <div class="reputation-score-bar__badges">
        <span
          v-if="trustLevel"
          class="reputation-score-bar__trust"
          :class="`reputation-score-bar__trust--${trustTone}`"
        >{{ trustLevel }}</span>
        <span
          v-if="riskLevel"
          class="reputation-score-bar__risk"
          :class="`reputation-score-bar__risk--${riskTone}`"
        >{{ riskLevel }}</span>
      </div>
    </div>

    <div class="reputation-score-bar__track">
      <div
        class="reputation-score-bar__fill"
        :style="{ width: `${clampedScore}%`, background: barColor }"
      />
    </div>

    <div
      v-if="positiveCount != null || negativeCount != null"
      class="reputation-score-bar__counts"
    >
      <span
        v-if="positiveCount != null"
        class="reputation-score-bar__pos"
      >
        +{{ positiveCount }}
      </span>
      <span
        v-if="negativeCount != null"
        class="reputation-score-bar__neg"
      >
        -{{ negativeCount }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  score: number
  trustLevel?: string
  riskLevel?: string
  positiveCount?: number
  negativeCount?: number
}>(), {
  trustLevel: undefined,
  riskLevel: undefined,
  positiveCount: undefined,
  negativeCount: undefined,
})

const clampedScore = computed(() => Math.min(100, Math.max(0, props.score)))

const barColor = computed(() => {
  const s = clampedScore.value
  if (s >= 80) return '#26D969'
  if (s >= 50) return '#F5A623'
  return '#F0475B'
})

const trustTone = computed(() => {
  const s = clampedScore.value
  if (s >= 80) return 'high'
  if (s >= 50) return 'mid'
  return 'low'
})

const riskTone = computed(() => {
  const s = clampedScore.value
  if (s >= 80) return 'low'
  if (s >= 50) return 'mid'
  return 'high'
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.reputation-score-bar {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  width: 100%;

  &__header {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
  }

  &__score {
    @include tabular-nums;
    font-size: $font-size-xl;
    font-weight: $font-weight-bold;
    color: $text-primary;
    line-height: 1;
  }

  &__badges {
    @include flex(row, flex-start, center);
    gap: 4px;
  }

  &__trust,
  &__risk {
    @include badge-base;
    font-size: 10px;
    padding: 1px 6px;
  }

  &__trust--high,
  &__risk--low {
    color: $color-success;
    background: $color-success-muted;
    border-color: rgba(34, 197, 94, 0.25);
  }

  &__trust--mid,
  &__risk--mid {
    color: $color-warning;
    background: $color-warning-muted;
    border-color: rgba(245, 158, 11, 0.25);
  }

  &__trust--low,
  &__risk--high {
    color: $color-danger;
    background: $color-danger-muted;
    border-color: rgba(239, 68, 68, 0.25);
  }

  &__track {
    width: 100%;
    height: 6px;
    border-radius: 3px;
    background: rgba(148, 163, 184, 0.12);
    overflow: hidden;
  }

  &__fill {
    height: 100%;
    border-radius: 3px;
    transition: width $transition-base;
  }

  &__counts {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
  }

  &__pos {
    font-size: $font-size-xs;
    color: $color-success;
    font-family: $font-family-mono;
  }

  &__neg {
    font-size: $font-size-xs;
    color: $color-danger;
    font-family: $font-family-mono;
  }
}
</style>
