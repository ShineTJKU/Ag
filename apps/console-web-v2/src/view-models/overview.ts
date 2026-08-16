import type { DataOrigin, TruthTuple } from '@/contracts/truth'
import { apiClient, type V2ApiClient } from '@/api/client'
import type { GlobeNode } from '@/globe/layers'

export type OverviewSourceState = 'CONNECTED' | 'UNAVAILABLE' | 'UNKNOWN'

export interface OverviewMetric {
  label: string
  value: string | number | null
  context: string
  truth: TruthTuple<string | number | null>
}

export interface OverviewViewModel {
  sourceState: OverviewSourceState
  refreshedAt: string | null
  metrics: {
    vehicles: OverviewMetric
    gateways: OverviewMetric
    security: OverviewMetric
    evidence: OverviewMetric
  }
  nodes: GlobeNode[]
}

const UNKNOWN_TRUTH: TruthTuple<null> = {
  value: null,
  availability: 'UNKNOWN',
  freshness: 'UNKNOWN',
  authority: 'UNKNOWN',
  origin: 'UNKNOWN'
}

export function unknownOverviewMetric(label: string, context = 'Awaiting backend binding'): OverviewMetric {
  return { label, value: null, context, truth: { ...UNKNOWN_TRUTH } }
}

export function createUnknownOverviewViewModel(): OverviewViewModel {
  return {
    sourceState: 'UNKNOWN',
    refreshedAt: null,
    metrics: {
      vehicles: unknownOverviewMetric('Fleet state'),
      gateways: unknownOverviewMetric('Gateway state'),
      security: unknownOverviewMetric('Security queue'),
      evidence: unknownOverviewMetric('Evidence integrity')
    },
    nodes: []
  }
}

function unwrapData(payload: unknown): unknown {
  if (payload && typeof payload === 'object' && 'data' in payload) return (payload as { data: unknown }).data
  return payload
}

function readNumber(value: unknown): number | null {
  return typeof value === 'number' && Number.isFinite(value) ? value : null
}

function readNestedNumber(payload: unknown, ...keys: string[]): number | null {
  let cursor = unwrapData(payload)
  for (const key of keys) {
    if (!cursor || typeof cursor !== 'object' || !(key in cursor)) return null
    cursor = (cursor as Record<string, unknown>)[key]
  }
  return readNumber(cursor)
}

function backendMetric(label: string, value: string | number | null, endpoint: string): OverviewMetric {
  if (value === null) {
    return unknownOverviewMetric(label, `${endpoint} returned no supported field`)
  }
  const origin: DataOrigin = 'BACKEND_DERIVED'
  return {
    label,
    value,
    context: `Live binding · ${endpoint}`,
    truth: {
      value,
      availability: 'AVAILABLE',
      freshness: 'CURRENT',
      authority: 'AUTHORITATIVE',
      origin,
      observedAt: new Date().toISOString()
    }
  }
}

function parseNodes(payload: unknown): GlobeNode[] {
  const data = unwrapData(payload)
  if (!data || typeof data !== 'object') return []
  const possible = [
    ...(Array.isArray(data) ? data : []),
    ...(['gateways', 'servers', 'nodes'].flatMap((key) => {
      const value = (data as Record<string, unknown>)[key]
      return Array.isArray(value) ? value : []
    }))
  ]

  return possible.flatMap((item, index) => {
    if (!item || typeof item !== 'object') return []
    const record = item as Record<string, unknown>
    const lat = readNumber(record.lat ?? record.latitude)
    const lng = readNumber(record.lng ?? record.longitude)
    const id = String(record.gateway_id ?? record.server_id ?? record.node_id ?? record.id ?? '')
    if (!id || lat === null || lng === null) return []
    const status = String(record.status ?? '').toUpperCase()
    const kind = record.gateway_id || record.server_id ? 'servers' : 'chain'
    return [{
      id: `${kind}-${id}-${index}`,
      label: String(record.name ?? id),
      kind,
      status: status === 'ACTIVE' || status === 'ONLINE' ? 'ONLINE' : status === 'DEGRADED' ? 'DEGRADED' : status === 'OFFLINE' ? 'OFFLINE' : 'UNKNOWN',
      lat,
      lng,
      countryId: typeof record.country_id === 'string' ? record.country_id : undefined,
      region: typeof record.region === 'string' ? record.region : undefined,
      observedAt: typeof record.last_heartbeat_at === 'string' ? record.last_heartbeat_at : undefined
    } satisfies GlobeNode]
  })
}

export async function loadOverviewViewModel(client: Pick<V2ApiClient, 'get'> = apiClient): Promise<OverviewViewModel> {
  const endpoints = {
    topology: '/v1/system/topology',
    health: '/v1/system/health',
    fleet: '/v1/fleet/live-status',
    evidence: '/v1/evidence/status',
    runtime: '/v1/runtime/matrix'
  } as const

  const [topology, health, fleet, evidence, runtime] = await Promise.allSettled([
    client.get<unknown>(endpoints.topology),
    client.get<unknown>(endpoints.health),
    client.get<unknown>(endpoints.fleet),
    client.get<unknown>(endpoints.evidence),
    client.get<unknown>(endpoints.runtime)
  ])

  const topologyData = topology.status === 'fulfilled' ? topology.value : null
  const healthData = health.status === 'fulfilled' ? health.value : null
  const fleetData = fleet.status === 'fulfilled' ? fleet.value : null
  const evidenceData = evidence.status === 'fulfilled' ? evidence.value : null
  const runtimeData = runtime.status === 'fulfilled' ? runtime.value : null
  const connected = [topology, health, fleet, evidence, runtime].some((result) => result.status === 'fulfilled')
  const anyFailed = [topology, health, fleet, evidence, runtime].some((result) => result.status === 'rejected')

  return {
    sourceState: connected ? (anyFailed ? 'UNKNOWN' : 'CONNECTED') : 'UNAVAILABLE',
    refreshedAt: connected ? new Date().toISOString() : null,
    metrics: {
      vehicles: backendMetric('Fleet state', readNestedNumber(topologyData, 'vehicles', 'total') ?? readNestedNumber(fleetData, 'vehicles', 'total'), endpoints.topology),
      gateways: backendMetric('Gateway state', readNestedNumber(topologyData, 'gateways', 'total') ?? readNestedNumber(fleetData, 'gateways', 'total'), endpoints.topology),
      security: backendMetric('Security queue', readNestedNumber(runtimeData, 'security', 'active') ?? readNestedNumber(healthData, 'security', 'active'), endpoints.runtime),
      evidence: backendMetric('Evidence integrity', readNestedNumber(evidenceData, 'integrity_rate') ?? readNestedNumber(evidenceData, 'integrity', 'rate'), endpoints.evidence)
    },
    nodes: parseNodes(fleetData)
  }
}
