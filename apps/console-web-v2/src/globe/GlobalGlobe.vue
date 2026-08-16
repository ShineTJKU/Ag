<script setup lang="ts">
import { computed, ref } from 'vue'
import CountryDetailPanel from './CountryDetailPanel.vue'
import GlobeCanvas from './GlobeCanvas.vue'
import GlobeLayerControls from './GlobeLayerControls.vue'
import { countries, landParticles, type CountryFeature } from './geography'
import { DEFAULT_GLOBE_LAYERS, type GlobeLayerState, type GlobeNode } from './layers'
import WorldMapFallback from './WorldMapFallback.vue'

const props = withDefaults(defineProps<{ nodes?: GlobeNode[] }>(), { nodes: () => [] })
const layers = ref<GlobeLayerState>({ ...DEFAULT_GLOBE_LAYERS })
const selectedCountry = ref<CountryFeature | null>(null)
const isFallback = ref(false)
const fallbackReason = ref('')
const globeCanvas = ref<InstanceType<typeof GlobeCanvas> | null>(null)

const selectedCountryId = computed(() => selectedCountry.value?.id ?? null)

function selectCountry(country: CountryFeature) {
  selectedCountry.value = country
}

function clearCountry() {
  selectedCountry.value = null
}

function handleFallback(payload: { active: boolean; reason: string }) {
  isFallback.value = payload.active
  fallbackReason.value = payload.reason
}
</script>

<template>
  <section class="global-globe" data-testid="global-globe" :data-particle-count="landParticles.length">
    <GlobeLayerControls v-model="layers" />
    <div class="global-globe__stage">
      <GlobeCanvas
        v-show="!isFallback"
        ref="globeCanvas"
        :countries="countries"
        :particles="landParticles"
        :nodes="props.nodes"
        :layers="layers"
        :selected-country-id="selectedCountryId"
        @country-selected="selectCountry"
        @fallback-change="handleFallback"
      />
      <div v-if="isFallback" class="global-globe__fallback">
        <WorldMapFallback :countries="countries" :selected-country-id="selectedCountryId" @country-selected="selectCountry" />
        <div class="global-globe__fallback-actions">
          <span>{{ fallbackReason || '3D renderer unavailable' }}</span>
          <button type="button" @click="globeCanvas?.retry()">Retry 3D view</button>
        </div>
      </div>
      <CountryDetailPanel :country="selectedCountry" @focus="selectedCountry && globeCanvas?.focusCountry(selectedCountry)" @clear="clearCountry" />
    </div>
    <footer class="global-globe__footer">
      <span><i class="global-globe__legend-dot global-globe__legend-dot--particle" />{{ landParticles.length.toLocaleString() }} land particles</span>
      <span><i class="global-globe__legend-dot global-globe__legend-dot--boundary" />{{ countries.length }} country boundaries</span>
      <span v-if="props.nodes.length === 0" class="global-globe__truth">Business nodes: NOT_AVAILABLE</span>
      <span v-else class="global-globe__truth">Business nodes: backend-bound</span>
    </footer>
  </section>
</template>

<style scoped>
.global-globe { position: relative; overflow: hidden; border: 1px solid rgba(125, 180, 224, 0.15); border-radius: var(--radius-lg); background: #020913; box-shadow: inset 0 0 3rem rgba(22, 216, 255, 0.04); }
.global-globe__stage { position: relative; }
.global-globe__fallback { position: relative; }
.global-globe__fallback-actions { position: absolute; left: 1rem; right: 1rem; bottom: 1rem; z-index: 4; display: flex; align-items: center; justify-content: space-between; gap: 0.8rem; padding: 0.55rem 0.7rem; border: 1px solid rgba(135, 151, 168, 0.24); border-radius: var(--radius-sm); background: rgba(3, 11, 23, 0.85); color: var(--color-text-muted); font-family: var(--font-mono); font-size: var(--text-micro); }
.global-globe__fallback-actions button { padding: 0.36rem 0.55rem; border: 1px solid rgba(22, 216, 255, 0.32); border-radius: var(--radius-sm); background: rgba(22, 216, 255, 0.08); color: var(--color-cyan); cursor: pointer; font: inherit; font-size: var(--text-micro); }
.global-globe__footer { display: flex; flex-wrap: wrap; align-items: center; gap: 0.85rem; padding: 0.55rem 0.8rem; border-top: 1px solid rgba(125, 180, 224, 0.1); color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.58rem; }
.global-globe__footer span { display: inline-flex; align-items: center; gap: 0.35rem; }
.global-globe__legend-dot { width: 0.42rem; height: 0.42rem; display: inline-block; border-radius: 50%; }
.global-globe__legend-dot--particle { background: #65d9ff; box-shadow: 0 0 0.5rem rgba(101, 217, 255, 0.7); }
.global-globe__legend-dot--boundary { border: 1px solid #49c0ef; }
.global-globe__truth { margin-left: auto; color: var(--color-unknown); }
@media (max-width: 620px) { .global-globe__truth { width: 100%; margin-left: 0; } .global-globe__fallback-actions { align-items: flex-start; flex-direction: column; } }
</style>
