import { parseOperationBundle, type OperationBundleDto, type OperationIndexDto } from '@/api/operation'
import { buildOperationDetailViewModel, buildOperationsViewModel } from '@/view-models/operations'

/**
 * Browser QA data only. The caller must gate this module with
 * import.meta.env.DEV and ?fixture=1. It is never a production fallback.
 */
export function createOperationQaFixture() {
  const index: OperationIndexDto = {
    items: [
      { operation_id: 'op-ota-0007', domain: 'OTA', status: 'EXECUTING', timestamp: '2026-08-16T01:00:00Z', evidence_count: 3, vehicle_id: 'veh-m2-bound', authority: 'AUTHORITATIVE', freshness: 'CURRENT' },
      { operation_id: 'op-dk-0004', domain: 'DIGITAL_KEY', status: 'AUTHORIZED', timestamp: '2026-08-15T22:40:00Z', evidence_count: 2, vehicle_id: 'veh-m2-bound', authority: 'AUTHORITATIVE', freshness: 'CURRENT' },
      { operation_id: 'op-v2x-0002', domain: 'V2X', status: 'RECEIVED', timestamp: '2026-08-15T18:10:00Z', evidence_count: 0, vehicle_id: 'veh-m2-pending', authority: 'AUTHORITATIVE', freshness: 'CURRENT' },
      { operation_id: 'op-ota-0003', domain: 'OTA', status: 'COMPLETED', timestamp: '2026-08-14T11:05:00Z', evidence_count: 4, vehicle_id: 'veh-m2-bound', authority: 'AUTHORITATIVE', freshness: 'CURRENT' },
      { operation_id: 'op-dk-0001', domain: 'DIGITAL_KEY', status: 'FAILED', timestamp: '2026-08-13T09:25:00Z', evidence_count: 1, vehicle_id: 'veh-m2-pending', authority: 'AUTHORITATIVE', freshness: 'CURRENT' }
    ],
    vehicle_page_count: 3,
    vehicle_page_has_more: false,
    authority: 'AUTHORITATIVE',
    freshness: 'CURRENT'
  }
  const bundle = parseOperationBundle({ data: {
    operation_id: 'op-ota-0007',
    operation: { operation_id: 'op-ota-0007', business_type: 'OTA', subject_id: 'veh-m2-bound', status: 'EXECUTING', created_at: '2026-08-16T00:44:00Z', terminal_at: null },
    stages: [{ evidence_count: 3, evidence_ids: ['ev-ota-0007-01', 'ev-ota-0007-02'], settlement_refs: [], transition_refs: [], audit_bundle_refs: [] }],
    chain: { operation_id: 'op-ota-0007', operation_type: 'OTA', subject_id: 'veh-m2-bound', vehicle_id: 'veh-m2-bound', authorization: { authorization_object_id: 'auth-ota-0007' }, execution: { execution_result: 'IN_PROGRESS' }, evidence: [{ evidence_id: 'ev-ota-0007-01' }], anchor: {}, settlement: [], transition: [], new_state: {} },
    governance: { source: 'QA_FIXTURE' }
  } })
  return { operations: buildOperationsViewModel(index), details: new Map<string, ReturnType<typeof buildOperationDetailViewModel>>([['op-ota-0007', buildOperationDetailViewModel(bundle)]]) }
}

export function fixtureBundle(operationId: string): OperationBundleDto | null {
  if (operationId !== 'op-ota-0007') return null
  return parseOperationBundle({ data: {
    operation_id: operationId,
    operation: { operation_id: operationId, business_type: 'OTA', subject_id: 'veh-m2-bound', status: 'EXECUTING', created_at: '2026-08-16T00:44:00Z' },
    stages: [{ evidence_count: 3, evidence_ids: ['ev-ota-0007-01', 'ev-ota-0007-02'], settlement_refs: [], transition_refs: [], audit_bundle_refs: [] }],
    chain: { operation_id: operationId, operation_type: 'OTA', subject_id: 'veh-m2-bound', vehicle_id: 'veh-m2-bound', authorization: { authorization_object_id: 'auth-ota-0007' }, execution: { execution_result: 'IN_PROGRESS' }, evidence: [{ evidence_id: 'ev-ota-0007-01' }], anchor: {}, settlement: [], transition: [], new_state: {} }
  } })
}
