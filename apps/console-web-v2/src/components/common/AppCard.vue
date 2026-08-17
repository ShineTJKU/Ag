<script setup lang="ts">
withDefaults(defineProps<{ title?: string; meta?: string; variant?: 'standard' | 'flat' | 'critical' }>(), { variant: 'standard' })
</script>

<template>
  <section class="app-card" :class="`app-card--${variant}`">
    <header v-if="title || $slots.header" class="app-card__header">
      <slot name="header">
        <h2 class="app-card__title">{{ title }}</h2>
        <span v-if="meta" class="section-header__meta">{{ meta }}</span>
      </slot>
    </header>
    <div class="app-card__body" :class="{ 'app-card__body--flush': $slots.flush }">
      <slot />
    </div>
  </section>
</template>

