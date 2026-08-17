<script setup lang="ts">
import PageHeader from './PageHeader.vue'

defineProps<{ title: string; subtitle: string }>()
</script>

<template>
  <div class="page-shell">
    <PageHeader :title="title" :subtitle="subtitle">
      <template #actions><slot name="actions" /></template>
    </PageHeader>
    <slot />
  </div>
</template>
