<template>
  <div
    class="skeleton-loader"
    :class="`skeleton-loader--${variant}`"
  >
    <div
      v-for="n in count"
      :key="n"
      class="skeleton-loader__item"
      :style="{ width: randomWidth(n), height: height, animationDelay: `${(n - 1) * 0.08}s` }"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    count?: number
    height?: string
    variant?: 'block' | 'list' | 'card'
  }>(),
  { count: 3, height: '14px', variant: 'list' },
)

const widths = ['100%', '92%', '78%', '88%', '95%', '70%', '85%', '60%']

const randomWidth = (n: number) => {
  if (props.variant === 'card') return '100%'
  if (props.variant === 'block' && n === 1) return '100%'
  return widths[(n - 1) % widths.length]
}

const cardCount = computed(() => (props.variant === 'card' ? Math.max(1, Math.min(props.count, 6)) : props.count))
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.skeleton-loader {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;

  &--list {
    gap: 12px;
  }

  &--card {
    flex-direction: row;
    flex-wrap: wrap;
    gap: $spacing-base;

    .skeleton-loader__item {
      flex: 1 1 calc(50% - 8px);
      min-width: 160px;
      height: 80px !important;
      border-radius: $radius-md;
    }
  }

  &__item {
    height: 14px;
    border-radius: $radius-xs;
    background: linear-gradient(
      90deg,
      rgba(148, 163, 184, 0.06) 0%,
      rgba(148, 163, 184, 0.14) 50%,
      rgba(148, 163, 184, 0.06) 100%
    );
    background-size: 200% 100%;
    animation: skeleton-shimmer 1.4s ease-in-out infinite;
  }
}

@keyframes skeleton-shimmer {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}
</style>
