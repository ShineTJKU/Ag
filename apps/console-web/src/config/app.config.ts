import { projectBranding } from './projectBranding.config'

/** 应用元信息 */
export const APP_META = {
  name: projectBranding.consoleTitle,
  version: '1.0.0',
  description: projectBranding.consoleSubtitle,
  copyright: 'AegisDrive 2025'
} as const

/** API 配置 */
export const API_CONFIG = {
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api/v1',
  timeout: 15000,
  retryCount: 2,
  retryDelay: 1000,
  withCredentials: true  // Cookie 认证
} as const

/** 轮询配置（毫秒） */
export const POLLING_CONFIG = {
  fleetStatus: 5000,       // 车队状态 5s
  otaProgress: 2000,       // OTA 进度 2s
  evidenceStatus: 10000,   // 证据状态 10s
  chainStatus: 15000,      // 链状态 15s
  alarmStream: 3000        // 告警流 3s
} as const

/** 布局配置 */
export const LAYOUT_CONFIG = {
  baseWidth: 1920,
  baseHeight: 1080,
  leftPanelRatio: 0.25,
  centerPanelRatio: 0.5,
  rightPanelRatio: 0.25,
  headerHeight: 60,
  resizeDebounce: 300
} as const

/** Three.js 配置 */
export const THREE_CONFIG = {
  pixelRatioMax: 2,
  antialias: true,
  powerPreference: 'high-performance',
  shadowMapEnabled: true,
  toneMappingExposure: 1.0,
  bloomStrength: 0.8,
  bloomRadius: 0.4,
  bloomThreshold: 0.85,
  outlineEdgeStrength: 4.0,
  outlineEdgeGlow: 0.5,
  autoRotateSpeed: 0.5,
  cameraFov: 45,
  cameraNear: 0.1,
  cameraFar: 1000,
  flyToDuration: 1500
} as const

/** 本地存储 key */
export const STORAGE_KEYS = {
  authToken: 'aegisdrive_3d_token',
  userPrefs: 'aegisdrive_3d_prefs',
  sceneState: 'aegisdrive_3d_scene'
} as const

/** 路由配置 */
export const ROUTE_CONFIG = {
  loginPath: '/login',
  dashboardPath: '/dashboard',
  defaultRedirect: '/overview/health'
} as const
