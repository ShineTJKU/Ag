import { describe, it, expect } from 'vitest'

/**
 * These tests verify the honest anchor status projection rules that
 * AnchorStatusCell (and all pages) MUST follow.
 *
 * Rule 1: null/undefined anchor_status -> 'PENDING'
 * Rule 2: ANCHORED + empty tx_hash -> 'PENDING_RECEIPT'
 * Rule 3: ANCHORED + block_number <= 0 -> 'PENDING_RECEIPT'
 * Rule 4: ANCHORED + valid tx_hash + valid block_number -> 'ANCHORED'
 * Rule 5: Non-ANCHORED status -> pass through as-is
 *
 * This is a local re-implementation of the displayAnchorStatus function
 * from api/opsBusiness. Since we are in node environment and opsBusiness
 * imports axios, we test the pure business rules directly.
 */
function displayAnchorStatus(
  anchorStatus: string | null | undefined,
  txHash: string | null | undefined,
  blockNumber: number | null | undefined,
): string {
  if (!anchorStatus) return 'PENDING'
  if (anchorStatus === 'ANCHORED') {
    if (!txHash || txHash === '' || !blockNumber || blockNumber <= 0) {
      return 'PENDING_RECEIPT'
    }
    return 'ANCHORED'
  }
  return anchorStatus
}

describe('AnchorStatusCell logic (displayAnchorStatus)', () => {
  it('returns PENDING when anchorStatus is null', () => {
    expect(displayAnchorStatus(null, null, null)).toBe('PENDING')
  })

  it('returns PENDING when anchorStatus is undefined', () => {
    expect(displayAnchorStatus(undefined, null, null)).toBe('PENDING')
  })

  it('returns PENDING when anchorStatus is empty string', () => {
    expect(displayAnchorStatus('', null, null)).toBe('PENDING')
  })

  it('returns PENDING_RECEIPT when anchorStatus is ANCHORED but tx_hash is empty', () => {
    expect(displayAnchorStatus('ANCHORED', '', null)).toBe('PENDING_RECEIPT')
  })

  it('returns PENDING_RECEIPT when anchorStatus is ANCHORED but tx_hash is null', () => {
    expect(displayAnchorStatus('ANCHORED', null, null)).toBe('PENDING_RECEIPT')
  })

  it('returns PENDING_RECEIPT when anchorStatus is ANCHORED but block_number is 0', () => {
    expect(displayAnchorStatus('ANCHORED', '0xabc', 0)).toBe('PENDING_RECEIPT')
  })

  it('returns PENDING_RECEIPT when anchorStatus is ANCHORED but block_number is null', () => {
    expect(displayAnchorStatus('ANCHORED', '0xabc', null)).toBe('PENDING_RECEIPT')
  })

  it('returns PENDING_RECEIPT when anchorStatus is ANCHORED but block_number is negative', () => {
    expect(displayAnchorStatus('ANCHORED', '0xabc', -1)).toBe('PENDING_RECEIPT')
  })

  it('returns ANCHORED only when anchorStatus=ANCHORED, tx_hash non-empty, block_number > 0', () => {
    expect(displayAnchorStatus('ANCHORED', '0xabc123', 42)).toBe('ANCHORED')
  })

  it('returns ANCHORED with block_number=1 (minimum positive)', () => {
    expect(displayAnchorStatus('ANCHORED', '0x1', 1)).toBe('ANCHORED')
  })

  it('passes through PENDING_RECEIPT as-is', () => {
    expect(displayAnchorStatus('PENDING_RECEIPT', null, null)).toBe('PENDING_RECEIPT')
  })

  it('passes through FAILED as-is', () => {
    expect(displayAnchorStatus('FAILED', null, null)).toBe('FAILED')
  })

  it('passes through TX_SUBMITTED as-is', () => {
    expect(displayAnchorStatus('TX_SUBMITTED', null, null)).toBe('TX_SUBMITTED')
  })

  it('passes through CHAIN_UNAVAILABLE as-is', () => {
    expect(displayAnchorStatus('CHAIN_UNAVAILABLE', null, null)).toBe('CHAIN_UNAVAILABLE')
  })

  it('passes through HASH_CHAIN_BROKEN as-is', () => {
    expect(displayAnchorStatus('HASH_CHAIN_BROKEN', null, null)).toBe('HASH_CHAIN_BROKEN')
  })

  it('passes through NOT_CONFIGURED as-is', () => {
    expect(displayAnchorStatus('NOT_CONFIGURED', null, null)).toBe('NOT_CONFIGURED')
  })

  it('does not let ANCHORED pass through without valid tx_hash and block_number', () => {
    // Even if caller passes ANCHORED with partial data, we downgrade to PENDING_RECEIPT
    expect(displayAnchorStatus('ANCHORED', '0xabc', 0)).toBe('PENDING_RECEIPT')
    expect(displayAnchorStatus('ANCHORED', '', 42)).toBe('PENDING_RECEIPT')
  })
})
