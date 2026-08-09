/**
 * Dashboard Store — 云端安全态势控制台状态管理
 *
 * 维护 Dashboard 首页所需的宏观聚合状态。
 * 禁止在此 Store 中维护单车 telemetry（车速、电量、档位等）。
 */
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import * as dashboardApi from '@/api/dashboard.api'
import { computeSystemStatus, toDisplayStatus, type DisplayStatus, type SystemStatus } from '@/utils/status'
import type { ChainStatus, Validator } from '@/types/api/chain'
import type { EvidenceBatch, EvidenceEvent, EvidenceStatus } from '@/types/api/evidence'
import type { FleetStatus, SecurityEvent } from '@/types/api/fleet'
import type { RuntimeMatrix } from '@/types/api/runtime'

export type DashboardLoadState = 'loading' | 'ready' | 'partial' | 'error'
export type AlertSeverity = 'HIGH' | 'MEDIUM' | 'LOW'

export interface AttackAlertSummary {
  totalToday: number
  highCount: number
  mediumCount: number
  lowCount: number
  unhandledCount: number
  disposalRate: number | null
}

export interface HighRiskEvent {
  timestamp: string
  severity: AlertSeverity
  attackDomain: string
  scope: string
  verdict: string
  reasonCode: string
  evidenceStatus: string
  disposition: string
}

export interface FleetSummary {
  registeredVehicles: number
  boundGateways: number
  onlineGateways: number
  abnormalBindings: number
  heartbeatHealthyVehicles: number
}

export interface SecuritySummary {
  totalDecisions: number
  allowCount: number
  denyCount: number
  confirmedCount: number
  candidateCount: number
  rejectedCount: number
}

export interface EvidenceSummary {
  pendingUpload: number
  pendingAnchor: number
  pendingReceipt: number
  anchored: number
  failedRetry: number
}

export interface GovernanceSummary {
  activeIdentities: number
  activeAuthorizations: number
  revocationCount: number
  blockNumber: number | null
  validatorCount: number
}

export interface DkSummary {
  activeGrants: number
  revokedExpired: number
  totalGrants: number
}

export interface V2xSummary {
  candidateCount: number
  confirmedCount: number
  totalCount: number
}

export interface GatewayDiagnostic {
  reachable: boolean
  healthOk: boolean
  healthDegraded: boolean
  profileSource: string | null
  bindingStatus: string | null
  identityStatus: string | null
  activeGrants: number
  lastHeartbeat: string | null
  closureScore: number | null
}

export interface EvidenceDiagnostic {
  totalEvents: number
  pendingCount: number
  pendingReceiptCount: number
  anchoredCount: number
  batchCount: number
  lastAnchorTime: string | null
  failedRetry: number
  anchorRate: number | null
  acceptanceIncomplete: boolean
}

export interface BesuDiagnostic {
  latestBlock: number | null
  validatorCount: number
  rpcReachable: boolean
  peerCount: number | null
  blockStaleness: boolean | null
  healthScore: number | null
}

export interface ChainSummary {
  reachable: boolean
  rpcReachable: boolean
  latestBlock?: string
  latestBlockHex?: string
  latestBlockNumber?: number
  validatorsCount?: number
  validatorsHealthy?: boolean
  peersCount?: number | null
  blockGrowing?: boolean | null
  source: string
  updatedAt?: string
  error?: string
  partial?: boolean
}

export interface CoreDepDiagnostic {
  key: string
  label: string
  status: DisplayStatus
  detail: string
}

const TELEMETRY_EVENT_PATTERN = /speed|battery|gear|door|steering|brake|temperature/i

const EVENT_DOMAIN_MAP: Record<string, string> = {
  ota: 'OTA',
  digital_key: 'Digital Key',
  dk: 'Digital Key',
  key: 'Digital Key',
  v2x: 'V2X',
  signal: 'Signal',
  gateway_trust: 'Gateway',
  evidence: 'Evidence',
  besu: 'Chain',
  chain: 'Chain',
  binding: 'Gateway',
  identity: 'Gateway',
  grant: 'Digital Key',
  authorization: 'Governance',
}

