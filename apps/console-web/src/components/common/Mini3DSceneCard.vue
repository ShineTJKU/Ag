<template>
  <div
    class="mini-3d-scene"
    :class="[`mini-3d-scene--${size}`, { 'is-interactive': interactive }]"
  >
    <div
      ref="canvasEl"
      class="mini-3d-scene__canvas"
    />

    <!-- Top-left status badge -->
    <div
      v-if="status"
      class="mini-3d-scene__status"
    >
      <span
        class="mini-3d-scene__status-dot"
        :class="`is-${status}`"
      />
      <span class="mini-3d-scene__status-text">{{ statusText || status }}</span>
    </div>

    <!-- Top-right expand button -->
    <button
      v-if="interactive"
      class="mini-3d-scene__expand"
      aria-label="展开至主舞台"
      @click.stop="onExpand"
    >
      <svg
        viewBox="0 0 16 16"
        width="14"
        height="14"
        fill="none"
        stroke="currentColor"
        stroke-width="1.6"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <path d="M3 8V5a2 2 0 0 1 2-2h3M13 8V5a2 2 0 0 0-2-2H8M3 8v3a2 2 0 0 0 2 2h3M13 8v3a2 2 0 0 1-2 2H8" />
      </svg>
    </button>

    <!-- Bottom caption strip -->
    <div
      v-if="caption"
      class="mini-3d-scene__caption"
    >
      <span
        class="mini-3d-scene__caption-bar"
        :class="`is-${status || 'idle'}`"
      />
      <span class="mini-3d-scene__caption-text">{{ caption }}</span>
    </div>

    <!-- Loading overlay -->
    <div
      v-if="loading"
      class="mini-3d-scene__loading"
    >
      <span class="mini-3d-scene__spinner" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import * as THREE from 'three'

const props = withDefaults(
  defineProps<{
    /** 缩略尺寸: sm=240x160 / md=320x200 */
    size?: 'sm' | 'md'
    /** 状态点 tone: idle / running / success / warning / danger */
    status?: 'idle' | 'running' | 'success' | 'warning' | 'danger'
    statusText?: string
    /** 底部说明文字 */
    caption?: string
    /** 是否可点击展开 */
    interactive?: boolean
    /** 跳转时携带的 query: { demoMode, phase } */
    expandQuery?: Record<string, string>
    loading?: boolean
  }>(),
  { size: 'md', interactive: true, loading: false },
)

const emit = defineEmits<{
  (e: 'expand', query?: Record<string, string>): void
}>()

const canvasEl = ref<HTMLDivElement | null>(null)

// Three.js 句柄
let scene: THREE.Scene
let camera: THREE.PerspectiveCamera
let renderer: THREE.WebGLRenderer
let frameId: number
let cleanupFns: Array<() => void> = []

// 状态色映射（节点 + 连线 + 网格统一驱动）
const COLOR_MAP: Record<string, number> = {
  idle: 0x64748b,     // slate
  running: 0x4a9eff,  // primary blue
  success: 0x22c55e,  // green
  warning: 0xf59e0b,  // amber
  danger: 0xef4444,   // red
}

