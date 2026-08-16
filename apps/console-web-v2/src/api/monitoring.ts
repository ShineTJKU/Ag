import { apiClient, type V2ApiClient } from './client'

export interface RuntimeServiceDto {
  name: string
  kind: string
  status: string
  critical: boolean
  latency_ms: number
  error: string
  last_checked_at: string
  stale: boolean
  source: string
}

export interface RuntimeMatrixDto {
  status: string
  generated_at: string
  services: RuntimeServiceDto[]
}

export interface FleetStatusDto {
  total_vehicles: number
  online_vehicles: number
  offline_vehicles: number
  total_gateways: number
  online_gateways: number
  high_risk_vehicles: number
  ota_pending: number
  ota_received: number
  ota_success_rate: number
  status: string
}

export interface TopologyNodeDto { id: string; type: string; vehicle_id: string; gateway_id: string; model: string; risk_level: string }
export interface TopologyEdgeDto { source: string; target: string }
export interface FleetTopologyDto { nodes: TopologyNodeDto[]; edges: TopologyEdgeDto[] }

export interface MonitoringSnapshotDto {
  runtime: RuntimeMatrixDto
  fleet: FleetStatusDto
  topology: FleetTopologyDto
}

function record(value: unknown): Record<string, unknown> { return value && typeof value === 'object' ? value as Record<string, unknown> : {} }
function payload(value: unknown): Record<string, unknown> { const root = record(value); return record(root.data) }
function stringValue(value: unknown): string { return typeof value === 'string' ? value : '' }
function numberValue(value: unknown): number { return typeof value === 'number' && Number.isFinite(value) ? value : 0 }
function boolValue(value: unknown): boolean { return value === true }

export function parseRuntimeMatrix(raw: unknown): RuntimeMatrixDto {
  const data = payload(raw)
  const services = Array.isArray(data.services) ? data.services.map((item) => { const row = record(item); return { name: stringValue(row.name), kind: stringValue(row.kind), status: stringValue(row.status) || 'UNKNOWN', critical: boolValue(row.critical), latency_ms: numberValue(row.latency_ms), error: stringValue(row.error), last_checked_at: stringValue(row.last_checked_at), stale: boolValue(row.stale), source: stringValue(row.source) || 'UNKNOWN' } }).filter((item) => item.name) : []
  return { status: stringValue(data.status) || 'UNKNOWN', generated_at: stringValue(data.generated_at), services }
}

export function parseFleetStatus(raw: unknown): FleetStatusDto {
  const data = payload(raw)
  return { total_vehicles: numberValue(data.total_vehicles), online_vehicles: numberValue(data.online_vehicles), offline_vehicles: numberValue(data.offline_vehicles), total_gateways: numberValue(data.total_gateways), online_gateways: numberValue(data.online_gateways), high_risk_vehicles: numberValue(data.high_risk_vehicles), ota_pending: numberValue(data.ota_pending), ota_received: numberValue(data.ota_received), ota_success_rate: numberValue(data.ota_success_rate), status: stringValue(data.status) || 'UNKNOWN' }
}

export function parseFleetTopology(raw: unknown): FleetTopologyDto {
  const data = payload(raw)
  const nodes = Array.isArray(data.nodes) ? data.nodes.map((item) => { const row = record(item); return { id: stringValue(row.id), type: stringValue(row.type) || 'UNKNOWN', vehicle_id: stringValue(row.vehicle_id), gateway_id: stringValue(row.gateway_id), model: stringValue(row.model), risk_level: stringValue(row.risk_level) } }).filter((item) => item.id) : []
  const edges = Array.isArray(data.edges) ? data.edges.map((item) => { const row = record(item); return { source: stringValue(row.source), target: stringValue(row.target) } }).filter((item) => item.source && item.target) : []
  return { nodes, edges }
}

export async function getMonitoringSnapshot(client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<MonitoringSnapshotDto> {
  const [runtimeRaw, fleetRaw, topologyRaw] = await Promise.all([
    client.get<unknown>('/v1/runtime/matrix', { signal }),
    client.get<unknown>('/v1/fleet/status', { signal }),
    client.get<unknown>('/v1/fleet/topology', { signal })
  ])
  return { runtime: parseRuntimeMatrix(runtimeRaw), fleet: parseFleetStatus(fleetRaw), topology: parseFleetTopology(topologyRaw) }
}
