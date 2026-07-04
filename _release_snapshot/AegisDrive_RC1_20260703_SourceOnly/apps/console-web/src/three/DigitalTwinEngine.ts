/**
 * DigitalTwinEngine - Three.js 数字孪生引擎主入口
 *
 * 职责：
 * - 按依赖顺序统一初始化 11 个 Manager
 * - 驱动 requestAnimationFrame 渲染循环
 * - 管理引擎生命周期（init / start / stop / dispose）
 * - 桥接 Pinia Store（scene.store）与 Vue 组件
 * - 支持 Visibility Pause（页面隐藏时暂停渲染）
 *
 * 初始化顺序（存在依赖关系，不可调整）：
 *   1. RendererManager  → 创建渲染器（WebGPU 优先，降级 WebGL）
 *   2. SceneManager     → 创建场景与层级（root → vehicle → components/hotspots/particles）
 *   3. CameraManager    → 创建 PerspectiveCamera 与 OrbitControls
 *   4. LightManager     → 创建灯光 + HDR 环境（依赖 scene + renderer）
 *   5. ModelManager     → 创建模型加载器（依赖 renderer），生成默认车辆模型
 *   6. HotspotManager   → 创建热点 + CSS2D 标签层（依赖 scene + container）
 *   7. ParticleManager  → 创建粒子系统（依赖 scene）
 *   8. AnimationManager → 创建动画管理器（依赖 cameraManager），注入 hotspot/particle 依赖
 *   9. EffectManager    → 创建后处理链 EffectComposer（依赖 renderer + scene + camera）
 *  10. EventManager     → 创建 Raycaster 事件系统（依赖 canvas + camera + hotspot + camera + effect）
 *  11. DataMapper       → 创建数据映射器（依赖 hotspot + particle）
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules import，禁止 window.THREE
 */
import * as THREE from 'three'
import { RendererManager } from '@/three/modules/RendererManager'
import { SceneManager } from '@/three/modules/SceneManager'
import { CameraManager } from '@/three/modules/CameraManager'
import { LightManager } from '@/three/modules/LightManager'
import { ModelManager } from '@/three/modules/ModelManager'
import { MaterialManager } from '@/three/modules/MaterialManager'
import { HotspotManager } from '@/three/modules/HotspotManager'
import { ParticleManager } from '@/three/modules/ParticleManager'
import { AnimationManager } from '@/three/modules/AnimationManager'
import { EffectManager } from '@/three/modules/EffectManager'
import { EventManager } from '@/three/modules/EventManager'
import { DataMapper } from '@/three/modules/DataMapper'
import { TrustFlowAnimationManager, type PhaseFocus } from '@/three/modules/TrustFlowAnimationManager'
import { DemoModeManager, type DemoMode, type DemoPhaseState } from '@/three/modules/DemoModeManager'
import { getQualityConfig, type QualityConfig } from '@/three/config/quality.config'
import type { TrustFlowPhase } from '@/three/config/demoScene.config'
import { TRUST_FLOW_PHASES } from '@/three/config/demoScene.config'
import { evaluateDevicePerf } from '@/utils/perf'
import { logger } from '@/utils/logger'
import { useSceneStore } from '@/stores/scene.store'
import type { ComponentType } from '@/types/three'

const VEHICLE_MODEL_URL = '/models/tesla_model_y/scene.gltf'

/** Pinia scene.store 实例类型 */
type SceneStore = ReturnType<typeof useSceneStore>

export class DigitalTwinEngine {
  // ============ Manager 引用 ============

