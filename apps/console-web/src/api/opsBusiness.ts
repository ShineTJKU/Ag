/**
 * Ops Business State Machine API — Digital Key / V2X / Governance reputation.
 *
 * These are the new P0 backend-aggregation endpoints that replace the
 * frontend's legacy混合 of ota_key_grants + client-payload authorization
 * fields + scattered v2x candidate pool display.
 *
 * Honesty contract (project_memory):
 *   - tx_hash / block_number are only present when truly anchored; an empty
 *     tx_hash or block_number <= 0 MUST NOT be reported as ANCHORED.
 *   - chain_checkpoint_status='NOT_CONFIGURED' is returned honestly, never
 *     upgraded to PASS.
 *   - on_chain_checked=false must NOT be displayed as链上 PASS.
 *   - BACKEND_REQUIRED (501) means the backend service is not configured;
 *     the frontend MUST NOT fake PASS.
 *
 * Routes (all JWT-protected):
 *   Digital Key:
 *     GET    /digital-key/ops/requests
 *     POST   /digital-key/ops/requests
 *     GET    /digital-key/ops/requests/{request_id}
 *     POST   /digital-key/ops/requests/{request_id}/decision
 *     GET    /digital-key/ops/grants
 *     GET    /digital-key/ops/grants/{grant_id}
 *     POST   /digital-key/ops/grants/{grant_id}/revoke
 *     GET    /digital-key/ops/audit-timeline
 *   V2X:
 *     GET    /v2x/ops/candidates
 *     POST   /v2x/ops/candidates
 *     GET    /v2x/ops/candidates/{candidate_id}
 *     POST   /v2x/ops/candidates/{candidate_id}/action
 *     POST   /v2x/ops/candidates/{candidate_id}/support
 *     GET    /v2x/ops/events
 *     GET    /v2x/ops/reputation/{subject_id}
 *   Governance:
 *     GET    /governance/ops/reputation/{subject_id}
 *     GET    /governance/ops/reputation-events
 *     POST   /governance/ops/reputation/{subject_id}/checkpoint
 *     POST   /governance/ops/reputation/{subject_id}/event
 *     GET    /governance/ops/reputation-checkpoints/{checkpoint_id}
 *     GET    /governance/ops/trust-events
 */
import { request, ApiError } from './http'

// ============================================================================
// Digital Key Ops — independent lifecycle (NOT parasitic on ota_key_grants)
// ============================================================================

export interface DigitalKeyRequestDetail {
  request_id: string
  vehicle_id: string
  gateway_id: string
  requester_id: string
  device_id: string
  requested_scopes: string[]
  valid_from: string | null
  valid_until: string
  reason: string
  risk_level: string
  risk_reasons: string[] | null
  status: string
  decision: string | null
  decision_reason: string | null
  decided_by: string | null
  decided_at: string | null
  grant_id: string | null
  evidence_id: string | null
  anchor_status: string | null
  tx_hash: string | null
  block_number: number | null
  created_at: string
  updated_at: string
}

export interface DigitalKeyGrantDetail {
  grant_id: string
  request_id: string
  vehicle_id: string
  gateway_id: string
  holder_id: string
  device_id: string
  scopes: string[]
  status: string
  valid_from: string
  valid_until: string
  revoked_at: string | null
  revoked_by: string | null
  revoke_reason: string | null
  evidence_id: string | null
  revoke_evidence_id: string | null
  anchor_status: string | null
  tx_hash: string | null
  block_number: number | null
  created_at: string
  updated_at: string
}

export interface DigitalKeyAuditEntry {
  audit_id: string
  grant_id: string | null
  request_id: string | null
  vehicle_id: string
  gateway_id: string
  device_id: string
  access_result: string
  reason_code: string | null
  evidence_id: string | null
  created_at: string
}

export interface ListDigitalKeyRequestsQuery {
  vehicle_id?: string
  gateway_id?: string
  status?: string
  limit?: number
  offset?: number
}

export interface ListDigitalKeyGrantsQuery {
  vehicle_id?: string
  gateway_id?: string
  status?: string
  limit?: number
  offset?: number
}

export interface CreateDigitalKeyRequestPayload {
  request_id: string
  vehicle_id: string
  gateway_id: string
  requester_id: string
  device_id?: string
  requested_scopes: string[]
  valid_from?: string
  valid_until: string
  reason?: string
}

