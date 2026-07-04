<template>
  <span
    class="hash-text"
    :title="fullValue"
    @click="copyToClipboard"
  >
    <span class="hash-text__display">{{ displayText }}</span>
    <span
      v-if="copied"
      class="hash-text__copied"
    >copied</span>
    <span
      v-else
      class="hash-text__copy"
    >copy</span>
  </span>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'

const props = withDefaults(
  defineProps<{
    /** Full hash value */
    value: string
    /** Number of leading chars to show (default 8) */
    head?: number
    /** Number of trailing chars to show (default 4) */
    tail?: number
  }>(),
  { head: 8, tail: 4 },
)

const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null

const fullValue = computed(() => props.value || '')

const displayText = computed(() => {
  const v = fullValue.value
  if (!v) return '--'
  const total = props.head + props.tail
  if (v.length <= total) return v
  return `${v.slice(0, props.head)}...${v.slice(-props.tail)}`
})

async function copyToClipboard() {
  if (!fullValue.value) return
  try {
    await navigator.clipboard.writeText(fullValue.value)
    copied.value = true
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => { copied.value = false }, 1500)
  } catch {
    // Clipboard API not available — silently ignore
  }
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.hash-text {
  display: inline-flex;
  align-items: center;
  gap: $spacing-xs;
  font-family: $font-family-mono;
  font-size: $font-size-xs;
  color: $color-primary;
  cursor: pointer;
  transition: color $transition-fast;
  max-width: 100%;
  overflow: hidden;

  &:hover {
    color: $color-primary-hover;
    .hash-text__copy { opacity: 1; }
  }

  &__display {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &__copy,
  &__copied {
    flex-shrink: 0;
    font-size: 10px;
    font-weight: 500;
    color: $text-muted;
    opacity: 0;
    transition: opacity $transition-fast;
  }

  &__copied {
    color: $color-success;
    opacity: 1;
  }
}
</style>
