import { createUnknownOverviewViewModel, loadOverviewViewModel } from './overview'

describe('overview view model', () => {
  it('keeps unsupported backend fields unknown instead of inventing values', async () => {
    const result = await loadOverviewViewModel({ get: async <T>() => ({ data: {} } as T) })
    expect(result.sourceState).toBe('CONNECTED')
    expect(result.metrics.vehicles.value).toBeNull()
    expect(result.metrics.gateways.truth.availability).toBe('UNKNOWN')
    expect(result.nodes).toEqual([])
  })

  it('binds supported counts and coordinates from authorized endpoint responses', async () => {
    const result = await loadOverviewViewModel({
      get: async <T>(path: string) => {
        if (path === '/v1/system/topology') return { data: { vehicles: { total: 12 }, gateways: { total: 4 } } } as T
        if (path === '/v1/fleet/live-status') return { data: { gateways: [{ gateway_id: 'gw-1', latitude: 35, longitude: 139, status: 'ACTIVE' }] } } as T
        if (path === '/v1/evidence/status') return { data: { integrity_rate: 99.2 } } as T
        return { data: {} } as T
      }
    })
    expect(result.metrics.vehicles.value).toBe(12)
    expect(result.metrics.gateways.value).toBe(4)
    expect(result.metrics.evidence.value).toBe(99.2)
    expect(result.nodes).toHaveLength(1)
    expect(result.nodes[0]?.kind).toBe('servers')
  })

  it('reports unavailable when every backend request fails', async () => {
    const result = await loadOverviewViewModel({ get: async () => { throw new Error('offline') } })
    expect(result.sourceState).toBe('UNAVAILABLE')
    expect(result.metrics.security.truth.availability).toBe('UNKNOWN')
    expect(createUnknownOverviewViewModel().nodes).toEqual([])
  })
})
