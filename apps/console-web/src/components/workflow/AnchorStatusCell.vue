<template>
  <div
    class="anchor-status-cell"
    :class="[`anchor-status-cell--${normalized}`, `anchor-status-cell--${size}`]"
  >
    <span class="anchor-status-cell__badge">{{ displayStatus }}</span>

    <span
      v-if="evidenceId"
      class="anchor-status-cell__evidence"
      :title="evidenceId"
    >{{ truncate(evidenceId, 10) }}</span>

    <span
      v-if="txHash"
      class="anchor-status-cell__sub"
      :title="txHash"
    >tx: {{ truncate(txHash, 10) }}</span>

    <span
      v-if="blockNumber != null && blockNumber > 0"
      class="anchor-status-cell__sub"
    >blk: {{ blockNumber }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { displayAnchorStatus } from '@/api/opsBusiness'

const props = withDefaults(defineProps<{
  anchorStatus: string | null | undefined
  txHash: string | null | undefined
  blockNumber: number | null | undefined
  evidenceId?: string | null
  size?: 'sm' | 'md'
}>(), {
  evidenceId: null,
  size: 'sm',
})

const displayStatus = computed(() =>
  displayAnchorStatus(props.anchorStatus, props.txHash, props.blockNumber),
)

const normalized = computed(() => displayStatus.value.toLowerCase())

function truncate(s: string, len: number): string {
  if (s.length <= len) return s
  return s.slice(0, Math.floor(len / 2)) + '...' + s.slice(-Math.ceil(len / 2))
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.anchor-status-cell {
  @include flex(column, flex-start, stretch);
  gap: 2px;
  min-width: 0;

  &__badge {
    @include badge-base;
    font-family: $font-family-mono;
    font-size: 11px;
    letter-spacing: 0.02em;
    width: fit-content;
  }

  &__evidence {
    font-family: $font-family-mono;
    font-size: 10px;
    color: $text-muted;
    @include text-ellipsis(1);
  }

  &__sub {
    font-family: $font-family-mono;
    font-size: 10px;
    color: $text-muted;
    @include text-ellipsis(1);
  }

  // --- size variants ---
  &--md {
    .anchor-status-cell__badge {
      font-size: $font-size-xs;
      padding: 3px 10px;
    }
    .anchor-status-cell__evidence,
    .anchor-status-cell__sub {
      font-size: 11px;
    }
  }

  // --- Status tone (matches StatusPill mapping) ---
  &--anchored,
  &--confirmed,
  &--healthy {
    .anchor-status-cell__badge {
      color: $color-success;
      background: $color-success-muted;
      border-color: rgba(34, 197, 94, 0.25);
    }
  }

  &--pass {
    .anchor-status-cell__badge {
      color: $color-success;
      background: $color-success-muted;
      border-color: rgba(34, 197, 94, 0.25);
    }
  }

  &--pending,
  &--pending_receipt,
  &--partial {
    .anchor-status-cell__badge {
      color: $color-warning;
      background: $color-warning-muted;
      border-color: rgba(245, 158, 11, 0.25);
    }
  }

  &--failed,
  &--fail,
  &--error,
  &--revoked,
  &--denied {
    .anchor-status-cell__badge {
      color: $color-danger;
      background: $color-danger-muted;
      border-color: rgba(239, 68, 68, 0.25);
    }
  }

  &--not_configured,
  &--unknown {
    .anchor-status-cell__badge {
      color: $text-tertiary;
      background: rgba(148, 163, 184, 0.08);
      border-color: $border-color;
    }
  }
}
</style>
