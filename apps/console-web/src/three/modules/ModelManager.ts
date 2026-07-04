import * as THREE from 'three'
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js'
import { DRACOLoader } from 'three/addons/loaders/DRACOLoader.js'
import { KTX2Loader } from 'three/addons/loaders/KTX2Loader.js'
import type { GLTF } from 'three/addons/loaders/GLTFLoader.js'
import { logger } from '@/utils/logger'
import { applyVehicleTwinMaterial } from '@/three/materials/vehicleTwinMaterial'

export interface VehicleModelResult {
  object: THREE.Object3D
  gltf: GLTF | null
  source: 'glb' | 'procedural'
}

export interface EnvironmentModelResult {
  object: THREE.Object3D
  gltf: GLTF
  platformCenter: THREE.Vector3
  platformTopY: number
}

export interface SceneEnvironmentModelResult {
  object: THREE.Object3D
  gltf: GLTF
}

export interface ModelLoadProgress {
  url: string
  loaded: number
  total: number
  progress: number
}

/**
 * 模型管理器
 * 负责：GLTF/GLB 加载、Draco/KTX2 解码、LOD、缓存、默认占位模型
 *
 * 实现说明：
 * - 使用 GLTFLoader 配合 DRACOLoader 与 KTX2Loader 解码压缩模型与纹理
 * - 内置缓存避免重复加载，支持进度回调
 * - 提供程序化生成的默认占位车辆与部件模型，真实 GLB 不可用时降级使用
 * - 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules，禁止 window.THREE
 */
export class ModelManager {
  private gltfLoader: GLTFLoader
  private dracoLoader: DRACOLoader
  private ktx2Loader: KTX2Loader
  private loadingManager: THREE.LoadingManager
  private cache: Map<string, GLTF> = new Map()
  private requestCache: Map<string, Promise<GLTF>> = new Map()
  private loadingCallbacks: Map<string, ((progress: number) => void)[]> = new Map()
  private cityRoadMaterialCache: Map<string, THREE.Material> = new Map()
  private readonly platformTargetSize = 37
  private readonly platformHeightScale = 3
  private readonly vehicleGroundOffset = 1.0
  private readonly vehicleTireSettleOffset = -16.0
  private readonly cityRoadTextureRoot = '/models/city-road/textures/polyhaven'

  constructor(renderer: THREE.WebGLRenderer) {
    this.loadingManager = new THREE.LoadingManager()
    this.loadingManager.onStart = (url, loaded, total) => {
      logger.info('Model', `Loading started: ${url} (${loaded}/${total})`)
    }
    this.loadingManager.onError = (url) => {
      logger.error('Model', `Loading manager error: ${url}`)
    }

    // Draco 解码器
    this.dracoLoader = new DRACOLoader()
    this.dracoLoader.setDecoderPath('/draco/')
    // KTX2 解码器
    this.ktx2Loader = new KTX2Loader()
    this.ktx2Loader.setTranscoderPath('https://unpkg.com/three@0.166.0/examples/jsm/libs/basis/')
    this.ktx2Loader.detectSupport(renderer)

    this.gltfLoader = new GLTFLoader(this.loadingManager)
    this.gltfLoader.setDRACOLoader(this.dracoLoader)
    this.gltfLoader.setKTX2Loader(this.ktx2Loader)
  }

  /**
   * 加载城市道路演示环境。
   * 仅对环境 root 做轻量展示层归位，不修改原始几何资源。
   */
  public async createSceneEnvironmentModel(
    url: string,
    onProgress?: (progress: ModelLoadProgress) => void
  ): Promise<SceneEnvironmentModelResult> {
    const gltf = await this.loadModel(url, (progress) => {
      onProgress?.({
        url,
        loaded: progress,
        total: 1,
        progress
      })
    })
    const model = gltf.scene.clone(true)
    model.name = 'city_road_environment_glb'
    this.normalizeSceneEnvironmentModel(model)
    this.hideRoadsidePoleLikeMeshes(model)
    this.applyProductionDefaults(model)
    logger.info('Model', `Scene environment ready: ${url}`)
    return {
      object: model,
      gltf
    }
  }

