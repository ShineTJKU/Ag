/**
 * AegisDrive Cloud API v12.11 证据链类型
 *
 * 对应接口文档第 8 章「证据链」。
 * 涵盖证据状态、事件、批次、锚定状态等数据结构。
 */

/** 证据锚定状态枚举 */
export type EvidenceAnchorStatus = 'LOCAL_ONLY' | 'UPLOADED' | 'PENDING' | 'BATCHED' | 'PENDING_RECEIPT' | 'ANCHORED' | 'FAILED' | 'CHAIN_UNAVAILABLE' | 'HASH_CHAIN_BROKEN' | 'MOCK_ONLY'

/** 证据批次状态枚举 */
export type EvidenceBatchStatus = 'BATCHED' | 'TX_SUBMITTED' | 'PENDING_RECEIPT' | 'ANCHORED' | 'FAILED' | 'CHAIN_UNAVAILABLE' | 'MOCK_ONLY'

/** 证据状态摘要 */
export interface EvidenceStatus {
  /** 事件总数 */
  total_events: number
  /** 待锚定事件数 */
  pending_count: number
  /** 已锚定事件数 */
  anchored_count: number
  /** 批次总数 */
  batch_count: number
  /** 最近锚定时间，ISO 8601 格式 */
  last_anchor_time: string | null
}

/** 证据事件 */
export interface EvidenceEvent {
  /** 证据事件唯一标识 */
  evidence_id: string
  /** 事件类型 */
  event_type: string
  /** 所属模块 */
  module: string
  /** 动作描述 */
  action: string
  /** 事件结果 */
  result: string
  /** 前一事件哈希，用于构建哈希链 */
  prev_event_hash: string | null
  /** 当前事件哈希 */
  event_hash: string
  /** 事件负载（业务数据） */
  payload: Record<string, unknown>
  /** 锚定状态 */
  anchor_status: EvidenceAnchorStatus
  /** 锚定时间，ISO 8601 格式，未锚定时为 null */
  anchored_at: string | null
  /** 事件创建时间，ISO 8601 格式 */
  created_at: string
}

/** 证据批次 */
export interface EvidenceBatch {
  /** 批次唯一标识 */
  batch_id: string
  /** 批次包含事件数 */
  event_count: number
  /** Legacy concat-hash 根（历史审计兼容） */
  batch_root: string
  /** Merkle 根哈希（新批次），legacy 批次可能与 batch_root 相同 */
  merkle_root: string
  /** 是否为历史 concat-hash 批次（is_legacy_merkle=true 时不提供 Merkle proof） */
  is_legacy_merkle: boolean
  /** 链上交易哈希，带 0x 前缀 */
  tx_hash: string | null
  /** 区块号 */
  block_number: number | null
  /** 批次状态 */
  status: EvidenceBatchStatus
  /** 批次创建时间，ISO 8601 格式 */
  created_at: string
}

/** Merkle 证明路径中的单个节点 */
export interface ProofNode {
  /** 兄弟节点的哈希值 */
  sibling_hash: string
  /** 当前节点是否在左侧 */
  is_left: boolean
}

/** Merkle 证明响应（GET /evidence/batches/{batchId}/events/{evidenceId}/merkle-proof） */
export interface MerkleProofResponse {
  batch_id: string
  evidence_id: string
  leaf_hash: string
  leaf_index: number
  proof: ProofNode[]
  merkle_root: string
  is_legacy: boolean
}

/** 证明验证响应（POST /evidence/batches/{batchId}/events/{evidenceId}/verify-proof） */
export interface VerifyProofResponse {
  verified: boolean
}

/** 批次完整性校验报告（POST /evidence/batches/{batchId}/verify-integrity） */
export interface BatchIntegrityReport {
  batch_id: string
  is_legacy: boolean
  off_chain_merkle_ok: boolean
  off_chain_legacy_ok: boolean
  proofs_ok: boolean
  on_chain_root_match: boolean
  on_chain_checked: boolean
  event_count: number
  recomputed_merkle_root: string
  recomputed_batch_root: string
  on_chain_merkle_root: string
  failed_events: string[]
}

/** 锚定单个事件请求体 */
export interface AnchorEvidenceRequest {
  /** 证据事件 ID，不传则创建新事件并锚定 */
  evidence_id?: string
}
