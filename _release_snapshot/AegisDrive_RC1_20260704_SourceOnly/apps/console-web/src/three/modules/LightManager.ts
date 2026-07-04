import * as THREE from 'three'
import { RoomEnvironment } from 'three/addons/environments/RoomEnvironment.js'
import { SCENE_CONFIG } from '@/three/config/scene.config'
import type { QualityConfig } from '@/three/config/quality.config'
import { logger } from '@/utils/logger'

/**
 * 灯光管理器
 * 负责：环境光、方向光（主光+阴影）、补光、轮廓光、HDR Environment、PMREM
 *
 * 灯光组成：
 * - AmbientLight：环境光，提供基础亮度
 * - DirectionalLight（主光）：带阴影的方向光，模拟太阳
 * - PointLight（补光）：科技蓝色调，增强未来感
 * - PointLight（轮廓光）：红色调，勾勒边缘
 * - Environment：HDR 环境贴图（PMREM），提供反射与间接光照
 */
export class LightManager {
  private ambientLight: THREE.AmbientLight
  private mainLight: THREE.DirectionalLight
  private fillLight: THREE.PointLight
  private rimLight: THREE.PointLight
  private pmremGenerator: THREE.PMREMGenerator | null = null
  private environmentTexture: THREE.Texture | null = null
  private qualityConfig: QualityConfig

  /**
   * @param scene 目标场景
   * @param renderer 渲染器（用于 PMREM 生成）
   * @param qualityConfig 渲染质量配置
   */
  constructor(scene: THREE.Scene, renderer: THREE.WebGLRenderer, qualityConfig: QualityConfig) {
    this.qualityConfig = qualityConfig

    // 环境光
    this.ambientLight = new THREE.AmbientLight(
      SCENE_CONFIG.ambientLightColor,
      SCENE_CONFIG.ambientLightIntensity
    )
    scene.add(this.ambientLight)

    // 主方向光（带阴影）
    this.mainLight = new THREE.DirectionalLight(
      SCENE_CONFIG.mainLightColor,
      SCENE_CONFIG.mainLightIntensity
    )
    this.mainLight.position.set(...SCENE_CONFIG.mainLightPosition)
    this.configureShadows()
    scene.add(this.mainLight)

    // 补光（科技蓝）
    this.fillLight = new THREE.PointLight(
      SCENE_CONFIG.fillLightColor,
      SCENE_CONFIG.fillLightIntensity,
      20
    )
    this.fillLight.position.set(...SCENE_CONFIG.fillLightPosition)
    scene.add(this.fillLight)

    // 轮廓光（红色调）
    this.rimLight = new THREE.PointLight(
      SCENE_CONFIG.rimLightColor,
      SCENE_CONFIG.rimLightIntensity,
      15
    )
    this.rimLight.position.set(...SCENE_CONFIG.rimLightPosition)
    scene.add(this.rimLight)

    // HDR 环境
    this.setupEnvironment(scene, renderer)
  }

  /**
   * 配置主光阴影
   * 根据质量配置决定是否启用阴影，并设置阴影相机范围与偏移
   */
  private configureShadows(): void {
    if (!this.qualityConfig.shadowMapEnabled) return
    this.mainLight.castShadow = true
    this.mainLight.shadow.mapSize.width = this.qualityConfig.shadowMapSize
    this.mainLight.shadow.mapSize.height = this.qualityConfig.shadowMapSize
    this.mainLight.shadow.camera.near = SCENE_CONFIG.mainLightShadow.cameraNear
    this.mainLight.shadow.camera.far = SCENE_CONFIG.mainLightShadow.cameraFar
    this.mainLight.shadow.camera.left = SCENE_CONFIG.mainLightShadow.cameraLeft
    this.mainLight.shadow.camera.right = SCENE_CONFIG.mainLightShadow.cameraRight
    this.mainLight.shadow.camera.top = SCENE_CONFIG.mainLightShadow.cameraTop
    this.mainLight.shadow.camera.bottom = SCENE_CONFIG.mainLightShadow.cameraBottom
    this.mainLight.shadow.bias = SCENE_CONFIG.mainLightShadow.bias
    this.mainLight.shadow.radius = 4
  }

  /**
   * 设置 HDR 环境（PMREM）
   * 优先加载自定义 HDRI，否则使用程序化生成的 RoomEnvironment
   * @param scene 目标场景
   * @param renderer 渲染器
   */
  private setupEnvironment(scene: THREE.Scene, renderer: THREE.WebGLRenderer): void {
    this.pmremGenerator = new THREE.PMREMGenerator(renderer)
    this.pmremGenerator.compileEquirectangularShader()

    if (SCENE_CONFIG.hdrEnvironmentUrl) {
      // 加载自定义 HDRI
      const loader = new THREE.TextureLoader()
      loader.load(SCENE_CONFIG.hdrEnvironmentUrl, (texture) => {
        if (!this.pmremGenerator) return
        this.environmentTexture = this.pmremGenerator.fromEquirectangular(texture).texture
        scene.environment = this.environmentTexture
        texture.dispose()
        logger.debug('Light', 'HDR environment loaded')
      })
    } else {
      // 使用 RoomEnvironment（程序化生成）
      const roomEnv = new RoomEnvironment()
      this.environmentTexture = this.pmremGenerator.fromScene(roomEnv, 0.04).texture
      scene.environment = this.environmentTexture
      logger.debug('Light', 'RoomEnvironment applied')
    }
  }

  /**
   * 获取主光（用于阴影调试）
   * @returns 主方向光实例
   */
  public getMainLight(): THREE.DirectionalLight {
    return this.mainLight
  }

  /**
   * 设置环境光强度
   * @param intensity 环境光强度
   */
  public setAmbientIntensity(intensity: number): void {
    this.ambientLight.intensity = intensity
  }

  /**
   * 释放资源
   * 销毁环境贴图与 PMREM 生成器
   */
  public dispose(): void {
    this.environmentTexture?.dispose()
    this.pmremGenerator?.dispose()
    logger.debug('Light', 'Disposed')
  }
}
