<script setup lang="ts">
import type { CountryFeature } from './geography'

defineProps<{ country: CountryFeature | null }>()
const emit = defineEmits<{ focus: []; clear: [] }>()
</script>

<template>
  <aside class="country-detail" aria-label="Selected country details">
    <div class="country-detail__eyebrow">Country drilldown</div>
    <template v-if="country">
      <div class="country-detail__heading">
        <div>
          <h3>{{ country.properties.name }}</h3>
          <span class="country-detail__id">World Atlas · ISO numeric {{ country.properties.numericId }}</span>
        </div>
        <button class="country-detail__clear" type="button" aria-label="Clear selected country" @click="emit('clear')">×</button>
      </div>
      <div class="country-detail__facts">
        <div><span>Region</span><strong>NOT_AVAILABLE</strong></div>
        <div><span>Server nodes</span><strong>NOT_AVAILABLE</strong></div>
        <div><span>Live status</span><strong>NOT_AVAILABLE</strong></div>
      </div>
      <button class="country-detail__focus" type="button" @click="emit('focus')">Focus country</button>
    </template>
    <p v-else class="country-detail__empty">Click a country boundary to inspect its geography. Business fields remain unavailable until an authorized location binding exists.</p>
  </aside>
</template>

<style scoped>
.country-detail { position: absolute; right: 0.8rem; bottom: 0.8rem; z-index: 3; width: min(18rem, calc(100% - 1.6rem)); padding: 0.8rem; border: 1px solid rgba(22, 216, 255, 0.22); border-radius: var(--radius-md); background: rgba(3, 11, 23, 0.9); box-shadow: 0 0.8rem 2.5rem rgba(0, 0, 0, 0.28); backdrop-filter: blur(10px); }
.country-detail__eyebrow { color: var(--color-cyan); font-family: var(--font-mono); font-size: 0.58rem; letter-spacing: 0.12em; text-transform: uppercase; }
.country-detail__heading { display: flex; justify-content: space-between; gap: 0.8rem; margin-top: 0.45rem; }
.country-detail h3 { margin: 0; color: var(--color-text); font-size: 0.88rem; }
.country-detail__id { display: block; margin-top: 0.18rem; color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.58rem; }
.country-detail__clear { width: 1.45rem; height: 1.45rem; border: 0; background: transparent; color: var(--color-text-muted); cursor: pointer; font-size: 1.1rem; }
.country-detail__facts { display: grid; gap: 0.35rem; margin-top: 0.75rem; }
.country-detail__facts div { display: flex; justify-content: space-between; gap: 0.8rem; color: var(--color-text-muted); font-size: var(--text-micro); }
.country-detail__facts strong { color: var(--color-unknown); font-family: var(--font-mono); font-size: 0.57rem; font-weight: var(--weight-medium); }
.country-detail__focus { width: 100%; margin-top: 0.7rem; padding: 0.42rem 0.6rem; border: 1px solid rgba(22, 216, 255, 0.3); border-radius: var(--radius-sm); background: rgba(22, 216, 255, 0.08); color: var(--color-cyan); cursor: pointer; font: inherit; font-size: var(--text-micro); }
.country-detail__empty { margin: 0.5rem 0 0; color: var(--color-text-muted); font-size: var(--text-meta); line-height: 1.45; }
</style>