export interface DecideDigitalKeyRequestPayload {
  decision: 'APPROVE' | 'REJECT'
  decided_by: string
  decision_reason?: string
}

export interface RevokeDigitalKeyGrantPayload {
  revoked_by: string
  reason: string
}

export interface PagedList<T> {
  total: number
  limit: number
  offset: number
  items: T[]
}

export interface DecideRequestResponse {
  request: DigitalKeyRequestDetail
  grant: DigitalKeyGrantDetail | null
  grant_error?: string
}

export function listDigitalKeyOpsRequests(
  q: ListDigitalKeyRequestsQuery = {}
): Promise<PagedList<DigitalKeyRequestDetail>> {
  const params = new URLSearchParams()
  if (q.vehicle_id) params.set('vehicle_id', q.vehicle_id)
  if (q.gateway_id) params.set('gateway_id', q.gateway_id)
  if (q.status) params.set('status', q.status)
  if (q.limit) params.set('limit', String(q.limit))
  if (q.offset) params.set('offset', String(q.offset))
  const qs = params.toString()
  return request<PagedList<DigitalKeyRequestDetail>>({
    method: 'GET',
    url: `/digital-key/ops/requests${qs ? `?${qs}` : ''}`
  })
}

export function createDigitalKeyOpsRequest(
  payload: CreateDigitalKeyRequestPayload
): Promise<DigitalKeyRequestDetail> {
  return request<DigitalKeyRequestDetail>({
    method: 'POST',
    url: '/digital-key/ops/requests',
    data: payload
  })
}

export function getDigitalKeyOpsRequest(
  requestId: string
): Promise<DigitalKeyRequestDetail> {
  return request<DigitalKeyRequestDetail>({
    method: 'GET',
    url: `/digital-key/ops/requests/${encodeURIComponent(requestId)}`
  })
}

export function decideDigitalKeyOpsRequest(
  requestId: string,
  payload: DecideDigitalKeyRequestPayload
): Promise<DecideRequestResponse> {
  return request<DecideRequestResponse>({
    method: 'POST',
    url: `/digital-key/ops/requests/${encodeURIComponent(requestId)}/decision`,
    data: payload
  })
}

export function listDigitalKeyOpsGrants(
  q: ListDigitalKeyGrantsQuery = {}
): Promise<PagedList<DigitalKeyGrantDetail>> {
  const params = new URLSearchParams()
  if (q.vehicle_id) params.set('vehicle_id', q.vehicle_id)
  if (q.gateway_id) params.set('gateway_id', q.gateway_id)
  if (q.status) params.set('status', q.status)
  if (q.limit) params.set('limit', String(q.limit))
  if (q.offset) params.set('offset', String(q.offset))
  const qs = params.toString()
  return request<PagedList<DigitalKeyGrantDetail>>({
    method: 'GET',
    url: `/digital-key/ops/grants${qs ? `?${qs}` : ''}`
  })
}

export function getDigitalKeyOpsGrant(
  grantId: string
): Promise<DigitalKeyGrantDetail> {
  return request<DigitalKeyGrantDetail>({
    method: 'GET',
    url: `/digital-key/ops/grants/${encodeURIComponent(grantId)}`
  })
}

export function revokeDigitalKeyOpsGrant(
  grantId: string,
  payload: RevokeDigitalKeyGrantPayload
): Promise<DigitalKeyGrantDetail> {
  return request<DigitalKeyGrantDetail>({
    method: 'POST',
    url: `/digital-key/ops/grants/${encodeURIComponent(grantId)}/revoke`,
    data: payload
  })
}

export function getDigitalKeyOpsAuditTimeline(params: {
  vehicle_id?: string
  gateway_id?: string
  limit?: number
  offset?: number
} = {}): Promise<PagedList<DigitalKeyAuditEntry>> {
  const query = new URLSearchParams()
  if (params.vehicle_id) query.set('vehicle_id', params.vehicle_id)
  if (params.gateway_id) query.set('gateway_id', params.gateway_id)
  if (params.limit) query.set('limit', String(params.limit))
  if (params.offset) query.set('offset', String(params.offset))
  const qs = query.toString()
  return request<PagedList<DigitalKeyAuditEntry>>({
    method: 'GET',
    url: `/digital-key/ops/audit-timeline${qs ? `?${qs}` : ''}`
  })
}

// ============================================================================
// V2X Ops — candidate / support / decision / reputation / evidence
// ============================================================================