  /**
   * 阶段 → 域映射
   * 用于按域分组控制相机飞行：只在域切换时移动相机，域内阶段切换不动相机
   * 域划分：idle / cloud / vehicle / blockchain / complete
   * 将 13 次镜头飞行减少到 5 次
   */
  private static readonly PHASE_DOMAINS: Record<
    TrustFlowPhase,
    'cloud' | 'vehicle' | 'blockchain' | 'idle' | 'complete'
  > = {
    IDLE: 'idle',
    RELEASE_PACKAGE_PREP: 'cloud',
    FIRMWARE_RELEASE_ONCHAIN: 'blockchain',
    OTA_ACCESS_GRANT_ONCHAIN: 'blockchain',
    RELEASE_PUBLISH_CONFIRMED: 'cloud',
    MANIFEST_CHUNKS_DOWNLOAD: 'cloud',
    GATEWAY_CHAIN_RELEASE_QUERY: 'blockchain',
    GATEWAY_RELEASE_HASH_VERIFY: 'blockchain',
    GATEWAY_GRANT_QUERY: 'blockchain',
    GATEWAY_GRANT_VERIFY: 'blockchain',
    KEY_GRANT_DECRYPT_VERIFY: 'cloud',
    AB_SLOT_STAGE: 'vehicle',
    BOOT_ACTIVATE_VERIFY: 'vehicle',
    INSTALL_REPORT_ATTESTATION: 'vehicle',
    EVIDENCE_HASH_CHAIN: 'blockchain',
    MERKLE_ROOT_BUILD: 'blockchain',
    BESU_ANCHOR: 'blockchain',
    AUDIT_TRACE: 'blockchain',
    COMPLETE: 'complete'
  }

  /** 上一帧的域（用于检测域切换） */
  private prevDomain: string | null = null
  /** 上一次相机聚焦键：OTA 按域，V2X/DK 按阶段，避免同一阶段重复 flyTo。 */
  private prevCameraFocusKey: string | null = null
  private rendererManager: RendererManager | null = null
  private sceneManager: SceneManager | null = null
  private cameraManager: CameraManager | null = null
  private lightManager: LightManager | null = null
  private modelManager: ModelManager | null = null
  private materialManager: MaterialManager | null = null
  private hotspotManager: HotspotManager | null = null
  private particleManager: ParticleManager | null = null
  private animationManager: AnimationManager | null = null
  private effectManager: EffectManager | null = null
  private eventManager: EventManager | null = null
  private dataMapper: DataMapper | null = null
  private trustFlowAnimationManager: TrustFlowAnimationManager | null = null
  private demoModeManager: DemoModeManager | null = null

  // ============ 引擎状态 ============
  private qualityConfig: QualityConfig | null = null
  private sceneStore: SceneStore | null = null
  private canvas: HTMLCanvasElement | null = null
  private container: HTMLElement | null = null
  private initialized = false

  // ============ 渲染循环状态 ============
  private rafId: number | null = null
  private isRunning = false
  private wasRunningBeforeHidden = false

  // ============ Store 命令追踪 ============
  private prevFlowStepNonce = 0
  private prevDomainJumpNonce = 0

  // ============ ResizeObserver ============
  private resizeObserver: ResizeObserver | null = null

  // ============ 外部事件回调 ============
  /** 部件点击回调（由 EventManager 触发，同时更新 Store） */
  public onComponentClick?: (type: ComponentType) => void
  /** 部件悬停回调（由 EventManager 触发，同时更新 Store） */
  public onComponentHover?: (type: ComponentType | null) => void

