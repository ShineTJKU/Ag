import { describe, expect, it } from 'vitest'
import { routeRecords } from './index'

describe('Console V2 route map', () => {
  it('exposes the M0 product routes, Vehicle360, and a 404 route', () => {
    const paths = routeRecords.map((route) => route.path)

    expect(paths).toEqual(['/','/overview','/vehicles','/vehicles/:vehicleId','/tasks','/tasks/:operationId','/monitoring','/security','/evidence','/chain','/:pathMatch(.*)*'])
    expect(routeRecords.find((route) => route.name === 'not-found')?.component).toBeDefined()
  })

  it('uses the canonical vehicle_id route parameter', () => {
    expect(routeRecords.find((route) => route.name === 'vehicle360')?.path).toBe('/vehicles/:vehicleId')
  })

  it('redirects the root to overview', () => {
    expect(routeRecords[0]).toMatchObject({ path: '/', redirect: '/overview' })
  })
})