  /**
   * 加载 GLTF/GLB 模型
   * @param url 模型 URL
   * @param onProgress 加载进度回调
   */
  public async loadModel(url: string, onProgress?: (progress: number) => void): Promise<GLTF> {
    // 检查缓存
    if (this.cache.has(url)) {
      logger.debug('Model', `Cache hit: ${url}`)
      onProgress?.(1)
      return this.cache.get(url)!
    }

    // 注册进度回调
    if (onProgress) {
      const callbacks = this.loadingCallbacks.get(url) || []
      callbacks.push(onProgress)
      this.loadingCallbacks.set(url, callbacks)
    }

    const cachedRequest = this.requestCache.get(url)
    if (cachedRequest) return cachedRequest

    const request = new Promise<GLTF>((resolve, reject) => {
      this.gltfLoader.load(
        url,
        (gltf) => {
          this.cache.set(url, gltf)
          this.requestCache.delete(url)
          this.loadingCallbacks.delete(url)
          // 启用阴影
          gltf.scene.traverse((obj) => {
            if (obj instanceof THREE.Mesh) {
              obj.castShadow = true
              obj.receiveShadow = true
              // Frustum Culling 自动启用
              obj.frustumCulled = true
            }
          })
          logger.info('Model', `Loaded: ${url}`)
          resolve(gltf)
        },
        (event) => {
          const progress = event.total ? event.loaded / event.total : 0
          const callbacks = this.loadingCallbacks.get(url)
          callbacks?.forEach((cb) => cb(progress))
        },
        (err) => {
          this.requestCache.delete(url)
          this.loadingCallbacks.delete(url)
          logger.error('Model', `Failed to load ${url}`, err)
          reject(err)
        }
      )
    })

    this.requestCache.set(url, request)
    return request
  }

  /**
   * 优先加载真实车辆 GLB，失败时回退到程序化模型，保证大屏不会白屏。
   */
  public async createVehicleModel(
    url: string,
    onProgress?: (progress: ModelLoadProgress) => void
  ): Promise<VehicleModelResult> {
    try {
      const gltf = await this.loadModel(url, (progress) => {
        onProgress?.({
          url,
          loaded: progress,
          total: 1,
          progress
        })
      })
      const model = gltf.scene
      model.name = 'vehicle_model_glb'
      this.normalizeVehicleModel(model)
      this.applyProductionDefaults(model)
      applyVehicleTwinMaterial(model)
      logger.info('Model', `Vehicle GLB ready: ${url}`)
      return {
        object: model,
        gltf,
        source: 'glb'
      }
    } catch (err) {
      logger.warn('Model', `Vehicle GLB unavailable, using procedural fallback: ${url}`, err)
      const fallback = this.createDefaultVehicleModel()
      fallback.name = 'vehicle_model_fallback'
      applyVehicleTwinMaterial(fallback)
      onProgress?.({
        url: 'procedural://vehicle-fallback',
        loaded: 1,
        total: 1,
        progress: 1
      })
      return {
        object: fallback,
        gltf: null,
        source: 'procedural'
      }
    }
  }

  /**
   * 加载并归一化科幻平台环境模型。
   * 平台作为真实环境资产替代旧地面、网格和装饰舞台，返回台面中心与高度供车辆落位使用。
   */
  public async createEnvironmentModel(
    url: string,
    onProgress?: (progress: ModelLoadProgress) => void
  ): Promise<EnvironmentModelResult> {
    const gltf = await this.loadModel(url, (progress) => {
      onProgress?.({
        url,
        loaded: progress,
        total: 1,
        progress
      })
    })
    const model = gltf.scene
    model.name = 'sci_fi_platform_environment'
    const placement = this.normalizePlatformModel(model)
    this.applyOpenPodiumDisplayProfile(model)
    this.applyProductionDefaults(model)
    this.applyPlatformMaterialFallbacks(model)
    logger.info(
      'Model',
      `Environment GLTF ready: ${url} topY=${placement.platformTopY.toFixed(3)}`
    )
    return {
      object: model,
      gltf,
      ...placement
    }
  }