  /**
   * 初始化引擎：按依赖顺序创建 11 个 Manager
   *
   * @param canvas 渲染目标 canvas 元素
   * @param container 容器元素（用于 CSS2D 标签层挂载与尺寸测量）
   * @throws 初始化失败时抛出错误，已创建的资源会被逆序释放
   */
  public async init(canvas: HTMLCanvasElement, container: HTMLElement): Promise<void> {
    if (this.initialized) {
      logger.warn('Engine', 'Already initialized, skipping')
      return
    }

    this.canvas = canvas
    this.container = container

    // 评估设备性能，选择质量档位
    const perf = evaluateDevicePerf()
    this.qualityConfig = getQualityConfig(perf.level)
    logger.info('Engine', `Quality: ${perf.level} (score=${perf.score}, gpu=${perf.gpu})`)

    // 获取 Pinia Store（可选，失败不阻塞初始化）
    try {
      this.sceneStore = useSceneStore()
      this.sceneStore.setQualityLevel(perf.level)
    } catch (err) {
      logger.warn('Engine', 'SceneStore unavailable, store sync disabled', err)
    }

    const width = container.clientWidth || window.innerWidth
    const height = container.clientHeight || window.innerHeight

    try {
      // 1. RendererManager — 创建渲染器
      this.rendererManager = new RendererManager(this.qualityConfig)
      await this.rendererManager.init(canvas)

      // 2. SceneManager — 创建场景与层级
      this.sceneManager = new SceneManager(this.rendererManager.getRenderer())

      // 3. CameraManager — 创建相机，绑定 OrbitControls 到 canvas
      this.cameraManager = new CameraManager(width / height)
      this.cameraManager.init(canvas)

      // 4. LightManager — 创建灯光与 HDR 环境（依赖 scene + renderer）
      this.lightManager = new LightManager(
        this.sceneManager.getScene(),
        this.rendererManager.getRenderer(),
        this.qualityConfig
      )

      // 5. ModelManager — 创建模型加载器，加载车辆模型直落城市道路路面
      this.modelManager = new ModelManager(this.rendererManager.getRenderer())
      this.materialManager = new MaterialManager()
      this.sceneStore?.setBootStage('scan')
      this.sceneStore?.setBootProgress(8)

      const vehicleResult = await this.modelManager.createVehicleModel(
        VEHICLE_MODEL_URL,
        ({ progress }) => {
          const bootProgress = 8 + Math.round(progress * 46)
          this.sceneStore?.setBootProgress(Math.min(54, bootProgress))
        }
      )
      const vehicleModel = vehicleResult.object
      this.sceneManager.getVehicleGroup().add(vehicleModel)
      this.sceneManager.getCityRoadDemoManager().attachVehicle(this.sceneManager.getVehicleGroup())
      this.cameraManager.setFollowTarget(this.sceneManager.getVehicleGroup())
      this.sceneStore?.setBootProgress(52)

      // 城市道路环境模型已移除 — 场景以全息地面网格 + 安全节点为主，视觉更干净
      this.sceneManager.getCityRoadDemoManager().buildDemoNodes()
      this.sceneStore?.setBootProgress(68)

      // 6. HotspotManager — 创建热点与 CSS2D 标签层（依赖 scene + container）
      this.hotspotManager = new HotspotManager(
        this.sceneManager.getScene(),
        this.sceneManager.getHotspotsGroup(),
        container
      )
      this.hotspotManager.createHotspots()

      // 7. ParticleManager — 创建粒子系统（依赖 scene）
      this.particleManager = new ParticleManager(
        this.sceneManager.getScene(),
        this.sceneManager.getParticlesGroup()
      )

      // 8. AnimationManager — 创建动画管理器，注入 hotspot/particle 依赖
      this.animationManager = new AnimationManager(this.cameraManager)
      this.animationManager.setHotspotManager(this.hotspotManager)
      this.animationManager.setParticleManager(this.particleManager)
      if (vehicleResult.gltf?.animations.length) {
        this.animationManager.registerGltfAnimations(
          'vehicle',
          vehicleModel,
          vehicleResult.gltf.animations
        )
      }

      // 9. EffectManager — 创建后处理链（依赖 renderer + scene + camera）
      try {
        this.effectManager = new EffectManager(
          this.rendererManager.getRenderer(),
          this.sceneManager.getScene(),
          this.cameraManager.getCamera(),
          width,
          height,
          this.qualityConfig
        )
      } catch (err) {
        this.effectManager = null
        logger.warn('Engine', 'EffectManager init failed, engine will render without post-processing', err)
      }

      // 10. EventManager — 创建 Raycaster 事件系统
      this.eventManager = new EventManager(
        canvas,
        this.cameraManager.getCamera(),
        this.hotspotManager,
        this.cameraManager,
        this.effectManager
      )
      this.wireEventCallbacks()

      // 11. DataMapper — 创建数据映射器（依赖 hotspot + particle）
      this.dataMapper = new DataMapper(this.hotspotManager, this.particleManager, this.sceneManager)
      this.demoModeManager = new DemoModeManager()
      const tfManager = this.demoModeManager.getTrustFlowManager()
      this.trustFlowAnimationManager = tfManager
      tfManager.reset()
      tfManager.onPhaseEnter = (phase: TrustFlowPhase): void => {
        this.handlePhaseEnter(phase)
      }
      this.demoModeManager.onPhaseChange = (state: DemoPhaseState): void => {
        this.handleDemoPhaseEnter(state)
      }
      this.demoModeManager.onModeChange = (): void => {
        // 模式切换时清理所有粒子系统与流光线，
        // 防止上一模式的 OTA flowPath 线条残留到新模式
        this.particleManager?.clearAll()
      }

      // 监听 Store 模式切换 + 流程控制
      if (this.sceneStore) {
        this.prevFlowStepNonce = this.sceneStore.flowStepNonce
        this.prevDomainJumpNonce = this.sceneStore.domainJumpNonce

        this.sceneStore.$subscribe((_, state) => {
          // 模式切换
          if (state.demoMode !== this.demoModeManager?.getMode()) {
            this.demoModeManager?.setMode(state.demoMode)
          }

          // 播放/暂停控制
          const shouldBePaused = state.flowPlaybackState !== 'playing'
          if (this.demoModeManager && this.demoModeManager.isPaused() !== shouldBePaused) {
            this.demoModeManager.setPaused(shouldBePaused)
          }

          // 速度控制
          if (this.demoModeManager && this.demoModeManager.getSpeedMultiplier() !== state.flowSpeed) {
            this.demoModeManager.setSpeedMultiplier(state.flowSpeed)
          }

          // 步进命令（nonce 变化触发）
          if (state.flowStepNonce !== this.prevFlowStepNonce) {
            this.prevFlowStepNonce = state.flowStepNonce
            if (state.flowStepDirection === 'forward') {
              this.demoModeManager?.stepForward()
            } else {
              this.demoModeManager?.stepBackward()
            }
          }

          // 域跳转命令（nonce 变化触发）
          if (state.domainJumpNonce !== this.prevDomainJumpNonce) {
            this.prevDomainJumpNonce = state.domainJumpNonce
            if (state.domainJumpTarget) {
              this.demoModeManager?.jumpToDomain(state.domainJumpTarget)
            }
          }
        })
      }

      this.startBootTimeline()

      // 初始 resize 确保所有 Manager 尺寸一致
      this.resize(width, height)

      // 注册 visibility 与 resize 监听
      this.setupVisibilityListener()
      this.setupResizeObserver(container)

      this.initialized = true
      this.sceneStore?.setInitialized(true)
      this.sceneStore?.setBootProgress(100)
      logger.info('Engine', 'DigitalTwinEngine initialized successfully')
    } catch (err) {
      logger.error('Engine', 'Initialization failed, disposing partial resources', err)
      this.dispose()
      throw err
    }
  }

