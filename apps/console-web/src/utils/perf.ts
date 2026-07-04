/**
 * 设备性能评分工具
 * 基于 CPU 核心数、内存、WebGPU 支持、GPU 渲染器字符串评估设备渲染能力
 */

/** 性能档位 */
export type PerfLevel = 'high' | 'medium' | 'low'

/** 设备性能评分结果 */
export interface PerfScore {
  /** 性能档位 */
  level: PerfLevel
  /** 综合评分 0-100 */
  score: number
  /** GPU 渲染器描述字符串 */
  gpu: string
  /** CPU 逻辑核心数 */
  cores: number
  /** 设备内存（GB），无法获取时为 0 */
  memory: number
  /** 是否支持 WebGPU */
  isWebGPUAvailable: boolean
}

/**
 * 检测 WebGPU 支持
 * 检查 navigator.gpu 并尝试 requestAdapter()
 */
export async function detectWebGPU(): Promise<boolean> {
  try {
    if (typeof navigator === 'undefined') return false
    if (!('gpu' in navigator)) return false
    const gpu = (navigator as Navigator & { gpu?: { requestAdapter: () => Promise<unknown | null> } }).gpu
    if (!gpu || typeof gpu.requestAdapter !== 'function') return false
    const adapter = await gpu.requestAdapter()
    return adapter !== null && adapter !== undefined
  } catch {
    return false
  }
}

/**
 * 同步获取 GPU 渲染器字符串（基于 WebGL）
 * @returns GPU 渲染器字符串，无法获取返回 'Unknown'
 */
function getGpuRenderer(): string {
  try {
    if (typeof document === 'undefined') return 'Unknown'
    const canvas = document.createElement('canvas')
    const gl = canvas.getContext('webgl') || canvas.getContext('experimental-webgl') as WebGLRenderingContext | null
    if (!gl) return 'Unknown'
    const debugInfo = gl.getExtension('WEBGL_debug_renderer_info')
    if (!debugInfo) return 'Unknown'
    const renderer = gl.getParameter(debugInfo.UNMASKED_RENDERER_WEBGL)
    return typeof renderer === 'string' && renderer ? renderer : 'Unknown'
  } catch {
    return 'Unknown'
  }
}

/**
 * 根据 GPU 渲染器字符串计算加分
 * 高端 GPU 关键词加分，低端/集显减分
 * @param renderer GPU 渲染器字符串
 */
function getGpuBonus(renderer: string): number {
  if (!renderer || renderer === 'Unknown') return 0
  const lower = renderer.toLowerCase()

  // 高端独立显卡关键词
  const highEndKeywords = ['rtx', 'gtx 1', 'gtx 2', 'gtx 3', 'rx 6', 'rx 7', 'radeon vii', 'm1', 'm2', 'm3', 'm4', 'apple']
  // 低端/集成显卡关键词
  const lowEndKeywords = ['intel', 'hd graphics', 'uhd graphics', 'mali', 'adreno', 'powervr']

  for (const kw of highEndKeywords) {
    if (lower.includes(kw)) return 20
  }
  for (const kw of lowEndKeywords) {
    if (lower.includes(kw)) return 5
  }
  return 10
}

/**
 * 评估设备 GPU 性能
 * 综合评分 = hardwareConcurrency * 10 + deviceMemory * 5 + (WebGPU ? 30 : 0) + GPU 字符串加分
 * @returns 设备性能评分结果
 */
export function evaluateDevicePerf(): PerfScore {
  const cores = (typeof navigator !== 'undefined' && navigator.hardwareConcurrency) ? navigator.hardwareConcurrency : 4
  const memory = (typeof navigator !== 'undefined' && (navigator as Navigator & { deviceMemory?: number }).deviceMemory) ? (navigator as Navigator & { deviceMemory?: number }).deviceMemory as number : 0
  const isWebGPUAvailable = typeof navigator !== 'undefined' && 'gpu' in navigator
  const gpu = getGpuRenderer()

  const gpuBonus = getGpuBonus(gpu)
  let score = cores * 10 + memory * 5 + (isWebGPUAvailable ? 30 : 0) + gpuBonus

  // 限制在 0-100 区间
  score = Math.max(0, Math.min(100, score))

  const level = getQualityLevel(score)

  return {
    level,
    score,
    gpu,
    cores,
    memory,
    isWebGPUAvailable
  }
}

/**
 * 根据性能档位获取渲染质量配置 key
 * score >= 70 → high, 40-69 → medium, < 40 → low
 * @param score 综合评分 0-100
 * @returns 性能档位
 */
export function getQualityLevel(score: number): PerfLevel {
  if (score >= 70) return 'high'
  if (score >= 40) return 'medium'
  return 'low'
}
