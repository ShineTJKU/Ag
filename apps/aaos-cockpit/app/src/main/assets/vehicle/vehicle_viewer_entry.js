import * as THREE from 'three'
import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'

const canvas = document.querySelector('#vehicle-canvas')
const loading = document.querySelector('#model-loading')
const scene = new THREE.Scene()
const camera = new THREE.PerspectiveCamera(30, 1, 0.1, 100)
camera.position.set(4.9, 1.55, 6.2)

const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true })
renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2))
renderer.outputColorSpace = THREE.SRGBColorSpace
renderer.toneMapping = THREE.ACESFilmicToneMapping
renderer.toneMappingExposure = 1.25

scene.add(new THREE.HemisphereLight(0xeafaff, 0x0a4569, 2.8))
const key = new THREE.DirectionalLight(0xffffff, 5.6)
key.position.set(-2, 7, 6)
scene.add(key)
const rim = new THREE.PointLight(0x52e6ff, 20, 14, 2)
rim.position.set(4, 2.6, -3)
scene.add(rim)

const shadowCanvas = document.createElement('canvas')
shadowCanvas.width = 256
shadowCanvas.height = 128
const shadowContext = shadowCanvas.getContext('2d')
const shadowGradient = shadowContext.createRadialGradient(128, 64, 10, 128, 64, 118)
shadowGradient.addColorStop(0, 'rgba(0, 16, 31, .48)')
shadowGradient.addColorStop(0.58, 'rgba(0, 20, 38, .24)')
shadowGradient.addColorStop(1, 'rgba(0, 28, 49, 0)')
shadowContext.fillStyle = shadowGradient
shadowContext.fillRect(0, 0, 256, 128)
const shadowTexture = new THREE.CanvasTexture(shadowCanvas)
const shadow = new THREE.Mesh(
  new THREE.PlaneGeometry(6.1, 2.35),
  new THREE.MeshBasicMaterial({ map: shadowTexture, transparent: true, depthWrite: false })
)
shadow.rotation.x = -Math.PI / 2
shadow.position.set(0, -0.86, 0.12)
scene.add(shadow)

const controls = new OrbitControls(camera, renderer.domElement)
controls.enablePan = false
controls.enableDamping = true
controls.dampingFactor = 0.06
controls.minDistance = 5.8
controls.maxDistance = 8.5
controls.autoRotate = false
controls.target.set(0, -0.25, 0)

function resize() {
  const width = Math.max(1, canvas.clientWidth)
  const height = Math.max(1, canvas.clientHeight)
  camera.aspect = width / height
  camera.updateProjectionMatrix()
  renderer.setSize(width, height, false)
}

new ResizeObserver(resize).observe(canvas)
resize()

new GLTFLoader().load(
  'models/tesla_model_y/scene.gltf',
  (gltf) => {
    const vehicle = gltf.scene
    const bounds = new THREE.Box3().setFromObject(vehicle)
    const size = bounds.getSize(new THREE.Vector3())
    const center = bounds.getCenter(new THREE.Vector3())
    const scale = 5.15 / Math.max(size.x, size.y, size.z)
    vehicle.scale.setScalar(scale)
    vehicle.position.sub(center.multiplyScalar(scale))
    vehicle.rotation.x = 0
    vehicle.rotation.y = Math.PI * 1.62
    vehicle.position.y -= 0.14
    vehicle.traverse((node) => {
      if (node.isMesh) {
        node.castShadow = false
        node.receiveShadow = false
        const materials = Array.isArray(node.material) ? node.material : [node.material]
        materials.filter(Boolean).forEach((material) => {
          if (material.name === 'Carro_Pintura') {
            material.color.set(0x16bfe2)
            material.metalness = 0.72
            material.roughness = 0.22
          }
        })
      }
    })
    scene.add(vehicle)
    loading.classList.add('hidden')
  },
  undefined,
  () => {
    loading.textContent = '车辆模型不可用'
  },
)

function render() {
  controls.update()
  renderer.render(scene, camera)
  requestAnimationFrame(render)
}
render()
