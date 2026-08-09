/**
 * AegisDrive Cloud API v12.11 链治理 API
 *
 * 对应接口文档第 6 章「链治理」。
 * 涵盖治理实体、身份、授权、信任视图、审计日志等接口。
 * baseURL 已含 `/api/v1`，故路径写 `/governance/...`。
 */
import { request } from './http'
import type {
  GovernanceEntity,
  Identity,
  Authorization,
  TrustView
} from '@/types/api/governance'

/**
 * 获取治理实体列表
 *
 * - 接口：GET /governance/entities
 * - 方法：GET
 * - 权限：需登录
 * @returns 治理实体列表
 */
export function getEntities(): Promise<GovernanceEntity[]> {
  return request<GovernanceEntity[]>({
    method: 'GET',
    url: '/governance/entities'
  })
}

/**
 * 获取身份列表
 *
 * - 接口：GET /governance/identities
 * - 方法：GET
 * - 权限：需登录
 * @returns 身份列表
 */
export function getIdentities(): Promise<Identity[]> {
  return request<Identity[]>({
    method: 'GET',
    url: '/governance/identities'
  })
}

/**
 * 获取指定实体的身份信息
 *
 * - 接口：GET /governance/identities/{entityId}
 * - 方法：GET
 * - 权限：需登录
 * @param entityId - 实体唯一标识
 * @returns 身份信息
 */
export function getIdentity(entityId: string): Promise<Identity> {
  return request<Identity>({
    method: 'GET',
    url: `/governance/identities/${entityId}`
  })
}

/**
 * 获取可信节点列表
 *
 * - 接口：GET /governance/trusted-nodes
 * - 方法：GET
 * - 权限：需登录
 * @returns 可信节点列表
 */
export function getTrustedNodes(): Promise<unknown[]> {
  return request<unknown[]>({
    method: 'GET',
    url: '/governance/trusted-nodes'
  })
}

/**
 * 获取审计日志
 *
 * - 接口：GET /governance/audit
 * - 方法：GET
 * - 权限：需登录
 * @returns 审计日志列表
 */
export function getAuditLogs(): Promise<unknown[]> {
  return request<unknown[]>({
    method: 'GET',
    url: '/governance/audit'
  })
}

/**
 * 获取授权列表
 *
 * - 接口：GET /governance/authorizations
 * - 方法：GET
 * - 权限：需登录
 * @returns 授权列表
 */
export function getAuthorizations(): Promise<Authorization[]> {
  return request<Authorization[]>({
    method: 'GET',
    url: '/governance/authorizations'
  })
}

/**
 * 获取即将过期的授权
 *
 * - 接口：GET /governance/authorizations/expiring
 * - 方法：GET
 * - 权限：需登录
 * @returns 即将过期的授权列表
 */
export function getExpiringAuthorizations(): Promise<Authorization[]> {
  return request<Authorization[]>({
    method: 'GET',
    url: '/governance/authorizations/expiring'
  })
}

/**
 * 获取授权详情
 *
 * - 接口：GET /governance/authorizations/{grantId}
 * - 方法：GET
 * - 权限：需登录
 * @param grantId - 授权唯一标识
 * @returns 授权信息
 */
export function getAuthorization(grantId: string): Promise<Authorization> {
  return request<Authorization>({
    method: 'GET',
    url: `/governance/authorizations/${grantId}`
  })
}

/**
 * 获取授权吊销记录
 *
 * - 接口：GET /governance/revocations
 * - 方法：GET
 * - 权限：需登录
 * @returns 吊销记录列表
 */
export function getRevocations(): Promise<unknown[]> {
  return request<unknown[]>({
    method: 'GET',
    url: '/governance/revocations'
  })
}

/**
 * 获取信任视图
 *
 * 含实体信誉分数、信任等级、风险惩罚等信息。
 * - 接口：GET /governance/trust-view
 * - 方法：GET
 * - 权限：需登录
 * @returns 信任视图列表
 */
