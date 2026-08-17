import { describe, expect, it } from 'vitest'
import { parseSecurityEvents } from './security'

describe('security stream contract parser', () => {
  it('preserves backend severity and result', () => {
    const events = parseSecurityEvents({ data: [{ timestamp: 't', vehicle_id: 'v1', gateway_id: 'g1', event_type: 'tamper', result: 'FAILED', risk_level: 'HIGH', message: 'rejected' }] })
    expect(events[0]).toMatchObject({ event_type: 'tamper', result: 'FAILED', risk_level: 'HIGH' })
  })

  it('does not create a row from an empty malformed item', () => {
    expect(parseSecurityEvents({ data: [{}] })).toEqual([])
  })
})
