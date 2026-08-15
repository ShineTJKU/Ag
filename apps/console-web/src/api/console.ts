/**
 * FRONTEND-F1 — /console/* typed Console Data Client
 */
import axios, { type AxiosInstance, type AxiosRequestConfig, type InternalAxiosRequestConfig } from 'axios'
import { ApiError } from './http'
import type { ApiResponse } from '@/types/api/common'
import { API_CONFIG } from '@/config/app.config'
import { useApiErrorLogStore, type ApiErrorCategory } from '@/stores/apiErrorLog.store'
import { parseAuthority, parseFreshness } from '@/types/semantic/control'
import type {
  ConsoleActivity,
  ConsoleActivityItem,
  ConsolePageMeta,
  ConsoleVehicle360,
  ConsoleVehicleListItem,
} from '@/types/api/console'

export interface ConsoleVehiclesParams { limit?: number; cursor?: string }

const http: AxiosInstance = axios.create({ baseURL: '', timeout: API_CONFIG.timeout, withCredentials: API_CONFIG.withCredentials })

http.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const token = localStorage.getItem('aegisdrive_3d_token')
  if (token && config.headers) config.headers.Authorization = 'Bearer ' + token
  return config
}, (error) => Promise.reject(error))

http.interceptors.response.use((response) => {
  const apiResp = response.data as ApiResponse
  const success = typeof apiResp?.success === 'boolean' ? apiResp.success : typeof apiResp?.ok === 'boolean' ? apiResp.ok : undefined
  if (typeof apiResp !== 'object' || apiResp === null || typeof success !== 'boolean') {
    return Promise.reject(new ApiError('SCHEMA_MISMATCH', '响应体不符合 ApiResponse 结构', undefined, undefined, response.status, response.config.url))
  }
  if (!success) return Promise.reject(new ApiError(apiResp.code, apiResp.message, apiResp.details, apiResp.request_id, response.status, response.config.url))
  return apiResp.data as any // 解包 data（与 http.ts 一致）
}, (error) => {
  if (error.response) {
    const status = error.response.status
    const apiResp = error.response.data as ApiResponse | undefined
    const category: ApiErrorCategory = status === 502 || status === 503 || status === 504 ? 'PROXY_ERROR' : status >= 500 ? 'HTTP_5XX' : 'HTTP_4XX'
    try {
      useApiErrorLogStore().capture({ category, code: apiResp?.code || 'HTTP_' + status, message: apiResp?.message || error.message, path: error.config?.url || 'UNKNOWN_PATH', method: (error.config?.method || 'GET').toUpperCase(), status, requestId: apiResp?.request_id, page: window.location.pathname })
    } catch { /* ignore */ }
    if (status === 401 && window.location.pathname !== '/login') {
      localStorage.removeItem('aegisdrive_3d_token')
      window.location.replace('/login')
    }
    return Promise.reject(new ApiError(apiResp?.code || 'HTTP_' + status, apiResp?.message || error.message, apiResp?.details, apiResp?.request_id, status, error.config?.url))
  }
  if (error.code === 'ECONNABORTED') return Promise.reject(new ApiError('TIMEOUT', '请求超时', undefined, undefined, undefined, error.config?.url))
  return Promise.reject(new ApiError('NETWORK_ERROR', error.message, undefined, undefined, undefined, error.config?.url))
})

async function consoleRequest<T>(config: AxiosRequestConfig): Promise<T> { return http.request<unknown, T>(config) }

/** 分页安全解析（导出供 contract 测试） */
export function parsePage<T>(raw: unknown): ConsolePageMeta<T> {
  const data = (raw ?? {}) as Record<string, unknown>
  const items = Array.isArray(data.items) ? data.items as T[] : []
  return { items, next_cursor: typeof data.next_cursor === 'string' ? data.next_cursor : '', has_more: data.has_more === true, limit: typeof data.limit === 'number' ? data.limit : 0, authority: parseAuthority(data.authority), freshness: parseFreshness(data.freshness) }
}

export function parseVehicleListItem(raw: unknown): ConsoleVehicleListItem {
  const it = (raw ?? {}) as Record<string, unknown>
  const binding = (it.binding ?? {}) as Record<string, unknown>
  const summary = (it.summary ?? {}) as Record<string, unknown>
  return {
    vehicle_id: typeof it.vehicle_id === 'string' ? it.vehicle_id : '',
    model: typeof it.model === 'string' ? it.model : '',
    owner: typeof it.owner === 'string' ? it.owner : '',
    binding: { gateway_id: typeof binding.gateway_id === 'string' ? binding.gateway_id : '', status: typeof binding.status === 'string' ? binding.status : '', authority: parseAuthority(binding.authority), source: typeof binding.source === 'string' ? binding.source : undefined },
    summary: { status: typeof summary.status === 'string' ? summary.status : '', dk_grants: typeof summary.dk_grants === 'number' ? summary.dk_grants : 0, v2x_candidates: typeof summary.v2x_candidates === 'number' ? summary.v2x_candidates : 0, operations: typeof summary.operations === 'number' ? summary.operations : 0 },
  }
}