function isSecurityEvent(eventType: string | undefined | null): boolean {
  const value = eventType ?? ''
  return value !== '' && !TELEMETRY_EVENT_PATTERN.test(value)
}

function inferAttackDomain(eventType: string): string {
  const lower = eventType.toLowerCase()
  for (const [key, domain] of Object.entries(EVENT_DOMAIN_MAP)) {
    if (lower.includes(key)) return domain
  }
  return 'Unknown'
}

function classifyVerdict(result: string): string {
  const value = result.toLowerCase()
  if (/allow|passed|authorized|success|install_success/i.test(value)) return 'ALLOW'
  if (/confirm|confirmed|quorum/i.test(value)) return 'CONFIRMED'
  if (/deny|denied|rejected|revoked/i.test(value)) return 'DENY'
  if (/candidate|pending|threshold/i.test(value)) return 'CANDIDATE'
  if (/fail|invalid|error|missing/i.test(value)) return 'REJECTED'
  return result.toUpperCase()
}

function classifyReasonCode(eventType: string, result: string): string {
  const source = `${eventType} ${result}`.toLowerCase()
  if (source.includes('revoked')) return 'AUTH_REVOKED'
  if (source.includes('expired')) return 'KEY_EXPIRED'
  if (source.includes('replay') || source.includes('nonce')) return 'REPLAY_DETECTED'
  if (source.includes('signature')) return 'SIG_INVALID'
  if (source.includes('hash')) return 'HASH_MISMATCH'
  if (source.includes('threshold')) return 'THRESHOLD_NOT_MET'
  if (source.includes('quorum')) return 'QUORUM_MET'
  if (source.includes('manifest')) return 'MISSING_MANIFEST_HASH'
  if (source.includes('binding')) return 'BINDING_FAILED'
  if (source.includes('profile')) return 'PROFILE_STALE'
  if (source.includes('install_success')) return 'INSTALL_SUCCESS'
  return 'ANOMALY'
}

function parseBlockNumber(raw: unknown): number | null {
  if (raw == null) return null
  if (typeof raw === 'number') return Number.isFinite(raw) && raw > 0 ? raw : null
  if (typeof raw === 'string') {
    const value = raw.trim()
    if (value === '' || value === '0x0' || value === '0') return null
    const parsed = value.startsWith('0x') ? parseInt(value, 16) : parseInt(value, 10)
    return Number.isFinite(parsed) && parsed > 0 ? parsed : null
  }
  return null
}

function countActiveGrants(profile: Record<string, unknown> | null): number {
  const raw = profile?.active_grants
  if (Array.isArray(raw)) return raw.length
  if (typeof raw === 'number' && Number.isFinite(raw)) return raw
  const explicit = profile?.active_grants_count
  if (typeof explicit === 'number' && Number.isFinite(explicit)) return explicit
  return 0
}

function computeGatewayClosure(gateway: { healthy: boolean; profile?: Record<string, unknown> | null }): number {
  const profile = gateway.profile ?? null
  let score = 0
  if (gateway.healthy || profile) score += 1
  if ((profile?.profile_source as string | undefined)?.toUpperCase() === 'CLOUD_API') score += 1
  if ((profile?.binding_status as string | undefined)?.toUpperCase() === 'ACTIVE') score += 1
  if ((profile?.identity_status as string | undefined)?.toUpperCase() === 'ACTIVE') score += 1
  if (countActiveGrants(profile) > 0) score += 1
  return Math.round((score / 5) * 100)
}

