<template>
  <div class="ep-card">
    <div class="ep-card__header">
      <div class="ep-card__title-wrap">
        <span
          class="ep-card__bar"
          :class="`ep-card__bar--${domain}`"
        />
        <span class="ep-card__title">{{ title }}</span>
      </div>
      <span
        class="ep-card__badge"
        :class="`ep-card__badge--${status}`"
      >
        <span class="ep-card__badge-icon">{{ statusIconMap[status] }}</span>
      </span>
    </div>
    <div class="ep-card__body">
      <div
        v-for="item in items"
        :key="item.label"
        class="ep-card__row"
      >
        <span class="ep-card__label">{{ item.label }}</span>
        <span
          class="ep-card__value"
          :class="item.status ? `ep-card__value--${item.status}` : ''"
        >{{ item.value }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Item {
  label: string
  value: string
  status?: 'ok' | 'warning' | 'error'
}

defineProps<{
  title: string
  domain: string
  status: 'ok' | 'warning' | 'error' | 'unknown'
  items: Item[]
}>()

const statusIconMap: Record<string, string> = {
  ok: '\u2713',
  warning: '\u0021',
  error: '\u2717',
  unknown: '\u25CB',
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.ep-card {
  @include raised-bg;
  @include flex(column, flex-start, stretch);
  padding: $spacing-base;
  gap: $spacing-md;

  &__header {
    @include flex(row, space-between, center);
  }

  &__title-wrap {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    min-width: 0;
  }

  &__bar {
    width: 3px;
    height: 16px;
    border-radius: 2px;
    flex-shrink: 0;

    &--ota { background: $domain-ota; }
    &--digital_key { background: $domain-digital-key; }
    &--v2x { background: $domain-v2x; }
    &--governance { background: $domain-governance; }
    &--evidence { background: $domain-evidence; }
    &--gateway { background: $domain-gateway; }
  }

  &__title {
    font-size: $font-size-base;
    font-weight: 600;
    color: $text-primary;
    @include text-ellipsis(1);
  }

  &__badge {
    @include flex-center;
    width: 22px;
    height: 22px;
    border-radius: $radius-xs;
    flex-shrink: 0;
    font-size: 11px;
    font-weight: 700;

    &--ok { color: $color-success; background: $color-success-muted; }
    &--warning { color: $color-warning; background: $color-warning-muted; }
    &--error { color: $color-danger; background: $color-danger-muted; }
    &--unknown { color: $text-disabled; background: rgba($text-disabled, 0.12); }
  }

  &__body {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm;
  }

  &__row {
    @include flex(row, space-between, center);
  }

  &__label {
    font-size: $font-size-xs;
    color: $text-tertiary;
    flex-shrink: 0;
  }

  &__value {
    font-size: $font-size-xs;
    font-family: $font-family-mono;
    color: $text-secondary;
    text-align: right;

    &--ok { color: $color-success; }
    &--warning { color: $color-warning; }
    &--error { color: $color-danger; }
  }
}
</style>