export function getTrustView(): Promise<TrustView[]> {
  return request<TrustView[]>({
    method: 'GET',
    url: '/governance/trust-view'
  })
}

/**
 * 注册治理实体
 *
 * - 接口：POST /governance/entities/register
 * - 方法：POST
 * - 权限：需 system:admin 权限
 * @param data - 注册请求体（entity_id + entity_type + public_key）
 * @returns 注册后的治理实体
 */
export function registerEntity(data: {
  entity_id: string
  entity_type: string
  public_key: string
}): Promise<GovernanceEntity> {
  return request<GovernanceEntity>({
    method: 'POST',
    url: '/governance/entities/register',
    data
  })
}

/**
 * 吊销治理实体
 *
 * - 接口：POST /governance/entities/{entityId}/revoke
 * - 方法：POST
 * - 权限：需 system:admin 权限
 * @param entityId - 实体唯一标识
 * @param reason - 吊销原因
 * @returns 更新后的治理实体
 */
export function revokeEntity(entityId: string, reason: string): Promise<GovernanceEntity> {
  return request<GovernanceEntity>({
    method: 'POST',
    url: `/governance/entities/${entityId}/revoke`,
    data: { reason }
  })
}

/**
 * 授权发布者
 *
 * - 接口：POST /governance/publishers/authorize
 * - 方法：POST
 * - 权限：需 system:admin 权限
 * @param data - 授权请求体（entity_id + domain）
 * @returns 授权信息
 */
export function authorizePublisher(data: {
  entity_id: string
  domain: string
}): Promise<Authorization> {
  return request<Authorization>({
    method: 'POST',
    url: '/governance/publishers/authorize',
    data
  })
}

/**
 * 授权车辆
 *
 * - 接口：POST /governance/vehicles/authorize
 * - 方法：POST
 * - 权限：需 system:admin 权限
 * @param data - 授权请求体（entity_id + domain）
 * @returns 授权信息
 */
export function authorizeVehicle(data: {
  entity_id: string
  domain: string
}): Promise<Authorization> {
  return request<Authorization>({
    method: 'POST',
    url: '/governance/vehicles/authorize',
    data
  })
}

/**
 * 吊销授权
 *
 * - 接口：POST /governance/authorizations/{grantId}/revoke
 * - 方法：POST
 * - 权限：需 system:admin 权限
 * @param grantId - 授权唯一标识
 * @param reason - 吊销原因
 * @returns 更新后的授权信息
 */
export function revokeAuthorization(grantId: string, reason: string): Promise<Authorization> {
  return request<Authorization>({
    method: 'POST',
    url: `/governance/authorizations/${grantId}/revoke`,
    data: { reason }
  })
}

export interface TrustEvent {
  event_id: string
  subject_id: string
  event_type: string
  domain: string
  score_impact: number
  reason_code: string
  detail: string | null
  evidence_id: string | null
  anchor_status: string | null
  timestamp: string
}

/**
 * 获取信任事件列表
 *
 * 对应后端路由 GET /api/v1/governance/trust-events
 */
export function getTrustEvents(params?: { limit?: number; domain?: string }): Promise<TrustEvent[]> {
  const query = new URLSearchParams()
  if (params?.limit) query.set('limit', String(params.limit))
  if (params?.domain) query.set('domain', params.domain)
  const qs = query.toString()
  return request<TrustEvent[]>({
    method: 'GET',
    url: `/governance/trust-events${qs ? `?${qs}` : ''}`
  })
}

/**
 * 获取指定主体的信任事件
 *
 * 对应后端路由 GET /api/v1/governance/trust-events/{subject_id}
 */
export function getTrustEventsBySubject(subjectId: string): Promise<TrustEvent[]> {
  return request<TrustEvent[]>({
    method: 'GET',
    url: `/governance/trust-events/${subjectId}`
  })
}
