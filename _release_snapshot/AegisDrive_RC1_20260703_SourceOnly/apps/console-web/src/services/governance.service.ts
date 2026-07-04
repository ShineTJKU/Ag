/**
 * AegisDrive 3D 数字孪生前端 - 治理服务
 *
 * 封装链治理相关 API 调用、实体注册/吊销、授权管理与过期统计。
 */
import * as governanceApi from '@/api/governance'
import type { GovernanceEntity, Identity, Authorization, TrustView } from '@/types/api/governance'

/**
 * 获取治理实体列表
 * @returns 治理实体列表
 */
export async function getEntities(): Promise<GovernanceEntity[]> {
  return governanceApi.getEntities()
}

/**
 * 获取身份列表
 * @returns 身份列表
 */
export async function getIdentities(): Promise<Identity[]> {
  return governanceApi.getIdentities()
}

/**
 * 获取指定实体的身份信息
 * @param entityId - 实体唯一标识
 * @returns 身份信息
 */
export async function getIdentity(entityId: string): Promise<Identity> {
  return governanceApi.getIdentity(entityId)
}

/**
 * 获取授权列表
 * @returns 授权列表
 */
export async function getAuthorizations(): Promise<Authorization[]> {
  return governanceApi.getAuthorizations()
}

/**
 * 获取即将过期的授权
 * @returns 即将过期的授权列表
 */
export async function getExpiringAuthorizations(): Promise<Authorization[]> {
  return governanceApi.getExpiringAuthorizations()
}

/**
 * 获取信任视图
 *
 * 含实体信誉分数、信任等级、风险惩罚等信息。
 * @returns 信任视图列表
 */
export async function getTrustView(): Promise<TrustView[]> {
  return governanceApi.getTrustView()
}

/**
 * 注册治理实体
 * @param data - 注册请求体（entity_id + entity_type + public_key）
 * @returns 注册后的治理实体
 */
export async function registerEntity(data: { entity_id: string; entity_type: string; public_key: string }): Promise<GovernanceEntity> {
  return governanceApi.registerEntity(data)
}

/**
 * 吊销治理实体
 * @param entityId - 实体唯一标识
 * @param reason - 吊销原因
 * @returns 更新后的治理实体
 */
export async function revokeEntity(entityId: string, reason: string): Promise<GovernanceEntity> {
  return governanceApi.revokeEntity(entityId, reason)
}

/**
 * 授权发布者
 *
 * 将参数转换为 API 所需请求体后调用授权接口。
 * @param entityId - 实体 ID
 * @param domain - 授权域，如 "ota"
 * @returns 授权信息
 */
export async function authorizePublisher(entityId: string, domain: string): Promise<Authorization> {
  return governanceApi.authorizePublisher({ entity_id: entityId, domain })
}

/**
 * 授权车辆
 *
 * 将参数转换为 API 所需请求体后调用授权接口。
 * @param entityId - 实体 ID
 * @param domain - 授权域，如 "firmware"
 * @returns 授权信息
 */
export async function authorizeVehicle(entityId: string, domain: string): Promise<Authorization> {
  return governanceApi.authorizeVehicle({ entity_id: entityId, domain })
}

/**
 * 吊销授权
 * @param grantId - 授权唯一标识
 * @param reason - 吊销原因
 * @returns 更新后的授权信息
 */
export async function revokeAuthorization(grantId: string, reason: string): Promise<Authorization> {
  return governanceApi.revokeAuthorization(grantId, reason)
}

/**
 * 即将过期授权数量
 *
 * 统计授权列表中状态为 ACTIVE 且在指定天数内即将过期的授权数量。
 * @param auths - 授权列表
 * @param days - 阈值天数，默认 7 天
 * @returns 即将过期的授权数量
 */
export function countExpiringAuthorizations(auths: Authorization[], days = 7): number {
  const now = Date.now()
  const threshold = now + days * 24 * 60 * 60 * 1000
  return auths.filter((a) => {
    if (!a.expires_at || a.status !== 'ACTIVE') return false
    return new Date(a.expires_at).getTime() < threshold
  }).length
}
