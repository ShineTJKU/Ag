<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import StatusBadge from './StatusBadge.vue'
</script>

<template>
  <section class="app-card globe-card">
    <header class="app-card__header">
      <h2 class="app-card__title">Global Situation View</h2>
      <StatusBadge label="M1 planned" tone="info" />
    </header>
    <div class="globe-panel">
      <div class="globe-panel__content">
        <div class="placeholder-copy">
          <AppIcon name="globe" :size="27" />
          <span class="placeholder-copy__title">3D Globe available in M1</span>
          <p class="placeholder-copy__description">The dominant overview canvas is reserved without inventing global nodes or regions.</p>
          <span class="placeholder-copy__meta">Design placeholder · no backend data</span>
        </div>
      </div>
    </div>
  </section>
</template>