  /**
   * 将任意车辆模型标准化到项目坐标系：车头朝 +Z，模型中心落在原点附近。
   */
  private normalizeVehicleModel(model: THREE.Object3D): void {
    const box = new THREE.Box3().setFromObject(model)
    const size = box.getSize(new THREE.Vector3())
    const center = box.getCenter(new THREE.Vector3())
    const maxDimension = Math.max(size.x, size.y, size.z, 0.0001)
    const targetLength = 10.0
    const scale = targetLength / maxDimension

    model.position.sub(center)
    model.scale.multiplyScalar(scale)

    const normalizedBox = new THREE.Box3().setFromObject(model)
    model.position.y -= normalizedBox.min.y + this.vehicleGroundOffset
    model.rotation.y = Math.PI
  }

  /**
   * 将科幻平台缩放到仪表盘场景尺寸，并用中心台面作为车辆落位参考。
   */
  private normalizePlatformModel(model: THREE.Object3D): {
    platformCenter: THREE.Vector3
    platformTopY: number
  } {
    const originalBox = new THREE.Box3().setFromObject(model)
    const originalSize = originalBox.getSize(new THREE.Vector3())
    const originalCenter = originalBox.getCenter(new THREE.Vector3())
    const horizontalSize = Math.max(originalSize.x, originalSize.z, 0.0001)
    const scale = this.platformTargetSize / horizontalSize

    model.scale.set(scale, scale * this.platformHeightScale, scale)
    model.position.set(
      -originalCenter.x * scale,
      0,
      -originalCenter.z * scale
    )
    const topReference = this.findInteriorFloorTop(model)
    const targetVehicleBottomY = -this.vehicleGroundOffset
    model.position.y += targetVehicleBottomY - topReference
    model.updateMatrixWorld(true)

    return {
      platformCenter: new THREE.Vector3(0, 0, 0),
      platformTopY: targetVehicleBottomY
    }
  }

  private normalizeSceneEnvironmentModel(model: THREE.Object3D): void {
    const box = new THREE.Box3().setFromObject(model)
    const center = box.getCenter(new THREE.Vector3())
    model.position.x -= center.x
    model.position.z -= center.z
    model.position.y -= box.min.y
    model.updateMatrixWorld(true)
  }

  private hideRoadsidePoleLikeMeshes(model: THREE.Object3D): void {
    model.updateMatrixWorld(true)
    model.traverse((obj) => {
      if (!(obj instanceof THREE.Mesh)) return

      const name = obj.name.toLowerCase()
      const materialNames = (Array.isArray(obj.material) ? obj.material : [obj.material])
        .map((material) => material.name.toLowerCase())
        .join(' ')
      const taggedAsPole = /(pole|lamp|street.?light|utility|power|wire|signal)/.test(`${name} ${materialNames}`)

      const box = new THREE.Box3().setFromObject(obj)
      const size = box.getSize(new THREE.Vector3())
      const horizontal = Math.max(size.x, size.z, 0.0001)
      const slenderVertical = size.y / horizontal > 7 && horizontal < 1.1 && size.y > 2.2

      if (taggedAsPole || slenderVertical) {
        obj.visible = false
        logger.debug('Model', `Roadside pole-like mesh hidden: ${obj.name}`)
      }
    })
  }

  private applyCityRoadTexturePack(model: THREE.Object3D): void {
    model.traverse((obj) => {
      if (!(obj instanceof THREE.Mesh)) return
      const materials = Array.isArray(obj.material) ? obj.material : [obj.material]
      const nextMaterials = materials.map((material) => this.resolveCityRoadMaterial(material))
      obj.material = Array.isArray(obj.material) ? nextMaterials : nextMaterials[0]
    })
  }

  private resolveCityRoadMaterial(material: THREE.Material): THREE.Material {
    const name = material.name.toLowerCase()
    if (name.includes('aerial_asphalt')) return this.getCityRoadPbrMaterial('asphalt')
    if (name.includes('modern_brick')) return this.getCityRoadPbrMaterial('concrete')
    if (name.includes('brushed_concrete')) return this.getCityRoadPbrMaterial('concrete')
    if (name.includes('blue_grey_metal')) return this.getCityRoadPbrMaterial('blueMetal')
    if (name.includes('box_profile_metal')) return this.getCityRoadPbrMaterial('ribbedMetal')
    if (name.includes('cool_glass')) return this.getCityRoadGlassMaterial()
    return material
  }

