import { request, ApiError } from './http'

export interface UserOperationAuditLog {
  id: number
  action: string
  status: string
  actor_id?: number | null
  actor_username: string
  target_type: string
  target_id: string
  reason?: string | null
  request_ip?: string | null
  request_method?: string | null
  request_path?: string | null
  created_at: string
}

export function getUserOperationAuditLogs(): Promise<UserOperationAuditLog[]> {
  return request<UserOperationAuditLog[]>({
    method: 'GET',
    url: '/audit/user-operations'
  })
}

// ===========================================================================
// Unified Audit timeline (P0 backend aggregation)
// ===========================================================================
//
// Backs GET /api/v1/audit/unified. Replaces the frontend's Promise.allSettled
// scrape of operator-audit / evidence / trust / governance APIs with a single
// backend-driven timeline. Per-source failures are surfaced in the Sources
// array (status PARTIAL/ERROR/NOT_CONFIGURED) but the overall response stays
// 200 unless every source fails.
//
// Honesty contract:
//   - Evidence anchor entries with status=ANCHORED but empty tx_hash or
//     block_number are downgraded to PENDING_RECEIPT.
//   - Merkle entries return merkle_root only (never batch_root).
//   - Command AUD-09/10/11 events that are not implemented return PLANNED,
//     never SUCCESS.

export type UnifiedAuditDomain =
  | 'all' | 'ota' | 'digital_key' | 'v2x' | 'governance' | 'evidence' | 'system' | 'chain'

export type UnifiedAuditSource =
  | 'all' | 'operator_audit' | 'evidence_event' | 'trust_event' | 'anchor'

export type UnifiedAuditStatus =
  | 'all' | 'SUCCESS' | 'FAILED' | 'ANCHORED' | 'PENDING_RECEIPT'
  | 'PLANNED' | 'SKIPPED' | 'NOT_EXECUTED'

export interface UnifiedAuditQuery {
  domain?: UnifiedAuditDomain
  source?: UnifiedAuditSource
  status?: UnifiedAuditStatus
  entity_id?: string
  vehicle_id?: string
  gateway_id?: string
  evidence_id?: string
  from?: string // RFC3339
  to?: string // RFC3339
  limit?: number // default 100, max 500
  offset?: number
}

export interface UnifiedAuditEntry {
  id: string
  source: 'operator_audit' | 'evidence_event' | 'trust_event' | 'anchor'
  domain: 'ota' | 'digital_key' | 'v2x' | 'governance' | 'evidence' | 'system' | 'chain'
  action: string
  actor: string
  target_type: string
  target_id: string
  vehicle_id?: string
  gateway_id?: string
  status: string
  status_reason?: string
  detail?: string
  evidence_id?: string
  batch_id?: string
  merkle_root?: string
  tx_hash?: string
  block_number?: number
  timestamp: string
}

export type UnifiedAuditSourceStatus =
  'OK' | 'EMPTY' | 'PARTIAL' | 'ERROR' | 'NOT_CONFIGURED'

export interface UnifiedAuditSourceState {
  source: string
  status: UnifiedAuditSourceStatus
  count: number
  error?: string
}

export interface UnifiedAuditResponse {
  total: number
  limit: number
  offset: number
  generated_at: string
  entries: UnifiedAuditEntry[]
  sources: UnifiedAuditSourceState[]
}

/**
 * getUnifiedAudit calls GET /api/v1/audit/unified.
 *
 * Throws ApiError with code='NOT_IMPLEMENTED' (status 501) when the backend
 * aggregation service is not wired. The caller should fall back to legacy
 * frontend aggregation only on NOT_IMPLEMENTED.
 */
export function getUnifiedAudit(query: UnifiedAuditQuery = {}): Promise<UnifiedAuditResponse> {
  const params: Record<string, string> = {}
  if (query.domain) params.domain = query.domain
  if (query.source) params.source = query.source
  if (query.status) params.status = query.status
  if (query.entity_id) params.entity_id = query.entity_id
  if (query.vehicle_id) params.vehicle_id = query.vehicle_id
  if (query.gateway_id) params.gateway_id = query.gateway_id
  if (query.evidence_id) params.evidence_id = query.evidence_id
  if (query.from) params.from = query.from
  if (query.to) params.to = query.to
  if (query.limit !== undefined) params.limit = String(query.limit)
  if (query.offset !== undefined) params.offset = String(query.offset)

  return request<UnifiedAuditResponse>({
    method: 'GET',
    url: '/audit/unified',
    params
  })
}

