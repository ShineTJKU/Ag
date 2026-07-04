<template>
  <div
    class="stat-card"
    :class="[`stat-card--${tone}`, { 'stat-card--flat': flat }]"
  >
    <div class="stat-card__head">
      <span
        v-if="label"
        class="stat-card__label"
      >{{ label }}</span>
      <span
        v-if="trend"
        class="stat-card__trend"
        :class="`stat-card__trend--${trend.direction}`"
      >
        <span
          class="stat-card__trend-arrow"
          :class="`is-${trend.direction}`"
        />
        {{ trend.value }}
      </span>
    </div>
    <div class="stat-card__value">
      <span
        v-if="prefix"
        class="stat-card__prefix"
      >{{ prefix }}</span>
      <span class="stat-card__number">{{ displayValue }}</span>
      <span
        v-if="suffix"
        class="stat-card__suffix"
      >{{ suffix }}</span>
    </div>
    <div
      v-if="caption"
      class="stat-card__caption"
    >
      {{ caption }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

interface Trend {
  direction: 'up' | 'down' | 'flat'
  value: string
}

const props = withDefaults(
  defineProps<{
    label?: string
    value: number | string
    prefix?: string
    suffix?: string
    caption?: string
    tone?: 'default' | 'primary' | 'success' | 'warning' | 'danger'
    trend?: Trend
    flat?: boolean
  }>(),
  { tone: 'default' },
)

const displayValue = computed(() => {
  if (typeof props.value === 'number') {
    return props.value.toLocaleString('en-US')
  }
  return props.value
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.stat-card {
  @include raised-bg;
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  padding: $spacing-base;
  min-height: 96px;
  transition: border-color $transition-fast, transform $transition-fast;

  &:hover {
    border-color: $border-strong;
    transform: translateY(-1px);
  }

  &--flat {
    box-shadow: none;
  }

  &__head {
    @include flex(row, space-between, center);
  }

  &__label {
    font-size: $font-size-xs;
    font-weight: 500;
    color: $text-tertiary;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  &__trend {
    @include flex(row, flex-end, center);
    gap: 2px;
    font-size: $font-size-xs;
    font-weight: 500;
    font-family: $font-family-mono;

    &--up {
      color: $color-success;
    }
    &--down {
      color: $color-danger;
    }
    &--flat {
      color: $text-tertiary;
    }

    &-arrow {
      width: 0;
      height: 0;
      border-left: 3px solid transparent;
      border-right: 3px solid transparent;

      &.is-up {
        border-bottom: 4px solid currentColor;
      }
      &.is-down {
        border-top: 4px solid currentColor;
      }
      &.is-flat {
        width: 6px;
        height: 2px;
        background: currentColor;
        border: none;
      }
    }
  }

  &__value {
    @include flex(row, flex-start, baseline);
    gap: 4px;
    font-family: $font-family-mono;
    color: $text-primary;
  }

  &__number {
    font-size: 28px;
    font-weight: 600;
    line-height: 1.1;
    letter-spacing: -0.01em;
    font-variant-numeric: tabular-nums;
  }

  &__prefix,
  &__suffix {
    font-size: $font-size-md;
    font-weight: 500;
    color: $text-tertiary;
  }

  &__caption {
    font-size: $font-size-xs;
    color: $text-muted;
    line-height: 1.4;
  }

  // Tone variants — colored number
  &--primary &__number {
    color: $color-primary;
  }
  &--success &__number {
    color: $color-success;
  }
  &--warning &__number {
    color: $color-warning;
  }
  &--danger &__number {
    color: $color-danger;
  }
}
</style>
