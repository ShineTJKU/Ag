<script setup lang="ts">
import StatusBadge from '@/components/common/StatusBadge.vue'
import TruthStateBadge from '@/components/common/TruthStateBadge.vue'
import type { VehicleTruthModel } from '@/contracts/vehicle'

defineProps<{ truth: VehicleTruthModel }>()

function semanticTone(value: string) {
  if (value === 'REGISTERED' || value === 'BOUND' || value === 'ALLOW' || value === 'AVAILABLE') return 'success'
  if (value === 'DENY' || value === 'BLOCKED' || value === 'UNAVAILABLE') return 'danger'
  if (value === 'STALE' || value === 'PENDING') return 'warning'
  return 'unknown'
}
</script>

<template>
  <div class="vehicle-state-strip" aria-label="Vehicle canonical state summary">
    <div class="vehicle-state-strip__item"><span class="vehicle-state-strip__label">Registration</span><StatusBadge :label="truth.registration" :tone="semanticTone(truth.registration)" /></div>
    <div class="vehicle-state-strip__item"><span class="vehicle-state-strip__label">Gateway binding</span><StatusBadge :label="truth.binding" :tone="semanticTone(truth.binding)" /></div>
    <div class="vehicle-state-strip__item"><span class="vehicle-state-strip__label">Availability</span><TruthStateBadge kind="availability" :state="truth.availability" /></div>
    <div class="vehicle-state-strip__item"><span class="vehicle-state-strip__label">Effective authority</span><StatusBadge :label="truth.effectiveAuthority" :tone="semanticTone(truth.effectiveAuthority)" /></div>
    <div class="vehicle-state-strip__item"><span class="vehicle-state-strip__label">Freshness</span><TruthStateBadge kind="freshness" :state="truth.freshness" /></div>
  </div>
</template>

<style scoped>
.vehicle-state-strip { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 0.45rem; }
.vehicle-state-strip__item { display: grid; min-width: 0; gap: 0.42rem; padding: 0.7rem 0.75rem; background: rgba(4, 14, 27, 0.72); border: 1px solid rgba(125, 180, 224, 0.12); border-radius: var(--radius-md); }
.vehicle-state-strip__label { overflow: hidden; color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.56rem; letter-spacing: 0.05em; text-overflow: ellipsis; text-transform: uppercase; white-space: nowrap; }
@media (max-width: 900px) { .vehicle-state-strip { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@media (max-width: 560px) { .vehicle-state-strip { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>
