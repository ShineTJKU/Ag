<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import Sidebar from './Sidebar.vue'
import Topbar from './Topbar.vue'
import ContentRegion from './ContentRegion.vue'
import SidebarLayout from './SidebarLayout.vue'

const storageKey = 'aegisdrive-v2.sidebar-collapsed'
const isCollapsed = ref(false)

onMounted(() => {
  isCollapsed.value = window.localStorage.getItem(storageKey) === 'true'
})

watch(isCollapsed, (value) => {
  window.localStorage.setItem(storageKey, String(value))
})
</script>

<template>
  <SidebarLayout :class="{ 'is-collapsed': isCollapsed }">
    <template #sidebar>
      <Sidebar
        :collapsed="isCollapsed"
        @toggle="isCollapsed = !isCollapsed"
      />
    </template>
    <template #topbar><Topbar /></template>
    <ContentRegion><RouterView /></ContentRegion>
  </SidebarLayout>
</template>
