/**
 * AegisDrive Cloud API v12.11 证据链 API
 *
 * 对应接口文档第 8 章「证据链」。
 * 涵盖证据状态、事件查询、批次、锚定、链校验、防篡改检测等接口。
 * baseURL 已含 `/api/v1`，故路径写 `/evidence/...`。
 */
import { request, requestWithRetry } from './http'
import type { EvidenceStatus, EvidenceEvent, EvidenceBatch, MerkleProofResponse, VerifyProofResponse, BatchIntegrityReport } from '@/types/api/evidence'

/**
 * 后端 /evidence/status 原始响应类型
 * 后端返回: { anchored, pending_anchor, total_events, total_batches, chain_connected, last_anchor_time }
 */
export interface RawEvidenceStatus {
  anchored: number
  pending_anchor: number
  total_events: number
  total_batches: number
  chain_connected?: boolean
  last_anchor_time: string | null
}

/**
 * 将后端证据状态响应映射为前端 EvidenceStatus 类型
 */
export function mapEvidenceStatus(raw: RawEvidenceStatus): EvidenceStatus {
  return {
    total_events: raw.total_events || 0,
    pending_count: raw.pending_anchor || 0,
    anchored_count: raw.anchored || 0,
    batch_count: raw.total_batches || 0,
    last_anchor_time: raw.last_anchor_time || null,
  }
}

/**
 * 后端证据事件原始响应类型
 * 后端返回: { id, evidence_id, event_type, entity_type, entity_id, actor, data (JSON string), previous_hash, current_hash, anchor_status, timestamp, created_at }
 */
export interface RawEvidenceEvent {
  id?: number
  evidence_id: string
  event_type: string
  entity_type?: string
  entity_id?: string
  actor?: string
  data?: string | Record<string, unknown>
  previous_hash?: string
  current_hash?: string
  anchor_status?: string
  timestamp?: string
  created_at?: string
  anchored_at?: string
  tx_hash?: string | null
  block_number?: number | null
}

/**
 * 将后端证据事件映射为前端 EvidenceEvent 类型
 */
export function mapEvidenceEvent(raw: RawEvidenceEvent): EvidenceEvent {
  let payload: Record<string, unknown> = {}
  if (raw.data) {
    if (typeof raw.data === 'string') {
      try { payload = JSON.parse(raw.data) } catch { payload = { raw: raw.data } }
    } else if (typeof raw.data === 'object') {
      payload = raw.data
    }
  }
  const rawStatus = (raw.anchor_status || 'PENDING').toUpperCase()
  const statusMap: Record<string, EvidenceEvent['anchor_status']> = {
    LOCAL_ONLY: 'LOCAL_ONLY',
    UPLOADED: 'UPLOADED',
    PENDING: 'PENDING',
    BATCHED: 'BATCHED',
    TX_SUBMITTED: 'PENDING_RECEIPT',
    PENDING_RECEIPT: 'PENDING_RECEIPT',
    ANCHORED: 'ANCHORED',
    FAILED: 'FAILED',
    CHAIN_UNAVAILABLE: 'CHAIN_UNAVAILABLE',
    HASH_CHAIN_BROKEN: 'HASH_CHAIN_BROKEN',
    MOCK_ONLY: 'MOCK_ONLY',
  }
  let anchorStatus = statusMap[rawStatus] || 'PENDING'
  if (anchorStatus === 'ANCHORED' && !(typeof raw.block_number === 'number' && raw.block_number > 0)) {
    anchorStatus = raw.tx_hash ? 'PENDING_RECEIPT' : 'BATCHED'
  }
  return {
    evidence_id: raw.evidence_id || '',
    event_type: raw.event_type || '',
    module: raw.entity_type || '',
    action: raw.event_type || '',
    result: anchorStatus,
    prev_event_hash: raw.previous_hash || null,
    event_hash: raw.current_hash || '',
    payload,
    anchor_status: anchorStatus,
    anchored_at: raw.anchored_at || null,
    created_at: raw.created_at || raw.timestamp || '',
  }
}

/**
 * 后端证据批次原始响应类型
 */
export interface RawEvidenceBatch {
  id?: number
  batch_id: string
  event_count?: number
  batch_root?: string
  merkle_root?: string
  is_legacy_merkle?: boolean | number
  tx_hash?: string | null
  block_number?: number | null
  status?: string
  created_at?: string
}

/**
 * 将后端证据批次映射为前端 EvidenceBatch 类型
 */
