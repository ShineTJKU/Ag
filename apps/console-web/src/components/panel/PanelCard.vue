<template>
  <section class="panel-card">
    <header class="panel-card__header">
      <span class="panel-card__indicator" />
      <h3 class="panel-card__title">
        {{ title }}
      </h3>
      <div
        v-if="$slots.extra || extra"
        class="panel-card__extra"
      >
        <slot name="extra">
          {{ extra }}
        </slot>
      </div>
    </header>
    <div class="panel-card__content">
      <slot />
    </div>
  </section>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  extra?: string
}>()
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.panel-card {
  display: flex;
  flex-direction: column;
  width: 100%;
  padding: 12px;
  border: 1px solid rgba(148, 163, 184, 0.1);
  border-radius: 8px;
  background: rgba(14, 20, 30, 0.76);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.025);
  animation: fadeInUp 0.3s ease both;

  &__header {
    @include flex(row, flex-start, center);
    gap: 8px;
    min-height: 24px;
    padding-bottom: 8px;
    margin-bottom: 8px;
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
    line-height: 1.2;
    color: $text-primary;
  }

  &__extra {
    margin-left: auto;
    font-family: $font-family-mono;
    font-size: 10px;
    color: $text-tertiary;
    white-space: nowrap;
  }

  &__content {
    flex: 1;
    min-height: 0;
  }
}
</style>
