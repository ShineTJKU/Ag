<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'
import type ThreeGlobe from 'three-globe'
import type { CountryFeature } from './geography'
import type { GlobeLayerState, GlobeNode } from './layers'
import { GLOBE_STATUS_COLORS } from './layers'

const props = defineProps<{
  countries: CountryFeature[]
  particles: { lat: number; lng: number }[]
  nodes: GlobeNode[]
  layers: GlobeLayerState
  selectedCountryId: string | null
}>()

const emit = defineEmits<{
  countrySelected: [country: CountryFeature]
  fallbackChange: [payload: { active: boolean; reason: string }]
}>()

const canvas = ref<HTMLCanvasElement | null>(null)
const isReady = ref(false)
const fps = ref<number | null>(null)
const frameSamples = ref(0)
const particleCount = props.particles.length

let scene: THREE.Scene | null = null
let camera: THREE.PerspectiveCamera | null = null
let renderer: THREE.WebGLRenderer | null = null
let controls: OrbitControls | null = null
let globe: ThreeGlobe | null = null
let resizeObserver: ResizeObserver | null = null
let animationHandle: ((time: number) => void) | null = null
let visibilityListener: (() => void) | null = null
let contextLostListener: ((event: Event) => void) | null = null
let pointerDown: { x: number; y: number } | null = null
let frameWindowStart = 0
let frameWindowCount = 0
let lastFrameAt = 0

const radius = 100

function polarToCartesian(lat: number, lng: number, altitude = 0) {
  const phi = (90 - lat) * (Math.PI / 180)
  const theta = (lng + 180) * (Math.PI / 180)
  const r = radius * (1 + altitude)
  return new THREE.Vector3(-r * Math.sin(phi) * Math.cos(theta), r * Math.cos(phi), r * Math.sin(phi) * Math.sin(theta))
}

function updateSize() {
  if (!canvas.value || !camera || !renderer) return
  const parent = canvas.value.parentElement
  if (!parent) return
  const width = Math.max(parent.clientWidth, 1)
  const height = Math.max(parent.clientHeight, 1)
  camera.aspect = width / height
  camera.updateProjectionMatrix()
  renderer.setSize(width, height, false)
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.75))
}

function disposeObject(object: THREE.Object3D) {
  object.traverse((child) => {
    const mesh = child as THREE.Mesh
    if (mesh.geometry) mesh.geometry.dispose()
    const material = mesh.material
    if (Array.isArray(material)) material.forEach((item) => item.dispose())
    else if (material) material.dispose()
  })
}

function cleanupEngine() {
  if (renderer) renderer.setAnimationLoop(null)
  if (visibilityListener) document.removeEventListener('visibilitychange', visibilityListener)
  if (contextLostListener && canvas.value) canvas.value.removeEventListener('webglcontextlost', contextLostListener)
  if (canvas.value) {
    canvas.value.removeEventListener('pointerdown', handlePointerDown)
    canvas.value.removeEventListener('pointerup', handlePointerUp)
  }
  resizeObserver?.disconnect()
  resizeObserver = null
  controls?.dispose()
  controls = null
  if (globe && scene) {
    scene.remove(globe)
    disposeObject(globe)
  }
  globe = null
  if (renderer) {
    renderer.dispose()
    renderer = null
  }
  scene = null
  camera = null
  isReady.value = false
}

function showFallback(reason: string) {
  cleanupEngine()
  emit('fallbackChange', { active: true, reason })
}

function selectedPolygonColor(country: CountryFeature) {
  return country.id === props.selectedCountryId ? '#168aae' : '#082541'
}

function updateLayers() {
  if (!globe) return
  const activeNodes = props.nodes.filter((node) => props.layers[node.kind] && node.lat !== null && node.lng !== null)
  globe
    .polygonsData(props.countries)
    .polygonGeoJsonGeometry((country) => (country as CountryFeature).geometry as never)
    .polygonCapColor((country) => selectedPolygonColor(country as CountryFeature))
    .polygonSideColor(() => 'rgba(2, 10, 20, 0.36)')
    .polygonStrokeColor((country) => (country as CountryFeature).id === props.selectedCountryId ? '#34d399' : 'rgba(73, 192, 239, 0.58)')
    .polygonAltitude((country) => (country as CountryFeature).id === props.selectedCountryId ? 0.018 : 0.006)
    .pointsData(activeNodes)
    .pointLat((node) => (node as GlobeNode).lat ?? 0)
    .pointLng((node) => (node as GlobeNode).lng ?? 0)
    .pointColor((node) => GLOBE_STATUS_COLORS[(node as GlobeNode).status])
    .pointAltitude(() => 0.025)
    .pointRadius(() => 0.55)
    .pointsMerge(true)
    .pointsTransitionDuration(0)
}

