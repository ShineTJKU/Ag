<template>
  <span
    class="status-badge"
    :class="`status-badge--${tone}`"
  >
    <span
      v-if="dot"
      class="status-badge__dot"
    />
    <svg
      v-if="icon"
      class="status-badge__icon"
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      stroke-width="1.6"
    >
      <use :href="`#icon-${icon}`" />
    </svg>
    <span class="status-badge__text">
      <slot>{{ text }}</slot>
    </span>
  </span>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    tone?: 'success' | 'warning' | 'danger' | 'info' | 'neutral'
    text?: string
    icon?: string
    dot?: boolean
  }>(),
  { tone: 'neutral' },
)
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  min-width: 0;
  padding: 2px 8px;
  font-size: $font-size-xs;
  font-weight: 500;
  line-height: 1.4;
  border-radius: $radius-sm;
  border: 1px solid transparent;
  white-space: nowrap;
  font-family: $font-family;
  letter-spacing: 0.01em;

  &__dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
    flex-shrink: 0;
  }

  &__icon {
    width: 12px;
    height: 12px;
    flex-shrink: 0;
  }

  &__text {
    line-height: 1.2;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  // Tones
  &--success {
    color: $color-success;
    background: $color-success-muted;
    border-color: rgba(34, 197, 94, 0.25);

    .status-badge__dot {
      box-shadow: 0 0 0 2px rgba(34, 197, 94, 0.18);
    }
  }

  &--warning {
    color: $color-warning;
    background: $color-warning-muted;
    border-color: rgba(245, 158, 11, 0.25);
  }

  &--danger {
    color: $color-danger;
    background: $color-danger-muted;
    border-color: rgba(239, 68, 68, 0.25);
  }

  &--info {
    color: $color-primary;
    background: $color-primary-muted;
    border-color: rgba(74, 158, 255, 0.25);
  }

  &--neutral {
    color: $text-tertiary;
    background: rgba(148, 163, 184, 0.08);
    border-color: $border-color;
  }
}
</style>
