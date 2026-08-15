import { describe, it, expect } from 'vitest'
import {
  operationOutcomePresentation,
  reasonCodePresentation,
  evidenceStatePresentation,
  capabilityAvailabilityPresentation,
  semanticMetaFrom,
  unknownSemanticLabel,
  EFFECTIVE_AUTHORITY_R2_ONLY,
} from './semantic'

describe('SEMANTIC-CONTROL-R1: operationOutcomePresentation', () => {
  it('maps canonical RECEIVED to PENDING', () => {
    expect(operationOutcomePresentation('RECEIVED').label).toBe('已接收')
    expect(operationOutcomePresentation('RECEIVED').display).toBe('PENDING')
  })
  it('maps COMPLETED as terminal HEALTHY', () => {
    const p = operationOutcomePresentation('COMPLETED')
    expect(p.terminal).toBe(true)
    expect(p.display).toBe('HEALTHY')
  })
  it('maps FAILED as terminal FAILED', () => {
    expect(operationOutcomePresentation('FAILED').terminal).toBe(true)
  })
  it('F1-11: unknown status -> UNKNOWN, never NORMAL', () => {
    expect(operationOutcomePresentation('MYSTERY_STATE').display).toBe('UNKNOWN')
    expect(operationOutcomePresentation(null).display).toBe('UNKNOWN')
    expect(operationOutcomePresentation(undefined).display).toBe('UNKNOWN')
  })
  it('does not invent transition semantics (outcome only)', () => {
    expect(operationOutcomePresentation('SETTLED').label).toBe('已结算')
  })
})

describe('SEMANTIC-CONTROL-R1: reasonCodePresentation', () => {
  it('maps known code to label', () => {
    expect(reasonCodePresentation('CONTROL_FORKED').label).toBe('控制分叉')
    expect(reasonCodePresentation('CONTROL_FORKED').known).toBe(true)
  })
  it('F1-11: unknown code -> UNKNOWN_REASON(<code>) and known=false', () => {
    const p = reasonCodePresentation('NEW_CODE_XYZ')
    expect(p.known).toBe(false)
    expect(p.label).toBe('UNKNOWN_REASON(NEW_CODE_XYZ)')
  })
  it('null/empty code -> UNKNOWN_REASON(UNKNOWN)', () => {
    expect(reasonCodePresentation(null).known).toBe(false)
    expect(reasonCodePresentation('').known).toBe(false)
  })
})

describe('SEMANTIC-CONTROL-R1: evidenceStatePresentation', () => {
  it('F1-14: tx-only (TX_SUBMITTED) is PENDING_ANCHOR, never ANCHORED', () => {
    expect(evidenceStatePresentation('TX_SUBMITTED').display).toBe('PENDING_RECEIPT')
  })
  it('ANCHORED without confirmed block stays PENDING_RECEIPT', () => {
    expect(evidenceStatePresentation('ANCHORED').display).toBe('PENDING_RECEIPT')
  })
  it('ANCHORED with backend confirmation -> ANCHORED', () => {
    expect(evidenceStatePresentation('ANCHORED', true).display).toBe('ANCHORED')
  })
  it('SETTLED_TRUSTED -> SETTLED', () => {
    expect(evidenceStatePresentation('SETTLED_TRUSTED').label).toBe('已结算')
  })
  it('unknown -> UNKNOWN', () => {
    expect(evidenceStatePresentation('WEIRD').display).toBe('UNKNOWN')
  })
})

describe('SEMANTIC-CONTROL-R1: capabilityAvailabilityPresentation', () => {
  it('maps ACTIVE -> AVAILABLE, REVOKED -> REVOKED', () => {
    expect(capabilityAvailabilityPresentation('ACTIVE').state).toBe('AVAILABLE')
    expect(capabilityAvailabilityPresentation('REVOKED').state).toBe('REVOKED')
  })
  it('missing -> UNKNOWN (not AVAILABLE)', () => {
    expect(capabilityAvailabilityPresentation(null).state).toBe('UNKNOWN')
  })
})

describe('SEMANTIC-CONTROL-R1: semanticMetaFrom', () => {
  it('preserves backend metadata', () => {
    const m = semanticMetaFrom({ authority: 'AUTHORITATIVE', freshness: 'CURRENT', availability: 'AVAILABLE', source: 'vehicles' })
    expect(m.authority).toBe('AUTHORITATIVE')
    expect(m.freshness).toBe('CURRENT')
    expect(m.source).toBe('vehicles')
  })
  it('missing metadata -> UNKNOWN, never ACTIVE/NORMAL', () => {
    const m = semanticMetaFrom(null)
    expect(m.authority).toBe('UNKNOWN')
    expect(m.freshness).toBe('UNKNOWN')
    expect(m.availability).toBe('UNKNOWN')
  })
  it('unrecognized authority string -> UNKNOWN', () => {
    expect(semanticMetaFrom({ authority: 'TRUSTED' }).authority).toBe('UNKNOWN')
  })
})

describe('SEMANTIC-CONTROL-R1: unknownSemanticLabel + R2 boundary', () => {
  it('no metadata -> 未知', () => {
    expect(unknownSemanticLabel(null)).toBe('未知')
  })
  it('R2-only EffectiveAuthority is UNKNOWN before KERI-Besu', () => {
    expect(EFFECTIVE_AUTHORITY_R2_ONLY).toBe('UNKNOWN')
  })
})