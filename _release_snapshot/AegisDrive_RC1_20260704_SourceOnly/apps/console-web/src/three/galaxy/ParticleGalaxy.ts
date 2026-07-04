/**
 * ParticleGalaxy — 交互式粒子星系动画
 *
 * 用于登录页面背景，独立于 DigitalTwinEngine。
 * - 5000+ 粒子形成多旋臂螺旋结构
 * - GLSL 3D Simplex 噪声驱动有机运动
 * - 鼠标拖拽旋转视角 + 自动旋转
 * - 蓝紫核心 → 金色外缘渐变着色
 * - 背景星场闪烁效果
 * - 深色太空背景
 *
 * 严格遵循 Three.js 官方规范：ES Modules import
 */

import * as THREE from 'three'
import { logger } from '@/utils/logger'

// ============================================================
// GLSL Shaders
// ============================================================

/** Ashima Arts 3D Simplex Noise (MIT License) */
const SIMPLEX_3D = /* glsl */ `
vec3 mod289(vec3 x) { return x - floor(x * (1.0 / 289.0)) * 289.0; }
vec4 mod289(vec4 x) { return x - floor(x * (1.0 / 289.0)) * 289.0; }
vec4 permute(vec4 x) { return mod289(((x * 34.0) + 1.0) * x); }
vec4 taylorInvSqrt(vec4 r) { return 1.79284291400159 - 0.85373472095314 * r; }

float snoise(vec3 v) {
  const vec2 C = vec2(1.0 / 6.0, 1.0 / 3.0);
  const vec4 D = vec4(0.0, 0.5, 1.0, 2.0);
  vec3 i  = floor(v + dot(v, C.yyy));
  vec3 x0 = v - i + dot(i, C.xxx);
  vec3 g  = step(x0.yzx, x0.xyz);
  vec3 l  = 1.0 - g;
  vec3 i1 = min(g.xyz, l.zxy);
  vec3 i2 = max(g.xyz, l.zxy);
  vec3 x1 = x0 - i1 + C.xxx;
  vec3 x2 = x0 - i2 + C.yyy;
  vec3 x3 = x0 - D.yyy;
  i = mod289(i);
  vec4 p = permute(permute(permute(
    i.z + vec4(0.0, i1.z, i2.z, 1.0))
    + i.y + vec4(0.0, i1.y, i2.y, 1.0))
    + i.x + vec4(0.0, i1.x, i2.x, 1.0));
  float n_ = 0.142857142857;
  vec3  ns = n_ * D.wyz - D.xzx;
  vec4  j  = p - 49.0 * floor(p * ns.z * ns.z);
  vec4  x_ = floor(j * ns.z);
  vec4  y_ = floor(j - 7.0 * x_);
  vec4  x  = x_ * ns.x + ns.yyyy;
  vec4  y  = y_ * ns.x + ns.yyyy;
  vec4  h  = 1.0 - abs(x) - abs(y);
  vec4  b0 = vec4(x.xy, y.xy);
  vec4  b1 = vec4(x.zw, y.zw);
  vec4  s0 = floor(b0) * 2.0 + 1.0;
  vec4  s1 = floor(b1) * 2.0 + 1.0;
  vec4  sh = -step(h, vec4(0.0));
  vec4  a0 = b0.xzyw + s0.xzyw * sh.xxyy;
  vec4  a1 = b1.xzyw + s1.xzyw * sh.zzww;
  vec3  p0 = vec3(a0.xy, h.x);
  vec3  p1 = vec3(a0.zw, h.y);
  vec3  p2 = vec3(a1.xy, h.z);
  vec3  p3 = vec3(a1.zw, h.w);
  vec4  norm = taylorInvSqrt(vec4(dot(p0,p0), dot(p1,p1), dot(p2,p2), dot(p3,p3)));
  p0 *= norm.x; p1 *= norm.y; p2 *= norm.z; p3 *= norm.w;
  vec4  m = max(0.6 - vec4(dot(x0,x0), dot(x1,x1), dot(x2,x2), dot(x3,x3)), 0.0);
  m = m * m;
  return 42.0 * dot(m * m, vec4(dot(p0,x0), dot(p1,x1), dot(p2,x2), dot(p3,x3)));
}
`

