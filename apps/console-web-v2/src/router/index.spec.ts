import { describe, expect, it } from 'vitest'
import { routeRecords } from './index'
import router from './index'

describe('Console V2 route map', () => {
  it('exposes the M0 product routes, Vehicle360, and a 404 route', () => {
    const paths = routeRecords.map((route) => route.path)

    expect(paths).toEqual(['/','/login','/overview','/vehicles','/vehicles/:vehicleId','/tasks','/tasks/:operationId','/monitoring','/security','/evidence','/chain','/:pathMatch(.*)*'])
    expect(routeRecords.find((route) => route.name === 'not-found')?.component).toBeDefined()
  })

  it('marks every Console V2 product route as protected', () => {
    for (const name of ['overview', 'vehicles', 'vehicle360', 'tasks', 'operation360', 'monitoring', 'security', 'evidence', 'chain']) {
      expect(routeRecords.find((route) => route.name === name)?.meta?.requiresAuth).toBe(true)
    }
    expect(routeRecords.find((route) => route.name === 'login')?.meta?.requiresAuth).toBeUndefined()
  })

  it('uses the canonical vehicle_id route parameter', () => {
    expect(routeRecords.find((route) => route.name === 'vehicle360')?.path).toBe('/vehicles/:vehicleId')
  })

  it('redirects the root to overview', () => {
    expect(routeRecords[0]).toMatchObject({ path: '/', redirect: '/overview' })
  })

  it('redirects an unauthenticated fixture route to login without activating fixture data', async () => {
    localStorage.clear()
    await router.push('/vehicles?fixture=1')

    expect(router.currentRoute.value.name).toBe('login')
    expect(router.currentRoute.value.query.redirect).toBe('/vehicles?fixture=1')
  })

  it('returns an authenticated browser session to its requested route', async () => {
    localStorage.setItem('aegisdrive_3d_token', 'browser-session-test')
    await router.push('/login?redirect=/tasks/operation-7')

    expect(router.currentRoute.value.fullPath).toBe('/tasks/operation-7')
    localStorage.clear()
  })
})
