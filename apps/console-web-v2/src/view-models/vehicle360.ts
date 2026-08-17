import type { Vehicle360Dto, VehicleActivityDto } from '@/api/vehicle'
import type { AuthorityState, DataOrigin, FreshnessState } from '@/contracts/truth'
import type { EffectiveAuthorityStatus, GatewayBindingState, VehicleControlState, VehicleDomainAvailability, VehicleSourceState, VehicleTruthModel } from '@/contracts/vehicle'

export interface VehicleIdentityViewModel {
  vehicleId: string
  vin: string | null
  model: string | null
  owner: string | null
  aid: string | null
  controlState: VehicleControlState
  sequence: number | null
  eventDigest: string | null
  availability: VehicleDomainAvailability
  authority: AuthorityState
  freshness: FreshnessState
  source: string | null
}

export interface VehicleAuthorityViewModel {
  effective: EffectiveAuthorityStatus
  provenance: AuthorityState
  freshness: FreshnessState
  keriControl: VehicleControlState
  grants: { active: number | null; pending: number | null }
}

export interface VehicleOtaViewModel {
  availability: VehicleDomainAvailability
  executionProvider: 'SIMULATED'
  campaign: string | null
  version: string | null
  state: string | null
}

export interface VehicleV2xViewModel {
  availability: VehicleDomainAvailability
  locationProvider: 'SIMULATED'
  location: 'NOT_AVAILABLE'
  authenticity: string | null
  settlement: string | null
}

export interface VehicleEvidenceViewModel {
  availability: VehicleDomainAvailability
  count: number | null
  anchorState: 'ANCHORED' | 'NOT_ANCHORED' | 'NOT_AVAILABLE'
  recordsSupported: boolean
  txHash: string | null
}

export interface VehicleActivityViewModel {
  operationId: string
  domain: string | null
  status: string | null
  timestamp: string | null
  evidenceCount: number | null
  authority: AuthorityState
}

export interface Vehicle360ViewModel {
  sourceState: VehicleSourceState
  vehicleId: string
  gatewayId: string | null
  truth: VehicleTruthModel
  provenance: { authority: AuthorityState; freshness: FreshnessState; origin: DataOrigin }
  identity: VehicleIdentityViewModel
  authority: VehicleAuthorityViewModel
  ota: VehicleOtaViewModel
  v2x: VehicleV2xViewModel
  reputation: { availability: 'NOT_AVAILABLE'; score: null }
  evidence: VehicleEvidenceViewModel
  operationsCount: number | null
  activity: VehicleActivityViewModel[]
}

function normalizeBinding(status: string, gatewayId: string): GatewayBindingState {
  return gatewayId && (status === 'BOUND' || status === 'ACTIVE') ? 'BOUND' : 'UNKNOWN'
}

function normalizeAuthority(value: string | undefined): EffectiveAuthorityStatus {
  return value === 'ALLOW' || value === 'DENY' || value === 'BLOCKED' ? value : 'UNKNOWN'
}

function normalizeControl(value: string | undefined): VehicleControlState {
  if (value === 'VALID' || value === 'INVALID' || value === 'PENDING' || value === 'REVOKED') return value
  return 'UNKNOWN'
}

function normalizeIdentityAvailability(value: Vehicle360Dto['identity']['availability']): VehicleDomainAvailability {
  if (value === 'AVAILABLE') return 'AVAILABLE'
  if (value === 'UNAVAILABLE') return 'NOT_AVAILABLE'
  return 'UNKNOWN'
}

