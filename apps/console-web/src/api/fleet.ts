/**
 * AegisDrive Cloud API v12.11 车队管理 API
 *
 * 对应接口文档第 4 章「车队管理」。
 * 涵盖车辆、网关、车队状态摘要、拓扑、OTA 分发、安全事件流等接口。
 * baseURL 已含 `/api/v1`，故路径写 `/fleet/...`。
 */
import { request, requestWithRetry } from './http'
import type {
  Vehicle,
  Gateway,
  FleetStatus,
  FleetTopology,
  FleetLiveStatus,
  OtaDistribution,
  SecurityEvent
} from '@/types/api/fleet'

/**
 * 将后端车辆响应映射为前端 Vehicle 类型（处理 nullable 字段）
 */
/**
 * SEMANTIC-CONTROL-R1: 缺失状态绝不回退 ACTIVE/LOW/IDLE —— 必须显式 UNKNOWN。
 * （此前的 `?? 'ACTIVE'` / `?? 'LOW'` 会把"无数据"伪装成"正常"。）
 */
function mapVehicle(raw: Record<string, unknown>): Vehicle {
  return {
    id: Number(raw.id) || 0,
    vehicle_id: String(raw.vehicle_id ?? ''),
    vin: String(raw.vin ?? ''),
    model: String(raw.model ?? ''),
    owner: String(raw.owner ?? ''),
    gateway_id: String(raw.gateway_id ?? ''),
    current_version: String(raw.current_version ?? ''),
    status: (typeof raw.status === 'string' && raw.status !== '' ? raw.status : 'UNKNOWN') as Vehicle['status'],
    risk_level: (typeof raw.risk_level === 'string' && raw.risk_level !== '' ? raw.risk_level : 'UNKNOWN') as Vehicle['risk_level'],
    ota_status: (typeof raw.ota_status === 'string' && raw.ota_status !== '' ? raw.ota_status : 'UNKNOWN') as Vehicle['ota_status'],
  }
}

/**
 * 将后端网关响应映射为前端 Gateway 类型（处理 nullable 字段）
 */
function mapGateway(raw: Record<string, unknown>): Gateway {
  return {
    id: Number(raw.id) || 0,
    gateway_id: String(raw.gateway_id ?? ''),
    vehicle_id: String(raw.vehicle_id ?? ''),
    ip_address: String(raw.ip_address ?? ''),
    online_status: String(raw.online_status ?? 'OFFLINE') as Gateway['online_status'],
    trust_status: String(raw.trust_status ?? 'UNTRUSTED') as Gateway['trust_status'],
    software_version: String(raw.software_version ?? ''),
    risk_level: String(raw.risk_level ?? 'LOW') as Gateway['risk_level'],
    last_seen_at: String(raw.last_seen_at ?? raw.last_heartbeat_at ?? ''),
  }
}

/**
 * 获取车辆列表
 *
 * - 接口：GET /fleet/vehicles
 * - 方法：GET
 * - 权限：需登录
 * @returns 车辆列表
 */
export function getVehicles(): Promise<Vehicle[]> {
  return request<Record<string, unknown>[]>({
    method: 'GET',
    url: '/fleet/vehicles'
  }).then(list => list.map(mapVehicle))
}

/**
 * 获取网关列表
 *
 * - 接口：GET /fleet/gateways
 * - 方法：GET
 * - 权限：需登录
 * @returns 网关列表
 */
export function getGateways(): Promise<Gateway[]> {
  return request<Record<string, unknown>[]>({
    method: 'GET',
    url: '/fleet/gateways'
  }).then(list => list.map(mapGateway))
}

/**
 * 获取车队状态摘要
 *
 * 含车辆/网关在线统计、OTA 进度、运营状态等汇总指标，常用于大屏轮询。
 * - 接口：GET /fleet/status
 * - 方法：GET
 * - 权限：需登录
 * @returns 车队状态摘要
 */
export function getFleetStatus(): Promise<FleetStatus> {
  return requestWithRetry<FleetStatus>({
    method: 'GET',
    url: '/fleet/status'
  })
}

/**
 * 获取车队拓扑（云 - 网关 - 车辆）
 *
 * - 接口：GET /fleet/topology
 * - 方法：GET
 * - 权限：需登录
 * @returns 车队拓扑（节点 + 边）
 */
export function getFleetTopology(): Promise<FleetTopology> {
  return request<FleetTopology>({
    method: 'GET',
    url: '/fleet/topology'
  })
}

/**
 * 获取车队实时状态
 *
 * 与 getFleetStatus 类似但不含运营状态字段，用于高频轮询。
 * - 接口：GET /fleet/live-status
 * - 方法：GET
 * - 权限：需登录
 * @returns 车队实时状态
 */
export function getLiveStatus(): Promise<FleetLiveStatus> {
  return requestWithRetry<FleetLiveStatus>({
    method: 'GET',
    url: '/fleet/live-status'
  })
}

/**
 * 获取 OTA 分发状态列表
 *
 * - 接口：GET /fleet/ota-distribution
 * - 方法：GET
 * - 权限：需登录
 * @returns OTA 分发状态列表
 */
export function getOtaDistribution(): Promise<OtaDistribution[]> {
  return request<OtaDistribution[]>({
    method: 'GET',
    url: '/fleet/ota-distribution'
  })
}

/**
 * 获取安全事件流
 *
 * 网关信任校验等安全事件，按时间倒序返回。
 * - 接口：GET /fleet/security-stream
 * - 方法：GET
 * - 权限：需登录
 * @returns 安全事件列表
 */
export function getSecurityStream(): Promise<SecurityEvent[]> {
  return request<SecurityEvent[]>({
    method: 'GET',
    url: '/fleet/security-stream'
  })
}
