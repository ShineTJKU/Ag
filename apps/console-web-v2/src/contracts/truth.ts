export type AvailabilityState = 'AVAILABLE' | 'UNAVAILABLE' | 'UNKNOWN'
export type FreshnessState = 'CURRENT' | 'STALE' | 'UNKNOWN'
export type AuthorityState = 'AUTHORITATIVE' | 'DERIVED' | 'AGGREGATED' | 'CONFIGURED' | 'UNKNOWN'
export type DataOrigin = 'LIVE_TELEMETRY' | 'CHAIN_DERIVED' | 'BACKEND_DERIVED' | 'SIMULATED' | 'DEMO_CONFIG' | 'UNKNOWN'

export interface TruthTuple<T> {
  value: T
  availability: AvailabilityState
  freshness: FreshnessState
  authority: AuthorityState
  origin: DataOrigin
  observedAt?: string
  updatedAt?: string
  correlationId?: string
  evidenceRef?: string
}

