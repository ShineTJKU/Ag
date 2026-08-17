import { computed, ref, shallowRef } from 'vue'
import { ApiError, apiClient, clearAccessToken, readAccessToken, writeAccessToken, type V2ApiClient } from '@/api/client'
import * as authApi from '@/api/auth'
import type { AuthUser, LoginRequest } from '@/contracts/auth'

export type SessionStatus = 'UNKNOWN' | 'ANONYMOUS' | 'AUTHENTICATED' | 'EXPIRED'

export function createAuthSession(client: Pick<V2ApiClient, 'request'> = apiClient) {
  const user = shallowRef<AuthUser | null>(null)
  const status = ref<SessionStatus>('UNKNOWN')
  const permissionDenied = ref(false)
  let bootstrapPromise: Promise<void> | null = null

  function hasToken(): boolean {
    return Boolean(readAccessToken())
  }

  function invalidate(): void {
    clearAccessToken()
    user.value = null
    status.value = 'EXPIRED'
    permissionDenied.value = false
  }

  function clear(): void {
    clearAccessToken()
    user.value = null
    status.value = 'ANONYMOUS'
    permissionDenied.value = false
  }

  function markPermissionDenied(): void {
    permissionDenied.value = true
  }

  function clearPermissionDenied(): void {
    permissionDenied.value = false
  }

  async function login(payload: LoginRequest): Promise<AuthUser> {
    const response = await authApi.login(payload, client)
    if (!response.access_token || response.token_type.toLowerCase() !== 'bearer' || !response.user) {
      throw new ApiError('The authentication response was incomplete.', 502, 'AUTH_RESPONSE_INVALID')
    }
    writeAccessToken(response.access_token)
    user.value = response.user
    status.value = 'AUTHENTICATED'
    permissionDenied.value = false
    return response.user
  }

  async function bootstrap(): Promise<void> {
    if (bootstrapPromise) return bootstrapPromise
    if (!hasToken()) {
      status.value = 'ANONYMOUS'
      return
    }
    status.value = 'AUTHENTICATED'
    bootstrapPromise = authApi.currentUser(client)
      .then((current) => { user.value = current })
      .catch((error: unknown) => {
        if (error instanceof ApiError && error.status === 401) invalidate()
        // A network failure does not prove that the existing backend-issued token is invalid.
        // Protected API requests remain the authority and will invalidate it on a real 401.
      })
      .finally(() => { bootstrapPromise = null })
    return bootstrapPromise
  }

  async function logout(): Promise<void> {
    try {
      if (hasToken()) await authApi.logout(client)
    } catch {
      // Local logout is still authoritative for this browser, even if revoke is unavailable.
    } finally {
      clear()
    }
  }

  return {
    user,
    status,
    permissionDenied,
    isAuthenticated: computed(() => status.value === 'AUTHENTICATED' && hasToken()),
    hasToken,
    login,
    bootstrap,
    logout,
    invalidate,
    clear,
    markPermissionDenied,
    clearPermissionDenied
  }
}

export const authSession = createAuthSession()
