import { request } from './http'
import type { TestRunsResponse } from '@/types/api/runtime'

export function getTestRuns(): Promise<TestRunsResponse> {
  return request<TestRunsResponse>({
    method: 'GET',
    url: '/reports/runs'
  })
}

export function getLatestReports(): Promise<unknown> {
  return request<unknown>({
    method: 'GET',
    url: '/reports/latest'
  })
}