  private getCityRoadPbrMaterial(kind: 'asphalt' | 'brick' | 'concrete' | 'blueMetal' | 'ribbedMetal'): THREE.MeshStandardMaterial {
    const cached = this.cityRoadMaterialCache.get(kind)
    if (cached instanceof THREE.MeshStandardMaterial) return cached

    const profiles = {
      asphalt: {
        asset: 'aerial_asphalt_01',
        color: 0x3a3a3c,
        repeat: [4.5, 4.5],
        roughness: 0.86,
        metalness: 0.0,
        normalScale: 0.35
      },
      brick: {
        asset: 'brick_wall_001',
        color: 0x8b5b48,
        repeat: [3.2, 3.2],
        roughness: 0.82,
        metalness: 0.0,
        normalScale: 0.42
      },
      concrete: {
        asset: 'brushed_concrete_03',
        color: 0x9ca2a4,
        repeat: [2.4, 2.4],
        roughness: 0.74,
        metalness: 0.0,
        normalScale: 0.24
      },
      blueMetal: {
        asset: 'blue_metal_plate',
        color: 0x334756,
        repeat: [2.8, 2.8],
        roughness: 0.46,
        metalness: 0.48,
        normalScale: 0.26
      },
      ribbedMetal: {
        asset: 'box_profile_metal_sheet',
        color: 0x29343b,
        repeat: [3.5, 3.5],
        roughness: 0.44,
        metalness: 0.52,
        normalScale: 0.3
      }
    } as const
    const profile = profiles[kind]
    const material = new THREE.MeshStandardMaterial({
      name: `runtime_${kind}_polyhaven`,
      color: profile.color,
      roughness: profile.roughness,
      metalness: profile.metalness,
      map: this.loadCityRoadTexture(profile.asset, 'diff', profile.repeat, THREE.SRGBColorSpace),
      roughnessMap: this.loadCityRoadTexture(profile.asset, 'rough', profile.repeat, THREE.NoColorSpace),
      normalMap: this.loadCityRoadTexture(profile.asset, 'nor', profile.repeat, THREE.NoColorSpace),
      normalScale: new THREE.Vector2(profile.normalScale, profile.normalScale)
    })
    this.cityRoadMaterialCache.set(kind, material)
    return material
  }

  private getCityRoadGlassMaterial(): THREE.MeshPhysicalMaterial {
    const cached = this.cityRoadMaterialCache.get('glass')
    if (cached instanceof THREE.MeshPhysicalMaterial) return cached
    const material = new THREE.MeshPhysicalMaterial({
      name: 'runtime_cool_glass',
      color: 0x6fa7bc,
      roughness: 0.13,
      metalness: 0.0,
      transparent: true,
      opacity: 0.48,
      depthWrite: false,
      transmission: 0.18,
      thickness: 0.25,
      clearcoat: 0.55,
      clearcoatRoughness: 0.08,
      envMapIntensity: 1.25
    })
    this.cityRoadMaterialCache.set('glass', material)
    return material
  }

  private loadCityRoadTexture(
    asset: string,
    channel: 'diff' | 'rough' | 'nor',
    repeat: readonly [number, number],
    colorSpace: THREE.ColorSpace
  ): THREE.Texture {
    const texture = new THREE.TextureLoader().load(
      `${this.cityRoadTextureRoot}/${asset}/${asset}_${channel}_2k.jpg`
    )
    texture.colorSpace = colorSpace
    texture.wrapS = THREE.RepeatWrapping
    texture.wrapT = THREE.RepeatWrapping
    texture.repeat.set(repeat[0], repeat[1])
    texture.anisotropy = 8
    return texture
  }

