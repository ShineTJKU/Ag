import * as THREE from 'three'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js'
import { CAMERA_CONFIG, getComponentView } from '@/three/config/camera.config'
import { logger } from '@/utils/logger'

/**
 * FlyTo 过渡动画状态
 */
interface FlyToTween {
  /** 起始相机位置 */
  startPos: THREE.Vector3
  /** 目标相机位置 */
  endPos: THREE.Vector3
  /** 起始注视点 */
  startLookAt: THREE.Vector3
  /** 目标注视点 */
  endLookAt: THREE.Vector3
  /** 动画开始时间戳（ms） */
  startTime: number
  /** 动画时长（ms） */
  duration: number
  /** 是否处于活动状态 */
  active: boolean
}

/**
 * 相机管理器
 * 负责：相机创建、OrbitControls、FlyTo 平滑过渡、预设视角
 *
 * 使用说明：
 * - 构造时传入宽高比 aspect 创建 PerspectiveCamera 与占位 OrbitControls
 * - 调用 init(domElement) 绑定真实 DOM 元素重建 OrbitControls
 * - 每帧调用 update() 驱动阻尼与 FlyTo 动画（由 AnimationManager 调用）
 */
export class CameraManager {
  private camera: THREE.PerspectiveCamera
  private controls: OrbitControls
  private flyToTween: FlyToTween | null = null
  private followTarget: THREE.Object3D | null = null
  private followCenter = new THREE.Vector3()
  private followBox = new THREE.Box3()
  /** 焦点锁定：flyTo完成后保持目标焦点位置，避免立即回弹到车辆中心 */
  private focusHold = false

  constructor(aspect: number) {
    // 创建相机
    this.camera = new THREE.PerspectiveCamera(
      CAMERA_CONFIG.fov,
      aspect,
      CAMERA_CONFIG.near,
      CAMERA_CONFIG.far
    )
    this.camera.position.copy(CAMERA_CONFIG.initialPosition)
    this.camera.lookAt(CAMERA_CONFIG.initialLookAt)

    // 创建 OrbitControls（domElement 在 init 时设置，此处使用占位元素）
    this.controls = new OrbitControls(this.camera, document.createElement('div'))
    this.configureControls()
  }

  /**
   * 初始化 OrbitControls（需要 DOM 元素）
   * 销毁占位控件并基于真实 DOM 元素重建
   * @param domElement 渲染目标 DOM 元素
   */
  public init(domElement: HTMLElement): void {
    this.controls.dispose()
    this.controls = new OrbitControls(this.camera, domElement)
    this.configureControls()
    this.controls.target.copy(CAMERA_CONFIG.initialLookAt)
    this.controls.update()
  }

  /**
   * 配置 OrbitControls 参数
   * 应用阻尼、距离限制、极角限制与自动旋转设置
   */
  private configureControls(): void {
    this.controls.enableDamping = CAMERA_CONFIG.orbit.enableDamping
    this.controls.dampingFactor = CAMERA_CONFIG.orbit.dampingFactor
    this.controls.minDistance = CAMERA_CONFIG.orbit.minDistance
    this.controls.maxDistance = CAMERA_CONFIG.orbit.maxDistance
    this.controls.maxPolarAngle = CAMERA_CONFIG.orbit.maxPolarAngle
    this.controls.minPolarAngle = CAMERA_CONFIG.orbit.minPolarAngle
    this.controls.enablePan = CAMERA_CONFIG.orbit.enablePan
    this.controls.autoRotate = CAMERA_CONFIG.autoRotate.enabled
    this.controls.autoRotateSpeed = CAMERA_CONFIG.autoRotate.speed
  }

  /**
   * 获取相机
   * @returns PerspectiveCamera 实例
   */
  public getCamera(): THREE.PerspectiveCamera {
    return this.camera
  }

  /**
   * 获取 OrbitControls
   * @returns OrbitControls 实例
   */
  public getControls(): OrbitControls {
    return this.controls
  }

  /**
   * 设置相机控制目标跟随的 3D 对象。
   * 每帧会以该对象的世界包围盒中心作为 OrbitControls.target，
   * 因此车辆位置或高度被调整后，视角会继续围绕车辆中心观察。
   */
  public setFollowTarget(target: THREE.Object3D): void {
    this.followTarget = target
    this.syncFollowTarget()
  }

