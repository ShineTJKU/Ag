<script setup lang="ts">
defineProps<{ value: string | number }>()
</script>

<template><span class="metric-value">{{ value }}</span></template>

