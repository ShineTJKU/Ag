/**
 * SceneManager — 场景管理器
 *
 * 职责：
 * - Scene 创建、Fog、背景、层级管理
 * - 全息地面网格（GridHelper + 呼吸脉冲）
 * - 增强舞台点光源：呼吸效果 0.5±0.15
 * - 阶段反应灯光：根据 TrustFlow phase 改变灯光颜色色调
 *
 * 层级结构：
 *   scene
 *     └─ root
 *          ├─ hologramGrid          （全息地面网格）
 *          ├─ vehicle
 *          │    ├─ components       （车辆部件）
 *          │    └─ hotspots         （交互热点）
 *          ├─ particles             （粒子效果）
 *          └─ cityRoadDemoRoot      （城市道路数字孪生测试场）
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules import，禁止 window.THREE
 */
import * as THREE from 'three'
import { logger } from '@/utils/logger'
import { CityRoadDemoSceneManager } from './CityRoadDemoSceneManager'
import { PHASE_COLORS } from './DemoNodeFactory'
import type { TrustFlowPhase } from '@/three/config/demoScene.config'

export class SceneManager {
  private scene: THREE.Scene
  private rootGroup: THREE.Group
  private vehicleGroup: THREE.Group
  private componentsGroup: THREE.Group
  private hotspotsGroup: THREE.Group
  private particlesGroup: THREE.Group
  private cityRoadDemoManager: CityRoadDemoSceneManager
  private readonly maxTextureAnisotropy: number

  /** 舞台四角点光源 */
  private sceneAccentLights: THREE.PointLight[] = []

  /** 全息地面网格 */
  private hologramGrid: THREE.GridHelper | null = null

  /** 当前阶段（用于检测阶段切换） */
  private currentPhase: string | null = null

  constructor(renderer?: THREE.WebGLRenderer) {
    this.scene = new THREE.Scene()
    this.maxTextureAnisotropy = renderer?.capabilities.getMaxAnisotropy() ?? 8
    this.rootGroup = new THREE.Group()
    this.vehicleGroup = new THREE.Group()
    this.componentsGroup = new THREE.Group()
    this.hotspotsGroup = new THREE.Group()
    this.particlesGroup = new THREE.Group()
    this.cityRoadDemoManager = new CityRoadDemoSceneManager()

    // 命名
    this.rootGroup.name = 'root'
    this.vehicleGroup.name = 'vehicle'
    this.componentsGroup.name = 'components'
    this.hotspotsGroup.name = 'hotspots'
    this.particlesGroup.name = 'particles'

    // 层级
    this.vehicleGroup.add(this.componentsGroup)
    this.vehicleGroup.add(this.hotspotsGroup)
    this.rootGroup.add(this.cityRoadDemoManager.getRoot())
    this.rootGroup.add(this.vehicleGroup)
    this.rootGroup.add(this.particlesGroup)
    this.scene.add(this.rootGroup)

    this.configureScene()
    this.createAccentLights()
    this.createHologramGrid()
  }

  /**
   * 配置场景背景与雾
   */
  private configureScene(): void {
    // 纯色背景 — 干净不糊
    this.scene.background = new THREE.Color(0x050a14)
    // 轻雾 — 仅远距离淡出，不影响中前景清晰度
    this.scene.fog = new THREE.FogExp2(0x050a14, 0.0015)
  }

  /**
   * 创建舞台四角点光源，增强数字孪生氛围
   */
  private createAccentLights(): void {
    const lightPositions: [number, number, number][] = [
      [-22, 6.4, -22],
      [18, 5.8, -12],
      [-16, 4.8, 18],
      [20, 5.4, 24]
    ]
    lightPositions.forEach((position) => {
      const light = new THREE.PointLight(0x38c8ef, 0.22, 28, 2)
      light.position.set(...position)
      this.sceneAccentLights.push(light)
      this.rootGroup.add(light)
    })
  }

  /**
   * 创建全息地面网格
   * 在 root 下添加 GridHelper，呼吸脉冲随时间变化
   */
  private createHologramGrid(): void {
    const grid = new THREE.GridHelper(80, 40, 0x59d9f6, 0x0a3548)
    grid.name = 'hologramBaseGrid'

    // 设置材质为半透明、不写入深度
    const materials = Array.isArray(grid.material) ? grid.material : [grid.material]
    materials.forEach((mat) => {
      const lineMat = mat as THREE.LineBasicMaterial
      lineMat.transparent = true
      lineMat.opacity = 0.06
      lineMat.depthWrite = false
    })

    grid.position.y = -0.2
    this.hologramGrid = grid
    this.rootGroup.add(grid)
    logger.debug('Scene', 'Hologram base grid created')
  }

  /**
   * 获取场景
   * @returns THREE.Scene 实例
   */
  public getScene(): THREE.Scene {
    return this.scene
  }

  /**
   * 获取根 Group
   * @returns root 层级 Group
   */
  public getRoot(): THREE.Group {
    return this.rootGroup
  }

