import { describe, expect, it, vi, beforeEach } from 'vitest'
import { ApiError } from '@/api/client'
import { createAuthSession } from './session'

const user = { id: 7, username: 'operator', display_name: 'Fleet Operator', email: null, phone: null, status: 'ACTIVE' as const, permissions: ['governance:read'] }

beforeEach(() => {
  localStorage.clear()
})

describe('Console V2 auth session', () => {
  it('stores only the backend-issued token after a valid login', async () => {
    const request = vi.fn().mockResolvedValue({ access_token: 'backend-issued', token_type: 'bearer', user })
    const session = createAuthSession({ request })

    await session.login({ username: 'operator', password: 'secret' })

    expect(localStorage.getItem('aegisdrive_3d_token')).toBe('backend-issued')
    expect(session.status.value).toBe('AUTHENTICATED')
    expect(session.user.value).toEqual(user)
    expect(request).toHaveBeenCalledWith('/v1/auth/login', expect.objectContaining({ method: 'POST' }), { skipAuth: true, suppressAuthFailure: true })
  })

  it('does not create a token when login is rejected', async () => {
    const request = vi.fn().mockRejectedValue(new ApiError('rejected', 401, 'UNAUTHORIZED'))
    const session = createAuthSession({ request })

    await expect(session.login({ username: 'operator', password: 'wrong' })).rejects.toBeInstanceOf(ApiError)

    expect(localStorage.getItem('aegisdrive_3d_token')).toBeNull()
    expect(session.status.value).toBe('UNKNOWN')
  })

  it('clears session material on logout even when revoke is unavailable', async () => {
    localStorage.setItem('aegisdrive_3d_token', 'backend-issued')
    const request = vi.fn().mockRejectedValue(new ApiError('unavailable', 503))
    const session = createAuthSession({ request })

    await session.logout()

    expect(localStorage.getItem('aegisdrive_3d_token')).toBeNull()
    expect(session.status.value).toBe('ANONYMOUS')
  })

  it('invalidates on an explicit 401 and keeps 403 as permission denied', () => {
    localStorage.setItem('aegisdrive_3d_token', 'backend-issued')
    const session = createAuthSession({ request: vi.fn() })

    session.markPermissionDenied()
    expect(session.permissionDenied.value).toBe(true)
    session.invalidate()
    expect(session.status.value).toBe('EXPIRED')
    expect(session.permissionDenied.value).toBe(false)
  })

  it('fixture query alone cannot establish a session', () => {
    const session = createAuthSession({ request: vi.fn() })
    expect(session.hasToken()).toBe(false)
    expect(session.isAuthenticated.value).toBe(false)
  })
})
