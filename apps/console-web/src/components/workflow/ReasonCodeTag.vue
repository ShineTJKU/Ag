<template>
  <span
    v-if="code"
    class="reason-code-tag"
    :class="`reason-code-tag--${tone}`"
  >{{ code }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  code: string | null | undefined
}>()

const tone = computed(() => {
  const c = props.code || ''
  if (c.startsWith('RISK_') || c === 'REVOKE') return 'danger'
  if (c.startsWith('EXPIRE')) return 'warning'
  if (c === 'SUCCESS' || c === 'OK') return 'success'
  return 'info'
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.reason-code-tag {
  @include badge-base;
  font-family: $font-family-mono;
  font-size: 11px;
  letter-spacing: 0.02em;

  &--danger {
    color: $color-danger;
    background: $color-danger-muted;
    border-color: rgba(239, 68, 68, 0.25);
  }

  &--warning {
    color: $color-warning;
    background: $color-warning-muted;
    border-color: rgba(245, 158, 11, 0.25);
  }

  &--success {
    color: $color-success;
    background: $color-success-muted;
    border-color: rgba(34, 197, 94, 0.25);
  }

  &--info {
    color: $color-primary;
    background: $color-primary-muted;
    border-color: rgba(74, 158, 255, 0.25);
  }
}
</style>
