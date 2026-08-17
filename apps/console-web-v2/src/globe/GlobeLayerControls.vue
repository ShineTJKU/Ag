<script setup lang="ts">
import { GLOBE_LAYERS, type GlobeLayerKey, type GlobeLayerState } from './layers'

const model = defineModel<GlobeLayerState>({ required: true })

function toggle(key: GlobeLayerKey) {
  model.value = { ...model.value, [key]: !model.value[key] }
}
</script>

<template>
  <div class="globe-layer-controls" aria-label="Globe data layers">
    <span class="globe-layer-controls__label">Layers</span>
    <button
      v-for="layer in GLOBE_LAYERS"
      :key="layer.key"
      class="globe-layer-controls__button"
      :class="{ 'globe-layer-controls__button--active': model[layer.key] }"
      type="button"
      :aria-pressed="model[layer.key]"
      :aria-label="`${layer.label} layer${model[layer.key] ? ' enabled' : ' disabled'}`"
      @click="toggle(layer.key)"
    >
      <span class="globe-layer-controls__dot" :style="{ '--layer-color': layer.color }" aria-hidden="true" />
      <span>{{ layer.label }}</span>
      <small>{{ model[layer.key] ? 'ON' : 'OFF' }}</small>
    </button>
  </div>
</template>

<style scoped>
.globe-layer-controls { display: flex; flex-wrap: wrap; align-items: center; gap: 0.45rem; padding: 0.65rem 0.8rem; border-bottom: 1px solid rgba(125, 180, 224, 0.1); background: rgba(4, 13, 24, 0.62); }
.globe-layer-controls__label { margin-right: 0.3rem; color: var(--color-text-faint); font-size: var(--text-micro); font-weight: var(--weight-semibold); letter-spacing: 0.12em; text-transform: uppercase; }
.globe-layer-controls__button { display: inline-flex; align-items: center; gap: 0.38rem; min-height: 1.8rem; padding: 0.25rem 0.55rem; border: 1px solid rgba(125, 180, 224, 0.15); border-radius: 999px; background: rgba(7, 17, 30, 0.7); color: var(--color-text-muted); cursor: pointer; font: inherit; font-size: var(--text-micro); transition: border-color var(--motion-fast) var(--motion-ease), color var(--motion-fast) var(--motion-ease), background var(--motion-fast) var(--motion-ease); }
.globe-layer-controls__button:hover, .globe-layer-controls__button:focus-visible { border-color: var(--color-border-active); color: var(--color-text-secondary); outline: none; }
.globe-layer-controls__button--active { border-color: color-mix(in srgb, var(--layer-color, var(--color-cyan)) 68%, transparent); background: color-mix(in srgb, var(--layer-color, var(--color-cyan)) 10%, transparent); color: var(--color-text-secondary); }
.globe-layer-controls__dot { width: 0.45rem; height: 0.45rem; border-radius: 50%; background: var(--layer-color); box-shadow: 0 0 0.55rem color-mix(in srgb, var(--layer-color) 68%, transparent); }
.globe-layer-controls__button small { color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.55rem; }
</style>
