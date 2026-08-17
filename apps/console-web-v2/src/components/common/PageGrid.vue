<script setup lang="ts">
withDefaults(defineProps<{ variant?: 'overview' | 'workspace' | 'two' | 'plain' }>(), { variant: 'plain' })
</script>

<template><div class="page-grid" :class="variant === 'plain' ? '' : `page-grid--${variant}`"><slot /></div></template>
