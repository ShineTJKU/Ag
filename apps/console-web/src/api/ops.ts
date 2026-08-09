/**
 * Ops aggregation API — Entity Panorama.
 *
 * Backs GET /api/v1/ops/entities/{entity_id}/panorama. This is the backend
 * aggregation endpoint that replaces the frontend's Promise.allSettled拼接
 * of fleet / digital-key / v2x / evidence APIs. The frontend now calls this
 * single endpoint and only renders the result.
 *
 * Honesty contract:
 *   - tx_hash / block_number are only present when truly anchored; an empty
 *     tx_hash or block_number <= 0 MUST NOT be reported as ANCHORED.
 *   - Evidence Merkle state uses merkle_root only (never batch_root).
 *   - OnChainChecked=false is returned honestly, never upgraded to PASS.
 *   - Per-chain query failures become Diagnostics entries; the overall
 *     response stays 200 unless the entity cannot be identified (404).
 */
import { request, ApiError } from './http'

// --- Response types ---

export interface EntityPanoramaChainCommon {
  status: 'OK' | 'WARNING' | 'ERROR' | 'NOT_CONFIGURED' | 'NOT_APPLICABLE' | 'UNKNOWN'
  status_reason: string
  last_event_at: string | null
  evidence_id: string | null
  anchor_status: string | null
  tx_hash: string | null
  block_number: number | null
}

export interface OTAChainState extends EntityPanoramaChainCommon {
  current_version: string
  target_version: string
  latest_release_id: string
  latest_campaign_id: string
  install_status: string
  install_error: string
}

export interface DigitalKeyChainState extends EntityPanoramaChainCommon {
  active_authorizations: number
  revoked_authorizations: number
  expired_authorizations: number
  latest_grant_id: string
  latest_revoke_event_id: string
}

export interface V2XChainState extends EntityPanoramaChainCommon {
  reputation_score: number
  candidate_count: number
  confirmed_count: number
  rejected_count: number
  latest_reason_code: string
}

export interface EvidenceChainState extends EntityPanoramaChainCommon {
  total_events: number
  anchored_events: number
  pending_events: number
  failed_events: number
  latest_batch_id: string
  latest_merkle_root: string
  off_chain_merkle_ok: boolean
  proofs_ok: boolean
  on_chain_checked: boolean
  on_chain_root_match: boolean
}

export interface GovernanceState extends EntityPanoramaChainCommon {
  identity_status: string
  trust_status: string
  authorization_status: string
  revoked: boolean
  pending_receipt_count: number
}

export interface EntityPanoramaChains {
  ota: OTAChainState
  digital_key: DigitalKeyChainState
  v2x: V2XChainState
  evidence: EvidenceChainState
  governance: GovernanceState
}

export interface EntityPanoramaSummary {
  overall_status: 'OK' | 'WARNING' | 'ERROR' | 'PARTIAL' | 'UNKNOWN'
  has_anchored_evidence: boolean
  pending_evidence_count: number
  risk_level: 'LOW' | 'MEDIUM' | 'HIGH' | 'CRITICAL' | 'UNKNOWN'
  last_activity_at?: string
}

export interface PanoramaEvent {
  id: string
  source: 'evidence_event' | 'trust_event' | 'operator_audit'
  timestamp: string
  action: string
  actor: string
  domain: string
  status: string
  detail?: string
  evidence_id?: string
}

export interface PanoramaDiagnostic {
  chain: string
  error: string
}

export interface EntityPanoramaResponse {
  entity_id: string
  entity_type: 'vehicle' | 'gateway' | 'publisher' | 'subject' | 'unknown'
  generated_at: string
  summary: EntityPanoramaSummary
  chains: EntityPanoramaChains
  recent_events: PanoramaEvent[]
  diagnostics: PanoramaDiagnostic[]
}

// --- Query params ---

export interface EntityPanoramaQuery {
  /** Cap on recent_events (forward-compatible; service currently bounds internally). */
  limit?: number
  /** Alias of limit for recent events. */
  event_limit?: number
  /** Whether to include event payloads (currently always false; forward-compatible). */
  include_payload?: boolean
}

// --- API function ---

/**
 * getEntityPanorama calls GET /api/v1/ops/entities/{entity_id}/panorama.
 *
 * Throws ApiError with code='ENTITY_NOT_FOUND' (status 404) when the entity
 * cannot be identified, or code='NOT_IMPLEMENTED' (status 501) when the
 * backend aggregation service is not wired. The caller should fall back to
 * legacy frontend aggregation only on NOT_IMPLEMENTED.
 */
export function getEntityPanorama(
  entityId: string,
  _query: EntityPanoramaQuery = {}
): Promise<EntityPanoramaResponse> {
  return request<EntityPanoramaResponse>({
    method: 'GET',
    url: `/ops/entities/${encodeURIComponent(entityId)}/panorama`
  })
}

/**
 * isEntityPanoramaNotImplemented returns true when the caught error indicates
 * the backend aggregation endpoint returned 501 NOT_IMPLEMENTED, signalling
 * the caller should fall back to legacy frontend aggregation.
 */
export function isEntityPanoramaNotImplemented(err: unknown): boolean {
  return err instanceof ApiError && err.code === 'NOT_IMPLEMENTED'
}

/**
 * isEntityNotFound returns true when the caught error indicates the backend
 * returned 404 ENTITY_NOT_FOUND (the entity_id matches no known entity type).
 */
export function isEntityNotFound(err: unknown): boolean {
  return err instanceof ApiError && err.code === 'ENTITY_NOT_FOUND'
}
