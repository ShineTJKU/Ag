<script setup lang="ts">
defineProps<{ title: string; meta?: string }>()
</script>

<template>
  <div class="section-header">
    <h2 class="section-header__title">{{ title }}</h2>
    <span v-if="meta" class="section-header__meta">{{ meta }}</span>
  </div>
</template>