  /** 清除相机跟随目标。 */
  public clearFollowTarget(): void {
    this.followTarget = null
  }

  /**
   * 锁定焦点：停止同步车辆中心，保持当前 controls.target
   * 用于 flyTo 完成后保持相机聚焦于目标节点区域
   */
  public holdFocus(): void {
    this.focusHold = true
  }

  /**
   * 释放焦点锁定：恢复同步车辆中心的默认行为
   * 用于 IDLE / COMPLETE 等全景阶段需要相机跟随车辆
   */
  public releaseFocus(): void {
    this.focusHold = false
  }

  /**
   * 飞向部件特写
   * @param componentPosition 部件世界坐标
   */
  public flyToComponent(componentPosition: THREE.Vector3): void {
    const view = getComponentView(componentPosition)
    this.flyTo(view.position, view.lookAt, view.duration)
  }

  /**
   * 平滑飞行到目标位置
   * 使用 easeOutQuart 缓动（快速启动、柔和着陆，减少视觉眩晕），同时插值相机位置与注视点
   * @param endPos 目标相机位置
   * @param endLookAt 目标注视点
   * @param duration 动画时长（ms），默认使用配置值
   */
  public flyTo(
    endPos: THREE.Vector3,
    endLookAt: THREE.Vector3,
    duration: number = CAMERA_CONFIG.flyToDuration
  ): void {
    this.focusHold = false
    this.flyToTween = {
      startPos: this.camera.position.clone(),
      endPos: endPos.clone(),
      startLookAt: this.controls.target.clone(),
      endLookAt: endLookAt.clone(),
      startTime: performance.now(),
      duration,
      active: true
    }
    logger.debug('Camera', `FlyTo ${endPos.toArray()} duration=${duration}ms`)
  }

  /**
   * 每帧更新（由 AnimationManager 调用）
   * 驱动 FlyTo 动画与 OrbitControls 阻尼更新
   */
  public update(): void {
    // 处理 FlyTo 动画
    if (this.flyToTween && this.flyToTween.active) {
      const elapsed = performance.now() - this.flyToTween.startTime
      const t = Math.min(elapsed / this.flyToTween.duration, 1)
      // easeOutQuart 缓动 — 快出慢停，减少相机过渡眩晕感
      const eased = 1 - Math.pow(1 - t, 4)
      this.camera.position.lerpVectors(this.flyToTween.startPos, this.flyToTween.endPos, eased)
      this.controls.target.lerpVectors(this.flyToTween.startLookAt, this.flyToTween.endLookAt, eased)
      if (t >= 1) {
        this.flyToTween.active = false
        this.flyToTween = null
        // flyTo完成后自动锁定焦点，避免立即回弹到车辆中心
        this.focusHold = true
      }
    } else if (!this.focusHold) {
      this.syncFollowTarget()
    }
    this.controls.update()
  }

  /**
   * 获取当前相机位置（供近距聚焦系统使用）
   */
  public getCameraPosition(): THREE.Vector3 {
    return this.camera.position.clone()
  }

  /** 将 OrbitControls 的观察目标同步到车辆模型世界中心。 */
  private syncFollowTarget(): void {
    if (!this.followTarget) return
    this.followTarget.updateWorldMatrix(true, true)
    this.followBox.setFromObject(this.followTarget)
    if (this.followBox.isEmpty()) {
      this.followTarget.getWorldPosition(this.followCenter)
    } else {
      this.followBox.getCenter(this.followCenter)
    }
    this.controls.target.copy(this.followCenter)
  }

  /**
   * resize 更新宽高比
   * @param aspect 新的宽高比（width / height）
   */
  public resize(aspect: number): void {
    this.camera.aspect = aspect
    this.camera.updateProjectionMatrix()
  }

  /**
   * 释放资源
   * 销毁 OrbitControls 并清空动画状态
   */
  public dispose(): void {
    this.controls.dispose()
    this.flyToTween = null
    logger.debug('Camera', 'Disposed')
  }
}