/** FBM: Fractal Brownian Motion using 3D simplex */
const FBM_GLSL = /* glsl */ `
float fbm(vec3 p) {
  float value = 0.0;
  float amplitude = 0.5;
  float frequency = 1.0;
  for (int i = 0; i < 3; i++) {
    value += amplitude * snoise(p * frequency);
    frequency *= 2.0;
    amplitude *= 0.5;
  }
  return value;
}
`

/** 星系粒子顶点着色器 */
const GALAXY_VERTEX = /* glsl */ `
${SIMPLEX_3D}
${FBM_GLSL}

uniform float uTime;
uniform float uNoiseScale;
uniform float uNoiseStrength;
uniform float uRotationSpeed;
uniform float uPixelRatio;
uniform float uSizeBase;
uniform float uSizeRange;

attribute float aSize;
attribute float aDistFromCenter; // normalized 0~1
attribute float aArmIndex;

varying vec3 vColor;
varying float vAlpha;

// 蓝紫核心 → 金色外缘渐变
vec3 galaxyColor(float t) {
  // t: 0=core(blue-purple), 1=outer(gold)
  vec3 coreDeep  = vec3(0.18, 0.10, 0.55); // deep indigo
  vec3 coreMid   = vec3(0.30, 0.25, 0.85); // blue-purple
  vec3 mid       = vec3(0.55, 0.40, 0.95); // lavender
  vec3 outerMid  = vec3(0.90, 0.60, 0.40); // warm orange
  vec3 outerFar  = vec3(1.00, 0.82, 0.35); // gold

  float t2 = t * t;
  if (t < 0.25) return mix(coreDeep, coreMid, t * 4.0);
  if (t < 0.50) return mix(coreMid, mid, (t - 0.25) * 4.0);
  if (t < 0.75) return mix(mid, outerMid, (t - 0.50) * 4.0);
  return mix(outerMid, outerFar, (t - 0.75) * 4.0);
}

void main() {
  vec3 pos = position;

  // FBM 噪声驱动有机扰动
  float noiseVal = fbm(pos * uNoiseScale + vec3(uTime * 0.15, uTime * 0.1, uTime * 0.12));
  float noiseVal2 = snoise(pos * uNoiseScale * 1.7 + vec3(uTime * 0.08, 0.0, uTime * 0.06));

  // 外层粒子扰动更大，模拟星系外围气体弥散
  float strength = uNoiseStrength * (0.6 + aDistFromCenter * 0.8);
  vec3 offset = vec3(
    noiseVal * strength * 0.7,
    noiseVal2 * strength * 0.3,
    noiseVal * strength * 0.5
  );

  pos += offset;

  vec4 mvPosition = modelViewMatrix * vec4(pos, 1.0);
  gl_Position = projectionMatrix * mvPosition;

  // 透视缩放点大小
  float dist = length(mvPosition.xyz);
  float size = (uSizeBase + aSize * uSizeRange) * uPixelRatio * (300.0 / -mvPosition.z);
  size = clamp(size, 0.5, 8.0);
  gl_PointSize = size;

  // 颜色渐变
  float colorT = aDistFromCenter;
  // 加一点噪声抖动让颜色更自然
  colorT += noiseVal * 0.08;
  colorT = clamp(colorT, 0.0, 1.0);
  vColor = galaxyColor(colorT);

  // 透明度：边缘粒子略透明
  vAlpha = 1.0 - aDistFromCenter * 0.35;
}
`

/** 星系粒子片元着色器 */
const GALAXY_FRAGMENT = /* glsl */ `
varying vec3 vColor;
varying float vAlpha;

void main() {
  // 圆形软边点精灵
  vec2 uv = gl_PointCoord - 0.5;
  float d = length(uv);

  // 核心亮 + 光晕衰减
  float core = exp(-d * d * 12.0);
  float glow = exp(-d * d * 3.5) * 0.5;
  float alpha = (core + glow) * vAlpha;

  // 丢弃完全透明的片元
  if (alpha < 0.02) discard;

  // 中心略微偏白（温度感）
  vec3 col = mix(vColor, vec3(1.0, 0.97, 0.92), core * 0.3);

  gl_FragColor = vec4(col, alpha);
}
`