  /**
   * 估算封闭场景内部底部地面的上表面高度。
   * 这里不是寻找外部最高平台，而是选择靠近原点、面积足够大、处于模型下半部的可见地面，
   * 确保车辆像展厅展车一样落在室内底部区域。
   */
  private findInteriorFloorTop(model: THREE.Object3D): number {
    model.updateMatrixWorld(true)
    const candidates: { score: number; topY: number; name: string }[] = []
    const rootBox = new THREE.Box3().setFromObject(model)
    const rootSize = rootBox.getSize(new THREE.Vector3())
    const floorFallback = rootBox.min.y + rootSize.y * 0.34

    model.traverse((obj) => {
      if (!(obj instanceof THREE.Mesh) || !obj.visible) return
      const box = new THREE.Box3().setFromObject(obj)
      const size = box.getSize(new THREE.Vector3())
      const center = box.getCenter(new THREE.Vector3())
      const horizontalMax = Math.max(size.x, size.z)
      const horizontalMin = Math.min(size.x, size.z)
      const centeredDistance = Math.hypot(center.x, center.z)
      const isCentral = centeredDistance < this.platformTargetSize * 0.28
      const isFloorSized = horizontalMax > this.platformTargetSize * 0.42
      const isLowerInterior = box.max.y < rootBox.min.y + rootSize.y * 0.52
      const isDeckLike = horizontalMin / Math.max(horizontalMax, 0.0001) > 0.55
      if (!isCentral || !isFloorSized || !isLowerInterior || !isDeckLike) return
      candidates.push({
        score: centeredDistance * 0.35 + Math.abs(horizontalMax - this.platformTargetSize) * 0.04 + box.max.y * 0.08,
        topY: box.max.y,
        name: obj.name
      })
    })

    candidates.sort((a, b) => a.score - b.score)
    const selected = candidates[0]
    if (selected) {
      logger.debug('Model', `Interior floor reference: ${selected.name} y=${selected.topY}`)
      return selected.topY
    }
    logger.warn('Model', 'Interior floor mesh not found, using fallback height')
    return floorFallback
  }

  /**
   * 开放式展示台：保留底部地台和低亮灯带，隐藏封闭墙体、顶部壳体和外围 3D 视图。
   */
  private applyOpenPodiumDisplayProfile(model: THREE.Object3D): void {
    const hiddenNameFragments = [
      'black_wall',
      'object_11',
      'black_lightupper',
      'object_14',
      'light_upper',
      'object_23'
    ]

    model.traverse((obj) => {
      const normalizedName = obj.name.toLowerCase()
      if (hiddenNameFragments.some((fragment) => normalizedName.includes(fragment))) {
        obj.visible = false
        logger.debug('Model', `Open podium occluder hidden: ${obj.name}`)
      }
    })
  }

