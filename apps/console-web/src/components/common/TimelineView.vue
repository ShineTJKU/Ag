<template>
  <div class="timeline">
    <div
      v-for="entry in entries"
      :key="entry.id"
      class="timeline__row"
    >
      <span
        class="timeline__dot"
        :class="`timeline__dot--${entry.domain}`"
      />
      <div class="timeline__content">
        <div class="timeline__head">
          <span class="timeline__ts">{{ entry.timestamp }}</span>
          <span class="timeline__actor">{{ entry.actor }}</span>
          <span class="timeline__action">{{ entry.action }}</span>
          <span
            v-if="entry.status"
            class="timeline__status"
            :class="`timeline__status--${statusTone(entry.status)}`"
          >{{ entry.status }}</span>
        </div>
        <div
          v-if="entry.target"
          class="timeline__target"
        >
          {{ entry.target }}
        </div>
        <div
          v-if="entry.detail"
          class="timeline__detail"
        >
          {{ entry.detail }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface TimelineEntry {
  id: string
  timestamp: string
  actor: string
  domain: string
  action: string
  target: string
  status: string
  detail?: string
}

defineProps<{
  entries: TimelineEntry[]
}>()

function statusTone(status: string): string {
  const s = status.toLowerCase()
  if (s === 'success' || s === 'ok' || s === 'completed') return 'success'
  if (s === 'warning' || s === 'pending') return 'warning'
  if (s === 'error' || s === 'failed') return 'danger'
  return 'neutral'
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.timeline {
  @include flex(column, flex-start, stretch);
  position: relative;
  padding-left: $spacing-lg;

  // Vertical line
  &::before {
    content: '';
    position: absolute;
    left: 5px;
    top: 0;
    bottom: 0;
    width: 2px;
    background: $border-color;
  }

  &__row {
    position: relative;
    padding-bottom: $spacing-base;

    &:last-child { padding-bottom: 0; }
  }

  &__dot {
    position: absolute;
    left: -($spacing-lg);
    top: 4px;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: $color-info;

    &--ota { background: $domain-ota; }
    &--digital_key { background: $domain-digital-key; }
    &--v2x { background: $domain-v2x; }
    &--governance { background: $domain-governance; }
    &--evidence { background: $domain-evidence; }
    &--gateway { background: $domain-gateway; }
  }

  &__content { min-width: 0; }

  &__head {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    flex-wrap: wrap;
    font-size: $font-size-sm;
    color: $text-secondary;
    line-height: 1.5;
  }

  &__ts {
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $text-muted;
    flex-shrink: 0;
  }

  &__actor { color: $text-primary; font-weight: 500; flex-shrink: 0; }
  &__action { color: $text-secondary; }

  &__status {
    font-size: $font-size-xs;
    font-weight: 500;
    flex-shrink: 0;
    margin-left: auto;

    &--success { color: $color-success; }
    &--warning { color: $color-warning; }
    &--danger { color: $color-danger; }
    &--neutral { color: $text-tertiary; }
  }

  &__target {
    font-size: $font-size-xs;
    color: $text-tertiary;
    font-family: $font-family-mono;
    margin-top: 2px;
    @include text-ellipsis(1);
  }

  &__detail {
    font-size: $font-size-xs;
    color: $text-muted;
    margin-top: $spacing-xs;
    line-height: 1.5;
  }
}
</style>
