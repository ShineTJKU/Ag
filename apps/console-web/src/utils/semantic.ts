/**
 * SEMANTIC-CONTROL-R1 — 唯一语义归一化 / 展示映射层
 *
 * 职责：把 backend/CPDL 提供的 canonical 语义 → 唯一 presentation 映射。
 * 禁止：
 *   1) 页面散落 switch(reason) / switch(status) 自行解释底层状态；
 *   2) missing → NORMAL / ACTIVE / TRUSTED / LOW；
 *   3) tx_hash 非空 → ANCHORED；KERI VERIFIED → Effective ACTIVE。
 *
 * 本层只做 label/icon/display category，不决定业务 transition。
 */
import { getStatusDisplay, type DisplayStatus } from '@/utils/statusMapper'
import {
  parseAvailability,
  parseAuthority,
  parseFreshness,
  parseOperationOutcome,
  unknownReasonCode,
  type CanonicalReasonCode,
  type EvidenceState,
  type GenericCapabilityAvailability,
  type OperationOutcome,
  type SemanticMeta,
} from '@/types/semantic/control'

export interface OperationOutcomePresentation {
  outcome: OperationOutcome
  label: string
  display: DisplayStatus
  terminal: boolean
}

const OPERATION_OUTCOME_MAP: Record<string, Omit<OperationOutcomePresentation, 'outcome'>> = {
  RECEIVED:            { label: '已接收',     display: 'PENDING', terminal: false },
  AUTHORIZING:         { label: '授权中',     display: 'PENDING', terminal: false },
  AUTHORIZED:          { label: '已授权',     display: 'DEGRADED', terminal: false },
  DENIED:              { label: '已拒绝',     display: 'DEGRADED', terminal: false },
  EXECUTING:           { label: '执行中',     display: 'PENDING', terminal: false },
  EXECUTED:            { label: '已执行',     display: 'DEGRADED', terminal: false },
  EVIDENCED:           { label: '已留证',     display: 'DEGRADED', terminal: false },
  ANCHOR_PENDING:      { label: '待锚定',     display: 'PENDING_RECEIPT', terminal: false },
  ANCHORED:            { label: '已锚定',     display: 'ANCHORED', terminal: false },
  SETTLEMENT_PENDING:  { label: '待结算',     display: 'PENDING_RECEIPT', terminal: false },
  SETTLED:             { label: '已结算',     display: 'HEALTHY', terminal: false },
  TRANSITION_PENDING:  { label: '待转换',     display: 'PENDING_RECEIPT', terminal: false },
  TRANSITIONED:        { label: '已转换',     display: 'DEGRADED', terminal: false },
  COMPLETED:           { label: '已完成',     display: 'HEALTHY', terminal: true },
  BLOCKED:             { label: '已阻塞',     display: 'FAILED', terminal: true },
  FAILED:              { label: '失败',       display: 'FAILED', terminal: true },
  UNKNOWN:             { label: '未知',       display: 'UNKNOWN', terminal: false },
}

/**
 * OperationOutcome 唯一展示映射。未知状态（包括后端未来新增态）→ UNKNOWN。
 */
export function operationOutcomePresentation(raw: string | null | undefined): OperationOutcomePresentation {
  const outcome = parseOperationOutcome(raw)
  return { outcome, ...OPERATION_OUTCOME_MAP[outcome] }
}

export interface ReasonCodePresentation {
  key: string
  label: string
  explanation: string
  known: boolean
}

/**
 * Canonical Reason Code 唯一展示映射（集中式；新增 code 在此登记）。
 * 未知 code → UNKNOWN_REASON(<code>)，禁止归类为 NORMAL。
 */
const REASON_CODE_MAP: Record<string, { label: string; explanation: string }> = {
  OK:                        { label: '正常', explanation: '请求成功' },
  AUTH_SIGNATURE_INVALID:    { label: '签名无效', explanation: 'KERI 签名验证失败' },
  CONTROL_FORKED:            { label: '控制分叉', explanation: '同一序列槽被不同事件占用' },
  CONTROL_STALE:             { label: '序列过期', explanation: '事件序列号不连续' },
  RECOVERY_REJECTED:         { label: '恢复被拒', explanation: '恢复事件不满足前置条件' },
  SUBJECT_AID_MISMATCH:      { label: '主体不匹配', explanation: 'subject_id 与 AID 不一致' },
  KERI_EVENT_MATERIAL_REQUIRED: { label: '事件材料缺失', explanation: '缺少原始 KERI 事件与签名' },
  DERIVED_STATE_WRITE_FAILED:{ label: '派生状态写失败', explanation: '控制状态投影失败' },
  INVALID_BODY:              { label: '请求体无效', explanation: '请求体解析失败' },
  NOT_FOUND:                 { label: '未找到', explanation: '资源不存在' },
  BLOCKED:                   { label: '已阻塞', explanation: '依赖不可用或状态不允许' },
  FAILED:                    { label: '失败', explanation: '操作失败' },
  VALIDATION_ERROR:          { label: '校验失败', explanation: '输入不合法' },
  CONFLICT:                  { label: '冲突', explanation: '状态冲突' },
  STATE_CONFLICT:            { label: '状态冲突', explanation: '当前状态不允许该操作' },
  AUDIT_WRITE_FAILED:        { label: '审计写失败', explanation: '操作审计未能落库' },
  GRANT_PERSIST_FAILED:      { label: '授权落库失败', explanation: '授权记录未能持久化' },
  OUTBOX_ENQUEUE_FAILED:     { label: '上链队列失败', explanation: '锚定任务入队失败' },
  OPERATION_LEDGER_FAILED:   { label: '操作台账失败', explanation: 'operation ledger 不可用' },
  INTERNAL_ERROR:            { label: '内部错误', explanation: '服务内部异常' },
}

