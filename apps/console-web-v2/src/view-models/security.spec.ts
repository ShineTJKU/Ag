import { describe, expect, it } from 'vitest'
import { buildSecurityViewModel, securityTone } from './security'

describe('security truth view model', () => {
  it('counts only observed high and failed events', () => {
    const model = buildSecurityViewModel([{ timestamp: 't', vehicle_id: 'v1', gateway_id: 'g1', event_type: 'tamper', result: 'FAILED', risk_level: 'HIGH', message: 'rejected' }, { timestamp: 't2', vehicle_id: 'v2', gateway_id: 'g2', event_type: 'check', result: 'PASS', risk_level: 'LOW', message: 'ok' }])
    expect(model.metrics.high).toBe(1)
    expect(model.metrics.failed).toBe(1)
    expect(model.metrics.vehicles).toBe(2)
    expect(securityTone('UNKNOWN')).toBe('unknown')
  })
})