function findCountryFromIntersection(intersections: THREE.Intersection[]) {
  for (const intersection of intersections) {
    let object: THREE.Object3D | null = intersection.object
    while (object) {
      const candidate = object as THREE.Object3D & { __globeObjType?: string; __data?: { data?: CountryFeature } }
      if (candidate.__globeObjType === 'polygon' && candidate.__data?.data) return candidate.__data.data
      object = object.parent
    }
  }
  return null
}

function handlePointerDown(event: PointerEvent) {
  pointerDown = { x: event.clientX, y: event.clientY }
}

function handlePointerUp(event: PointerEvent) {
  if (!pointerDown || !canvas.value || !camera || !scene) return
  const distance = Math.hypot(event.clientX - pointerDown.x, event.clientY - pointerDown.y)
  const start = pointerDown
  pointerDown = null
  if (distance > 5 || !globe) return
  const rect = canvas.value.getBoundingClientRect()
  const mouse = new THREE.Vector2(((event.clientX - rect.left) / rect.width) * 2 - 1, -((event.clientY - rect.top) / rect.height) * 2 + 1)
  const raycaster = new THREE.Raycaster()
  raycaster.setFromCamera(mouse, camera)
  const country = findCountryFromIntersection(raycaster.intersectObject(globe, true))
  if (country) emit('countrySelected', country)
  void start
}

function resetView() {
  if (!camera || !controls) return
  camera.position.set(0, 0, 265)
  controls.target.set(0, 0, 0)
  controls.update()
}

function zoomIn() {
  if (!camera || !controls) return
  camera.position.multiplyScalar(0.82)
  camera.position.clampLength(controls.minDistance, controls.maxDistance)
  controls.update()
}

function zoomOut() {
  if (!camera || !controls) return
  camera.position.multiplyScalar(1.22)
  camera.position.clampLength(controls.minDistance, controls.maxDistance)
  controls.update()
}

function focusCountry(country: CountryFeature) {
  if (!camera || !controls) return
  const point = polarToCartesian(country.centroid[1], country.centroid[0]).normalize()
  camera.position.copy(point.multiplyScalar(218))
  controls.target.set(0, 0, 0)
  controls.update()
}

async function initEngine() {
  if (!canvas.value) return
  if (import.meta.env.DEV && new URLSearchParams(window.location.search).get('forceFallback') === '1') {
    showFallback('forced QA fallback')
    return
  }
  if (!window.WebGLRenderingContext) {
    showFallback('WebGL2 is unavailable in this browser')
    return
  }

  try {
    const { default: ThreeGlobe } = await import('three-globe')
    scene = new THREE.Scene()
    camera = new THREE.PerspectiveCamera(32, 1, 0.1, 1000)
    camera.position.set(0, 0, 265)
    renderer = new THREE.WebGLRenderer({ canvas: canvas.value, alpha: true, antialias: true, powerPreference: 'high-performance' })
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.75))
    renderer.setClearColor(0x020913, 0)

    controls = new OrbitControls(camera, canvas.value)
    controls.enablePan = false
    controls.enableDamping = true
    controls.dampingFactor = 0.075
    controls.minDistance = 125
    controls.maxDistance = 360
    controls.rotateSpeed = 0.52

    globe = new ThreeGlobe()
      .globeMaterial(new THREE.MeshPhongMaterial({ color: '#061a31', emissive: '#03101e', emissiveIntensity: 0.9, shininess: 8, transparent: true, opacity: 0.82 }))
      .showAtmosphere(true)
      .atmosphereColor('#168eff')
      .atmosphereAltitude(0.18)
      .particlesData([{ points: props.particles }])
      .particlesList('points')
      .particleLat((point) => (point as { lat: number }).lat)
      .particleLng((point) => (point as { lng: number }).lng)
      .particleAltitude(() => 0.012)
      .particlesSize(() => 0.34)
      .particlesColor(() => '#65d9ff')
      .particlesSizeAttenuation(true)
    updateLayers()
    scene.add(globe)

    const ambient = new THREE.AmbientLight('#8ac8ff', 1.2)
    const key = new THREE.DirectionalLight('#63c8ff', 2.2)
    key.position.set(-150, 120, 220)
    scene.add(ambient, key)

    contextLostListener = (event) => {
      event.preventDefault()
      showFallback('WebGL context was lost')
    }
    canvas.value.addEventListener('webglcontextlost', contextLostListener, { passive: false })
    canvas.value.addEventListener('pointerdown', handlePointerDown)
    canvas.value.addEventListener('pointerup', handlePointerUp)
    resizeObserver = new ResizeObserver(updateSize)
    resizeObserver.observe(canvas.value.parentElement ?? canvas.value)
    updateSize()

    frameWindowStart = performance.now()
    frameWindowCount = 0
    animationHandle = () => {
      if (!renderer || !scene || !camera || !controls) return
      const now = performance.now()
      frameWindowCount += 1
      if (now - frameWindowStart >= 1000) {
        fps.value = Math.round((frameWindowCount * 1000) / (now - frameWindowStart))
        frameSamples.value += 1
        frameWindowStart = now
        frameWindowCount = 0
      }
      lastFrameAt = now
      controls.update()
      renderer.render(scene, camera)
    }
    renderer.setAnimationLoop(animationHandle)
    visibilityListener = () => {
      if (!renderer || !animationHandle) return
      renderer.setAnimationLoop(document.hidden ? null : animationHandle)
      if (!document.hidden) lastFrameAt = performance.now()
    }
    document.addEventListener('visibilitychange', visibilityListener)
    isReady.value = true
    emit('fallbackChange', { active: false, reason: '' })
  } catch (error) {
    showFallback(error instanceof Error ? error.message : '3D renderer initialization failed')
  }
}

