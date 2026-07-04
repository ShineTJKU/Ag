/**
 * AegisDrive 3D 数字孪生前端 Three.js 通用类型
 *
 * 定义车辆 3D 模型部件、升级流状态、相机视角等纯前端类型。
 * 这些类型不直接对应 API 接口字段，使用 camelCase 命名。
 */
import type { Vector3 } from 'three'

/** 车辆部件类型枚举 */
export type ComponentType =
  | 'battery_pack'
  | 'vcu'
  | 'tbox'
  | 'adas'
  | 'ecu'
  | 'gateway'
  | 'slot_a'
  | 'slot_b'
  | 'cloud_node'
  | 'besu_validator'
  | 'central_control'
  | 'infotainment'
  | 'hvac_controller'
  | 'drive_system'

/** 部件运行状态枚举 */
export type ComponentStatus = 'normal' | 'upgrading' | 'abnormal' | 'offline'

/** 车辆部件 3D 节点 */
export interface VehicleComponent {
  /** 部件标识，如 'battery_pack' */
  id: string
  /** 显示名称，如 '电池包' */
  name: string
  /** 部件类型 */
  type: ComponentType
  /** 部件在 3D 空间中的位置 [x, y, z] */
  position: [number, number, number]
  /** 部件旋转角度 [x, y, z]（弧度） */
  rotation?: [number, number, number]
  /** 部件缩放比例 [x, y, z] */
  scale?: [number, number, number]
  /** 部件运行状态 */
  status: ComponentStatus
  /** 热点配置 */
  hotspot: HotspotConfig
  /** 部件元数据 */
  metadata?: ComponentMetadata
}

/** 热点配置 */
export interface HotspotConfig {
  /** 状态颜色，hex 格式，如 '#00ff00' */
  color: string
  /** 悬浮标签文本 */
  label: string
  /** 标签偏移量 [x, y, z] */
  labelOffset?: [number, number, number]
  /** 呼吸频率，单位 Hz */
  breathingFreq: number
  /** 发光强度（可选） */
  glowIntensity?: number
}

/** 部件元数据 */
export interface ComponentMetadata {
  /** 软件版本 */
  softwareVersion?: string
  /** 硬件版本 */
  hardwareVersion?: string
  /** 升级状态描述 */
  upgradeStatus?: string
  /** 最近更新时间，ISO 8601 格式 */
  updatedAt?: string
  /** 故障码列表 */
  faultCodes?: string[]
  /** 升级日志 */
  upgradeLog?: string
}

/** 升级流阶段枚举 */
export type UpgradePhase = 'download' | 'install' | 'verify' | 'reboot'

/** 升级流状态 */
export interface UpgradeFlowState {
  /** 部件 ID */
  componentId: string
  /** 升级阶段：download / install / verify / reboot */
  phase: UpgradePhase
  /** 进度百分比 0-100 */
  progress: number
  /** 下载/安装速度，单位 KB/s */
  speed?: number
  /** 剩余时间，单位秒 */
  remainingTime?: number
  /** 是否处于活动状态 */
  active: boolean
}

/** 相机目标 */
export interface CameraTarget {
  /** 相机位置 */
  position: Vector3
  /** 相机注视点 */
  lookAt: Vector3
  /** 过渡动画时长，单位毫秒 */
  duration?: number
}

/** 相机目标 */
