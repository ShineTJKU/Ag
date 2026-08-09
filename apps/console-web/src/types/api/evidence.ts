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
  /** RFC 6962 真 Merkle root（唯一完整性根） */
  merkle_root: string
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
  /** true = 该批次未启用 Merkle（已 reset 的旧批次） */
  is_legacy: boolean
}

/** 证明验证响应（POST /evidence/batches/{batchId}/events/{evidenceId}/verify-proof） */
export interface VerifyProofResponse {
  verified: boolean
}

/**
 * 批次完整性校验报告（POST /evidence/batches/{batchId}/verify-integrity）
 *
 * Merkle-only 迁移后，所有 batch 都按 true Merkle Tree 验证。
 * 旧 batch（无 proof）返回 is_legacy=true / off_chain_merkle_ok=false /
 * proofs_ok=false / failed_events=["batch is not merkle-enabled; reset/rebatch required"]。
 */
export interface BatchIntegrityReport {
  batch_id: string
  /** true = not merkle-enabled（失败状态，不是正常 legacy 路径） */
  is_legacy: boolean
  /** 重算 merkle_root 与 DB 比对 */
  off_chain_merkle_ok: boolean
  /** 逐事件 proof 验证 */
  proofs_ok: boolean
  /** ANCHORED 批次链上比对（handler 未注入 viewer 时为 false） */
  on_chain_root_match: boolean
  on_chain_checked: boolean
  event_count: number
  recomputed_merkle_root: string
  on_chain_merkle_root: string
  failed_events: string[]
}

/** 锚定单个事件请求体 */
export interface AnchorEvidenceRequest {
  /** 证据事件 ID，不传则创建新事件并锚定 */
  evidence_id?: string
}
