<script setup lang="ts">
import AppIcon from './AppIcon.vue'

withDefaults(defineProps<{ title?: string; description?: string }>(), { title: 'No data', description: 'Waiting for backend binding' })
</script>

<template>
  <div class="empty-state">
    <div class="empty-state__icon"><AppIcon name="dot" :size="18" /></div>
    <h3 class="empty-state__title">{{ title }}</h3>
    <p class="empty-state__description">{{ description }}</p>
  </div>
</template>

