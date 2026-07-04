import * as THREE from 'three'
import { logger } from '@/utils/logger'

interface ParticleSystem {
  points: THREE.Points
  geometry: THREE.BufferGeometry
  material: THREE.PointsMaterial
  velocities: Float32Array
  start: THREE.Vector3
  end: THREE.Vector3
  active: boolean
}

interface FlowPath {
  line: THREE.Line
  marker: THREE.Mesh
  start: THREE.Vector3
  end: THREE.Vector3
  progress: number
}

/**
 * 粒子管理器
 * 负责：粒子系统、OTA 升级流光、首次加载粒子聚合、粒子池复用
 *
 * 实现说明：
 * - createFlowParticles 创建从云端流向车辆的 OTA 升级流光粒子
 * - createAggregateParticles 创建首次加载时从四周聚合到中心的粒子动画
 * - 使用 AdditiveBlending 与圆形发光纹理实现科技感粒子效果
 * - 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules，禁止 window.THREE
 */
export class ParticleManager {
  private scene: THREE.Scene
  private group: THREE.Group
  private systems: Map<string, ParticleSystem> = new Map()
  private flowPaths: Map<string, FlowPath> = new Map()
  private packetPool: THREE.InstancedMesh | null = null
  private packetCount = 150
  private clock = new THREE.Clock()

  constructor(scene: THREE.Scene, group: THREE.Group) {
    this.scene = scene
    this.group = group
    this.createPacketPool()
  }

