<script setup lang="ts">
import AppIcon from './AppIcon.vue'

withDefaults(defineProps<{ kind?: 'info' | 'warning' | 'danger'; title: string; description: string; icon?: string }>(), { kind: 'info', icon: 'dot' })
</script>

<template>
  <div class="state-block" :class="`state-block--${kind}`">
    <div class="state-block__icon"><AppIcon :name="icon" :size="18" /></div>
    <h3 class="state-block__title">{{ title }}</h3>
    <p class="state-block__description">{{ description }}</p>
  </div>
</template>

