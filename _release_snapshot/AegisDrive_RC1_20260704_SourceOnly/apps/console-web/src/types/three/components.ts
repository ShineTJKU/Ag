/**
 * AegisDrive 3D 数字孪生前端 9 大部件配置类型
 *
 * 定义车辆 9 大核心部件（电池包、VCU、T-Box、ADAS、网关、中控、
 * 信息娱乐、HVAC 控制器、驱动系统）的静态配置与运行时状态类型。
 * 这些类型为纯前端类型，使用 camelCase 命名。
 */
import type { ComponentType, ComponentStatus } from './index'

/** 部件 3D 配置（静态，来自配置表） */
export interface ComponentConfig {
  /** 部件类型 */
  type: ComponentType
  /** 显示名称，如 '电池包' */
  name: string
  /** 部件在 3D 空间中的位置 [x, y, z] */
  position: [number, number, number]
  /** 部件旋转角度 [x, y, z]（弧度） */
  rotation: [number, number, number]
  /** 部件缩放比例 [x, y, z] */
  scale: [number, number, number]
  /** 标签偏移量 [x, y, z] */
  labelOffset: [number, number, number]
  /** 默认状态颜色，hex 格式 */
  defaultColor: string
  /** 部件描述 */
  description: string
}

/** 部件运行时状态（动态，来自接口） */
export interface ComponentRuntimeState {
  /** 部件类型 */
  type: ComponentType
  /** 部件运行状态 */
  status: ComponentStatus
  /** 软件版本 */
  softwareVersion?: string
  /** 硬件版本 */
  hardwareVersion?: string
  /** 升级状态描述 */
  upgradeStatus?: string
  /** 最近更新时间，ISO 8601 格式 */
  updatedAt?: string
  /** 故障码列表 */
  faultCodes: string[]
  /** 升级日志 */
  upgradeLog?: string
}

/** 状态颜色映射，键为部件状态，值为对应 hex 颜色 */
export type StatusColorMap = Record<ComponentStatus, string>
