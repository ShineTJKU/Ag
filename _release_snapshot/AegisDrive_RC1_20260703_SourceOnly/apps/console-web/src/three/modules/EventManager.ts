import * as THREE from 'three'
import type { HotspotManager } from './HotspotManager'
import type { CameraManager } from './CameraManager'
import type { EffectManager } from './EffectManager'
import type { ComponentType } from '@/types/three'
import { logger } from '@/utils/logger'

/**
 * 拖拽判定阈值（平方像素）
 * 指针按下到松开的位移平方和小于该值视为点击，否则视为 OrbitControls 拖拽
 */
const CLICK_DRAG_THRESHOLD_SQ = 25 // 5px

/**
 * 悬停高亮缩放倍数
 */
const HOVER_SCALE = 1.4

/**
 * 事件管理器
 * 负责：Raycaster 鼠标拾取、部件点击（FlyTo + Outline + 数据联动）、悬停高亮、事件解绑清理
 *
 * 实现说明：
 * - 使用 THREE.Raycaster + 归一化指针坐标对 HotspotManager 提供的热点 mesh 列表进行拾取
 * - 点击热点 mesh 时联动 CameraManager.flyToComponent()、EffectManager.setOutline()，
 *   并通过 onComponentClick 回调通知 Vue 层更新选中部件（scene.store）
 * - 悬停时切换光标为 pointer，并对 marker mesh 施加轻微缩放高亮
 * - 通过指针按下/松开位移判定区分点击与 OrbitControls 拖拽，避免冲突
 * - dispose() 移除所有事件监听并恢复光标样式
 * - 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules，禁止 window.THREE
 */
export class EventManager {
  private canvas: HTMLCanvasElement
  private camera: THREE.Camera
  private hotspotManager: HotspotManager
  private cameraManager: CameraManager
  private effectManager: EffectManager | null

  /** 射线投射器 */
  private raycaster: THREE.Raycaster
  /** 归一化指针坐标 NDC (-1 ~ 1) */
  private pointer: THREE.Vector2
  /** 当前悬停的 mesh */
  private hoveredMesh: THREE.Mesh | null = null
  /** 悬停 mesh 的原始缩放（用于恢复） */
  private hoveredOriginalScale: THREE.Vector3 | null = null
  /** 当前选中的 mesh */
  private selectedMesh: THREE.Mesh | null = null
  /** 指针按下时的屏幕坐标（用于拖拽判定） */
  private pointerDownPos: { x: number; y: number } | null = null
  /** 是否已释放 */
  private disposed = false

  /** 部件点击回调，通知 Vue 层更新选中部件 */
  public onComponentClick?: (type: ComponentType) => void
  /** 部件悬停回调，参数为 null 表示移出 */
  public onComponentHover?: (type: ComponentType | null) => void

  /** 绑定后的事件处理器引用（用于解绑） */
  private boundPointerMove: (e: PointerEvent) => void
  private boundPointerDown: (e: PointerEvent) => void
  private boundPointerUp: (e: PointerEvent) => void
  private boundPointerLeave: (e: PointerEvent) => void

  /**
   * @param canvas 渲染目标 canvas 元素
   * @param camera 当前相机
   * @param hotspotManager 热点管理器（提供可拾取 mesh 列表）
   * @param cameraManager 相机管理器（提供 FlyTo 能力）
   * @param effectManager 特效管理器（提供 Outline 高亮能力）
   */
  constructor(
    canvas: HTMLCanvasElement,
    camera: THREE.Camera,
    hotspotManager: HotspotManager,
    cameraManager: CameraManager,
    effectManager: EffectManager | null
  ) {
    this.canvas = canvas
    this.camera = camera
    this.hotspotManager = hotspotManager
    this.cameraManager = cameraManager
    this.effectManager = effectManager

    this.raycaster = new THREE.Raycaster()
    this.pointer = new THREE.Vector2()

    // 绑定事件处理器
    this.boundPointerMove = this.onPointerMove.bind(this)
    this.boundPointerDown = this.onPointerDown.bind(this)
    this.boundPointerUp = this.onPointerUp.bind(this)
    this.boundPointerLeave = this.onPointerLeave.bind(this)

    this.canvas.addEventListener('pointermove', this.boundPointerMove)
    this.canvas.addEventListener('pointerdown', this.boundPointerDown)
    this.canvas.addEventListener('pointerup', this.boundPointerUp)
    this.canvas.addEventListener('pointerleave', this.boundPointerLeave)

    logger.info('Event', 'EventManager initialized')
  }

  /**
   * 将指针事件客户端坐标转换为归一化设备坐标（NDC）
   * @param e 指针事件
   */
  private updatePointer(e: PointerEvent): void {
    const rect = this.canvas.getBoundingClientRect()
    // 防御除零：canvas 尺寸为 0 时直接返回
    if (rect.width === 0 || rect.height === 0) return
    this.pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1
    this.pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1
  }

