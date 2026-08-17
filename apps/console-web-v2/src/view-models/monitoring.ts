import type { FleetStatusDto, FleetTopologyDto, MonitoringSnapshotDto, RuntimeServiceDto } from '@/api/monitoring'

export interface MonitoringServiceViewModel { name: string; kind: string; status: string; critical: boolean; latencyMs: number; error: string; lastCheckedAt: string; stale: boolean; source: string }
export interface MonitoringViewModel {
  sourceState: 'LOADING' | 'CONNECTED' | 'EMPTY' | 'UNAVAILABLE' | 'ERROR'
  generatedAt: string
  runtimeStatus: string
  services: MonitoringServiceViewModel[]
  fleet: FleetStatusDto
  topology: FleetTopologyDto
  metrics: { services: number; healthy: number; failed: number; latencyMs: number; vehiclesOnline: number; gatewaysOnline: number }
}

function service(row: RuntimeServiceDto): MonitoringServiceViewModel { return { name: row.name || 'UNKNOWN', kind: row.kind || 'UNKNOWN', status: row.status || 'UNKNOWN', critical: row.critical, latencyMs: row.latency_ms, error: row.error, lastCheckedAt: row.last_checked_at, stale: row.stale, source: row.source || 'UNKNOWN' } }

export function buildMonitoringViewModel(snapshot: MonitoringSnapshotDto): MonitoringViewModel {
  const services = snapshot.runtime.services.map(service)
  const healthy = services.filter((row) => ['PASS', 'OK', 'HEALTHY'].includes(row.status.toUpperCase())).length
  const failed = services.filter((row) => ['FAIL', 'ERROR', 'CRITICAL'].includes(row.status.toUpperCase())).length
  const latencyMs = services.length ? Math.max(...services.map((row) => row.latencyMs)) : 0
  return { sourceState: services.length || snapshot.topology.nodes.length ? 'CONNECTED' : 'EMPTY', generatedAt: snapshot.runtime.generated_at, runtimeStatus: snapshot.runtime.status, services, fleet: snapshot.fleet, topology: snapshot.topology, metrics: { services: services.length, healthy, failed, latencyMs, vehiclesOnline: snapshot.fleet.online_vehicles, gatewaysOnline: snapshot.fleet.online_gateways } }
}

export function createUnknownMonitoringViewModel(sourceState: 'LOADING' | 'UNAVAILABLE' | 'ERROR' = 'UNAVAILABLE'): MonitoringViewModel { return { sourceState, generatedAt: '', runtimeStatus: 'UNKNOWN', services: [], fleet: { total_vehicles: 0, online_vehicles: 0, offline_vehicles: 0, total_gateways: 0, online_gateways: 0, high_risk_vehicles: 0, ota_pending: 0, ota_received: 0, ota_success_rate: 0, status: 'UNKNOWN' }, topology: { nodes: [], edges: [] }, metrics: { services: 0, healthy: 0, failed: 0, latencyMs: 0, vehiclesOnline: 0, gatewaysOnline: 0 } } }

export function statusTone(status: string): 'success' | 'warning' | 'danger' | 'info' | 'unknown' { const upper = status.toUpperCase(); if (['PASS', 'OK', 'HEALTHY'].includes(upper)) return 'success'; if (['PARTIAL', 'WARNING', 'STALE', 'DEGRADED'].includes(upper)) return 'warning'; if (['FAIL', 'ERROR', 'CRITICAL'].includes(upper)) return 'danger'; if (['SKIPPED', 'NOT_CONFIGURED'].includes(upper)) return 'info'; return 'unknown' }
