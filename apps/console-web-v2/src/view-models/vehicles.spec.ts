import { describe, expect, it } from 'vitest'
import { mapFleetVehicle, buildVehiclesViewModel, filterFleetVehicles } from './vehicles'
import type { VehiclePageDto } from '@/api/vehicle'

const page: VehiclePageDto = {
  items: [
    { vehicle_id: 'veh-bound', model: 'M', owner: 'fleet', binding: { gateway_id: 'gw-1', status: 'BOUND', authority: 'AUTHORITATIVE' }, summary: { status: 'ACTIVE', dk_grants: 1, v2x_candidates: 0, operations: 2 } },
    { vehicle_id: 'veh-unbound', model: '', owner: '', binding: { gateway_id: '', status: '', authority: 'UNKNOWN' }, summary: { status: 'ACTIVE', dk_grants: 0, v2x_candidates: 0, operations: 0 } }
  ],
  next_cursor: '', has_more: false, limit: 20, authority: 'AUTHORITATIVE', freshness: 'CURRENT'
}

describe('vehicle fleet view models', () => {
  it('keeps registration, binding, availability, and authority separate', () => {
    const item = mapFleetVehicle(page.items[0]!, 'CURRENT')
    expect(item.truth.registration).toBe('REGISTERED')
    expect(item.truth.binding).toBe('BOUND')
    expect(item.truth.availability).toBe('UNKNOWN')
    expect(item.truth.effectiveAuthority).toBe('UNKNOWN')
  })

  it('does not create location points when CPDL has no coordinates or region', () => {
    const model = buildVehiclesViewModel(page)
    expect(model.items.every((item) => item.location.kind === 'NOT_AVAILABLE')).toBe(true)
  })

  it('filters only the bounded page and preserves unknown state filters', () => {
    const model = buildVehiclesViewModel(page)
    expect(filterFleetVehicles(model.items, { search: 'gw-1', registration: 'ALL', binding: 'ALL', availability: 'ALL', authority: 'ALL' })).toHaveLength(1)
    expect(filterFleetVehicles(model.items, { search: '', registration: 'ALL', binding: 'UNKNOWN', availability: 'UNKNOWN', authority: 'UNKNOWN' })).toHaveLength(1)
  })
})
