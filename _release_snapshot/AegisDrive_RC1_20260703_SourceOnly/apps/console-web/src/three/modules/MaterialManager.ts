import * as THREE from 'three'
import {
  CITY_MATERIAL_PROFILES,
  CITY_TEXTURE_ROOT,
  type CityMaterialKey,
  type CityMaterialProfile
} from '@/three/config/sceneMaterials.config'

export class MaterialManager {
  private readonly textureLoader = new THREE.TextureLoader()
  private readonly materialCache = new Map<CityMaterialKey | 'enterpriseGlass', THREE.Material>()
  private readonly textureCache = new Map<string, THREE.Texture>()

  public applyCityRoadMaterials(model: THREE.Object3D): void {
    model.traverse((obj) => {
      if (!(obj instanceof THREE.Mesh)) return
      const originalMaterials = Array.isArray(obj.material) ? obj.material : [obj.material]
      const nextMaterials = originalMaterials.map((material) => this.resolveCityMaterial(material))
      obj.material = Array.isArray(obj.material) ? nextMaterials : nextMaterials[0]
    })
  }

  private resolveCityMaterial(material: THREE.Material): THREE.Material {
    const materialName = material.name.toLowerCase()
    const profile = CITY_MATERIAL_PROFILES.find((item) =>
      item.match.some((fragment) => materialName.includes(fragment))
    )
    if (!profile) return material
    if (profile.key === 'enterpriseGlass') return this.getGlassMaterial()
    return this.getPbrMaterial(profile)
  }

  private getPbrMaterial(profile: CityMaterialProfile): THREE.MeshStandardMaterial {
    const cached = this.materialCache.get(profile.key)
    if (cached instanceof THREE.MeshStandardMaterial) return cached

    const material = new THREE.MeshStandardMaterial({
      name: `AegisDrive_${profile.key}`,
      color: profile.color,
      roughness: profile.roughness,
      metalness: profile.metalness,
      envMapIntensity: 1.2
    })

    if (profile.textureAsset) {
      material.map = this.loadTexture(profile.textureAsset, 'diff', profile.repeat, THREE.SRGBColorSpace)
      material.roughnessMap = this.loadTexture(profile.textureAsset, 'rough', profile.repeat, THREE.NoColorSpace)
      material.normalMap = this.loadTexture(profile.textureAsset, 'nor', profile.repeat, THREE.NoColorSpace)
      material.normalScale.set(profile.normalScale, profile.normalScale)
    }

    this.materialCache.set(profile.key, material)
    return material
  }

  private getGlassMaterial(): THREE.MeshPhysicalMaterial {
    const cached = this.materialCache.get('enterpriseGlass')
    if (cached instanceof THREE.MeshPhysicalMaterial) return cached

    const material = new THREE.MeshPhysicalMaterial({
      name: 'AegisDrive_enterpriseGlass',
      color: 0x183d4b,
      emissive: 0x061722,
      emissiveIntensity: 0.12,
      roughness: 0.16,
      metalness: 0.22,
      transmission: 0,
      thickness: 0.08,
      ior: 1.45,
      clearcoat: 0.92,
      clearcoatRoughness: 0.05,
      transparent: true,
      opacity: 0.88,
      depthWrite: true,
      envMapIntensity: 1.55
    })
    this.materialCache.set('enterpriseGlass', material)
    return material
  }

  private loadTexture(
    asset: string,
    channel: 'diff' | 'rough' | 'nor',
    repeat: readonly [number, number],
    colorSpace: THREE.ColorSpace
  ): THREE.Texture {
    const key = `${asset}:${channel}:${repeat[0]}:${repeat[1]}`
    const cached = this.textureCache.get(key)
    if (cached) return cached

    const texture = this.textureLoader.load(`${CITY_TEXTURE_ROOT}/${asset}/${asset}_${channel}_2k.jpg`)
    texture.colorSpace = colorSpace
    texture.wrapS = THREE.RepeatWrapping
    texture.wrapT = THREE.RepeatWrapping
    texture.repeat.set(repeat[0], repeat[1])
    texture.anisotropy = 8
    this.textureCache.set(key, texture)
    return texture
  }

  public dispose(): void {
    this.textureCache.forEach((texture) => texture.dispose())
    this.materialCache.forEach((material) => material.dispose())
    this.textureCache.clear()
    this.materialCache.clear()
  }
}
