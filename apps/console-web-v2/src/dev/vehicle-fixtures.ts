import { parseVehicle360, parseVehicleActivity, parseVehiclePage } from '@/api/vehicle'
import { buildVehicle360ViewModel } from '@/view-models/vehicle360'
import { buildVehiclesViewModel } from '@/view-models/vehicles'

/**
 * Explicit browser QA fixture only. It is never selected automatically and
 * callers must gate it behind import.meta.env.DEV + ?fixture=1.
 */
export function createVehicleQaFixture() {
  const page = parseVehiclePage({ data: { items: [
    { vehicle_id: 'veh-m2-bound', model: 'Aegis-XT Pro', owner: 'Fleet Operations', binding: { gateway_id: 'gw-ap-01', status: 'BOUND', authority: 'AUTHORITATIVE' }, summary: { status: 'ACTIVE', dk_grants: 2, v2x_candidates: 1, operations: 4 } },
    { vehicle_id: 'veh-m2-unbound', model: 'Aegis-M Patrol', owner: 'Security Fleet', binding: { gateway_id: '', status: '', authority: 'UNKNOWN' }, summary: { status: 'ACTIVE', dk_grants: 0, v2x_candidates: 0, operations: 0 } },
    { vehicle_id: 'veh-m2-pending', model: 'Aegis-T Mini', owner: 'Regional Fleet', binding: { gateway_id: 'gw-eu-07', status: 'BOUND', authority: 'AUTHORITATIVE' }, summary: { status: 'PENDING', dk_grants: 1, v2x_candidates: 0, operations: 1 } }
  ], next_cursor: '', has_more: false, limit: 20, authority: 'AUTHORITATIVE', freshness: 'LIVE' } })
  const detail = parseVehicle360({ data: { vehicle_id: 'veh-m2-bound', vehicle: { model: 'Aegis-XT Pro', owner: 'Fleet Operations', status: 'ACTIVE', authority: 'AUTHORITATIVE' }, binding: { gateway_id: 'gw-ap-01', status: 'BOUND', block_number: 18765432, authority: 'AUTHORITATIVE' }, identity: { authority: 'DERIVED', availability: 'AVAILABLE', freshness: 'CURRENT', source: 'control_states (derived cache; not root authority)', sequence: 82, event_digest: 'digest-0e1f…9d7a', status: 'VALID', effective_authority: 'UNKNOWN' }, governance_grants: { active: 2, pending: 1, authority: 'AUTHORITATIVE' }, operations_summary: { operations: 4, evidence: 6, authority: 'AUTHORITATIVE' }, authority: 'AGGREGATED', freshness: 'LIVE' } })
  const activity = parseVehicleActivity({ data: { vehicle_id: 'veh-m2-bound', activity: [{ operation_id: 'op-ota-0007', domain: 'OTA', status: 'EXECUTED', timestamp: '2026-08-16T01:00:00Z', evidence_count: 3, authority: 'AUTHORITATIVE' }, { operation_id: 'op-dk-0004', domain: 'DIGITAL_KEY', status: 'AUTHORIZED', timestamp: '2026-08-15T22:40:00Z', evidence_count: 2, authority: 'AUTHORITATIVE' }], mainline: 'operation_id', authority: 'AUTHORITATIVE', freshness: 'LIVE' } })
  return { vehicles: buildVehiclesViewModel(page), vehicle360: buildVehicle360ViewModel(detail, activity) }
}
