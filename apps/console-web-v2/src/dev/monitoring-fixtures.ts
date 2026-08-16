import { parseFleetStatus, parseFleetTopology, parseRuntimeMatrix } from '@/api/monitoring'
import { buildMonitoringViewModel } from '@/view-models/monitoring'

/** Development browser QA fixture. Never a production fallback. */
export function createMonitoringQaFixture() {
  return buildMonitoringViewModel({
    runtime: parseRuntimeMatrix({ data: { status: 'PASS', generated_at: '2026-08-16T08:00:00Z', services: [
      { name: 'Ingestion API', kind: 'http', status: 'PASS', critical: true, latency_ms: 18, last_checked_at: '2026-08-16T08:00:00Z', stale: false, source: 'live' },
      { name: 'Message Broker', kind: 'dependency', status: 'PASS', critical: true, latency_ms: 24, last_checked_at: '2026-08-16T08:00:00Z', stale: false, source: 'live' },
      { name: 'Evidence Service', kind: 'http', status: 'PARTIAL', critical: false, latency_ms: 86, error: 'anchor worker not configured', last_checked_at: '2026-08-16T08:00:00Z', stale: false, source: 'live' },
      { name: 'Chain RPC', kind: 'chain', status: 'SKIPPED', critical: false, latency_ms: 0, last_checked_at: '2026-08-16T08:00:00Z', stale: true, source: 'circuit_open' }
    ] } }),
    fleet: parseFleetStatus({ data: { total_vehicles: 128, online_vehicles: 92, offline_vehicles: 36, total_gateways: 12, online_gateways: 11, high_risk_vehicles: 3, ota_pending: 8, ota_received: 4, ota_success_rate: 0, status: 'DEGRADED' } }),
    topology: parseFleetTopology({ data: { nodes: [{ id: 'cloud-1', type: 'cloud' }, { id: 'gw-ap-01', type: 'gateway', gateway_id: 'gw-ap-01' }, { id: 'veh-m2-bound', type: 'vehicle', vehicle_id: 'veh-m2-bound', model: 'Aegis-XT Pro' }], edges: [{ source: 'cloud-1', target: 'gw-ap-01' }, { source: 'gw-ap-01', target: 'veh-m2-bound' }] } })
  })
}
