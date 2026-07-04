import * as THREE from 'three'

type VehiclePartKind = 'body' | 'glass' | 'interior' | 'wheel' | 'tire' | 'light' | 'trim'

interface MaterialSet {
  body: THREE.MeshPhysicalMaterial
  glass: THREE.MeshPhysicalMaterial
  interior: THREE.MeshStandardMaterial
  wheel: THREE.MeshPhysicalMaterial
  tire: THREE.MeshStandardMaterial
  light: THREE.MeshStandardMaterial
  trim: THREE.MeshStandardMaterial
}

const normalizeName = (value: string | undefined): string => (value ?? '').toLowerCase()

function createVehicleTwinMaterials(): MaterialSet {
  return {
    body: new THREE.MeshPhysicalMaterial({
      name: 'AegisDrive_Twin_Body',
      color: 0xb7e8ff,
      emissive: 0x0b2d42,
      emissiveIntensity: 0.035,
      metalness: 0.24,
      roughness: 0.16,
      transparent: true,
      opacity: 0.42,
      depthWrite: false,
      depthTest: true,
      transmission: 0.05,
      thickness: 0.42,
      clearcoat: 0.82,
      clearcoatRoughness: 0.08,
      envMapIntensity: 1.1
    }),
    glass: new THREE.MeshPhysicalMaterial({
      name: 'AegisDrive_Twin_Glass',
      color: 0xa8e6ff,
      emissive: 0x082333,
      emissiveIntensity: 0.035,
      metalness: 0.02,
      roughness: 0.08,
      transparent: true,
      opacity: 0.24,
      depthWrite: false,
      depthTest: true,
      transmission: 0.28,
      thickness: 0.3,
      clearcoat: 0.5,
      clearcoatRoughness: 0.06,
      envMapIntensity: 0.9
    }),
    interior: new THREE.MeshStandardMaterial({
      name: 'AegisDrive_Twin_Interior',
      color: 0x162334,
      emissive: 0x020b12,
      emissiveIntensity: 0.03,
      metalness: 0.12,
      roughness: 0.68,
      transparent: true,
      opacity: 0.82,
      depthWrite: true,
      depthTest: true,
      envMapIntensity: 0.45
    }),
    wheel: new THREE.MeshPhysicalMaterial({
      name: 'AegisDrive_Twin_Wheel',
      color: 0x91a9bd,
      emissive: 0x07131c,
      emissiveIntensity: 0.025,
      metalness: 0.56,
      roughness: 0.22,
      transparent: true,
      opacity: 0.72,
      depthWrite: true,
      depthTest: true,
      clearcoat: 0.32,
      clearcoatRoughness: 0.18,
      envMapIntensity: 0.9
    }),
    tire: new THREE.MeshStandardMaterial({
      name: 'AegisDrive_Twin_Tire',
      color: 0x080b12,
      emissive: 0x000000,
      emissiveIntensity: 0,
      metalness: 0.02,
      roughness: 0.84,
      transparent: false,
      depthWrite: true,
      depthTest: true,
      envMapIntensity: 0.22
    }),
    light: new THREE.MeshStandardMaterial({
      name: 'AegisDrive_Twin_Light',
      color: 0xd9f6ff,
      emissive: 0x6cb9d8,
      emissiveIntensity: 0.12,
      metalness: 0.04,
      roughness: 0.18,
      transparent: true,
      opacity: 0.78,
      depthWrite: false,
      depthTest: true,
      envMapIntensity: 0.5
    }),
    trim: new THREE.MeshStandardMaterial({
      name: 'AegisDrive_Twin_Trim',
      color: 0x0c1520,
      emissive: 0x02070d,
      emissiveIntensity: 0.02,
      metalness: 0.28,
      roughness: 0.44,
      transparent: true,
      opacity: 0.78,
      depthWrite: true,
      depthTest: true,
      envMapIntensity: 0.62
    })
  }
}

function classifyVehiclePart(mesh: THREE.Mesh, material: THREE.Material): VehiclePartKind {
  const name = [
    normalizeName(mesh.name),
    normalizeName(material.name),
    normalizeName(mesh.parent?.name)
  ].join(' ')

  if (/(pneu|tire|tyre|rubber)/.test(name)) return 'tire'
  if (/(vidro|glass|window|windshield|windscreen)/.test(name)) return 'glass'
  if (/(interno|interior|seat|cockpit|dashboard|console)/.test(name)) return 'interior'
  if (/(farol|lanterna|light|headlight|taillight|vermelho|brake)/.test(name)) return 'light'
  if (/(cromado|rim|wheel|freio|disco|caliper)/.test(name)) return 'wheel'
  if (/(pintura|paint|body|car_body|exterior|carro_pintura)/.test(name)) return 'body'
  if (/(plastico|preto|metal_preto|mirror|espelho|trim)/.test(name)) return 'trim'
  return 'trim'
}

function applyRenderOrder(mesh: THREE.Mesh, kind: VehiclePartKind): void {
  if (kind === 'body') mesh.renderOrder = 4
  else if (kind === 'glass') mesh.renderOrder = 6
  else if (kind === 'light') mesh.renderOrder = 7
  else mesh.renderOrder = 3
}

/**
 * Apply a classified translucent digital-twin material profile to a loaded vehicle.
 * The vehicle transform is intentionally untouched; only mesh materials/render order are changed.
 */
export function applyVehicleTwinMaterial(root: THREE.Object3D): void {
  const materials = createVehicleTwinMaterials()

  root.traverse((obj) => {
    if (!(obj instanceof THREE.Mesh)) return

    const originalMaterials = Array.isArray(obj.material) ? obj.material : [obj.material]
    obj.userData.originalMaterialNames = originalMaterials.map((material) => material.name)

    const nextMaterials = originalMaterials.map((material) => {
      const kind = classifyVehiclePart(obj, material)
      applyRenderOrder(obj, kind)
      return materials[kind]
    })

    obj.material = Array.isArray(obj.material) ? nextMaterials : nextMaterials[0]
    obj.castShadow = true
    obj.receiveShadow = true
  })
}