  /**
   * 将 EventManager 的点击/悬停回调桥接到 Store 与引擎外部回调
   * EventManager 触发事件时：先更新 Store，再调用外部注册的回调
   */
  private wireEventCallbacks(): void {
    if (!this.eventManager) return
    this.eventManager.onComponentClick = (type: ComponentType): void => {
      this.sceneStore?.selectComponent(type)
      this.onComponentClick?.(type)
    }
    this.eventManager.onComponentHover = (type: ComponentType | null): void => {
      this.sceneStore?.hoverComponent(type)
      this.onComponentHover?.(type)
    }
  }

  /** 启动渲染循环 */
  public start(): void {
    if (!this.initialized || this.isRunning) return
    this.isRunning = true
    this.rafId = requestAnimationFrame(this.animate)
    logger.info('Engine', 'Render loop started')
  }

  /** 停止渲染循环 */
  public stop(): void {
    if (!this.isRunning) return
    this.isRunning = false
    if (this.rafId !== null) {
      cancelAnimationFrame(this.rafId)
      this.rafId = null
    }
    logger.info('Engine', 'Render loop stopped')
  }

  /**
   * 每帧更新（由 requestAnimationFrame 驱动）
   *
   * 调用顺序：
   * 1. AnimationManager.update() — 内部聚合驱动 mixer/tween/camera/hotspot/particle
   * 2. EventManager.update() — 预留逐帧扩展点
   * 3. EffectManager.render() — EffectComposer 链式渲染（含 RenderPass）
   * 4. HotspotManager.renderLabels() — CSS2D 标签渲染
   *
   * 注意：AnimationManager.update() 已内部分别调用 camera/hotspot/particle 的 update()，
   *       此处不再重复调用以避免双重更新（OrbitControls damping 会因此跳帧）。
   */
  private animate = (): void => {
    if (!this.isRunning) return
    this.rafId = requestAnimationFrame(this.animate)

    // AnimationManager 聚合驱动 mixer/tween/camera/hotspot/particle
    this.animationManager?.update()

    // 更新数字孪生舞台动效 + DemoMode 三模式状态机
    const timeSeconds = performance.now() / 1000
    const demoState = this.demoModeManager?.update() ?? null
    this.sceneManager?.update(timeSeconds, demoState?.phase)
    if (demoState && this.sceneManager) {
      this.sceneManager.getCityRoadDemoManager().update(timeSeconds, demoState)
    }

    // 同步阶段状态到 Pinia Store
    if (demoState && this.sceneStore) {
      this.sceneStore.setDemoPhaseState(demoState)
      // 兼容旧的 OTA-only 字段
      if (demoState.mode === 'ota') {
        this.sceneStore.setTrustFlowPhase(demoState.phase as TrustFlowPhase)
        this.sceneStore.setTrustFlowMessage(demoState.message)
      }
    }

    // EventManager 预留逐帧扩展点（当前为空实现）
    this.eventManager?.update()

    // 后处理渲染（EffectComposer 链：RenderPass → Bloom → SSAO → Outline → FXAA → Output）
    if (this.effectManager?.enabled) {
      this.effectManager.render()
    } else if (this.rendererManager && this.sceneManager && this.cameraManager) {
      // 降级：直接使用 renderer 渲染（无后处理）
      this.rendererManager.render(
        this.sceneManager.getScene(),
        this.cameraManager.getCamera()
      )
    }

    // CSS2D 标签渲染（独立于 WebGL 渲染管线）
    if (this.hotspotManager && this.cameraManager) {
      this.hotspotManager.renderLabels(this.cameraManager.getCamera())
    }
  }

