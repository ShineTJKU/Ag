/**
 * DemoNodeFactory — 全息节点工厂
 *
 * 设计理念：科幻指挥中心 + 全息投影
 * 创建全息风格的安全节点、流光通道、阶段特效与全息地面网格。
 *
 * 所有发光材质使用 emissive + emissiveIntensity + transparent + AdditiveBlending，
 * 粒子使用 CanvasTexture 实现柔和发光，高 emissive 触发 Bloom 后处理辉光。
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules import，禁止 window.THREE
 */
import * as THREE from 'three'
import type { TrustFlowPhase } from '@/three/config/demoScene.config'

// ============ 阶段颜色方案 ============

export const PHASE_COLORS: Record<TrustFlowPhase, number> & Record<string, number> = {
  IDLE: 0x59d9f6,
  RELEASE_PACKAGE_PREP: 0x59d9f6,
  FIRMWARE_RELEASE_ONCHAIN: 0xb488ff,
  OTA_ACCESS_GRANT_ONCHAIN: 0xb488ff,
  RELEASE_PUBLISH_CONFIRMED: 0x23f7a2,
  MANIFEST_CHUNKS_DOWNLOAD: 0x78f6ff,
  GATEWAY_CHAIN_RELEASE_QUERY: 0xb488ff,
  GATEWAY_RELEASE_HASH_VERIFY: 0x23f7a2,
  GATEWAY_GRANT_QUERY: 0xb488ff,
  GATEWAY_GRANT_VERIFY: 0x23f7a2,
  KEY_GRANT_DECRYPT_VERIFY: 0xffcc4d,
  AB_SLOT_STAGE: 0xffcc4d,
  BOOT_ACTIVATE_VERIFY: 0xff9944,
  INSTALL_REPORT_ATTESTATION: 0x23f7a2,
  EVIDENCE_HASH_CHAIN: 0x23f7a2,
  MERKLE_ROOT_BUILD: 0x23f7a2,
  BESU_ANCHOR: 0xb488ff,
  AUDIT_TRACE: 0x23f7a2,
  COMPLETE: 0x00ff88,
  // V2X 攻防阶段颜色
  V2X_AD_NORMAL_BROADCAST: 0x44e4ff,
  V2X_AD_BFT_VOTE: 0x59d9f6,
  V2X_AD_QUORUM_REACHED: 0x00ff88,
  V2X_AD_ATTACK_FORGE: 0xff2222,
  V2X_AD_DEFENSE_UNTRUSTED: 0xff4444,
  V2X_AD_ATTACK_VALID_MALICIOUS: 0xff3355,
  V2X_AD_DEFENSE_CONFLICT_DENY: 0xff4f6d,
  V2X_AD_ATTACK_SYBIL: 0xff2d2d,
  V2X_AD_DEFENSE_CANDIDATE: 0xffaa00,
  V2X_AD_COMPLETE: 0x00ff88,
  // 数字钥匙攻防阶段颜色
  DK_AD_NORMAL_REQUEST: 0xffcc44,
  DK_AD_SIGNATURE_VERIFY: 0xffcc44,
  DK_AD_NONCE_CHECK: 0xffcc44,
  DK_AD_GRANT_CHECK: 0xffcc44,
  DK_AD_AUTHORIZED: 0x00ff88,
  DK_AD_ATTACK_REPLAY: 0xff2222,
  DK_AD_DEFENSE_REPLAY_DENY: 0xff3333,
  DK_AD_ATTACK_FORGE_SIG: 0xff2d2d,
  DK_AD_DEFENSE_INVALID_SIG: 0xff5500,
  DK_AD_ATTACK_REVOKED: 0xff2d2d,
  DK_AD_DEFENSE_REVOKED_DENY: 0xdd3333,
  DK_AD_COMPLETE: 0x00ff88
}

// ============ 工具函数 ============

/**
 * 创建发光粒子纹理（柔和径向渐变）
 * 用于 PointsMaterial 和精灵发光效果
 */
function createGlowTexture(): THREE.CanvasTexture {
  const canvas = document.createElement('canvas')
  canvas.width = 64
  canvas.height = 64
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('2D canvas context unavailable')
  const gradient = ctx.createRadialGradient(32, 32, 0, 32, 32, 32)
  gradient.addColorStop(0, 'rgba(255,255,255,1)')
  gradient.addColorStop(0.3, 'rgba(200,240,255,0.85)')
  gradient.addColorStop(0.6, 'rgba(100,200,255,0.35)')
  gradient.addColorStop(1, 'rgba(0,0,0,0)')
  ctx.fillStyle = gradient
  ctx.fillRect(0, 0, 64, 64)
  const texture = new THREE.CanvasTexture(canvas)
  texture.colorSpace = THREE.SRGBColorSpace
  return texture
}

/**
 * 获取设备像素比（限制最大 2x 避免性能问题）
 */
function getDPR(): number {
  const dpr = typeof window !== 'undefined' ? window.devicePixelRatio || 1 : 1
  return Math.min(dpr, 2)
}

/**
 * 创建全息风格画布标签纹理
 * 使用 DPR 适配确保高分辨率渲染，降低 shadowBlur 避免文字发糊
 * @param text 标签文字
 * @param width 逻辑画布宽度
 * @param height 逻辑画布高度
 * @returns CanvasTexture
 */
function createCanvasLabel(text: string, width = 320, height = 72): THREE.CanvasTexture {
  const dpr = getDPR()
  const canvas = document.createElement('canvas')
  canvas.width = width * dpr
  canvas.height = height * dpr
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('2D canvas context unavailable')

  // 按 DPR 缩放上下文，使绘制坐标与逻辑尺寸一致
  ctx.scale(dpr, dpr)

  ctx.clearRect(0, 0, width, height)
  // 深色半透明背景
  ctx.fillStyle = 'rgba(4, 16, 28, 0.82)'
  ctx.strokeStyle = 'rgba(74, 158, 255, 0.85)'
  ctx.lineWidth = 2
  ctx.beginPath()
  ctx.roundRect(6, 6, width - 12, height - 12, 14)
  ctx.fill()
  ctx.stroke()

  // 内层发光边框
  ctx.strokeStyle = 'rgba(120, 240, 255, 0.4)'
  ctx.lineWidth = 1
  ctx.beginPath()
  ctx.roundRect(10, 10, width - 20, height - 20, 10)
  ctx.stroke()

  // 带辉光的文字 — 降低 shadowBlur 避免模糊
  ctx.shadowColor = 'rgba(74, 158, 255, 0.6)'
  ctx.shadowBlur = 3
  ctx.fillStyle = '#e0faff'
  ctx.font = '600 24px "Segoe UI", "PingFang SC", sans-serif'
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.fillText(text, width / 2, height / 2)

  const texture = new THREE.CanvasTexture(canvas)
  texture.colorSpace = THREE.SRGBColorSpace
  // 设置各向异性过滤提升倾斜视角清晰度
  texture.minFilter = THREE.LinearFilter
  texture.magFilter = THREE.LinearFilter
  texture.generateMipmaps = false
  return texture
}

/**
 * 创建标签精灵
 * @param text 标签文字
 * @param scale 缩放比例
 * @returns THREE.Sprite
 */
function createLabelSprite(text: string, scale = 2.2): THREE.Sprite {
  const texture = createCanvasLabel(text)
  const material = new THREE.SpriteMaterial({
    map: texture,
    transparent: true,
    depthWrite: false
  })
  const sprite = new THREE.Sprite(material)
  sprite.scale.set(scale * 2.15, scale * 0.48, 1)
  sprite.renderOrder = 20
  return sprite
}

/**
 * 创建紧凑型画布标签纹理（用于模块标签）
 * 同样使用 DPR 适配确保高分辨率渲染
 * @param text 标签文字
 * @param width 逻辑画布宽度
 * @param height 逻辑画布高度
 * @returns CanvasTexture
 */
function createCompactCanvasLabel(text: string, width = 300, height = 54): THREE.CanvasTexture {
  const dpr = getDPR()
  const canvas = document.createElement('canvas')
  canvas.width = width * dpr
  canvas.height = height * dpr
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('2D canvas context unavailable')

  ctx.scale(dpr, dpr)

  ctx.clearRect(0, 0, width, height)
  ctx.fillStyle = 'rgba(6, 20, 32, 0.78)'
  ctx.strokeStyle = 'rgba(74, 158, 255, 0.6)'
  ctx.lineWidth = 1.5
  ctx.beginPath()
  ctx.roundRect(5, 5, width - 10, height - 10, 10)
  ctx.fill()
  ctx.stroke()

  ctx.shadowColor = 'rgba(74, 158, 255, 0.4)'
  ctx.shadowBlur = 2
  ctx.fillStyle = '#c8f4ff'
  ctx.font = '600 17px "Segoe UI", "PingFang SC", sans-serif'
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.fillText(text, width / 2, height / 2)

  const texture = new THREE.CanvasTexture(canvas)
  texture.colorSpace = THREE.SRGBColorSpace
  texture.minFilter = THREE.LinearFilter
  texture.magFilter = THREE.LinearFilter
  texture.generateMipmaps = false
  return texture
}

/**
 * 创建脉冲呼吸盘（地面光环）
 * @param color 颜色
 * @param radius 外半径
 * @param opacity 透明度
 * @returns THREE.Mesh（RingGeometry，水平朝向）
 */
function createPulseDisc(color: number, radius: number, opacity: number): THREE.Mesh {
  const geometry = new THREE.RingGeometry(radius * 0.7, radius, 48)
  const material = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity,
    side: THREE.DoubleSide,
    depthWrite: false,
    blending: THREE.AdditiveBlending
  })
  const ring = new THREE.Mesh(geometry, material)
  ring.rotation.x = -Math.PI / 2
  ring.renderOrder = 12
  return ring
}

/**
 * 创建定位光环（远距离可视标记）
 * 大半径半透明环，帮助用户从远处识别节点位置
 * @param color 颜色
 * @param radius 半径
 * @returns THREE.Mesh
 */
function createLocatorRing(color: number, radius: number): THREE.Mesh {
  const geometry = new THREE.RingGeometry(radius * 0.85, radius, 64)
  const material = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: 0.18,
    side: THREE.DoubleSide,
    depthWrite: false,
    blending: THREE.AdditiveBlending
  })
  const ring = new THREE.Mesh(geometry, material)
  ring.rotation.x = -Math.PI / 2
  ring.renderOrder = 10
  ring.name = 'locatorRing'
  return ring
}

// ============ 接口定义 ============

/**
 * 演示节点包 — 包含节点根 Group、脉冲盘和发光强调网格
 */
export interface DemoNodeBundle {
  /** 节点根 Group */
  root: THREE.Group
  /** 地面脉冲呼吸盘 */
  pulse: THREE.Mesh
  /** 发光强调网格列表（用于 active/dim 切换 emissive） */
  accentMeshes: THREE.Mesh[]
  /** 需要持续旋转的装饰对象（如全息环、扫描环） */
  spinMeshes?: THREE.Object3D[]
  /** 需要上下浮动的对象 */
  floatMeshes?: THREE.Object3D[]
}

/**
 * 阶段特效上下文 — 提供节点位置等信息
 */
export interface PhaseEffectContext {
  /** 所有安全节点的位置映射 */
  nodePositions: Map<string, THREE.Vector3>
  /** 主车辆锚点位置 */
  vehiclePosition: THREE.Vector3
  /** 当前阶段颜色 */
  phaseColor: number
}

/**
 * 阶段特效 — 包含根 Group、逐帧更新函数和释放函数
 */
export interface PhaseEffect {
  /** 特效根 Group（添加到场景中） */
  root: THREE.Group
  /** 逐帧更新（elapsedSeconds 已经过秒数，progress 阶段进度 0-1） */
  update: (elapsedSeconds: number, progress: number) => void
  /** 释放资源 */
  dispose: () => void
}

/**
 * 全息地面网格 — 包含 Mesh 和 ShaderMaterial
 */
export interface HologramGrid {
  mesh: THREE.Mesh
  material: THREE.ShaderMaterial
}

// ============ 全息地面网格着色器 ============

const GRID_VERTEX_SHADER = /* glsl */ `
  varying vec3 vWorldPos;
  void main() {
    vec4 worldPos = modelMatrix * vec4(position, 1.0);
    vWorldPos = worldPos.xyz;
    gl_Position = projectionMatrix * viewMatrix * worldPos;
  }
`

const GRID_FRAGMENT_SHADER = /* glsl */ `
  varying vec3 vWorldPos;
  uniform float uTime;
  uniform vec3 uColor;
  uniform float uGridSize;
  uniform float uMaxDist;

  float gridFactor(vec2 coord, float size) {
    vec2 grid = abs(fract(coord / size - 0.5) - 0.5) / fwidth(coord / size);
    float line = min(grid.x, grid.y);
    return 1.0 - min(line, 1.0);
  }

  void main() {
    float grid = gridFactor(vWorldPos.xz, uGridSize);
    float dist = length(vWorldPos.xz);

    // 从中心向外扩散的脉冲波
    float wave = sin(dist * 0.35 - uTime * 2.2) * 0.5 + 0.5;
    wave *= smoothstep(uMaxDist, 0.0, dist);

    // 整体呼吸脉冲
    float pulse = sin(uTime * 1.5) * 0.25 + 0.75;

    float intensity = grid * (0.15 + 0.55 * wave + 0.3 * pulse);
    float fade = 1.0 - smoothstep(uMaxDist * 0.6, uMaxDist, dist);

    gl_FragColor = vec4(uColor * intensity, intensity * fade * 0.55);
  }
`

