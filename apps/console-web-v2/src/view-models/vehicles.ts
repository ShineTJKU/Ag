import type { VehicleListItemDto, VehiclePageDto } from '@/api/vehicle'
import type { AuthorityState, DataOrigin, FreshnessState } from '@/contracts/truth'
import type { EffectiveAuthorityStatus, GatewayBindingState, VehicleAvailability, VehicleLocation, VehicleRegistrationState, VehicleSourceState, VehicleTruthModel } from '@/contracts/vehicle'

export interface FleetVehicleViewModel {
  vehicleId: string
  model: string | null
  owner: string | null
  sourceStatus: string | null
  gatewayId: string | null
  gatewayBinding: GatewayBindingState
  truth: VehicleTruthModel
  provenance: {
    authority: AuthorityState
    freshness: FreshnessState
    origin: DataOrigin
  }
  summary: {
    digitalKeyGrants: number | null
    v2xCandidates: number | null
    operations: number | null
  }
  location: VehicleLocation
}

export interface FleetMetricsViewModel {
  total: number
  registered: number
  bound: number
  available: number
  unavailable: number
  unknown: number
  authorized: number
  blocked: number
}

export interface VehiclesViewModel {
  sourceState: VehicleSourceState
  pageAuthority: AuthorityState
  freshness: FreshnessState
  items: FleetVehicleViewModel[]
  nextCursor: string | null
  hasMore: boolean
  metrics: FleetMetricsViewModel
}

function normalizeBinding(status: string, gatewayId: string): GatewayBindingState {
  return gatewayId && (status === 'BOUND' || status === 'ACTIVE') ? 'BOUND' : 'UNKNOWN'
}

function normalizeFreshness(freshness: FreshnessState): FreshnessState {
  return freshness === 'CURRENT' || freshness === 'STALE' ? freshness : 'UNKNOWN'
}

export function mapFleetVehicle(item: VehicleListItemDto, pageFreshness: FreshnessState): FleetVehicleViewModel {
  const gatewayId = item.binding.gateway_id || null
  const binding = normalizeBinding(item.binding.status, item.binding.gateway_id)
  const freshness = normalizeFreshness(pageFreshness)
  return {
    vehicleId: item.vehicle_id,
    model: item.model || null,
    owner: item.owner || null,
    sourceStatus: item.summary.status || null,
    gatewayId,
    gatewayBinding: binding,
    truth: {
      registration: 'REGISTERED',
      binding,
      availability: 'UNKNOWN',
      effectiveAuthority: 'UNKNOWN',
      freshness
    },
    provenance: {
      authority: item.binding.authority,
      freshness,
      origin: 'BACKEND_DERIVED'
    },
    summary: {
      digitalKeyGrants: typeof item.summary.dk_grants === 'number' ? item.summary.dk_grants : null,
      v2xCandidates: typeof item.summary.v2x_candidates === 'number' ? item.summary.v2x_candidates : null,
      operations: typeof item.summary.operations === 'number' ? item.summary.operations : null
    },
    location: { kind: 'NOT_AVAILABLE' }
  }
}

export function createEmptyFleetMetrics(): FleetMetricsViewModel {
  return { total: 0, registered: 0, bound: 0, available: 0, unavailable: 0, unknown: 0, authorized: 0, blocked: 0 }
}

export function calculateFleetMetrics(items: FleetVehicleViewModel[]): FleetMetricsViewModel {
  const metrics = createEmptyFleetMetrics()
  metrics.total = items.length
  metrics.registered = items.filter((item) => item.truth.registration === 'REGISTERED').length
  metrics.bound = items.filter((item) => item.truth.binding === 'BOUND').length
  metrics.available = items.filter((item) => item.truth.availability === 'AVAILABLE').length
  metrics.unavailable = items.filter((item) => item.truth.availability === 'UNAVAILABLE').length
  metrics.unknown = items.filter((item) => item.truth.availability === 'UNKNOWN').length
  metrics.authorized = items.filter((item) => item.truth.effectiveAuthority === 'ALLOW').length
  metrics.blocked = items.filter((item) => item.truth.effectiveAuthority === 'BLOCKED' || item.truth.effectiveAuthority === 'DENY').length
  return metrics
}

export function buildVehiclesViewModel(page: VehiclePageDto, sourceState: VehicleSourceState = page.items.length ? 'CONNECTED' : 'EMPTY'): VehiclesViewModel {
  const items = page.items.map((item) => mapFleetVehicle(item, page.freshness))
  return {
    sourceState,
    pageAuthority: page.authority,
    freshness: page.freshness,
    items,
    nextCursor: page.next_cursor || null,
    hasMore: page.has_more,
    metrics: calculateFleetMetrics(items)
  }
}

export interface VehicleFilters {
  search: string
  registration: VehicleRegistrationState | 'ALL'
  binding: GatewayBindingState | 'ALL'
  availability: VehicleAvailability | 'ALL'
  authority: EffectiveAuthorityStatus | 'ALL'
}

export const defaultVehicleFilters: VehicleFilters = {
  search: '',
  registration: 'ALL',
  binding: 'ALL',
  availability: 'ALL',
  authority: 'ALL'
}

export function filterFleetVehicles(items: FleetVehicleViewModel[], filters: VehicleFilters): FleetVehicleViewModel[] {
  const query = filters.search.trim().toLocaleLowerCase()
  return items.filter((item) => {
    const searchable = [item.vehicleId, item.model, item.owner, item.gatewayId].filter(Boolean).join(' ').toLocaleLowerCase()
    return (!query || searchable.includes(query))
      && (filters.registration === 'ALL' || item.truth.registration === filters.registration)
      && (filters.binding === 'ALL' || item.truth.binding === filters.binding)
      && (filters.availability === 'ALL' || item.truth.availability === filters.availability)
      && (filters.authority === 'ALL' || item.truth.effectiveAuthority === filters.authority)
  })
}

export function createUnknownVehiclesViewModel(sourceState: VehicleSourceState = 'UNAVAILABLE'): VehiclesViewModel {
  return {
    sourceState,
    pageAuthority: 'UNKNOWN',
    freshness: 'UNKNOWN',
    items: [],
    nextCursor: null,
    hasMore: false,
    metrics: createEmptyFleetMetrics()
  }
}
