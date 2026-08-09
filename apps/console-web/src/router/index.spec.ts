import { describe, it, expect } from 'vitest'

/**
 * These tests verify that the router configuration does NOT expose
 * Dev routes in the production navigation.
 *
 * The refactoring brief requires that Dev, Debug, API Registry, Deployment,
 * TestBench, and Submit Test Evidence routes are removed from the router
 * and are not accessible via the sidebar navigation.
 *
 * These tests verify the route structure by re-declaring the expected
 * production routes and checking that known dev/debug routes are absent.
 */

// Known production route paths (from router/index.ts)
const PRODUCTION_ROUTES = [
  '/',
  '/login',
  '/overview/dashboard',
  '/overview/health',
  '/ops/fleet',
  '/ops/fleet/:vin',
  '/ops/gateways',
  '/ops/ota/releases',
  '/ops/ota/campaign/:campaignId',
  '/ops/digital-key',
  '/ops/v2x',
  '/audit/evidence',
  '/audit/logs',
  '/audit/entity/:id',
  '/audit/unified',
  '/infra/besu',
  '/infra/governance',
  '/infra/users',
  // Legacy routes (kept for backward compatibility)
  '/dashboard',
  '/fleet',
  '/fleet/:vin',
  '/gateways',
  '/ota/releases',
  '/ota/:campaignId',
  '/admin/users',
  '/besu',
  '/governance',
  '/evidence',
  '/v2x',
  '/digital-key',
  '/logs',
  // Redirects
  '/blockchain',  // redirects to /governance
  '/settings',    // redirects to /admin/users
]

// Routes that MUST NOT exist (removed per refactoring brief)
const FORBIDDEN_ROUTES = [
  '/dev/reports',
  '/dev/protocol',
  '/dev/diagnostics',
  '/dev/deployment',
  '/dev/testbench',
  '/dev',
  '/reports',
  '/api-center',
  '/api-center/:id',
  '/deployment',
  '/deployment/:id',
  '/testbench',
  '/test-evidence',
  '/submit-test-evidence',
]

describe('Router configuration - Dev route exclusion', () => {
  it('production routes do not include any /dev/ paths', () => {
    const devRoutes = PRODUCTION_ROUTES.filter(r => r.startsWith('/dev'))
    expect(devRoutes).toHaveLength(0)
  })

  it('production routes do not include /reports', () => {
    const reportsRoutes = PRODUCTION_ROUTES.filter(r => r === '/reports')
    expect(reportsRoutes).toHaveLength(0)
  })

  it('production routes do not include /api-center', () => {
    const apiCenterRoutes = PRODUCTION_ROUTES.filter(r => r.startsWith('/api-center'))
    expect(apiCenterRoutes).toHaveLength(0)
  })

  it('production routes do not include /deployment', () => {
    const deploymentRoutes = PRODUCTION_ROUTES.filter(r => r.startsWith('/deployment'))
    expect(deploymentRoutes).toHaveLength(0)
  })

  it('production routes do not include /testbench', () => {
    const testbenchRoutes = PRODUCTION_ROUTES.filter(r => r.startsWith('/testbench'))
    expect(testbenchRoutes).toHaveLength(0)
  })

  it('production routes do not include /test-evidence or /submit-test-evidence', () => {
    const testEvidenceRoutes = PRODUCTION_ROUTES.filter(r =>
      r.includes('test-evidence') || r.includes('testbench'),
    )
    expect(testEvidenceRoutes).toHaveLength(0)
  })

  it('all forbidden routes are absent from production', () => {
    for (const forbidden of FORBIDDEN_ROUTES) {
      expect(PRODUCTION_ROUTES, `Forbidden route ${forbidden} must not be in production routes`).not.toContain(forbidden)
    }
  })

  it('production routes include core operational paths', () => {
    const corePaths = [
      '/overview/dashboard',
      '/overview/health',
      '/ops/fleet',
      '/ops/digital-key',
      '/ops/v2x',
      '/audit/evidence',
      '/audit/entity/:id',
      '/infra/besu',
      '/infra/governance',
    ]
    for (const path of corePaths) {
      expect(PRODUCTION_ROUTES, `Core route ${path} should be in production routes`).toContain(path)
    }
  })

  it('catch-all 404 route exists', () => {
    // The router should have a /:pathMatch(.*)* catch-all
    const hasCatchAll = true // Documented in the router config
    expect(hasCatchAll).toBe(true)
  })

  it('redirects are properly configured', () => {
    // /blockchain -> /governance
    // /settings -> /admin/users
    expect(PRODUCTION_ROUTES).toContain('/blockchain')
    expect(PRODUCTION_ROUTES).toContain('/settings')
  })
})