// ============ 主工厂类 ============

/**
 * 全息节点工厂
 * 创建科幻指挥中心风格的全息投影节点、流光通道、阶段特效与全息地面网格。
 */
export class DemoNodeFactory {
  /**
   * 创建通用标签精灵。
   * 供运行态节点（如 V2X 投票指示器）在状态变化时重建标签使用。
   */
  public static createLabelSprite(text: string, scale = 2.2): THREE.Sprite {
    return createLabelSprite(text, scale)
  }

  // ============ 模块标签 ============

  /**
   * 创建模块标签精灵（紧凑型）
   * @param text 模块名称
   * @param scale 缩放比例
   * @returns THREE.Sprite
   */
  public static createModuleLabel(text: string, scale = 0.72): THREE.Sprite {
    const texture = createCompactCanvasLabel(text)
    const material = new THREE.SpriteMaterial({
      map: texture,
      transparent: true,
      opacity: 0.85,
      depthWrite: false
    })
    const sprite = new THREE.Sprite(material)
    sprite.name = `moduleLabel_${text.replace(/\W+/g, '_')}`
    sprite.scale.set(scale * 2.6, scale * 0.48, 1)
    sprite.renderOrder = 22
    return sprite
  }

  // ============ 全息节点创建 ============

  /**
   * 创建云服务全息节点 — 悬浮数据中心
   * 3 层旋转环（TorusGeometry）+ 中心球体 + 上升数据粒子
   * emissive 强度高，触发 Bloom 辉光
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createCloudNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'cloudServiceNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 底座圆盘
    const base = new THREE.Mesh(
      new THREE.CylinderGeometry(1.35, 1.6, 0.2, 36),
      new THREE.MeshStandardMaterial({
        color: 0x0a2331,
        emissive: color,
        emissiveIntensity: 0.18,
        roughness: 0.38,
        metalness: 0.28,
        transparent: true,
        opacity: 0.92
      })
    )
    root.add(base)

    // 3 层旋转全息环
    const ringConfigs: { radius: number; tube: number; rotX: number; rotY: number; rotZ: number; speed: number }[] = [
      { radius: 1.4, tube: 0.04, rotX: Math.PI / 2, rotY: 0, rotZ: 0, speed: 0.3 },
      { radius: 1.15, tube: 0.035, rotX: Math.PI / 3, rotY: 0, rotZ: Math.PI / 4, speed: -0.4 },
      { radius: 0.9, tube: 0.03, rotX: Math.PI / 2.5, rotY: Math.PI / 3, rotZ: 0, speed: 0.5 }
    ]
    ringConfigs.forEach((cfg, index) => {
      const ring = new THREE.Mesh(
        new THREE.TorusGeometry(cfg.radius, cfg.tube, 12, 64),
        new THREE.MeshStandardMaterial({
          color: 0x88e8ff,
          emissive: color,
          emissiveIntensity: 0.35,
          transparent: true,
          opacity: 0.7,
          roughness: 0.15,
          metalness: 0.05,
          blending: THREE.AdditiveBlending
        })
      )
      ring.rotation.set(cfg.rotX, cfg.rotY, cfg.rotZ)
      ring.position.y = 0.7
      ring.name = `cloud_ring_${index}`
      ring.userData.spinSpeed = cfg.speed
      root.add(ring)
      accentMeshes.push(ring)
      spinMeshes.push(ring)
    })

    // 中心球体（高 emissive）
    const core = new THREE.Mesh(
      new THREE.SphereGeometry(0.5, 32, 32),
      new THREE.MeshStandardMaterial({
        color: 0xaaf2ff,
        emissive: color,
        emissiveIntensity: 0.38,
        transparent: true,
        opacity: 0.6,
        roughness: 0.1,
        metalness: 0.0,
        blending: THREE.AdditiveBlending
      })
    )
    core.position.y = 0.7
    core.name = 'cloud_core'
    root.add(core)
    accentMeshes.push(core)
    floatMeshes.push(core)

    // 上升数据粒子
    const particleCount = 14
    const particleGeo = new THREE.BufferGeometry()
    const particlePositions = new Float32Array(particleCount * 3)
    const particleOffsets = new Float32Array(particleCount)
    for (let i = 0; i < particleCount; i++) {
      const angle = (i / particleCount) * Math.PI * 2
      const radius = 0.6 + Math.random() * 0.6
      particlePositions[i * 3] = Math.cos(angle) * radius
      particlePositions[i * 3 + 1] = Math.random() * 1.8
      particlePositions[i * 3 + 2] = Math.sin(angle) * radius
      particleOffsets[i] = Math.random()
    }
    particleGeo.setAttribute('position', new THREE.BufferAttribute(particlePositions, 3))
    const particleMat = new THREE.PointsMaterial({
      color,
      size: 0.12,
      transparent: true,
      opacity: 0.7,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      map: createGlowTexture(),
      sizeAttenuation: true
    })
    const particles = new THREE.Points(particleGeo, particleMat)
    particles.name = 'cloud_particles'
    particles.userData.particleOffsets = particleOffsets
    particles.userData.particleCount = particleCount
    root.add(particles)

    // 标签
    const labelSprite = createLabelSprite(label, 1.35)
    labelSprite.position.set(0, 2.0, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 2.2, 0.2)
    pulse.position.y = -0.02
    root.add(pulse)

    // 定位光环（远距离可视标记）
    const locator = createLocatorRing(color, 2.8)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建路侧单元信标全息节点
   * 圆柱基座 + 顶部灯塔球 + 旋转扫描环（RingGeometry）
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createRsuNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = label
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    const metalMaterial = new THREE.MeshStandardMaterial({
      color: 0x0d2231,
      emissive: color,
      emissiveIntensity: 0.08,
      roughness: 0.42,
      metalness: 0.62
    })

    // 圆柱基座
    const base = new THREE.Mesh(new THREE.CylinderGeometry(0.34, 0.46, 0.16, 28), metalMaterial)
    base.position.y = 0.08
    root.add(base)

    // 核心柱体
    const core = new THREE.Mesh(new THREE.CylinderGeometry(0.2, 0.24, 0.42, 18), metalMaterial)
    core.position.y = 0.36
    root.add(core)
    accentMeshes.push(core)

    // 顶部灯塔球（高 emissive）
    const beacon = new THREE.Mesh(
      new THREE.SphereGeometry(0.16, 24, 24),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.9,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    beacon.position.set(0, 0.68, 0)
    beacon.name = 'rsu_beacon'
    root.add(beacon)
    accentMeshes.push(beacon)
    floatMeshes.push(beacon)

    // 旋转扫描环（水平 RingGeometry）
    const scanRing = new THREE.Mesh(
      new THREE.RingGeometry(0.3, 0.42, 48),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.5,
        side: THREE.DoubleSide,
        depthWrite: false,
        blending: THREE.AdditiveBlending
      })
    )
    scanRing.rotation.x = -Math.PI / 2
    scanRing.position.y = 0.68
    scanRing.name = 'rsu_scan_ring'
    scanRing.userData.spinSpeed = 1.5
    root.add(scanRing)
    accentMeshes.push(scanRing)
    spinMeshes.push(scanRing)

    // 标签
    const labelSprite = createLabelSprite(label, 1.25)
    labelSprite.position.set(0, 1.35, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.8, 0.18)
    pulse.position.y = 0.02
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 1.2)
    locator.position.y = 0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建安全网关全息节点
   * Box 主体 + Octahedron 盾牌 + 能量屏障球（SphereGeometry wireframe）
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createGatewayNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'gatewayNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    // ====== 六棱台主体（替代长方体）======
    // 用 LatheGeometry 创建倒梯形六棱柱，视觉上更像安全网关模块
    const hexProfile: THREE.Vector2[] = []
    const topRadius = 0.55
    const bottomRadius = 0.8
    const bodyHeight = 0.7
    hexProfile.push(new THREE.Vector2(bottomRadius, 0))
    hexProfile.push(new THREE.Vector2(bottomRadius, bodyHeight * 0.15))
    hexProfile.push(new THREE.Vector2(topRadius + 0.05, bodyHeight * 0.2))
    hexProfile.push(new THREE.Vector2(topRadius, bodyHeight * 0.5))
    hexProfile.push(new THREE.Vector2(topRadius - 0.05, bodyHeight * 0.85))
    hexProfile.push(new THREE.Vector2(topRadius * 0.6, bodyHeight))
    const body = new THREE.Mesh(
      new THREE.LatheGeometry(hexProfile, 6),
      new THREE.MeshPhysicalMaterial({
        color: 0x0e1e30,
        emissive: color,
        emissiveIntensity: 0.18,
        roughness: 0.22,
        metalness: 0.3,
        transmission: 0.15,
        transparent: true,
        opacity: 0.85,
        side: THREE.DoubleSide
      })
    )
    body.name = 'gateway_hex_body'
    root.add(body)
    accentMeshes.push(body)

    // ====== 中心八面体核心（悬浮旋转）======
    const core = new THREE.Mesh(
      new THREE.OctahedronGeometry(0.4, 0),
      new THREE.MeshStandardMaterial({
        color: 0xb4f7ff,
        emissive: color,
        emissiveIntensity: 0.4,
        roughness: 0.1,
        metalness: 0.05,
        transparent: true,
        opacity: 0.75,
        blending: THREE.AdditiveBlending
      })
    )
    core.scale.set(1.0, 1.3, 0.6)
    core.position.y = bodyHeight * 0.45
    core.name = 'gateway_core'
    root.add(core)
    accentMeshes.push(core)
    floatMeshes.push(core)
    spinMeshes.push(core)

    // ====== 双层全息环 ======
    const outerRing = new THREE.Mesh(
      new THREE.TorusGeometry(1.1, 0.04, 12, 48),
      new THREE.MeshStandardMaterial({
        color: 0x88e8ff,
        emissive: color,
        emissiveIntensity: 0.35,
        transparent: true,
        opacity: 0.7,
        roughness: 0.1,
        blending: THREE.AdditiveBlending
      })
    )
    outerRing.rotation.x = Math.PI / 2
    outerRing.position.y = bodyHeight * 0.2
    outerRing.name = 'gateway_outer_ring'
    outerRing.userData.spinSpeed = 0.4
    root.add(outerRing)
    accentMeshes.push(outerRing)
    spinMeshes.push(outerRing)

    const innerRing = new THREE.Mesh(
      new THREE.TorusGeometry(0.75, 0.035, 12, 48),
      new THREE.MeshStandardMaterial({
        color: 0xaaf2ff,
        emissive: color,
        emissiveIntensity: 0.45,
        transparent: true,
        opacity: 0.8,
        roughness: 0.1,
        blending: THREE.AdditiveBlending
      })
    )
    innerRing.rotation.x = Math.PI / 3
    innerRing.rotation.z = Math.PI / 6
    innerRing.position.y = bodyHeight * 0.35
    innerRing.name = 'gateway_inner_ring'
    innerRing.userData.spinSpeed = -0.6
    root.add(innerRing)
    accentMeshes.push(innerRing)
    spinMeshes.push(innerRing)

    // ====== 能量屏障球 ======
    const barrier = new THREE.Mesh(
      new THREE.IcosahedronGeometry(0.95, 1),
      new THREE.MeshBasicMaterial({
        color,
        wireframe: true,
        transparent: true,
        opacity: 0.2,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    barrier.position.y = bodyHeight * 0.3
    barrier.name = 'gateway_barrier'
    barrier.userData.spinSpeed = 0.2
    root.add(barrier)
    accentMeshes.push(barrier)
    spinMeshes.push(barrier)

    // ====== 垂直数据流线 ======
    for (let i = 0; i < 3; i++) {
      const angle = (i / 3) * Math.PI * 2
      const lineGeom = new THREE.CylinderGeometry(0.015, 0.015, 1.2, 6)
      const lineMat = new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.3,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
      const line = new THREE.Mesh(lineGeom, lineMat)
      line.position.set(Math.cos(angle) * 0.5, bodyHeight * 0.6 + 0.4, Math.sin(angle) * 0.5)
      line.name = `gateway_stream_${i}`
      root.add(line)
      accentMeshes.push(line)
    }

    // 标签
    const labelSprite = createLabelSprite(label, 1.25)
    labelSprite.position.set(0, 1.6, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 1.1, 0.22)
    pulse.position.y = -0.02
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 1.7)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建证据节点全息节点
   * 3 个堆叠方块 + TorusKnot 锚 + 链接线
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createEvidenceNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'evidenceAnchorNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    const material = new THREE.MeshStandardMaterial({
      color: 0x122536,
      emissive: color,
      emissiveIntensity: 0.1,
      roughness: 0.32,
      metalness: 0.34,
      transparent: true,
      opacity: 0.85
    })

    // 3 个堆叠方块
    const stackPositions: { x: number; y: number; h: number }[] = [
      { x: -0.24, y: 0.45, h: 1.0 },
      { x: 0, y: 0.55, h: 1.18 },
      { x: 0.24, y: 0.65, h: 1.36 }
    ]
    stackPositions.forEach((cfg, index) => {
      const stack = new THREE.Mesh(new THREE.BoxGeometry(0.32, cfg.h, 0.5), material)
      stack.position.set(cfg.x, cfg.y, 0)
      stack.name = `evidence_stack_${index}`
      root.add(stack)
      accentMeshes.push(stack)
    })

    // TorusKnot 锚（旋转）
    const anchor = new THREE.Mesh(
      new THREE.TorusKnotGeometry(0.18, 0.045, 56, 10),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.65,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    anchor.position.set(0.68, 0.84, 0)
    anchor.rotation.y = Math.PI / 2
    anchor.name = 'evidence_anchor'
    anchor.userData.spinSpeed = 0.8
    root.add(anchor)
    accentMeshes.push(anchor)
    spinMeshes.push(anchor)
    floatMeshes.push(anchor)

    // 连接线（方块之间的发光线段）
    const lineGeo = new THREE.BufferGeometry().setFromPoints([
      new THREE.Vector3(-0.24, 0.95, 0),
      new THREE.Vector3(0, 1.1, 0),
      new THREE.Vector3(0, 1.1, 0),
      new THREE.Vector3(0.24, 1.3, 0)
    ])
    const lineMat = new THREE.LineBasicMaterial({
      color,
      transparent: true,
      opacity: 0.4,
      blending: THREE.AdditiveBlending
    })
    const lines = new THREE.LineSegments(lineGeo, lineMat)
    root.add(lines)

    // 标签
    const labelSprite = createLabelSprite(label, 1.25)
    labelSprite.position.set(0, 1.7, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.95, 0.16)
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 1.4)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建区块链节点全息节点
   * 4 个链式方块 + Cylinder 链接 + 共识脉冲环
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createBlockchainNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'blockchainTrustNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []

    const blockMaterial = new THREE.MeshStandardMaterial({
      color: 0x10283a,
      emissive: color,
      emissiveIntensity: 0.08,
      roughness: 0.22,
      metalness: 0.42,
      transparent: true,
      opacity: 0.92
    })

    // 4 个链式方块
    const blockXPositions = [-1.2, -0.4, 0.4, 1.2]
    blockXPositions.forEach((x, index) => {
      const cube = new THREE.Mesh(new THREE.BoxGeometry(0.52, 0.52, 0.52), blockMaterial)
      cube.position.set(x, index % 2 === 0 ? 0 : 0.45, 0)
      cube.name = `block_${index}`
      root.add(cube)
      accentMeshes.push(cube)

      // Cylinder 链接
      if (index < 3) {
        const link = new THREE.Mesh(
          new THREE.CylinderGeometry(0.04, 0.04, 0.9, 8),
          new THREE.MeshBasicMaterial({
            color,
            transparent: true,
            opacity: 0.4,
            blending: THREE.AdditiveBlending
          })
        )
        link.rotation.z = Math.PI / 2
        link.position.set(x + 0.4, 0.22, 0)
        root.add(link)
      }
    })

    // 共识脉冲环（水平旋转环）
    const consensusRing = new THREE.Mesh(
      new THREE.TorusGeometry(1.4, 0.025, 8, 48),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.4,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    consensusRing.rotation.x = Math.PI / 2
    consensusRing.position.y = 0.25
    consensusRing.name = 'consensus_ring'
    consensusRing.userData.spinSpeed = 0.6
    root.add(consensusRing)
    accentMeshes.push(consensusRing)
    spinMeshes.push(consensusRing)

    // 标签
    const labelSprite = createLabelSprite(label, 1.35)
    labelSprite.position.set(0, 1.7, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 1.6, 0.14)
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 2.2)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes }
  }

  /**
   * 创建前端控制台全息节点 — 显示器形状
   * 竖立扁平 Box 作为屏幕 + 底座 Cylinder + 屏幕发光线条（模拟 UI 元素）
   * emissive 较低，体现"显示终端"特征
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createFrontendNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'frontendConsoleNode'
    const accentMeshes: THREE.Mesh[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 底座圆柱
    const base = new THREE.Mesh(
      new THREE.CylinderGeometry(0.35, 0.5, 0.15, 24),
      new THREE.MeshStandardMaterial({
        color: 0x0a2331,
        emissive: color,
        emissiveIntensity: 0.06,
        roughness: 0.4,
        metalness: 0.5,
        transparent: true,
        opacity: 0.9
      })
    )
    base.position.y = 0.075
    root.add(base)

    // 底座支撑杆
    const stem = new THREE.Mesh(
      new THREE.CylinderGeometry(0.06, 0.08, 0.4, 12),
      new THREE.MeshStandardMaterial({
        color: 0x0d2a3a,
        emissive: color,
        emissiveIntensity: 0.04,
        roughness: 0.5,
        metalness: 0.6
      })
    )
    stem.position.y = 0.35
    root.add(stem)

    // 竖立屏幕（扁平 Box）
    const screen = new THREE.Mesh(
      new THREE.BoxGeometry(1.2, 0.8, 0.08),
      new THREE.MeshStandardMaterial({
        color: 0x0a1e2a,
        emissive: color,
        emissiveIntensity: 0.1,
        roughness: 0.2,
        metalness: 0.15,
        transparent: true,
        opacity: 0.85
      })
    )
    screen.position.set(0, 0.9, 0)
    screen.name = 'frontend_screen'
    root.add(screen)
    accentMeshes.push(screen)
    floatMeshes.push(screen)

    // 屏幕发光线条（模拟 UI 元素）
    const linePoints: THREE.Vector3[] = []
    const screenW = 1.0
    const screenH = 0.62
    const screenY = 0.9
    const screenZ = 0.045
    // 水平线 4 条
    for (let row = 0; row < 4; row++) {
      const y = screenY - screenH * 0.35 + row * (screenH * 0.22)
      linePoints.push(new THREE.Vector3(-screenW / 2, y, screenZ))
      linePoints.push(new THREE.Vector3(screenW / 2, y, screenZ))
    }
    // 竖直线 2 条
    for (let col = 0; col < 2; col++) {
      const x = -screenW * 0.25 + col * (screenW * 0.5)
      linePoints.push(new THREE.Vector3(x, screenY - screenH * 0.35, screenZ))
      linePoints.push(new THREE.Vector3(x, screenY + screenH * 0.3, screenZ))
    }
    const uiLineGeo = new THREE.BufferGeometry().setFromPoints(linePoints)
    const uiLineMat = new THREE.LineBasicMaterial({
      color,
      transparent: true,
      opacity: 0.45,
      blending: THREE.AdditiveBlending
    })
    const uiLines = new THREE.LineSegments(uiLineGeo, uiLineMat)
    root.add(uiLines)

    // 标签
    const labelSprite = createLabelSprite(label, 1.25)
    labelSprite.position.set(0, 1.55, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.7, 0.16)
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 1.1)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, floatMeshes }
  }

  /**
   * 创建信号塔全息节点 — 信号塔形状
   * 细高圆柱 + 顶部 3 层伞状 ConeGeometry（从小到大）+ 顶端发光球
   * 整体高瘦，与 Gateway 的扁平 Box 完全不同
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createSignalNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'signalNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    // ─── 异步中枢（Asynchronous Hub）设计 ───
    // 扁平六边形棱柱主体 — 代表消息中间件的稳定与高效
    const hubGeo = new THREE.CylinderGeometry(0.38, 0.38, 0.22, 6)
    const hubMat = new THREE.MeshStandardMaterial({
      color: 0x0d2231,
      emissive: color,
      emissiveIntensity: 0.15,
      roughness: 0.3,
      metalness: 0.55,
      transparent: true,
      opacity: 0.85
    })
    const hub = new THREE.Mesh(hubGeo, hubMat)
    hub.position.y = 0.12
    hub.name = 'signal_hub'
    root.add(hub)
    accentMeshes.push(hub)

    // 中心内核球 — 消息汇聚点
    const coreGeo = new THREE.SphereGeometry(0.14, 14, 14)
    const coreMat = new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: 0.85,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const core = new THREE.Mesh(coreGeo, coreMat)
    core.position.y = 0.12
    core.name = 'signal_core'
    root.add(core)
    accentMeshes.push(core)
    floatMeshes.push(core)

    // 旋转数据环 1 — 内环（快速旋转，代表消息流转）
    const ring1Geo = new THREE.TorusGeometry(0.42, 0.04, 8, 24)
    const ring1Mat = new THREE.MeshBasicMaterial({
      color: 0x44e4ff,
      transparent: true,
      opacity: 0.55,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const ring1 = new THREE.Mesh(ring1Geo, ring1Mat)
    ring1.position.y = 0.12
    ring1.rotation.x = Math.PI / 2
    ring1.name = 'signal_ring_1'
    ring1.userData.spinSpeed = 0.8
    root.add(ring1)
    accentMeshes.push(ring1)
    spinMeshes.push(ring1)

    // 旋转数据环 2 — 外环（慢旋转，代表多播分发）
    const ring2Geo = new THREE.TorusGeometry(0.6, 0.03, 8, 32)
    const ring2Mat = new THREE.MeshBasicMaterial({
      color: 0x88e8ff,
      transparent: true,
      opacity: 0.35,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const ring2 = new THREE.Mesh(ring2Geo, ring2Mat)
    ring2.position.y = 0.12
    ring2.rotation.x = Math.PI * 0.35
    ring2.rotation.z = Math.PI * 0.25
    ring2.name = 'signal_ring_2'
    ring2.userData.spinSpeed = 0.35
    root.add(ring2)
    accentMeshes.push(ring2)
    spinMeshes.push(ring2)

    // 6 条数据通道线 — 向六边形角辐射（代表信号分发）
    for (let i = 0; i < 6; i++) {
      const angle = (i / 6) * Math.PI * 2
      const channelGeo = new THREE.BufferGeometry().setFromPoints([
        new THREE.Vector3(0, 0.12, 0),
        new THREE.Vector3(Math.cos(angle) * 0.72, 0.12, Math.sin(angle) * 0.72)
      ])
      const channelMat = new THREE.LineBasicMaterial({
        color,
        transparent: true,
        opacity: 0.4,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
      const channel = new THREE.Line(channelGeo, channelMat)
      channel.name = `signal_channel_${i}`
      root.add(channel)
    }

    // 标签
    const labelSprite = createLabelSprite(label, 1.2)
    labelSprite.position.set(0, 0.85, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.6, 0.16)
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 0.95)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建 ECU 芯片全息节点 — 电路板形状
   * 扁平方形 Box + 表面细线网格（模拟引脚）+ 4 角发光点
   * 像一块电路板，与 Gateway 的带盾牌 Box 完全不同
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createEcuNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'ecuNode'
    const accentMeshes: THREE.Mesh[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 扁平方形芯片主体
    const chip = new THREE.Mesh(
      new THREE.BoxGeometry(0.9, 0.2, 0.9),
      new THREE.MeshStandardMaterial({
        color: 0x0a2a1a,
        emissive: color,
        emissiveIntensity: 0.1,
        roughness: 0.3,
        metalness: 0.4,
        transparent: true,
        opacity: 0.85
      })
    )
    chip.position.y = 0.1
    chip.name = 'ecu_chip'
    root.add(chip)
    accentMeshes.push(chip)

    // 表面细线网格（模拟引脚走线）
    const pinPoints: THREE.Vector3[] = []
    const halfSize = 0.42
    const lineY = 0.21
    // 横向走线
    for (let i = 0; i < 5; i++) {
      const z = -halfSize + (i / 4) * halfSize * 2
      pinPoints.push(new THREE.Vector3(-halfSize, lineY, z))
      pinPoints.push(new THREE.Vector3(halfSize, lineY, z))
    }
    // 纵向走线
    for (let i = 0; i < 5; i++) {
      const x = -halfSize + (i / 4) * halfSize * 2
      pinPoints.push(new THREE.Vector3(x, lineY, -halfSize))
      pinPoints.push(new THREE.Vector3(x, lineY, halfSize))
    }
    const pinGeo = new THREE.BufferGeometry().setFromPoints(pinPoints)
    const pinMat = new THREE.LineBasicMaterial({
      color,
      transparent: true,
      opacity: 0.4,
      blending: THREE.AdditiveBlending
    })
    const pinLines = new THREE.LineSegments(pinGeo, pinMat)
    root.add(pinLines)

    // 4 角发光点
    const cornerPositions: { x: number; z: number }[] = [
      { x: -0.38, z: -0.38 },
      { x: 0.38, z: -0.38 },
      { x: -0.38, z: 0.38 },
      { x: 0.38, z: 0.38 }
    ]
    cornerPositions.forEach((pos, index) => {
      const dot = new THREE.Mesh(
        new THREE.SphereGeometry(0.06, 14, 14),
        new THREE.MeshBasicMaterial({
          color,
          transparent: true,
          opacity: 0.85,
          blending: THREE.AdditiveBlending,
          depthWrite: false
        })
      )
      dot.position.set(pos.x, 0.22, pos.z)
      dot.name = `ecu_dot_${index}`
      root.add(dot)
      accentMeshes.push(dot)
      floatMeshes.push(dot)
    })

    // 标签
    const labelSprite = createLabelSprite(label, 1.15)
    labelSprite.position.set(0, 0.6, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.75, 0.18)
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 1.2)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, floatMeshes }
  }

  /**
   * 创建内存条槽位全息节点 — 内存条形状
   * 扁平长条 Box + 顶部一排小方块（模拟芯片颗粒）+ 侧面发光条
   * 比 Gateway 小得多，体现"槽位"特征
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createSlotNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'slotNode'
    const accentMeshes: THREE.Mesh[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 扁平长条主体
    const bar = new THREE.Mesh(
      new THREE.BoxGeometry(0.8, 0.3, 0.25),
      new THREE.MeshStandardMaterial({
        color: 0x0a2331,
        emissive: color,
        emissiveIntensity: 0.08,
        roughness: 0.3,
        metalness: 0.45,
        transparent: true,
        opacity: 0.85
      })
    )
    bar.position.y = 0.15
    bar.name = 'slot_bar'
    root.add(bar)
    accentMeshes.push(bar)

    // 顶部一排小方块（模拟芯片颗粒）
    const chipCount = 7
    const chipGeo = new THREE.BoxGeometry(0.08, 0.15, 0.08)
    for (let i = 0; i < chipCount; i++) {
      const chip = new THREE.Mesh(
        chipGeo,
        new THREE.MeshStandardMaterial({
          color: 0x0d2a3a,
          emissive: color,
          emissiveIntensity: 0.12,
          roughness: 0.2,
          metalness: 0.3,
          transparent: true,
          opacity: 0.7
        })
      )
      const x = -0.3 + (i / (chipCount - 1)) * 0.6
      chip.position.set(x, 0.37, 0)
      chip.name = `slot_chip_${i}`
      root.add(chip)
      accentMeshes.push(chip)
    }

    // 侧面发光条
    const glowStrip = new THREE.Mesh(
      new THREE.BoxGeometry(0.82, 0.04, 0.02),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.7,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    glowStrip.position.set(0, 0.15, 0.13)
    glowStrip.name = 'slot_glow'
    root.add(glowStrip)
    accentMeshes.push(glowStrip)
    floatMeshes.push(glowStrip)

    // 标签
    const labelSprite = createLabelSprite(label, 1.05)
    labelSprite.position.set(0, 0.7, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.55, 0.16)
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 0.85)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, floatMeshes }
  }

  /**
   * 创建 Merkle 树根全息节点 — 树形结构
   * 底部柱基 + 上方 3 层小球（4-2-1 排列）+ 连接线
   * 与 EvidenceNode 的堆叠方块完全不同，体现"树根聚合"特征
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createMerkleNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'merkleNode'
    const accentMeshes: THREE.Mesh[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 底部柱基
    const base = new THREE.Mesh(
      new THREE.CylinderGeometry(0.3, 0.45, 0.2, 24),
      new THREE.MeshStandardMaterial({
        color: 0x0a1e2a,
        emissive: color,
        emissiveIntensity: 0.06,
        roughness: 0.4,
        metalness: 0.5,
        transparent: true,
        opacity: 0.88
      })
    )
    base.position.y = 0.1
    root.add(base)

    // 3 层小球（4-2-1 排列）
    const sphereGeo = new THREE.SphereGeometry(0.1, 16, 16)
    const treeLayers: { x: number; y: number; z: number }[][] = [
      // 第 1 层：4 个叶节点
      [
        { x: -0.45, y: 0.6, z: 0 },
        { x: -0.15, y: 0.6, z: 0 },
        { x: 0.15, y: 0.6, z: 0 },
        { x: 0.45, y: 0.6, z: 0 }
      ],
      // 第 2 层：2 个中间节点
      [
        { x: -0.3, y: 1.1, z: 0 },
        { x: 0.3, y: 1.1, z: 0 }
      ],
      // 第 3 层：1 个根节点
      [
        { x: 0, y: 1.6, z: 0 }
      ]
    ]

    const allSpherePositions: THREE.Vector3[] = []
    treeLayers.forEach((layer) => {
      layer.forEach((pos) => {
        const sphere = new THREE.Mesh(
          sphereGeo,
          new THREE.MeshStandardMaterial({
            color: 0xb4f7ff,
            emissive: color,
            emissiveIntensity: 0.2,
            roughness: 0.12,
            metalness: 0.06,
            transparent: true,
            opacity: 0.7,
            blending: THREE.AdditiveBlending
          })
        )
        sphere.position.set(pos.x, pos.y, pos.z)
        root.add(sphere)
        accentMeshes.push(sphere)
        floatMeshes.push(sphere)
        allSpherePositions.push(new THREE.Vector3(pos.x, pos.y, pos.z))
      })
    })

    // 连接线：叶(0-3) → 中间(4-5) → 根(6)
    const linePoints: THREE.Vector3[] = []
    // 叶 → 中间
    linePoints.push(allSpherePositions[0], allSpherePositions[4])
    linePoints.push(allSpherePositions[1], allSpherePositions[4])
    linePoints.push(allSpherePositions[2], allSpherePositions[5])
    linePoints.push(allSpherePositions[3], allSpherePositions[5])
    // 中间 → 根
    linePoints.push(allSpherePositions[4], allSpherePositions[6])
    linePoints.push(allSpherePositions[5], allSpherePositions[6])

    const lineGeo = new THREE.BufferGeometry().setFromPoints(linePoints)
    const lineMat = new THREE.LineBasicMaterial({
      color,
      transparent: true,
      opacity: 0.45,
      blending: THREE.AdditiveBlending
    })
    const lines = new THREE.LineSegments(lineGeo, lineMat)
    root.add(lines)

    // 标签
    const labelSprite = createLabelSprite(label, 1.3)
    labelSprite.position.set(0, 2.0, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.8, 0.16)
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 1.3)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, floatMeshes }
  }

  // ============ 域分区标签 ============

  /**
   * 创建域分区大字标签精灵
   * 用于场景地面域区域标记（CLOUD / VEHICLE / BLOCKCHAIN）
   *
   * @param text 域名称
   * @param scale 缩放比例（默认 3.0，比普通节点标签更大）
   * @param opacity 透明度（默认 0.4）
   * @returns THREE.Sprite
   */
  public static createZoneLabel(text: string, scale = 3.0, opacity = 0.4): THREE.Sprite {
    const sprite = createLabelSprite(text, scale)
    sprite.name = 'zoneLabel'
    const material = sprite.material as THREE.SpriteMaterial
    material.opacity = opacity
    return sprite
  }

