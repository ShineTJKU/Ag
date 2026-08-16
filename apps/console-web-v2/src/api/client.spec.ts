import { describe, expect, it, vi } from 'vitest'
import { V2ApiClient } from './client'

describe('V2ApiClient', () => {
  it('binds the browser fetch receiver when no custom fetcher is supplied', async () => {
    const response = new Response(JSON.stringify({ ok: true }), { status: 200, headers: { 'content-type': 'application/json' } })
    const nativeFetch = globalThis.fetch
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementationOnce(function (this: typeof globalThis, input: RequestInfo | URL, init?: RequestInit) {
      expect(this).toBe(globalThis)
      expect(input).toBe('/api/health')
      expect(init?.credentials).toBe('include')
      return Promise.resolve(response)
    })

    try {
      const client = new V2ApiClient()
      await expect(client.get('/health')).resolves.toEqual({ ok: true })
    } finally {
      fetchSpy.mockRestore()
      globalThis.fetch = nativeFetch
    }
  })

  it('forwards the accepted bearer token from the shared console session', async () => {
    localStorage.setItem('aegisdrive_3d_token', 'test-token')
    const response = new Response(JSON.stringify({ ok: true }), { status: 200, headers: { 'content-type': 'application/json' } })
    const fetcher = vi.fn().mockResolvedValue(response)

    try {
      await new V2ApiClient({ fetcher }).get('/health')
      expect(fetcher).toHaveBeenCalledWith('/api/health', expect.objectContaining({ headers: expect.objectContaining({ Authorization: 'Bearer test-token' }) }))
    } finally {
      localStorage.removeItem('aegisdrive_3d_token')
    }
  })
})
