<script setup lang="ts">
import { geoEquirectangular, geoPath } from 'd3-geo'
import type { CountryFeature } from './geography'

const props = defineProps<{ countries: CountryFeature[]; selectedCountryId: string | null }>()
const emit = defineEmits<{ countrySelected: [country: CountryFeature] }>()

const projection = geoEquirectangular().fitExtent([[12, 14], [988, 486]], { type: 'Sphere' })
const path = geoPath(projection)

function countryPath(country: CountryFeature) {
  return path(country) ?? ''
}
</script>

<template>
  <div class="world-map-fallback" data-testid="world-map-fallback">
    <svg viewBox="0 0 1000 500" role="img" aria-label="2D world map fallback">
      <path class="world-map-fallback__sphere" :d="path({ type: 'Sphere' }) ?? ''" />
      <path
        v-for="country in props.countries"
        :key="country.id"
        class="world-map-fallback__country"
        :class="{ 'world-map-fallback__country--selected': country.id === props.selectedCountryId }"
        :d="countryPath(country)"
        :aria-label="country.properties.name"
        tabindex="0"
        @click="emit('countrySelected', country)"
        @keydown.enter="emit('countrySelected', country)"
      />
    </svg>
    <div class="world-map-fallback__label">
      <span>3D visualization unavailable</span>
      <small>2D geography fallback · no live nodes rendered</small>
    </div>
  </div>
</template>

<style scoped>
.world-map-fallback { position: relative; min-height: 25rem; overflow: hidden; display: grid; place-items: center; background: radial-gradient(circle at 50% 45%, rgba(22, 216, 255, 0.1), transparent 58%), linear-gradient(rgba(22, 216, 255, 0.04) 1px, transparent 1px), linear-gradient(90deg, rgba(22, 216, 255, 0.04) 1px, transparent 1px), #04101e; background-size: auto, 2.5rem 2.5rem, 2.5rem 2.5rem, auto; }
.world-map-fallback svg { width: 100%; max-height: 29rem; padding: 1.5rem; }
.world-map-fallback__sphere { fill: rgba(7, 29, 50, 0.88); stroke: rgba(22, 216, 255, 0.2); stroke-width: 1.1; }
.world-map-fallback__country { fill: rgba(20, 84, 123, 0.48); stroke: rgba(73, 192, 239, 0.55); stroke-width: 0.45; cursor: pointer; outline: none; transition: fill var(--motion-fast) var(--motion-ease), stroke var(--motion-fast) var(--motion-ease); }
.world-map-fallback__country:hover, .world-map-fallback__country:focus-visible { fill: rgba(22, 216, 255, 0.42); stroke: var(--color-cyan); }
.world-map-fallback__country--selected { fill: rgba(52, 211, 153, 0.5); stroke: var(--color-success); stroke-width: 1.1; }
.world-map-fallback__label { position: absolute; left: 1rem; top: 1rem; display: grid; gap: 0.25rem; padding: 0.55rem 0.7rem; border: 1px solid rgba(135, 151, 168, 0.26); border-radius: var(--radius-sm); background: rgba(3, 11, 23, 0.78); color: var(--color-text-secondary); font-size: var(--text-meta); }
.world-map-fallback__label small { color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.58rem; }
@media (max-width: 620px) { .world-map-fallback { min-height: 18rem; } .world-map-fallback svg { padding: 0.6rem; } }
</style>
