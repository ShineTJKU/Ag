/**
 * AegisDrive 3D 数字孪生前端 - 证据链服务
 *
 * 封装证据链相关 API 调用、锚定操作与锚定率计算。
 */
import * as evidenceApi from '@/api/evidence'
import type { EvidenceEvent, EvidenceBatch, EvidenceStatus, MerkleProofResponse, VerifyProofResponse, BatchIntegrityReport } from '@/types/api/evidence'

/**
 * 获取证据链状态摘要
 *
 * 含事件总数、待锚定数、已锚定数、批次总数等汇总指标。
 * @returns 证据状态摘要
 */
export async function getEvidenceStatus(): Promise<EvidenceStatus> {
  return evidenceApi.getEvidenceStatus()
}

/**
 * 获取证据事件列表
 * @returns 证据事件列表
 */
export async function getEvidenceEvents(): Promise<EvidenceEvent[]> {
  return evidenceApi.getEvidenceEvents()
}

/**
 * 获取证据事件详情
 * @param evidenceId - 证据事件唯一标识
 * @returns 证据事件详情
 */
export async function getEvidenceDetail(evidenceId: string): Promise<EvidenceEvent> {
  return evidenceApi.getEvidenceDetail(evidenceId)
}

/**
 * 获取证据批次列表
 * @returns 证据批次列表
 */
export async function getEvidenceBatches(): Promise<EvidenceBatch[]> {
  return evidenceApi.getEvidenceBatches()
}

/**
 * 获取待锚定证据事件
 * @returns 待锚定证据事件列表
 */
export async function getPendingEvidence(): Promise<EvidenceEvent[]> {
  return evidenceApi.getPendingEvidence()
}

/**
 * 锚定证据事件到区块链
 *
 * 不传 evidenceId 时创建新事件并锚定；传入时锚定指定事件。
 * @param evidenceId - 证据事件 ID（可选）
 * @returns 锚定后的证据事件
 */
export async function anchorEvidence(evidenceId?: string): Promise<EvidenceEvent> {
  return evidenceApi.anchorEvidence(evidenceId)
}

/**
 * 批量锚定证据事件
 *
 * 将所有待锚定事件打包成批次并写入链上。
 * @returns 锚定后的证据批次
 */
export async function batchAnchorEvidence(): Promise<EvidenceBatch> {
  return evidenceApi.batchAnchorEvidence()
}

/**
 * 恢复待锚定证据
 *
 * 对处于失败/中断状态的待锚定事件执行恢复。
 * @returns 已恢复事件数量
 */
export async function recoverPending(): Promise<{ recovered: number }> {
  return evidenceApi.recoverPending()
}

/**
 * 校验证据链完整性
 *
 * 逐事件校验哈希链连续性，返回是否一致及不匹配数。
 * @returns 校验结果（是否有效 + 不匹配数）
 */
export async function verifyChain(): Promise<{ valid: boolean; mismatches: number }> {
  return evidenceApi.verifyChain()
}

/**
 * 防篡改检测
 *
 * 检测证据事件是否被篡改，返回被篡改事件 ID 列表。
 * @returns 检测结果（是否被篡改 + 被篡改事件 ID 列表）
 */
export async function tamperCheck(): Promise<{ tampered: boolean; events: string[] }> {
  return evidenceApi.tamperCheck()
}

/**
 * 计算锚定率
 *
 * 以已锚定事件数占总事件数的比例计算锚定率百分比。
 * @param status - 证据状态摘要
 * @returns 锚定率百分比（0-100）
 */
export function calculateAnchorRate(status: EvidenceStatus): number {
  if (status.total_events === 0) return 0
  return Math.round((status.anchored_count / status.total_events) * 100)
}

// =============================================================================
// Merkle Tree verification (Phase E2)
// =============================================================================

/**
 * 校验批次 Merkle 完整性
 *
 * 重新计算 merkle_root 或 batch_root（legacy），验证 per-event proofs。
 * @param batchId - 批次唯一标识
 * @returns 完整性校验报告
 */
export async function verifyBatchIntegrity(batchId: string): Promise<BatchIntegrityReport> {
  return evidenceApi.verifyBatchIntegrity(batchId)
}

/**
 * 获取单事件 Merkle 证明路径
 * @param batchId - 批次唯一标识
 * @param evidenceId - 证据事件唯一标识
 * @returns Merkle 证明响应
 */
export async function getMerkleProof(batchId: string, evidenceId: string): Promise<MerkleProofResponse> {
  return evidenceApi.getMerkleProof(batchId, evidenceId)
}

/**
 * 验证单事件 Merkle 证明
 * @param batchId - 批次唯一标识
 * @param evidenceId - 证据事件唯一标识
 * @returns 验证结果
 */
export async function verifyEventProof(batchId: string, evidenceId: string): Promise<VerifyProofResponse> {
  return evidenceApi.verifyEventProof(batchId, evidenceId)
}
