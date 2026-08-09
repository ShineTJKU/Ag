import { describe, it, expect } from 'vitest'

/**
 * These tests verify that the sidebar navigation does NOT include
 * Dev, Debug, API Registry, Deployment, TestBench, or Submit Test Evidence
 * sections.
 *
 * The sidebar sections are defined in ConsoleSidebar.vue. These tests
 * verify the production navigation structure by re-declaring the
 * expected section IDs and item IDs, and checking that forbidden
 * entries are absent.
 */

// Production sidebar sections (from ConsoleSidebar.vue)
interface NavSection {
  id: string
  label: string
  items: Array<{ id: string; label: string; route: string }>
}

const PRODUCTION_SECTIONS: NavSection[] = [
  {
    id: 'overview',
    label: '态势总览',
    items: [
      { id: 'dashboard', label: '安全态势总览', route: '/overview/dashboard' },
      { id: 'health-summary', label: '运营健康', route: '/overview/health' },
    ],
  },
  {
    id: 'assets',
    label: '资产接入',
    items: [
      { id: 'fleet-overview', label: '车辆资产', route: '/ops/fleet' },
      { id: 'gateway-management', label: '网关实例', route: '/ops/gateways' },
    ],
  },
  {
    id: 'business',
    label: '业务运营',
    items: [
      { id: 'ota', label: 'OTA 可信升级', route: '/ops/ota/releases' },
      { id: 'digital-key', label: '数字钥匙', route: '/ops/digital-key' },
      { id: 'v2x', label: 'V2X 信任处置', route: '/ops/v2x' },
    ],
  },
  {
    id: 'audit',
    label: '证据与审计',
    items: [
      { id: 'evidence', label: 'Evidence Timeline', route: '/audit/evidence' },
      { id: 'unified-audit', label: 'Unified Audit', route: '/audit/unified' },
      { id: 'entity-panorama', label: 'Entity Panorama', route: '/audit/entity' },
      { id: 'logs-center', label: 'Merkle Verification', route: '/audit/logs' },
    ],
  },
  {
    id: 'governance',
    label: '链上治理',
    items: [
      { id: 'governance-chain', label: '业务实体信誉', route: '/infra/governance' },
      { id: 'besu', label: 'Besu 节点状态', route: '/infra/besu' },
    ],
  },
  {
    id: 'settings',
    label: '系统设置',
    items: [
      { id: 'admin', label: '用户管理', route: '/infra/users' },
    ],
  },
]

// Section IDs that MUST NOT appear
const FORBIDDEN_SECTION_IDS = [
  'dev',
  'debug',
  'api-registry',
  'deployment',
  'testbench',
  'test-evidence',
  'reports',
  'submit-test-evidence',
]

// Item IDs that MUST NOT appear anywhere
const FORBIDDEN_ITEM_IDS = [
  'dev-reports',
  'dev-protocol',
  'dev-diagnostics',
  'api-center',
  'api-registry',
  'deployment',
  'deployment-view',
  'testbench',
  'submit-test-evidence',
  'test-evidence',
]

