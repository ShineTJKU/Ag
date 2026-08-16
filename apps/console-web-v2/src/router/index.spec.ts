import { describe, expect, it } from 'vitest'
import { routeRecords } from './index'

describe('Console V2 route map', () => {
  it('exposes the seven M0 product routes and a 404 route', () => {
    const paths = routeRecords.map((route) => route.path)

    expect(paths).toEqual(['/','/overview','/vehicles','/tasks','/monitoring','/security','/evidence','/chain','/:pathMatch(.*)*'])
    expect(routeRecords.find((route) => route.name === 'not-found')?.component).toBeDefined()
  })

  it('redirects the root to overview', () => {
    expect(routeRecords[0]).toMatchObject({ path: '/', redirect: '/overview' })
  })
})