const init = () => {
  if (!canvasEl.value) return
  const el = canvasEl.value
  const { clientWidth: w, clientHeight: h } = el

  scene = new THREE.Scene()
  camera = new THREE.PerspectiveCamera(45, w / h, 0.1, 100)
  camera.position.set(0, 3.5, 9)
  camera.lookAt(0, 0, 0)

  renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true })
  renderer.setSize(w, h)
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
  renderer.setClearColor(0x0b0f14, 1)
  el.appendChild(renderer.domElement)

  // 暗环境光照
  scene.add(new THREE.AmbientLight(0x223344, 0.6))
  const dir = new THREE.DirectionalLight(0x4a9eff, 0.4)
  dir.position.set(5, 10, 5)
  scene.add(dir)

  // 链式节点：A → B → C（语义：上链/锚定/审计）
  const baseColor = COLOR_MAP[props.status || 'idle']
  const nodeGeo = new THREE.IcosahedronGeometry(0.42, 0)
  const nodeMat = new THREE.MeshStandardMaterial({
    color: baseColor,
    emissive: baseColor,
    emissiveIntensity: 0.4,
    metalness: 0.6,
    roughness: 0.3,
  })

  // 三节点链（横排）
  const positions: [number, number, number][] = [
    [-2.4, 0.6, 0],
    [0, 0.4, 0],
    [2.4, 0.6, 0],
  ]
  const nodes = positions.map((p) => {
    const m = new THREE.Mesh(nodeGeo, nodeMat)
    m.position.set(...p)
    scene.add(m)
    return m
  })

  // 链式连线（仅 A→B→C，不做全连接）
  const lineMat = new THREE.LineBasicMaterial({
    color: baseColor,
    transparent: true,
    opacity: 0.5,
  })
  for (let i = 0; i < positions.length - 1; i++) {
    const geo = new THREE.BufferGeometry().setFromPoints([
      new THREE.Vector3(...positions[i]),
      new THREE.Vector3(...positions[i + 1]),
    ])
    const line = new THREE.Line(geo, lineMat)
    scene.add(line)
  }

  // 方向粒子流（沿链移动的小亮点）
  const particleCount = 12
  const particleData: Array<{ mesh: THREE.Mesh; t: number; speed: number }> = []
  const particleGeo = new THREE.SphereGeometry(0.06, 8, 8)
  const particleMat = new THREE.MeshBasicMaterial({ color: baseColor })
  for (let i = 0; i < particleCount; i++) {
    const pm = new THREE.Mesh(particleGeo, particleMat)
    scene.add(pm)
    particleData.push({ mesh: pm, t: Math.random(), speed: 0.4 + Math.random() * 0.3 })
  }

  // 地面网格（淡）
  const grid = new THREE.GridHelper(20, 20, baseColor, 0x1a2230)
  ;(grid.material as THREE.Material & { opacity: number; transparent: boolean }).opacity = 0.18
  ;(grid.material as THREE.Material & { opacity: number; transparent: boolean }).transparent = true
  grid.position.y = -1
  scene.add(grid)

  // 动画循环
  const clock = new THREE.Clock()
  const animate = () => {
    frameId = requestAnimationFrame(animate)
    const t = clock.getElapsedTime()

    // 节点浮动
    nodes.forEach((n, i) => {
      n.position.y = positions[i][1] + Math.sin(t * 1.2 + i) * 0.12
    })

    // 粒子沿链移动：A→B→C 两段
    particleData.forEach((p) => {
      p.t = (p.t + p.speed * 0.01) % 1
      const seg = p.t * (positions.length - 1)
      const i = Math.floor(seg)
      const frac = seg - i
      if (i < positions.length - 1) {
        const a = positions[i]
        const b = positions[i + 1]
        const ay = a[1] + Math.sin(t * 1.2 + i) * 0.12
        const by = b[1] + Math.sin(t * 1.2 + i + 1) * 0.12
        p.mesh.position.set(a[0] + (b[0] - a[0]) * frac, ay + (by - ay) * frac, a[2])
        p.mesh.position.y += 0.15
      }
    })

    renderer.render(scene, camera)
  }
  animate()

  // ResizeObserver
  const ro = new ResizeObserver(() => {
    if (!canvasEl.value) return
    const w2 = canvasEl.value.clientWidth
    const h2 = canvasEl.value.clientHeight
    if (w2 === 0 || h2 === 0) return
    camera.aspect = w2 / h2
    camera.updateProjectionMatrix()
    renderer.setSize(w2, h2)
  })
  ro.observe(el)
  cleanupFns.push(() => ro.disconnect())
}

const dispose = () => {
  cancelAnimationFrame(frameId)
  cleanupFns.forEach((fn) => fn())
  cleanupFns = []
  renderer?.dispose()
  renderer?.domElement?.parentNode?.removeChild(renderer.domElement)
}

onMounted(() => init())
onUnmounted(() => dispose())

watch(
  () => props.status,
  (val) => {
    if (!scene || !val) return
    const hex = COLOR_MAP[val] ?? 0x4a9eff
    // 全局同步：节点 + 连线 + 粒子 + 网格主色
    scene.traverse((obj) => {
      if ((obj as THREE.Mesh).isMesh) {
        const mesh = obj as THREE.Mesh
        // 节点
        if (mesh.geometry instanceof THREE.IcosahedronGeometry) {
          const mat = mesh.material as THREE.MeshStandardMaterial
          mat.color.setHex(hex)
          mat.emissive.setHex(hex)
        }
        // 粒子
        if (mesh.geometry instanceof THREE.SphereGeometry && mesh.geometry.parameters.radius === 0.06) {
          const mat = mesh.material as THREE.MeshBasicMaterial
          mat.color.setHex(hex)
        }
      }
      if (obj instanceof THREE.Line || obj instanceof THREE.GridHelper) {
        const mat = (obj as THREE.Line).material as THREE.LineBasicMaterial | THREE.Material
        if ('color' in mat) {
          ;(mat as THREE.LineBasicMaterial).color.setHex(hex)
        }
      }
    })
  },
)

