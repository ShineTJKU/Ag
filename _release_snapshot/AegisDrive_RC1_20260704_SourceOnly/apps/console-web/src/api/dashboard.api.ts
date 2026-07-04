/**
 * Dashboard 专用 API 层
 *
 * Dashboard 首页只调用聚合、低频、轻量接口。
 * 禁止在这里调用单车 telemetry（cockpit/state, signals 等）。
 *
 * 左侧安全业务态势使用：fleet/status, digital-key/status, v2x/candidates,
 *   evidence/status, governance/identities, governance/authorizations, chain/status
 * 右侧运行诊断使用：runtime/matrix, gateway/health, gateway/profile,
 *   evidence/status, evidence/batches, chain/status, besu/validators
 */
import { request, requestWithRetry } from './http'
import type { HealthStatus } from '@/types/api/system'
import type { RuntimeMatrix } from '@/types/api/runtime'
import type { FleetStatus, SecurityEvent } from '@/types/api/fleet'
import type { EvidenceBatch, EvidenceEvent, EvidenceStatus } from '@/types/api/evidence'
import type { ChainStatus, Block, Validator } from '@/types/api/chain'
import { getDigitalKeyStatus as getDigitalKeyStatusApi } from './digitalKey'
import { getEvidenceStatus as getEvidenceStatusApi, mapEvidenceBatch, mapEvidenceEvent } from './evidence'
import { getChainStatus as getChainStatusApi } from './chain'

/** 运行时矩阵 */
export function getRuntimeMatrix(): Promise<RuntimeMatrix> {
  return requestWithRetry<RuntimeMatrix>({ url: '/runtime/matrix', method: 'GET' })
}

/** 系统健康摘要 */
export function getSystemHealth(): Promise<HealthStatus> {
  return requestWithRetry<HealthStatus>({ url: '/system/health', method: 'GET' })
}

/** 车队状态摘要 */
export function getFleetStatus(): Promise<FleetStatus> {
  return requestWithRetry<FleetStatus>({ url: '/fleet/status', method: 'GET' })
}

/** 安全事件流（最近 N 条） */
export function getSecurityStream(limit = 20): Promise<SecurityEvent[]> {
  return request<SecurityEvent[]>({ url: '/fleet/security-stream', method: 'GET', params: { limit } })
}

/** 证据状态摘要 */
export function getEvidenceStatus(): Promise<EvidenceStatus> {
  return getEvidenceStatusApi()
}

/** 证据批次列表 */
export function getEvidenceBatches(): Promise<EvidenceBatch[]> {
  return request<unknown[]>({ url: '/evidence/batches', method: 'GET', params: { limit: 50 } })
    .then(list => Array.isArray(list) ? list.map(item => mapEvidenceBatch(item as Parameters<typeof mapEvidenceBatch>[0])) : [])
}

/** 待处理证据事件 */
export function getPendingEvidence(): Promise<EvidenceEvent[]> {
  return request<unknown[]>({ url: '/evidence/pending', method: 'GET', params: { limit: 50 } })
    .then(list => Array.isArray(list) ? list.map(item => mapEvidenceEvent(item as Parameters<typeof mapEvidenceEvent>[0])) : [])
}

/** 链状态 */
export function getChainStatus(): Promise<ChainStatus> {
  return getChainStatusApi()
}

/** 最新区块 */
export function getLatestBlock(): Promise<Block> {
  return request<Block>({ url: '/chain/block/latest', method: 'GET' })
}

/** Besu 验证者列表 */
export function getBesuValidators(): Promise<Validator[]> {
  return request<Validator[]>({ url: '/besu/validators', method: 'GET' })
}

/** 数字钥匙状态（左侧态势用） */
export function getDigitalKeyStatus(): Promise<unknown> {
  return getDigitalKeyStatusApi()
}

/** V2X 候选池（左侧态势用） */
export function getV2xCandidates(): Promise<unknown> {
  return request({ url: '/v2x/candidates', method: 'GET' })
}

/** 治理身份列表（左侧态势用） */
export function getGovernanceIdentities(): Promise<unknown[]> {
  return request<unknown[]>({ url: '/governance/identities', method: 'GET' })
}

/** 治理授权列表（左侧态势用） */
export function getGovernanceAuthorizations(): Promise<unknown[]> {
  return request<unknown[]>({ url: '/governance/authorizations', method: 'GET' })
}

/** 治理吊销记录 */
export function getGovernanceRevocations(): Promise<unknown[]> {
  return request<unknown[]>({ url: '/governance/revocations', method: 'GET' })
}

/** 治理信任视图 */
export function getTrustView(): Promise<unknown> {
  return request({ url: '/governance/trust-view', method: 'GET' })
}

/** 车队绑定列表 */
export interface GatewayBindingSummary {
  id?: number
  vehicle_id?: string
  gateway_id?: string
  bound_at?: string
}

export function getGatewayBindings(): Promise<GatewayBindingSummary[]> {
  return request<GatewayBindingSummary[]>({ url: '/fleet/gateway-bindings', method: 'GET' })
}

/**
 * Gateway 直连健康检查（通过 Vite proxy）
 *
 * 返回 { healthy, profile, healthDegraded, reachable }
 * - healthy = true: health 接口返回 ok
 * - healthy = false 但 profile 有值: 可达但降级
 * - 全部失败: 不可达
 */
export async function getGatewayHealth(): Promise<{
  healthy: boolean
  profile?: Record<string, unknown> | null
}> {
  try {
    const healthRes = await fetch('/gateway/health')
    let healthOk = false
    let healthReachable = false
    if (healthRes.ok) {
      healthReachable = true
      const h = await healthRes.json()
      healthOk = h?.status === 'ok' || h?.status === 'healthy' || h?.status === 'UP'
    }

    // 即使 health 返回非 ok，只要能连上就算可达
    if (!healthReachable) {
      // 尝试 profile 来判断是否可达
      try {
        const profileRes = await fetch('/gateway/profile')
        if (profileRes.ok) {
          const profile = await profileRes.json()
          // health 接口可能返回 degraded，但 profile 可达 → 可达但降级
          return { healthy: false, profile }
        }
      } catch { /* 两个都不可达 */ }
      return { healthy: false }
    }

    // health 可达，获取 profile
    try {
      const profileRes = await fetch('/gateway/profile')
      if (profileRes.ok) {
        const profile = await profileRes.json()
        return { healthy: healthOk, profile }
      }
    } catch { /* profile 不可达不影响 health */ }
    return { healthy: healthOk }
  } catch {
    return { healthy: false }
  }
}

/**
 * Simulator 直连健康检查（通过 Vite proxy）
 * 注意：Demo Simulator 是本地演示组件，不是云端生产核心服务
 */
export async function getSimulatorHealth(): Promise<{ healthy: boolean }> {
  try {
    const res = await fetch('/simulator/health')
    if (!res.ok) return { healthy: false }
    const h = await res.json()
    return { healthy: h?.status === 'ok' || h?.status === 'healthy' || h?.status === 'UP' }
  } catch {
    return { healthy: false }
  }
}
