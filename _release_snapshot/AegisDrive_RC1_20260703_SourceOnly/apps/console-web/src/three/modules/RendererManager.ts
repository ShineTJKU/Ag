import * as THREE from 'three'
import { logger } from '@/utils/logger'
import type { QualityConfig } from '@/three/config/quality.config'

/**
 * 渲染器管理器
 * 负责：渲染器创建、WebGPU/WebGL 自动选择、配置、resize、dispose
 *
 * 实现说明：
 * - 优先尝试 WebGPURenderer（three 0.166+ addons），失败则降级 WebGLRenderer
 * - WebGPURenderer 与 WebGLRenderer API 相似但存在差异（如 render 异步），
 *   本工程以 WebGLRenderer 为主，WebGPU 作为可选增强
 * - 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules，禁止 window.THREE
 */
export class RendererManager {
  private renderer: THREE.WebGLRenderer | null = null
  private canvas: HTMLCanvasElement | null = null
  private qualityConfig: QualityConfig
  private isWebGPU = false

  constructor(qualityConfig: QualityConfig) {
    this.qualityConfig = qualityConfig
  }

  /**
   * 初始化渲染器
   * 优先尝试 WebGPURenderer，失败则降级 WebGLRenderer
   * @param canvas 渲染目标 canvas 元素
   */
  public async init(canvas: HTMLCanvasElement): Promise<void> {
    this.canvas = canvas

    // 尝试 WebGPU
    if (await this.detectWebGPU()) {
      try {
        // three 0.166+ 的 WebGPURenderer 位于 addons，使用动态导入
        const webgpuModule = await import('three/addons/renderers/webgpu/WebGPURenderer.js')
        const WebGPURenderer = webgpuModule.WebGPURenderer ?? webgpuModule.default
        if (!WebGPURenderer) {
          throw new Error('WebGPURenderer export not found')
        }
        const webgpuRenderer = new WebGPURenderer({
          canvas,
          antialias: this.qualityConfig.antialias,
          alpha: false,
          powerPreference: 'high-performance'
        })
        // WebGPURenderer 与 WebGLRenderer API 相似，使用类型断言统一管理
        this.renderer = webgpuRenderer as unknown as THREE.WebGLRenderer
        this.isWebGPU = true
        logger.info('Renderer', 'WebGPU enabled')
      } catch (err) {
        logger.warn('Renderer', 'WebGPU init failed, fallback to WebGL', err)
        this.initWebGLRenderer(canvas)
      }
    } else {
      this.initWebGLRenderer(canvas)
    }

    this.configureRenderer()
  }

  /**
   * 检测 WebGPU 支持
   * @returns 浏览器是否支持 WebGPU 且有可用适配器
   */
  private async detectWebGPU(): Promise<boolean> {
    // 当前大屏依赖 EffectComposer 中的 FXAAShader/OutlinePass/SSAO 等 WebGL
    // ShaderMaterial 后处理。Three.js WebGPU 渲染管线要求 NodeMaterial 兼容链，
    // 否则运行时会出现 "NodeMaterial: Material ShaderMaterial is not compatible"。
    // 因此生产默认选择 WebGLRenderer，待后处理迁移到 WebGPU/TSL 节点链后再开启。
    const enableWebGPU = false
    if (!enableWebGPU) return false

    if (!('gpu' in navigator)) return false
    try {
      const adapter = await (navigator as unknown as { gpu: { requestAdapter: () => Promise<unknown> } }).gpu.requestAdapter()
      return adapter !== null
    } catch {
      return false
    }
  }

  /**
   * 初始化 WebGL 渲染器（降级方案）
   * @param canvas 渲染目标 canvas 元素
   */
  private initWebGLRenderer(canvas: HTMLCanvasElement): void {
    this.renderer = new THREE.WebGLRenderer({
      canvas,
      antialias: this.qualityConfig.antialias,
      alpha: false,
      powerPreference: 'high-performance',
      stencil: false,
      depth: true
    })
    this.isWebGPU = false
    logger.info('Renderer', 'Fallback to WebGL')
  }

  /**
   * 配置渲染器（色彩空间、色调映射、阴影、像素比）
   * 在 WebGPU 路径下，部分属性可能不存在，赋值会被运行时忽略
   */
  private configureRenderer(): void {
    if (!this.renderer) return
    // 色彩空间
    this.renderer.outputColorSpace = THREE.SRGBColorSpace
    // 色调映射：ACES Filmic
    this.renderer.toneMapping = THREE.ACESFilmicToneMapping
    this.renderer.toneMappingExposure = 0.85
    // 阴影
    this.renderer.shadowMap.enabled = this.qualityConfig.shadowMapEnabled
    this.renderer.shadowMap.type = THREE.PCFSoftShadowMap
    // 像素比
    const pixelRatio = Math.min(window.devicePixelRatio, this.qualityConfig.pixelRatioMax)
    this.renderer.setPixelRatio(pixelRatio)
    logger.debug('Renderer', `Pixel ratio: ${pixelRatio}`)
  }

  /**
   * 获取渲染器实例
   * @returns 渲染器实例（WebGLRenderer 或断言为 WebGLRenderer 的 WebGPURenderer）
   * @throws 未初始化时抛出错误
   */
  public getRenderer(): THREE.WebGLRenderer {
    if (!this.renderer) throw new Error('Renderer not initialized')
    return this.renderer
  }

  /**
   * 是否使用 WebGPU
   * @returns 当前是否使用 WebGPURenderer
   */
  public getIsWebGPU(): boolean {
    return this.isWebGPU
  }

  /**
   * 调整渲染器尺寸
   * @param width 宽度（CSS 像素）
   * @param height 高度（CSS 像素）
   */
  public resize(width: number, height: number): void {
    if (!this.renderer) return
    this.renderer.setSize(width, height, false)
  }

  /**
   * 渲染一帧
   * @param scene 场景
   * @param camera 相机
   */
  public render(scene: THREE.Scene, camera: THREE.Camera): void {
    if (!this.renderer) return
    this.renderer.render(scene, camera)
  }

  /**
   * 释放渲染器资源
   * 销毁渲染器并强制丢失上下文，释放 GPU 资源
   */
  public dispose(): void {
    if (this.renderer) {
      this.renderer.dispose()
      // forceContextLoss 仅 WebGLRenderer 存在，WebGPU 路径下安全跳过
      if (typeof this.renderer.forceContextLoss === 'function') {
        this.renderer.forceContextLoss()
      }
      this.renderer = null
    }
    this.canvas = null
    logger.debug('Renderer', 'Disposed')
  }
}