export interface V2XCandidateDetail {
  candidate_id: string
  event_id: string
  subject_id: string
  vehicle_id: string
  gateway_id: string
  event_type: string
  payload_hash: string
  risk_level: string
  status: string
  support_count: number
  node_count: number
  threshold: number
  first_seen_at: string
  last_seen_at: string
  expires_at: string
  decision: string | null
  decision_reason: string | null
  decided_at: string | null
  evidence_id: string
  anchor_status: string
  tx_hash: string
  block_number: number
  created_at: string
  updated_at: string
}

export interface V2XSupportEntry {
  support_id: string
  candidate_id: string
  source_id: string
  vehicle_id: string
  gateway_id: string
  support_type: string
  payload_hash: string
  signature_status: string
  reputation_snapshot: number
  created_at: string
}

export interface V2XEventEntry {
  trust_event_id: string
  subject_id: string
  vehicle_id: string
  gateway_id: string
  domain: string
  event_type: string
  reason_code: string
  score_before: number | null
  score_after: number | null
  service_status_before: string
  service_status_after: string
  evidence_id: string
  created_at: string
}

export interface V2XReputationDetail {
  subject_id: string
  score: number
  level?: string
  trust_level?: string
  service_status: string
  risk_level?: string
  event_count?: number
  positive_count?: number
  negative_count?: number
  consecutive_rejected?: number
  last_event_id?: string
  last_reason_code?: string
  last_event_at?: string
  last_updated_at?: string
  version?: number
  source: 'v2x_reputation' | 'entity_reputation'
  /** Always false — V2X reputation is NOT blockchain node rating. */
  chain_node_reputation: false
}

export interface ListV2XCandidatesQuery {
  subject_id?: string
  vehicle_id?: string
  gateway_id?: string
  status?: string
  limit?: number
  offset?: number
}

export interface IngestV2XCandidatePayload {
  candidate_id: string
  event_id?: string
  subject_id: string
  vehicle_id?: string
  gateway_id?: string
  event_type: string
  payload_hash?: string
  risk_level?: string
  threshold?: number
  expires_at: string
}

export interface AddV2XSupportPayload {
  source_id: string
  vehicle_id?: string
  gateway_id?: string
  support_type: string
  payload_hash?: string
  signature_status?: string
  reputation_snapshot?: number
}

export type V2XCandidateAction =
  | 'MARK_TRUSTED'
  | 'MARK_REJECTED'
  | 'CLEAR_EXPIRED'
  | 'MARK_RISK'
  | 'EXPORT_EVIDENCE'

export interface V2XCandidateActionPayload {
  action: V2XCandidateAction
  decision_reason?: string
  /** Required for CLEAR_EXPIRED (二次确认). */
  confirm?: boolean
}

export function listV2XOpsCandidates(
  q: ListV2XCandidatesQuery = {}
): Promise<PagedList<V2XCandidateDetail>> {
  const params = new URLSearchParams()
  if (q.subject_id) params.set('subject_id', q.subject_id)
  if (q.vehicle_id) params.set('vehicle_id', q.vehicle_id)
  if (q.gateway_id) params.set('gateway_id', q.gateway_id)
  if (q.status) params.set('status', q.status)
  if (q.limit) params.set('limit', String(q.limit))
  if (q.offset) params.set('offset', String(q.offset))
  const qs = params.toString()
  return request<PagedList<V2XCandidateDetail>>({
    method: 'GET',
    url: `/v2x/ops/candidates${qs ? `?${qs}` : ''}`
  })
}

export function ingestV2XOpsCandidate(
  payload: IngestV2XCandidatePayload
): Promise<V2XCandidateDetail> {
  return request<V2XCandidateDetail>({
    method: 'POST',
    url: '/v2x/ops/candidates',
    data: payload
  })
}

export function getV2XOpsCandidate(candidateId: string): Promise<{
  candidate: V2XCandidateDetail
  supports: V2XSupportEntry[]
}> {
  return request<{ candidate: V2XCandidateDetail; supports: V2XSupportEntry[] }>({
    method: 'GET',
    url: `/v2x/ops/candidates/${encodeURIComponent(candidateId)}`
  })
}

export function postV2XOpsCandidateAction(
  candidateId: string,
  payload: V2XCandidateActionPayload
): Promise<unknown> {
  return request<unknown>({
    method: 'POST',
    url: `/v2x/ops/candidates/${encodeURIComponent(candidateId)}/action`,
    data: payload
  })
}