/** 背景星场顶点着色器 */
const STARS_VERTEX = /* glsl */ `
uniform float uTime;
uniform float uPixelRatio;

attribute float aSize;
attribute float aTwinkleSpeed;
attribute float aTwinkleOffset;
attribute float aColorMix; // 0=蓝白, 1=暖金

varying vec3 vColor;
varying float vAlpha;
varying float vTwinkle;

void main() {
  vec4 mvPosition = modelViewMatrix * vec4(position, 1.0);
  gl_Position = projectionMatrix * mvPosition;

  float dist = length(mvPosition.xyz);
  float size = aSize * uPixelRatio * (200.0 / -mvPosition.z);
  size = clamp(size, 0.3, 4.0);
  gl_PointSize = size;

  // 闪烁
  vTwinkle = 0.5 + 0.5 * sin(uTime * aTwinkleSpeed + aTwinkleOffset);

  // 暖/冷色混合
  vec3 cool = vec3(0.7, 0.8, 1.0);
  vec3 warm = vec3(1.0, 0.9, 0.7);
  vColor = mix(cool, warm, aColorMix);
  vAlpha = 0.5 + 0.5 * vTwinkle;
}
`

/** 背景星场片元着色器 */
const STARS_FRAGMENT = /* glsl */ `
varying vec3 vColor;
varying float vAlpha;
varying float vTwinkle;

void main() {
  vec2 uv = gl_PointCoord - 0.5;
  float d = length(uv);

  // 锐利星光点
  float core = exp(-d * d * 40.0);
  float glow = exp(-d * d * 8.0) * 0.25;

  float alpha = (core + glow) * vAlpha;
  if (alpha < 0.01) discard;

  gl_FragColor = vec4(vColor, alpha);
}
`

// ============================================================
// 配置常量
// ============================================================

/** 星系臂数 */
const ARM_COUNT = 5
/** 每条臂粒子数 */
const PARTICLES_PER_ARM = 1100
/** 核心额外粒子数 */
const CORE_PARTICLES = 500
/** 总星系粒子数 */
const TOTAL_GALAXY_PARTICLES = ARM_COUNT * PARTICLES_PER_ARM + CORE_PARTICLES
/** 背景星数 */
const STAR_COUNT = 2500

/** 螺旋参数 */
const SPIRAL_TIGHTNESS = 0.45  // 螺旋紧密度
const SPIRAL_MAX_THETA = 3.8   // 最大角度 (rad * π)
const ARM_SPREAD = 0.28        // 臂间散射
const HEIGHT_SCATTER = 0.12    // 垂直散射
const CORE_RADIUS = 1.2        // 核心半径
const DISK_RADIUS = 7.5        // 盘面外缘半径

/** 噪声参数 */
const NOISE_SCALE = 0.55
const NOISE_STRENGTH = 0.35

/** 轨道参数 */
const AUTO_ROTATE_SPEED = 0.08   // 自动旋转速度
const ORBIT_RADIUS = 14.0        // 相机轨道半径
const ORBIT_PHI = Math.PI * 0.32 // 俯仰角 (略俯视)
const DAMPING = 0.92             // 惯性阻尼

// ============================================================
// ParticleGalaxy 类
// ============================================================

export class ParticleGalaxy {
  private container: HTMLElement | null = null
  private renderer: THREE.WebGLRenderer | null = null
  private scene: THREE.Scene | null = null
  private camera: THREE.PerspectiveCamera | null = null
  private galaxyPoints: THREE.Points | null = null
  private starPoints: THREE.Points | null = null
  private galaxyMaterial: THREE.ShaderMaterial | null = null
  private starMaterial: THREE.ShaderMaterial | null = null

  // 轨道控制
  private theta = 0.0          // 水平旋转角
  private phi = ORBIT_PHI      // 俯仰角
  private radius = ORBIT_RADIUS
  private targetTheta = 0.0
  private targetPhi = ORBIT_PHI
  private targetRadius = ORBIT_RADIUS

  // 鼠标状态
  private isDragging = false
  private prevMouse = { x: 0, y: 0 }
  private velocityTheta = 0.0
  private velocityPhi = 0.0

  private animationId = 0
  private clock: THREE.Clock
  private disposed = false

  // resize 防抖
  private resizeTimer: ReturnType<typeof setTimeout> | null = null
  private resizeObserver: ResizeObserver | null = null

  constructor() {
    this.clock = new THREE.Clock()
  }

  // ==========================================================
  // 公开 API
  // ==========================================================