  /**
   * 获取车辆 Group
   * @returns vehicle 层级 Group
   */
  public getVehicleGroup(): THREE.Group {
    return this.vehicleGroup
  }

  /**
   * 获取城市道路演示场景管理器
   */
  public getCityRoadDemoManager(): CityRoadDemoSceneManager {
    return this.cityRoadDemoManager
  }

  /**
   * 获取部件 Group
   * @returns components 层级 Group
   */
  public getComponentsGroup(): THREE.Group {
    return this.componentsGroup
  }

  /**
   * 获取热点 Group
   * @returns hotspots 层级 Group
   */
  public getHotspotsGroup(): THREE.Group {
    return this.hotspotsGroup
  }

  /**
   * 获取粒子 Group
   * @returns particles 层级 Group
   */
  public getParticlesGroup(): THREE.Group {
    return this.particlesGroup
  }

  /**
   * 更新 OTA 进度的可视化展示
   */
  public setOtaProgress(_progress: number | null): void {
    // 当前无 OTA 进度环组件，保留接口供未来扩展
  }

  /**
   * 每帧更新舞台点光源呼吸效果与全息网格脉冲
   * @param time 当前时间（秒）
   * @param phase 当前 TrustFlow 阶段（可选，用于阶段切换检测）
   */
  public update(time: number, phase?: string): void {
    // 温和呼吸效果：0.22 ± 0.05
    this.sceneAccentLights.forEach((light, index) => {
      light.intensity = 0.22 + Math.sin(time * 0.9 + index) * 0.05
    })

    // 全息网格呼吸脉冲
    if (this.hologramGrid) {
      const materials = Array.isArray(this.hologramGrid.material)
        ? this.hologramGrid.material
        : [this.hologramGrid.material]
      materials.forEach((mat) => {
        const lineMat = mat as THREE.LineBasicMaterial
        lineMat.opacity = 0.05 + Math.sin(time * 0.8) * 0.02
      })
    }

    // 阶段切换检测
    if (phase && phase !== this.currentPhase) {
      this.updatePhaseLighting(phase)
      this.currentPhase = phase
    }
  }

  /**
   * 更新阶段反应灯光
   * 根据 TrustFlow phase 改变舞台点光源颜色色调
   *
   * @param phase TrustFlow 阶段名称
   */
  public updatePhaseLighting(phase: string): void {
    const colorHex = PHASE_COLORS[phase as TrustFlowPhase] ?? 0x59d9f6
    const color = new THREE.Color(colorHex)
    const lightColor = new THREE.Color(phase.includes('ATTACK') ? 0x8fdfff : colorHex)
    this.sceneAccentLights.forEach((light) => {
      light.color.copy(lightColor)
    })

    // 全息网格保留阶段语义色；攻击阶段不再把全局灯光染红，避免主车车身被误读为攻击车辆。
    if (this.hologramGrid) {
      const materials = Array.isArray(this.hologramGrid.material)
        ? this.hologramGrid.material
        : [this.hologramGrid.material]
      materials.forEach((mat) => {
        const lineMat = mat as THREE.LineBasicMaterial
        // GridHelper 使用 vertexColors，颜色在几何体顶点上
        // 这里我们通过修改 material.color 来影响整体色调
        lineMat.color.copy(color)
      })
    }

    logger.debug('Scene', `Phase lighting updated: ${phase} (#${colorHex.toString(16).padStart(6, '0')})`)
  }

  /**
   * 添加对象到场景
   * @param object 待添加的 3D 对象
   */
  public add(object: THREE.Object3D): void {
    this.scene.add(object)
  }

  /**
   * 移除对象
   * @param object 待移除的 3D 对象
   */
  public remove(object: THREE.Object3D): void {
    this.scene.remove(object)
  }

  /**
   * 按 name 查找对象
   * @param name 对象名称
   * @returns 匹配的对象，未找到返回 null
   */
  public findByName(name: string): THREE.Object3D | null {
    return this.scene.getObjectByName(name) ?? null
  }

  /**
   * 按 userData.type 查找对象
   * @param type userData.type 标识
   * @returns 所有匹配的对象数组
   */
  public findByType(type: string): THREE.Object3D[] {
    const results: THREE.Object3D[] = []
    this.scene.traverse((obj) => {
      if (obj.userData.type === type) results.push(obj)
    })
    return results
  }

  /**
   * 释放资源
   */
  public dispose(): void {
    this.cityRoadDemoManager.dispose()
    this.scene.traverse((obj) => {
      if (obj instanceof THREE.Mesh) {
        obj.geometry?.dispose()
        if (Array.isArray(obj.material)) {
          obj.material.forEach((m) => m.dispose())
        } else {
          obj.material?.dispose()
        }
      }
    })
    this.sceneAccentLights = []
    this.hologramGrid = null
    logger.debug('Scene', 'Disposed')
  }
}
