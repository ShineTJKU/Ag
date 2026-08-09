import { request } from './http'
import type { V2xCandidateState } from '@/types/api/runtime'

export function getV2xCandidates(): Promise<V2xCandidateState> {
  return request<V2xCandidateState>({
    method: 'GET',
    url: '/v2x/candidates'
  })
}

export function clearV2xCandidates(): Promise<{ status: 'CLEARED'; cleared_at: string }> {
  return request<{ status: 'CLEARED'; cleared_at: string }>({
    method: 'POST',
    url: '/v2x/candidates/clear'
  })
}

export interface V2XReputationEntry {
  entity_id: string
  identity_status: string | null
  trust_level: string | null
  reputation_score: number
  total_events: number
  last_event_at: string | null
}

export interface V2XReputationState {
  status: string
  entries: V2XReputationEntry[]
}

/**
 * 获取 V2X 声誉评分
 *
 * 对应后端路由 GET /api/v1/v2x/reputation
 */
export function getV2XReputation(): Promise<V2XReputationState> {
  return request<V2XReputationState>({
    method: 'GET',
    url: '/v2x/reputation'
  })
}
