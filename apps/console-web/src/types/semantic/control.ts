/**
 * SEMANTIC-CONTROL-R1 — AegisDrive 统一公共语义（非 KERI 域）
 *
 * 本文件是前端"唯一"公共语义定义。后端已有 canonical 术语时复用其命名，
 * 不机械替换。R1 只统一当前能独立确定的语义：
 *   Availability / Freshness / AuthoritySource / CanonicalReasonCode /
 *   OperationOutcome / EvidenceState / GenericCapabilityAvailability /
 *   UNKNOWN·STALE·UNAVAILABLE 语义。
 *
 * KERI / KERI-Besu 的 EffectiveAuthority / GovernanceFinality / ControlEpoch /
 * RecoveryStatus 属于 R2（见 SEMANTIC_CONTROL_R2_DEPENDENCIES.md），本文件不得定义。
 */

/** 数据可用性（一等公民：UNKNOWN 不是缺省） */
export type Availability = 'AVAILABLE' | 'UNAVAILABLE' | 'UNKNOWN'

/** 数据新鲜度：仅当 backend/CPDL 明确提供时判定；否则 UNKNOWN（禁止前端自行设阈值） */
export type Freshness = 'CURRENT' | 'STALE' | 'UNKNOWN'

/** 数据权威来源：与 CPDL-0 authority 枚举一致 */
export type AuthoritySource =
  | 'AUTHORITATIVE'
  | 'DERIVED'
  | 'AGGREGATED'
  | 'CONFIG_METADATA'
  | 'UNKNOWN'

/** 通用数据块语义元数据（backend /console/* 逐块提供；缺失即 UNKNOWN，不猜） */
export interface SemanticMeta {
  authority: AuthoritySource
  freshness: Freshness
  availability?: Availability
  /** 数据源描述（table / service / 'no real mapping' 等） */
  source?: string
}

/**
 * Canonical Reason Code（后端统一 reason-code 词汇的展示映射键）。
 * 未知 code 必须走 UNKNOWN_REASON，禁止悄悄归类为 NORMAL。
 */
export type CanonicalReasonCode = string

export const UNKNOWN_REASON_PREFIX = 'UNKNOWN_REASON'

export function unknownReasonCode(code: string): string {
  return UNKNOWN_REASON_PREFIX + '(' + code + ')'
}

/**
 * OperationOutcome — 唯一映射到 backend canonical OperationState（16 态）。
 * 仅用于 label/icon/display category；不得重新决定业务 transition。
 * 未知状态一律 UNKNOWN（即使后端将来加新态，也不在前端臆造）。
 */
export type OperationOutcome =
  | 'RECEIVED'
  | 'AUTHORIZING'
  | 'AUTHORIZED'
  | 'DENIED'
  | 'EXECUTING'
  | 'EXECUTED'
  | 'EVIDENCED'
  | 'ANCHOR_PENDING'
  | 'ANCHORED'
  | 'SETTLEMENT_PENDING'
  | 'SETTLED'
  | 'TRANSITION_PENDING'
  | 'TRANSITIONED'
  | 'COMPLETED'
  | 'BLOCKED'
  | 'FAILED'
  | 'UNKNOWN'

/**
 * EvidenceState — 唯一映射 backend canonical evidence/anchor 生命周期。
 * tx_hash 单独存在不等于 ANCHORED；必须消费 backend anchor_status。
 */
export type EvidenceState =
  | 'CREATED'
  | 'SEALED'
  | 'BATCHED'
  | 'PENDING_ANCHOR'
  | 'ANCHORED'
  | 'SETTLED'
  | 'FAILED'
  | 'UNKNOWN'

/** GenericCapabilityAvailability — R1 只做通用能力可用性；rootControlEpoch 属 R2 */
export type GenericCapabilityAvailability =
  | 'AVAILABLE'
  | 'UNAVAILABLE'
  | 'EXPIRED'
  | 'REVOKED'
  | 'UNKNOWN'

/**
 * TruthClass / DataConfidence — 复用现有契约：
 * - backend 证据置信度为 V2X witness 域（up97），非全局模型 → 本层保持 UNKNOWN。
 * - 前端不生成任何 Confidence % / Risk Score。
 */
export type TruthClass = 'KNOWN' | 'DERIVED' | 'SIMULATED' | 'UNKNOWN'

export const UNKNOWN_AVAILABILITY: Availability = 'UNKNOWN'
export const UNKNOWN_FRESHNESS: Freshness = 'UNKNOWN'
export const UNKNOWN_AUTHORITY: AuthoritySource = 'UNKNOWN'

/** 后端 /console 响应缺失字段时的安全解析（绝不回退为 NORMAL/ACTIVE/TRUSTED） */
export function parseAuthority(v: unknown): AuthoritySource {
  if (typeof v === 'string' && ['AUTHORITATIVE', 'DERIVED', 'AGGREGATED', 'CONFIG_METADATA'].includes(v)) {
    return v as AuthoritySource
  }
  return 'UNKNOWN'
}

export function parseFreshness(v: unknown): Freshness {
  if (v === 'CURRENT' || v === 'STALE') return v
  return 'UNKNOWN'
}

export function parseAvailability(v: unknown): Availability {
  if (v === 'AVAILABLE' || v === 'UNAVAILABLE') return v
  return 'UNKNOWN'
}

/** 从后端 raw status 解析 OperationOutcome；未知一律 UNKNOWN */
export function parseOperationOutcome(raw: string | null | undefined): OperationOutcome {
  if (typeof raw === 'string') {
    const u = raw.toUpperCase()
    const valid: OperationOutcome[] = ['RECEIVED','AUTHORIZING','AUTHORIZED','DENIED','EXECUTING','EXECUTED','EVIDENCED','ANCHOR_PENDING','ANCHORED','SETTLEMENT_PENDING','SETTLED','TRANSITION_PENDING','TRANSITIONED','COMPLETED','BLOCKED','FAILED']
    if ((valid as string[]).includes(u)) return u as OperationOutcome
  }
  return 'UNKNOWN'
}