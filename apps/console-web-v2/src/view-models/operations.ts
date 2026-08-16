import type { OperationBundleDto, OperationIndexDto, OperationIndexItemDto } from '@/api/operation'
import type { AuthorityState, AvailabilityState, FreshnessState } from '@/contracts/truth'

export type OperationLifecycle = 'PLANNED' | 'AUTHORIZED' | 'RUNNING' | 'SETTLED' | 'FAILED' | 'UNKNOWN'
export type OperationSourceState = 'LOADING' | 'CONNECTED' | 'EMPTY' | 'UNAVAILABLE' | 'ERROR'

export interface OperationItemViewModel {
  operationId: string
  vehicleId: string
  domain: string
  rawStatus: string
  lifecycle: OperationLifecycle
  lifecycleAuthority: 'DERIVED'
  timestamp: string
  evidenceCount: number
  authority: AuthorityState
  freshness: FreshnessState
}

export interface OperationsViewModel {
  sourceState: OperationSourceState
  items: OperationItemViewModel[]
  metrics: { total: number; planned: number; authorized: number; running: number; settled: number; failed: number }
  coverage: { vehiclePageCount: number; vehiclePageHasMore: boolean }
}

export interface OperationDetailViewModel {
  sourceState: 'CONNECTED' | 'UNAVAILABLE' | 'NOT_FOUND' | 'ERROR'
  operationId: string
  operation: { businessType: string; subjectId: string; status: string; createdAt: string; terminalAt: string }
  lifecycle: OperationLifecycle
  lifecycleAuthority: 'DERIVED'
  stages: Array<{ evidenceCount: number; evidenceIds: string[]; settlementRefs: string[]; transitionRefs: string[]; auditBundleRefs: string[] }>
  chain: {
    vehicleId: string
    evidenceIds: string[]
    anchored: boolean
    txHash: string
    blockNumber: string
    hasAuthorization: boolean
    hasExecution: boolean
    settlementCount: number
    transitionCount: number
  }
  authority: AuthorityState
  availability: AvailabilityState
  freshness: FreshnessState
}

function lifecycle(status: string): OperationLifecycle {
  switch (status.toUpperCase()) {
    case 'AUTHORIZED': return 'AUTHORIZED'
    case 'EXECUTING':
    case 'EXECUTED':
    case 'EVIDENCED':
    case 'ANCHOR_PENDING':
    case 'ANCHORED':
    case 'SETTLEMENT_PENDING':
    case 'TRANSITION_PENDING': return 'RUNNING'
    case 'SETTLED':
    case 'TRANSITIONED':
    case 'COMPLETED': return 'SETTLED'
    case 'FAILED':
    case 'BLOCKED':
    case 'DENIED': return 'FAILED'
    case 'RECEIVED':
    case 'AUTHORIZING': return 'PLANNED'
    default: return 'UNKNOWN'
  }
}

function item(item: OperationIndexItemDto): OperationItemViewModel {
  return {
    operationId: item.operation_id,
    vehicleId: item.vehicle_id,
    domain: item.domain || 'UNKNOWN',
    rawStatus: item.status || 'UNKNOWN',
    lifecycle: lifecycle(item.status),
    lifecycleAuthority: 'DERIVED',
    timestamp: item.timestamp,
    evidenceCount: item.evidence_count,
    authority: item.authority,
    freshness: item.freshness
  }
}

function metrics(items: OperationItemViewModel[]) {
  return {
    total: items.length,
    planned: items.filter((entry) => entry.lifecycle === 'PLANNED').length,
    authorized: items.filter((entry) => entry.lifecycle === 'AUTHORIZED').length,
    running: items.filter((entry) => entry.lifecycle === 'RUNNING').length,
    settled: items.filter((entry) => entry.lifecycle === 'SETTLED').length,
    failed: items.filter((entry) => entry.lifecycle === 'FAILED').length
  }
}

export function buildOperationsViewModel(index: OperationIndexDto): OperationsViewModel {
  const items = index.items.map(item)
  return {
    sourceState: items.length > 0 ? 'CONNECTED' : 'EMPTY',
    items,
    metrics: metrics(items),
    coverage: { vehiclePageCount: index.vehicle_page_count, vehiclePageHasMore: index.vehicle_page_has_more }
  }
}

export function createUnknownOperationsViewModel(sourceState: 'LOADING' | 'UNAVAILABLE' | 'ERROR' = 'UNAVAILABLE'): OperationsViewModel {
  return { sourceState, items: [], metrics: { total: 0, planned: 0, authorized: 0, running: 0, settled: 0, failed: 0 }, coverage: { vehiclePageCount: 0, vehiclePageHasMore: false } }
}

export function buildOperationDetailViewModel(bundle: OperationBundleDto): OperationDetailViewModel {
  const chain = bundle.chain
  const anchor = chain?.anchor ?? {}
  const txHash = typeof anchor.tx_hash === 'string' ? anchor.tx_hash.trim() : ''
  const blockNumber = typeof anchor.block_number === 'number' && anchor.block_number > 0 ? String(anchor.block_number) : ''
  const evidenceIds = [
    ...bundle.stages.flatMap((stage) => stage.evidence_ids),
    ...(chain?.evidence ?? []).map((entry) => typeof entry.evidence_id === 'string' ? entry.evidence_id : '')
  ].filter((value, index, list) => value.length > 0 && list.indexOf(value) === index)
  return {
    sourceState: 'CONNECTED',
    operationId: bundle.operation_id,
    operation: { businessType: bundle.operation.business_type || 'UNKNOWN', subjectId: bundle.operation.subject_id || 'UNKNOWN', status: bundle.operation.status || 'UNKNOWN', createdAt: bundle.operation.created_at || '', terminalAt: bundle.operation.terminal_at || '' },
    lifecycle: lifecycle(bundle.operation.status),
    lifecycleAuthority: 'DERIVED',
    stages: bundle.stages.map((stage) => ({ evidenceCount: stage.evidence_count, evidenceIds: stage.evidence_ids, settlementRefs: stage.settlement_refs, transitionRefs: stage.transition_refs, auditBundleRefs: stage.audit_bundle_refs })),
    chain: { vehicleId: chain?.vehicle_id || '', evidenceIds, anchored: txHash.length > 0 && blockNumber.length > 0, txHash, blockNumber, hasAuthorization: Boolean(chain?.authorization && Object.keys(chain.authorization).length), hasExecution: Boolean(chain?.execution && Object.keys(chain.execution).length), settlementCount: chain?.settlement.length ?? 0, transitionCount: chain?.transition.length ?? 0 },
    authority: 'AUTHORITATIVE',
    availability: 'AVAILABLE',
    freshness: 'CURRENT'
  }
}

export function createUnknownOperationDetailViewModel(operationId: string, sourceState: 'UNAVAILABLE' | 'NOT_FOUND' | 'ERROR'): OperationDetailViewModel {
  return { sourceState, operationId, operation: { businessType: 'UNKNOWN', subjectId: 'UNKNOWN', status: 'UNKNOWN', createdAt: '', terminalAt: '' }, lifecycle: 'UNKNOWN', lifecycleAuthority: 'DERIVED', stages: [], chain: { vehicleId: '', evidenceIds: [], anchored: false, txHash: '', blockNumber: '', hasAuthorization: false, hasExecution: false, settlementCount: 0, transitionCount: 0 }, authority: 'UNKNOWN', availability: sourceState === 'NOT_FOUND' ? 'UNAVAILABLE' : 'UNKNOWN', freshness: 'UNKNOWN' }
}

export { lifecycle as projectOperationLifecycle }
