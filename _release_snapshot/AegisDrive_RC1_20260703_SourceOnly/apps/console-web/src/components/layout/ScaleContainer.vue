<template>
  <div
    ref="containerRef"
    class="scale-container"
  >
    <div
      class="scale-container__inner"
      :style="innerStyle"
    >
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { LAYOUT_CONFIG } from '@/config/app.config'

const containerRef = ref<HTMLElement | null>(null)
const scale = ref(1)
const offsetX = ref(0)
const offsetY = ref(0)

const innerStyle = computed(() => ({
  transform: `translate(${offsetX.value}px, ${offsetY.value}px) scale(${scale.value})`,
  transformOrigin: 'top left',
  width: `${LAYOUT_CONFIG.baseWidth}px`,
  height: `${LAYOUT_CONFIG.baseHeight}px`
}))

function updateScale() {
  if (!containerRef.value) return
  const { width, height } = containerRef.value.getBoundingClientRect()
  const scaleX = width / LAYOUT_CONFIG.baseWidth
  const scaleY = height / LAYOUT_CONFIG.baseHeight
  scale.value = Math.min(scaleX, scaleY)
  // 居中
  offsetX.value = (width - LAYOUT_CONFIG.baseWidth * scale.value) / 2
  offsetY.value = (height - LAYOUT_CONFIG.baseHeight * scale.value) / 2
}

let observer: ResizeObserver | null = null
let timer: ReturnType<typeof setTimeout> | null = null

onMounted(() => {
  if (!containerRef.value) return
  observer = new ResizeObserver(() => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(updateScale, LAYOUT_CONFIG.resizeDebounce)
  })
  observer.observe(containerRef.value)
  updateScale()
})

onBeforeUnmount(() => {
  if (timer) clearTimeout(timer)
  observer?.disconnect()
  observer = null
})
</script>

<style lang="scss" scoped>
.scale-container {
  width: 100%;
  height: 100%;
  overflow: hidden;
  position: relative;

  &__inner {
    position: absolute;
    top: 0;
    left: 0;
  }
}
</style>