  /**
   * 调整引擎尺寸：同步更新 renderer/camera/hotspot/effect
   * @param width 宽度（CSS 像素）
   * @param height 高度（CSS 像素）
   */
  public resize(width: number, height: number): void {
    if (width <= 0 || height <= 0) return
    this.rendererManager?.resize(width, height)
    this.cameraManager?.resize(width / height)
    this.hotspotManager?.resize(width, height)
    const renderer = this.rendererManager?.getRenderer()
    const pixelRatio = renderer ? renderer.getPixelRatio() : 1
    this.effectManager?.resize(width, height, pixelRatio)
  }

  // ============ Manager Getters ============

  /** 获取 SceneManager（场景与层级管理） */
  public getSceneManager(): SceneManager {
    this.requireInit()
    return this.sceneManager!
  }

  /** 获取 CameraManager（相机与 OrbitControls） */
  public getCameraManager(): CameraManager {
    this.requireInit()
    return this.cameraManager!
  }

  /** 获取 HotspotManager（热点与标签） */
  public getHotspotManager(): HotspotManager {
    this.requireInit()
    return this.hotspotManager!
  }

  /** 获取 EventManager（Raycaster 事件系统） */
  public getEventManager(): EventManager {
    this.requireInit()
    return this.eventManager!
  }

  /** 获取 DataMapper（接口数据 → 3D 节点映射） */
  public getDataMapper(): DataMapper {
    this.requireInit()
    return this.dataMapper!
  }

  /** 获取 AnimationManager（动画混合器与 Tween 队列） */
  public getAnimationManager(): AnimationManager {
    this.requireInit()
    return this.animationManager!
  }

