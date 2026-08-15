/**
 * FRONTEND-F1 — Console 业务服务（产品页唯一入口）
 *
 * 页面不得直接 fetch('/console/...') 或自行 try/catch + 状态推断；
 * 一律经由本服务（内部走 typed console client + 统一错误语义）。
 */
import {
  getConsoleVehicle,
  getConsoleVehicleActivity,
  getConsoleVehicles,
  type ConsoleVehiclesParams,
} from '@/api/console'
import type {
  ConsoleActivity,
  ConsolePageMeta,
  ConsoleVehicle360,
  ConsoleVehicleListItem,
} from '@/types/api/console'

export interface ConsoleVehicleListResult {
  page: ConsolePageMeta<ConsoleVehicleListItem>
  unavailable: boolean
  errorCode?: string
}

/**
 * 车辆列表（分页）。
 * UNAVAILABLE 语义：接口不可达 → unavailable=true；不得回退为全量拉取/本地 slice。
 */
export async function loadVehicleList(params: ConsoleVehiclesParams = {}): Promise<ConsoleVehicleListResult> {
  try {
    const page = await getConsoleVehicles(params)
    return { page, unavailable: false }
  } catch (err) {
    const code = err instanceof Error ? err.name : 'UNKNOWN_ERROR'
    return { page: { items: [], next_cursor: '', has_more: false, limit: 0, authority: 'UNKNOWN', freshness: 'UNKNOWN' }, unavailable: true, errorCode: code }
  }
}

export interface ConsoleVehicleDetailResult {
  vehicle: ConsoleVehicle360 | null
  unavailable: boolean
  notFound: boolean
}

export async function loadVehicle360(vehicleId: string): Promise<ConsoleVehicleDetailResult> {
  try {
    const vehicle = await getConsoleVehicle(vehicleId)
    return { vehicle, unavailable: false, notFound: false }
  } catch (err) {
    const code = err instanceof Error ? err.name : ''
    return { vehicle: null, unavailable: code === 'NETWORK_ERROR' || code === 'TIMEOUT', notFound: code === 'NOT_FOUND' || code === 'HTTP_404' }
  }
}

export interface ConsoleActivityResult {
  activity: ConsoleActivity | null
  unavailable: boolean
}

export async function loadVehicleActivity(vehicleId: string): Promise<ConsoleActivityResult> {
  try {
    const activity = await getConsoleVehicleActivity(vehicleId)
    return { activity, unavailable: false }
  } catch {
    return { activity: null, unavailable: true }
  }
}