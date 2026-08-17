import { buildEvidenceViewModel, type EvidenceViewModel } from '@/view-models/evidence'
import type { EvidenceSnapshotDto } from '@/api/evidence'

/** Development browser QA fixture. Never a production fallback. */
export function createEvidenceQaFixture(): EvidenceViewModel {
  const snapshot: EvidenceSnapshotDto = {
    status: { total_events: 4, pending_anchor: 2, anchored: 1, total_batches: 2, last_anchor_time: '2026-08-16T07:10:00Z', chain_connected: true, chain_connected_status: 'OBSERVED' },
    events: [
      { evidence_id: 'ev-anchored-001', event_type: 'OTA_EXECUTION_RECORDED', entity_type: 'vehicle', entity_id: 'veh-m2-bound', actor: 'gw-ap-01', payload: { operation_id: 'op-ota-0007' }, previous_hash: 'hash-prev-00', current_hash: 'hash-current-01', anchor_status: 'ANCHORED', anchored_at: '2026-08-16T07:10:00Z', created_at: '2026-08-16T07:09:00Z', vehicle_id: 'veh-m2-bound', gateway_id: 'gw-ap-01', operation_id: 'op-ota-0007', tx_hash: '0xabc123', block_number: 18765432 },
      { evidence_id: 'ev-receipt-002', event_type: 'DIGITAL_KEY_RESULT', entity_type: 'vehicle', entity_id: 'veh-m2-pending', actor: 'gw-eu-07', payload: { operation_id: 'op-dk-0002' }, previous_hash: 'hash-current-01', current_hash: 'hash-current-02', anchor_status: 'PENDING_RECEIPT', anchored_at: '', created_at: '2026-08-16T07:05:00Z', vehicle_id: 'veh-m2-pending', gateway_id: 'gw-eu-07', operation_id: 'op-dk-0002', tx_hash: '0xdef456', block_number: null },
      { evidence_id: 'ev-batched-003', event_type: 'V2X_SETTLEMENT_RECORDED', entity_type: 'vehicle', entity_id: 'veh-m2-bound', actor: 'gw-ap-01', payload: {}, previous_hash: 'hash-current-02', current_hash: 'hash-current-03', anchor_status: 'BATCHED', anchored_at: '', created_at: '2026-08-16T07:00:00Z', vehicle_id: 'veh-m2-bound', gateway_id: 'gw-ap-01', operation_id: '', tx_hash: '', block_number: null },
      { evidence_id: 'ev-failed-004', event_type: 'CHAIN_ANCHOR_FAILED', entity_type: 'gateway', entity_id: 'gw-eu-07', actor: 'system', payload: {}, previous_hash: 'hash-current-03', current_hash: 'hash-current-04', anchor_status: 'FAILED', anchored_at: '', created_at: '2026-08-16T06:55:00Z', vehicle_id: '', gateway_id: 'gw-eu-07', operation_id: '', tx_hash: '', block_number: null }
    ],
    batches: [
      { batch_id: 'batch-20260816-001', event_count: 1, merkle_root: 'root-anchored-01', tx_hash: '0xabc123', block_number: 18765432, status: 'ANCHORED', created_at: '2026-08-16T07:08:00Z' },
      { batch_id: 'batch-20260816-002', event_count: 2, merkle_root: 'root-pending-02', tx_hash: '0xdef456', block_number: null, status: 'PENDING_RECEIPT', created_at: '2026-08-16T07:04:00Z' }
    ],
    pending: []
  }
  return buildEvidenceViewModel(snapshot)
}