  /** 挂载到容器元素 */
  public mount(container: HTMLElement): void {
    if (this.disposed) {
      logger.warn('ParticleGalaxy', 'Cannot mount disposed instance')
      return
    }
    this.container = container
    this.initRenderer()
    this.initScene()
    this.initCamera()
    this.createGalaxy()
    this.createStarField()
    this.bindEvents()
    this.animate()
    logger.info('ParticleGalaxy', `Mounted — ${TOTAL_GALAXY_PARTICLES} galaxy + ${STAR_COUNT} star particles`)
  }

  /** 卸载并清理资源 */
  public unmount(): void {
    this.disposed = true
    cancelAnimationFrame(this.animationId)
    this.unbindEvents()

    if (this.resizeTimer) clearTimeout(this.resizeTimer)
    if (this.resizeObserver) {
      this.resizeObserver.disconnect()
      this.resizeObserver = null
    }

    // 清理 Three.js 资源
    this.galaxyPoints?.geometry?.dispose()
    this.starPoints?.geometry?.dispose()
    this.galaxyMaterial?.dispose()
    this.starMaterial?.dispose()
    this.renderer?.dispose()

    this.renderer = null
    this.scene = null
    this.camera = null
    this.galaxyPoints = null
    this.starPoints = null
    this.container = null

    logger.info('ParticleGalaxy', 'Unmounted and disposed')
  }

  /** 处理窗口 resize */
  public resize(): void {
    if (!this.renderer || !this.camera || !this.container) return

    const w = this.container.clientWidth
    const h = this.container.clientHeight
    if (w <= 0 || h <= 0) return

    this.renderer.setSize(w, h)
    this.camera.aspect = w / h
    this.camera.updateProjectionMatrix()
  }

  // ==========================================================
  // 初始化
  // ==========================================================

  private initRenderer(): void {
    if (!this.container) return
    // 用视口尺寸作为后备，防止父容器 height 链断裂导致 0×0
    const w = this.container.clientWidth || window.innerWidth
    const h = this.container.clientHeight || window.innerHeight

    if (w <= 0 || h <= 0) {
      logger.warn('ParticleGalaxy', `Invalid container dimensions: ${w}x${h}, retrying with delay...`)
      setTimeout(() => {
        if (!this.disposed && this.renderer === null) {
          this.initRenderer()
        }
      }, 100)
      return
    }

    this.renderer = new THREE.WebGLRenderer({
      antialias: true,
      alpha: true,
      powerPreference: 'high-performance',
    })
    this.renderer.setSize(w, h)
    this.renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
    this.renderer.setClearColor(0x000000, 0)

    // 将 canvas 插入容器
    const canvas = this.renderer.domElement
    canvas.style.position = 'absolute'
    canvas.style.inset = '0'
    canvas.style.zIndex = '0'
    canvas.style.pointerEvents = 'auto' // 允许鼠标交互
    this.container.appendChild(canvas)
  }

  private initScene(): void {
    this.scene = new THREE.Scene()
  }

  private initCamera(): void {
    const w = this.container?.clientWidth || window.innerWidth
    const h = this.container?.clientHeight || window.innerHeight

    this.camera = new THREE.PerspectiveCamera(55, w / Math.max(h, 1), 0.5, 50)
    this.updateCameraPosition()
  }

  private updateCameraPosition(): void {
    if (!this.camera) return
    // 球坐标 → 笛卡尔坐标
    const x = this.radius * Math.sin(this.phi) * Math.cos(this.theta)
    const y = this.radius * Math.cos(this.phi)
    const z = this.radius * Math.sin(this.phi) * Math.sin(this.theta)
    this.camera.position.set(x, y, z)
    this.camera.lookAt(0, 0, 0)
  }

  // ==========================================================
  // 星系粒子创建
  // ==========================================================

