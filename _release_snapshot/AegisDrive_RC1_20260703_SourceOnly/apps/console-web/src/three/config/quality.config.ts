import type { PerfLevel } from '@/utils/perf'

/** 渲染质量档位配置 */
export interface QualityConfig {
  level: PerfLevel
  pixelRatioMax: number
  antialias: boolean
  shadowMapEnabled: boolean
  shadowMapSize: number
  hdrResolution: number
  bloom: {
    enabled: boolean
    strength: number
    radius: number
    threshold: number
  }
  ssao: {
    enabled: boolean
    radius: number
    intensity: number
  }
  fxaa: boolean
  smaa: boolean
  lodLevels: number
  instancedMeshThreshold: number  // 实例化阈值
}

/** 高质量配置 */
export const HIGH_QUALITY: QualityConfig = {
  level: 'high',
  pixelRatioMax: 2,
  antialias: true,
  shadowMapEnabled: true,
  shadowMapSize: 2048,
  hdrResolution: 2048,
  bloom: { enabled: true, strength: 0.28, radius: 0.2, threshold: 0.93 },
  ssao: { enabled: false, radius: 0.1, intensity: 1.0 },
  fxaa: false,
  smaa: true,
  lodLevels: 3,
  instancedMeshThreshold: 5
}

/** 中等质量配置 */
export const MEDIUM_QUALITY: QualityConfig = {
  level: 'medium',
  pixelRatioMax: 1.75,
  antialias: true,
  shadowMapEnabled: true,
  shadowMapSize: 1024,
  hdrResolution: 1024,
  bloom: { enabled: true, strength: 0.22, radius: 0.18, threshold: 0.94 },
  ssao: { enabled: false, radius: 0.08, intensity: 0.8 },
  fxaa: true,
  smaa: false,
  lodLevels: 2,
  instancedMeshThreshold: 3
}

/** 低质量配置 */
export const LOW_QUALITY: QualityConfig = {
  level: 'low',
  pixelRatioMax: 1,
  antialias: false,
  shadowMapEnabled: false,
  shadowMapSize: 512,
  hdrResolution: 512,
  bloom: { enabled: false, strength: 0.4, radius: 0.2, threshold: 0.95 },
  ssao: { enabled: false, radius: 0.05, intensity: 0.5 },
  fxaa: true,
  smaa: false,
  lodLevels: 1,
  instancedMeshThreshold: 2
}

/** 根据性能档位获取质量配置 */
export function getQualityConfig(level: PerfLevel): QualityConfig {
  switch (level) {
    case 'high': return HIGH_QUALITY
    case 'medium': return MEDIUM_QUALITY
    case 'low': return LOW_QUALITY
    default: return MEDIUM_QUALITY
  }
}