  /** 启动首次加载动画时间轴，避免模型加载完成后直接硬切。 */
  private startBootTimeline(): void {
    this.animationManager?.startBootTimeline({
      onScan: () => {
        this.sceneStore?.setBootStage('scan')
        this.sceneStore?.setBootProgress(Math.max(this.sceneStore.bootProgress, 62))
        // 启动粒子聚合动画 — 220 个粒子从球面聚合到车辆中心
        this.particleManager?.createAggregateParticles(220)
      },
      onAggregate: () => {
        this.sceneStore?.setBootStage('aggregate')
        this.sceneStore?.setBootProgress(Math.max(this.sceneStore.bootProgress, 76))
      },
      onAppear: () => {
        this.sceneStore?.setBootStage('appear')
        this.sceneStore?.setBootProgress(Math.max(this.sceneStore.bootProgress, 88))
      },
      onLogo: () => {
        this.sceneStore?.setBootStage('logo')
        this.sceneStore?.setBootProgress(Math.max(this.sceneStore.bootProgress, 96))
      },
      onComplete: () => {
        this.sceneStore?.setBootStage('done')
        this.sceneStore?.setBootProgress(100)
        this.sceneStore?.setBootLoading(false)
      }
    })
  }

  // ============ TrustFlow 阶段处理 ============

  /**
   * 阶段进入处理器
   * 当 TrustFlow 阶段切换时触发：更新灯光、触发粒子效果、相机焦点切换、同步阶段消息到 Store
   *
   * @param phase 新进入的阶段
   */
  private handlePhaseEnter(phase: TrustFlowPhase): void {
    this.sceneManager?.updatePhaseLighting(phase)
    this.triggerPhaseParticles(phase)
    this.handleOtaPhaseCameraFocus(phase)

    // 同步阶段消息到 Pinia Store，让前端 UI 能显示当前阶段中文描述
    const phaseDef = TRUST_FLOW_PHASES.find((item) => item.phase === phase)
    if (phaseDef) {
      this.sceneStore?.setTrustFlowPhase(phase)
      this.sceneStore?.setTrustFlowMessage(phaseDef.message)
    }

    logger.info('Engine', `TrustFlow phase entered: ${phase}`)
  }

  /**
   * V2X / 数字钥匙阶段进入处理器。
   * DemoModeManager 的非 OTA 阶段不经过 TrustFlowAnimationManager.onPhaseEnter，
   * 因此这里统一接入相机聚焦，保证攻防流程每个关键节点都有镜头跟随。
   */
  private handleDemoPhaseEnter(state: DemoPhaseState): void {
    if (state.mode === 'ota') return
    this.handleDemoPhaseCameraFocus(state)
  }

  /**
   * 触发阶段粒子效果
   * 在特定阶段通过 ParticleManager 创建流光粒子
   *
   * @param phase 当前阶段
   */
  private triggerPhaseParticles(phase: TrustFlowPhase): void {
    if (!this.particleManager || !this.sceneManager) return
    const demoManager = this.sceneManager.getCityRoadDemoManager()

    switch (phase) {
      case 'RELEASE_PACKAGE_PREP': {
        // Console → Cloud OTA 固件包准备流光
        const consolePos = demoManager.getNodeWorldPosition('frontend_console')
        const cloudPos = demoManager.getNodeWorldPosition('cloud_service')
        if (consolePos && cloudPos) {
          this.particleManager.createFlowParticles('phase-release-prep', consolePos, cloudPos, 60)
        }
        break
      }
      case 'FIRMWARE_RELEASE_ONCHAIN': {
        // Cloud → Firmware Release Registry 上链流光
        const cloudPos = demoManager.getNodeWorldPosition('cloud_service')
        const registryPos = demoManager.getNodeWorldPosition('firmware_release_registry')
        if (cloudPos && registryPos) {
          this.particleManager.createFlowParticles('phase-firmware-onchain', cloudPos, registryPos, 60)
        }
        break
      }
      case 'GATEWAY_CHAIN_RELEASE_QUERY': {
        // Gateway → Firmware Release Registry 查询流光
        const gatewayPos = demoManager.getNodeWorldPosition('vehicle_gateway')
        const registryPos = demoManager.getNodeWorldPosition('firmware_release_registry')
        if (gatewayPos && registryPos) {
          this.particleManager.createFlowParticles('phase-gw-release-query', gatewayPos, registryPos, 50)
        }
        break
      }
      case 'GATEWAY_GRANT_QUERY': {
        // Gateway → OTA Access Grant Registry 查询流光
        const gatewayPos = demoManager.getNodeWorldPosition('vehicle_gateway')
        const grantRegistryPos = demoManager.getNodeWorldPosition('ota_access_grant_registry')
        if (gatewayPos && grantRegistryPos) {
          this.particleManager.createFlowParticles('phase-gw-grant-query', gatewayPos, grantRegistryPos, 50)
        }
        break
      }
      case 'INSTALL_REPORT_ATTESTATION': {
        // TBOX→云 安装报告上报流光
        const tboxPos = demoManager.getNodeWorldPosition('vehicle_tbox')
        const cloudPos = demoManager.getNodeWorldPosition('cloud_service')
        if (tboxPos && cloudPos) {
          this.particleManager.createFlowParticles('phase-install-report', tboxPos, cloudPos, 60)
        }
        break
      }
      case 'COMPLETE': {
        // 完成阶段车辆位置粒子爆发
        const vehiclePos = demoManager.getNodeWorldPosition('vehicle_gateway')
        if (vehiclePos) {
          const end = vehiclePos.clone().add(new THREE.Vector3(0, 2, 0))
          this.particleManager.createFlowParticles('phase-complete', vehiclePos, end, 50)
        }
        break
      }
      default:
        // 其他阶段由演示场景管理器的阶段特效系统处理
        break
    }
  }

