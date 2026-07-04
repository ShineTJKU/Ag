import * as THREE from 'three'
import { EffectComposer } from 'three/addons/postprocessing/EffectComposer.js'
import { RenderPass } from 'three/addons/postprocessing/RenderPass.js'
import { UnrealBloomPass } from 'three/addons/postprocessing/UnrealBloomPass.js'
import { OutlinePass } from 'three/addons/postprocessing/OutlinePass.js'
import { OutputPass } from 'three/addons/postprocessing/OutputPass.js'
import { ShaderPass } from 'three/addons/postprocessing/ShaderPass.js'
import { FXAAShader } from 'three/addons/shaders/FXAAShader.js'
import { SMAAPass } from 'three/addons/postprocessing/SMAAPass.js'
import { SSAOPass } from 'three/addons/postprocessing/SSAOPass.js'
import { POST_PROCESSING_CONFIG } from '@/three/config/scene.config'
import type { QualityConfig } from '@/three/config/quality.config'
import { logger } from '@/utils/logger'

/**
 * 后处理管理器
 * 负责：EffectComposer 链式管理、Bloom、Outline、FXAA/SMAA、SSAO
 *
 * 实现说明：
 * - 按 RenderPass → Bloom → SSAO → Outline → FXAA/SMAA → Output 顺序构建 Pass 链
 * - Bloom 与 SSAO 受全局配置与质量档位双重控制
 * - OutlinePass 用于部件高亮，通过 selectedObjects 动态设置
 * - 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules，禁止 window.THREE
 */
export class EffectManager {
  public enabled: boolean = true
  private composer!: EffectComposer
  private renderPass!: RenderPass
  private bloomPass: UnrealBloomPass | null = null
  private outlinePass!: OutlinePass
  private fxaaPass: ShaderPass | null = null
  private smaaPass: SMAAPass | null = null
  private ssaoPass: SSAOPass | null = null
  private outputPass!: OutputPass
  private qualityConfig: QualityConfig

  constructor(
    renderer: THREE.WebGLRenderer,
    scene: THREE.Scene,
    camera: THREE.Camera,
    width: number,
    height: number,
    qualityConfig: QualityConfig
  ) {
    this.qualityConfig = qualityConfig

    try {
      this.composer = new EffectComposer(renderer)
      this.composer.setPixelRatio(renderer.getPixelRatio())
      this.composer.setSize(width, height)

      // RenderPass（必需）
      this.renderPass = new RenderPass(scene, camera)
      this.composer.addPass(this.renderPass)

      // Bloom — UnrealBloomPass 为节点/流光提供辉光效果
      if (POST_PROCESSING_CONFIG.bloom.enabled && qualityConfig.bloom.enabled) {
        this.bloomPass = new UnrealBloomPass(
          new THREE.Vector2(width, height),
          qualityConfig.bloom.strength,
          qualityConfig.bloom.radius,
          qualityConfig.bloom.threshold
        )
        this.composer.addPass(this.bloomPass)
      }

      // SSAO（按需）
      if (POST_PROCESSING_CONFIG.ssao.enabled && qualityConfig.ssao.enabled) {
        this.ssaoPass = new SSAOPass(scene, camera, width, height)
        this.ssaoPass.kernelRadius = qualityConfig.ssao.radius
        this.ssaoPass.minDistance = 0.001
        this.ssaoPass.maxDistance = 0.1
        this.composer.addPass(this.ssaoPass)
      }

      // Outline（用于部件高亮）
      this.outlinePass = new OutlinePass(
        new THREE.Vector2(width, height),
        scene,
        camera
      )
      this.outlinePass.edgeStrength = POST_PROCESSING_CONFIG.outline.edgeStrength
      this.outlinePass.edgeGlow = POST_PROCESSING_CONFIG.outline.edgeGlow
      this.outlinePass.edgeThickness = POST_PROCESSING_CONFIG.outline.edgeThickness
      this.outlinePass.visibleEdgeColor.set(POST_PROCESSING_CONFIG.outline.visibleEdgeColor)
      this.outlinePass.hiddenEdgeColor.set(POST_PROCESSING_CONFIG.outline.hiddenEdgeColor)
      this.composer.addPass(this.outlinePass)

      // FXAA / SMAA: 高/中档允许两者叠加，先做快速边缘平滑，再用 SMAA 改善几何边缘。
      if (qualityConfig.fxaa) {
        this.fxaaPass = new ShaderPass(FXAAShader)
        const pixelRatio = renderer.getPixelRatio()
        this.fxaaPass.material.uniforms['resolution'].value.set(
          1 / (width * pixelRatio),
          1 / (height * pixelRatio)
        )
        this.composer.addPass(this.fxaaPass)
      }
      if (qualityConfig.smaa) {
        const pixelRatio = renderer.getPixelRatio()
        this.smaaPass = new SMAAPass()
        this.smaaPass.setSize(width * pixelRatio, height * pixelRatio)
        this.composer.addPass(this.smaaPass)
      }

      // Output Pass（色调映射输出）
      this.outputPass = new OutputPass()
      this.composer.addPass(this.outputPass)

      logger.info('Effect', `Initialized (bloom=${!!this.bloomPass}, ssao=${!!this.ssaoPass}, fxaa=${qualityConfig.fxaa})`)
    } catch (err) {
      this.enabled = false
      logger.warn('Effect', 'Post-processing init failed, falling back to minimal composer', err)

      // 创建最小化的 composer（仅 RenderPass）
      try {
        this.composer = new EffectComposer(renderer)
        this.composer.setPixelRatio(renderer.getPixelRatio())
        this.composer.setSize(width, height)
        this.renderPass = new RenderPass(scene, camera)
        this.composer.addPass(this.renderPass)
      } catch {
        // 连最小 composer 也失败，render() 将直接跳过
      }
    }
  }

  /** 渲染一帧 */
  public render(): void {
    if (!this.enabled || !this.composer) return
    this.composer.render()
  }

  /**
   * 设置高亮部件
   * @param objects 需要高亮的 Object3D 数组
   */
  public setOutline(objects: THREE.Object3D[]): void {
    if (!this.outlinePass) return
    this.outlinePass.selectedObjects = objects
  }

  /** 清除高亮 */
  public clearOutline(): void {
    if (!this.outlinePass) return
    this.outlinePass.selectedObjects = []
  }

  /**
   * resize 更新后处理尺寸
   * @param width 宽度（CSS 像素）
   * @param height 高度（CSS 像素）
   * @param pixelRatio 像素比
   */
  public resize(width: number, height: number, pixelRatio: number): void {
    if (!this.composer) return
    this.composer.setPixelRatio(pixelRatio)
    this.composer.setSize(width, height)
    this.bloomPass?.setSize(width, height)
    this.outlinePass?.setSize(width, height)
    this.ssaoPass?.setSize(width, height)
    if (this.fxaaPass) {
      this.fxaaPass.material.uniforms['resolution'].value.set(
        1 / (width * pixelRatio),
        1 / (height * pixelRatio)
      )
    }
    this.smaaPass?.setSize(width * pixelRatio, height * pixelRatio)
  }

  /** 释放资源 */
  public dispose(): void {
    this.composer?.dispose()
    logger.debug('Effect', 'Disposed')
  }
}
