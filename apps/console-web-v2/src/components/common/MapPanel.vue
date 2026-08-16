<script setup lang="ts">
import AppIcon from './AppIcon.vue'

withDefaults(defineProps<{ title: string; description?: string; label?: string }>(), { description: 'Waiting for backend binding', label: 'MAP PLACEHOLDER' })
</script>

<template>
  <section class="app-card map-panel-card">
    <header class="app-card__header">
      <h2 class="app-card__title">{{ title }}</h2>
      <span class="section-header__meta">{{ label }}</span>
    </header>
    <div class="map-panel">
      <div class="dot-grid" aria-hidden="true"><span v-for="index in 36" :key="index" /></div>
      <div class="map-panel__content">
        <div class="placeholder-copy">
          <AppIcon name="globe" :size="20" />
          <span class="placeholder-copy__title">Design structure only</span>
          <p class="placeholder-copy__description">{{ description }}</p>
        </div>
      </div>
    </div>
  </section>
</template>

