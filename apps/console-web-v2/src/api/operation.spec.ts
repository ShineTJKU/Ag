import { describe, expect, it } from 'vitest'
import { buildOperationIndex, parseOperationBundle } from './operation'

describe('operation contract parser', () => {
  it('keeps operation_id as the activity correlation key and deduplicates by newest observation', () => {
    const index = buildOperationIndex(
      { items: [], next_cursor: '', has_more: false, limit: 20, authority: 'AUTHORITATIVE', freshness: 'CURRENT' },
      [{ vehicleId: 'veh-1', activity: { vehicle_id: 'veh-1', mainline: 'operation_id', authority: 'AUTHORITATIVE', freshness: 'CURRENT', activity: [{ operation_id: 'op-1', domain: 'OTA', status: 'EXECUTING', timestamp: '2026-08-16T02:00:00Z', evidence_count: 2, authority: 'AUTHORITATIVE' }] } }, { vehicleId: 'veh-1', activity: { vehicle_id: 'veh-1', mainline: 'operation_id', authority: 'AUTHORITATIVE', freshness: 'CURRENT', activity: [{ operation_id: 'op-1', domain: 'OTA', status: 'RECEIVED', timestamp: '2026-08-16T01:00:00Z', evidence_count: 1, authority: 'AUTHORITATIVE' }] } }]
    )
    expect(index.items).toHaveLength(1)
    expect(index.items[0].status).toBe('EXECUTING')
  })

  it('parses the backend success envelope and preserves absent stages', () => {
    const bundle = parseOperationBundle({ data: { operation_id: 'op-1', operation: { operation_id: 'op-1', business_type: 'OTA', subject_id: 'veh-1', status: 'EVIDENCED', created_at: '2026-08-16T01:00:00Z' }, stages: [{ evidence_count: 1, evidence_ids: ['ev-1'] }], chain: { operation_id: 'op-1', operation_type: 'OTA', subject_id: 'veh-1', vehicle_id: 'veh-1', evidence: [{ evidence_id: 'ev-1' }], settlement: [], transition: [] } } })
    expect(bundle.operation.operation_id).toBe('op-1')
    expect(bundle.stages[0].evidence_ids).toEqual(['ev-1'])
    expect(bundle.chain?.authorization).toEqual({})
  })
})
