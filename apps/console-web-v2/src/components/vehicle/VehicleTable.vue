<script setup lang="ts">
import { RouterLink } from 'vue-router'
import StatusBadge from '@/components/common/StatusBadge.vue'
import TruthStateBadge from '@/components/common/TruthStateBadge.vue'
import type { FleetVehicleViewModel } from '@/view-models/vehicles'

defineProps<{ items: FleetVehicleViewModel[]; selectedId: string | null }>()
const emit = defineEmits<{ select: [item: FleetVehicleViewModel] }>()

function bindingTone(value: string) { return value === 'BOUND' ? 'success' : 'unknown' }
function formatValue(value: string | null | undefined) { return value || 'NOT_AVAILABLE' }
</script>

<template>
  <div class="vehicle-table-wrap">
    <table class="vehicle-table">
      <caption class="sr-only">Vehicles on the current bounded CPDL page</caption>
      <thead>
        <tr><th scope="col">Vehicle ID</th><th scope="col">Registration</th><th scope="col">Binding</th><th scope="col">Availability</th><th scope="col">Authority</th><th scope="col">Gateway</th><th scope="col">Operations</th><th scope="col">Freshness</th><th scope="col"><span class="sr-only">Open</span></th></tr>
      </thead>
      <tbody>
        <tr v-for="item in items" :key="item.vehicleId" :class="{ 'is-selected': selectedId === item.vehicleId }" tabindex="0" :aria-selected="selectedId === item.vehicleId" @click="emit('select', item)" @keydown.enter="emit('select', item)">
          <td data-label="Vehicle ID"><button class="vehicle-table__id" type="button" @click.stop="emit('select', item)">{{ item.vehicleId }}</button><small>{{ formatValue(item.model) }}</small></td>
          <td data-label="Registration"><StatusBadge label="REGISTERED" tone="success" /></td>
          <td data-label="Binding"><StatusBadge :label="item.truth.binding" :tone="bindingTone(item.truth.binding)" /></td>
          <td data-label="Availability"><TruthStateBadge kind="availability" :state="item.truth.availability" /></td>
          <td data-label="Authority"><StatusBadge :label="item.truth.effectiveAuthority" tone="unknown" /></td>
          <td data-label="Gateway"><span class="vehicle-table__mono">{{ formatValue(item.gatewayId) }}</span></td>
          <td data-label="Operations"><span class="vehicle-table__number">{{ item.summary.operations ?? '—' }}</span></td>
          <td data-label="Freshness"><TruthStateBadge kind="freshness" :state="item.truth.freshness" /></td>
          <td class="vehicle-table__action"><RouterLink :to="`/vehicles/${encodeURIComponent(item.vehicleId)}`" aria-label="Open Vehicle360">Open <span aria-hidden="true">→</span></RouterLink></td>
        </tr>
        <tr v-if="!items.length"><td colspan="9" class="vehicle-table__empty"><span class="vehicle-table__empty-mark">∅</span><strong>No vehicles in this view</strong><span>Search and filter only the bounded CPDL page. No local records are fabricated.</span></td></tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.vehicle-table-wrap { overflow-x: auto; }
.vehicle-table { width: 100%; min-width: 56rem; border-collapse: collapse; }
.vehicle-table th { padding: 0.68rem 0.72rem; color: var(--color-text-faint); border-bottom: 1px solid rgba(125, 180, 224, 0.14); font-family: var(--font-mono); font-size: 0.56rem; font-weight: var(--weight-medium); letter-spacing: 0.06em; text-align: left; text-transform: uppercase; white-space: nowrap; }
.vehicle-table td { padding: 0.7rem 0.72rem; color: var(--color-text-secondary); border-bottom: 1px solid rgba(125, 180, 224, 0.08); font-size: var(--text-meta); vertical-align: middle; }
.vehicle-table tbody tr { outline: none; transition: background var(--motion-fast) ease; }
.vehicle-table tbody tr:hover, .vehicle-table tbody tr:focus-visible, .vehicle-table tbody tr.is-selected { background: rgba(22, 216, 255, 0.065); }
.vehicle-table tbody tr.is-selected { box-shadow: inset 2px 0 0 var(--color-cyan); }
.vehicle-table__id { display: block; max-width: 10rem; overflow: hidden; padding: 0; color: var(--color-cyan); background: transparent; font-family: var(--font-mono); font-size: var(--text-meta); text-align: left; text-overflow: ellipsis; white-space: nowrap; }
.vehicle-table__id:hover { text-decoration: underline; }
.vehicle-table td small { display: block; margin-top: 0.18rem; color: var(--color-text-faint); font-size: 0.58rem; }
.vehicle-table__mono { color: var(--color-text-muted); font-family: var(--font-mono); font-size: 0.59rem; }
.vehicle-table__number { color: var(--color-text); font-family: var(--font-mono); }
.vehicle-table__action a { color: var(--color-cyan); font-size: var(--text-micro); white-space: nowrap; }
.vehicle-table__action a:hover { text-decoration: underline; }
.vehicle-table__empty { display: grid; min-height: 13rem; place-items: center; align-content: center; gap: 0.45rem; color: var(--color-text-muted); text-align: center; }
.vehicle-table__empty-mark { color: var(--color-unknown); font-size: 1.4rem; }
.vehicle-table__empty strong { color: var(--color-text-secondary); font-size: var(--text-body); }
.vehicle-table__empty span:last-child { max-width: 22rem; color: var(--color-text-faint); font-size: var(--text-meta); }
.sr-only { position: absolute; width: 1px; height: 1px; padding: 0; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0; }
@media (max-width: 760px) {
  .vehicle-table { min-width: 0; }
  .vehicle-table thead { display: none; }
  .vehicle-table, .vehicle-table tbody, .vehicle-table tr, .vehicle-table td { display: block; width: 100%; }
  .vehicle-table tbody tr { margin: 0.55rem 0; padding: 0.65rem; border: 1px solid rgba(125, 180, 224, 0.13); border-radius: var(--radius-md); }
  .vehicle-table tbody tr.is-selected { box-shadow: inset 2px 0 0 var(--color-cyan); }
  .vehicle-table td { display: flex; align-items: center; justify-content: space-between; gap: 1rem; padding: 0.42rem 0; border-bottom: 0; }
  .vehicle-table td::before { content: attr(data-label); color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.55rem; text-transform: uppercase; }
  .vehicle-table__empty { min-height: 11rem; }
}
</style>