  /**
   * 处理阶段相机焦点切换
   * 根据 TrustFlowAnimationManager 的焦点配置做电影级运镜。
   * 只在域切换时移动相机（6 次而非 19 次），域内阶段切换不动相机，减少用户眩晕。
   *
   * @param phase 当前阶段
   */
  private handleOtaPhaseCameraFocus(phase: TrustFlowPhase): void {
    if (!this.trustFlowAnimationManager || !this.cameraManager || !this.sceneManager) return

    // 域判断：只在域切换时移动相机
    const domain = DigitalTwinEngine.PHASE_DOMAINS[phase]
    if (domain === this.prevDomain) return
    this.prevDomain = domain
    this.prevCameraFocusKey = `ota:${domain}`

    // IDLE / COMPLETE 阶段释放焦点锁定，让相机跟随车辆全景
    if (phase === 'IDLE' || phase === 'COMPLETE') {
      this.cameraManager.releaseFocus()
    }

    const focus: PhaseFocus = this.trustFlowAnimationManager.getPhaseFocusForPhase(phase)
    const demoManager = this.sceneManager.getCityRoadDemoManager()

    // 收集焦点节点位置
    const positions: THREE.Vector3[] = []
    focus.focusNodeIds.forEach((id) => {
      const pos = demoManager.getNodeWorldPosition(id)
      if (pos) positions.push(pos)
    })

    if (positions.length === 0) return

    // 计算焦点中心
    const center = new THREE.Vector3()
    positions.forEach((p) => center.add(p))
    center.divideScalar(positions.length)

    // 计算相机位置（在焦点中心的斜上方）
    const cameraPos = center.clone().add(
      new THREE.Vector3(focus.distance * 0.5, focus.height, focus.distance * 0.7)
    )

    // flyTo 启动时自动清除 hold 状态，完成后自动进入 hold
    this.cameraManager.flyTo(cameraPos, center, 1400)
  }

  private handleDemoPhaseCameraFocus(state: DemoPhaseState): void {
    if (!this.demoModeManager || !this.cameraManager || !this.sceneManager) return

    const focusKey = `${state.mode}:${state.phase}`
    if (focusKey === this.prevCameraFocusKey) return
    this.prevCameraFocusKey = focusKey

    if (state.phase.endsWith('_IDLE') || state.phase.endsWith('_COMPLETE')) {
      this.cameraManager.releaseFocus()
    }

    const focus: PhaseFocus = this.demoModeManager.getPhaseFocus()
    const demoManager = this.sceneManager.getCityRoadDemoManager()
    const positions: THREE.Vector3[] = []
    focus.focusNodeIds.forEach((id) => {
      const pos = demoManager.getNodeWorldPosition(id)
      if (pos) positions.push(pos)
    })
    if (positions.length === 0) return

    const center = new THREE.Vector3()
    positions.forEach((p) => center.add(p))
    center.divideScalar(positions.length)

    const lateral = state.mode === 'v2x_attack_defense' ? 0.42 : 0.36
    const depth = state.mode === 'v2x_attack_defense' ? 0.62 : 0.68
    const cameraPos = center.clone().add(
      new THREE.Vector3(focus.distance * lateral, focus.height, focus.distance * depth)
    )

    this.cameraManager.flyTo(cameraPos, center, state.isAttackPhase ? 900 : 1200)
  }

