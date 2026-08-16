import type { AuthorityState, DataOrigin, FreshnessState } from '@/contracts/truth'

export type VehicleRegistrationState = 'REGISTERED' | 'UNKNOWN'
export type GatewayBindingState = 'BOUND' | 'UNKNOWN'
export type VehicleAvailability = 'AVAILABLE' | 'UNAVAILABLE' | 'UNKNOWN'
export type EffectiveAuthorityStatus = 'ALLOW' | 'DENY' | 'BLOCKED' | 'UNKNOWN'
export type VehicleControlState = 'VALID' | 'INVALID' | 'PENDING' | 'REVOKED' | 'UNKNOWN'
export type VehicleDomainAvailability = 'AVAILABLE' | 'NOT_AVAILABLE' | 'UNKNOWN'
export type VehicleSourceState = 'LOADING' | 'CONNECTED' | 'EMPTY' | 'UNAVAILABLE' | 'ERROR' | 'NOT_FOUND' | 'PERMISSION_DENIED'

export interface VehicleProvenance {
  authority: AuthorityState
  freshness: FreshnessState
  origin: DataOrigin
  source?: string
}

export interface VehicleTruthModel {
  registration: VehicleRegistrationState
  binding: GatewayBindingState
  availability: VehicleAvailability
  effectiveAuthority: EffectiveAuthorityStatus
  freshness: FreshnessState
}

export interface VehicleLocation {
  kind: 'EXACT' | 'REGION_AGGREGATE' | 'NOT_AVAILABLE'
  latitude?: number
  longitude?: number
  country?: string
  region?: string
}
