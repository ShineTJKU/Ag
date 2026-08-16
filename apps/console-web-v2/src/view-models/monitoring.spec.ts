import { describe, expect, it } from 'vitest'
import { buildMonitoringViewModel, statusTone } from './monitoring'

describe('monitoring truth view model', () => {
  it('counts healthy and failed probes from returned statuses only', () => {
    const model = buildMonitoringViewModel({ runtime: { status: 'PARTIAL', generated_at: 't', services: [{ name: 'a', kind: 'http', status: 'PASS', critical: false, latency_ms: 10, error: '', last_checked_at: 't', stale: false, source: 'live' }, { name: 'b', kind: 'http', status: 'ERROR', critical: true, latency_ms: 40, error: 'down', last_checked_at: 't', stale: false, source: 'live' }] }, fleet: { total_vehicles: 4, online_vehicles: 2, offline_vehicles: 2, total_gateways: 1, online_gateways: 1, high_risk_vehicles: 0, ota_pending: 0, ota_received: 0, ota_success_rate: 0, status: 'DEGRADED' }, topology: { nodes: [], edges: [] } })
    expect(model.metrics.healthy).toBe(1)
    expect(model.metrics.failed).toBe(1)
    expect(statusTone('UNKNOWN')).toBe('unknown')
  })
})
