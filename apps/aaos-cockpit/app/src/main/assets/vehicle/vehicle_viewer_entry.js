import * as THREE from 'three'
import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'

const canvas = document.querySelector('#vehicle-canvas')
const loading = document.querySelector('#model-loading')
const scene = new THREE.Scene()
const camera = new THREE.PerspectiveCamera(28, 1, 0.1, 100)
camera.position.set(3.6, 1.8, 5.5)

const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true })
renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2))
renderer.outputColorSpace = THREE.SRGBColorSpace
renderer.toneMapping = THREE.ACESFilmicToneMapping
renderer.toneMappingExposure = 1.15

scene.add(new THREE.HemisphereLight(0xc9eaff, 0x071019, 2.2))
const key = new THREE.DirectionalLight(0xffffff, 4.8)
key.position.set(4, 6, 5)
scene.add(key)
const rim = new THREE.PointLight(0x3be6ff, 18, 12, 2)
rim.position.set(-4, 1.5, -2)
scene.add(rim)

const floor = new THREE.Mesh(
  new THREE.CircleGeometry(3.25, 96),
  new THREE.MeshBasicMaterial({ color: 0x07131d, transparent: true, opacity: 0.8 })
)
floor.rotation.x = -Math.PI / 2
floor.position.y = -1.05
scene.add(floor)

const ring = new THREE.Mesh(
  new THREE.RingGeometry(2.55, 2.58, 96),
  new THREE.MeshBasicMaterial({ color: 0x39d7ec, transparent: true, opacity: 0.45, side: THREE.DoubleSide })
)
ring.rotation.x = -Math.PI / 2
ring.position.y = -1.02
scene.add(ring)

const controls = new OrbitControls(camera, renderer.domElement)
controls.enablePan = false
controls.enableDamping = true
controls.dampingFactor = 0.06
controls.minDistance = 3.4
controls.maxDistance = 8
controls.autoRotate = true
controls.autoRotateSpeed = 0.35
controls.target.set(0, 0, 0)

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
    const scale = 3.05 / Math.max(size.x, size.y, size.z)
    vehicle.scale.setScalar(scale)
    vehicle.position.sub(center.multiplyScalar(scale))
    // The source glTF is already authored in a ground-aligned vehicle frame.
    // Keep the chassis upright and only yaw it toward the driver-facing view.
    vehicle.rotation.x = 0
    vehicle.rotation.y = Math.PI / 2
    vehicle.traverse((node) => {
      if (node.isMesh) {
        node.castShadow = false
        node.receiveShadow = false
      }
    })
    scene.add(vehicle)
    loading.classList.add('hidden')
  },
  undefined,
  () => {
    loading.textContent = 'Vehicle model unavailable'
  },
)

function render() {
  controls.update()
  renderer.render(scene, camera)
  requestAnimationFrame(render)
}
render()