function retry() {
  emit('fallbackChange', { active: false, reason: '' })
  void initEngine()
}

watch(() => [props.layers, props.nodes, props.selectedCountryId], updateLayers, { deep: true })

onMounted(() => {
  void initEngine()
})

onBeforeUnmount(() => {
  if (canvas.value) {
    canvas.value.removeEventListener('pointerdown', handlePointerDown)
    canvas.value.removeEventListener('pointerup', handlePointerUp)
  }
  cleanupEngine()
})

defineExpose({ focusCountry, resetView, zoomIn, zoomOut, retry, isReady, fps, frameSamples, lastFrameAt, particleCount })
</script>

<template>
  <div class="globe-canvas" :data-particle-count="particleCount" :data-frame-samples="frameSamples" :data-fps="fps ?? ''">
    <canvas ref="canvas" class="globe-canvas__surface" aria-label="Interactive particle earth with country boundaries" />
    <div class="globe-canvas__controls" aria-label="Globe controls">
      <button type="button" aria-label="Zoom in" @click="zoomIn">+</button>
      <button type="button" aria-label="Zoom out" @click="zoomOut">−</button>
      <button type="button" aria-label="Reset globe view" @click="resetView">⌂</button>
    </div>
    <div class="globe-canvas__hint"><span>Drag to rotate</span><i>•</i><span>Scroll to zoom</span><i>•</i><span>Click a country</span></div>
  </div>
</template>

<style scoped>
.globe-canvas { position: relative; min-height: 25rem; overflow: hidden; background: radial-gradient(circle at 50% 48%, rgba(16, 107, 155, 0.2), transparent 48%), linear-gradient(rgba(22, 216, 255, 0.04) 1px, transparent 1px), linear-gradient(90deg, rgba(22, 216, 255, 0.04) 1px, transparent 1px), #020913; background-size: auto, 2.5rem 2.5rem, 2.5rem 2.5rem, auto; }
.globe-canvas::before { position: absolute; inset: 12% 16%; border: 1px solid rgba(22, 216, 255, 0.08); border-radius: 50%; box-shadow: 0 0 3rem rgba(22, 216, 255, 0.08), inset 0 0 3rem rgba(22, 216, 255, 0.06); content: ''; pointer-events: none; }
.globe-canvas__surface { position: absolute; inset: 0; width: 100%; height: 100%; display: block; cursor: grab; }
.globe-canvas__surface:active { cursor: grabbing; }
.globe-canvas__controls { position: absolute; top: 0.8rem; right: 0.8rem; z-index: 2; display: grid; gap: 0.3rem; }
.globe-canvas__controls button { width: 2rem; height: 2rem; border: 1px solid rgba(125, 180, 224, 0.23); border-radius: var(--radius-sm); background: rgba(3, 11, 23, 0.78); color: var(--color-text-secondary); cursor: pointer; font: inherit; font-size: 1rem; }
.globe-canvas__controls button:hover, .globe-canvas__controls button:focus-visible { border-color: var(--color-cyan); color: var(--color-cyan); outline: none; }
.globe-canvas__hint { position: absolute; left: 50%; bottom: 0.9rem; z-index: 2; display: flex; gap: 0.45rem; transform: translateX(-50%); padding: 0.42rem 0.65rem; border: 1px solid rgba(125, 180, 224, 0.14); border-radius: 999px; background: rgba(3, 11, 23, 0.78); color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.57rem; white-space: nowrap; }
.globe-canvas__hint i { color: var(--color-cyan); font-style: normal; }
@media (max-width: 680px) { .globe-canvas { min-height: 20rem; } .globe-canvas__hint { max-width: calc(100% - 1.5rem); overflow: hidden; } }
</style>
