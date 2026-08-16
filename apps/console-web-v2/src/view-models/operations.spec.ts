import { describe, expect, it } from 'vitest'
import { buildOperationDetailViewModel, buildOperationsViewModel, projectOperationLifecycle } from './operations'
import { parseOperationBundle } from '@/api/operation'

describe('operation truth view models', () => {
  it('projects canonical states without claiming the UI projection is backend state', () => {
    expect(projectOperationLifecycle('RECEIVED')).toBe('PLANNED')
    expect(projectOperationLifecycle('EXECUTING')).toBe('RUNNING')
    expect(projectOperationLifecycle('COMPLETED')).toBe('SETTLED')
    expect(projectOperationLifecycle('BLOCKED')).toBe('FAILED')
  })

  it('does not call an empty tx hash anchored', () => {
    const bundle = parseOperationBundle({ data: { operation_id: 'op-1', operation: { operation_id: 'op-1', business_type: 'OTA', subject_id: 'veh-1', status: 'ANCHORED', created_at: '2026-08-16T01:00:00Z' }, stages: [], chain: { operation_id: 'op-1', operation_type: 'OTA', subject_id: 'veh-1', vehicle_id: 'veh-1', evidence: [], anchor: { tx_hash: '', block_number: 123 }, settlement: [], transition: [] } } })
    expect(buildOperationDetailViewModel(bundle).chain.anchored).toBe(false)
  })

  it('does not treat whitespace-only transaction hashes as receipts', () => {
    const bundle = parseOperationBundle({ data: { operation_id: 'op-whitespace', operation: { operation_id: 'op-whitespace', status: 'EXECUTED' }, stages: [], chain: { operation_id: 'op-whitespace', evidence: [], anchor: { tx_hash: '   ', block_number: 42 }, settlement: [], transition: [] } } })
    expect(buildOperationDetailViewModel(bundle).chain.anchored).toBe(false)
  })

  it('marks a real operation list as connected only when activity exists', () => {
    const model = buildOperationsViewModel({ items: [], vehicle_page_count: 2, vehicle_page_has_more: true, authority: 'AUTHORITATIVE', freshness: 'CURRENT' })
    expect(model.sourceState).toBe('EMPTY')
    expect(model.coverage.vehiclePageHasMore).toBe(true)
  })
})
