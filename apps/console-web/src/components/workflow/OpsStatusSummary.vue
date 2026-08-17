<template>
  <div class="ops-status-summary">
    <div class="ops-status-summary__header">
      <span class="ops-status-summary__indicator" />
      <h3 class="ops-status-summary__title">
        {{ title }}
      </h3>
    </div>

    <div class="ops-status-summary__grid">
      <div class="ops-status-summary__cell">
        <span class="ops-status-summary__label">待处理</span>
        <span class="ops-status-summary__value ops-status-summary__value--primary">
          {{ pending }}
        </span>
      </div>

      <div class="ops-status-summary__cell">
        <span class="ops-status-summary__label">高风险</span>
        <span
          class="ops-status-summary__value"
          :class="highRisk > 0 ? 'ops-status-summary__value--danger' : ''"
        >
          {{ highRisk }}
        </span>
      </div>

      <div class="ops-status-summary__cell">
        <span class="ops-status-summary__label">最新锚定</span>
        <span
          v-if="lastAnchorStatus"
          class="ops-status-summary__value ops-status-summary__value--anchor"
          :class="`ops-status-summary__value--anchor-${anchorTone}`"
        >
          {{ lastAnchorStatus }}
        </span>
        <span
          v-else
          class="ops-status-summary__value ops-status-summary__value--muted"
        >
          --
        </span>
      </div>

      <div class="ops-status-summary__cell">
        <span class="ops-status-summary__label">下一步</span>
        <span
          v-if="nextAction"
          class="ops-status-summary__value ops-status-summary__value--action"
        >
          {{ nextAction }}
        </span>
        <span
          v-else
          class="ops-status-summary__value ops-status-summary__value--muted"
        >
          --
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  title: string
  pending: number
  highRisk: number
  lastAnchorStatus: string | null
  nextAction: string | null
}>()

const anchorTone = computed(() => {
  const s = (props.lastAnchorStatus || '').toLowerCase()
  if (s === 'anchored' || s === 'pass' || s === 'confirmed') return 'success'
  if (s === 'pending' || s === 'pending_receipt' || s === 'partial') return 'warning'
  if (s === 'failed' || s === 'error' || s === 'revoked') return 'danger'
  return 'neutral'
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.ops-status-summary {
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

  &__grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: $spacing-sm $spacing-lg;
  }

  &__cell {
    @include flex(column, flex-start, stretch);
    gap: 2px;
  }

  &__label {
    font-size: 11px;
    color: $text-muted;
    line-height: 1;
  }

  &__value {
    font-size: $font-size-base;
    font-weight: $font-weight-semibold;
    color: $text-primary;
    @include text-ellipsis(1);

    &--primary {
      color: $color-primary;
    }

    &--danger {
      color: $color-danger;
    }

    &--muted {
      color: $text-disabled;
    }

    &--anchor {
      font-family: $font-family-mono;
      font-size: $font-size-xs;
      font-weight: $font-weight-medium;

      &-success { color: $color-success; }
      &-warning { color: $color-warning; }
      &-danger { color: $color-danger; }
      &-neutral { color: $text-tertiary; }
    }

    &--action {
      font-size: $font-size-xs;
      color: $color-primary;
    }
  }
}
</style>