/** Vehicle360 原始响应解析（导出供 contract 测试）；identity 无映射时 authority=UNKNOWN */
export function parseVehicle360FromRaw(raw: unknown): ConsoleVehicle360 {
  const d = (raw ?? {}) as Record<string, unknown>
  const vehicle = (d.vehicle ?? {}) as Record<string, unknown>
  const binding = (d.binding ?? {}) as Record<string, unknown>
  const identity = (d.identity ?? {}) as Record<string, unknown>
  const grants = (d.governance_grants ?? {}) as Record<string, unknown>
  const ops = (d.operations_summary ?? {}) as Record<string, unknown>
  return {
    vehicle_id: typeof d.vehicle_id === 'string' ? d.vehicle_id : '',
    vehicle: { model: typeof vehicle.model === 'string' ? vehicle.model : '', owner: typeof vehicle.owner === 'string' ? vehicle.owner : '', status: typeof vehicle.status === 'string' ? vehicle.status : '', authority: parseAuthority(vehicle.authority), source: typeof vehicle.source === 'string' ? vehicle.source : undefined },
    binding: { gateway_id: typeof binding.gateway_id === 'string' ? binding.gateway_id : '', status: typeof binding.status === 'string' ? binding.status : '', block_number: typeof binding.block_number === 'number' ? binding.block_number : undefined, authority: parseAuthority(binding.authority) },
    identity: { authority: parseAuthority(identity.authority), availability: identity.availability === 'AVAILABLE' ? 'AVAILABLE' : identity.availability === 'UNAVAILABLE' ? 'UNAVAILABLE' : 'UNKNOWN', source: typeof identity.source === 'string' ? identity.source : undefined, sequence: typeof identity.sequence === 'number' ? identity.sequence : undefined, event_digest: typeof identity.event_digest === 'string' ? identity.event_digest : undefined, status: typeof identity.status === 'string' ? identity.status : undefined },
    governance_grants: { active: typeof grants.active === 'number' ? grants.active : 0, pending: typeof grants.pending === 'number' ? grants.pending : 0, authority: parseAuthority(grants.authority), source: typeof grants.source === 'string' ? grants.source : undefined },
    operations_summary: { operations: typeof ops.operations === 'number' ? ops.operations : 0, evidence: typeof ops.evidence === 'number' ? ops.evidence : 0, authority: parseAuthority(ops.authority), source: typeof ops.source === 'string' ? ops.source : undefined },
    authority: parseAuthority(d.authority),
    freshness: parseFreshness(d.freshness),
  }
}

/** Activity 原始响应解析（导出供 contract 测试）；主轴必须是 operation_id */
export function parseActivityFromRaw(raw: unknown): ConsoleActivity {
  const d = (raw ?? {}) as Record<string, unknown>
  const list = Array.isArray(d.activity) ? d.activity : []
  const items: ConsoleActivityItem[] = list.map((itRaw) => {
    const it = (itRaw ?? {}) as Record<string, unknown>
    return { operation_id: typeof it.operation_id === 'string' ? it.operation_id : '', domain: typeof it.domain === 'string' ? it.domain : '', status: typeof it.status === 'string' ? it.status : '', timestamp: typeof it.timestamp === 'string' ? it.timestamp : '', evidence_count: typeof it.evidence_count === 'number' ? it.evidence_count : 0, authority: parseAuthority(it.authority) }
  })
  return { vehicle_id: typeof d.vehicle_id === 'string' ? d.vehicle_id : '', activity: items, mainline: typeof d.mainline === 'string' ? d.mainline : 'operation_id', authority: parseAuthority(d.authority), freshness: parseFreshness(d.freshness) }
}

export async function getConsoleVehicles(params: ConsoleVehiclesParams = {}): Promise<ConsolePageMeta<ConsoleVehicleListItem>> {
  const raw = await consoleRequest<unknown>({ method: 'GET', url: '/console/vehicles', params: { ...(params.limit ? { limit: params.limit } : {}), ...(params.cursor ? { cursor: params.cursor } : {}) } })
  const page = parsePage<ConsoleVehicleListItem>(raw)
  page.items = page.items.map(parseVehicleListItem)
  return page
}

export async function getConsoleVehicle(vehicleId: string): Promise<ConsoleVehicle360> {
  const raw = await consoleRequest<unknown>({ method: 'GET', url: '/console/vehicles/' + encodeURIComponent(vehicleId) })
  return parseVehicle360FromRaw(raw)
}

export async function getConsoleVehicleActivity(vehicleId: string): Promise<ConsoleActivity> {
  const raw = await consoleRequest<unknown>({ method: 'GET', url: '/console/vehicles/' + encodeURIComponent(vehicleId) + '/activity' })
  return parseActivityFromRaw(raw)
}

/** LOCAL_TEST_ONLY — 测试钩子（生产禁止使用） */
export const _consoleHttp = http