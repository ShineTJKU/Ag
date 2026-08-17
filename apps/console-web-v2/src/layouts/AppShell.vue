<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { authSession } from '@/auth/session'
import Sidebar from './Sidebar.vue'
import Topbar from './Topbar.vue'
import ContentRegion from './ContentRegion.vue'
import SidebarLayout from './SidebarLayout.vue'

const storageKey = 'aegisdrive-v2.sidebar-collapsed'
const isCollapsed = ref(false)
const route = useRoute()

onMounted(() => {
  isCollapsed.value = window.localStorage.getItem(storageKey) === 'true'
})

watch(isCollapsed, (value) => {
  window.localStorage.setItem(storageKey, String(value))
})

watch(() => route.fullPath, () => authSession.clearPermissionDenied())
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
    <ContentRegion>
      <div v-if="authSession.permissionDenied" class="permission-banner" role="alert">
        <strong>Permission Denied</strong>
        <span>Your authenticated operator session is not authorized for this capability.</span>
        <button type="button" @click="authSession.clearPermissionDenied">Dismiss</button>
      </div>
      <RouterView />
    </ContentRegion>
  </SidebarLayout>
</template>

<style>
.permission-banner { display: flex; align-items: center; gap: 0.7rem; margin: 0 auto var(--space-4); padding: 0.75rem 0.9rem; color: var(--color-danger); background: var(--color-danger-soft); border: 1px solid rgba(255, 83, 100, 0.28); border-radius: var(--radius-md); font-size: var(--text-meta); }
.permission-banner strong { font-weight: var(--weight-semibold); }
.permission-banner span { color: var(--color-text-muted); }
.permission-banner button { margin-left: auto; color: var(--color-danger); background: transparent; font-size: var(--text-micro); cursor: pointer; }
@media (max-width: 640px) { .permission-banner { align-items: flex-start; flex-wrap: wrap; } .permission-banner button { margin-left: 0; } }
</style>
