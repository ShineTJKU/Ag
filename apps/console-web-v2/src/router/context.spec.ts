import { describe, expect, it } from 'vitest'
import { contextRoute, fixtureQuery } from './context'

describe('cross-page route context', () => {
  it('preserves development fixture context for linked product surfaces', () => {
    expect(contextRoute('/vehicles/veh-1', {}, '?fixture=1', true)).toEqual({ path: '/vehicles/veh-1', query: { fixture: '1' } })
    expect(contextRoute('/vehicles/veh-1', { tab: 'Evidence' }, '?fixture=1', true)).toEqual({ path: '/vehicles/veh-1', query: { fixture: '1', tab: 'Evidence' } })
  })

  it('never carries fixture context into production routes', () => {
    expect(fixtureQuery('?fixture=1', false)).toEqual({})
    expect(contextRoute('/evidence', {}, '?fixture=1', false)).toEqual({ path: '/evidence' })
  })
})
