<script setup lang="ts">
import type { AuthorityState, AvailabilityState, FreshnessState } from '@/contracts/truth'
import { authorityTone, availabilityTone, freshnessTone, truthLabel } from '@/semantics/truth'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{ kind: 'availability' | 'freshness' | 'authority'; state: AvailabilityState | FreshnessState | AuthorityState }>()

function tone() {
  if (props.kind === 'availability') return availabilityTone(props.state as AvailabilityState)
  if (props.kind === 'freshness') return freshnessTone(props.state as FreshnessState)
  return authorityTone(props.state as AuthorityState)
}
</script>

<template><StatusBadge :label="truthLabel(state)" :tone="tone()" /></template>

