import { describe, it, expect } from 'vitest'
import {
  mapEvidenceAnchorToDisplay,
  mapGatewayToDisplay,
  mapOTAStatusToDisplay,
  mapDKDecisionToDisplay,
  mapV2XStatusToDisplay,
  mapAPIErrorToDisplay,
} from './statusMapper'

describe('mapEvidenceAnchorToDisplay', () => {
  it('maps ANCHORED with valid block_number to ANCHORED', () => {
    expect(mapEvidenceAnchorToDisplay('ANCHORED', 12345)).toBe('ANCHORED')
  })

  it('maps ANCHORED without block_number to PENDING_RECEIPT', () => {
    expect(mapEvidenceAnchorToDisplay('ANCHORED', null)).toBe('PENDING_RECEIPT')
  })

  it('maps ANCHORED with block_number=0 to PENDING_RECEIPT', () => {
    expect(mapEvidenceAnchorToDisplay('ANCHORED', 0)).toBe('PENDING_RECEIPT')
  })

  it('maps tx only (TX_SUBMITTED) to PENDING_RECEIPT', () => {
    expect(mapEvidenceAnchorToDisplay('TX_SUBMITTED')).toBe('PENDING_RECEIPT')
  })

  it('maps FAILED to FAILED', () => {
    expect(mapEvidenceAnchorToDisplay('FAILED')).toBe('FAILED')
  })

  it('maps CHAIN_UNAVAILABLE to UNAVAILABLE', () => {
    expect(mapEvidenceAnchorToDisplay('CHAIN_UNAVAILABLE')).toBe('UNAVAILABLE')
  })

  it('maps HASH_CHAIN_BROKEN to HASH_CHAIN_BROKEN', () => {
    expect(mapEvidenceAnchorToDisplay('HASH_CHAIN_BROKEN')).toBe('HASH_CHAIN_BROKEN')
  })

  it('maps unknown status to UNKNOWN', () => {
    expect(mapEvidenceAnchorToDisplay('SOME_RANDOM')).toBe('UNKNOWN')
  })
})

describe('mapGatewayToDisplay', () => {
  it('maps verified active gateway with recent heartbeat to HEALTHY', () => {
    expect(mapGatewayToDisplay(true, 'ACTIVE', 5)).toBe('HEALTHY')
  })

  it('maps gateway with stale heartbeat to OFFLINE', () => {
    expect(mapGatewayToDisplay(true, 'ACTIVE', 60)).toBe('OFFLINE')
  })

  it('maps unverified gateway to PROFILE_STALE', () => {
    expect(mapGatewayToDisplay(false, 'ACTIVE', 5)).toBe('PROFILE_STALE')
  })

  it('maps cloud profile unavailable to CLOUD_PROFILE_UNAVAILABLE', () => {
    expect(mapGatewayToDisplay(false, 'CLOUD_PROFILE_UNAVAILABLE', 5)).toBe('CLOUD_PROFILE_UNAVAILABLE')
  })

  it('maps revoked binding to DEGRADED', () => {
    expect(mapGatewayToDisplay(true, 'REVOKED', 5)).toBe('DEGRADED')
  })
})

describe('mapOTAStatusToDisplay', () => {
  it('maps INSTALLED to PENDING when source is missing (API_CONTRACT_GAP)', () => {
    expect(mapOTAStatusToDisplay('INSTALLED')).toBe('PENDING')
  })

  it('maps INSTALLED to PENDING when source is not GATEWAY_REPORTED', () => {
    expect(mapOTAStatusToDisplay('INSTALLED', 'CLOUD_DERIVED')).toBe('PENDING')
  })

  it('maps INSTALLED to PENDING when installed flag is false', () => {
    expect(mapOTAStatusToDisplay('INSTALLED', 'GATEWAY_REPORTED', false)).toBe('PENDING')
  })

  it('maps INSTALLED to HEALTHY only with GATEWAY_REPORTED source and verified install', () => {
    expect(mapOTAStatusToDisplay('INSTALLED', 'GATEWAY_REPORTED', true)).toBe('HEALTHY')
  })

  it('maps DENIED to DEGRADED', () => {
    expect(mapOTAStatusToDisplay('DENIED')).toBe('DEGRADED')
  })

  it('maps SIMULATOR_UNAVAILABLE to DEGRADED', () => {
    expect(mapOTAStatusToDisplay('SIMULATOR_UNAVAILABLE')).toBe('DEGRADED')
  })
})

describe('mapDKDecisionToDisplay', () => {
  it('maps ALLOW to UNKNOWN when source is missing (API_CONTRACT_GAP)', () => {
    expect(mapDKDecisionToDisplay('ALLOW')).toBe('UNKNOWN')
  })

  it('maps ALLOW to UNKNOWN when source is not GATEWAY_REPORTED', () => {
    expect(mapDKDecisionToDisplay('ALLOW', 'CLOUD_DERIVED')).toBe('UNKNOWN')
  })

  it('maps ALLOW to HEALTHY only with GATEWAY_REPORTED source', () => {
    expect(mapDKDecisionToDisplay('ALLOW', 'GATEWAY_REPORTED')).toBe('HEALTHY')
  })

  it('maps REVOKED to DEGRADED', () => {
    expect(mapDKDecisionToDisplay('REVOKED')).toBe('DEGRADED')
  })

  it('maps EXPIRED to UNAVAILABLE', () => {
    expect(mapDKDecisionToDisplay('EXPIRED')).toBe('UNAVAILABLE')
  })

  it('maps DENY to DEGRADED', () => {
    expect(mapDKDecisionToDisplay('DENY')).toBe('DEGRADED')
  })
})

describe('mapV2XStatusToDisplay', () => {
  it('maps CONFIRMED to PENDING when source is missing (API_CONTRACT_GAP)', () => {
    expect(mapV2XStatusToDisplay('CONFIRMED')).toBe('PENDING')
  })

  it('maps CONFIRMED to PENDING when source is not GATEWAY_REPORTED', () => {
    expect(mapV2XStatusToDisplay('CONFIRMED', 'CLOUD_DERIVED')).toBe('PENDING')
  })

  it('maps CONFIRMED to HEALTHY only with GATEWAY_REPORTED source', () => {
    expect(mapV2XStatusToDisplay('CONFIRMED', 'GATEWAY_REPORTED')).toBe('HEALTHY')
  })

  it('maps CANDIDATE to DEGRADED (below threshold not CONFIRMED)', () => {
    expect(mapV2XStatusToDisplay('CANDIDATE')).toBe('DEGRADED')
  })
})

describe('mapAPIErrorToDisplay', () => {
  it('maps network error to UNAVAILABLE', () => {
    expect(mapAPIErrorToDisplay(new Error('Network Error'))).toBe('UNAVAILABLE')
  })

  it('maps timeout error to UNAVAILABLE', () => {
    expect(mapAPIErrorToDisplay(new Error('Request Timeout'))).toBe('UNAVAILABLE')
  })

  it('maps 500 error to UNAVAILABLE', () => {
    expect(mapAPIErrorToDisplay(new Error('Internal Server Error 500'))).toBe('UNAVAILABLE')
  })

  it('maps other errors to DEGRADED', () => {
    expect(mapAPIErrorToDisplay(new Error('Something else'))).toBe('DEGRADED')
  })
})