export function buildVehicle360ViewModel(detail: Vehicle360Dto, activity: VehicleActivityDto | null, sourceState: VehicleSourceState = 'CONNECTED'): Vehicle360ViewModel {
  const binding = normalizeBinding(detail.binding.status, detail.binding.gateway_id)
  const effective = normalizeAuthority(detail.identity.effective_authority)
  const controlState = normalizeControl(detail.identity.status)
  const freshness = detail.freshness
  const evidenceCount = typeof detail.operations_summary.evidence === 'number' ? detail.operations_summary.evidence : null
  return {
    sourceState,
    vehicleId: detail.vehicle_id,
    gatewayId: detail.binding.gateway_id || null,
    truth: {
      registration: 'REGISTERED',
      binding,
      availability: 'UNKNOWN',
      effectiveAuthority: effective,
      freshness
    },
    provenance: { authority: detail.authority, freshness, origin: 'BACKEND_DERIVED' },
    identity: {
      vehicleId: detail.vehicle_id,
      vin: null,
      model: detail.vehicle.model || null,
      owner: detail.vehicle.owner || null,
      aid: null,
      controlState,
      sequence: detail.identity.sequence ?? null,
      eventDigest: detail.identity.event_digest ?? null,
      availability: normalizeIdentityAvailability(detail.identity.availability),
      authority: detail.identity.authority,
      freshness: detail.identity.freshness,
      source: detail.identity.source ?? null
    },
    authority: {
      effective,
      provenance: detail.identity.authority,
      freshness: detail.identity.freshness,
      keriControl: controlState,
      grants: { active: detail.governance_grants.active, pending: detail.governance_grants.pending }
    },
    ota: { availability: 'NOT_AVAILABLE', executionProvider: 'SIMULATED', campaign: null, version: null, state: null },
    v2x: { availability: 'NOT_AVAILABLE', locationProvider: 'SIMULATED', location: 'NOT_AVAILABLE', authenticity: null, settlement: null },
    reputation: { availability: 'NOT_AVAILABLE', score: null },
    evidence: { availability: evidenceCount === null ? 'NOT_AVAILABLE' : 'AVAILABLE', count: evidenceCount, anchorState: 'NOT_AVAILABLE', recordsSupported: false, txHash: null },
    operationsCount: typeof detail.operations_summary.operations === 'number' ? detail.operations_summary.operations : null,
    activity: (activity?.activity ?? []).map((item) => ({ operationId: item.operation_id, domain: item.domain || null, status: item.status || null, timestamp: item.timestamp || null, evidenceCount: typeof item.evidence_count === 'number' ? item.evidence_count : null, authority: item.authority }))
  }
}

export function createUnknownVehicle360ViewModel(vehicleId: string, sourceState: VehicleSourceState = 'UNAVAILABLE'): Vehicle360ViewModel {
  return {
    sourceState,
    vehicleId,
    gatewayId: null,
    truth: { registration: 'UNKNOWN', binding: 'UNKNOWN', availability: 'UNKNOWN', effectiveAuthority: 'UNKNOWN', freshness: 'UNKNOWN' },
    provenance: { authority: 'UNKNOWN', freshness: 'UNKNOWN', origin: 'UNKNOWN' },
    identity: { vehicleId, vin: null, model: null, owner: null, aid: null, controlState: 'UNKNOWN', sequence: null, eventDigest: null, availability: 'UNKNOWN', authority: 'UNKNOWN', freshness: 'UNKNOWN', source: null },
    authority: { effective: 'UNKNOWN', provenance: 'UNKNOWN', freshness: 'UNKNOWN', keriControl: 'UNKNOWN', grants: { active: null, pending: null } },
    ota: { availability: 'NOT_AVAILABLE', executionProvider: 'SIMULATED', campaign: null, version: null, state: null },
    v2x: { availability: 'NOT_AVAILABLE', locationProvider: 'SIMULATED', location: 'NOT_AVAILABLE', authenticity: null, settlement: null },
    reputation: { availability: 'NOT_AVAILABLE', score: null },
    evidence: { availability: 'NOT_AVAILABLE', count: null, anchorState: 'NOT_AVAILABLE', recordsSupported: false, txHash: null },
    operationsCount: null,
    activity: []
  }
}
