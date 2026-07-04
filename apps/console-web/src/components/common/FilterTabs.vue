<template>
  <div
    class="filter-tabs"
    role="tablist"
  >
    <button
      v-for="tab in tabs"
      :key="tab.value"
      class="filter-tabs__item"
      :class="{ 'is-active': modelValue === tab.value }"
      role="tab"
      :aria-selected="modelValue === tab.value"
      @click="onSelect(tab.value)"
    >
      <span class="filter-tabs__label">{{ tab.label }}</span>
      <span
        v-if="tab.count !== undefined"
        class="filter-tabs__count"
      >{{ tab.count }}</span>
    </button>
  </div>
</template>

<script setup lang="ts">
export interface FilterTab {
  label: string
  value: string
  count?: number
}

defineProps<{
  modelValue: string
  tabs: FilterTab[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'change', value: string): void
}>()

const onSelect = (value: string) => {
  emit('update:modelValue', value)
  emit('change', value)
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.filter-tabs {
  @include flex(row, flex-start, center);
  gap: 2px;
  padding: 3px;
  background: $bg-surface;
  border: 1px solid $border-subtle;
  border-radius: $radius-md;

  &__item {
    @include flex(row, center, center);
    gap: 6px;
    height: 28px;
    padding: 0 12px;
    background: transparent;
    border: none;
    border-radius: $radius-sm;
    color: $text-tertiary;
    font-size: $font-size-sm;
    font-weight: 500;
    font-family: $font-family;
    cursor: pointer;
    transition: all $transition-fast;
    white-space: nowrap;

    &:hover {
      color: $text-secondary;
      background: $bg-hover;
    }

    &.is-active {
      color: $text-primary;
      background: $bg-raised;
      box-shadow: $shadow-xs;
    }
  }

  &__count {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 18px;
    height: 16px;
    padding: 0 5px;
    font-family: $font-family-mono;
    font-size: 11px;
    font-weight: 500;
    border-radius: $radius-xs;
    background: rgba(148, 163, 184, 0.10);
    color: $text-tertiary;
    line-height: 1;
  }

  &__item.is-active &__count {
    background: $color-primary-muted;
    color: $color-primary;
  }
}
</style>
