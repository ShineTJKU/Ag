<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import ConsoleLayout from '@/layouts/ConsoleLayout.vue'

const booting = ref(true)
const route = useRoute()

const layout = computed(() => route.meta.layout as string | undefined)

onMounted(() => {
  booting.value = false
})
</script>

<template>
  <div class="app-root">
    <div
      v-if="booting"
      class="boot-loading"
    >
      <div class="boot-spinner" />
      <span>AegisDrive</span>
    </div>
    <template v-else>
      <ConsoleLayout v-if="layout === 'console'">
        <RouterView />
      </ConsoleLayout>
      <RouterView v-else />
    </template>
  </div>
</template>

<style scoped lang="scss">
.app-root {
  width: 100%;
  height: 100%;
  background: #0B0F14;
  color: #CBD5E1;
}

.boot-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  gap: 16px;
  font-size: 14px;
  color: #64748B;
}

.boot-spinner {
  width: 32px;
  height: 32px;
  border: 2px solid rgba(74, 158, 255, 0.15);
  border-top-color: #4A9EFF;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin { to { transform: rotate(360deg); } }
</style>
