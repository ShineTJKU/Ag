import { describe, expect, it } from 'vitest'
import { parseVehicle360, parseVehicleActivity } from '@/api/vehicle'
import { buildVehicle360ViewModel, createUnknownVehicle360ViewModel } from './vehicle360'

function detail(overrides: Record<string, unknown> = {}) {
  return parseVehicle360({ data: { vehicle_id: 'veh-1', vehicle: { model: 'M', owner: 'fleet', status: 'ACTIVE', authority: 'AUTHORITATIVE' }, binding: { gateway_id: 'gw-1', status: 'BOUND', authority: 'AUTHORITATIVE' }, identity: { authority: 'DERIVED', availability: 'AVAILABLE', freshness: 'CURRENT', status: 'VALID', effective_authority: 'UNKNOWN' }, governance_grants: { active: 2, pending: 1, authority: 'AUTHORITATIVE' }, operations_summary: { operations: 3, evidence: 4, authority: 'AUTHORITATIVE' }, authority: 'AGGREGATED', freshness: 'LIVE', ...overrides } })
}

describe('Vehicle360 truth boundaries', () => {
  it('does not promote KERI valid into Effective Authority', () => {
    const model = buildVehicle360ViewModel(detail(), null)
    expect(model.gatewayId).toBe('gw-1')
    expect(model.identity.controlState).toBe('VALID')
    expect(model.authority.effective).toBe('UNKNOWN')
    expect(model.truth.effectiveAuthority).toBe('UNKNOWN')
  })

  it('does not promote tx hash or evidence count into ANCHORED', () => {
    const model = buildVehicle360ViewModel(detail(), null)
    expect(model.evidence.count).toBe(4)
    expect(model.evidence.anchorState).toBe('NOT_AVAILABLE')
    expect(model.evidence.txHash).toBeNull()
  })

  it('keeps simulated OTA and V2X location boundaries visible', () => {
    const model = buildVehicle360ViewModel(detail(), null)
    expect(model.ota.executionProvider).toBe('SIMULATED')
    expect(model.v2x.locationProvider).toBe('SIMULATED')
    expect(model.v2x.location).toBe('NOT_AVAILABLE')
  })

  it('maps operation activity without merging sources', () => {
    const activity = parseVehicleActivity({ data: { vehicle_id: 'veh-1', activity: [{ operation_id: 'op-1', domain: 'OTA', status: 'EXECUTED', timestamp: '2026-08-16T01:00:00Z', evidence_count: 1, authority: 'AUTHORITATIVE' }], authority: 'AUTHORITATIVE', freshness: 'LIVE' } })
    const model = buildVehicle360ViewModel(detail(), activity)
    expect(model.activity[0]).toMatchObject({ operationId: 'op-1', domain: 'OTA', evidenceCount: 1 })
  })

  it('renders a direct-load missing vehicle as not found without fake detail', () => {
    const model = createUnknownVehicle360ViewModel('missing-vehicle', 'NOT_FOUND')
    expect(model.sourceState).toBe('NOT_FOUND')
    expect(model.vehicleId).toBe('missing-vehicle')
    expect(model.truth.registration).toBe('UNKNOWN')
    expect(model.activity).toEqual([])
  })
})