export function mapEvidenceBatch(raw: RawEvidenceBatch): EvidenceBatch {
  const rawStatus = (raw.status || 'PENDING').toUpperCase()
  const statusMap: Record<string, EvidenceBatch['status']> = {
    PENDING: 'BATCHED',
    BATCHED: 'BATCHED',
    TX_SUBMITTED: 'PENDING_RECEIPT',
    PENDING_RECEIPT: 'PENDING_RECEIPT',
    ANCHORED: 'ANCHORED',
    FAILED: 'FAILED',
    CHAIN_UNAVAILABLE: 'CHAIN_UNAVAILABLE',
    MOCK_ONLY: 'MOCK_ONLY',
  }
  let status = statusMap[rawStatus] || 'BATCHED'
  if (status === 'ANCHORED' && !(typeof raw.block_number === 'number' && raw.block_number > 0)) {
    status = raw.tx_hash ? 'PENDING_RECEIPT' : 'BATCHED'
  }
  const rawLegacy = raw.is_legacy_merkle === true || raw.is_legacy_merkle === 1
  return {
    batch_id: raw.batch_id || '',
    event_count: raw.event_count || 0,
    batch_root: raw.batch_root || '',
    merkle_root: raw.merkle_root || '',
    is_legacy_merkle: rawLegacy,
    tx_hash: raw.tx_hash || null,
    block_number: raw.block_number ?? null,
    status,
    created_at: raw.created_at || '',
  }
}

/**
 * 获取证据链状态摘要
 *
 * 含事件总数、待锚定数、已锚定数、批次总数等汇总指标，常用于大屏轮询。
 * - 接口：GET /evidence/status
 * - 方法：GET
 * - 权限：需登录
 * @returns 证据状态摘要
 */
export function getEvidenceStatus(): Promise<EvidenceStatus> {
  return requestWithRetry<RawEvidenceStatus>({
    method: 'GET',
    url: '/evidence/status'
  }).then(mapEvidenceStatus)
}

/**
 * 获取证据事件列表
 *
 * - 接口：GET /evidence/events
 * - 方法：GET
 * - 权限：需登录
 * @returns 证据事件列表
 */
export function getEvidenceEvents(): Promise<EvidenceEvent[]> {
  return request<RawEvidenceEvent[]>({
    method: 'GET',
    url: '/evidence/events',
    params: { limit: 50 }
  }).then(events => events.map(mapEvidenceEvent))
}

/**
 * 获取证据事件详情
 *
 * - 接口：GET /evidence/events/{evidenceId}
 * - 方法：GET
 * - 权限：需登录
 * @param evidenceId - 证据事件唯一标识
 * @returns 证据事件详情
 */
export function getEvidenceDetail(evidenceId: string): Promise<EvidenceEvent> {
  return request<RawEvidenceEvent>({
    method: 'GET',
    url: `/evidence/events/${evidenceId}`
  }).then(mapEvidenceEvent)
}

/**
 * 获取证据批次列表
 *
 * - 接口：GET /evidence/batches
 * - 方法：GET
 * - 权限：需登录
 * @returns 证据批次列表
 */
export function getEvidenceBatches(): Promise<EvidenceBatch[]> {
  return request<RawEvidenceBatch[]>({
    method: 'GET',
    url: '/evidence/batches'
  }).then(batches => batches.map(mapEvidenceBatch))
}

/**
 * 获取待锚定证据事件
 *
 * - 接口：GET /evidence/pending
 * - 方法：GET
 * - 权限：需登录
 * @returns 待锚定证据事件列表
 */
export function getPendingEvidence(): Promise<EvidenceEvent[]> {
  return request<RawEvidenceEvent[]>({
    method: 'GET',
    url: '/evidence/pending'
  }).then(events => events.map(mapEvidenceEvent))
}

/**
 * 锚定证据事件到区块链
 *
 * 不传 evidenceId 时创建新事件并锚定；传入时锚定指定事件。
 * - 接口：POST /evidence/anchor
 * - 方法：POST
 * - 权限：需登录
 * @param evidenceId - 证据事件 ID（可选，不传则创建新事件并锚定）
 * @returns 锚定后的证据事件
 */
export function anchorEvidence(evidenceId?: string): Promise<EvidenceEvent> {
  return request<RawEvidenceEvent>({
    method: 'POST',
    url: '/evidence/anchor',
    data: evidenceId ? { evidence_id: evidenceId } : undefined
  }).then(mapEvidenceEvent)
}

/**
 * 批量锚定证据事件
 *
 * 将所有待锚定事件打包成批次并写入链上。
 * - 接口：POST /evidence/batch-anchor
 * - 方法：POST
 * - 权限：需登录
 * @returns 锚定后的证据批次
 */
export function batchAnchorEvidence(): Promise<EvidenceBatch> {
  return request<RawEvidenceBatch>({
    method: 'POST',
    url: '/evidence/batch-anchor'
  }).then(mapEvidenceBatch)
}

/**
 * 恢复待锚定证据
 *
 * 对处于失败/中断状态的待锚定事件执行恢复。
 * - 接口：POST /evidence/recover-pending
 * - 方法：POST
 * - 权限：需登录
 * @returns 已恢复事件数量
 */