/**
 * isUnifiedAuditNotImplemented returns true when the caught error indicates
 * the backend aggregation endpoint returned 501 NOT_IMPLEMENTED, signalling
 * the caller should fall back to legacy frontend aggregation.
 */
export function isUnifiedAuditNotImplemented(err: unknown): boolean {
  return err instanceof ApiError && err.code === 'NOT_IMPLEMENTED'
}

// ===========================================================================
// AUD acceptance status (P0 backend aggregation)
// ===========================================================================
//
// Backs GET /api/v1/audit/aud-status. This is the single source of truth for
// the operations console's release-gate / AUD-01..AUD-16 acceptance panel.
// The frontend MUST NOT hardcode AUD status in constants; it consumes this
// endpoint and renders the items + release gate summary.
//
// Phase 1 returns Source=STATIC_SNAPSHOT (code-embedded authoritative table
// inside audstatussvc). Future phases may swap to DB- or report-derived
// sources without changing the response contract.
//
// Honesty contract:
//   - AUD-09/10/11 (Command worker full chain) -> PLANNED, never CLOSED.
//   - CapacityTest -> READY_FOR_LOADTEST, never PASS without a real run.
//   - ContractsTest -> SKIPPED when Hardhat node_modules missing.
//   - GatewayCTest -> NOT_EXECUTED when CTest reports "No tests were found".
//   - GitMetadata BROKEN -> ReleaseTag BLOCKED, never AVAILABLE.

export type AudStatus = 'CLOSED' | 'PLANNED' | 'PARTIAL' | 'FAILED' | 'SKIPPED' | 'NOT_EXECUTED'
export type AudSeverity = 'success' | 'warning' | 'danger' | 'neutral'
export type AudOverall = 'FULL_PASS' | 'PARTIAL_PASS' | 'FAIL'
export type AudSource = 'DB' | 'STATIC_SNAPSHOT' | 'REPORT_DERIVED'

export interface AudSummary {
  closed: number
  planned: number
  partial: number
  failed: number
  total: number
}

export interface AudStatusItem {
  aud_id: string
  title: string
  status: AudStatus
  severity: AudSeverity
  description: string
  evidence_refs: string[]
  last_verified_at?: string
  notes?: string
}

export interface ReleaseGateSummary {
  git_metadata: 'OK' | 'BROKEN'
  release_tag: 'AVAILABLE' | 'BLOCKED'
  clean_snapshot: 'AVAILABLE' | 'PARTIAL_VALID' | 'NOT_AVAILABLE'
  capacity_test: 'PASS' | 'READY_FOR_LOADTEST' | 'NOT_EXECUTED'
  contracts_test: 'PASS' | 'SKIPPED' | 'NOT_EXECUTED'
  gateway_ctest: 'PASS' | 'NOT_EXECUTED'
  overall: AudOverall
}

export interface AudStatusResponse {
  overall: AudOverall
  generated_at: string
  source: AudSource
  summary: AudSummary
  items: AudStatusItem[]
  release_gate: ReleaseGateSummary
}

/**
 * getAudStatus calls GET /api/v1/audit/aud-status.
 *
 * Throws ApiError with code='NOT_IMPLEMENTED' (status 501) when the backend
 * AUD status service is not wired.
 */
export function getAudStatus(): Promise<AudStatusResponse> {
  return request<AudStatusResponse>({
    method: 'GET',
    url: '/audit/aud-status'
  })
}

/**
 * isAudStatusNotImplemented returns true when the caught error indicates the
 * backend AUD status endpoint returned 501 NOT_IMPLEMENTED.
 */
export function isAudStatusNotImplemented(err: unknown): boolean {
  return err instanceof ApiError && err.code === 'NOT_IMPLEMENTED'
}