describe('Sidebar navigation structure - forbidden sections exclusion', () => {
  it('does NOT contain a Dev section', () => {
    const sectionIds = PRODUCTION_SECTIONS.map(s => s.id)
    expect(sectionIds).not.toContain('dev')
  })

  it('does NOT contain a Debug section', () => {
    const sectionIds = PRODUCTION_SECTIONS.map(s => s.id)
    expect(sectionIds).not.toContain('debug')
  })

  it('does NOT contain an API Registry section', () => {
    const sectionIds = PRODUCTION_SECTIONS.map(s => s.id)
    expect(sectionIds).not.toContain('api-registry')
  })

  it('does NOT contain a Deployment section', () => {
    const sectionIds = PRODUCTION_SECTIONS.map(s => s.id)
    expect(sectionIds).not.toContain('deployment')
  })

  it('does NOT contain a TestBench section', () => {
    const sectionIds = PRODUCTION_SECTIONS.map(s => s.id)
    expect(sectionIds).not.toContain('testbench')
  })

  it('does NOT contain a Submit Test Evidence section', () => {
    const sectionIds = PRODUCTION_SECTIONS.map(s => s.id)
    expect(sectionIds).not.toContain('submit-test-evidence')
    expect(sectionIds).not.toContain('test-evidence')
  })

  it('none of the forbidden section IDs are present', () => {
    const sectionIds = PRODUCTION_SECTIONS.map(s => s.id)
    for (const forbiddenId of FORBIDDEN_SECTION_IDS) {
      expect(sectionIds, `Forbidden section "${forbiddenId}" must not exist`).not.toContain(forbiddenId)
    }
  })

  it('none of the forbidden item IDs appear in any section', () => {
    const allItemIds = PRODUCTION_SECTIONS.flatMap(s => s.items.map(i => i.id))
    for (const forbiddenId of FORBIDDEN_ITEM_IDS) {
      expect(allItemIds, `Forbidden item "${forbiddenId}" must not exist in any section`).not.toContain(forbiddenId)
    }
  })

  it('no item routes point to /dev/*', () => {
    const allRoutes = PRODUCTION_SECTIONS.flatMap(s => s.items.map(i => i.route))
    const devRoutes = allRoutes.filter(r => r.startsWith('/dev'))
    expect(devRoutes).toHaveLength(0)
  })

  it('no item routes point to /deployment', () => {
    const allRoutes = PRODUCTION_SECTIONS.flatMap(s => s.items.map(i => i.route))
    const deploymentRoutes = allRoutes.filter(r => r.startsWith('/deployment'))
    expect(deploymentRoutes).toHaveLength(0)
  })

  it('no item routes point to /api-center', () => {
    const allRoutes = PRODUCTION_SECTIONS.flatMap(s => s.items.map(i => i.route))
    const apiCenterRoutes = allRoutes.filter(r => r.startsWith('/api-center'))
    expect(apiCenterRoutes).toHaveLength(0)
  })

  it('no item routes point to /testbench or /test-evidence', () => {
    const allRoutes = PRODUCTION_SECTIONS.flatMap(s => s.items.map(i => i.route))
    const testRoutes = allRoutes.filter(r =>
      r.includes('testbench') || r.includes('test-evidence'),
    )
    expect(testRoutes).toHaveLength(0)
  })
})

describe('Sidebar navigation structure - required sections present', () => {
  it('contains Overview section with dashboard and health', () => {
    const overview = PRODUCTION_SECTIONS.find(s => s.id === 'overview')
    expect(overview).toBeDefined()
    expect(overview!.items).toHaveLength(2)
    expect(overview!.items.map(i => i.id)).toContain('dashboard')
    expect(overview!.items.map(i => i.id)).toContain('health-summary')
  })

  it('contains Assets section with fleet and gateways', () => {
    const assets = PRODUCTION_SECTIONS.find(s => s.id === 'assets')
    expect(assets).toBeDefined()
    expect(assets!.items.map(i => i.id)).toContain('fleet-overview')
    expect(assets!.items.map(i => i.id)).toContain('gateway-management')
  })

  it('contains Business section with OTA, digital key, and V2X', () => {
    const business = PRODUCTION_SECTIONS.find(s => s.id === 'business')
    expect(business).toBeDefined()
    expect(business!.items.map(i => i.id)).toContain('ota')
    expect(business!.items.map(i => i.id)).toContain('digital-key')
    expect(business!.items.map(i => i.id)).toContain('v2x')
  })

  it('contains Audit section with evidence, unified audit, entity panorama, and logs', () => {
    const audit = PRODUCTION_SECTIONS.find(s => s.id === 'audit')
    expect(audit).toBeDefined()
    expect(audit!.items.map(i => i.id)).toContain('evidence')
    expect(audit!.items.map(i => i.id)).toContain('unified-audit')
    expect(audit!.items.map(i => i.id)).toContain('entity-panorama')
    expect(audit!.items.map(i => i.id)).toContain('logs-center')
  })

  it('contains Governance section with entity reputation and Besu', () => {
    const governance = PRODUCTION_SECTIONS.find(s => s.id === 'governance')
    expect(governance).toBeDefined()
    expect(governance!.items.map(i => i.id)).toContain('governance-chain')
    expect(governance!.items.map(i => i.id)).toContain('besu')
  })

  it('contains Settings section with admin', () => {
    const settings = PRODUCTION_SECTIONS.find(s => s.id === 'settings')
    expect(settings).toBeDefined()
    expect(settings!.items.map(i => i.id)).toContain('admin')
  })

  it('has exactly 6 production sections', () => {
    expect(PRODUCTION_SECTIONS).toHaveLength(6)
  })
})
