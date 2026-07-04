import { request } from './http'
import type { DeploymentStatus } from '@/types/api/runtime'

export function getDeploymentStatus(): Promise<DeploymentStatus> {
  return request<DeploymentStatus>({
    method: 'GET',
    url: '/deployment/status'
  })
}
