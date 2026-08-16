<script setup lang="ts">
import type { StatusTone } from '@/semantics/truth'

withDefaults(defineProps<{ label: string; tone?: StatusTone; dot?: boolean }>(), { tone: 'unknown', dot: true })
</script>

<template>
  <span class="status-badge" :class="`status-badge--${tone}`">
    <span v-if="dot" class="status-badge__dot" aria-hidden="true" />
    <span>{{ label }}</span>
  </span>
</template>

