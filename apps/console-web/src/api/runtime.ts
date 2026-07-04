import { request } from './http'
import type { RuntimeMatrix } from '@/types/api/runtime'

export function getRuntimeMatrix(): Promise<RuntimeMatrix> {
  return request<RuntimeMatrix>({
    method: 'GET',
    url: '/runtime/matrix'
  })
}
