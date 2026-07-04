import * as THREE from 'three'
import type { CameraManager } from './CameraManager'
import type { HotspotManager } from './HotspotManager'
import type { ParticleManager } from './ParticleManager'
import { logger } from '@/utils/logger'

interface Tween {
  object: THREE.Object3D
  property: string
  start: number
  end: number
  startTime: number
  duration: number
  easing: (t: number) => number
  onComplete?: () => void
}

interface BootStage {
  stage: string
  startTime: number
  duration: number
  callback: () => void
}

interface MixerEntry {
  mixer: THREE.AnimationMixer
  clips: THREE.AnimationClip[]
}

/**
 * 动画管理器
 * 负责：AnimationMixer、Tween 队列、自动旋转、首次加载动画时间轴
 *
 * 实现说明：
 * - 管理 GLTF 动画混合器（AnimationMixer）与自定义 Tween 动画队列
 * - startBootTimeline 编排首次加载四阶段动画：扫描 → 聚合 → 显现 → Logo
 * - update 由主循环调用，统一驱动 mixer、tween、相机、热点、粒子
 * - 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules，禁止 window.THREE
 */
export class AnimationManager {
  private cameraManager: CameraManager
  private hotspotManager: HotspotManager | null = null
  private particleManager: ParticleManager | null = null
  private mixers: Map<string, MixerEntry> = new Map()
  private tweens: Tween[] = []
  private clock = new THREE.Clock()
  private bootTimeline: BootStage[] = []
  private bootTimelineStarted = false
  private rotatingObjects: Map<string, { object: THREE.Object3D; speed: number }> = new Map()

  constructor(cameraManager: CameraManager) {
    this.cameraManager = cameraManager
  }

  /** 注入热点管理器依赖 */
  public setHotspotManager(manager: HotspotManager): void {
    this.hotspotManager = manager
  }

  /** 注入粒子管理器依赖 */
  public setParticleManager(manager: ParticleManager): void {
    this.particleManager = manager
  }

  /**
   * 注册 GLTF 动画混合器
   * @param id 混合器标识
   * @param mixer AnimationMixer 实例
   */
  public registerMixer(id: string, mixer: THREE.AnimationMixer): void {
    this.mixers.set(id, {
      mixer,
      clips: []
    })
  }

  /**
   * 注册 GLTF 模型动画并自动播放所有 clips。
   */
  public registerGltfAnimations(id: string, root: THREE.Object3D, clips: THREE.AnimationClip[]): void {
    if (!clips.length) {
      logger.info('Animation', `No GLTF clips for ${id}`)
      return
    }

    const mixer = new THREE.AnimationMixer(root)
    this.mixers.set(id, { mixer, clips })
    clips.forEach((clip) => {
      const action = mixer.clipAction(clip)
      action.enabled = true
      action.setLoop(THREE.LoopRepeat, Infinity)
      action.clampWhenFinished = false
      action.play()
    })
    logger.info('Animation', `Registered ${clips.length} GLTF clips for ${id}`)
  }

  /**
   * 播放 GLTF 动画
   * @param mixerId 混合器标识
   * @param clipName 动画片段名称
   */
  public playAnimation(mixerId: string, clipName: string): void {
    const entry = this.mixers.get(mixerId)
    if (!entry) return
    const clip = THREE.AnimationClip.findByName(entry.clips, clipName)
    if (!clip) {
      logger.warn('Animation', `Clip not found: ${clipName} on ${mixerId}`)
      return
    }
    entry.mixer.clipAction(clip).reset().play()
    logger.debug('Animation', `Play ${clipName} on ${mixerId}`)
  }

  /**
   * 注册需要缓慢自转的对象，常用于数字孪生车辆展示。
   */
  public registerRotatingObject(id: string, object: THREE.Object3D, speed = 0.12): void {
    this.rotatingObjects.set(id, { object, speed })
  }

