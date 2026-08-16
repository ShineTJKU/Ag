<script setup lang="ts">
import AppShell from './layouts/AppShell.vue'
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<template>
  <AppShell v-if="route.meta.requiresAuth" />
  <RouterView v-else />
</template>
