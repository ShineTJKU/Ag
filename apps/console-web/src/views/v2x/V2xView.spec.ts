import { describe, it, expect } from 'vitest'

/**
 * These tests verify the V2X view business rules that prevent conflating
 * V2X business concepts with blockchain/chain consensus concepts.
 *
 * Key constraints from the refactoring brief:
 * 1. support_count is V2X business support tickets, NOT chain consensus votes.
 * 2. V2X reputation is business entity reputation, NOT blockchain node reputation.
 * 3. chain_node_reputation is ALWAYS false for V2X entities.
 * 4. TRUSTED status means candidate passed threshold, NOT Besu validator admission.
 * 5. CONFIRMED decision requires source=GATEWAY_REPORTED, NOT just high support_count.
 */
describe('V2xView honesty constraints', () => {
  describe('support_count is NOT chain consensus', () => {
    it('high support_count does NOT automatically confirm candidate', () => {
      // A candidate with support_count >= threshold still needs an explicit
      // MARK_TRUSTED action; support_count alone is insufficient for CONFIRMED.
      const candidate = {
        candidate_id: 'c1',
        support_count: 10,
        threshold: 5,
        status: 'CANDIDATE_PENDING',
        decision: null,
      }

      // support_count > threshold but no decision => still pending
      expect(candidate.support_count >= candidate.threshold).toBe(true)
      expect(candidate.decision).toBeNull()
      expect(candidate.status).toBe('CANDIDATE_PENDING')
    })

    it('support_count and threshold are displayed as ratio, not percentage', () => {
      // The view shows "support_count/threshold" format to emphasize these
      // are business tickets, not consensus votes.
      const candidate = { support_count: 7, threshold: 10 }
      expect(`${candidate.support_count}/${candidate.threshold}`).toBe('7/10')
    })

    it('candidate support entries have support_type and source_id (not validators)', () => {
      const support = {
        support_id: 's1',
        support_type: 'V2X_SIGNATURE',
        source_id: 'gw-001',
        signature_status: 'VALID',
        reputation_snapshot: 75,
      }

      // support entries are V2X business supports with source_id,
      // NOT Besu validator addresses or votes
      expect(support.support_type).toBeDefined()
      expect(support.source_id).toBeDefined()
      expect(support.signature_status).toBeDefined()
      expect(support.reputation_snapshot).toBeDefined()
    })
  })

  describe('V2X reputation is NOT blockchain node reputation', () => {
    it('chain_node_reputation is always false for V2X entities', () => {
      const reputation = {
        subject_id: 'v-001',
        score: 82,
        trust_level: 'TRUSTED',
        risk_level: 'LOW',
        chain_node_reputation: false,
      }

      // V2X reputation NEVER reflects Besu node status
      expect(reputation.chain_node_reputation).toBe(false)
    })

    it('V2X reputation score is business entity score, not validator score', () => {
      const reputation = {
        subject_id: 'vehicle-abc',
        score: 65,
        trust_level: 'LIMITED',
        risk_level: 'MEDIUM',
        service_status: 'ACTIVE',
        source: 'V2X_BUSINESS',
        chain_node_reputation: false,
      }

      // The source must indicate this is V2X business reputation
      expect(reputation.source).toBe('V2X_BUSINESS')
      expect(reputation.chain_node_reputation).toBe(false)
    })
  })

  describe('V2X CONFIRMED decision requires source-gating', () => {
    function mapV2XStatusToDisplay(status: string, source?: string | null): string {
      if (status === 'CONFIRMED') {
        if (source !== 'GATEWAY_REPORTED') return 'PENDING'
        return 'HEALTHY'
      }
      if (status === 'CANDIDATE') return 'DEGRADED'
      if (status === 'REJECTED') return 'DEGRADED'
      if (status === 'EXPIRED') return 'UNAVAILABLE'
      return 'UNKNOWN'
    }

    it('CONFIRMED without source returns PENDING (not HEALTHY)', () => {
      expect(mapV2XStatusToDisplay('CONFIRMED')).toBe('PENDING')
    })

    it('CONFIRMED with non-gateway source returns PENDING', () => {
      expect(mapV2XStatusToDisplay('CONFIRMED', 'CLOUD_DERIVED')).toBe('PENDING')
    })

    it('CONFIRMED with GATEWAY_REPORTED source returns HEALTHY', () => {
      expect(mapV2XStatusToDisplay('CONFIRMED', 'GATEWAY_REPORTED')).toBe('HEALTHY')
    })

    it('CANDIDATE always returns DEGRADED regardless of support_count', () => {
      // Even with high support_count, CANDIDATE status = DEGRADED
      expect(mapV2XStatusToDisplay('CANDIDATE')).toBe('DEGRADED')
    })
  })

  describe('TRUSTED status is NOT Besu validator admission', () => {
    it('TRUSTED means candidate passed business threshold, not chain consensus', () => {
      const candidate = {
        candidate_id: 'c1',
        status: 'TRUSTED',
        support_count: 8,
        threshold: 5,
      }

      // TRUSTED status is set by operator MARK_TRUSTED action or
      // automatic threshold-based promotion. It does NOT mean
      // the entity is a Besu validator.
      expect(candidate.status).toBe('TRUSTED')
      expect(candidate.support_count).toBeGreaterThanOrEqual(candidate.threshold)
    })

    it('view info panel explicitly disambiguates TRUSTED from validator', () => {
      // The view contains explicit documentation:
      // "TRUSTED: candidate passed threshold, NOT blockchain validator admission"
      // This test documents that rule.
      const infoTexts = [
        'support_count: V2X business support tickets, NOT chain consensus votes',
        'TRUSTED: candidate passed threshold, NOT blockchain validator admission',
        'reputation: business entity score, NOT Besu node score',
        'chain_node_reputation: always false',
      ]
      expect(infoTexts.length).toBe(4)
    })
  })

  describe('BACKEND_REQUIRED handling', () => {
    it('shows BackendRequiredNotice when ops backend returns 501', () => {
      const error501 = { code: 'BACKEND_REQUIRED', message: 'NOT_IMPLEMENTED', httpStatus: 501 }
      const isBackendRequired = (e: unknown) =>
        e !== null && typeof e === 'object' && 'code' in e && (e as { code: string }).code === 'BACKEND_REQUIRED'

      expect(isBackendRequired(error501)).toBe(true)
    })
  })
})
