import { request } from './http'

export interface UserOperationAuditLog {
  id: number
  action: string
  status: string
  actor_id?: number | null
  actor_username: string
  target_type: string
  target_id: string
  reason?: string | null
  request_ip?: string | null
  request_method?: string | null
  request_path?: string | null
  created_at: string
}

export function getUserOperationAuditLogs(): Promise<UserOperationAuditLog[]> {
  return request<UserOperationAuditLog[]>({
    method: 'GET',
    url: '/audit/user-operations'
  })
}
