import type { AuthorityState, FreshnessState } from '@/contracts/truth'
import { cpdlClient, type V2ApiClient } from './client'

export interface VehicleBindingDto {
  gateway_id: string
  status: string
  block_number?: number
  authority: AuthorityState
  source?: string
}

export interface VehicleSummaryDto {
  status: string
  dk_grants: number
  v2x_candidates: number
  operations: number
}

export interface VehicleListItemDto {
  vehicle_id: string
  model: string
  owner: string
  binding: VehicleBindingDto
  summary: VehicleSummaryDto
}

export interface VehiclePageDto {
  items: VehicleListItemDto[]
  next_cursor: string
  has_more: boolean
  limit: number
  authority: AuthorityState
  freshness: FreshnessState
}

export interface VehicleIdentityDto {
  authority: AuthorityState
  availability: 'AVAILABLE' | 'UNAVAILABLE' | 'UNKNOWN'
  freshness: FreshnessState
  source?: string
  sequence?: number
  event_digest?: string
  status?: string
  effective_authority?: string
}

export interface Vehicle360Dto {
  vehicle_id: string
  vehicle: {
    model: string
    owner: string
    status: string
    authority: AuthorityState
    source?: string
  }
  binding: VehicleBindingDto
  identity: VehicleIdentityDto
  governance_grants: {
    active: number
    pending: number
    authority: AuthorityState
    source?: string
  }
  operations_summary: {
    operations: number
    evidence: number
    authority: AuthorityState
    source?: string
  }
  authority: AuthorityState
  freshness: FreshnessState
}

export interface VehicleActivityItemDto {
  operation_id: string
  domain: string
  status: string
  timestamp: string
  evidence_count: number
  authority: AuthorityState
}

export interface VehicleActivityDto {
  vehicle_id: string
  activity: VehicleActivityItemDto[]
  mainline: string
  authority: AuthorityState
  freshness: FreshnessState
}

function record(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' ? value as Record<string, unknown> : {}
}

function payload(value: unknown): Record<string, unknown> {
  const root = record(value)
  return record(root.data)
}

function authority(value: unknown): AuthorityState {
  return value === 'AUTHORITATIVE' || value === 'DERIVED' || value === 'AGGREGATED' || value === 'CONFIGURED' ? value : 'UNKNOWN'
}

function freshness(value: unknown): FreshnessState {
  if (value === 'LIVE' || value === 'CURRENT') return 'CURRENT'
  if (value === 'STALE') return 'STALE'
  return 'UNKNOWN'
}

function optionalString(value: unknown): string | undefined {
  return typeof value === 'string' && value.length > 0 ? value : undefined
}

function numberValue(value: unknown): number | undefined {
  return typeof value === 'number' && Number.isFinite(value) ? value : undefined
}

function parseBinding(value: unknown): VehicleBindingDto {
  const raw = record(value)
  return {
    gateway_id: typeof raw.gateway_id === 'string' ? raw.gateway_id : '',
    status: typeof raw.status === 'string' ? raw.status : '',
    block_number: numberValue(raw.block_number),
    authority: authority(raw.authority),
    source: optionalString(raw.source)
  }
}

function parseSummary(value: unknown): VehicleSummaryDto {
  const raw = record(value)
  return {
    status: typeof raw.status === 'string' ? raw.status : '',
    dk_grants: typeof raw.dk_grants === 'number' ? raw.dk_grants : 0,
    v2x_candidates: typeof raw.v2x_candidates === 'number' ? raw.v2x_candidates : 0,
    operations: typeof raw.operations === 'number' ? raw.operations : 0
  }
}

export function parseVehiclePage(raw: unknown): VehiclePageDto {
  const data = payload(raw)
  const items = Array.isArray(data.items) ? data.items.map((item) => {
    const row = record(item)
    return {
      vehicle_id: typeof row.vehicle_id === 'string' ? row.vehicle_id : '',
      model: typeof row.model === 'string' ? row.model : '',
      owner: typeof row.owner === 'string' ? row.owner : '',
      binding: parseBinding(row.binding),
      summary: parseSummary(row.summary)
    }
  }).filter((item) => item.vehicle_id.length > 0) : []
  return {
    items,
    next_cursor: typeof data.next_cursor === 'string' ? data.next_cursor : '',
    has_more: data.has_more === true,
    limit: typeof data.limit === 'number' ? data.limit : items.length,
    authority: authority(data.authority),
    freshness: freshness(data.freshness)
  }
}