export function recoverPending(): Promise<{ recovered: number }> {
  return request<{ recovered: number }>({
    method: 'POST',
    url: '/evidence/recover-pending'
  })
}

/**
 * 校验证据链完整性
 *
 * 逐事件校验哈希链连续性，返回是否一致及不匹配数。
 * - 接口：POST /evidence/verify-chain
 * - 方法：POST
 * - 权限：需登录
 * @returns 校验结果（是否有效 + 不匹配数）
 */
export function verifyChain(): Promise<{ valid: boolean; mismatches: number }> {
  return request<{ valid?: boolean; chain_valid?: boolean; mismatches?: number }>({
    method: 'POST',
    url: '/evidence/verify-chain'
  }).then(raw => ({
    // backend may return either `valid` or legacy `chain_valid`
    valid: raw.valid ?? raw.chain_valid ?? true,
    mismatches: raw.mismatches ?? 0
  }))
}

/**
 * 防篡改检测
 *
 * 检测证据事件是否被篡改，返回被篡改事件 ID 列表。
 * - 接口：POST /evidence/tamper-check
 * - 方法：POST
 * - 权限：需登录
 * @returns 检测结果（是否被篡改 + 被篡改事件 ID 列表）
 */
export function tamperCheck(): Promise<{ tampered: boolean; events: string[] }> {
  return request<{ tampered: boolean; events: string[] }>({
    method: 'POST',
    url: '/evidence/tamper-check'
  })
}

/**
 * 提交证据事件
 *
 * 向系统提交一个新的证据事件记录。
 * 注意：后端 EvidenceEvent.Data 字段为 string 类型，需将 data 对象序列化为 JSON 字符串。
 * - 接口：POST /evidence/events
 * - 方法：POST
 * - 权限：需登录
 * @param data - 事件数据（entity_type + event_type + data）
 * @returns 创建后的证据事件
 */
export function submitEvent(data: {
  entity_type: string
  event_type: string
  data: Record<string, unknown>
}): Promise<EvidenceEvent> {
  return request<RawEvidenceEvent>({
    method: 'POST',
    url: '/evidence/events',
    data: {
      ...data,
      data: JSON.stringify(data.data)
    }
  }).then(mapEvidenceEvent)
}

/**
 * 批量锚定证据事件（别名）
 *
 * 将所有待锚定事件打包成批次并写入链上。
 * - 接口：POST /evidence/batch-anchor
 * - 方法：POST
 * - 权限：需登录
 * @returns 锚定后的证据批次
 */
export function batchAnchor(): Promise<EvidenceBatch> {
  return batchAnchorEvidence()
}

// =============================================================================
// Merkle Tree batch integrity verification (Phase E2)
// =============================================================================

/**
 * 校验批次 Merkle 完整性
 *
 * 重新计算 merkle_root 或 batch_root（legacy），验证 per-event Merkle proofs，
 * 返回 BatchIntegrityReport。
 * - 接口：POST /evidence/batches/{batchId}/verify-integrity
 * - 权限：需登录
 * @param batchId - 批次唯一标识
 * @returns 完整性校验报告
 */
export function verifyBatchIntegrity(batchId: string): Promise<BatchIntegrityReport> {
  return request<BatchIntegrityReport>({
    method: 'POST',
    url: `/evidence/batches/${batchId}/verify-integrity`,
  })
}

/**
 * 获取单事件 Merkle 证明路径
 *
 * 返回 leaf_hash + proof path（sibling_hash / is_left）。
 * Legacy 批次返回 404 (MERKLE_PROOF_NOT_FOUND)。
 * - 接口：GET /evidence/batches/{batchId}/events/{evidenceId}/merkle-proof
 * - 权限：需登录
 * @param batchId - 批次唯一标识
 * @param evidenceId - 证据事件唯一标识
 * @returns Merkle 证明响应
 */
export function getMerkleProof(batchId: string, evidenceId: string): Promise<MerkleProofResponse> {
  return request<MerkleProofResponse>({
    method: 'GET',
    url: `/evidence/batches/${batchId}/events/${evidenceId}/merkle-proof`,
  })
}

/**
 * 验证单事件 Merkle 证明
 *
 * 本地验证事件的存储 proof 是否匹配 batch 的 merkle_root。
 * Legacy 批次返回 404 (MERKLE_PROOF_NOT_FOUND)。
 * - 接口：POST /evidence/batches/{batchId}/events/{evidenceId}/verify-proof
 * - 权限：需登录
 * @param batchId - 批次唯一标识
 * @param evidenceId - 证据事件唯一标识
 * @returns 验证结果 { verified: boolean }
 */
export function verifyEventProof(batchId: string, evidenceId: string): Promise<VerifyProofResponse> {
  return request<VerifyProofResponse>({
    method: 'POST',
    url: `/evidence/batches/${batchId}/events/${evidenceId}/verify-proof`,
  })
}
