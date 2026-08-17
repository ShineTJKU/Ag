<script setup lang="ts">
withDefaults(defineProps<{ title: string; description?: string; open?: boolean }>(), { description: '', open: true })
</script>

<template>
  <aside v-if="open" class="app-card drawer-shell" aria-label="Detail panel">
    <header class="app-card__header">
      <div>
        <h2 class="app-card__title">{{ title }}</h2>
        <p v-if="description" class="drawer-shell__description">{{ description }}</p>
      </div>
      <button class="drawer-shell__close" type="button" aria-label="Close detail panel" disabled>×</button>
    </header>
    <div class="app-card__body"><slot /></div>
  </aside>
</template>

<style>
.drawer-shell { height: fit-content; }
.drawer-shell__description { margin: 0.32rem 0 0; color: var(--color-text-faint); font-size: var(--text-micro); }
.drawer-shell__close { color: var(--color-text-faint); background: transparent; font-size: 1.15rem; cursor: not-allowed; }
</style>