export function parseVehicle360(raw: unknown): Vehicle360Dto {
  const data = payload(raw)
  const vehicle = record(data.vehicle)
  const identity = record(data.identity)
  const grants = record(data.governance_grants)
  const operations = record(data.operations_summary)
  return {
    vehicle_id: typeof data.vehicle_id === 'string' ? data.vehicle_id : '',
    vehicle: {
      model: typeof vehicle.model === 'string' ? vehicle.model : '',
      owner: typeof vehicle.owner === 'string' ? vehicle.owner : '',
      status: typeof vehicle.status === 'string' ? vehicle.status : '',
      authority: authority(vehicle.authority),
      source: optionalString(vehicle.source)
    },
    binding: parseBinding(data.binding),
    identity: {
      authority: authority(identity.authority),
      availability: identity.availability === 'AVAILABLE' || identity.availability === 'UNAVAILABLE' ? identity.availability : 'UNKNOWN',
      freshness: freshness(identity.freshness),
      source: optionalString(identity.source),
      sequence: numberValue(identity.sequence),
      event_digest: optionalString(identity.event_digest),
      status: optionalString(identity.status),
      effective_authority: optionalString(identity.effective_authority)
    },
    governance_grants: {
      active: typeof grants.active === 'number' ? grants.active : 0,
      pending: typeof grants.pending === 'number' ? grants.pending : 0,
      authority: authority(grants.authority),
      source: optionalString(grants.source)
    },
    operations_summary: {
      operations: typeof operations.operations === 'number' ? operations.operations : 0,
      evidence: typeof operations.evidence === 'number' ? operations.evidence : 0,
      authority: authority(operations.authority),
      source: optionalString(operations.source)
    },
    authority: authority(data.authority),
    freshness: freshness(data.freshness)
  }
}

export function parseVehicleActivity(raw: unknown): VehicleActivityDto {
  const data = payload(raw)
  const activity = Array.isArray(data.activity) ? data.activity.map((item) => {
    const row = record(item)
    return {
      operation_id: typeof row.operation_id === 'string' ? row.operation_id : '',
      domain: typeof row.domain === 'string' ? row.domain : '',
      status: typeof row.status === 'string' ? row.status : '',
      timestamp: typeof row.timestamp === 'string' ? row.timestamp : '',
      evidence_count: typeof row.evidence_count === 'number' ? row.evidence_count : 0,
      authority: authority(row.authority)
    }
  }).filter((item) => item.operation_id.length > 0) : []
  return {
    vehicle_id: typeof data.vehicle_id === 'string' ? data.vehicle_id : '',
    activity,
    mainline: typeof data.mainline === 'string' ? data.mainline : 'operation_id',
    authority: authority(data.authority),
    freshness: freshness(data.freshness)
  }
}

export interface VehicleListRequest { limit?: number; cursor?: string; signal?: AbortSignal }

export async function getVehiclePage(client: Pick<V2ApiClient, 'get'> = cpdlClient, request: VehicleListRequest = {}): Promise<VehiclePageDto> {
  const query = new URLSearchParams()
  query.set('limit', String(Math.min(100, Math.max(1, request.limit ?? 20))))
  if (request.cursor) query.set('cursor', request.cursor)
  return parseVehiclePage(await client.get<unknown>(`/console/vehicles?${query.toString()}`, { signal: request.signal }))
}

export async function getVehicle360(vehicleId: string, client: Pick<V2ApiClient, 'get'> = cpdlClient, signal?: AbortSignal): Promise<Vehicle360Dto> {
  return parseVehicle360(await client.get<unknown>(`/console/vehicles/${encodeURIComponent(vehicleId)}`, { signal }))
}

export async function getVehicleActivity(vehicleId: string, client: Pick<V2ApiClient, 'get'> = cpdlClient, signal?: AbortSignal): Promise<VehicleActivityDto> {
  return parseVehicleActivity(await client.get<unknown>(`/console/vehicles/${encodeURIComponent(vehicleId)}/activity`, { signal }))
}
