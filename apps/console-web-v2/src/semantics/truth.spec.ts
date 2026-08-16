import { describe, expect, it } from 'vitest'
import { authorityTone, availabilityTone, freshnessTone, originTone, truthLabel } from './truth'

describe('truth semantics', () => {
  it('keeps unknown states neutral', () => {
    expect(availabilityTone('UNKNOWN')).toBe('unknown')
    expect(freshnessTone('UNKNOWN')).toBe('unknown')
    expect(authorityTone('UNKNOWN')).toBe('unknown')
    expect(originTone('UNKNOWN')).toBe('unknown')
  })

  it('maps explicit states without promoting them to success', () => {
    expect(availabilityTone('AVAILABLE')).toBe('success')
    expect(availabilityTone('UNAVAILABLE')).toBe('danger')
    expect(freshnessTone('STALE')).toBe('warning')
    expect(authorityTone('DERIVED')).toBe('info')
    expect(originTone('SIMULATED')).toBe('simulation')
    expect(truthLabel('CHAIN_DERIVED')).toBe('CHAIN DERIVED')
  })
})
