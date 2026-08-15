/**
 * AegisDrive Cloud API v12.11 车队管理类型
 *
 * 对应接口文档第 4 章「车队管理」。
 * 涵盖车辆、网关、车队状态摘要、拓扑、OTA 分发、安全事件流等数据结构。
 */
import type { RiskLevel } from './common'

/** 车辆状态枚举（SEMANTIC-CONTROL-R1：缺失 → UNKNOWN） */
export type VehicleStatus = 'ACTIVE' | 'INACTIVE' | 'MAINTENANCE' | 'UNKNOWN'

/** OTA 状态枚举（SEMANTIC-CONTROL-R1：缺失 → UNKNOWN） */
export type OtaStatus = 'PENDING' | 'RECEIVED' | 'INSTALLED' | 'UP_TO_DATE' | 'DENIED' | 'FAILED' | 'SIMULATOR_UNAVAILABLE' | 'UNKNOWN'

/** 网关在线状态枚举 */
export type OnlineStatus = 'ONLINE' | 'OFFLINE' | 'PROFILE_STALE' | 'UNAVAILABLE'

/** 网关信任状态枚举 */
export type TrustStatus = 'TRUSTED' | 'UNTRUSTED' | 'UNVERIFIED' | 'PROFILE_STALE'

/** 锚定状态枚举 */
export type AnchorStatus = 'PARTIAL' | 'ANCHORED' | 'NONE'

/** 车队整体运营状态 */
export type FleetOperationalStatus = 'OPERATIONAL' | 'DEGRADED' | 'CRITICAL' | 'UNKNOWN'

/** 拓扑节点类型 */
export type TopologyNodeType = 'cloud' | 'gateway' | 'vehicle'

/** 车辆信息 */
export interface Vehicle {
  /** 车辆主键 ID */
  id: number
  /** 车辆唯一标识 */
  vehicle_id: string
  /** 车架号 */
  vin: string
  /** 车型 */
  model: string
  /** 所属车队 */
  owner: string
  /** 关联网关 ID */
  gateway_id: string
  /** 当前固件版本 */
  current_version: string
  /** 车辆状态：ACTIVE / INACTIVE / MAINTENANCE */
  status: VehicleStatus
  /** 风险等级：LOW / MEDIUM / HIGH */
  risk_level: RiskLevel
  /** OTA 状态：PENDING / RECEIVED / INSTALLED / UP_TO_DATE */
  ota_status: OtaStatus
}

/** 网关信息 */
export interface Gateway {
  /** 网关主键 ID */
  id: number
  /** 网关唯一标识 */
  gateway_id: string
  /** 关联车辆 ID */
  vehicle_id: string
  /** 网关 IP 地址 */
  ip_address: string
  /** 在线状态：ONLINE / OFFLINE */
  online_status: OnlineStatus
  /** 信任状态：TRUSTED / UNTRUSTED */
  trust_status: TrustStatus
  /** 软件版本 */
  software_version: string
  /** 风险等级：LOW / MEDIUM / HIGH */
  risk_level: RiskLevel
  /** 最近心跳时间，ISO 8601 格式 */
  last_seen_at: string
}

/** 车队状态摘要 */
export interface FleetStatus {
  /** 车辆总数 */
  total_vehicles: number
  /** 在线车辆数 */
  online_vehicles: number
  /** 离线车辆数 */
  offline_vehicles: number
  /** 网关总数 */
  total_gateways: number
  /** 在线网关数 */
  online_gateways: number
  /** 高风险车辆数 */
  high_risk_vehicles: number
  /** 待接收 OTA 车辆数 */
  ota_pending: number
  /** 已接收 OTA 车辆数 */
  ota_received: number
  /** OTA 成功率（百分比） */
  ota_success_rate: number
  /** 车队整体运营状态 */
  status: FleetOperationalStatus
}

/** 车队实时状态（不含 status 字段） */
export interface FleetLiveStatus {
  /** 车辆总数 */
  total_vehicles: number
  /** 在线车辆数 */
  online_vehicles: number
  /** 离线车辆数 */
  offline_vehicles: number
  /** 网关总数 */
  total_gateways: number
  /** 在线网关数 */
  online_gateways: number
  /** 高风险车辆数 */
  high_risk_vehicles: number
  /** 待接收 OTA 车辆数 */
  ota_pending: number
  /** 已接收 OTA 车辆数 */
  ota_received: number
  /** OTA 成功率（百分比） */
  ota_success_rate: number
}

/** 拓扑节点 */
export interface TopologyNode {
  /** 节点 ID */
  id: string
  /** 节点类型：cloud / gateway / vehicle */
  type: TopologyNodeType
  /** 关联车辆 ID（vehicle 节点可选） */
  vehicle_id?: string
  /** 关联网关 ID（gateway 节点可选） */
  gateway_id?: string
  /** 车型（vehicle 节点可选） */
  model?: string
  /** 风险等级（gateway / vehicle 节点可选） */
  risk_level?: RiskLevel
}

/** 拓扑边 */
export interface TopologyEdge {
  /** 源节点 ID */
  source: string
  /** 目标节点 ID */
  target: string
}

/** 车队拓扑 */
export interface FleetTopology {
  /** 拓扑节点列表 */
  nodes: TopologyNode[]
  /** 拓扑边列表 */
  edges: TopologyEdge[]
}

/** OTA 分发状态 */
export interface OtaDistribution {
  /** 车辆 ID */
  vehicle_id: string
  /** 网关 ID */
  gateway_id: string
  /** 当前固件版本 */
  current_version: string
  /** 目标固件版本 */
  target_version: string
  /** OTA 状态：PENDING / RECEIVED / INSTALLED / UP_TO_DATE */
  ota_status: OtaStatus
  /** 是否已接收 */
  received: boolean
  /** 是否已安装 */
  installed: boolean
  /** 锚定状态：PARTIAL / ANCHORED / NONE */
  anchor_status: AnchorStatus
}

/** 安全事件 */
export interface SecurityEvent {
  /** 事件时间戳，ISO 8601 格式 */
  timestamp: string
  /** 车辆 ID */
  vehicle_id: string
  /** 网关 ID */
  gateway_id: string
  /** 事件类型，如 "gateway_trust_check" */
  event_type: string
  /** 事件结果，如 "PASS"、"FAIL" */
  result: string
  /** 风险等级：LOW / MEDIUM / HIGH */
  risk_level: RiskLevel
}
