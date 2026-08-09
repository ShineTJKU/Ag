<template>
  <div class="task-progress-cell">
    <div class="task-progress-cell__track">
      <div
        class="task-progress-cell__fill"
        :class="`task-progress-cell__fill--${normalizedStatus}`"
        :style="{ width: `${clampedProgress}%` }"
      />
    </div>
    <span class="task-progress-cell__pct">{{ clampedProgress }}%</span>
    <ReasonCodeTag
      v-if="reasonCode"
      :code="reasonCode"
      class="task-progress-cell__reason"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import ReasonCodeTag from './ReasonCodeTag.vue'

const props = defineProps<{
  progress: number
  status: string
  reasonCode?: string | null
}>()

const clampedProgress = computed(() => Math.min(100, Math.max(0, props.progress)))

const normalizedStatus = computed(() => {
  const s = (props.status || '').toLowerCase()
  if (s === 'success' || s === 'done' || s === 'completed') return 'success'
  if (s === 'failed' || s === 'error' || s === 'failure') return 'failed'
  if (s === 'running' || s === 'installing' || s === 'active') return 'running'
  return 'pending'
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.task-progress-cell {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  min-width: 120px;

  &__track {
    flex: 1;
    height: 4px;
    border-radius: 2px;
    background: rgba(148, 163, 184, 0.12);
    overflow: hidden;
    min-width: 40px;
  }

  &__fill {
    height: 100%;
    border-radius: 2px;
    transition: width $transition-base;

    &--running {
      background: $color-primary;
    }

    &--success {
      background: $color-success;
    }

    &--failed {
      background: $color-danger;
    }

    &--pending {
      background: $text-disabled;
    }
  }

  &__pct {
    @include tabular-nums;
    font-size: 11px;
    color: $text-tertiary;
    white-space: nowrap;
    flex-shrink: 0;
  }

  &__reason {
    flex-shrink: 0;
  }
}
</style>
