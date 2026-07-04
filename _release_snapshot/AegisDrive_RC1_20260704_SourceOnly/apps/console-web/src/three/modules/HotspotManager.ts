import * as THREE from 'three'
import { CSS2DRenderer, CSS2DObject } from 'three/addons/renderers/CSS2DRenderer.js'
import { COMPONENT_CONFIGS } from '@/three/config/components.config'
import type { ComponentConfig } from '@/types/three/components'
import type { ComponentStatus, ComponentType } from '@/types/three'
import { STATUS_COLORS } from '@/utils/color'
import { logger } from '@/utils/logger'

interface HotspotData {
  type: ComponentType
  mesh: THREE.Mesh
  ring: THREE.Mesh
  label: CSS2DObject
  status: ComponentStatus
}

/**
 * 热点管理器
 * 负责：发光标记、呼吸光圈、悬浮标签、状态颜色、点击事件分发
 *
 * 实现说明：
 * - 为每个部件创建中心球体标记 + 呼吸光圈 + CSS2D 悬浮标签
 * - 状态变化时同步更新标记与光圈颜色
 * - 每帧驱动呼吸光圈缩放与透明度动画，upgrading 状态频率更高
 * - 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules，禁止 window.THREE
 */
export class HotspotManager {
  private scene: THREE.Scene
  private group: THREE.Group
  private css2dRenderer: CSS2DRenderer
  private hotspots: Map<ComponentType, HotspotData> = new Map()
  private clock = new THREE.Clock()

  constructor(scene: THREE.Scene, group: THREE.Group, container: HTMLElement) {
    this.scene = scene
    this.group = group
    this.css2dRenderer = new CSS2DRenderer()
    this.css2dRenderer.setSize(container.clientWidth, container.clientHeight)
    this.css2dRenderer.domElement.style.position = 'absolute'
    this.css2dRenderer.domElement.style.top = '0'
    this.css2dRenderer.domElement.style.left = '0'
    this.css2dRenderer.domElement.style.pointerEvents = 'none'
    container.appendChild(this.css2dRenderer.domElement)
  }

  /**
   * 创建所有部件热点
   */
  public createHotspots(): void {
    COMPONENT_CONFIGS.forEach((config) => {
      this.createHotspot(config)
    })
    logger.info('Hotspot', `Created ${COMPONENT_CONFIGS.length} hotspots`)
  }

  /** 创建单个热点 */
  private createHotspot(config: ComponentConfig): void {
    const position = new THREE.Vector3(...config.position)

    // 发光标记（中心球体）
    const markerGeometry = new THREE.SphereGeometry(0.05, 16, 16)
    const markerMaterial = new THREE.MeshBasicMaterial({
      color: config.defaultColor,
      transparent: true,
      opacity: 0.9
    })
    const marker = new THREE.Mesh(markerGeometry, markerMaterial)
    marker.position.copy(position)
    marker.userData = { type: 'hotspot', componentType: config.type, clickable: true }
    this.group.add(marker)

    // 呼吸光圈（环形）
    const ringGeometry = new THREE.RingGeometry(0.08, 0.12, 32)
    const ringMaterial = new THREE.MeshBasicMaterial({
      color: config.defaultColor,
      transparent: true,
      opacity: 0.6,
      side: THREE.DoubleSide
    })
    const ring = new THREE.Mesh(ringGeometry, ringMaterial)
    ring.position.copy(position)
    ring.lookAt(position.clone().add(new THREE.Vector3(0, 0, 1)))
    this.group.add(ring)

    // 悬浮标签（CSS2D）
    const labelDiv = document.createElement('div')
    labelDiv.className = 'hotspot-label'
    labelDiv.textContent = config.name
    labelDiv.style.cssText = `
      padding: 4px 8px;
      background: rgba(26, 34, 48, 0.85);
      border: 1px solid rgba(74, 158, 255, 0.6);
      border-radius: 4px;
      color: #4A9EFF;
      font-size: 12px;
      font-family: 'PingFang SC', sans-serif;
      white-space: nowrap;
      pointer-events: none;
      text-shadow: 0 0 8px rgba(74, 158, 255, 0.6);
    `
    const label = new CSS2DObject(labelDiv)
    label.position.set(...config.labelOffset)
    marker.add(label)

    this.hotspots.set(config.type, {
      type: config.type,
      mesh: marker,
      ring,
      label,
      status: 'normal'
    })
  }

  /**
   * 更新部件状态
   */
  public updateStatus(type: ComponentType, status: ComponentStatus): void {
    const hotspot = this.hotspots.get(type)
    if (!hotspot) return
    const color = STATUS_COLORS[status]
    ;(hotspot.mesh.material as THREE.MeshBasicMaterial).color.set(color)
    ;(hotspot.ring.material as THREE.MeshBasicMaterial).color.set(color)
    hotspot.status = status
    logger.debug('Hotspot', `${type} status → ${status} (${color})`)
  }

  /**
   * 每帧更新（呼吸光圈动画）
   */
  public update(): void {
    const time = this.clock.getElapsedTime()
    this.hotspots.forEach((hotspot) => {
      // 呼吸频率：normal 0.5Hz, upgrading 1.5Hz, 其他 0.5Hz
      const freq = hotspot.status === 'upgrading' ? 1.5 : 0.5
      const scale = 1 + Math.sin(time * freq * Math.PI * 2) * 0.3
      hotspot.ring.scale.set(scale, scale, scale)
      // 透明度呼吸
      const opacity = 0.4 + Math.sin(time * freq * Math.PI * 2) * 0.3
      ;(hotspot.ring.material as THREE.MeshBasicMaterial).opacity = Math.max(0.1, opacity)
    })
  }

  /** 渲染 CSS2D 标签 */
  public renderLabels(camera: THREE.Camera): void {
    this.css2dRenderer.render(this.scene, camera)
  }

  /** resize */
  public resize(width: number, height: number): void {
    this.css2dRenderer.setSize(width, height)
  }

  /** 获取所有热点 mesh（用于 Raycaster） */
  public getHotspotMeshes(): THREE.Mesh[] {
    return Array.from(this.hotspots.values()).map((h) => h.mesh)
  }

  /** 按 mesh 获取部件类型 */
  public getComponentTypeByMesh(mesh: THREE.Mesh): ComponentType | null {
    for (const [type, hotspot] of this.hotspots) {
      if (hotspot.mesh === mesh) return type
    }
    return null
  }

  /** 释放资源 */
  public dispose(): void {
    this.hotspots.forEach((hotspot) => {
      hotspot.mesh.geometry.dispose()
      ;(hotspot.mesh.material as THREE.Material).dispose()
      hotspot.ring.geometry.dispose()
      ;(hotspot.ring.material as THREE.Material).dispose()
      // 移除标签 DOM
      if (hotspot.label.element.parentNode) {
        hotspot.label.element.parentNode.removeChild(hotspot.label.element)
      }
    })
    this.hotspots.clear()
    // 移除 CSS2DRenderer DOM
    if (this.css2dRenderer.domElement.parentNode) {
      this.css2dRenderer.domElement.parentNode.removeChild(this.css2dRenderer.domElement)
    }
    logger.debug('Hotspot', 'Disposed')
  }
}
