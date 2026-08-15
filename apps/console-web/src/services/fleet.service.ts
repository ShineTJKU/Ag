/**
 * AegisDrive 3D 数字孪生前端 - 车队服务
 *
 * 封装车队管理相关 API 调用、聚合查询与本地检索逻辑。
 */
import * as fleetApi from '@/api/fleet'
import type {
  Vehicle,
  Gateway,
  FleetStatus,
  FleetTopology,
  OtaDistribution,
  SecurityEvent
} from '@/types/api/fleet'

/**
 * 获取车辆列表（FRONTEND-F1：数据源 = CPDL /console/vehicles 分页第一页）。
 *
 * - 禁止 get-all + 本地 slice：只取 backend cursor 分页的第一页（默认 100）。
 * - /console 不可达时：如实返回空列表 + 标记（由调用方展示 UNAVAILABLE），
 *   不回退到 domain 全量接口掩盖不可用。
 * - 每行状态缺失时已由 mapVehicle 归一为 UNKNOWN（绝不 ACTIVE/LOW 默认）。
 */
export async function getVehicles(): Promise<Vehicle[]> {
  const { loadVehicleList } = await import('./console.service')
  const result = await loadVehicleList({ limit: 100 })
  if (result.unavailable) {
    // UNAVAILABLE 必须如实传递（绝不静默回退全量 domain 接口）
    const err = new Error('CONSOLE_UNAVAILABLE') as Error & { code?: string }
    err.code = 'CONSOLE_UNAVAILABLE'
    throw err
  }
  return result.page.items.map((item) => ({
    id: 0,
    vehicle_id: item.vehicle_id,
    vin: item.vehicle_id,
    model: item.model,
    owner: item.owner,
    gateway_id: item.binding?.gateway_id ?? '',
    current_version: '',
    status: (item.summary?.status || 'UNKNOWN') as Vehicle['status'],
    risk_level: 'UNKNOWN' as Vehicle['risk_level'],
    ota_status: 'UNKNOWN' as Vehicle['ota_status'],
  }))
}

/**
 * 获取网关列表
 * @returns 网关列表
 */
export async function getGateways(): Promise<Gateway[]> {
  return fleetApi.getGateways()
}

/**
 * 获取车队状态摘要
 *
 * 含车辆/网关在线统计、OTA 进度、运营状态等汇总指标。
 * @returns 车队状态摘要
 */
export async function getFleetStatus(): Promise<FleetStatus> {
  return fleetApi.getFleetStatus()
}

/**
 * 获取车队拓扑
 *
 * 返回云 - 网关 - 车辆的节点与边信息，用于 3D 拓扑渲染。
 * @returns 车队拓扑（节点 + 边）
 */
export async function getFleetTopology(): Promise<FleetTopology> {
  return fleetApi.getFleetTopology()
}

/**
 * 获取实时状态（轮询用）
 *
 * 与 getFleetStatus 类似但不含运营状态字段，适用于高频轮询场景。
 * @returns 车队实时状态
 */
export async function getLiveStatus(): Promise<FleetStatus> {
  return fleetApi.getLiveStatus() as unknown as FleetStatus
}

/**
 * 获取 OTA 分发矩阵
 * @returns OTA 分发状态列表
 */
export async function getOtaDistribution(): Promise<OtaDistribution[]> {
  return fleetApi.getOtaDistribution()
}

/**
 * 获取安全事件流
 *
 * 网关信任校验等安全事件，按时间倒序返回。
 * @returns 安全事件列表
 */
export async function getSecurityStream(): Promise<SecurityEvent[]> {
  return fleetApi.getSecurityStream()
}

/**
 * 聚合查询：一次获取车辆 + 网关 + 状态（用于初始化）
 *
 * 并行调用三个接口，减少首屏串行等待时间。
 * @returns 车辆列表、网关列表与车队状态
 */
export async function getFleetOverview(): Promise<{
  vehicles: Vehicle[]
  gateways: Gateway[]
  status: FleetStatus
  partial: boolean
  errors: string[]
}> {
  const [vehiclesResult, gatewaysResult, statusResult] = await Promise.allSettled([
    getVehicles(),
    fleetApi.getGateways(),
    fleetApi.getFleetStatus()
  ])
  const vehicles = vehiclesResult.status === 'fulfilled' ? vehiclesResult.value : [] as Vehicle[]
  const gateways = gatewaysResult.status === 'fulfilled' ? gatewaysResult.value : [] as Gateway[]
  const errors = [vehiclesResult, gatewaysResult, statusResult]
    .filter((result): result is PromiseRejectedResult => result.status === 'rejected')
    .map((result) => result.reason instanceof Error ? result.reason.message : String(result.reason))
  const partial = errors.length > 0

  const derivedStatus: FleetStatus = {
    total_vehicles: vehicles.length,
    online_vehicles: vehicles.filter((vehicle) => vehicle.status === 'ACTIVE').length,
    offline_vehicles: Math.max(0, vehicles.length - vehicles.filter((vehicle) => vehicle.status === 'ACTIVE').length),
    total_gateways: gateways.length,
    online_gateways: gateways.filter((gateway) => gateway.online_status === 'ONLINE').length,
    high_risk_vehicles: vehicles.filter((vehicle) => vehicle.risk_level === 'HIGH').length,
    ota_pending: vehicles.filter((vehicle) => vehicle.ota_status === 'PENDING').length,
    ota_received: vehicles.filter((vehicle) => vehicle.ota_status === 'RECEIVED').length,
    ota_success_rate: vehicles.length > 0
      ? Math.round((vehicles.filter((vehicle) => vehicle.ota_status === 'INSTALLED' || vehicle.ota_status === 'UP_TO_DATE').length / vehicles.length) * 100)
      : 0,
    status: partial ? 'UNKNOWN' : 'DEGRADED'
  }

  const status = statusResult.status === 'fulfilled'
    ? (partial ? { ...statusResult.value, status: 'UNKNOWN' as const } : statusResult.value)
    : derivedStatus

  return { vehicles, gateways, status, partial, errors }
}

/**
 * 根据 VIN 获取车辆详情
 *
 * 在已加载的车辆列表中按车架号本地检索。
 * @param vehicles - 车辆列表
 * @param vin - 车架号
 * @returns 匹配的车辆，未找到时返回 undefined
 */
export function getVehicleByVin(vehicles: Vehicle[], vin: string): Vehicle | undefined {
  return vehicles.find((v) => v.vin === vin)
}

/**
 * 根据车辆 ID 获取关联网关
 *
 * 在已加载的网关列表中按车辆 ID 本地检索。
 * @param gateways - 网关列表
 * @param vehicleId - 车辆 ID
 * @returns 匹配的网关，未找到时返回 undefined
 */
export function getGatewayByVehicleId(gateways: Gateway[], vehicleId: string): Gateway | undefined {
  return gateways.find((g) => g.vehicle_id === vehicleId)
}
