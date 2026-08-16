<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import AppCard from '@/components/common/AppCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import PageShell from '@/components/common/PageShell.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import UnavailableState from '@/components/common/UnavailableState.vue'
import VehicleTable from '@/components/vehicle/VehicleTable.vue'
import FleetDistributionMap from '@/components/vehicle/FleetDistributionMap.vue'
import VehicleStateStrip from '@/components/vehicle/VehicleStateStrip.vue'
import { useVehiclesViewModel } from '@/composables/useVehiclesViewModel'
import type { FleetVehicleViewModel } from '@/view-models/vehicles'

const { viewModel, filters, filteredItems, isLoading, error, reload, resetFilters } = useVehiclesViewModel()
const selectedVehicleId = ref<string | null>(null)
const selectedVehicle = computed(() => filteredItems.value.find((item) => item.vehicleId === selectedVehicleId.value) ?? null)
const sourceLabel = computed(() => isLoading.value ? 'LOADING' : viewModel.value.sourceState)
const pageCount = computed(() => viewModel.value.items.length)
const hasConnectedPage = computed(() => viewModel.value.sourceState === 'CONNECTED' || viewModel.value.sourceState === 'EMPTY')

function displayMetric(value: number) { return hasConnectedPage.value ? value : '—' }
function selectVehicle(item: FleetVehicleViewModel) { selectedVehicleId.value = item.vehicleId }
function clearSelection() { selectedVehicleId.value = null }
function vehicle360Route(vehicleId: string) {
  return { path: `/vehicles/${encodeURIComponent(vehicleId)}`, query: import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' ? { fixture: '1' } : undefined }
}
</script>

<template>
  <PageShell title="Vehicles" subtitle="Which vehicle is in what state, and why — registration, binding, availability, and authority stay separate.">
    <template #actions>
      <button class="vehicles-action" type="button" :disabled="isLoading" @click="reload">Refresh CPDL</button>
    </template>

    <div class="panel-grid panel-grid--kpis vehicles-kpis">
      <KpiCard label="CPDL page records" :value="displayMetric(viewModel.metrics.total)" context="bounded page" :state="sourceLabel" />
      <KpiCard label="Registered" :value="displayMetric(viewModel.metrics.registered)" context="registry presence" tone="teal" :state="sourceLabel" />
      <KpiCard label="Gateway bound" :value="displayMetric(viewModel.metrics.bound)" context="BOUND only" tone="success" :state="sourceLabel" />
      <KpiCard label="Runtime unknown" :value="displayMetric(viewModel.metrics.unknown)" context="no CPDL runtime field" tone="warning" :state="sourceLabel" />
      <KpiCard label="Effective authority" :value="displayMetric(viewModel.metrics.authorized)" context="ALLOW only" tone="purple" :state="sourceLabel" />
      <KpiCard label="Blocked / deny" :value="displayMetric(viewModel.metrics.blocked)" context="canonical decision" tone="danger" :state="sourceLabel" />
    </div>

    <div class="vehicles-layout">
      <aside class="vehicles-layout__rail">
        <AppCard title="Search / filter" meta="CPDL PAGE">
          <form class="vehicle-filters" @submit.prevent>
            <label class="vehicle-filter__search"><span>Search current page</span><input v-model="filters.search" type="search" placeholder="Vehicle ID, model, gateway" aria-label="Search current vehicle page" /></label>
            <label><span>Registration</span><select v-model="filters.registration" aria-label="Registration filter"><option value="ALL">All registration states</option><option value="REGISTERED">REGISTERED</option></select></label>
            <label><span>Gateway binding</span><select v-model="filters.binding" aria-label="Gateway binding filter"><option value="ALL">All binding states</option><option value="BOUND">BOUND</option><option value="UNKNOWN">UNKNOWN</option></select></label>
            <label><span>Availability</span><select v-model="filters.availability" aria-label="Availability filter"><option value="ALL">All availability states</option><option value="AVAILABLE">AVAILABLE</option><option value="UNAVAILABLE">UNAVAILABLE</option><option value="UNKNOWN">UNKNOWN</option></select></label>
            <label><span>Effective authority</span><select v-model="filters.authority" aria-label="Effective authority filter"><option value="ALL">All authority states</option><option value="ALLOW">ALLOW</option><option value="DENY">DENY</option><option value="BLOCKED">BLOCKED</option><option value="UNKNOWN">UNKNOWN</option></select></label>
            <div class="vehicle-filters__actions"><button class="vehicles-action vehicles-action--ghost" type="button" @click="resetFilters">Reset</button><span>{{ filteredItems.length }} / {{ pageCount }} shown</span></div>
          </form>
        </AppCard>

        <AppCard title="Fleet state distribution" meta="CURRENT PAGE">
          <div class="state-distribution">
            <div><span>REGISTERED</span><strong>{{ displayMetric(viewModel.metrics.registered) }}</strong><i class="state-distribution__bar state-distribution__bar--cyan" :style="{ '--bar-width': `${pageCount ? (viewModel.metrics.registered / pageCount) * 100 : 0}%` }" /></div>
            <div><span>BOUND</span><strong>{{ displayMetric(viewModel.metrics.bound) }}</strong><i class="state-distribution__bar state-distribution__bar--green" :style="{ '--bar-width': `${pageCount ? (viewModel.metrics.bound / pageCount) * 100 : 0}%` }" /></div>
            <div><span>AVAILABILITY UNKNOWN</span><strong>{{ displayMetric(viewModel.metrics.unknown) }}</strong><i class="state-distribution__bar state-distribution__bar--gray" :style="{ '--bar-width': `${pageCount ? (viewModel.metrics.unknown / pageCount) * 100 : 0}%` }" /></div>
            <div><span>AUTHORITY UNKNOWN</span><strong>{{ displayMetric(viewModel.metrics.total - viewModel.metrics.authorized - viewModel.metrics.blocked) }}</strong><i class="state-distribution__bar state-distribution__bar--gray" :style="{ '--bar-width': `${pageCount ? ((viewModel.metrics.total - viewModel.metrics.authorized - viewModel.metrics.blocked) / pageCount) * 100 : 0}%` }" /></div>
          </div>
        </AppCard>

        <div class="truth-note"><strong>Truth boundary</strong><span>Search and filters are bounded to this CPDL page. Unsupported global filters are not simulated.</span></div>
      </aside>

      <main class="vehicles-layout__main">
        <FleetDistributionMap :items="filteredItems" />
        <AppCard title="Vehicle list" :meta="viewModel.hasMore ? 'CURSOR AVAILABLE' : 'PAGE END'">
          <div v-if="isLoading" class="vehicles-state"><span class="vehicles-state__spinner" />Loading CPDL vehicle records…</div>
          <UnavailableState v-else-if="error || viewModel.sourceState === 'UNAVAILABLE'" />
          <EmptyState v-else-if="viewModel.sourceState === 'EMPTY'" title="No registered vehicles" description="The CPDL vehicle page returned no records." />
          <VehicleTable v-else :items="filteredItems" :selected-id="selectedVehicleId" @select="selectVehicle" />
        </AppCard>
      </main>

      <aside class="vehicles-layout__selected">
        <AppCard title="Selected vehicle" :meta="selectedVehicle ? 'ACTIVE SELECTION' : 'SELECT A ROW'">
          <div v-if="selectedVehicle" class="selected-vehicle">
            <div class="selected-vehicle__hero"><span class="selected-vehicle__mark"><span>V</span></span><div><strong>{{ selectedVehicle.vehicleId }}</strong><small>{{ selectedVehicle.model || 'MODEL NOT_AVAILABLE' }}</small></div><button type="button" class="selected-vehicle__clear" aria-label="Clear selected vehicle" @click="clearSelection">×</button></div>
            <VehicleStateStrip :truth="selectedVehicle.truth" />
            <dl class="selected-vehicle__facts">
              <div><dt>Gateway</dt><dd>{{ selectedVehicle.gatewayId || 'NOT_AVAILABLE' }}</dd></div>
              <div><dt>Owner</dt><dd>{{ selectedVehicle.owner || 'NOT_AVAILABLE' }}</dd></div>
              <div><dt>Operations</dt><dd>{{ selectedVehicle.summary.operations ?? 'NOT_AVAILABLE' }}</dd></div>
              <div><dt>Digital Key grants</dt><dd>{{ selectedVehicle.summary.digitalKeyGrants ?? 'NOT_AVAILABLE' }}</dd></div>
              <div><dt>V2X candidates</dt><dd>{{ selectedVehicle.summary.v2xCandidates ?? 'NOT_AVAILABLE' }}</dd></div>
              <div><dt>Location</dt><dd>NOT_AVAILABLE</dd></div>
            </dl>
            <RouterLink class="vehicles-action vehicles-action--primary" :to="vehicle360Route(selectedVehicle.vehicleId)">Open Vehicle360 <span aria-hidden="true">→</span></RouterLink>
          </div>
          <div v-else class="selected-vehicle__empty"><span class="selected-vehicle__empty-mark">◎</span><strong>Select a vehicle row</strong><p>Vehicle identity and canonical state will appear here without promoting unknown fields.</p></div>
        </AppCard>
        <AppCard title="Location boundary" meta="NO GPS">
          <div class="location-boundary"><StatusBadge label="NOT_AVAILABLE" tone="unknown" /><p>No vehicle coordinates, country, or region aggregate are exposed by the accepted CPDL contract.</p></div>
        </AppCard>
      </aside>
    </div>
  </PageShell>
</template>

<style>
.vehicles-kpis { grid-template-columns: repeat(6, minmax(0, 1fr)); }
.vehicles-layout { display: grid; grid-template-columns: minmax(15rem, 17rem) minmax(0, 1fr) minmax(19rem, 22rem); gap: var(--space-4); align-items: start; }
.vehicles-layout__rail, .vehicles-layout__main, .vehicles-layout__selected { display: grid; min-width: 0; gap: var(--space-4); }
.vehicles-action { display: inline-flex; align-items: center; justify-content: center; gap: 0.42rem; min-height: 2.15rem; padding: 0 0.7rem; color: #03131c; background: linear-gradient(135deg, var(--color-cyan), #36a8ff); border: 1px solid rgba(22, 216, 255, 0.62); border-radius: var(--radius-md); font-size: var(--text-meta); font-weight: var(--weight-semibold); cursor: pointer; }
.vehicles-action:disabled { cursor: wait; opacity: 0.55; }
.vehicles-action--ghost { color: var(--color-text-muted); background: rgba(125, 180, 224, 0.05); border-color: var(--color-border); }
.vehicles-action--primary { width: 100%; margin-top: 0.2rem; }
.vehicle-filters { display: grid; gap: 0.7rem; }
.vehicle-filters label { display: grid; gap: 0.3rem; color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.57rem; letter-spacing: 0.04em; text-transform: uppercase; }
.vehicle-filters input, .vehicle-filters select { width: 100%; min-height: 2.3rem; padding: 0 0.62rem; color: var(--color-text-secondary); background: rgba(3, 12, 23, 0.78); border: 1px solid var(--color-border); border-radius: var(--radius-sm); font-family: var(--font-ui); font-size: var(--text-meta); text-transform: none; }
.vehicle-filters input::placeholder { color: var(--color-text-faint); }
.vehicle-filters__actions { display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; padding-top: 0.2rem; }
.vehicle-filters__actions span { color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.56rem; text-align: right; }
.state-distribution { display: grid; gap: 0.82rem; }
.state-distribution > div { display: grid; grid-template-columns: 1fr auto; gap: 0.3rem 0.5rem; align-items: center; }
.state-distribution span { color: var(--color-text-muted); font-family: var(--font-mono); font-size: 0.56rem; }
.state-distribution strong { color: var(--color-text-secondary); font-family: var(--font-mono); font-size: 0.66rem; font-weight: var(--weight-medium); }
.state-distribution__bar { grid-column: 1 / -1; display: block; width: 100%; height: 0.28rem; overflow: hidden; background: rgba(125, 180, 224, 0.1); border-radius: 99px; }
.state-distribution__bar::after { display: block; width: var(--bar-width); height: 100%; border-radius: inherit; content: ''; }
.state-distribution__bar--cyan::after { background: var(--color-cyan); }
.state-distribution__bar--green::after { background: var(--color-success); }
.state-distribution__bar--gray::after { background: var(--color-unknown); }
.truth-note { display: grid; gap: 0.35rem; padding: 0.75rem; color: var(--color-text-faint); background: rgba(135, 151, 168, 0.05); border: 1px solid rgba(135, 151, 168, 0.18); border-radius: var(--radius-md); font-size: var(--text-micro); }
.truth-note strong { color: var(--color-text-secondary); font-size: var(--text-meta); }
.vehicles-state { display: flex; align-items: center; justify-content: center; min-height: 16rem; gap: 0.55rem; color: var(--color-text-muted); font-size: var(--text-meta); }
.vehicles-state__spinner { width: 0.9rem; height: 0.9rem; border: 2px solid rgba(22, 216, 255, 0.2); border-top-color: var(--color-cyan); border-radius: 50%; animation: vehicle-spin 0.85s linear infinite; }
@keyframes vehicle-spin { to { transform: rotate(360deg); } }
.selected-vehicle { display: grid; gap: 0.95rem; }
.selected-vehicle__hero { display: flex; align-items: center; gap: 0.65rem; }
.selected-vehicle__hero strong, .selected-vehicle__hero small { display: block; }
.selected-vehicle__hero strong { overflow: hidden; color: var(--color-text); font-family: var(--font-mono); font-size: var(--text-body); text-overflow: ellipsis; white-space: nowrap; }
.selected-vehicle__hero small { margin-top: 0.18rem; color: var(--color-text-faint); font-size: var(--text-micro); }
.selected-vehicle__mark { display: grid; width: 2.9rem; height: 2.9rem; flex: 0 0 auto; place-items: center; color: var(--color-cyan); background: radial-gradient(circle at 35% 30%, rgba(22, 216, 255, 0.23), rgba(22, 216, 255, 0.04)); border: 1px solid rgba(22, 216, 255, 0.32); border-radius: var(--radius-lg); font-family: var(--font-mono); font-size: 1.2rem; }
.selected-vehicle__clear { margin-left: auto; color: var(--color-text-faint); background: transparent; font-size: 1.2rem; cursor: pointer; }
.selected-vehicle__facts { display: grid; gap: 0; margin: 0; }
.selected-vehicle__facts div { display: flex; align-items: center; justify-content: space-between; gap: 0.7rem; padding: 0.52rem 0; border-bottom: 1px solid rgba(125, 180, 224, 0.09); }
.selected-vehicle__facts dt { color: var(--color-text-muted); font-size: var(--text-meta); }
.selected-vehicle__facts dd { max-width: 10rem; margin: 0; overflow: hidden; color: var(--color-text-secondary); font-family: var(--font-mono); font-size: 0.58rem; text-align: right; text-overflow: ellipsis; white-space: nowrap; }
.selected-vehicle__empty { display: grid; min-height: 16rem; place-items: center; align-content: center; gap: 0.5rem; color: var(--color-text-muted); text-align: center; }
.selected-vehicle__empty-mark { color: var(--color-unknown); font-size: 1.8rem; }
.selected-vehicle__empty strong { color: var(--color-text-secondary); font-size: var(--text-body); }
.selected-vehicle__empty p { max-width: 15rem; margin: 0; color: var(--color-text-faint); font-size: var(--text-meta); }
.location-boundary { display: grid; gap: 0.55rem; }
.location-boundary p { margin: 0; color: var(--color-text-faint); font-size: var(--text-meta); line-height: 1.55; }
@media (max-width: 1380px) { .vehicles-kpis { grid-template-columns: repeat(3, minmax(0, 1fr)); } .vehicles-layout { grid-template-columns: minmax(14rem, 16rem) minmax(0, 1fr) minmax(17rem, 19rem); } }
@media (max-width: 1080px) { .vehicles-layout { grid-template-columns: minmax(13rem, 16rem) minmax(0, 1fr); } .vehicles-layout__selected { grid-column: 1 / -1; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); } }
@media (max-width: 760px) { .vehicles-kpis { grid-template-columns: repeat(2, minmax(0, 1fr)); } .vehicles-layout { grid-template-columns: 1fr; } .vehicles-layout__selected { grid-column: auto; grid-template-columns: 1fr; } }
</style>
