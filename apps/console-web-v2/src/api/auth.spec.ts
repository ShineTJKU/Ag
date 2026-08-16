import { describe, expect, it, vi } from 'vitest'
import { V2ApiClient } from './client'
import { login, logout, currentUser } from './auth'

const user = { id: 7, username: 'operator', display_name: 'Fleet Operator', email: null, phone: null, status: 'ACTIVE' as const, permissions: ['governance:read'] }

function response(body: unknown, status = 200) {
  return new Response(JSON.stringify({ success: status < 400, data: body }), { status, headers: { 'content-type': 'application/json' } })
}

describe('Console V2 auth API contract', () => {
  it('binds the accepted login endpoint and does not send a stale token', async () => {
    localStorage.setItem('aegisdrive_3d_token', 'old-session')
    const fetcher = vi.fn().mockResolvedValue(response({ access_token: 'backend-issued', token_type: 'bearer', user }))
    try {
      const client = new V2ApiClient({ fetcher })
      await expect(login({ username: 'operator', password: 'secret' }, client)).resolves.toMatchObject({ access_token: 'backend-issued' })
      expect(fetcher).toHaveBeenCalledWith('/api/v1/auth/login', expect.objectContaining({ method: 'POST', headers: expect.not.objectContaining({ Authorization: expect.any(String) }) }))
      expect(JSON.parse(fetcher.mock.calls[0][1].body as string)).toEqual({ username: 'operator', password: 'secret' })
    } finally {
      localStorage.removeItem('aegisdrive_3d_token')
    }
  })

  it('unwraps the backend envelope for current user and logout', async () => {
    const fetcher = vi.fn()
      .mockResolvedValueOnce(response(user))
      .mockResolvedValueOnce(response({ message: 'logged out', revoked: true }))
    const client = new V2ApiClient({ fetcher })
    localStorage.setItem('aegisdrive_3d_token', 'backend-issued')
    try {
      await expect(currentUser(client)).resolves.toEqual(user)
      await expect(logout(client)).resolves.toEqual({ message: 'logged out', revoked: true })
      expect(fetcher.mock.calls[0][0]).toBe('/api/v1/auth/me')
      expect(fetcher.mock.calls[1][0]).toBe('/api/v1/auth/logout')
    } finally {
      localStorage.removeItem('aegisdrive_3d_token')
    }
  })
})
