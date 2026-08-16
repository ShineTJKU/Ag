import type { AuthorityState, AvailabilityState, DataOrigin, FreshnessState } from '@/contracts/truth'

export type StatusTone = 'success' | 'warning' | 'danger' | 'info' | 'unknown' | 'simulation'

export function availabilityTone(state: AvailabilityState): StatusTone {
  if (state === 'AVAILABLE') return 'success'
  if (state === 'UNAVAILABLE') return 'danger'
  return 'unknown'
}

export function freshnessTone(state: FreshnessState): StatusTone {
  if (state === 'CURRENT') return 'success'
  if (state === 'STALE') return 'warning'
  return 'unknown'
}

export function authorityTone(state: AuthorityState): StatusTone {
  if (state === 'AUTHORITATIVE') return 'success'
  if (state === 'DERIVED' || state === 'AGGREGATED' || state === 'CONFIGURED') return 'info'
  return 'unknown'
}

export function originTone(origin: DataOrigin): StatusTone {
  if (origin === 'SIMULATED') return 'simulation'
  if (origin === 'UNKNOWN') return 'unknown'
  return 'info'
}

export function truthLabel(state: AvailabilityState | FreshnessState | AuthorityState | DataOrigin): string {
  return state.replace(/_/g, ' ')
}