  /**
   * Sketchfab 导出的科幻平台使用 KHR_materials_pbrSpecularGlossiness。
   * 当前 Three.js GLTFLoader 不直接还原该旧扩展，这里按材质名称提供稳定的 PBR 兜底，
   * 避免平台被渲染成大面积纯白，同时保留低强度灯带质感。
   */
  private applyPlatformMaterialFallbacks(model: THREE.Object3D): void {
    const applied = new Set<THREE.Material>()

    model.traverse((obj) => {
      if (!(obj instanceof THREE.Mesh)) return
      const originalMaterials = Array.isArray(obj.material) ? obj.material : [obj.material]
      const nextMaterials = originalMaterials.map((material) => {
        if (!material.name.toLowerCase().includes('black-wall')) return material
        return new THREE.MeshPhysicalMaterial({
          name: 'AegisDrive_Platform_GlassWall',
          color: 0x89C8E8,
          emissive: 0x041627,
          emissiveIntensity: 0.04,
          transparent: true,
          opacity: 0.26,
          depthWrite: false,
          roughness: 0.12,
          metalness: 0.02,
          transmission: 0.42,
          thickness: 0.9,
          ior: 1.45,
          clearcoat: 0.75,
          clearcoatRoughness: 0.08,
          envMapIntensity: 1.15,
          side: THREE.DoubleSide
        })
      })
      if (nextMaterials.some((material, index) => material !== originalMaterials[index])) {
        obj.material = Array.isArray(obj.material) ? nextMaterials : nextMaterials[0]
      }
      const materials = Array.isArray(obj.material) ? obj.material : [obj.material]
      materials.forEach((material) => {
        if (applied.has(material)) return
        applied.add(material)
        const pbr = material as THREE.MeshPhysicalMaterial
        const name = material.name.toLowerCase()

        if (name.includes('emissive_cyan')) {
          pbr.color?.set(0x00D8FF)
          pbr.emissive?.set(0x00BFEF)
          pbr.emissiveIntensity = 0.42
          pbr.roughness = 0.28
          pbr.metalness = 0.15
        } else if (name.includes('emissive-red')) {
          pbr.color?.set(0xFF355E)
          pbr.emissive?.set(0xA81430)
          pbr.emissiveIntensity = 0.3
          pbr.roughness = 0.42
          pbr.metalness = 0.12
        } else if (name.includes('light-upper')) {
          pbr.color?.set(0x6FB7D6)
          pbr.emissive?.set(0x164D72)
          pbr.emissiveIntensity = 0.22
          pbr.roughness = 0.35
          pbr.metalness = 0.2
        } else if (name.includes('black-wall')) {
          pbr.color?.set(0x89C8E8)
          pbr.emissive?.set(0x041627)
          pbr.emissiveIntensity = 0.04
          pbr.transparent = true
          pbr.opacity = 0.26
          pbr.depthWrite = false
          pbr.roughness = 0.12
          pbr.metalness = 0.02
          pbr.transmission = 0.42
          pbr.thickness = 0.9
          pbr.ior = 1.45
          pbr.clearcoat = 0.75
          pbr.clearcoatRoughness = 0.08
          pbr.envMapIntensity = 1.15
        } else if (name.includes('black-upper')) {
          pbr.color?.set(0x0A1222)
          pbr.emissive?.set(0x031126)
          pbr.emissiveIntensity = 0.05
          pbr.transparent = true
          pbr.opacity = 0.18
          pbr.depthWrite = false
          pbr.roughness = 0.7
          pbr.metalness = 0.18
        } else if (name.includes('black')) {
          pbr.color?.set(0x050812)
          pbr.emissive?.set(0x000000)
          pbr.emissiveIntensity = 0
          pbr.roughness = 0.7
          pbr.metalness = 0.35
        }

        pbr.envMapIntensity = name.includes('glasswall')
          ? Math.max(pbr.envMapIntensity ?? 1.15, 1.15)
          : Math.min(pbr.envMapIntensity ?? 0.8, 0.75)
        material.needsUpdate = true
      })
    })
  }

  /**
   * 将车辆组放置到平台中央台面上。
   * 车辆模型归一化后包围盒底部为 -0.48；Tesla 模型视觉轮胎接触点略高于包围盒底部，
   * 因此增加一个很小的下沉量，让轮胎真正贴住环境底部台子。
   */
  public placeVehicleOnPlatform(
    vehicleGroup: THREE.Object3D,
    platformCenter: THREE.Vector3,
    platformTopY: number
  ): void {
    vehicleGroup.position.set(
      platformCenter.x,
      platformTopY + this.vehicleGroundOffset + this.vehicleTireSettleOffset,
      platformCenter.z
    )
  }

  /**
   * 统一 PBR、阴影、视锥剔除、贴图色彩空间等生产运行默认值。
   */
  private applyProductionDefaults(model: THREE.Object3D): void {
    model.traverse((obj) => {
      if (!(obj instanceof THREE.Mesh)) return
      obj.castShadow = true
      obj.receiveShadow = true
      obj.frustumCulled = true

      const materials = Array.isArray(obj.material) ? obj.material : [obj.material]
      materials.forEach((material) => {
        if ('envMapIntensity' in material) {
          ;(material as THREE.MeshStandardMaterial).envMapIntensity = 1.15
        }
        if ('map' in material) {
          const map = (material as THREE.MeshStandardMaterial).map
          if (map) map.colorSpace = THREE.SRGBColorSpace
        }
      })
    })
  }

