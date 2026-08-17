<template>
  <div class="workflow-stage">
    <div
      v-for="(stage, idx) in stages"
      :key="stage.key"
      class="workflow-stage__item"
      :class="`workflow-stage__item--${stage.status}`"
    >
      <div class="workflow-stage__node">
        <!-- done checkmark -->
        <svg
          v-if="stage.status === 'done'"
          class="workflow-stage__icon"
          viewBox="0 0 16 16"
        >
          <path
            d="M3.5 8.5L6.5 11.5L12.5 4.5"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
        <!-- error cross -->
        <svg
          v-else-if="stage.status === 'error'"
          class="workflow-stage__icon"
          viewBox="0 0 16 16"
        >
          <path
            d="M5 5L11 11M11 5L5 11"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
          />
        </svg>
        <!-- active dot (pulsing) -->
        <span
          v-else-if="stage.status === 'active'"
          class="workflow-stage__dot"
        />
        <!-- pending dot -->
        <span
          v-else
          class="workflow-stage__dot workflow-stage__dot--pending"
        />
      </div>
      <span class="workflow-stage__label">{{ stage.label }}</span>
      <!-- connecting line (except last) -->
      <div
        v-if="idx < stages.length - 1"
        class="workflow-stage__line"
        :class="{
          'workflow-stage__line--done': stage.status === 'done',
          'workflow-stage__line--error': stage.status === 'error',
          'workflow-stage__line--active': stage.status === 'active',
        }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  stages: Array<{
    key: string
    label: string
    status: 'pending' | 'active' | 'done' | 'error'
  }>
}>()
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.workflow-stage {
  @include flex(row, flex-start, center);
  width: 100%;
  overflow-x: auto;

  &__item {
    @include flex(column, center, center);
    gap: $spacing-xs;
    flex-shrink: 0;
    position: relative;
  }

  &__node {
    @include flex-center;
    width: 28px;
    height: 28px;
    border-radius: $radius-full;
    flex-shrink: 0;
  }

  &__icon {
    width: 16px;
    height: 16px;
  }

  &__dot {
    width: 10px;
    height: 10px;
    border-radius: $radius-full;

    &--pending {
      opacity: 0.35;
    }
  }

  &__label {
    font-size: $font-size-xs;
    color: $text-tertiary;
    white-space: nowrap;
  }

  &__line {
    width: 32px;
    height: 2px;
    margin: 0 $spacing-xs;
    margin-bottom: 18px; // offset label height
    border-radius: 1px;
    background: $border-color;
    flex-shrink: 0;
    align-self: flex-start;
    margin-top: 13px; // center on node

    &--done {
      background: $color-success;
      opacity: 0.6;
    }

    &--error {
      background: $color-danger;
      opacity: 0.6;
    }

    &--active {
      background: $color-primary;
      opacity: 0.5;
    }
  }

  // --- Status variants ---
  &__item--done {
    .workflow-stage__node {
      background: $color-success-muted;
      color: $color-success;
    }
    .workflow-stage__label {
      color: $color-success;
    }
  }

  &__item--active {
    .workflow-stage__node {
      background: $color-primary-muted;
      box-shadow: 0 0 8px $color-primary-glow;
    }
    .workflow-stage__dot {
      background: $color-primary;
      animation: pulse 1.6s ease-in-out infinite;
    }
    .workflow-stage__label {
      color: $color-primary;
    }
  }

  &__item--error {
    .workflow-stage__node {
      background: $color-danger-muted;
      color: $color-danger;
    }
    .workflow-stage__label {
      color: $color-danger;
    }
  }

  &__item--pending {
    .workflow-stage__node {
      background: rgba(148, 163, 184, 0.06);
      color: $text-disabled;
    }
    .workflow-stage__label {
      color: $text-disabled;
    }
  }
}

@keyframes pulse {
  0%, 100% { transform: scale(1); opacity: 1; }
  50% { transform: scale(1.35); opacity: 0.6; }
}
</style>
