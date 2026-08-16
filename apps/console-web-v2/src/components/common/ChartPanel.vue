<script setup lang="ts">
import AppIcon from './AppIcon.vue'

withDefaults(defineProps<{ title: string; metric?: string; description?: string }>(), { metric: '—', description: 'Waiting for backend binding' })
</script>

<template>
  <section class="app-card chart-panel-card">
    <header class="app-card__header">
      <h2 class="app-card__title">{{ title }}</h2>
      <span class="section-header__meta">M0 shell</span>
    </header>
    <div class="chart-panel">
      <span class="chart-panel__line" aria-hidden="true" />
      <div class="chart-panel__content">
        <div class="placeholder-copy">
          <AppIcon name="monitoring" :size="20" />
          <span class="placeholder-copy__title">{{ metric }}</span>
          <p class="placeholder-copy__description">{{ description }}</p>
        </div>
      </div>
    </div>
  </section>
</template>

