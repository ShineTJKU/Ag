import { describe, expect, it } from 'vitest'
import { buildEvidenceViewModel } from './evidence'

describe('evidence truth view model', () => {
  it('counts only receipt-complete records as anchored', () => {
    const model = buildEvidenceViewModel({ status: { total_events: 2, pending_anchor: 1, anchored: 1, total_batches: 1, last_anchor_time: '', chain_connected: true, chain_connected_status: 'OBSERVED' }, events: [
      { evidence_id: 'a', event_type: 'A', entity_type: '', entity_id: '', actor: '', payload: {}, previous_hash: '', current_hash: '', anchor_status: 'ANCHORED', anchored_at: '', created_at: '', vehicle_id: '', gateway_id: '', operation_id: '', tx_hash: '0x1', block_number: 2 },
      { evidence_id: 'b', event_type: 'B', entity_type: '', entity_id: '', actor: '', payload: {}, previous_hash: '', current_hash: '', anchor_status: 'PENDING_RECEIPT', anchored_at: '', created_at: '', vehicle_id: '', gateway_id: '', operation_id: '', tx_hash: '0x2', block_number: null }
    ], batches: [], pending: [] })
    expect(model.metrics.anchored).toBe(1)
    expect(model.metrics.pendingReceipt).toBe(1)
    expect(model.chain.status).toBe('OBSERVED')
  })
})