  /**
   * 执行射线拾取，返回命中的第一个热点 mesh
   * @returns 命中的 mesh，未命中返回 null
   */
  private pick(): THREE.Mesh | null {
    this.raycaster.setFromCamera(this.pointer, this.camera)
    const meshes = this.hotspotManager.getHotspotMeshes()
    if (meshes.length === 0) return null
    const intersects = this.raycaster.intersectObjects(meshes, false)
    if (intersects.length > 0) {
      return intersects[0].object as THREE.Mesh
    }
    return null
  }

  /**
   * 指针移动事件处理：更新悬停状态与光标样式
   * @param e 指针事件
   */
  private onPointerMove(e: PointerEvent): void {
    if (this.disposed) return
    this.updatePointer(e)
    const mesh = this.pick()

    if (mesh === this.hoveredMesh) return

    // 恢复上一个悬停 mesh 的缩放
    this.restoreHoverScale()

    this.hoveredMesh = mesh

    if (mesh) {
      this.canvas.style.cursor = 'pointer'
      // 施加轻微缩放高亮
      this.hoveredOriginalScale = mesh.scale.clone()
      mesh.scale.multiplyScalar(HOVER_SCALE)
      const type = this.hotspotManager.getComponentTypeByMesh(mesh)
      if (type) {
        this.onComponentHover?.(type)
      }
    } else {
      this.canvas.style.cursor = 'default'
      this.onComponentHover?.(null)
    }
  }

  /**
   * 指针按下事件处理：记录按下位置用于拖拽判定
   * @param e 指针事件
   */
  private onPointerDown(e: PointerEvent): void {
    if (this.disposed) return
    if (e.button !== 0) return // 仅响应左键
    this.pointerDownPos = { x: e.clientX, y: e.clientY }
  }

  /**
   * 指针松开事件处理：判定点击与拖拽，命中热点时触发选中联动
   * @param e 指针事件
   */
  private onPointerUp(e: PointerEvent): void {
    if (this.disposed) return
    if (e.button !== 0) return // 仅响应左键
    if (!this.pointerDownPos) return

    const dx = e.clientX - this.pointerDownPos.x
    const dy = e.clientY - this.pointerDownPos.y
    this.pointerDownPos = null

    // 位移超过阈值视为 OrbitControls 拖拽，不触发点击
    if (dx * dx + dy * dy > CLICK_DRAG_THRESHOLD_SQ) return

    this.updatePointer(e)
    const mesh = this.pick()

    if (!mesh) {
      // 点击空白区域：清除当前选中
      this.clearSelection()
      return
    }

    const type = this.hotspotManager.getComponentTypeByMesh(mesh)
    if (!type) return

    this.selectMesh(mesh, type)
  }

  /**
   * 指针离开 canvas 事件处理：清除悬停状态
   */
  private onPointerLeave(): void {
    if (this.disposed) return
    this.restoreHoverScale()
    this.hoveredMesh = null
    this.pointerDownPos = null
    this.canvas.style.cursor = 'default'
    this.onComponentHover?.(null)
  }

  /**
   * 恢复悬停 mesh 的原始缩放
   */
  private restoreHoverScale(): void {
    if (this.hoveredMesh && this.hoveredOriginalScale) {
      this.hoveredMesh.scale.copy(this.hoveredOriginalScale)
    }
    this.hoveredOriginalScale = null
  }

  /**
   * 选中部件 mesh：触发相机飞行、描边高亮与回调
   * @param mesh 命中的热点 mesh
   * @param type 部件类型
   */
  private selectMesh(mesh: THREE.Mesh, type: ComponentType): void {
    this.selectedMesh = mesh

    // 相机飞向部件
    this.cameraManager.flyToComponent(mesh.position)

    // 描边高亮
    this.effectManager?.setOutline([mesh])

    // 通知 Vue 层更新选中部件（scene.store）
    this.onComponentClick?.(type)

    logger.info('Event', `Component selected: ${type}`)
  }

  /**
   * 清除当前选中状态：移除描边高亮
   */
  private clearSelection(): void {
    if (!this.selectedMesh) return
    this.selectedMesh = null
    this.effectManager?.clearOutline()
    logger.debug('Event', 'Selection cleared')
  }

  /**
   * 每帧更新（由 AnimationManager 调用，可选）
   * 预留用于悬停动画等逐帧逻辑
   */
  public update(): void {
    // 当前悬停高亮通过事件即时处理，无需逐帧更新
    // 预留扩展点：如需悬停脉冲动画可在此实现
  }

  /**
   * 释放资源：移除所有事件监听并恢复光标样式
   */
  public dispose(): void {
    if (this.disposed) return
    this.disposed = true

    this.canvas.removeEventListener('pointermove', this.boundPointerMove)
    this.canvas.removeEventListener('pointerdown', this.boundPointerDown)
    this.canvas.removeEventListener('pointerup', this.boundPointerUp)
    this.canvas.removeEventListener('pointerleave', this.boundPointerLeave)

    // 恢复悬停 mesh 缩放
    this.restoreHoverScale()

    this.canvas.style.cursor = 'default'
    this.hoveredMesh = null
    this.selectedMesh = null
    this.pointerDownPos = null

    logger.debug('Event', 'Disposed')
  }
}
