export interface GatewayDirectHealth {
  success?: boolean
  service?: string
  status?: string
  source?: string
  binding_status?: string
  cloud_verified_binding_status?: string
  profile_sync_status?: string
  binding_active?: boolean
}

export interface GatewayDirectProfile extends Record<string, unknown> {
  gateway_id?: string
  vehicle_id?: string
  profile_source?: string
  binding_status?: string
  identity_status?: string
  active_grants?: number
  cloud_base_url?: string
}

export interface GatewayCockpitOtaState extends Record<string, unknown> {
  release_id?: string
  install_status?: string
  key_delivery_mode?: string
  gateway_key_algorithm?: string
  gateway_key_unwrap_status?: string
  canonical_evidence_id?: string
  canonical_evidence_status?: string
  wrapper_audit_status?: string
  anchor_status?: string
  anchor_tx_hash?: string | null
  anchor_block_number?: number | null
}

export interface SimulatorCockpitState extends Record<string, unknown> {
  ota?: GatewayCockpitOtaState
}

export interface GatewayRiskEntry {
  risk_id: string
  risk_type: string
  risk_level: string
  domain: string
  vehicle_id: string
  gateway_id: string
  source: string
  reason_code: string
  payload_hash: string
  timestamp: string
  policy_id: string
  evidence_id: string
  anchor_status: string
}

export async function getGatewayDirectHealth(): Promise<GatewayDirectHealth | null> {
  const res = await fetch('/gateway/health')
  if (!res.ok) {
    throw new Error(`gateway_health_http_${res.status}`)
  }
  return await res.json() as GatewayDirectHealth
}

export async function getGatewayDirectProfile(): Promise<GatewayDirectProfile | null> {
  const res = await fetch('/gateway/profile')
  if (!res.ok) {
    throw new Error(`gateway_profile_http_${res.status}`)
  }
  return await res.json() as GatewayDirectProfile
}

export async function getGatewayRisks(limit = 50): Promise<GatewayRiskEntry[]> {
  const res = await fetch(`/api/v1/gateway/risks?limit=${limit}`)
  if (!res.ok) {
    throw new Error(`gateway_risks_http_${res.status}`)
  }
  const body = await res.json() as { risks?: GatewayRiskEntry[] }
  return Array.isArray(body.risks) ? body.risks : []
}

/**
 * 获取 Gateway 运行时详情
 *
 * 对应后端路由 GET /api/v1/gateways/{gateway_id}/runtime
 * @param gatewayId - Gateway 唯一标识
 */
export async function getGatewayRuntime(gatewayId: string): Promise<Record<string, unknown>> {
  const res = await fetch(`/api/v1/gateways/${gatewayId}/runtime`)
  if (!res.ok) {
    throw new Error(`gateway_runtime_http_${res.status}`)
  }
  return await res.json() as Record<string, unknown>
}

export async function getSimulatorCockpitState(): Promise<SimulatorCockpitState | null> {
  const res = await fetch('/simulator/cockpit/state')
  if (!res.ok) {
    throw new Error(`simulator_cockpit_http_${res.status}`)
  }
  return await res.json() as SimulatorCockpitState
}
