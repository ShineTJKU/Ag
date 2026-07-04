/** 场景配置 */
export const SCENE_CONFIG = {
  // 背景
  backgroundColor: 0x050a14,
  fogColor: 0x050a14,
  fogNear: 50,
  fogFar: 120,

  // 环境光
  ambientLightIntensity: 0.28,
  ambientLightColor: 0x6b8aab,

  // 主方向光
  mainLightColor: 0xFFFFFF,
  mainLightIntensity: 0.85,
  mainLightPosition: [18, 24, 12] as [number, number, number],
  mainLightShadow: {
    mapSize: 2048,
    cameraNear: 0.5,
    cameraFar: 90,
    cameraLeft: -32,
    cameraRight: 32,
    cameraTop: 32,
    cameraBottom: -32,
    bias: -0.0005
  },

  // 补光（科技蓝调性）
  fillLightColor: 0x00D4FF,
  fillLightIntensity: 0.12,
  fillLightPosition: [-16, 6, -10] as [number, number, number],

  // 轮廓光（红色调，增强未来感）
  rimLightColor: 0xFF3366,
  rimLightIntensity: 0.08,
  rimLightPosition: [8, 4, 18] as [number, number, number],

  // HDR 环境
  hdrEnvironmentUrl: null as string | null,  // null 时使用 RoomEnvironment
  pmremResolution: 2048,

  // 地面
  groundColor: 0x0A0E27,
  groundOpacity: 0.6,
  groundSize: 30,

  // 网格
  gridColor: 0x00D4FF,
  gridOpacity: 0.15,
  gridSize: 20,
  gridDivisions: 20
} as const

/** 后处理配置 */
export const POST_PROCESSING_CONFIG = {
  bloom: {
    enabled: true,
    strength: 0.28,
    radius: 0.2,
    threshold: 0.93
  },
  outline: {
    enabled: true,
    edgeStrength: 4.0,
    edgeGlow: 0.5,
    edgeThickness: 2.0,
    pulsePeriod: 0,
    visibleEdgeColor: 0x00D4FF,
    hiddenEdgeColor: 0x0099CC
  },
  fxaa: {
    enabled: false
  },
  smaa: {
    enabled: true
  },
  ssao: {
    enabled: true,
    radius: 0.1,
    intensity: 1.0
  }
} as const