  /**
   * 创建 OTA 升级流光粒子（从 Cloud 节点流向车辆）
   * @param id 系统标识
   * @param start 起点位置
   * @param end 终点位置
   * @param count 粒子数量
   */
  public createFlowParticles(
    id: string,
    start: THREE.Vector3,
    end: THREE.Vector3,
    count: number = 100
  ): void {
    // 移除已有同名系统
    this.removeSystem(id)

    const geometry = new THREE.BufferGeometry()
    const positions = new Float32Array(count * 3)
    const velocities = new Float32Array(count * 3)

    for (let i = 0; i < count; i++) {
      // 初始位置在起点附近随机散布
      positions[i * 3] = start.x + (Math.random() - 0.5) * 0.5
      positions[i * 3 + 1] = start.y + (Math.random() - 0.5) * 0.5
      positions[i * 3 + 2] = start.z + (Math.random() - 0.5) * 0.5
      // 速度朝向终点
      const direction = end.clone().sub(start).normalize()
      const speed = 0.5 + Math.random() * 0.5
      velocities[i * 3] = direction.x * speed
      velocities[i * 3 + 1] = direction.y * speed
      velocities[i * 3 + 2] = direction.z * speed
    }

    geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3))

    const material = new THREE.PointsMaterial({
      color: 0x00D4FF,
      size: 0.12,
      transparent: true,
      opacity: 0.85,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      map: this.createParticleTexture()
    })

    const points = new THREE.Points(geometry, material)
    points.frustumCulled = false
    this.group.add(points)

    this.createFlowPath(id, start, end)

    this.systems.set(id, {
      points,
      geometry,
      material,
      velocities,
      start: start.clone(),
      end: end.clone(),
      active: true
    })

    logger.debug('Particle', `Created flow system: ${id} (${count} particles)`)
  }

  /**
   * 创建首次加载粒子聚合动画
   * 粒子从四周聚合到车辆中心
   */
  public createAggregateParticles(count: number = 500): void {
    const id = 'boot_aggregate'
    this.removeSystem(id)

    const geometry = new THREE.BufferGeometry()
    const positions = new Float32Array(count * 3)
    const velocities = new Float32Array(count * 3)
    const center = new THREE.Vector3(0, 0.5, 0)

    for (let i = 0; i < count; i++) {
      // 初始位置在球面随机分布
      const radius = 8 + Math.random() * 4
      const theta = Math.random() * Math.PI * 2
      const phi = Math.acos(2 * Math.random() - 1)
      positions[i * 3] = radius * Math.sin(phi) * Math.cos(theta)
      positions[i * 3 + 1] = radius * Math.cos(phi)
      positions[i * 3 + 2] = radius * Math.sin(phi) * Math.sin(theta)
      // 速度朝向中心
      const direction = center.clone().sub(new THREE.Vector3(positions[i * 3], positions[i * 3 + 1], positions[i * 3 + 2])).normalize()
      const speed = 0.8 + Math.random() * 0.4
      velocities[i * 3] = direction.x * speed
      velocities[i * 3 + 1] = direction.y * speed
      velocities[i * 3 + 2] = direction.z * speed
    }

    geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3))

    const material = new THREE.PointsMaterial({
      color: 0x00D4FF,
      size: 0.14,
      transparent: true,
      opacity: 0.92,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      map: this.createParticleTexture()
    })

    const points = new THREE.Points(geometry, material)
    points.frustumCulled = false
    this.group.add(points)

    this.systems.set(id, {
      points,
      geometry,
      material,
      velocities,
      start: center.clone(),
      end: center.clone(),
      active: true
    })

    logger.debug('Particle', `Created aggregate system: ${count} particles`)
  }

  /** 创建粒子纹理（圆形发光点） */
  private createParticleTexture(): THREE.Texture {
    const canvas = document.createElement('canvas')
    canvas.width = 64
    canvas.height = 64
    const ctx = canvas.getContext('2d')!
    const gradient = ctx.createRadialGradient(32, 32, 0, 32, 32, 32)
    gradient.addColorStop(0, 'rgba(255, 255, 255, 1)')
    gradient.addColorStop(0.3, 'rgba(200, 240, 255, 0.8)')
    gradient.addColorStop(0.6, 'rgba(100, 200, 255, 0.4)')
    gradient.addColorStop(1, 'rgba(0, 0, 0, 0)')
    ctx.fillStyle = gradient
    ctx.fillRect(0, 0, 64, 64)
    const texture = new THREE.CanvasTexture(canvas)
    texture.needsUpdate = true
    return texture
  }

  /**
   * 创建 GPU InstancedMesh 数据包池，长期复用，避免升级流反复创建小 mesh。
   */
  private createPacketPool(): void {
    const geometry = new THREE.SphereGeometry(0.035, 8, 8)
    const material = new THREE.MeshBasicMaterial({
      color: 0x00D4FF,
      transparent: true,
      opacity: 0.85,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    this.packetPool = new THREE.InstancedMesh(geometry, material, this.packetCount)
    this.packetPool.name = 'ota_packet_pool'
    this.packetPool.frustumCulled = false
    this.packetPool.visible = false
    this.group.add(this.packetPool)
  }

  /**
   * 创建升级路径流光线，用 CatmullRomCurve3 形成从云端到部件的弧线。
   */
  private createFlowPath(id: string, start: THREE.Vector3, end: THREE.Vector3): void {
    this.removeFlowPath(id)
    const mid = start.clone().lerp(end, 0.5)
    mid.y += 1.2
    const curve = new THREE.CatmullRomCurve3([start.clone(), mid, end.clone()])
    const points = curve.getPoints(64)
    const geometry = new THREE.BufferGeometry().setFromPoints(points)
    const material = new THREE.LineBasicMaterial({
      color: 0x00D4FF,
      transparent: true,
      opacity: 0.42,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const line = new THREE.Line(geometry, material)
    line.name = `ota_flow_path_${id}`
    this.group.add(line)

    const marker = new THREE.Mesh(
      new THREE.SphereGeometry(0.075, 16, 16),
      new THREE.MeshBasicMaterial({
        color: 0xFFCC00,
        transparent: true,
        opacity: 0.95,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    marker.name = `ota_flow_marker_${id}`
    marker.position.copy(start)
    this.group.add(marker)

    this.flowPaths.set(id, {
      line,
      marker,
      start: start.clone(),
      end: end.clone(),
      progress: 0
    })
  }

  /** 更新升级路径的业务进度。 */
  public updateFlowProgress(id: string, progress: number): void {
    const path = this.flowPaths.get(id)
    if (!path) return
    path.progress = Math.max(0, Math.min(1, progress / 100))
  }

  /** 每帧更新粒子位置 */
  public update(): void {
    const delta = this.clock.getDelta()
    const elapsed = this.clock.elapsedTime
    this.systems.forEach((system) => {
      if (!system.active) return
      const positions = system.geometry.attributes.position.array as Float32Array
      for (let i = 0; i < positions.length; i += 3) {
        positions[i] += system.velocities[i] * delta
        positions[i + 1] += system.velocities[i + 1] * delta
        positions[i + 2] += system.velocities[i + 2] * delta

        const particlePosition = new THREE.Vector3(positions[i], positions[i + 1], positions[i + 2])
        if (particlePosition.distanceTo(system.end) < 0.26 || particlePosition.distanceTo(system.start) > 9) {
          positions[i] = system.start.x + (Math.random() - 0.5) * 0.5
          positions[i + 1] = system.start.y + (Math.random() - 0.5) * 0.5
          positions[i + 2] = system.start.z + (Math.random() - 0.5) * 0.5
        }
      }
      system.geometry.attributes.position.needsUpdate = true
    })

    this.updateFlowPaths(elapsed)
    this.updatePacketPool(elapsed)
  }

  /** 每帧更新流光路径 marker。 */
  private updateFlowPaths(elapsed: number): void {
    this.flowPaths.forEach((path) => {
      const pulse = (elapsed * 0.22 + path.progress) % 1
      const point = path.start.clone().lerp(path.end, pulse)
      point.y += Math.sin(pulse * Math.PI) * 1.2
      path.marker.position.copy(point)
      path.marker.scale.setScalar(1 + Math.sin(elapsed * 7) * 0.22)
      const material = path.line.material as THREE.LineBasicMaterial
      material.opacity = 0.32 + Math.sin(elapsed * 3 + path.progress * Math.PI) * 0.12
    })
  }

  /** 用 InstancedMesh 在所有活动路径上复用显示数据包。 */
  private updatePacketPool(elapsed: number): void {
    if (!this.packetPool) return
    const paths = Array.from(this.flowPaths.values())
    this.packetPool.visible = paths.length > 0
    if (!paths.length) return

    const matrix = new THREE.Matrix4()
    const position = new THREE.Vector3()
    for (let i = 0; i < this.packetCount; i++) {
      const path = paths[i % paths.length]
      const t = (elapsed * 0.18 + i / this.packetCount + path.progress * 0.2) % 1
      position.copy(path.start).lerp(path.end, t)
      position.y += Math.sin(t * Math.PI) * 1.2
      const scale = 0.65 + Math.sin(elapsed * 4 + i) * 0.18
      matrix.compose(
        position,
        new THREE.Quaternion(),
        new THREE.Vector3(scale, scale, scale)
      )
      this.packetPool.setMatrixAt(i, matrix)
    }
    this.packetPool.instanceMatrix.needsUpdate = true
  }

  /** 移除粒子系统 */
  public removeSystem(id: string): void {
    const system = this.systems.get(id)
    if (!system) return
    this.group.remove(system.points)
    system.geometry.dispose()
    system.material.dispose()
    if (system.material.map) system.material.map.dispose()
    this.systems.delete(id)
    this.removeFlowPath(id)
  }

  /** 移除升级路径流光线。 */
  private removeFlowPath(id: string): void {
    const path = this.flowPaths.get(id)
    if (!path) return
    this.group.remove(path.line)
    this.group.remove(path.marker)
    path.line.geometry.dispose()
    ;(path.line.material as THREE.Material).dispose()
    ;(path.marker.geometry as THREE.BufferGeometry).dispose()
    ;(path.marker.material as THREE.Material).dispose()
    this.flowPaths.delete(id)
  }

  /** 停止所有粒子系统 */
  public stopAll(): void {
    this.systems.forEach((system) => {
      system.active = false
    })
  }

  /** 清理所有粒子系统与流光线（模式切换时调用，保留 ParticleManager 可继续使用） */
  public clearAll(): void {
    this.systems.forEach((_, id) => this.removeSystem(id))
    this.systems.clear()
    this.flowPaths.forEach((_, id) => this.removeFlowPath(id))
    this.flowPaths.clear()
    logger.debug('Particle', 'Cleared all systems (mode switch)')
  }

  /** 释放所有资源 */
  public dispose(): void {
    this.systems.forEach((_, id) => this.removeSystem(id))
    this.systems.clear()
    this.flowPaths.forEach((_, id) => this.removeFlowPath(id))
    this.flowPaths.clear()
    if (this.packetPool) {
      this.group.remove(this.packetPool)
      this.packetPool.geometry.dispose()
      ;(this.packetPool.material as THREE.Material).dispose()
      this.packetPool = null
    }
    logger.debug('Particle', 'Disposed')
  }
}