function buildChainSummary(params: {
  chainStatus?: ChainStatus
  validators?: Validator[]
  error?: string
  updatedAt: string
}): ChainSummary {
  const latestBlockNumber = parseBlockNumber(params.chainStatus?.latest_block)
  const isCloudChain = params.chainStatus?.mode === 'cloudchain'
  const validatorsCount = Array.isArray(params.validators) && params.validators.length > 0 ? params.validators.length : undefined
  const rpcReachable = params.chainStatus?.connected === true
  const reachable = rpcReachable || latestBlockNumber != null
  const validatorsHealthy = isCloudChain ? undefined : (validatorsCount != null ? validatorsCount > 0 : undefined)
  const partial = !isCloudChain && latestBlockNumber != null && validatorsCount == null

  return {
    reachable,
    rpcReachable,
    latestBlock: latestBlockNumber != null ? String(latestBlockNumber) : undefined,
    latestBlockHex: typeof params.chainStatus?.latest_block === 'string' ? params.chainStatus.latest_block : undefined,
    latestBlockNumber: latestBlockNumber ?? undefined,
    validatorsCount,
    validatorsHealthy,
    peersCount: null,
    blockGrowing: null,
    source: 'dashboardStore.chainSummary',
    updatedAt: params.updatedAt,
    error: params.error,
    partial,
  }
}

function toBesuDiagnostic(summary: ChainSummary): BesuDiagnostic {
  const latestBlock = summary.latestBlockNumber ?? null
  const validatorsCount = summary.validatorsCount ?? 0
  const validatorsScore = validatorsCount >= 4 ? 25 : validatorsCount > 0 ? 15 : 0
  const healthScore = latestBlock != null
    ? (summary.rpcReachable ? 25 : 0) + 25 + validatorsScore + (summary.blockGrowing === false ? 0 : 25)
    : null

  return {
    latestBlock,
    validatorCount: validatorsCount,
    rpcReachable: summary.rpcReachable,
    peerCount: summary.peersCount ?? null,
    blockStaleness: summary.blockGrowing === false,
    healthScore,
  }
}

