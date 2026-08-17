<template>
  <div class="next-action-panel">
    <div class="next-action-panel__header">
      <span class="next-action-panel__indicator" />
      <h3 class="next-action-panel__title">
        推荐操作
      </h3>
    </div>

    <!-- loading skeleton -->
    <div
      v-if="loading"
      class="next-action-panel__loading"
    >
      <div
        v-for="i in 3"
        :key="i"
        class="next-action-panel__skeleton"
      >
        <div class="next-action-panel__skeleton-bar" />
        <div class="next-action-panel__skeleton-bar next-action-panel__skeleton-bar--short" />
      </div>
    </div>

    <!-- action cards -->
    <div
      v-else
      class="next-action-panel__list"
    >
      <button
        v-for="action in actions"
        :key="action.id"
        class="next-action-panel__card"
        :class="`next-action-panel__card--${action.tone}`"
        type="button"
        @click="$emit('action', action.id)"
      >
        <span class="next-action-panel__card-label">{{ action.label }}</span>
        <span class="next-action-panel__card-desc">{{ action.description }}</span>
      </button>

      <div
        v-if="actions.length === 0"
        class="next-action-panel__empty"
      >
        暂无推荐操作
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  actions: Array<{
    id: string
    label: string
    description: string
    tone: 'primary' | 'danger' | 'warning' | 'success'
  }>
  loading?: boolean
}>()

defineEmits<{
  action: [id: string]
}>()
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.next-action-panel {
  @include panel-bg;
  width: 100%;

  &__header {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    padding-bottom: $spacing-sm;
    margin-bottom: $spacing-sm;
    border-bottom: 1px solid $border-subtle;
  }

  &__indicator {
    width: 3px;
    height: 12px;
    background: $color-primary;
    border-radius: 2px;
    flex-shrink: 0;
  }

  &__title {
    font-size: $font-size-sm;
    font-weight: 600;
    color: $text-primary;
  }

  &__list {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm;
  }

  &__card {
    @include flex(column, flex-start, stretch);
    gap: 4px;
    padding: $spacing-md;
    border-radius: $radius-md;
    border: 1px solid $border-color;
    background: rgba(148, 163, 184, 0.04);
    cursor: pointer;
    transition: all $transition-fast;
    text-align: left;
    width: 100%;

    &:hover {
      background: $bg-hover;
    }

    &--primary {
      &:hover {
        border-color: $border-color-active;
        background: $color-primary-muted;
      }
      .next-action-panel__card-label { color: $color-primary; }
    }

    &--danger {
      &:hover {
        border-color: rgba(240, 71, 91, 0.4);
        background: $color-danger-muted;
      }
      .next-action-panel__card-label { color: $color-danger; }
    }

    &--warning {
      &:hover {
        border-color: rgba(245, 166, 35, 0.4);
        background: $color-warning-muted;
      }
      .next-action-panel__card-label { color: $color-warning; }
    }

    &--success {
      &:hover {
        border-color: rgba(38, 217, 105, 0.4);
        background: $color-success-muted;
      }
      .next-action-panel__card-label { color: $color-success; }
    }
  }

  &__card-label {
    font-size: $font-size-base;
    font-weight: 600;
    color: $text-primary;
    transition: color $transition-fast;
  }

  &__card-desc {
    font-size: $font-size-xs;
    color: $text-tertiary;
    line-height: 1.4;
  }

  &__empty {
    @include flex-center;
    padding: $spacing-lg 0;
    color: $text-muted;
    font-size: $font-size-sm;
  }

  &__loading {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm;
  }

  &__skeleton {
    @include flex(column, flex-start, stretch);
    gap: 6px;
    padding: $spacing-md;
    border-radius: $radius-md;
    background: rgba(148, 163, 184, 0.04);
  }

  &__skeleton-bar {
    height: 12px;
    border-radius: 4px;
    background: rgba(148, 163, 184, 0.1);
    animation: shimmer 1.4s infinite;

    &--short {
      width: 60%;
    }
  }
}

@keyframes shimmer {
  0% { opacity: 0.5; }
  50% { opacity: 1; }
  100% { opacity: 0.5; }
}
</style>
