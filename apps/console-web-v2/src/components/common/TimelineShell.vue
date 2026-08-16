<script setup lang="ts">
defineProps<{ labels?: string[] }>()
</script>

<template>
  <div class="timeline-shell">
    <div v-for="(label, index) in labels ?? ['Window 01', 'Window 02', 'Window 03', 'Window 04']" :key="label" class="timeline-shell__row">
      <span class="timeline-shell__label">{{ label }}</span>
      <span class="timeline-shell__track" :style="{ opacity: String(0.45 + index * 0.1) }" />
    </div>
  </div>
</template>

