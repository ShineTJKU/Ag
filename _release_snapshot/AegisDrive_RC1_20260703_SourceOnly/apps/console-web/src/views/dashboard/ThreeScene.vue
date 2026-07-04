<template>
  <div
    ref="containerRef"
    class="three-scene"
  >
    <canvas
      ref="canvasRef"
      class="three-scene__canvas"
    />

    <!-- 空间详情面板替代模态弹窗（由 ImmersiveLayout 管理） -->
    <!-- 加载状态 -->
    <div
      v-if="sceneStore.isBootLoading || !isReady"
      class="three-scene__loading"
    >
      <div class="loading-ring" />
      <span class="loading-text">{{ loadingText }}</span>
      <div class="loading-progress">
        <span :style="{ width: `${sceneStore.bootProgress}%` }" />
      </div>
      <button
        v-if="error"
        class="loading-error-toggle"
        @click="showErrorDetail = !showErrorDetail"
      >
        {{ showErrorDetail ? '收起' : '详情' }}
      </button>
      <pre
        v-if="error && showErrorDetail"
        class="loading-error-detail"
      >{{ error.stack || error.message }}</pre>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onBeforeUnmount } from 'vue'
import { computed } from 'vue'
import * as THREE from 'three'
import { useDigitalTwin } from '@/composables/useDigitalTwin'
import { useSceneStore } from '@/stores/scene.store'
import { getComponentConfig } from '@/three/config/components.config'
// import ComponentDetailDialog from '@/components/three/ComponentDetailDialog.vue'
import { logger } from '@/utils/logger'

const canvasRef = ref<HTMLCanvasElement | null>(null)
const containerRef = ref<HTMLElement | null>(null)
const showErrorDetail = ref(false)
const sceneStore = useSceneStore()
const { engine, isReady, error } = useDigitalTwin(canvasRef, containerRef)

const loadingText = computed(() => {
  if (error.value) return error.value.message || '初始化失败'
  const stageText: Record<string, string> = {
    scan: '数字扫描中',
    aggregate: '粒子聚合中',
    appear: '车型模型显现',
    logo: '进入 OTA 运维中心',
    done: '加载完成'
  }
  return `${stageText[sceneStore.bootStage] ?? '初始化中'} ${sceneStore.bootProgress}%`
})

// 监听部件状态 → 数据映射到 3D 热点和流光
watch(
  () => sceneStore.componentStates,
  (states) => {
    if (!engine.value || !isReady.value) return
    engine.value.getDataMapper().mapComponentStates(states)
  },
  { deep: true }
)

// 监听 OTA 升级流 → 数据映射到粒子、路径和进度环
watch(
  () => sceneStore.upgradeFlows,
  (flows) => {
    if (!engine.value || !isReady.value) return
    engine.value.getDataMapper().mapUpgradeFlows(flows)
  },
  { deep: true }
)

// 监听选中部件 → 飞向部件特写
watch(
  () => sceneStore.selectedComponentType,
  (type) => {
    if (!engine.value || !isReady.value) return
    if (!type) return
    const config = getComponentConfig(type)
    if (!config) return
    const position = new THREE.Vector3(...config.position)
    engine.value.getCameraManager().flyToComponent(position)
    logger.debug('ThreeScene', `flyToComponent: ${type}`)
  }
)

onBeforeUnmount(() => {
  sceneStore.selectComponent(null)
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.three-scene {
  position: absolute;
  inset: 0;
  background: $bg-dark;
  overflow: hidden;

  &__canvas {
    display: block;
    width: 100%;
    height: 100%;
  }

  &__loading {
    @include absolute-center;
    @include flex(column, center, center);
    gap: $spacing-md;
    z-index: $z-panel;
    pointer-events: none;
  }
}

.loading-ring {
  width: 48px;
  height: 48px;
  border: 2px solid rgba(74, 158, 255, 0.15);
  border-top-color: $color-primary;
  border-right-color: $color-primary;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  box-shadow: $shadow-glow;
}

.loading-text {
  font-size: $font-size-sm;
  color: $text-tertiary;
  letter-spacing: 2px;
}

.loading-progress {
  width: 220px;
  height: 3px;
  overflow: hidden;
  background: rgba(74, 158, 255, 0.12);
  border-radius: 999px;
  box-shadow: inset 0 0 12px rgba(74, 158, 255, 0.2);

  span {
    display: block;
    height: 100%;
    background: linear-gradient(90deg, #4a9eff, #f59e0b);
    border-radius: inherit;
    transition: width 0.28s ease;
    box-shadow: 0 0 12px rgba(74, 158, 255, 0.8);
  }
}

.loading-error-toggle {
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.15);
  color: $text-secondary;
  font-size: $font-size-xs;
  padding: 4px 12px;
  border-radius: $radius-sm;
  cursor: pointer;
  pointer-events: auto;
  transition: background 0.2s;

  &:hover {
    background: rgba(255, 255, 255, 0.15);
  }
}

.loading-error-detail {
  max-width: 90vw;
  max-height: 200px;
  overflow: auto;
  font-size: 11px;
  color: $text-tertiary;
  background: rgba(0, 0, 0, 0.4);
  border: 1px solid rgba(255, 0, 0, 0.15);
  border-radius: $radius-sm;
  padding: $spacing-sm;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