  /**
   * 断言引擎已初始化
   * @throws 引擎未初始化时抛出错误
   */
  private requireInit(): void {
    if (!this.initialized) {
      throw new Error('DigitalTwinEngine not initialized. Call init() first.')
    }
  }

  // ============ Visibility Pause ============

  /**
   * 页面可见性变化处理
   * 页面隐藏时暂停渲染循环（节省 GPU 资源），恢复可见时自动恢复
   */
  private onVisibilityChange = (): void => {
    if (document.hidden) {
      this.wasRunningBeforeHidden = this.isRunning
      this.stop()
      logger.debug('Engine', 'Paused (tab hidden)')
    } else if (this.wasRunningBeforeHidden) {
      this.wasRunningBeforeHidden = false
      this.start()
      logger.debug('Engine', 'Resumed (tab visible)')
    }
  }

  /** 注册 visibilitychange 事件监听 */
  private setupVisibilityListener(): void {
    document.addEventListener('visibilitychange', this.onVisibilityChange)
  }

  /** 移除 visibilitychange 事件监听 */
  private removeVisibilityListener(): void {
    document.removeEventListener('visibilitychange', this.onVisibilityChange)
  }

  // ============ ResizeObserver ============

  /**
   * 设置 ResizeObserver 自动监听容器尺寸变化
   * @param container 容器元素
   */
  private setupResizeObserver(container: HTMLElement): void {
    this.resizeObserver = new ResizeObserver((entries: ResizeObserverEntry[]): void => {
      const entry = entries[0]
      if (!entry) return
      const { width, height } = entry.contentRect
      if (width > 0 && height > 0) {
        this.resize(width, height)
      }
    })
    this.resizeObserver.observe(container)
  }

  /** 断开 ResizeObserver */
  private disconnectResizeObserver(): void {
    this.resizeObserver?.disconnect()
    this.resizeObserver = null
  }

  // ============ Dispose ============

  /**
   * 释放所有资源
   * 按逆序释放 11 个 Manager（后创建的先释放），移除事件监听与 ResizeObserver
   */
  public dispose(): void {
    // 停止渲染循环与事件监听
    this.stop()
    this.removeVisibilityListener()
    this.disconnectResizeObserver()

    // 逆序释放 Manager（后创建的先释放，确保依赖关系正确拆解）
    this.dataMapper?.dispose()
    this.eventManager?.dispose()
    this.effectManager?.dispose()
    this.animationManager?.dispose()
    this.trustFlowAnimationManager = null
    this.demoModeManager = null
    this.particleManager?.dispose()
    this.hotspotManager?.dispose()
    this.materialManager?.dispose()
    this.modelManager?.dispose()
    this.lightManager?.dispose()
    this.cameraManager?.dispose()
    this.sceneManager?.dispose()
    this.rendererManager?.dispose()

    // 清空 Manager 引用
    this.dataMapper = null
    this.eventManager = null
    this.effectManager = null
    this.animationManager = null
    this.particleManager = null
    this.hotspotManager = null
    this.materialManager = null
    this.modelManager = null
    this.lightManager = null
    this.cameraManager = null
    this.sceneManager = null
    this.rendererManager = null

    // 清空状态
    this.qualityConfig = null
    this.canvas = null
    this.container = null
    this.initialized = false
    this.wasRunningBeforeHidden = false

    // 同步 Store 状态
    this.sceneStore?.setInitialized(false)
    this.sceneStore = null

    logger.info('Engine', 'DigitalTwinEngine disposed')
  }
}
