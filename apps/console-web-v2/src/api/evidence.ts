import { apiClient, type V2ApiClient } from './client'

export type EvidenceAnchorState = 'LOCAL_ONLY' | 'UPLOADED' | 'PENDING' | 'BATCHED' | 'PENDING_RECEIPT' | 'ANCHORED' | 'FAILED' | 'CHAIN_UNAVAILABLE' | 'HASH_CHAIN_BROKEN' | 'UNKNOWN'

export interface EvidenceStatusDto {
  total_events: number
  pending_anchor: number
  anchored: number
  total_batches: number
  last_anchor_time: string
  chain_connected: boolean
  chain_connected_status: string
}

export interface EvidenceEventDto {
  evidence_id: string
  event_type: string
  entity_type: string
  entity_id: string
  actor: string
  payload: Record<string, unknown>
  previous_hash: string
  current_hash: string
  anchor_status: EvidenceAnchorState
  anchored_at: string
  created_at: string
  vehicle_id: string
  gateway_id: string
  operation_id: string
  tx_hash: string
  block_number: number | null
}

export interface EvidenceBatchDto {
  batch_id: string
  event_count: number
  merkle_root: string
  tx_hash: string
  block_number: number | null
  status: EvidenceAnchorState
  created_at: string
}

export interface EvidenceSnapshotDto {
  status: EvidenceStatusDto
  events: EvidenceEventDto[]
  batches: EvidenceBatchDto[]
  pending: EvidenceEventDto[]
}

function record(value: unknown): Record<string, unknown> { return value && typeof value === 'object' ? value as Record<string, unknown> : {} }
function payload(value: unknown): unknown { return record(value).data }
function listPayload(value: unknown): unknown[] { const data = payload(value); return Array.isArray(data) ? data : Array.isArray(record(data).items) ? record(data).items as unknown[] : [] }
function stringValue(value: unknown): string { return typeof value === 'string' ? value : '' }
function numberValue(value: unknown): number { return typeof value === 'number' && Number.isFinite(value) ? value : 0 }
function nullablePositiveNumber(value: unknown): number | null { return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : null }

/**
 * ANCHORED is a receipt claim, not a request claim. Both a non-empty tx_hash
 * and a positive block_number are required before the UI may display it.
 */
export function normalizeEvidenceAnchorState(rawStatus: unknown, txHash: unknown, blockNumber: unknown): EvidenceAnchorState {
  const raw = stringValue(rawStatus).toUpperCase()
  const tx = stringValue(txHash).trim()
  const block = nullablePositiveNumber(blockNumber)
  if (raw === 'ANCHORED') return tx && block !== null ? 'ANCHORED' : tx ? 'PENDING_RECEIPT' : 'BATCHED'
  if (raw === 'TX_SUBMITTED' || raw === 'PENDING_RECEIPT') return 'PENDING_RECEIPT'
  if (['LOCAL_ONLY', 'UPLOADED', 'PENDING', 'BATCHED', 'FAILED', 'CHAIN_UNAVAILABLE', 'HASH_CHAIN_BROKEN'].includes(raw)) return raw as EvidenceAnchorState
  return 'UNKNOWN'
}

export function parseEvidenceStatus(raw: unknown): EvidenceStatusDto {
  const data = record(payload(raw))
  return {
    total_events: numberValue(data.total_events),
    pending_anchor: numberValue(data.pending_anchor),
    anchored: numberValue(data.anchored),
    total_batches: numberValue(data.total_batches),
    last_anchor_time: stringValue(data.last_anchor_time),
    chain_connected: data.chain_connected === true,
    chain_connected_status: stringValue(data.chain_connected_status) || 'UNKNOWN'
  }
}

export function parseEvidenceEvent(raw: unknown): EvidenceEventDto {
  const row = record(raw)
  const eventPayload = row.data && typeof row.data === 'object' ? row.data as Record<string, unknown> : typeof row.data === 'string' ? (() => { try { return JSON.parse(row.data as string) as Record<string, unknown> } catch { return { raw: row.data } } })() : {}
  const txHash = stringValue(row.tx_hash).trim()
  const blockNumber = nullablePositiveNumber(row.block_number)
  return {
    evidence_id: stringValue(row.evidence_id),
    event_type: stringValue(row.event_type) || 'UNKNOWN',
    entity_type: stringValue(row.entity_type),
    entity_id: stringValue(row.entity_id),
    actor: stringValue(row.actor),
    payload: eventPayload,
    previous_hash: stringValue(row.previous_hash),
    current_hash: stringValue(row.current_hash),
    anchor_status: normalizeEvidenceAnchorState(row.anchor_status, txHash, blockNumber),
    anchored_at: stringValue(row.anchored_at),
    created_at: stringValue(row.created_at) || stringValue(row.timestamp),
    vehicle_id: stringValue(row.vehicle_id),
    gateway_id: stringValue(row.gateway_id),
    operation_id: stringValue(row.operation_id),
    tx_hash: txHash,
    block_number: blockNumber
  }
}

export function parseEvidenceEvents(raw: unknown): EvidenceEventDto[] { return listPayload(raw).map(parseEvidenceEvent).filter((event) => event.evidence_id) }

export function parseEvidenceBatch(raw: unknown): EvidenceBatchDto {
  const row = record(raw)
  const txHash = stringValue(row.tx_hash).trim()
  const blockNumber = nullablePositiveNumber(row.block_number)
  return { batch_id: stringValue(row.batch_id), event_count: numberValue(row.event_count), merkle_root: stringValue(row.merkle_root), tx_hash: txHash, block_number: blockNumber, status: normalizeEvidenceAnchorState(row.status, txHash, blockNumber), created_at: stringValue(row.created_at) }
}

export function parseEvidenceBatches(raw: unknown): EvidenceBatchDto[] { return listPayload(raw).map(parseEvidenceBatch).filter((batch) => batch.batch_id) }

export async function getEvidenceSnapshot(client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<EvidenceSnapshotDto> {
  const [statusRaw, eventsRaw, batchesRaw, pendingRaw] = await Promise.all([
    client.get<unknown>('/v1/evidence/status', { signal }),
    client.get<unknown>('/v1/evidence/events', { signal }),
    client.get<unknown>('/v1/evidence/batches', { signal }),
    client.get<unknown>('/v1/evidence/pending', { signal })
  ])
  return { status: parseEvidenceStatus(statusRaw), events: parseEvidenceEvents(eventsRaw), batches: parseEvidenceBatches(batchesRaw), pending: parseEvidenceEvents(pendingRaw) }
}
