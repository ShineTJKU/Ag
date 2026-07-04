/**
 * AegisDrive Cloud API - 数字钥匙 / OTA Key Grant API
 *
 * 包含数字钥匙状态查询、Key Grant 吊销、绑定管理等接口。
 * baseURL 已含 /api/v1，路径写 /digital-key/... 或 /ota/...
 */
import { request } from './http'
import type { DigitalKeyState } from '@/types/api/runtime'

/** 获取数字钥匙全量状态（grants / bindings / revocations / summary） */
export function getDigitalKeyStatus(): Promise<DigitalKeyState> {
  return request<DigitalKeyState>({
    method: 'GET',
    url: '/digital-key/status'
  })
}

/** 吊销 OTA Access Grant（标记指定 release_id 下的 grant 为 revoked） */
export function revokeRelease(releaseId: string): Promise<{ revoked: boolean }> {
  return request<{ revoked: boolean }>({
    method: 'POST',
    url: `/ota/releases/${releaseId}/revoke`
  })
}

/** 吊销治理授权（Governance Authorization），传 grantId */
export function revokeAuthorization(grantId: string): Promise<{ revoked: boolean }> {
  return request<{ revoked: boolean }>({
    method: 'POST',
    url: `/governance/authorizations/${grantId}/revoke`
  })
}

/** 查询治理授权列表（含 key_grant 类型） */
export function listAuthorizations(params?: { page?: number; limit?: number }): Promise<{
  items: Record<string, unknown>[]
  total: number
}> {
  const query = new URLSearchParams()
  if (params?.page) query.set('page', String(params.page))
  if (params?.limit) query.set('limit', String(params.limit))
  const qs = query.toString()
  return request<{ items: Record<string, unknown>[]; total: number }>({
    method: 'GET',
    url: `/governance/authorizations${qs ? `?${qs}` : ''}`
  })
}

/** 查询即将过期的授权 */
export function listExpiringAuthorizations(): Promise<{
  items: Record<string, unknown>[]
  total: number
}> {
  return request<{ items: Record<string, unknown>[]; total: number }>({
    method: 'GET',
    url: '/governance/authorizations/expiring'
  })
}

/** 查询吊销记录列表 */
export function listRevocations(): Promise<Record<string, unknown>[]> {
  return request<Record<string, unknown>[]>({
    method: 'GET',
    url: '/governance/revocations'
  })
}
