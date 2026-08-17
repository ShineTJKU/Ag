import { describe, expect, it } from 'vitest'
import { normalizeEvidenceAnchorState, parseEvidenceEvent, parseEvidenceStatus } from './evidence'

describe('evidence contract parsers', () => {
  it('never upgrades a transaction hash without a receipt block', () => {
    expect(normalizeEvidenceAnchorState('ANCHORED', '0xabc', null)).toBe('PENDING_RECEIPT')
    expect(normalizeEvidenceAnchorState('ANCHORED', '', 42)).toBe('BATCHED')
    expect(normalizeEvidenceAnchorState('ANCHORED', '0xabc', 42)).toBe('ANCHORED')
  })

  it('parses the response envelope and preserves event payload facts', () => {
    const event = parseEvidenceEvent({ evidence_id: 'ev-1', event_type: 'OTA_EXECUTED', data: '{"operation_id":"op-1"}', anchor_status: 'ANCHORED', tx_hash: '0x1', block_number: 9 })
    expect(event.payload.operation_id).toBe('op-1')
    expect(event.anchor_status).toBe('ANCHORED')
    expect(parseEvidenceStatus({ data: { total_events: 4, chain_connected_status: 'OBSERVED' } }).total_events).toBe(4)
  })
})
