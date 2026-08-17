<template>
  <button
    v-if="evidenceId"
    class="evidence-link"
    type="button"
    :title="evidenceId"
    @click="$emit('click', evidenceId)"
  >
    <span class="evidence-link__id">{{ displayId }}</span>
    <svg
      class="evidence-link__icon"
      viewBox="0 0 12 12"
      fill="none"
    >
      <path
        d="M8.5 1.5L10.5 3.5M7.5 2.5L2.5 7.5L1.5 10.5L4.5 9.5L9.5 4.5"
        stroke="currentColor"
        stroke-width="1.2"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  evidenceId: string | null | undefined
  truncated?: number
}>(), {
  truncated: 14,
})

defineEmits<{
  click: [evidenceId: string]
}>()

const displayId = computed(() => {
  const id = props.evidenceId || ''
  if (id.length <= props.truncated) return id
  const half = Math.floor(props.truncated / 2)
  return id.slice(0, half) + '...' + id.slice(-(props.truncated - half))
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.evidence-link {
  @include flex(row, flex-start, center);
  gap: 4px;
  background: none;
  border: none;
  padding: 0;
  cursor: pointer;
  color: $color-primary;
  font-family: $font-family-mono;
  font-size: 11px;
  white-space: nowrap;
  transition: color $transition-fast;

  &:hover {
    color: $color-primary-hover;
  }

  &__id {
    @include text-ellipsis(1);
    max-width: 160px;
  }

  &__icon {
    width: 12px;
    height: 12px;
    flex-shrink: 0;
    opacity: 0.7;
  }
}
</style>