export function addV2XOpsCandidateSupport(
  candidateId: string,
  payload: AddV2XSupportPayload
): Promise<V2XCandidateDetail> {
  return request<V2XCandidateDetail>({
    method: 'POST',
    url: `/v2x/ops/candidates/${encodeURIComponent(candidateId)}/support`,
    data: payload
  })
}

export function listV2XOpsEvents(params: {
  subject_id?: string
  vehicle_id?: string
  gateway_id?: string
  limit?: number
  offset?: number
} = {}): Promise<PagedList<V2XEventEntry>> {
  const query = new URLSearchParams()
  if (params.subject_id) query.set('subject_id', params.subject_id)
  if (params.vehicle_id) query.set('vehicle_id', params.vehicle_id)
  if (params.gateway_id) query.set('gateway_id', params.gateway_id)
  if (params.limit) query.set('limit', String(params.limit))
  if (params.offset) query.set('offset', String(params.offset))
  const qs = query.toString()
  return request<PagedList<V2XEventEntry>>({
    method: 'GET',
    url: `/v2x/ops/events${qs ? `?${qs}` : ''}`
  })
}

export function getV2XOpsReputation(subjectId: string): Promise<V2XReputationDetail> {
  return request<V2XReputationDetail>({
    method: 'GET',
    url: `/v2x/ops/reputation/${encodeURIComponent(subjectId)}`
  })
}

// ============================================================================
// Governance Reputation Ops — business entity reputation
// (NOT Besu consensus node reputation — that's /governance/trusted-nodes)
// ============================================================================

export interface EntityReputationState {
  subject_id: string
  subject_type: string
  score: number
  trust_level: string
  service_status: string
  risk_level: string
  positive_count: number
  negative_count: number
  last_event_id: string
  last_reason_code: string
  last_updated_at: string
  version: number
}

export interface ReputationEventRecord {
  reputation_event_id: string
  subject_id: string
  subject_type: string
  domain: string
  event_type: string
  score_before: number
  score_delta: number
  score_after: number
  trust_level_before: string
  trust_level_after: string
  service_status_before: string
  service_status_after: string
  reason_code: string
  source_event_id: string
  evidence_id: string
  anchor_status: string
  tx_hash: string
  block_number: number
  idempotency_key: string
  created_at: string
}

export interface ReputationCheckpoint {
  checkpoint_id: string
  subject_id: string
  score: number
  trust_level: string
  service_status: string
  event_count: number
  events_root: string
  evidence_batch_id: string
  merkle_root: string
  anchor_status: string
  tx_hash: string
  block_number: number
  /**
   * Always false — chain checkpoint contract is NOT_CONFIGURED. The API MUST
   * NOT upgrade this to true. The frontend MUST NOT display链上 PASS when
   * this is false.
   */
  on_chain_checked: boolean
  on_chain_root_match: boolean
  /** Always 'NOT_CONFIGURED' until a chain checkpoint contract is deployed. */
  chain_checkpoint_status: 'NOT_CONFIGURED' | 'PENDING' | 'ANCHORED' | 'FAILED'
  /** Evidence anchor status — separate from chain checkpoint status. */
  evidence_anchor_status?: string
  created_at: string
}

export interface GetGovernanceReputationResponse extends EntityReputationState {
  recent_events: ReputationEventRecord[]
  recent_events_total: number
  /** Always 'NOT_CONFIGURED' — no chain checkpoint contract deployed. */
  chain_checkpoint_status: 'NOT_CONFIGURED' | 'PENDING' | 'ANCHORED' | 'FAILED'
}

export interface ApplyGovernanceReputationEventPayload {
  subject_type: string
  domain: string
  event_type: string
  score_delta: number
  reason_code?: string
  source_event_id?: string
  /** Required — prevents double-deduction on retry. */
  idempotency_key: string
}

export function getGovernanceReputation(
  subjectId: string,
  params: { event_limit?: number } = {}
): Promise<GetGovernanceReputationResponse> {
  const query = new URLSearchParams()
  if (params.event_limit) query.set('event_limit', String(params.event_limit))
  const qs = query.toString()
  return request<GetGovernanceReputationResponse>({
    method: 'GET',
    url: `/governance/ops/reputation/${encodeURIComponent(subjectId)}${qs ? `?${qs}` : ''}`
  })
}

