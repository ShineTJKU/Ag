<template>
  <div class="backend-required-notice">
    <svg
      class="backend-required-notice__icon"
      viewBox="0 0 20 20"
      fill="none"
    >
      <path
        d="M10 3L2 17H18L10 3Z"
        fill="none"
        stroke="currentColor"
        stroke-width="1.4"
        stroke-linejoin="round"
      />
      <line
        x1="10"
        y1="8"
        x2="10"
        y2="12"
        stroke="currentColor"
        stroke-width="1.4"
        stroke-linecap="round"
      />
      <circle
        cx="10"
        cy="14.5"
        r="0.7"
        fill="currentColor"
      />
    </svg>
    <div class="backend-required-notice__body">
      <span class="backend-required-notice__code">{{ code }}</span>
      <span class="backend-required-notice__msg">{{ message }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  message?: string
  code?: string
}>(), {
  message: '后端服务未配置',
  code: 'BACKEND_REQUIRED',
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.backend-required-notice {
  @include flex(row, flex-start, center);
  gap: $spacing-md;
  width: 100%;
  padding: $spacing-md $spacing-lg;
  border: 1px dashed rgba(245, 166, 35, 0.35);
  border-radius: $radius-md;
  background: rgba(245, 166, 35, 0.04);

  &__icon {
    width: 20px;
    height: 20px;
    flex-shrink: 0;
    color: $color-warning;
    opacity: 0.85;
  }

  &__body {
    @include flex(column, flex-start, stretch);
    gap: 2px;
    min-width: 0;
  }

  &__code {
    font-family: $font-family-mono;
    font-size: 11px;
    color: $color-warning;
    opacity: 0.7;
  }

  &__msg {
    font-size: $font-size-sm;
    color: $text-secondary;
  }
}
</style>
