import { apiClient, type V2ApiClient } from './client'
import type { LoginRequest, LoginResponse, LogoutResponse, AuthUser } from '@/contracts/auth'

type AuthApiClient = Pick<V2ApiClient, 'request'>

export function login(payload: LoginRequest, client: AuthApiClient = apiClient): Promise<LoginResponse> {
  return client.request<LoginResponse>('/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify(payload)
  }, { skipAuth: true, suppressAuthFailure: true })
}

export function currentUser(client: AuthApiClient = apiClient): Promise<AuthUser> {
  return client.request<AuthUser>('/v1/auth/me')
}

export function logout(client: AuthApiClient = apiClient): Promise<LogoutResponse> {
  return client.request<LogoutResponse>('/v1/auth/logout', { method: 'POST' }, { suppressAuthFailure: true })
}