export const useDashboardStore = defineStore('dashboard', () => {
  const loadState = ref<DashboardLoadState>('loading')
  const lastUpdatedAt = ref<string | null>(null)
  const isStale = ref(false)
  const error = ref<string | null>(null)

  const systemStatus = ref<SystemStatus>('WARN')
  const runtimeMatrix = ref<RuntimeMatrix | null>(null)
  const gatewayHealthy = ref(false)
  const gatewayProfile = ref<Record<string, unknown> | null>(null)
  const simulatorHealthy = ref(false)

  const fleetSummary = ref<FleetSummary>({
    registeredVehicles: 0,
    boundGateways: 0,
    onlineGateways: 0,
    abnormalBindings: 0,
    heartbeatHealthyVehicles: 0,
  })

  const securitySummary = ref<SecuritySummary>({
    totalDecisions: 0,
    allowCount: 0,
    denyCount: 0,
    confirmedCount: 0,
    candidateCount: 0,
    rejectedCount: 0,
  })

  const evidenceSummary = ref<EvidenceSummary>({
    pendingUpload: 0,
    pendingAnchor: 0,
    pendingReceipt: 0,
    anchored: 0,
    failedRetry: 0,
  })

  const governanceSummary = ref<GovernanceSummary>({
    activeIdentities: 0,
    activeAuthorizations: 0,
    revocationCount: 0,
    blockNumber: null,
    validatorCount: 0,
  })

  const dkSummary = ref<DkSummary>({
    activeGrants: 0,
    revokedExpired: 0,
    totalGrants: 0,
  })

  const v2xSummary = ref<V2xSummary>({
    candidateCount: 0,
    confirmedCount: 0,
    totalCount: 0,
  })

  const recentSecurityEvents = ref<SecurityEvent[]>([])
  const gatewayDiagnostic = ref<GatewayDiagnostic>({
    reachable: false,
    healthOk: false,
    healthDegraded: false,
    profileSource: null,
    bindingStatus: null,
    identityStatus: null,
    activeGrants: 0,
    lastHeartbeat: null,
    closureScore: null,
  })

  const evidenceDiagnostic = ref<EvidenceDiagnostic>({
    totalEvents: 0,
    pendingCount: 0,
    pendingReceiptCount: 0,
    anchoredCount: 0,
    batchCount: 0,
    lastAnchorTime: null,
    failedRetry: 0,
    anchorRate: null,
    acceptanceIncomplete: true,
  })

  const chainSummary = ref<ChainSummary>({
    reachable: false,
    rpcReachable: false,
    source: 'dashboardStore.chainSummary',
    peersCount: null,
    blockGrowing: null,
    partial: false,
  })

  const besuDiagnostic = ref<BesuDiagnostic>(toBesuDiagnostic(chainSummary.value))

  const attackAlertSummary = computed<AttackAlertSummary>(() => {
    const events = recentSecurityEvents.value.filter(event => isSecurityEvent(event.event_type))
    if (events.length === 0) {
      return { totalToday: 0, highCount: 0, mediumCount: 0, lowCount: 0, unhandledCount: 0, disposalRate: null }
    }
    const high = events.filter(item => item.risk_level === 'HIGH').length
    const medium = events.filter(item => item.risk_level === 'MEDIUM').length
    const low = events.filter(item => item.risk_level === 'LOW').length
    return {
      totalToday: events.length,
      highCount: high,
      mediumCount: medium,
      lowCount: low,
      unhandledCount: events.length,
      disposalRate: 0,
    }
  })

  const highRiskEvents = computed<HighRiskEvent[]>(() => (
    recentSecurityEvents.value
      .filter(event => isSecurityEvent(event.event_type))
      .slice(0, 20)
      .map(event => ({
        timestamp: event.timestamp,
        severity: (event.risk_level ?? 'LOW') as AlertSeverity,
        attackDomain: inferAttackDomain(event.event_type ?? ''),
        scope: event.vehicle_id || event.gateway_id || '--',
        verdict: classifyVerdict(event.result ?? ''),
        reasonCode: classifyReasonCode(event.event_type ?? '', event.result ?? ''),
        evidenceStatus: /allow|confirm|success/i.test(event.result ?? '') ? 'EVIDENCE_RECORDED' : 'EVIDENCE_PENDING',
        disposition: '未处理',
      }))
  ))

  const gatewayFleetRisk = computed(() => {
    const total = Math.max(fleetSummary.value.boundGateways, fleetSummary.value.registeredVehicles)
    const online = fleetSummary.value.onlineGateways
    return {
      totalGateways: total,
      onlineGateways: online,
      offlineGateways: Math.max(0, total - online),
      abnormalBindings: fleetSummary.value.abnormalBindings,
      healthRate: total > 0 ? Math.round((online / total) * 100) : null,
    }
  })

  const evidenceRiskPosture = computed(() => ({
    pendingUpload: evidenceSummary.value.pendingUpload,
    pendingAnchor: evidenceSummary.value.pendingAnchor,
    pendingReceipt: evidenceSummary.value.pendingReceipt,
    anchorFailed: evidenceSummary.value.failedRetry,
    hashChainBreak: 0,
    closureRate: evidenceDiagnostic.value.anchorRate,
    isAcceptanceIncomplete: evidenceDiagnostic.value.acceptanceIncomplete,
  }))

  const riskSourceSummary = computed(() => {
    const totals: Record<string, number> = {
      OTA: 0,
      'Digital Key': 0,
      V2X: 0,
      Gateway: 0,
      Evidence: 0,
      Chain: 0,
    }

    for (const event of highRiskEvents.value) {
      if (event.severity === 'LOW') continue
      if (totals[event.attackDomain] != null) {
        totals[event.attackDomain] += 1
      }
    }

    totals.Evidence += evidenceSummary.value.pendingAnchor + evidenceSummary.value.pendingReceipt
    totals.Chain += chainSummary.value.reachable ? 0 : 1
    return totals
  })

  const apiServiceAnomalies = computed(() => {
    const failed = coreDepDiagnostics.value.filter(item => item.status === 'FAILED' || item.status === 'DEGRADED' || item.status === 'WARN')
    return {
      recentFailures: failed.length,
      recentErrors: failed.map(item => `${item.label} ${item.detail}`),
    }
  })

  const coreServiceStatus = computed<Record<string, DisplayStatus>>(() => {
    const services: Record<string, DisplayStatus> = {}
    if (runtimeMatrix.value?.services) {
      for (const item of runtimeMatrix.value.services) {
        services[item.kind] = toDisplayStatus(item.status)
      }
    }

    services.gateway = gatewayDiagnostic.value.reachable ? 'READY' : 'NO_DATA'
    services.besu = chainSummary.value.reachable
      ? (chainSummary.value.partial ? 'WARN' : 'READY')
      : 'FAILED'

    return services
  })

  const coreDepDiagnostics = computed<CoreDepDiagnostic[]>(() => {
    const services = coreServiceStatus.value
    const detailFor = (status: DisplayStatus): string => {
      if (status === 'READY' || status === 'RUNNING' || status === 'CONNECTED' || status === 'SYNCED') return '正常'
      if (status === 'WARN') return '警告'
      if (status === 'DEGRADED') return '降级'
      if (status === 'FAILED') return '故障'
      if (status === 'STALE') return '数据过期'
      if (status === 'NOT_CONFIGURED') return '未配置'
      return '暂无数据'
    }

    return [
      { key: 'cloud_api', label: 'Cloud API', status: services.cloud_api || 'NO_DATA', detail: detailFor(services.cloud_api || 'NO_DATA') },
      { key: 'database', label: 'MySQL', status: services.database || 'NO_DATA', detail: detailFor(services.database || 'NO_DATA') },
      { key: 'storage', label: 'MinIO', status: services.storage || 'NO_DATA', detail: detailFor(services.storage || 'NO_DATA') },
      { key: 'besu', label: 'Besu RPC', status: services.besu || 'NO_DATA', detail: detailFor(services.besu || 'NO_DATA') },
      { key: 'gateway', label: 'Gateway Fleet', status: services.gateway || 'NO_DATA', detail: detailFor(services.gateway || 'NO_DATA') },
      { key: 'evidence', label: 'Evidence Pipeline', status: services.evidence || 'NO_DATA', detail: detailFor(services.evidence || 'NO_DATA') },
      { key: 'simulator', label: 'Demo Simulator', status: services.simulator || 'NO_DATA', detail: detailFor(services.simulator || 'NO_DATA') },
    ]
  })

  const coreDepHealthRate = computed<number | null>(() => {
    const critical = coreDepDiagnostics.value.filter(item => item.key !== 'simulator' && item.key !== 'gateway')
    if (critical.length === 0 || critical.every(item => item.status === 'NO_DATA')) return null
    const healthy = critical.filter(item => item.status === 'READY' || item.status === 'RUNNING' || item.status === 'CONNECTED' || item.status === 'SYNCED').length
    return Math.round((healthy / critical.length) * 100)
  })

  const besuBlockNumber = computed<number | null>(() => chainSummary.value.latestBlockNumber ?? null)
  const isSystemReady = computed(() => systemStatus.value === 'READY')
  const isSystemDegraded = computed(() => systemStatus.value === 'DEGRADED')

  function syncChainSummary(summary: ChainSummary) {
    chainSummary.value = summary
    besuDiagnostic.value = toBesuDiagnostic(summary)
    governanceSummary.value.blockNumber = summary.latestBlockNumber ?? null
    governanceSummary.value.validatorCount = summary.validatorsCount ?? governanceSummary.value.validatorCount
  }

  function applySecurityEvents(events: SecurityEvent[]) {
    recentSecurityEvents.value = events.filter(event => isSecurityEvent(event.event_type)).slice(0, 12)
    const decisions = recentSecurityEvents.value.filter(event => {
      const type = event.event_type?.toLowerCase() ?? ''
      return type.includes('ota') || type.includes('digital_key') || type.includes('v2x') || type.includes('signal')
    })

    securitySummary.value = {
      totalDecisions: decisions.length,
      allowCount: decisions.filter(event => classifyVerdict(event.result ?? '') === 'ALLOW').length,
      denyCount: decisions.filter(event => classifyVerdict(event.result ?? '') === 'DENY').length,
      confirmedCount: decisions.filter(event => classifyVerdict(event.result ?? '') === 'CONFIRMED').length,
      candidateCount: decisions.filter(event => classifyVerdict(event.result ?? '') === 'CANDIDATE').length,
      rejectedCount: decisions.filter(event => classifyVerdict(event.result ?? '') === 'REJECTED').length,
    }
  }

  function applyGatewayHealth(gateway: { healthy: boolean; profile?: Record<string, unknown> | null }) {
    gatewayHealthy.value = gateway.healthy
    gatewayProfile.value = gateway.profile ?? null
    const profile = gateway.profile ?? null
    const healthDegraded = !gateway.healthy && profile != null
    const fleetOnline = fleetSummary.value.onlineGateways > 0 || fleetSummary.value.heartbeatHealthyVehicles > 0
    const boundGateway = fleetSummary.value.boundGateways > 0
    const bindingActive = (profile?.binding_status as string | undefined)?.toUpperCase() === 'ACTIVE'
    const profileCloudBacked = (profile?.profile_source as string | undefined)?.toUpperCase() === 'CLOUD_API'
    const reachable = gateway.healthy || profile != null || (fleetOnline && boundGateway)
    gatewayDiagnostic.value = {
      reachable,
      healthOk: gateway.healthy,
      healthDegraded: healthDegraded || (!gateway.healthy && fleetOnline && boundGateway),
      profileSource: (profile?.profile_source as string | undefined) ?? (fleetOnline ? 'FLEET_API' : null),
      bindingStatus: (profile?.binding_status as string | undefined) ?? (boundGateway ? 'ACTIVE' : null),
      identityStatus: (profile?.identity_status as string | undefined) ?? null,
      activeGrants: countActiveGrants(profile),
      lastHeartbeat: (profile?.last_heartbeat as string | undefined) ?? null,
      closureScore: profileCloudBacked || bindingActive
        ? computeGatewayClosure(gateway)
        : (reachable ? 60 : computeGatewayClosure(gateway)),
    }
  }

  function applyEvidenceData(status: EvidenceStatus | null, batches: EvidenceBatch[], pendingEvents: EvidenceEvent[]) {
    const pendingReceiptBatches = batches.filter(batch => batch.status === 'PENDING_RECEIPT').length
    const anchoredBatches = batches.filter(batch => batch.status === 'ANCHORED' && batch.block_number != null && batch.block_number > 0).length
    const failedBatches = batches.filter(batch => batch.status === 'FAILED' || batch.status === 'CHAIN_UNAVAILABLE').length
    const totalEvents = status?.total_events ?? 0
    const pendingCount = status?.pending_count ?? 0
    const anchoredCount = status?.anchored_count ?? 0
    const pendingUpload = pendingEvents.filter(event => event.anchor_status === 'UPLOADED' || event.anchor_status === 'LOCAL_ONLY' || event.anchor_status === 'PENDING').length
    const pendingAnchor = Math.max(0, pendingCount - pendingReceiptBatches)

    evidenceSummary.value = {
      pendingUpload,
      pendingAnchor,
      pendingReceipt: pendingReceiptBatches,
      anchored: anchoredCount,
      failedRetry: failedBatches,
    }

    const effectiveBatches = status?.batch_count ?? batches.length
    evidenceDiagnostic.value = {
      totalEvents,
      pendingCount,
      pendingReceiptCount: pendingReceiptBatches,
      anchoredCount,
      batchCount: effectiveBatches,
      lastAnchorTime: status?.last_anchor_time ?? null,
      failedRetry: failedBatches,
      anchorRate: effectiveBatches > 0 ? Math.round((anchoredBatches / effectiveBatches) * 100) : (anchoredCount > 0 ? 100 : null),
      acceptanceIncomplete: totalEvents > 0 && anchoredCount === 0 && pendingReceiptBatches === 0,
    }
  }

  function updateSystemStatus() {
    systemStatus.value = computeSystemStatus({
      cloud_api: coreServiceStatus.value.cloud_api || 'NO_DATA',
      database: coreServiceStatus.value.database || 'NO_DATA',
      storage: coreServiceStatus.value.storage || 'NO_DATA',
      besu: coreServiceStatus.value.besu || 'NO_DATA',
    })
  }

  async function refresh() {
    loadState.value = 'loading'
    error.value = null

    const updatedAt = new Date().toISOString()
    const results = await Promise.allSettled([
      dashboardApi.getRuntimeMatrix(),
      dashboardApi.getFleetStatus(),
      dashboardApi.getEvidenceStatus(),
      dashboardApi.getChainStatus(),
      dashboardApi.getSecurityStream(20),
      dashboardApi.getGatewayHealth(),
      dashboardApi.getSimulatorHealth(),
      dashboardApi.getBesuValidators(),
      dashboardApi.getDigitalKeyStatus(),
      dashboardApi.getV2xCandidates(),
      dashboardApi.getGovernanceIdentities(),
      dashboardApi.getGovernanceAuthorizations(),
      dashboardApi.getEvidenceBatches(),
      dashboardApi.getPendingEvidence(),
      dashboardApi.getGovernanceRevocations(),
      dashboardApi.getGatewayBindings(),
    ])

    let failures = 0
    const countFailure = (status: PromiseSettledResult<unknown>) => {
      if (status.status === 'rejected') failures += 1
    }
    results.forEach(countFailure)

    if (results[0].status === 'fulfilled') runtimeMatrix.value = results[0].value
    if (results[1].status === 'fulfilled') {
      const fleet = results[1].value as FleetStatus
      const bindings = results[15].status === 'fulfilled' ? results[15].value : []
      const boundGateways = Array.isArray(bindings) && bindings.length > 0 ? bindings.length : (fleet.total_gateways ?? 0)
      const registeredVehicles = fleet.total_vehicles ?? 0
      const onlineGateways = fleet.online_gateways ?? 0
      fleetSummary.value = {
        registeredVehicles,
        boundGateways,
        onlineGateways,
        abnormalBindings: Math.max(0, registeredVehicles - boundGateways),
        heartbeatHealthyVehicles: Math.min(boundGateways, onlineGateways),
      }
    }

    const evidenceStatus = results[2].status === 'fulfilled' ? results[2].value : null
    const evidenceBatches = results[12].status === 'fulfilled' ? results[12].value : []
    const pendingEvidence = results[13].status === 'fulfilled' ? results[13].value : []
    applyEvidenceData(evidenceStatus as EvidenceStatus | null, evidenceBatches as EvidenceBatch[], pendingEvidence as EvidenceEvent[])

    const validators = results[7].status === 'fulfilled' ? results[7].value : undefined
    syncChainSummary(buildChainSummary({
      chainStatus: results[3].status === 'fulfilled' ? results[3].value as ChainStatus : undefined,
      validators: validators as Validator[] | undefined,
      error: results[3].status === 'rejected' ? '链状态未加载' : undefined,
      updatedAt,
    }))

    if (results[4].status === 'fulfilled') applySecurityEvents(results[4].value as SecurityEvent[])
    if (results[5].status === 'fulfilled') applyGatewayHealth(results[5].value)
    if (results[6].status === 'fulfilled') simulatorHealthy.value = results[6].value.healthy

    if (results[8].status === 'fulfilled') {
      const raw = results[8].value as Record<string, unknown>
      const active = (raw.active_grants as number | undefined) ?? (raw.active as number | undefined) ?? 0
      const revoked = (raw.revoked as number | undefined) ?? 0
      const expired = (raw.expired as number | undefined) ?? 0
      dkSummary.value = {
        activeGrants: active,
        revokedExpired: revoked + expired,
        totalGrants: active + revoked + expired,
      }
    }

    if (results[9].status === 'fulfilled') {
      const raw = results[9].value as Record<string, unknown>
      const candidateCount = (raw.candidate_count as number | undefined) ?? ((raw.candidates as unknown[] | undefined)?.length ?? 0)
      const confirmedCount = (raw.confirmed_count as number | undefined) ?? 0
      v2xSummary.value = {
        candidateCount,
        confirmedCount,
        totalCount: candidateCount + confirmedCount,
      }
    }

    if (results[10].status === 'fulfilled') governanceSummary.value.activeIdentities = Array.isArray(results[10].value) ? results[10].value.length : 0
    if (results[11].status === 'fulfilled') governanceSummary.value.activeAuthorizations = Array.isArray(results[11].value) ? results[11].value.length : 0
    if (results[14].status === 'fulfilled') governanceSummary.value.revocationCount = Array.isArray(results[14].value) ? results[14].value.length : 0

    lastUpdatedAt.value = updatedAt
    isStale.value = false
    updateSystemStatus()

    if (failures === results.length) {
      loadState.value = 'error'
      error.value = 'Dashboard 数据全部加载失败'
    } else if (failures > 0) {
      loadState.value = 'partial'
      error.value = '部分 Dashboard 数据加载失败'
    } else {
      loadState.value = 'ready'
    }
  }

  async function poll() {
    const updatedAt = new Date().toISOString()
    const results = await Promise.allSettled([
      dashboardApi.getRuntimeMatrix(),
      dashboardApi.getChainStatus(),
      dashboardApi.getEvidenceStatus(),
      dashboardApi.getGatewayHealth(),
      dashboardApi.getEvidenceBatches(),
      dashboardApi.getPendingEvidence(),
      dashboardApi.getBesuValidators(),
    ])

    if (results[0].status === 'fulfilled') runtimeMatrix.value = results[0].value
    else isStale.value = true

    const validators = results[6].status === 'fulfilled' ? results[6].value : undefined
    syncChainSummary(buildChainSummary({
      chainStatus: results[1].status === 'fulfilled' ? results[1].value as ChainStatus : undefined,
      validators: validators as Validator[] | undefined,
      error: results[1].status === 'rejected' ? '链状态轮询失败' : undefined,
      updatedAt,
    }))

    applyEvidenceData(
      results[2].status === 'fulfilled' ? results[2].value : null,
      results[4].status === 'fulfilled' ? results[4].value as EvidenceBatch[] : [],
      results[5].status === 'fulfilled' ? results[5].value as EvidenceEvent[] : [],
    )

    if (results[3].status === 'fulfilled') applyGatewayHealth(results[3].value)

    lastUpdatedAt.value = updatedAt
    isStale.value = false
    updateSystemStatus()

    loadState.value = results.some(result => result.status === 'rejected') ? 'partial' : 'ready'
  }

  return {
    loadState,
    lastUpdatedAt,
    isStale,
    error,
    systemStatus,
    runtimeMatrix,
    gatewayHealthy,
    gatewayProfile,
    simulatorHealthy,
    fleetSummary,
    securitySummary,
    evidenceSummary,
    governanceSummary,
    dkSummary,
    v2xSummary,
    recentSecurityEvents,
    gatewayDiagnostic,
    evidenceDiagnostic,
    chainSummary,
    besuDiagnostic,
    coreDepDiagnostics,
    coreDepHealthRate,
    besuBlockNumber,
    coreServiceStatus,
    isSystemReady,
    isSystemDegraded,
    attackAlertSummary,
    highRiskEvents,
    gatewayFleetRisk,
    evidenceRiskPosture,
    riskSourceSummary,
    apiServiceAnomalies,
    refresh,
    poll,
  }
})