  /** 移除自转对象。 */
  public unregisterRotatingObject(id: string): void {
    this.rotatingObjects.delete(id)
  }

  /**
   * 添加 Tween 动画
   * @param object 目标对象
   * @param property 属性名（数值类型）
   * @param end 结束值
   * @param duration 时长（ms）
   * @param easing 缓动函数，默认线性
   * @param onComplete 完成回调
   */
  public addTween(
    object: THREE.Object3D,
    property: string,
    end: number,
    duration: number,
    easing: (t: number) => number = (t) => t,
    onComplete?: () => void
  ): void {
    const start = (object as unknown as Record<string, number>)[property]
    this.tweens.push({
      object,
      property,
      start,
      end,
      startTime: performance.now(),
      duration,
      easing,
      onComplete
    })
  }

  /**
   * 启动首次加载动画时间轴
   * 阶段：扫描(2s) → 聚合(2s) → 显现(1.5s) → Logo(1s)
   * @param callbacks 各阶段回调
   */
  public startBootTimeline(
    callbacks: {
      onScan?: () => void
      onAggregate?: () => void
      onAppear?: () => void
      onLogo?: () => void
      onComplete?: () => void
    }
  ): void {
    if (this.bootTimelineStarted) return
    this.bootTimelineStarted = true

    this.bootTimeline = [
      { stage: 'scan', startTime: 0, duration: 2000, callback: callbacks.onScan || (() => {}) },
      { stage: 'aggregate', startTime: 2000, duration: 2000, callback: callbacks.onAggregate || (() => {}) },
      { stage: 'appear', startTime: 4000, duration: 1500, callback: callbacks.onAppear || (() => {}) },
      { stage: 'logo', startTime: 5500, duration: 1000, callback: callbacks.onLogo || (() => {}) }
    ]

    const timelineStart = performance.now()
    let lastStageIndex = -1

    const checkTimeline = () => {
      const elapsed = performance.now() - timelineStart
      for (let i = 0; i < this.bootTimeline.length; i++) {
        const stage = this.bootTimeline[i]
        if (elapsed >= stage.startTime && i > lastStageIndex) {
          lastStageIndex = i
          stage.callback()
          logger.debug('Animation', `Boot stage: ${stage.stage}`)
        }
      }
      if (elapsed >= 6500) {
        callbacks.onComplete?.()
        this.bootTimelineStarted = false
        return
      }
      if (this.bootTimelineStarted) {
        requestAnimationFrame(checkTimeline)
      }
    }
    requestAnimationFrame(checkTimeline)
  }

  /**
   * 每帧更新（由主循环调用）
   * 驱动 AnimationMixer、Tween、相机、热点、粒子
   */
  public update(): void {
    const delta = this.clock.getDelta()

    // 更新 AnimationMixer
    this.mixers.forEach((entry) => entry.mixer.update(delta))

    // 更新车辆等展示对象的缓慢自转
    this.rotatingObjects.forEach(({ object, speed }) => {
      object.rotation.y += speed * delta
    })

    // 更新 Tween
    const now = performance.now()
    this.tweens = this.tweens.filter((tween) => {
      const elapsed = now - tween.startTime
      const t = Math.min(elapsed / tween.duration, 1)
      const eased = tween.easing(t)
      const value = tween.start + (tween.end - tween.start) * eased
      ;(tween.object as unknown as Record<string, number>)[tween.property] = value
      if (t >= 1) {
        tween.onComplete?.()
        return false
      }
      return true
    })

    // 更新相机
    this.cameraManager.update()

    // 更新热点
    this.hotspotManager?.update()

    // 更新粒子
    this.particleManager?.update()
  }

  /** 释放资源 */
  public dispose(): void {
    this.mixers.forEach((entry) => entry.mixer.stopAllAction())
    this.mixers.clear()
    this.rotatingObjects.clear()
    this.tweens = []
    this.bootTimelineStarted = false
    logger.debug('Animation', 'Disposed')
  }
}
