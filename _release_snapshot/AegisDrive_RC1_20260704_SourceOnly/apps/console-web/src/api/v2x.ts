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
