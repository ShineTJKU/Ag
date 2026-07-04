<template>
  <div
    class="empty-state"
    :class="{ 'is-compact': compact }"
  >
    <div class="empty-state__icon">
      <svg
        v-if="!$slots.icon"
        viewBox="0 0 48 48"
        fill="none"
        stroke="currentColor"
        stroke-width="1.4"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <circle
          cx="24"
          cy="24"
          r="18"
          stroke-dasharray="4 3"
        />
        <path d="M16 24h16M24 16v16" />
      </svg>
      <slot name="icon" />
    </div>
    <h4
      v-if="title"
      class="empty-state__title"
    >
      {{ title }}
    </h4>
    <p
      v-if="description || $slots.default"
      class="empty-state__desc"
    >
      <slot>{{ description }}</slot>
    </p>
    <div
      v-if="$slots.action"
      class="empty-state__action"
    >
      <slot name="action" />
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    title?: string
    description?: string
    compact?: boolean
  }>(),
  {},
)
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.empty-state {
  @include flex-center;
  flex-direction: column;
  text-align: center;
  padding: $spacing-3xl $spacing-xl;
  color: $text-tertiary;
  gap: $spacing-sm;

  &.is-compact {
    padding: $spacing-xl $spacing-base;
  }

  &__icon {
    @include flex-center;
    width: 56px;
    height: 56px;
    color: $text-muted;
    opacity: 0.7;
    margin-bottom: $spacing-sm;

    svg {
      width: 100%;
      height: 100%;
    }
  }

  &__title {
    font-size: $font-size-md;
    font-weight: 600;
    color: $text-secondary;
    line-height: 1.4;
  }

  &__desc {
    max-width: 320px;
    font-size: $font-size-sm;
    color: $text-muted;
    line-height: 1.5;
  }

  &__action {
    margin-top: $spacing-base;
  }
}
</style>