export function reasonCodePresentation(code: CanonicalReasonCode | null | undefined): ReasonCodePresentation {
  const key = typeof code === 'string' && code !== '' ? code : 'UNKNOWN'
  const known = key in REASON_CODE_MAP
  if (known) {
    const entry = REASON_CODE_MAP[key]
    return { key, label: entry.label, explanation: entry.explanation, known: true }
  }
  return { key, label: unknownReasonCode(key), explanation: '未知原因码', known: false }
}

export interface EvidenceStatePresentation {
  state: EvidenceState
  label: string
  display: DisplayStatus
}

/**
 * EvidenceState 唯一展示映射。
 * ANCHORED 只能来自 backend 提供的 anchor 语义（不依赖 tx_hash 单独判断）。
 */
export function evidenceStatePresentation(raw: string | null | undefined, anchoredConfirmed?: boolean): EvidenceStatePresentation {
  const u = typeof raw === 'string' ? raw.toUpperCase() : ''
  switch (u) {
    case 'CREATED':
    case 'SEALED':
      return { state: 'CREATED', label: '已创建', display: 'PENDING' }
    case 'BATCHED':
      return { state: 'BATCHED', label: '已入批', display: 'DEGRADED' }
    case 'PENDING':
    case 'PENDING_RECEIPT':
    case 'TX_SUBMITTED':
    case 'UPLOADED':
      return { state: 'PENDING_ANCHOR', label: '待锚定', display: 'PENDING_RECEIPT' }
    case 'ANCHORED':
      // 只有 backend 明确确认锚定（含有效 block）才显示已锚定
      if (anchoredConfirmed === true) return { state: 'ANCHORED', label: '已锚定', display: 'ANCHORED' }
      return { state: 'PENDING_ANCHOR', label: '待确认', display: 'PENDING_RECEIPT' }
    case 'SETTLED':
    case 'SETTLED_TRUSTED':
      return { state: 'SETTLED', label: '已结算', display: 'HEALTHY' }
    case 'FAILED':
    case 'REVERTED':
      return { state: 'FAILED', label: '失败', display: 'FAILED' }
    default:
      return { state: 'UNKNOWN', label: '未知', display: 'UNKNOWN' }
  }
}

export interface CapabilityAvailabilityPresentation {
  state: GenericCapabilityAvailability
  label: string
  display: DisplayStatus
}

export function capabilityAvailabilityPresentation(raw: string | null | undefined): CapabilityAvailabilityPresentation {
  const u = typeof raw === 'string' ? raw.toUpperCase() : ''
  switch (u) {
    case 'AVAILABLE':
    case 'ACTIVE':
      return { state: 'AVAILABLE', label: '可用', display: 'HEALTHY' }
    case 'UNAVAILABLE':
    case 'DISABLED':
      return { state: 'UNAVAILABLE', label: '不可用', display: 'UNAVAILABLE' }
    case 'EXPIRED':
    case 'STALE':
      return { state: 'EXPIRED', label: '已过期', display: 'DEGRADED' }
    case 'REVOKED':
      return { state: 'REVOKED', label: '已吊销', display: 'FAILED' }
    default:
      return { state: 'UNKNOWN', label: '未知', display: 'UNKNOWN' }
  }
}

/**
 * 从后端 /console 原始块构造 SemanticMeta（缺失字段 → UNKNOWN，绝不回退默认）
 */
export function semanticMetaFrom(raw: Record<string, unknown> | null | undefined): SemanticMeta {
  const r = raw ?? {}
  return {
    authority: parseAuthority(r.authority),
    freshness: parseFreshness(r.freshness),
    availability: parseAvailability(r.availability),
    source: typeof r.source === 'string' ? r.source : undefined,
  }
}

/** 语义工具：展示一个 UNKNOWN 语义块的辅助标签（供 UI 复用，非新真值） */
export function unknownSemanticLabel(meta: SemanticMeta | null | undefined): string {
  if (!meta) return '未知'
  if (meta.authority === 'UNKNOWN') return '未知来源'
  if (meta.availability === 'UNAVAILABLE') return '不可用'
  if (meta.freshness === 'STALE') return '数据过期'
  return '可用'
}

/** 校验 semantic 层不引入任何 KERI EffectiveAuthority 推断（R2 前恒为 UNKNOWN） */
export const EFFECTIVE_AUTHORITY_R2_ONLY = 'UNKNOWN' as const

export { getStatusDisplay }