<script setup lang="ts">
import { geoEquirectangular, geoPath } from 'd3-geo'
import { computed } from 'vue'
import { countries } from '@/globe/geography'
import type { FleetVehicleViewModel } from '@/view-models/vehicles'

const props = defineProps<{ items: FleetVehicleViewModel[] }>()

const projection = geoEquirectangular().fitExtent([[18, 26], [982, 474]], { type: 'Sphere' })
const path = geoPath(projection)

const exactLocations = computed(() => props.items.filter((item) => item.location.kind === 'EXACT'))
const regionLocations = computed(() => props.items.filter((item) => item.location.kind === 'REGION_AGGREGATE'))
</script>

<template>
  <section class="distribution-map" aria-label="Vehicle distribution map">
    <div class="distribution-map__head">
      <div>
        <span class="distribution-map__eyebrow">GLOBAL VEHICLE DISTRIBUTION</span>
        <h2>Fleet location truth</h2>
      </div>
      <span class="distribution-map__scope">{{ items.length ? `${items.length} records · current page` : 'NO VEHICLE LOCATIONS' }}</span>
    </div>
    <div class="distribution-map__canvas">
      <svg viewBox="0 0 1000 500" role="img" aria-label="World map showing authoritative vehicle locations">
        <path class="distribution-map__sphere" :d="path({ type: 'Sphere' }) ?? ''" />
        <path v-for="country in countries" :key="country.id" class="distribution-map__country" :d="path(country) ?? ''" />
        <g v-if="exactLocations.length" class="distribution-map__markers">
          <circle v-for="item in exactLocations" :key="item.vehicleId" :cx="projection([item.location.longitude!, item.location.latitude!])?.[0]" :cy="projection([item.location.longitude!, item.location.latitude!])?.[1]" r="4" />
        </g>
      </svg>
      <div v-if="!exactLocations.length && !regionLocations.length" class="distribution-map__empty">
        <span class="distribution-map__empty-icon">⌖</span>
        <strong>LOCATION = NOT_AVAILABLE</strong>
        <span>CPDL provides no vehicle coordinates, country, or region aggregate.</span>
        <small>No vehicle markers rendered.</small>
      </div>
      <div v-else class="distribution-map__legend">
        <span><i class="distribution-map__legend-dot distribution-map__legend-dot--exact" /> Exact location</span>
        <span><i class="distribution-map__legend-dot distribution-map__legend-dot--aggregate" /> Region aggregate</span>
      </div>
    </div>
    <footer class="distribution-map__footer">
      <span><i class="distribution-map__footer-dot distribution-map__footer-dot--boundary" />{{ countries.length }} country boundaries from M1</span>
      <span><i class="distribution-map__footer-dot distribution-map__footer-dot--vehicle" />{{ exactLocations.length }} exact locations</span>
      <span class="distribution-map__truth">No pseudo-coordinates</span>
    </footer>
  </section>
</template>

<style scoped>
.distribution-map { overflow: hidden; min-width: 0; background: linear-gradient(145deg, rgba(14, 35, 56, 0.96), rgba(7, 21, 35, 0.98)); border: 1px solid var(--color-border); border-radius: var(--radius-lg); box-shadow: var(--shadow-panel); }
.distribution-map__head { display: flex; align-items: flex-start; justify-content: space-between; gap: 1rem; padding: 0.9rem 1rem 0.65rem; border-bottom: 1px solid rgba(125, 180, 224, 0.11); }
.distribution-map__eyebrow { color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.58rem; letter-spacing: 0.11em; }
.distribution-map h2 { margin: 0.22rem 0 0; color: var(--color-text); font-size: 0.93rem; font-weight: var(--weight-semibold); }
.distribution-map__scope { color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.58rem; text-align: right; }
.distribution-map__canvas { position: relative; min-height: 22rem; background: radial-gradient(circle at 48% 48%, rgba(22, 216, 255, 0.1), transparent 52%), linear-gradient(rgba(22, 216, 255, 0.035) 1px, transparent 1px), linear-gradient(90deg, rgba(22, 216, 255, 0.035) 1px, transparent 1px), #04101e; background-size: auto, 2.6rem 2.6rem, 2.6rem 2.6rem, auto; }
.distribution-map svg { display: block; width: 100%; height: 100%; min-height: 22rem; padding: 1rem 0.8rem; }
.distribution-map__sphere { fill: rgba(7, 29, 50, 0.85); stroke: rgba(22, 216, 255, 0.22); stroke-width: 1.1; }
.distribution-map__country { fill: rgba(21, 72, 107, 0.38); stroke: rgba(73, 192, 239, 0.38); stroke-width: 0.4; }
.distribution-map__markers circle { fill: var(--color-cyan); stroke: rgba(22, 216, 255, 0.42); stroke-width: 7; filter: drop-shadow(0 0 5px rgba(22, 216, 255, 0.85)); }
.distribution-map__empty { position: absolute; inset: 50% auto auto 50%; display: grid; width: min(78%, 22rem); gap: 0.42rem; padding: 1rem; place-items: center; color: var(--color-text-muted); background: rgba(3, 11, 23, 0.86); border: 1px solid rgba(135, 151, 168, 0.23); border-radius: var(--radius-md); text-align: center; transform: translate(-50%, -50%); }
.distribution-map__empty-icon { color: var(--color-unknown); font-size: 1.4rem; line-height: 1; }
.distribution-map__empty strong { color: var(--color-unknown); font-family: var(--font-mono); font-size: var(--text-micro); letter-spacing: 0.06em; }
.distribution-map__empty span, .distribution-map__empty small { font-size: var(--text-micro); line-height: 1.45; }
.distribution-map__empty small { color: var(--color-text-faint); font-family: var(--font-mono); }
.distribution-map__legend { position: absolute; right: 1rem; bottom: 0.85rem; display: grid; gap: 0.38rem; padding: 0.52rem 0.62rem; color: var(--color-text-muted); background: rgba(3, 11, 23, 0.78); border: 1px solid rgba(125, 180, 224, 0.15); border-radius: var(--radius-sm); font-size: var(--text-micro); }
.distribution-map__legend span, .distribution-map__footer span { display: inline-flex; align-items: center; gap: 0.35rem; }
.distribution-map__legend-dot, .distribution-map__footer-dot { display: inline-block; width: 0.45rem; height: 0.45rem; border-radius: 50%; }
.distribution-map__legend-dot--exact, .distribution-map__footer-dot--vehicle { background: var(--color-cyan); box-shadow: 0 0 0.5rem rgba(22, 216, 255, 0.6); }
.distribution-map__legend-dot--aggregate { background: var(--color-warning); }
.distribution-map__footer { display: flex; flex-wrap: wrap; align-items: center; gap: 0.8rem; padding: 0.58rem 0.8rem; color: var(--color-text-faint); border-top: 1px solid rgba(125, 180, 224, 0.1); font-family: var(--font-mono); font-size: 0.57rem; }
.distribution-map__footer-dot--boundary { background: transparent; border: 1px solid #49c0ef; }
.distribution-map__truth { margin-left: auto; color: var(--color-success); }
@media (max-width: 620px) { .distribution-map__head { flex-direction: column; } .distribution-map__scope { text-align: left; } .distribution-map__truth { width: 100%; margin-left: 0; } }
</style>