export function listGovernanceReputationEvents(params: {
  subject_id: string
  limit?: number
  offset?: number
}): Promise<PagedList<ReputationEventRecord>> {
  const query = new URLSearchParams()
  query.set('subject_id', params.subject_id)
  if (params.limit) query.set('limit', String(params.limit))
  if (params.offset) query.set('offset', String(params.offset))
  return request<PagedList<ReputationEventRecord>>({
    method: 'GET',
    url: `/governance/ops/reputation-events?${query.toString()}`
  })
}

export function createGovernanceReputationCheckpoint(
  subjectId: string
): Promise<ReputationCheckpoint> {
  return request<ReputationCheckpoint>({
    method: 'POST',
    url: `/governance/ops/reputation/${encodeURIComponent(subjectId)}/checkpoint`
  })
}

export function applyGovernanceReputationEvent(
  subjectId: string,
  payload: ApplyGovernanceReputationEventPayload
): Promise<{ state: EntityReputationState; event: ReputationEventRecord }> {
  return request<{ state: EntityReputationState; event: ReputationEventRecord }>({
    method: 'POST',
    url: `/governance/ops/reputation/${encodeURIComponent(subjectId)}/event`,
    data: payload
  })
}

export function getGovernanceReputationCheckpoint(
  checkpointId: string
): Promise<ReputationCheckpoint> {
  return request<ReputationCheckpoint>({
    method: 'GET',
    url: `/governance/ops/reputation-checkpoints/${encodeURIComponent(checkpointId)}`
  })
}

export function listGovernanceOpsTrustEvents(params: {
  domain?: string
  subject_id?: string
  vehicle_id?: string
  gateway_id?: string
  limit?: number
  offset?: number
} = {}): Promise<PagedList<unknown>> {
  const query = new URLSearchParams()
  if (params.domain) query.set('domain', params.domain)
  if (params.subject_id) query.set('subject_id', params.subject_id)
  if (params.vehicle_id) query.set('vehicle_id', params.vehicle_id)
  if (params.gateway_id) query.set('gateway_id', params.gateway_id)
  if (params.limit) query.set('limit', String(params.limit))
  if (params.offset) query.set('offset', String(params.offset))
  return request<PagedList<unknown>>({
    method: 'GET',
    url: `/governance/ops/trust-events?${query.toString()}`
  })
}

// ============================================================================
// Helpers — ANCHORED honesty & BACKEND_REQUIRED detection
// ============================================================================

/**
 * isAnchored returns true only when anchor_status='ANCHORED' AND tx_hash is
 * non-empty AND block_number > 0. This is the canonical ANCHORED honesty
 * check — use it everywhere the frontend displays anchor status.
 */
export function isAnchored(
  anchorStatus: string | null | undefined,
  txHash: string | null | undefined,
  blockNumber: number | null | undefined
): boolean {
  if (anchorStatus !== 'ANCHORED') return false
  if (!txHash || txHash === '') return false
  if (!blockNumber || blockNumber <= 0) return false
  return true
}

/**
 * displayAnchorStatus returns the honest display status. If the backend says
 * ANCHORED but tx_hash/block_number are missing, this downgrades to
 * PENDING_RECEIPT (matching the backend's projection logic).
 */
export function displayAnchorStatus(
  anchorStatus: string | null | undefined,
  txHash: string | null | undefined,
  blockNumber: number | null | undefined
): string {
  if (!anchorStatus) return 'PENDING'
  if (anchorStatus === 'ANCHORED') {
    if (!txHash || txHash === '' || !blockNumber || blockNumber <= 0) {
      return 'PENDING_RECEIPT'
    }
    return 'ANCHORED'
  }
  return anchorStatus
}

/**
 * isBackendRequired returns true when the backend returned 501
 * NOT_IMPLEMENTED (BACKEND_REQUIRED) — the frontend MUST NOT fake PASS.
 */
export function isBackendRequired(err: unknown): boolean {
  return err instanceof ApiError && err.code === 'BACKEND_REQUIRED'
}

/**
 * isReputationNotFound returns true when the backend returned 404 NOT_FOUND
 * for a subject that has not produced any reputation events yet. This is a
 * legitimate cold-start state (the entity_reputation row is only created
 * lazily by ApplyReputationEvent), NOT an error — the frontend SHOULD render
 * the default EmptyState ("暂无信誉分 / 该实体尚未产生信誉事件") instead of
 * surfacing an ApiErrorBlock.
 */
export function isReputationNotFound(err: unknown): boolean {
  return err instanceof ApiError && err.code === 'NOT_FOUND'
}