  /**
   * 创建默认占位车辆模型（程序化生成）
   * 当真实 GLB 模型不可用时使用
   */
  public createDefaultVehicleModel(): THREE.Group {
    const group = new THREE.Group()
    group.name = 'default_vehicle'

    // 车身（简化为长方体）
    const bodyGeometry = new THREE.BoxGeometry(1.8, 0.8, 4.0)
    const bodyMaterial = new THREE.MeshStandardMaterial({
      color: 0x1A2050,
      metalness: 0.8,
      roughness: 0.2,
      envMapIntensity: 1.0
    })
    const body = new THREE.Mesh(bodyGeometry, bodyMaterial)
    body.position.y = 0.4
    body.castShadow = true
    body.receiveShadow = true
    group.add(body)

    // 车顶
    const roofGeometry = new THREE.BoxGeometry(1.5, 0.6, 2.0)
    const roof = new THREE.Mesh(roofGeometry, bodyMaterial)
    roof.position.y = 1.0
    roof.position.z = -0.2
    roof.castShadow = true
    group.add(roof)

    // 车轮（4 个）
    const wheelGeometry = new THREE.CylinderGeometry(0.35, 0.35, 0.25, 16)
    const wheelMaterial = new THREE.MeshStandardMaterial({
      color: 0x050817,
      metalness: 0.5,
      roughness: 0.7
    })
    const wheelPositions: [number, number, number][] = [
      [-0.9, 0.0, 1.3],
      [0.9, 0.0, 1.3],
      [-0.9, 0.0, -1.3],
      [0.9, 0.0, -1.3]
    ]
    wheelPositions.forEach((pos, i) => {
      const wheel = new THREE.Mesh(wheelGeometry, wheelMaterial)
      wheel.position.set(...pos)
      wheel.rotation.z = Math.PI / 2
      wheel.castShadow = true
      wheel.name = `wheel_${i}`
      group.add(wheel)
    })

    // 车灯（前）
    const headlightGeometry = new THREE.BoxGeometry(0.3, 0.15, 0.05)
    const headlightMaterial = new THREE.MeshStandardMaterial({
      color: 0x00D4FF,
      emissive: 0x00D4FF,
      emissiveIntensity: 0.8
    })
    ;[-0.6, 0.6].forEach((x) => {
      const headlight = new THREE.Mesh(headlightGeometry, headlightMaterial)
      headlight.position.set(x, 0.4, 2.0)
      group.add(headlight)
    })

    // 车灯（后，红色）
    const taillightMaterial = new THREE.MeshStandardMaterial({
      color: 0xFF3366,
      emissive: 0xFF3366,
      emissiveIntensity: 0.6
    })
    ;[-0.6, 0.6].forEach((x) => {
      const taillight = new THREE.Mesh(headlightGeometry, taillightMaterial)
      taillight.position.set(x, 0.4, -2.0)
      group.add(taillight)
    })

    logger.debug('Model', 'Default vehicle model created')
    return group
  }

  /**
   * 创建部件占位模型（程序化生成立方体）
   */
  public createComponentMesh(name: string, color: number = 0x00D4FF): THREE.Mesh {
    const geometry = new THREE.BoxGeometry(0.2, 0.1, 0.15)
    const material = new THREE.MeshStandardMaterial({
      color,
      metalness: 0.6,
      roughness: 0.3,
      emissive: color,
      emissiveIntensity: 0.2,
      transparent: true,
      opacity: 0.85
    })
    const mesh = new THREE.Mesh(geometry, material)
    mesh.name = `component_${name}`
    mesh.castShadow = true
    mesh.receiveShadow = true
    return mesh
  }

  /** 清除缓存 */
  public clearCache(): void {
    this.cache.clear()
    this.requestCache.clear()
  }

  /** 释放资源 */
  public dispose(): void {
    this.cache.forEach((gltf) => {
      gltf.scene.traverse((obj) => {
        if (obj instanceof THREE.Mesh) {
          obj.geometry?.dispose()
          const materials = Array.isArray(obj.material) ? obj.material : [obj.material]
          materials.forEach((material) => {
            Object.values(material).forEach((value) => {
              if (value instanceof THREE.Texture) value.dispose()
            })
            material.dispose()
          })
        }
      })
    })
    this.cache.clear()
    this.requestCache.clear()
    this.loadingCallbacks.clear()
    this.dracoLoader.dispose()
    this.ktx2Loader.dispose()
    logger.debug('Model', 'Disposed')
  }
}
