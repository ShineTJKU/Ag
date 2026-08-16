<script setup lang="ts">
withDefaults(defineProps<{ variant?: 'kpis' | 'plain' }>(), { variant: 'plain' })
</script>

<template><div class="panel-grid" :class="variant === 'plain' ? '' : `panel-grid--${variant}`"><slot /></div></template>