  private createGalaxy(): void {
    if (!this.scene) return

    const count = TOTAL_GALAXY_PARTICLES
    const positions = new Float32Array(count * 3)
    const sizes = new Float32Array(count)
    const dists = new Float32Array(count)
    const armIndices = new Float32Array(count)

    // 伪随机种子
    const seededRandom = (seed: number): number => {
      const x = Math.sin(seed * 127.1 + 311.7) * 43758.5453
      return x - Math.floor(x)
    }

    let idx = 0

    // --- 核心粒子（球状分布） ---
    for (let i = 0; i < CORE_PARTICLES; i++) {
      const seed = i * 3.14159
      // 球体 + 略微压扁
      const r = seededRandom(seed) * CORE_RADIUS
      const theta = seededRandom(seed + 0.5) * Math.PI * 2
      const phi = Math.acos(2 * seededRandom(seed + 1.0) - 1)
      const flatFactor = 0.25 // 压扁程度

      positions[idx * 3] = r * Math.sin(phi) * Math.cos(theta)
      positions[idx * 3 + 1] = r * Math.cos(phi) * flatFactor
      positions[idx * 3 + 2] = r * Math.sin(phi) * Math.sin(theta)

      sizes[idx] = 0.8 + seededRandom(seed + 2.0) * 1.5
      dists[idx] = (r / CORE_RADIUS) * 0.35 // 核心区 -> 0~0.35
      armIndices[idx] = -1 // 非臂标记
      idx++
    }

    // --- 旋臂粒子 ---
    for (let arm = 0; arm < ARM_COUNT; arm++) {
      const armOffset = (arm / ARM_COUNT) * Math.PI * 2

      for (let i = 0; i < PARTICLES_PER_ARM; i++) {
        const seed = arm * 10000 + i * 7.739

        // 对数螺旋：角度越大，半径越大
        const t = (i / PARTICLES_PER_ARM) + seededRandom(seed) * 0.03 // 0~1 进度 + 微抖动
        const theta = t * SPIRAL_MAX_THETA * Math.PI + armOffset

        // 对数螺旋半径
        const logR = CORE_RADIUS + (DISK_RADIUS - CORE_RADIUS) *
          Math.pow(t, 1.3) // power curve for density falloff

        // 加螺旋紧密度因子
        const spiralFactor = theta * SPIRAL_TIGHTNESS
        const r = CORE_RADIUS + (logR - CORE_RADIUS) * (1.0 + 0.0) // 可调

        // 实际半径：基础对数螺旋 + 臂散射
        const radius = CORE_RADIUS + (DISK_RADIUS - CORE_RADIUS) * Math.pow(t, 1.3) *
          (1.0 + 0.12 * Math.sin(theta * 2.0)) // subtle arm density wave

        // 散射：越外层散射越大
        const scatterR = seededRandom(seed + 0.3) * ARM_SPREAD * (0.5 + t * 1.5)
        const scatterAngle = seededRandom(seed + 0.7) * 0.35
        const finalR = radius + scatterR
        const finalTheta = theta + scatterAngle * (1.0 - t * 0.6) // 内层散射小

        const x = finalR * Math.cos(finalTheta)
        const z = finalR * Math.sin(finalTheta)
        const y = (seededRandom(seed + 1.0) - 0.5) * HEIGHT_SCATTER *
          (0.3 + t * 1.4) // 外层更厚

        positions[idx * 3] = x
        positions[idx * 3 + 1] = y
        positions[idx * 3 + 2] = z

        // 粒子大小：核心大，外层小
        const baseSize = 1.0 - t * 0.65
        sizes[idx] = baseSize + seededRandom(seed + 2.5) * 0.6

        // 归一化距离到中心
        dists[idx] = 0.1 + t * 0.9 // 0.1~1.0

        armIndices[idx] = arm
        idx++
      }
    }

    // 几何体
    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3))
    geometry.setAttribute('aSize', new THREE.BufferAttribute(sizes, 1))
    geometry.setAttribute('aDistFromCenter', new THREE.BufferAttribute(dists, 1))
    geometry.setAttribute('aArmIndex', new THREE.BufferAttribute(armIndices, 1))

    // 着色器材质
    this.galaxyMaterial = new THREE.ShaderMaterial({
      vertexShader: GALAXY_VERTEX,
      fragmentShader: GALAXY_FRAGMENT,
      uniforms: {
        uTime: { value: 0 },
        uNoiseScale: { value: NOISE_SCALE },
        uNoiseStrength: { value: NOISE_STRENGTH },
        uRotationSpeed: { value: AUTO_ROTATE_SPEED },
        uPixelRatio: { value: Math.min(window.devicePixelRatio, 2) },
        uSizeBase: { value: 1.2 },
        uSizeRange: { value: 2.0 },
      },
      transparent: true,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
    })

    this.galaxyPoints = new THREE.Points(geometry, this.galaxyMaterial)
    this.scene.add(this.galaxyPoints)
  }

  // ==========================================================
  // 背景星场创建
  // ==========================================================

  private createStarField(): void {
    if (!this.scene) return

    const count = STAR_COUNT
    const positions = new Float32Array(count * 3)
    const sizes = new Float32Array(count)
    const twinkleSpeeds = new Float32Array(count)
    const twinkleOffsets = new Float32Array(count)
    const colorMixes = new Float32Array(count)

    const seededRandom = (seed: number): number => {
      const x = Math.sin(seed * 269.5 + 183.3) * 43758.5453
      return x - Math.floor(x)
    }

    for (let i = 0; i < count; i++) {
      // 球壳分布
      const seed = i * 2.71828
      const theta = seededRandom(seed) * Math.PI * 2
      const phi = Math.acos(2 * seededRandom(seed + 0.5) - 1)
      const r = 9.0 + seededRandom(seed + 1.0) * 8.0 // 球壳 9~17

      positions[i * 3] = r * Math.sin(phi) * Math.cos(theta)
      positions[i * 3 + 1] = r * Math.sin(phi) * Math.sin(theta)
      positions[i * 3 + 2] = r * Math.cos(phi)

      sizes[i] = 0.15 + seededRandom(seed + 1.5) * 1.2
      // 亮星闪烁更快
      const brightness = seededRandom(seed + 2.0)
      twinkleSpeeds[i] = 0.5 + brightness * 4.0
      twinkleOffsets[i] = seededRandom(seed + 2.5) * Math.PI * 2
      colorMixes[i] = seededRandom(seed + 3.0)
    }

    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3))
    geometry.setAttribute('aSize', new THREE.BufferAttribute(sizes, 1))
    geometry.setAttribute('aTwinkleSpeed', new THREE.BufferAttribute(twinkleSpeeds, 1))
    geometry.setAttribute('aTwinkleOffset', new THREE.BufferAttribute(twinkleOffsets, 1))
    geometry.setAttribute('aColorMix', new THREE.BufferAttribute(colorMixes, 1))

    this.starMaterial = new THREE.ShaderMaterial({
      vertexShader: STARS_VERTEX,
      fragmentShader: STARS_FRAGMENT,
      uniforms: {
        uTime: { value: 0 },
        uPixelRatio: { value: Math.min(window.devicePixelRatio, 2) },
      },
      transparent: true,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
    })

    this.starPoints = new THREE.Points(geometry, this.starMaterial)
    this.scene.add(this.starPoints)
  }

  // ==========================================================
  // 事件处理
  // ==========================================================

  private bindEvents(): void {
    const canvas = this.renderer?.domElement
    if (!canvas) return

    canvas.addEventListener('mousedown', this.onMouseDown)
    canvas.addEventListener('mousemove', this.onMouseMove)
    canvas.addEventListener('mouseup', this.onMouseUp)
    canvas.addEventListener('mouseleave', this.onMouseUp)
    canvas.addEventListener('wheel', this.onWheel, { passive: true })
    canvas.addEventListener('touchstart', this.onTouchStart, { passive: false })
    canvas.addEventListener('touchmove', this.onTouchMove, { passive: false })
    canvas.addEventListener('touchend', this.onMouseUp)

    window.addEventListener('resize', this.onResize)

    // ResizeObserver：容器尺寸变化时自动更新
    if (this.container && typeof ResizeObserver !== 'undefined') {
      this.resizeObserver = new ResizeObserver(() => {
        if (this.resizeTimer) clearTimeout(this.resizeTimer)
        this.resizeTimer = setTimeout(() => this.resize(), 100)
      })
      this.resizeObserver.observe(this.container)
    }
  }

  private unbindEvents(): void {
    const canvas = this.renderer?.domElement
    if (!canvas) return

    canvas.removeEventListener('mousedown', this.onMouseDown)
    canvas.removeEventListener('mousemove', this.onMouseMove)
    canvas.removeEventListener('mouseup', this.onMouseUp)
    canvas.removeEventListener('mouseleave', this.onMouseUp)
    canvas.removeEventListener('wheel', this.onWheel)
    canvas.removeEventListener('touchstart', this.onTouchStart)
    canvas.removeEventListener('touchmove', this.onTouchMove)
    canvas.removeEventListener('touchend', this.onMouseUp)

    window.removeEventListener('resize', this.onResize)

    if (this.resizeObserver) {
      this.resizeObserver.disconnect()
      this.resizeObserver = null
    }
  }

  private readonly onMouseDown = (e: MouseEvent): void => {
    this.isDragging = true
    this.prevMouse = { x: e.clientX, y: e.clientY }
    this.velocityTheta = 0
    this.velocityPhi = 0
  }

  private readonly onMouseMove = (e: MouseEvent): void => {
    if (!this.isDragging) return

    const dx = e.clientX - this.prevMouse.x
    const dy = e.clientY - this.prevMouse.y
    this.prevMouse = { x: e.clientX, y: e.clientY }

    const sensitivity = 0.005
    this.targetTheta -= dx * sensitivity
    this.targetPhi -= dy * sensitivity

    // 限制俯仰角
    this.targetPhi = Math.max(0.1, Math.min(Math.PI * 0.48, this.targetPhi))

    // 记录速度用于惯性
    this.velocityTheta = -dx * sensitivity
    this.velocityPhi = -dy * sensitivity
  }

  private readonly onMouseUp = (): void => {
    this.isDragging = false
  }

  private readonly onWheel = (e: WheelEvent): void => {
    e.preventDefault()
    this.targetRadius += e.deltaY * 0.01
    this.targetRadius = Math.max(6, Math.min(22, this.targetRadius))
  }

  private readonly onTouchStart = (e: TouchEvent): void => {
    if (e.touches.length === 1) {
      e.preventDefault()
      this.isDragging = true
      this.prevMouse = { x: e.touches[0].clientX, y: e.touches[0].clientY }
      this.velocityTheta = 0
      this.velocityPhi = 0
    }
  }

  private readonly onTouchMove = (e: TouchEvent): void => {
    if (!this.isDragging || e.touches.length !== 1) return
    e.preventDefault()

    const dx = e.touches[0].clientX - this.prevMouse.x
    const dy = e.touches[0].clientY - this.prevMouse.y
    this.prevMouse = { x: e.touches[0].clientX, y: e.touches[0].clientY }

    const sensitivity = 0.005
    this.targetTheta -= dx * sensitivity
    this.targetPhi -= dy * sensitivity
    this.targetPhi = Math.max(0.1, Math.min(Math.PI * 0.48, this.targetPhi))
    this.velocityTheta = -dx * sensitivity
    this.velocityPhi = -dy * sensitivity
  }

  private readonly onResize = (): void => {
    // 防抖 resize
    if (this.resizeTimer) clearTimeout(this.resizeTimer)
    this.resizeTimer = setTimeout(() => this.resize(), 100)
  }

  // ==========================================================
  // 动画循环
  // ==========================================================

  private animate = (): void => {
    if (this.disposed) return

    const dt = Math.min(this.clock.getDelta(), 0.1) // 防止大帧跳跃
    const elapsed = this.clock.elapsedTime

    // 更新轨道参数
    if (!this.isDragging) {
      // 自动旋转
      this.targetTheta += AUTO_ROTATE_SPEED * dt

      // 惯性衰减
      this.velocityTheta *= DAMPING
      this.velocityPhi *= DAMPING
      this.targetTheta += this.velocityTheta
      this.targetPhi += this.velocityPhi
      this.targetPhi = Math.max(0.1, Math.min(Math.PI * 0.48, this.targetPhi))
    }

    // 平滑插值到目标
    const lerpFactor = 1 - Math.exp(-8 * dt) // 帧率无关的平滑
    this.theta += (this.targetTheta - this.theta) * lerpFactor
    this.phi += (this.targetPhi - this.phi) * lerpFactor
    this.radius += (this.targetRadius - this.radius) * lerpFactor

    this.updateCameraPosition()

    // 更新着色器时间 uniform
    if (this.galaxyMaterial) {
      this.galaxyMaterial.uniforms.uTime.value = elapsed
    }
    if (this.starMaterial) {
      this.starMaterial.uniforms.uTime.value = elapsed
    }

    // 渲染
    if (this.renderer && this.scene && this.camera) {
      this.renderer.render(this.scene, this.camera)
    }

    this.animationId = requestAnimationFrame(this.animate)
  }
}