const onExpand = () => {
  emit('expand', props.expandQuery)
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.mini-3d-scene {
  position: relative;
  display: block;
  width: 100%;
  border-radius: $radius-md;
  overflow: hidden;
  background: $bg-base;
  border: 1px solid $border-color;
  isolation: isolate;

  &--sm {
    aspect-ratio: 240 / 160;
  }

  &--md {
    aspect-ratio: 320 / 200;
  }

  &.is-interactive {
    cursor: pointer;
    transition: border-color $transition-fast, transform $transition-fast;

    &:hover {
      border-color: $border-color-active;
      transform: translateY(-1px);
    }
  }

  &__canvas {
    position: absolute;
    inset: 0;
    z-index: 0;
  }

  &__status {
    @include flex(row, flex-start, center);
    gap: 6px;
    position: absolute;
    top: 10px;
    left: 10px;
    z-index: 2;
    padding: 3px 8px 3px 7px;
    background: rgba(11, 15, 20, 0.65);
    -webkit-backdrop-filter: blur(8px);
    backdrop-filter: blur(8px);
    border: 1px solid rgba(148, 163, 184, 0.18);
    border-radius: $radius-full;
    font-size: 11px;
    font-weight: 500;
    color: $text-secondary;
    line-height: 1;
  }

  &__status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    flex-shrink: 0;

    &.is-idle {
      background: $text-muted;
    }
    &.is-running {
      background: $color-primary;
      box-shadow: 0 0 0 2px rgba(74, 158, 255, 0.18);
      animation: pulse-ring 1.6s ease-in-out infinite;
    }
    &.is-success {
      background: $color-success;
    }
    &.is-warning {
      background: $color-warning;
    }
    &.is-danger {
      background: $color-danger;
    }
  }

  &__status-text {
    color: $text-secondary;
    letter-spacing: 0.02em;
  }

  &__expand {
    @include flex-center;
    position: absolute;
    top: 10px;
    right: 10px;
    z-index: 2;
    width: 24px;
    height: 24px;
    background: rgba(11, 15, 20, 0.65);
    -webkit-backdrop-filter: blur(8px);
    backdrop-filter: blur(8px);
    border: 1px solid rgba(148, 163, 184, 0.18);
    border-radius: $radius-sm;
    color: $text-tertiary;
    cursor: pointer;
    transition: all $transition-fast;

    &:hover {
      color: $color-primary;
      border-color: $border-color-active;
    }
  }

  &__caption {
    @include flex(row, flex-start, center);
    gap: 8px;
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    z-index: 2;
    padding: 9px 12px;
    background: linear-gradient(to top, rgba(11, 15, 20, 0.94) 0%, rgba(11, 15, 20, 0.0) 100%);
  }

  &__caption-bar {
    width: 3px;
    height: 12px;
    border-radius: 2px;
    flex-shrink: 0;
    background: $text-muted;

    &.is-running {
      background: $color-primary;
      box-shadow: 0 0 6px rgba(74, 158, 255, 0.6);
    }
    &.is-success {
      background: $color-success;
    }
    &.is-warning {
      background: $color-warning;
    }
    &.is-danger {
      background: $color-danger;
    }
  }

  &__caption-text {
    font-size: 12px;
    font-weight: 600;
    color: $text-primary;
    line-height: 1.2;
    letter-spacing: 0.01em;
    @include text-ellipsis(1);
  }

  &__loading {
    @include flex-center;
    position: absolute;
    inset: 0;
    z-index: 3;
    background: rgba(11, 15, 20, 0.7);
    -webkit-backdrop-filter: blur(4px);
    backdrop-filter: blur(4px);
  }

  &__spinner {
    width: 18px;
    height: 18px;
    border: 2px solid $border-color;
    border-top-color: $color-primary;
    border-radius: 50%;
    animation: mini-spin 0.8s linear infinite;
  }
}

@keyframes pulse-ring {
  0%,
  100% {
    box-shadow: 0 0 0 2px rgba(74, 158, 255, 0.18);
  }
  50% {
    box-shadow: 0 0 0 5px rgba(74, 158, 255, 0.05);
  }
}

@keyframes mini-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