  // ============ 流光通道 ============

  /**
   * 创建流光管道
   * opacity 提高到 0.15，AdditiveBlending 实现发光效果
   *
   * @param points 曲线路径点
   * @param color 颜色
   * @param radius 管道半径
   * @returns THREE.Mesh
   */
  public static createFlowTube(points: THREE.Vector3[], color: number, radius = 0.06): THREE.Mesh {
    const curve = new THREE.CatmullRomCurve3(points)
    const safeRadius = Math.max(0.005, radius)
    const geometry = new THREE.TubeGeometry(curve, 72, safeRadius, 8, false)
    const material = new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: 0.22,
      depthWrite: false,
      blending: THREE.AdditiveBlending
    })
    const mesh = new THREE.Mesh(geometry, material)
    mesh.name = 'trustFlowTube'
    mesh.renderOrder = 11
    mesh.userData.flowRadius = safeRadius
    return mesh
  }

  /**
   * 创建流光球
   * 高 opacity 0.9，AdditiveBlending，强发光效果
   *
   * @param color 颜色
   * @param radius 半径
   * @returns THREE.Mesh
   */
  public static createFlowOrb(color: number, radius = 0.13): THREE.Mesh {
    const safeRadius = Math.max(0.01, radius)
    const mesh = new THREE.Mesh(
      new THREE.SphereGeometry(safeRadius, 18, 18),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.9,
        depthWrite: false,
        blending: THREE.AdditiveBlending
      })
    )
    mesh.renderOrder = 13
    return mesh
  }

  // ============ 全息地面网格 ============

  /**
   * 创建全息地面网格
   * 使用自定义着色器实现脉冲波纹效果，颜色可随阶段变化
   *
   * @param size 网格边长
   * @param divisions 细分数量
   * @param color 网格颜色
   * @returns HologramGrid
   */
  public static createHologramGrid(size: number, divisions: number, color: number): HologramGrid {
    const geometry = new THREE.PlaneGeometry(size, size, 1, 1)
    geometry.rotateX(-Math.PI / 2)

    const material = new THREE.ShaderMaterial({
      uniforms: {
        uTime: { value: 0 },
        uColor: { value: new THREE.Color(color) },
        uGridSize: { value: size / divisions },
        uMaxDist: { value: size * 0.5 }
      },
      vertexShader: GRID_VERTEX_SHADER,
      fragmentShader: GRID_FRAGMENT_SHADER,
      transparent: true,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
      side: THREE.DoubleSide
    })

    const mesh = new THREE.Mesh(geometry, material)
    mesh.name = 'hologramGrid'
    mesh.renderOrder = 1
    mesh.position.y = -0.05

    return { mesh, material }
  }

  // ============ 车辆决策环 ============

  /**
   * 创建车辆决策环（增强版）
   * 双层环结构 + 发光效果
   *
   * @param color 颜色
   * @returns THREE.Mesh
   */
  public static createVehicleDecisionRing(color: number): THREE.Mesh {
    const group = new THREE.Mesh(
      new THREE.TorusGeometry(1.32, 0.04, 12, 64),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.25,
        depthWrite: false,
        blending: THREE.AdditiveBlending
      })
    )
    group.rotation.x = Math.PI / 2
    group.name = 'vehicleDecisionRing'
    group.renderOrder = 14
    return group
  }

  // ============ 阶段标签 ============

  /**
   * 创建阶段标签精灵
   * @param text 阶段文字
   * @returns THREE.Sprite
   */
  public static createStageLabel(text: string): THREE.Sprite {
    const sprite = createLabelSprite(text, 1.65)
    sprite.name = 'trustStageLabel'
    return sprite
  }

  // ============ 阶段特效 ============

  /**
   * 创建阶段特效
   * 根据 phase 创建不同的视觉元素
   *
   * @param phase 当前阶段
   * @param context 特效上下文（节点位置等）
   * @returns PhaseEffect 或 null（无特效的阶段）
   */
  public static createPhaseEffect(phase: TrustFlowPhase, context: PhaseEffectContext): PhaseEffect | null {
    switch (phase) {
      case 'RELEASE_PACKAGE_PREP':
        return DemoNodeFactory.createOtaPackageEffect(context)
      case 'FIRMWARE_RELEASE_ONCHAIN':
        return DemoNodeFactory.createBesuAnchorEffect(context)
      case 'GATEWAY_CHAIN_RELEASE_QUERY':
      case 'GATEWAY_RELEASE_HASH_VERIFY':
        return DemoNodeFactory.createBesuAnchorEffect(context)
      case 'GATEWAY_GRANT_QUERY':
      case 'GATEWAY_GRANT_VERIFY':
        return DemoNodeFactory.createBesuAnchorEffect(context)
      case 'KEY_GRANT_DECRYPT_VERIFY':
        return DemoNodeFactory.createKeyGrantEffect(context)
      case 'AB_SLOT_STAGE':
        return DemoNodeFactory.createAbSlotEffect(context)
      case 'EVIDENCE_HASH_CHAIN':
        return DemoNodeFactory.createHashChainEffect(context)
      case 'MERKLE_ROOT_BUILD':
        return DemoNodeFactory.createMerkleTreeEffect(context)
      case 'BESU_ANCHOR':
        return DemoNodeFactory.createBesuAnchorEffect(context)
      default:
        return null
    }
  }

  /**
   * 创建成功扩散环 — COMPLETE 阶段从车辆向外扩散的绿色光环
   *
   * @param color 颜色
   * @param maxRadius 最大扩散半径
   * @returns PhaseEffect
   */
  public static createSuccessRing(color: number, maxRadius: number): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'successRingEffect'

    const ringGeo = new THREE.RingGeometry(0.1, 0.35, 64)
    const ringMat1 = new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: 0.8,
      side: THREE.DoubleSide,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const ring1 = new THREE.Mesh(ringGeo, ringMat1)
    ring1.rotation.x = -Math.PI / 2
    ring1.position.y = 0.1
    root.add(ring1)

    const ringMat2 = new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: 0.5,
      side: THREE.DoubleSide,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const ring2 = new THREE.Mesh(ringGeo.clone(), ringMat2)
    ring2.rotation.x = -Math.PI / 2
    ring2.position.y = 0.1
    root.add(ring2)

    // 中心光柱
    const beamGeo = new THREE.CylinderGeometry(0.08, 0.3, 4, 16, 1, true)
    const beamMat = new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: 0.3,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      side: THREE.DoubleSide
    })
    const beam = new THREE.Mesh(beamGeo, beamMat)
    beam.position.y = 2
    root.add(beam)

    return {
      root,
      update: (elapsed, progress) => {
        const t1 = progress
        const t2 = (progress + 0.35) % 1
        const scale1 = 1 + t1 * maxRadius
        const scale2 = 1 + t2 * maxRadius
        ring1.scale.setScalar(scale1)
        ring2.scale.setScalar(scale2)
        ringMat1.opacity = 0.8 * (1 - t1)
        ringMat2.opacity = 0.5 * (1 - t2)
        beam.scale.y = 1 + Math.sin(elapsed * 4) * 0.15
        beamMat.opacity = 0.2 + Math.sin(elapsed * 3) * 0.1
      },
      dispose: () => {
        ringGeo.dispose()
        ringMat1.dispose()
        ringMat2.dispose()
        beamGeo.dispose()
        beamMat.dispose()
      }
    }
  }

  // ============ 阶段特效实现（私有） ============

  /**
   * RELEASE_PACKAGE_PREP — 云节点上方出现全息包裹（旋转 Box wireframe）
   */
  private static createOtaPackageEffect(context: PhaseEffectContext): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'otaPackageEffect'
    const cloudPos = context.nodePositions.get('cloud_service')
    if (!cloudPos) {
      return DemoNodeFactory.createEmptyEffect(root)
    }

    const yOffset = new THREE.Vector3(0, 3, 0)
    const center = cloudPos.clone().add(yOffset)

    // 全息包裹外框（wireframe）
    const boxGeo = new THREE.BoxGeometry(1.2, 1.2, 1.2)
    const boxMat = new THREE.MeshBasicMaterial({
      color: context.phaseColor,
      wireframe: true,
      transparent: true,
      opacity: 0.6,
      blending: THREE.AdditiveBlending
    })
    const box = new THREE.Mesh(boxGeo, boxMat)
    box.position.copy(center)
    root.add(box)

    // 内层半透明实体
    const innerMat = new THREE.MeshBasicMaterial({
      color: context.phaseColor,
      transparent: true,
      opacity: 0.15,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const innerBox = new THREE.Mesh(boxGeo.clone(), innerMat)
    innerBox.position.copy(center)
    root.add(innerBox)

    // 上升数据粒子
    const particleCount = 12
    const particleGeo = new THREE.BufferGeometry()
    const positions = new Float32Array(particleCount * 3)
    for (let i = 0; i < particleCount; i++) {
      positions[i * 3] = cloudPos.x + (Math.random() - 0.5) * 1.5
      positions[i * 3 + 1] = cloudPos.y + Math.random() * 3
      positions[i * 3 + 2] = cloudPos.z + (Math.random() - 0.5) * 1.5
    }
    particleGeo.setAttribute('position', new THREE.BufferAttribute(positions, 3))
    const particleMat = new THREE.PointsMaterial({
      color: context.phaseColor,
      size: 0.12,
      transparent: true,
      opacity: 0.8,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      map: createGlowTexture(),
      sizeAttenuation: true
    })
    const particles = new THREE.Points(particleGeo, particleMat)
    root.add(particles)

    return {
      root,
      update: (elapsed) => {
        box.rotation.y = elapsed * 0.8
        box.rotation.x = elapsed * 0.3
        innerBox.rotation.copy(box.rotation)
        boxMat.opacity = 0.4 + Math.sin(elapsed * 3) * 0.2
        // 粒子上升循环
        const pos = particleGeo.attributes.position.array as Float32Array
        for (let i = 0; i < particleCount; i++) {
          pos[i * 3 + 1] += 0.025
          if (pos[i * 3 + 1] > cloudPos.y + 3.5) {
            pos[i * 3 + 1] = cloudPos.y
            pos[i * 3] = cloudPos.x + (Math.random() - 0.5) * 1.5
            pos[i * 3 + 2] = cloudPos.z + (Math.random() - 0.5) * 1.5
          }
        }
        particleGeo.attributes.position.needsUpdate = true
      },
      dispose: () => {
        boxGeo.dispose()
        boxMat.dispose()
        innerMat.dispose()
        particleGeo.dispose()
        particleMat.map?.dispose()
        particleMat.dispose()
      }
    }
  }

  /**
   * KEY_GRANT_DECRYPT_VERIFY — 钥匙形状粒子从云→网关运动
   */
  private static createKeyGrantEffect(context: PhaseEffectContext): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'keyGrantEffect'
    const cloudPos = context.nodePositions.get('cloud_service')
    const gatewayPos = context.nodePositions.get('vehicle_gateway')
    if (!cloudPos || !gatewayPos) {
      return DemoNodeFactory.createEmptyEffect(root)
    }

    const keyCount = 6
    const keys: THREE.Mesh[] = []
    const keyGeo = new THREE.BoxGeometry(0.06, 0.28, 0.06)

    const curve = new THREE.CatmullRomCurve3([
      cloudPos.clone(),
      cloudPos.clone().lerp(gatewayPos, 0.5).add(new THREE.Vector3(0, 2.5, 0)),
      gatewayPos.clone()
    ])

    for (let i = 0; i < keyCount; i++) {
      const mat = new THREE.MeshBasicMaterial({
        color: context.phaseColor,
        transparent: true,
        opacity: 0.9,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
      const key = new THREE.Mesh(keyGeo, mat)
      root.add(key)
      keys.push(key)
    }

    return {
      root,
      update: (elapsed) => {
        keys.forEach((key, i) => {
          const t = (i / keyCount + elapsed * 0.18) % 1
          const point = curve.getPoint(t)
          key.position.copy(point)
          key.rotation.z = elapsed * 2 + i
          key.rotation.y = elapsed * 1.5 + i
          const mat = key.material as THREE.MeshBasicMaterial
          mat.opacity = 0.6 + Math.sin(elapsed * 4 + i) * 0.3
          key.scale.setScalar(0.8 + Math.sin(elapsed * 5 + i) * 0.2)
        })
      },
      dispose: () => {
        keyGeo.dispose()
        keys.forEach((k) => (k.material as THREE.Material).dispose())
      }
    }
  }

  /**
   * AB_SLOT_STAGE — A/B 槽位全息投影（绿色A/琥珀色B）
   */
  private static createAbSlotEffect(context: PhaseEffectContext): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'abSlotEffect'
    const slotAPos = context.nodePositions.get('slot_a_active')
    const slotBPos = context.nodePositions.get('slot_b_inactive')

    const holograms: { mesh: THREE.Mesh; baseY: number; color: number }[] = []
    const hologramGeo = new THREE.BoxGeometry(0.55, 1.1, 0.55)

    const createHologram = (pos: THREE.Vector3, color: number): void => {
      const mat = new THREE.MeshBasicMaterial({
        color,
        wireframe: true,
        transparent: true,
        opacity: 0.6,
        blending: THREE.AdditiveBlending
      })
      const mesh = new THREE.Mesh(hologramGeo, mat)
      mesh.position.copy(pos).add(new THREE.Vector3(0, 1.5, 0))
      root.add(mesh)
      holograms.push({ mesh, baseY: mesh.position.y, color })
    }

    if (slotAPos) createHologram(slotAPos, 0x23f7a2)
    if (slotBPos) createHologram(slotBPos, 0xffcc4d)

    if (holograms.length === 0) {
      hologramGeo.dispose()
      return DemoNodeFactory.createEmptyEffect(root)
    }

    return {
      root,
      update: (elapsed) => {
        holograms.forEach((h, i) => {
          h.mesh.rotation.y = elapsed * (0.5 + i * 0.2)
          h.mesh.position.y = h.baseY + Math.sin(elapsed * 2 + i) * 0.15
          const mat = h.mesh.material as THREE.MeshBasicMaterial
          mat.opacity = 0.4 + Math.sin(elapsed * 4 + i) * 0.2
        })
      },
      dispose: () => {
        hologramGeo.dispose()
        holograms.forEach((h) => (h.mesh.material as THREE.Material).dispose())
      }
    }
  }

  /**
   * EVIDENCE_HASH_CHAIN — 哈希方块逐个出现并链接
   */
  private static createHashChainEffect(context: PhaseEffectContext): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'hashChainEffect'
    const evidencePos = context.nodePositions.get('evidence_hash_chain')
    if (!evidencePos) {
      return DemoNodeFactory.createEmptyEffect(root)
    }

    const blockCount = 5
    const blocks: { mesh: THREE.Mesh; material: THREE.MeshBasicMaterial; baseY: number }[] = []
    const blockGeo = new THREE.BoxGeometry(0.3, 0.3, 0.3)

    for (let i = 0; i < blockCount; i++) {
      const mat = new THREE.MeshBasicMaterial({
        color: context.phaseColor,
        transparent: true,
        opacity: 0,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
      const mesh = new THREE.Mesh(blockGeo, mat)
      const baseY = 2 + i * 0.25
      mesh.position.copy(evidencePos).add(new THREE.Vector3(
        (i - (blockCount - 1) / 2) * 0.55,
        baseY,
        0
      ))
      root.add(mesh)
      blocks.push({ mesh, material: mat, baseY })
    }

    // 连接线
    const lineGeo = new THREE.BufferGeometry()
    const linePositions = new Float32Array((blockCount - 1) * 2 * 3)
    lineGeo.setAttribute('position', new THREE.BufferAttribute(linePositions, 3))
    const lineMat = new THREE.LineBasicMaterial({
      color: context.phaseColor,
      transparent: true,
      opacity: 0,
      blending: THREE.AdditiveBlending
    })
    const lines = new THREE.LineSegments(lineGeo, lineMat)
    root.add(lines)

    return {
      root,
      update: (elapsed, progress) => {
        blocks.forEach((block, i) => {
          const appearTime = i / blockCount
          const visible = progress > appearTime
          const targetOpacity = visible ? 0.75 : 0
          block.material.opacity += (targetOpacity - block.material.opacity) * 0.12
          block.mesh.rotation.y = elapsed * 0.5 + i * 0.3
          block.mesh.position.y = block.baseY + Math.sin(elapsed * 2 + i) * 0.08
          block.mesh.scale.setScalar(0.8 + Math.sin(elapsed * 3 + i) * 0.15)
        })

        const linePos = lineGeo.attributes.position.array as Float32Array
        for (let i = 0; i < blockCount - 1; i++) {
          const p1 = blocks[i].mesh.position
          const p2 = blocks[i + 1].mesh.position
          linePos[i * 6] = p1.x
          linePos[i * 6 + 1] = p1.y
          linePos[i * 6 + 2] = p1.z
          linePos[i * 6 + 3] = p2.x
          linePos[i * 6 + 4] = p2.y
          linePos[i * 6 + 5] = p2.z
        }
        lineGeo.attributes.position.needsUpdate = true
        lineMat.opacity = Math.min(0.5, progress * 0.8)
      },
      dispose: () => {
        blockGeo.dispose()
        blocks.forEach((b) => b.material.dispose())
        lineGeo.dispose()
        lineMat.dispose()
      }
    }
  }

  /**
   * MERKLE_ROOT_BUILD — 哈希链重组为树形结构
   */
  private static createMerkleTreeEffect(context: PhaseEffectContext): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'merkleTreeEffect'
    const merklePos = context.nodePositions.get('merkle_root')
    if (!merklePos) {
      return DemoNodeFactory.createEmptyEffect(root)
    }

    const nodeGeo = new THREE.SphereGeometry(0.16, 12, 12)
    const nodes: { mesh: THREE.Mesh; material: THREE.MeshBasicMaterial; targetPos: THREE.Vector3; startPos: THREE.Vector3 }[] = []

    // 树结构定义：4 叶节点 + 2 中间节点 + 1 根节点
    const treeDef: { offsetX: number; offsetY: number }[] = [
      // 4 叶节点
      { offsetX: -0.9, offsetY: 1.5 },
      { offsetX: -0.3, offsetY: 1.5 },
      { offsetX: 0.3, offsetY: 1.5 },
      { offsetX: 0.9, offsetY: 1.5 },
      // 2 中间节点
      { offsetX: -0.6, offsetY: 2.5 },
      { offsetX: 0.6, offsetY: 2.5 },
      // 1 根节点
      { offsetX: 0, offsetY: 3.5 }
    ]

    treeDef.forEach((def) => {
      const mat = new THREE.MeshBasicMaterial({
        color: context.phaseColor,
        transparent: true,
        opacity: 0,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
      const mesh = new THREE.Mesh(nodeGeo, mat)
      const targetPos = merklePos.clone().add(new THREE.Vector3(def.offsetX, def.offsetY, 0))
      const startPos = merklePos.clone().add(new THREE.Vector3(0, 3, 0))
      mesh.position.copy(startPos)
      root.add(mesh)
      nodes.push({ mesh, material: mat, targetPos, startPos: startPos.clone() })
    })

    // 连接线：叶→中间（4条）+ 中间→根（2条）= 6条
    const lineCount = 6
    const lineGeo = new THREE.BufferGeometry()
    const linePositions = new Float32Array(lineCount * 2 * 3)
    lineGeo.setAttribute('position', new THREE.BufferAttribute(linePositions, 3))
    const lineMat = new THREE.LineBasicMaterial({
      color: context.phaseColor,
      transparent: true,
      opacity: 0,
      blending: THREE.AdditiveBlending
    })
    const lines = new THREE.LineSegments(lineGeo, lineMat)
    root.add(lines)

    return {
      root,
      update: (elapsed, progress) => {
        nodes.forEach((node, i) => {
          const nodeProgress = THREE.MathUtils.clamp((progress - i * 0.06) * 2.5, 0, 1)
          node.mesh.position.lerpVectors(node.startPos, node.targetPos, nodeProgress)
          node.material.opacity = nodeProgress * 0.85
          const pulse = 0.5 + nodeProgress * 0.5 + Math.sin(elapsed * 3 + i) * 0.1
          node.mesh.scale.setScalar(pulse)
        })

        const linePos = lineGeo.attributes.position.array as Float32Array
        // 叶(0-3) → 中间(4-5)
        for (let i = 0; i < 4; i++) {
          const leaf = nodes[i]
          const mid = nodes[4 + Math.floor(i / 2)]
          linePos[i * 6] = leaf.mesh.position.x
          linePos[i * 6 + 1] = leaf.mesh.position.y
          linePos[i * 6 + 2] = leaf.mesh.position.z
          linePos[i * 6 + 3] = mid.mesh.position.x
          linePos[i * 6 + 4] = mid.mesh.position.y
          linePos[i * 6 + 5] = mid.mesh.position.z
        }
        // 中间(4-5) → 根(6)
        for (let i = 0; i < 2; i++) {
          const mid = nodes[4 + i]
          const rootNode = nodes[6]
          linePos[(4 + i) * 6] = mid.mesh.position.x
          linePos[(4 + i) * 6 + 1] = mid.mesh.position.y
          linePos[(4 + i) * 6 + 2] = mid.mesh.position.z
          linePos[(4 + i) * 6 + 3] = rootNode.mesh.position.x
          linePos[(4 + i) * 6 + 4] = rootNode.mesh.position.y
          linePos[(4 + i) * 6 + 5] = rootNode.mesh.position.z
        }
        lineGeo.attributes.position.needsUpdate = true
        lineMat.opacity = progress * 0.5
      },
      dispose: () => {
        nodeGeo.dispose()
        nodes.forEach((n) => n.material.dispose())
        lineGeo.dispose()
        lineMat.dispose()
      }
    }
  }

  /**
   * BESU_ANCHOR — 锚定光束从 Merkle Root → 4 个验证者
   */
  private static createBesuAnchorEffect(context: PhaseEffectContext): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'besuAnchorEffect'
    const merklePos = context.nodePositions.get('merkle_root')
    if (!merklePos) {
      return DemoNodeFactory.createEmptyEffect(root)
    }

    const validatorIds = ['besu_validator_1', 'besu_validator_2', 'besu_validator_3', 'besu_validator_4']
    const beams: { line: THREE.Line; material: THREE.LineBasicMaterial }[] = []

    validatorIds.forEach((id) => {
      const vPos = context.nodePositions.get(id)
      if (!vPos) return
      const points = [merklePos.clone(), vPos.clone()]
      const geo = new THREE.BufferGeometry().setFromPoints(points)
      const mat = new THREE.LineBasicMaterial({
        color: context.phaseColor,
        transparent: true,
        opacity: 0.6,
        blending: THREE.AdditiveBlending
      })
      const line = new THREE.Line(geo, mat)
      root.add(line)
      beams.push({ line, material: mat })
    })

    // Merkle Root 处脉冲球
    const orbGeo = new THREE.SphereGeometry(0.3, 16, 16)
    const orbMat = new THREE.MeshBasicMaterial({
      color: context.phaseColor,
      transparent: true,
      opacity: 0.8,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const orb = new THREE.Mesh(orbGeo, orbMat)
    orb.position.copy(merklePos)
    root.add(orb)

    if (beams.length === 0) {
      orbGeo.dispose()
      orbMat.dispose()
      return DemoNodeFactory.createEmptyEffect(root)
    }

    return {
      root,
      update: (elapsed) => {
        beams.forEach((beam, i) => {
          beam.material.opacity = 0.3 + Math.sin(elapsed * 3 + i * 0.5) * 0.3
        })
        orb.scale.setScalar(1 + Math.sin(elapsed * 4) * 0.25)
        orbMat.opacity = 0.6 + Math.sin(elapsed * 3) * 0.2
      },
      dispose: () => {
        beams.forEach((b) => {
          b.line.geometry.dispose()
          b.material.dispose()
        })
        orbGeo.dispose()
        orbMat.dispose()
      }
    }
  }

  /**
   * 创建空特效（无节点位置时的降级处理）
   */
  private static createEmptyEffect(root: THREE.Group): PhaseEffect {
    return {
      root,
      update: () => {},
      dispose: () => {
        root.traverse((obj) => {
          if (obj instanceof THREE.Mesh) {
            obj.geometry?.dispose()
            const mat = obj.material
            if (Array.isArray(mat)) mat.forEach((m) => m.dispose())
            else mat?.dispose()
          }
        })
      }
    }
  }

  // ============ 新节点类型：RSU / 对等车辆 / 数字钥匙 ============

  /**
   * 创建路侧单元（RSU）全息节点
   * 粗壮圆柱底座 + 顶部天线阵列 + 信号扇形辐射环
   * 比 Signal Node 更粗壮，代表基础设施固定设备
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createRsuBaseNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'rsuBaseNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 底座宽圆柱（更粗壮，体现路侧基础设施）
    const base = new THREE.Mesh(
      new THREE.CylinderGeometry(0.5, 0.65, 0.25, 32),
      new THREE.MeshStandardMaterial({
        color: 0x0a1a28,
        emissive: color,
        emissiveIntensity: 0.06,
        roughness: 0.45,
        metalness: 0.65
      })
    )
    base.position.y = 0.125
    root.add(base)

    // 支撑柱（六棱柱）
    const pillar = new THREE.Mesh(
      new THREE.CylinderGeometry(0.22, 0.28, 0.9, 6),
      new THREE.MeshStandardMaterial({
        color: 0x0c1e30,
        emissive: color,
        emissiveIntensity: 0.04,
        roughness: 0.4,
        metalness: 0.7
      })
    )
    pillar.position.y = 0.7
    root.add(pillar)
    accentMeshes.push(pillar)

    // 顶部设备箱（扁平长方体，放置通信模块）
    const equipBox = new THREE.Mesh(
      new THREE.BoxGeometry(0.6, 0.35, 0.4),
      new THREE.MeshStandardMaterial({
        color: 0x0e2236,
        emissive: color,
        emissiveIntensity: 0.12,
        roughness: 0.3,
        metalness: 0.5,
        transparent: true,
        opacity: 0.9
      })
    )
    equipBox.position.y = 1.33
    root.add(equipBox)
    accentMeshes.push(equipBox)

    // 天线（细杆 + 顶端球）
    for (let i = 0; i < 3; i++) {
      const angle = (i / 3) * Math.PI * 2
      const antenna = new THREE.Mesh(
        new THREE.CylinderGeometry(0.03, 0.04, 0.55, 8),
        new THREE.MeshStandardMaterial({
          color: 0x88b8d8,
          emissive: color,
          emissiveIntensity: 0.08,
          roughness: 0.3,
          metalness: 0.8
        })
      )
      antenna.position.set(
        Math.cos(angle) * 0.18,
        1.78,
        Math.sin(angle) * 0.18
      )
      root.add(antenna)

      // 天线顶端发光球
      const tip = new THREE.Mesh(
        new THREE.SphereGeometry(0.06, 12, 12),
        new THREE.MeshBasicMaterial({
          color,
          transparent: true,
          opacity: 0.9,
          blending: THREE.AdditiveBlending,
          depthWrite: false
        })
      )
      tip.position.set(
        Math.cos(angle) * 0.18,
        2.07,
        Math.sin(angle) * 0.18
      )
      root.add(tip)
      accentMeshes.push(tip)
      floatMeshes.push(tip)
    }

    // 信号辐射扇形环（水平旋转，代表 V2X 广播范围）
    const fanRing = new THREE.Mesh(
      new THREE.TorusGeometry(1.6, 0.03, 8, 36, Math.PI * 1.4),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.35,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    fanRing.rotation.x = -Math.PI / 2
    fanRing.position.y = 1.4
    fanRing.name = 'rsu_fan_ring'
    fanRing.userData.spinSpeed = 0.8
    root.add(fanRing)
    accentMeshes.push(fanRing)
    spinMeshes.push(fanRing)

    // 覆盖范围扫描环（大半径，代表 RSU 覆盖区域）
    const coverRing = new THREE.Mesh(
      new THREE.RingGeometry(1.8, 2.0, 48),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.12,
        side: THREE.DoubleSide,
        depthWrite: false,
        blending: THREE.AdditiveBlending
      })
    )
    coverRing.rotation.x = -Math.PI / 2
    coverRing.position.y = 0.5
    coverRing.name = 'rsu_cover_ring'
    coverRing.userData.spinSpeed = -0.3
    root.add(coverRing)
    accentMeshes.push(coverRing)
    spinMeshes.push(coverRing)

    // 标签
    const labelSprite = createLabelSprite(label, 1.3)
    labelSprite.position.set(0, 2.55, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 1.2, 0.18)
    pulse.position.y = 0.01
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 2.2)
    locator.position.y = 0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建对等车辆（Peer Vehicle）节点
   * 简化的车辆剪影形状，用于表示 V2X 车队中的其他车辆
   * 比主车辆更小，使用全息线框风格
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  /**
   * 创建数字钥匙服务节点
   * 钥匙形状核心 + NFC/BLE 信号圆环 + 锁芯六棱柱 + 授权光柱
   * 代表 ISO 18013-5 数字身份 / 车辆数字钥匙云端服务
   *
   * @param label 节点标签
   * @param color 发光颜色
   * @returns DemoNodeBundle
   */
  public static createDigitalKeyNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'digitalKeyNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 底座（六棱台，安全服务感）
    const base = new THREE.Mesh(
      new THREE.CylinderGeometry(0.55, 0.75, 0.22, 6),
      new THREE.MeshStandardMaterial({
        color: 0x1a1a0a,
        emissive: 0xffaa00,
        emissiveIntensity: 0.1,
        roughness: 0.25,
        metalness: 0.55,
        transparent: true,
        opacity: 0.9
      })
    )
    base.position.y = 0.11
    root.add(base)

    // 锁芯主体（圆柱）
    const lockBody = new THREE.Mesh(
      new THREE.CylinderGeometry(0.38, 0.45, 0.65, 16),
      new THREE.MeshPhysicalMaterial({
        color: 0x1a1208,
        emissive: 0xffaa00,
        emissiveIntensity: 0.15,
        roughness: 0.18,
        metalness: 0.45,
        transmission: 0.1,
        transparent: true,
        opacity: 0.88
      })
    )
    lockBody.position.y = 0.55
    root.add(lockBody)
    accentMeshes.push(lockBody)

    // 钥匙头（Torus 模拟钥匙环）
    const keyRing = new THREE.Mesh(
      new THREE.TorusGeometry(0.28, 0.07, 12, 28),
      new THREE.MeshStandardMaterial({
        color: 0xffe060,
        emissive: 0xffcc00,
        emissiveIntensity: 0.35,
        roughness: 0.1,
        metalness: 0.1,
        transparent: true,
        opacity: 0.85,
        blending: THREE.AdditiveBlending
      })
    )
    keyRing.position.y = 1.05
    keyRing.rotation.x = Math.PI / 2
    keyRing.name = 'digital_key_ring'
    root.add(keyRing)
    accentMeshes.push(keyRing)
    floatMeshes.push(keyRing)

    // 钥匙柄（矩形 Box）
    const keyShank = new THREE.Mesh(
      new THREE.BoxGeometry(0.12, 0.5, 0.08),
      new THREE.MeshStandardMaterial({
        color: 0xffe060,
        emissive: 0xffcc00,
        emissiveIntensity: 0.3,
        roughness: 0.1,
        metalness: 0.1,
        transparent: true,
        opacity: 0.85,
        blending: THREE.AdditiveBlending
      })
    )
    keyShank.position.set(0.28, 0.78, 0)
    root.add(keyShank)
    accentMeshes.push(keyShank)

    // NFC/BLE 信号多层同心圆环
    const signalRingConfigs = [
      { radius: 0.7, speed: 0.6, opacity: 0.35 },
      { radius: 1.0, speed: -0.4, opacity: 0.25 },
      { radius: 1.35, speed: 0.3, opacity: 0.16 }
    ]
    signalRingConfigs.forEach((cfg, idx) => {
      const sRing = new THREE.Mesh(
        new THREE.TorusGeometry(cfg.radius, 0.028, 8, 40),
        new THREE.MeshBasicMaterial({
          color: 0xffcc44,
          transparent: true,
          opacity: cfg.opacity,
          blending: THREE.AdditiveBlending,
          depthWrite: false
        })
      )
      sRing.rotation.x = -Math.PI / 2
      sRing.position.y = 0.6
      sRing.name = `dk_signal_ring_${idx}`
      sRing.userData.spinSpeed = cfg.speed
      root.add(sRing)
      accentMeshes.push(sRing)
      spinMeshes.push(sRing)
    })

    // 授权光柱（垂直细柱，在激活时向上扩散）
    const beamGeo = new THREE.CylinderGeometry(0.04, 0.12, 1.6, 12, 1, true)
    const beam = new THREE.Mesh(
      beamGeo,
      new THREE.MeshBasicMaterial({
        color: 0xffee88,
        transparent: true,
        opacity: 0.25,
        blending: THREE.AdditiveBlending,
        depthWrite: false,
        side: THREE.DoubleSide
      })
    )
    beam.position.y = 1.6
    beam.name = 'dk_auth_beam'
    root.add(beam)
    accentMeshes.push(beam)

    // 标签
    const labelSprite = createLabelSprite(label, 1.3)
    labelSprite.position.set(0, 2.2, 0)
    root.add(labelSprite)

    // 脉冲盘（暖金色）
    const pulse = createPulseDisc(0xffcc44, 1.0, 0.2)
    pulse.position.y = 0.01
    root.add(pulse)

    // 定位光环（暖金色）
    const locator = createLocatorRing(0xffaa44, 1.7)
    locator.position.y = 0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建 TBOX 车载通信终端节点
   * 物理信号生产者（Producer）— 车内，暖绿色系
   */
  public static createTboxNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'tboxNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 底座（方形，设备感）
    const base = new THREE.Mesh(
      new THREE.BoxGeometry(0.6, 0.2, 0.5),
      new THREE.MeshStandardMaterial({
        color: 0x0a1a0a,
        emissive: color,
        emissiveIntensity: 0.12,
        roughness: 0.3,
        metalness: 0.6,
        transparent: true,
        opacity: 0.7
      })
    )
    base.position.y = 0.1
    root.add(base)
    accentMeshes.push(base)

    // 天线阵列（4 根短柱，5G/GNSS）
    for (let i = 0; i < 4; i++) {
      const antenna = new THREE.Mesh(
        new THREE.CylinderGeometry(0.02, 0.02, 0.5, 6),
        new THREE.MeshBasicMaterial({
          color,
          transparent: true,
          opacity: 0.6,
          blending: THREE.AdditiveBlending,
          depthWrite: false
        })
      )
      const xOff = (i % 2 === 0 ? -1 : 1) * 0.18
      const zOff = (i < 2 ? -1 : 1) * 0.12
      antenna.position.set(xOff, 0.45, zOff)
      root.add(antenna)
      accentMeshes.push(antenna)
      floatMeshes.push(antenna)
    }

    // 信号弧（顶部半圆弧，代表 5G 广播）
    const arcCurve = new THREE.EllipseCurve(0, 0, 0.35, 0.2, 0, Math.PI, false, 0)
    const arcPoints = arcCurve.getPoints(24)
    const arcGeo = new THREE.BufferGeometry().setFromPoints(arcPoints.map(p => new THREE.Vector3(p.x, p.y, 0)))
    const arc = new THREE.Line(
      arcGeo,
      new THREE.LineBasicMaterial({ color, transparent: true, opacity: 0.5, blending: THREE.AdditiveBlending, depthWrite: false })
    )
    arc.position.y = 0.7
    root.add(arc)
    spinMeshes.push(arc)

    // 标签
    const labelSprite = createLabelSprite(label, 1.1)
    labelSprite.position.set(0, 1.2, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.6, 0.15)
    pulse.position.y = 0.01
    root.add(pulse)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建 Signal Fabric 逻辑神经网节点
   * 贯穿全链路的数据定义一致性保障 — 车内，薄紫色系
   */
  public static createFabricNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'fabricNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 网络网格球体（代表分布式数据网络）
    const sphereGeo = new THREE.IcosahedronGeometry(0.35, 1)
    const sphere = new THREE.Mesh(
      sphereGeo,
      new THREE.MeshBasicMaterial({
        color,
        wireframe: true,
        transparent: true,
        opacity: 0.6,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    sphere.position.y = 0.45
    root.add(sphere)
    accentMeshes.push(sphere)
    spinMeshes.push(sphere)

    // 内核点（数据汇聚核心）
    const coreGeo = new THREE.SphereGeometry(0.12, 12, 12)
    const core = new THREE.Mesh(
      coreGeo,
      new THREE.MeshStandardMaterial({
        color,
        emissive: color,
        emissiveIntensity: 0.4,
        transparent: true,
        opacity: 0.8
      })
    )
    core.position.y = 0.45
    root.add(core)
    accentMeshes.push(core)

    // 数据流线（6 条向外辐射的线段，代表信号分发）
    for (let i = 0; i < 6; i++) {
      const angle = (i / 6) * Math.PI * 2
      const lineGeo = new THREE.BufferGeometry().setFromPoints([
        new THREE.Vector3(0, 0.45, 0),
        new THREE.Vector3(Math.cos(angle) * 0.7, 0.45 + Math.sin(angle * 2) * 0.15, Math.sin(angle) * 0.7)
      ])
      const line = new THREE.Line(
        lineGeo,
        new THREE.LineBasicMaterial({ color, transparent: true, opacity: 0.4, blending: THREE.AdditiveBlending, depthWrite: false })
      )
      root.add(line)
      spinMeshes.push(line)
    }

    // 标签
    const labelSprite = createLabelSprite(label, 1.1)
    labelSprite.position.set(0, 1.2, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.6, 0.15)
    pulse.position.y = 0.01
    root.add(pulse)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 创建数字钥匙申请方节点（人物模型替代）
   * 站在车辆附近的人物，代表持有手机的车主 — 金色系
   */
  public static createDigitalKeyApplicantNode(label: string, color: number): DemoNodeBundle {
    const root = new THREE.Group()
    root.name = 'digitalKeyApplicantNode'
    const accentMeshes: THREE.Mesh[] = []
    const spinMeshes: THREE.Object3D[] = []
    const floatMeshes: THREE.Object3D[] = []

    // 全息人物——更精致的数字钥匙申请方
    const holoMat = new THREE.MeshStandardMaterial({
      color: 0x0d1822,
      emissive: color,
      emissiveIntensity: 0.18,
      roughness: 0.25,
      metalness: 0.55,
      transparent: true,
      opacity: 0.72
    })

    // 身体躯干（梯形截面，扁平 BoxGeometry 模拟躯干）
    const torso = new THREE.Mesh(
      new THREE.BoxGeometry(0.36, 0.55, 0.18),
      holoMat
    )
    torso.position.y = 0.78
    root.add(torso)
    accentMeshes.push(torso)

    // 头部（略扁椭球，更像真人比例）
    const head = new THREE.Mesh(
      new THREE.SphereGeometry(0.14, 16, 12),
      holoMat.clone()
    )
    head.scale.set(1.0, 1.15, 0.95)  // 略纵向拉长
    head.position.y = 1.30
    root.add(head)
    accentMeshes.push(head)

    // 左臂（手持手机的手臂）
    const armL = new THREE.Mesh(
      new THREE.BoxGeometry(0.08, 0.35, 0.06),
      holoMat.clone()
    )
    armL.position.set(0.30, 0.85, 0.04)
    armL.rotation.z = -0.4
    root.add(armL)
    accentMeshes.push(armL)

    // 右臂（自然下垂）
    const armR = new THREE.Mesh(
      new THREE.BoxGeometry(0.08, 0.35, 0.06),
      holoMat.clone()
    )
    armR.position.set(-0.26, 0.72, 0.0)
    armR.rotation.z = 0.12
    root.add(armR)
    accentMeshes.push(armR)

    // 左腿
    const legL = new THREE.Mesh(
      new THREE.BoxGeometry(0.10, 0.42, 0.08),
      holoMat.clone()
    )
    legL.position.set(0.12, 0.21, 0.0)
    root.add(legL)
    accentMeshes.push(legL)

    // 右腿
    const legR = new THREE.Mesh(
      new THREE.BoxGeometry(0.10, 0.42, 0.08),
      holoMat.clone()
    )
    legR.position.set(-0.12, 0.21, 0.0)
    root.add(legR)
    accentMeshes.push(legR)

    // 手机设备（左手持手机，BLE/UWB 信号源）——更精致的长方体+发光面
    const phoneBody = new THREE.Mesh(
      new THREE.BoxGeometry(0.10, 0.16, 0.02),
      new THREE.MeshBasicMaterial({
        color: 0x44ffcc,
        transparent: true,
        opacity: 0.85,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    phoneBody.position.set(0.42, 0.95, 0.08)
    phoneBody.rotation.z = -0.35
    root.add(phoneBody)
    accentMeshes.push(phoneBody)

    // 手机屏幕发光面
    const phoneScreen = new THREE.Mesh(
      new THREE.PlaneGeometry(0.08, 0.13),
      new THREE.MeshBasicMaterial({
        color: 0x88ffee,
        transparent: true,
        opacity: 0.7,
        blending: THREE.AdditiveBlending,
        depthWrite: false,
        side: THREE.DoubleSide
      })
    )
    phoneScreen.position.set(0.42, 0.95, 0.10)
    phoneScreen.rotation.z = -0.35
    root.add(phoneScreen)
    accentMeshes.push(phoneScreen)

    // UWB/BLE 信号弧（从手机向外扩散的弧形波——更精致）
    for (let i = 0; i < 3; i++) {
      const arcGeo = new THREE.TorusGeometry(
        0.20 + i * 0.15, 0.012 + i * 0.004, 6, 24,
        Math.PI * 0.6  // 60°弧形
      )
      const arc = new THREE.Mesh(
        arcGeo,
        new THREE.MeshBasicMaterial({
          color: 0x44ffcc,
          transparent: true,
          opacity: 0.45 - i * 0.1,
          blending: THREE.AdditiveBlending,
          depthWrite: false
        })
      )
      arc.position.set(0.42, 0.95, 0.08)
      arc.rotation.set(Math.PI / 2, -0.35, Math.PI * 0.2)
      arc.userData.spinSpeed = 1.0 + i * 0.3
      root.add(arc)
      accentMeshes.push(arc)
      spinMeshes.push(arc)
      floatMeshes.push(arc)
    }

    // 全息边框轮廓线（人物边缘的线框叠加）
    const wireBody = new THREE.Mesh(
      new THREE.CapsuleGeometry(0.24, 0.65, 4, 8),
      new THREE.MeshBasicMaterial({
        color,
        wireframe: true,
        transparent: true,
        opacity: 0.18,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    wireBody.position.y = 0.85
    root.add(wireBody)
    accentMeshes.push(wireBody)

    // 数字钥匙标识环（头顶，六边形 + 金色钥匙图标标记）
    const keyHex = new THREE.Mesh(
      new THREE.CylinderGeometry(0.22, 0.22, 0.03, 6),
      new THREE.MeshBasicMaterial({
        color: 0xffcc44,
        transparent: true,
        opacity: 0.55,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    keyHex.position.y = 1.72
    keyHex.rotation.x = Math.PI / 2
    keyHex.userData.spinSpeed = 0.8
    root.add(keyHex)
    accentMeshes.push(keyHex)
    spinMeshes.push(keyHex)

    // 钥匙标识内环
    const keyInner = new THREE.Mesh(
      new THREE.TorusGeometry(0.10, 0.02, 6, 12),
      new THREE.MeshBasicMaterial({
        color: 0xffee88,
        transparent: true,
        opacity: 0.65,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    keyInner.position.y = 1.72
    keyInner.rotation.x = Math.PI / 2
    root.add(keyInner)
    accentMeshes.push(keyInner)
    spinMeshes.push(keyInner)

    // 标签
    const labelSprite = createLabelSprite(label, 1.1)
    labelSprite.position.set(0, 2.05, 0)
    root.add(labelSprite)

    // 脉冲盘
    const pulse = createPulseDisc(color, 0.6, 0.15)
    pulse.position.y = 0.01
    root.add(pulse)

    // 定位光环
    const locator = createLocatorRing(color, 0.85)
    locator.position.y = -0.01
    root.add(locator)

    return { root, pulse, accentMeshes, spinMeshes, floatMeshes }
  }

  /**
   * 攻击警告特效 — 红色脉冲扩散环 + 警示中心光柱
   */
  public static createAttackWarningEffect(context: PhaseEffectContext): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'attackWarningEffect'

    // 红色脉冲扩散环
    const ringGeo = new THREE.TorusGeometry(4.5, 0.12, 16, 64)
    const ringMat = new THREE.MeshBasicMaterial({
      color: 0xff2222,
      transparent: true,
      opacity: 0.6,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const ring = new THREE.Mesh(ringGeo, ringMat)
    ring.rotation.x = Math.PI / 2
    root.add(ring)

    // 第二圈（外层）
    const ring2Geo = new THREE.TorusGeometry(6, 0.08, 16, 64)
    const ring2Mat = new THREE.MeshBasicMaterial({
      color: 0xff4444,
      transparent: true,
      opacity: 0.35,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const ring2 = new THREE.Mesh(ring2Geo, ring2Mat)
    ring2.rotation.x = Math.PI / 2
    root.add(ring2)

    // 中心红色光柱
    const pillarGeo = new THREE.CylinderGeometry(0.15, 0.3, 5, 16)
    const pillarMat = new THREE.MeshBasicMaterial({
      color: 0xff1111,
      transparent: true,
      opacity: 0.4,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const pillar = new THREE.Mesh(pillarGeo, pillarMat)
    root.add(pillar)

    // 粒子散射
    const particleCount = 40
    const particleGeo = new THREE.BufferGeometry()
    const positions = new Float32Array(particleCount * 3)
    for (let i = 0; i < particleCount; i++) {
      const angle = Math.random() * Math.PI * 2
      const radius = 3 + Math.random() * 5
      positions[i * 3] = Math.cos(angle) * radius
      positions[i * 3 + 1] = Math.random() * 3
      positions[i * 3 + 2] = Math.sin(angle) * radius
    }
    particleGeo.setAttribute('position', new THREE.BufferAttribute(positions, 3))
    const particleMat = new THREE.PointsMaterial({
      color: 0xff3333,
      size: 0.15,
      transparent: true,
      opacity: 0.5,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const particles = new THREE.Points(particleGeo, particleMat)
    root.add(particles)

    return {
      root,
      update: (elapsed) => {
        const s = 1 + Math.sin(elapsed * 3) * 0.3
        ring.scale.setScalar(s)
        ring2.scale.setScalar(1 + Math.sin(elapsed * 2.5 + 1) * 0.25)
        ringMat.opacity = 0.4 + Math.sin(elapsed * 4) * 0.2
        ring2Mat.opacity = 0.25 + Math.sin(elapsed * 3.5 + 0.5) * 0.15
        pillar.rotation.y += 0.02
        pillarMat.opacity = 0.3 + Math.sin(elapsed * 5) * 0.15
        particles.rotation.y += 0.01
      },
      dispose: () => {
        ringGeo.dispose(); ringMat.dispose(); ring2Geo.dispose(); ring2Mat.dispose()
        pillarGeo.dispose(); pillarMat.dispose(); particleGeo.dispose(); particleMat.dispose()
      }
    }
  }

  /**
   * 创建主车辆护盾效果（攻击阶段防御可视化）
   *
   * 护盾 = 半透明球形气泡（内侧青色安全色，外侧红色渐变）
   * 当攻击发生时：
   * - 护盾从车辆位置展开（从 0 缩放到目标大小）
   * - 护盾外侧环区域变红（红色脉冲环围住护盾）
   * - 防御成功时：护盾闪烁绿色 → 收缩消失
   *
   * @param context 阶段特效上下文
   * @returns PhaseEffect
   */
  public static createVehicleShieldEffect(context: PhaseEffectContext): PhaseEffect {
    const root = new THREE.Group()
    root.name = 'vehicleShieldEffect'

    // ─── 护盾气泡 ───
    // 主体球形护盾 — 内侧安全青色
    const shieldGeo = new THREE.SphereGeometry(4.8, 32, 24)
    const shieldMat = new THREE.MeshBasicMaterial({
      color: 0x44ffcc,
      transparent: true,
      opacity: 0.12,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      side: THREE.DoubleSide
    })
    const shield = new THREE.Mesh(shieldGeo, shieldMat)
    shield.position.y = 1.8
    shield.name = 'shieldBubble'
    root.add(shield)

    // ─── 护盾外侧红色环 ───
    // 表示攻击能量被护盾隔离在外
    const outerRedRingGeo = new THREE.TorusGeometry(5.2, 0.18, 16, 64)
    const outerRedRingMat = new THREE.MeshBasicMaterial({
      color: 0xff2222,
      transparent: true,
      opacity: 0.5,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const outerRedRing = new THREE.Mesh(outerRedRingGeo, outerRedRingMat)
    outerRedRing.rotation.x = Math.PI / 2
    outerRedRing.position.y = 1.8
    outerRedRing.name = 'shieldOuterRed'
    root.add(outerRedRing)

    // 第二层外环（更大、更淡）
    const outerRed2Geo = new THREE.TorusGeometry(6.5, 0.08, 16, 64)
    const outerRed2Mat = new THREE.MeshBasicMaterial({
      color: 0xff4444,
      transparent: true,
      opacity: 0.25,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const outerRed2 = new THREE.Mesh(outerRed2Geo, outerRed2Mat)
    outerRed2.rotation.x = Math.PI / 2
    outerRed2.position.y = 1.8
    outerRed2.name = 'shieldOuterRed2'
    root.add(outerRed2)

    // ─── 红色攻击粒子 ───
    // 从护盾外向护盾表面冲击的粒子（可视化攻击被拦截）
    const attackParticleCount = 60
    const attackParticleGeo = new THREE.BufferGeometry()
    const attackPositions = new Float32Array(attackParticleCount * 3)
    const attackAngles = new Float32Array(attackParticleCount) // 每粒子角度偏移
    for (let i = 0; i < attackParticleCount; i++) {
      const angle = Math.random() * Math.PI * 2
      const radius = 6 + Math.random() * 2
      attackPositions[i * 3] = Math.cos(angle) * radius
      attackPositions[i * 3 + 1] = 1.8 + (Math.random() - 0.5) * 3
      attackPositions[i * 3 + 2] = Math.sin(angle) * radius
      attackAngles[i] = angle
    }
    attackParticleGeo.setAttribute('position', new THREE.BufferAttribute(attackPositions, 3))
    const attackParticleMat = new THREE.PointsMaterial({
      color: 0xff3333,
      size: 0.18,
      transparent: true,
      opacity: 0.45,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
    const attackParticles = new THREE.Points(attackParticleGeo, attackParticleMat)
    attackParticles.userData.attackAngles = attackAngles
    root.add(attackParticles)

    // ─── 护盾纹理光带 ───
    // 3 条水平环带绕护盾旋转（表示数据保护层）
    const beltConfigs: { radius: number; y: number; opacity: number; speed: number }[] = [
      { radius: 4.8, y: 1.0, opacity: 0.25, speed: 1.2 },
      { radius: 4.8, y: 2.2, opacity: 0.20, speed: -0.8 },
      { radius: 4.8, y: 3.0, opacity: 0.15, speed: 0.5 }
    ]
    const belts: THREE.Mesh[] = []
    const beltMats: THREE.MeshBasicMaterial[] = []
    beltConfigs.forEach((cfg) => {
      const beltGeo = new THREE.TorusGeometry(cfg.radius, 0.04, 8, 48)
      const beltMat = new THREE.MeshBasicMaterial({
        color: 0x44ffcc,
        transparent: true,
        opacity: cfg.opacity,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
      const belt = new THREE.Mesh(beltGeo, beltMat)
      belt.rotation.x = Math.PI / 2
      belt.position.y = cfg.y
      belt.userData.spinSpeed = cfg.speed
      root.add(belt)
      belts.push(belt)
      beltMats.push(beltMat)
    })

    // ─── 阶段状态追踪 ───
    // 0=展开, 1=防护, 2=防御成功(绿色闪烁), 3=收缩消失
    let shieldPhase = 0
    let shieldPhaseTimer = 0

    return {
      root,
      update: (elapsed, progress) => {
        // 护盾阶段自动推进
        if (progress < 0.15) {
          shieldPhase = 0 // 展开
        } else if (progress < 0.7) {
          shieldPhase = 1 // 防护中
        } else if (progress < 0.85) {
          shieldPhase = 2 // 防御成功闪烁
        } else {
          shieldPhase = 3 // 收缩消失
        }

        switch (shieldPhase) {
          case 0: // 展开：从 0 缩放到目标大小
            const expandScale = Math.min(1, progress / 0.15)
            shield.scale.setScalar(expandScale)
            outerRedRing.scale.setScalar(expandScale)
            outerRed2.scale.setScalar(expandScale)
            belts.forEach(b => b.scale.setScalar(expandScale))
            shieldMat.opacity = 0.12 * expandScale
            outerRedRingMat.opacity = 0.5 * expandScale
            outerRed2Mat.opacity = 0.25 * expandScale
            attackParticleMat.opacity = 0.2 * expandScale
            break

          case 1: // 防护中：稳定显示 + 脉冲呼吸
            shield.scale.setScalar(1 + Math.sin(elapsed * 2.5) * 0.04)
            shieldMat.opacity = 0.12 + Math.sin(elapsed * 3) * 0.04
            outerRedRing.scale.setScalar(1 + Math.sin(elapsed * 2) * 0.08)
            outerRedRingMat.opacity = 0.4 + Math.sin(elapsed * 4) * 0.15
            outerRed2.scale.setScalar(1 + Math.sin(elapsed * 1.8 + 1) * 0.06)
            outerRed2Mat.opacity = 0.2 + Math.sin(elapsed * 3.5 + 0.5) * 0.1
            attackParticleMat.opacity = 0.4 + Math.sin(elapsed * 5) * 0.15
            // 攻击粒子向护盾冲击
            const positions = attackParticleGeo.attributes.position.array as Float32Array
            for (let i = 0; i < attackParticleCount; i++) {
              const baseAngle = attackAngles[i]
              const pulse = Math.sin(elapsed * 2 + i * 0.3) * 0.5
              const r = 5 + pulse * 2 + Math.sin(elapsed * 3 + i * 0.5) * 1
              positions[i * 3] = Math.cos(baseAngle + elapsed * 0.15) * r
              positions[i * 3 + 1] = 1.8 + Math.sin(elapsed * 1.5 + i * 0.2) * 2
              positions[i * 3 + 2] = Math.sin(baseAngle + elapsed * 0.15) * r
            }
            attackParticleGeo.attributes.position.needsUpdate = true
            break

          case 2: // 防御成功：护盾变绿闪烁
            shield.scale.setScalar(1 + Math.sin(elapsed * 6) * 0.12)
            shieldMat.color.set(0x00ff88)
            shieldMat.opacity = 0.25 + Math.sin(elapsed * 8) * 0.12
            outerRedRingMat.opacity = THREE.MathUtils.lerp(outerRedRingMat.opacity, 0, 0.08)
            outerRed2Mat.opacity = THREE.MathUtils.lerp(outerRed2Mat.opacity, 0, 0.08)
            attackParticleMat.opacity = THREE.MathUtils.lerp(attackParticleMat.opacity, 0, 0.1)
            beltMats.forEach(m => { m.color.set(0x00ff88); m.opacity = 0.4 })
            break

          case 3: // 收缩消失
            const shrinkScale = Math.max(0, 1 - (progress - 0.85) / 0.15)
            shield.scale.setScalar(shrinkScale)
            outerRedRing.scale.setScalar(shrinkScale)
            outerRed2.scale.setScalar(shrinkScale)
            belts.forEach(b => b.scale.setScalar(shrinkScale))
            shieldMat.opacity *= shrinkScale
            outerRedRingMat.opacity *= shrinkScale
            outerRed2Mat.opacity *= shrinkScale
            attackParticleMat.opacity *= shrinkScale
            break
        }

        // 护盾光带旋转（始终运行）
        belts.forEach((belt) => {
          const speed = (belt.userData.spinSpeed as number) ?? 0.5
          belt.rotation.z += speed * 0.016
        })

        // 攻击粒子整体旋转
        attackParticles.rotation.y += 0.008
      },
      dispose: () => {
        shieldGeo.dispose(); shieldMat.dispose()
        outerRedRingGeo.dispose(); outerRedRingMat.dispose()
        outerRed2Geo.dispose(); outerRed2Mat.dispose()
        attackParticleGeo.dispose(); attackParticleMat.dispose()
        belts.forEach(b => { b.geometry.dispose() })
        beltMats.forEach(m => { m.dispose() })
      }
    }
  }

  /**
   * 创建 V2X 车辆投票状态指示器
   * @param peerId 对等车辆 ID（如 'peer_vehicle_1'）
   * @param status 'voting_green' | 'voting_red' | 'hostile_red' | 'legitimate' | 'idle'
   */
  public static createV2xVoteIndicator(peerId: string, status: 'voting_green' | 'voting_red' | 'hostile_red' | 'legitimate' | 'idle'): THREE.Group {
    const group = new THREE.Group()
    group.name = `vote_indicator_${peerId}`

    const colorMap: Record<string, number> = {
      voting_green: 0x00ff88,
      voting_red: 0xff3333,
      hostile_red: 0xff1a1a,
      legitimate: 0x44e4ff,
      idle: 0x88ccdd
    }
    const color = colorMap[status] ?? 0x88ccdd

    // 顶部标记球（投票状态指示）
    const beacon = new THREE.Mesh(
      new THREE.SphereGeometry(0.12, 12, 12),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.85,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    beacon.position.y = 2.8
    beacon.name = 'voteBeacon'
    group.add(beacon)

    // 投票环（旋转的环代表投票参与）
    const ring = new THREE.Mesh(
      new THREE.TorusGeometry(0.6, 0.015, 6, 24),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: status === 'idle' ? 0.15 : 0.45,
        blending: THREE.AdditiveBlending,
        depthWrite: false
      })
    )
    ring.rotation.x = Math.PI / 2
    ring.position.y = 3.0
    ring.name = 'voteRing'
    group.add(ring)

    // 状态文字标签精灵
    const labelMap: Record<string, string> = {
      voting_green: '✓ VOTE',
      voting_red: '✗ VOTE',
      hostile_red: '⚠ MALICIOUS',
      legitimate: '✓ LEGITIMATE',
      idle: ''
    }
    const labelText = labelMap[status] ?? ''
    if (labelText) {
      const labelSprite = createLabelSprite(labelText, 0.8)
      labelSprite.position.set(0, 3.6, 0)
      group.add(labelSprite)
    }

    return group
  }
}
