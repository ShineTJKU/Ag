import { describe, expect, it } from 'vitest'
import { parseVehicle360, parseVehicleActivity, parseVehiclePage } from './vehicle'

describe('CPDL vehicle contract parsing', () => {
  it('parses bounded fleet pages and preserves backend freshness', () => {
    const page = parseVehiclePage({ data: { items: [{ vehicle_id: 'veh-1', model: 'M', owner: 'ops', binding: { gateway_id: 'gw-1', status: 'BOUND', authority: 'AUTHORITATIVE' }, summary: { status: 'ACTIVE', dk_grants: 2, v2x_candidates: 3, operations: 4 } }], next_cursor: 'veh-1', has_more: true, limit: 1, authority: 'AUTHORITATIVE', freshness: 'LIVE' } })
    expect(page.items[0]).toMatchObject({ vehicle_id: 'veh-1', binding: { gateway_id: 'gw-1', status: 'BOUND' } })
    expect(page.freshness).toBe('CURRENT')
    expect(page.has_more).toBe(true)
  })

  it('normalizes missing blocks without inventing positive state', () => {
    const detail = parseVehicle360({ data: { vehicle_id: 'veh-unknown', vehicle: {}, binding: {}, identity: {}, governance_grants: {}, operations_summary: {}, freshness: 'STALE' } })
    expect(detail.binding.gateway_id).toBe('')
    expect(detail.identity.authority).toBe('UNKNOWN')
    expect(detail.freshness).toBe('STALE')
    expect(detail.operations_summary.evidence).toBe(0)
  })

  it('keeps activity operation_id as the mainline', () => {
    const activity = parseVehicleActivity({ data: { vehicle_id: 'veh-1', mainline: 'operation_id', authority: 'AUTHORITATIVE', freshness: 'LIVE', activity: [{ operation_id: 'op-1', domain: 'OTA', status: 'EXECUTED', timestamp: '2026-08-16T01:00:00Z', evidence_count: 1, authority: 'AUTHORITATIVE' }] } })
    expect(activity.mainline).toBe('operation_id')
    expect(activity.activity[0]?.operation_id).toBe('op-1')
  })
})
