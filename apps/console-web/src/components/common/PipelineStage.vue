<template>
  <div class="pipeline">
    <div
      v-for="(stage, idx) in stages"
      :key="stage.key"
      class="pipeline__step"
    >
      <div class="pipeline__dot-wrap">
        <span
          class="pipeline__dot"
          :class="`pipeline__dot--${stage.status}`"
        />
        <span
          v-if="idx < stages.length - 1"
          class="pipeline__line"
          :class="`pipeline__line--${stage.status}`"
        />
      </div>
      <span class="pipeline__label">{{ stage.label }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
export interface Stage {
  key: string
  label: string
  status: 'completed' | 'active' | 'pending' | 'failed' | 'planned'
}

defineProps<{
  stages: Stage[]
}>()
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.pipeline {
  display: flex;
  align-items: flex-start;

  &__step {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: $spacing-xs;
    flex-shrink: 0;
  }

  &__dot-wrap {
    display: flex;
    align-items: center;
    height: 10px;
  }

  &__dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    flex-shrink: 0;
    transition: background $transition-fast, box-shadow $transition-fast;

    &--completed {
      background: $color-success;
      box-shadow: 0 0 0 2px rgba($color-success, 0.20);
    }
    &--active {
      background: $color-primary;
      box-shadow: 0 0 0 2px rgba($color-primary, 0.20);
      animation: pulse-glow 1.6s ease-in-out infinite;
    }
    &--pending {
      background: transparent;
      border: 2px solid $text-muted;
    }
    &--failed {
      background: $color-danger;
      box-shadow: 0 0 0 2px rgba($color-danger, 0.20);
    }
    &--planned {
      background: transparent;
      border: 2px solid $text-disabled;
    }
  }

  &__line {
    width: 32px;
    height: 2px;
    flex-shrink: 0;

    &--completed { background: $color-success; }
    &--active { background: $color-primary; }
    &--pending { background: $text-muted; opacity: 0.4; }
    &--failed { background: $color-danger; }
    &--planned { background: $text-disabled; opacity: 0.3; }
  }

  &__label {
    font-size: $font-size-xs;
    color: $text-tertiary;
    white-space: nowrap;
  }
}

@keyframes pulse-glow {
  0%, 100% { box-shadow: 0 0 0 2px rgba($color-primary, 0.20); }
  50% { box-shadow: 0 0 0 5px rgba($color-primary, 0.10); }
}
</style>
