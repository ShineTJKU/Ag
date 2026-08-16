<script setup lang="ts">
import GlobalGlobe from '@/globe/GlobalGlobe.vue'
import type { GlobeNode } from '@/globe/layers'

defineProps<{ nodes?: GlobeNode[] }>()
</script>

<template>
  <section class="app-card globe-card">
    <header class="app-card__header">
      <div>
        <h2 class="app-card__title">Global Situation View</h2>
        <span class="globe-card__meta">Geographic foundation · country boundaries · backend-bound node layers</span>
      </div>
      <span class="globe-card__status">LIVE GEOGRAPHY</span>
    </header>
    <GlobalGlobe :nodes="nodes" />
  </section>
</template>

<style scoped>
.globe-card { overflow: hidden; }
.globe-card .app-card__header { align-items: flex-start; }
.globe-card__meta { display: block; margin-top: 0.25rem; color: var(--color-text-faint); font-size: var(--text-micro); }
.globe-card__status { flex: 0 0 auto; padding: 0.25rem 0.45rem; border: 1px solid rgba(52, 211, 153, 0.26); border-radius: 999px; color: var(--color-success); font-family: var(--font-mono); font-size: 0.55rem; letter-spacing: 0.08em; }
@media (max-width: 620px) { .globe-card .app-card__header { gap: 0.6rem; } .globe-card__status { font-size: 0.5rem; } }
</style>
