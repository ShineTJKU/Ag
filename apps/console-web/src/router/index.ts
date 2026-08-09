import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { ROUTE_CONFIG } from '@/config/app.config'
import { projectBranding } from '@/config/projectBranding.config'
import { hasRoutePermission } from '@/config/permission.config'
import { useAuthStore } from '@/stores/auth.store'
import { logger } from '@/utils/logger'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: ROUTE_CONFIG.defaultRedirect
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/LoginView.vue'),
    meta: { layout: 'blank', title: '登录' }
  },
  // ── New grouped routes ──────────────────────────────────
  {
    path: '/overview/dashboard',
    name: 'OverviewDashboard',
    component: () => import('@/views/dashboard/DashboardView.vue'),
    meta: { layout: 'console', title: projectBranding.consoleTitle, requiresAuth: true }
  },
  {
    path: '/overview/health',
    name: 'HealthSummary',
    component: () => import(/* webpackChunkName: "overview-health" */ '@/views/overview/HealthSummaryView.vue'),
    meta: { layout: 'console', title: '系统健康总览', requiresAuth: true }
  },
  {
    path: '/ops/fleet',
    name: 'OpsFleetOverview',
    component: () => import('@/views/fleet/FleetOverviewView.vue'),
    meta: { layout: 'console', title: '车队总览', requiresAuth: true }
  },
  {
    path: '/ops/fleet/:vin',
    name: 'OpsFleetDetail',
    component: () => import('@/views/fleet/FleetDetailView.vue'),
    meta: { layout: 'dashboard', title: '车辆详情', requiresAuth: true }
  },
  {
    path: '/ops/gateways',
    name: 'OpsGatewayManagement',
    component: () => import('@/views/gateway/GatewayManagementView.vue'),
    meta: { layout: 'dashboard', title: 'Gateway 管理', requiresAuth: true }
  },
  {
    path: '/ops/ota/releases',
    name: 'OpsOtaReleases',
    component: () => import('@/views/ota/OtaReleaseView.vue'),
    meta: { layout: 'dashboard', title: 'OTA 固件管理', requiresAuth: true }
  },
  {
    path: '/ops/ota/campaign/:campaignId',
    name: 'OpsOtaCampaign',
    component: () => import('@/views/ota/OtaCampaignView.vue'),
    meta: { layout: 'dashboard', title: 'OTA 活动详情', requiresAuth: true }
  },
  {
    path: '/ops/digital-key',
    name: 'OpsDigitalKey',
    component: () => import('@/views/digital-key/DigitalKeyView.vue'),
    meta: { layout: 'dashboard', title: '数字钥匙状态', requiresAuth: true }
  },
  {
    path: '/ops/v2x',
    name: 'OpsV2X',
    component: () => import('@/views/v2x/V2xView.vue'),
    meta: { layout: 'dashboard', title: 'V2X 候选池', requiresAuth: true }
  },
  {
    path: '/audit/evidence',
    name: 'AuditEvidence',
    component: () => import('@/views/evidence/EvidenceView.vue'),
    meta: { layout: 'dashboard', title: '证据链视图', requiresAuth: true }
  },
  {
    path: '/audit/logs',
    name: 'AuditLogs',
    component: () => import('@/views/logs/LogsCenterView.vue'),
    meta: { layout: 'dashboard', title: '日志与审计中心', requiresAuth: true }
  },
  {
    // :id 可选 —— 直接访问 /audit/entity 时显示实体搜索入口页，
    // 不再被路由判定为"页面不存在"。
    path: '/audit/entity/:id?',
    name: 'AuditEntityPanorama',
    component: () => import(/* webpackChunkName: "audit-entity" */ '@/views/audit/EntityPanoramaView.vue'),
    meta: { layout: 'dashboard', title: '实体全景', requiresAuth: true }
  },
  // 旧路径兼容：显式重定向到规范路径，避免外部书签失效
  {
    path: '/audit/entity',
    redirect: { name: 'AuditEntityPanorama' }
  },
  {
    path: '/audit/unified',
    name: 'AuditUnified',
    component: () => import(/* webpackChunkName: "audit-unified" */ '@/views/audit/UnifiedAuditView.vue'),
    meta: { layout: 'dashboard', title: '统一审计日志', requiresAuth: true }
  },
  {
    path: '/infra/besu',
    name: 'InfraBesuNetwork',
    component: () => import('@/views/besu/BesuNetworkConsole.vue'),
    meta: { layout: 'dashboard', title: 'Besu 四节点联盟链管理', requiresAuth: true }
  },
  {
    path: '/infra/governance',
    name: 'InfraGovernance',
    component: () => import('@/views/governance/GovernanceView.vue'),
    meta: { layout: 'dashboard', title: '链治理视图', requiresAuth: true }
  },
  {
    path: '/infra/users',
    name: 'InfraUserManagement',
    component: () => import('@/views/admin/UserManagementView.vue'),
    meta: { layout: 'dashboard', title: '用户管理', requiresAuth: true }
  },
  // ── Legacy routes (kept for backward compatibility) ─────
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/dashboard/DashboardView.vue'),
    meta: { layout: 'console', title: projectBranding.consoleTitle, requiresAuth: true }
  },
  {
    path: '/fleet',
    name: 'FleetOverview',
    component: () => import('@/views/fleet/FleetOverviewView.vue'),
    meta: { layout: 'console', title: '车队总览', requiresAuth: true }
  },
  {
    path: '/fleet/:vin',
    name: 'FleetDetail',
    component: () => import('@/views/fleet/FleetDetailView.vue'),
    meta: { layout: 'dashboard', title: '车辆详情', requiresAuth: true }
  },
  {
    path: '/gateways',
    name: 'GatewayManagement',
    component: () => import('@/views/gateway/GatewayManagementView.vue'),
    meta: { layout: 'dashboard', title: 'Gateway 管理', requiresAuth: true }
  },
  {
    path: '/ota/releases',
    name: 'OtaReleases',
    component: () => import('@/views/ota/OtaReleaseView.vue'),
    meta: { layout: 'dashboard', title: 'OTA 固件管理', requiresAuth: true }
  },
  {
    path: '/ota/:campaignId',
    name: 'OtaCampaign',
    component: () => import('@/views/ota/OtaCampaignView.vue'),
    meta: { layout: 'dashboard', title: 'OTA 活动详情', requiresAuth: true }
  },
  {
    path: '/admin/users',
    name: 'UserManagement',
    component: () => import('@/views/admin/UserManagementView.vue'),
    meta: { layout: 'dashboard', title: '用户管理', requiresAuth: true }
  },
  {
    path: '/blockchain',
    redirect: '/governance'
  },
  {
    path: '/besu',
    name: 'BesuNetwork',
    component: () => import('@/views/besu/BesuNetworkConsole.vue'),
    meta: { layout: 'dashboard', title: 'Besu 四节点联盟链管理', requiresAuth: true }
  },
  {
    path: '/governance',
    name: 'Governance',
    component: () => import('@/views/governance/GovernanceView.vue'),
    meta: { layout: 'dashboard', title: '链治理视图', requiresAuth: true }
  },
  {
    path: '/evidence',
    name: 'Evidence',
    component: () => import('@/views/evidence/EvidenceView.vue'),
    meta: { layout: 'dashboard', title: '证据链视图', requiresAuth: true }
  },
  {
    path: '/v2x',
    name: 'V2X',
    component: () => import('@/views/v2x/V2xView.vue'),
    meta: { layout: 'dashboard', title: 'V2X 候选池', requiresAuth: true }
  },
  {
    path: '/digital-key',
    name: 'DigitalKey',
    component: () => import('@/views/digital-key/DigitalKeyView.vue'),
    meta: { layout: 'dashboard', title: '数字钥匙状态', requiresAuth: true }
  },
  {
    path: '/logs',
    name: 'LogsCenter',
    component: () => import('@/views/logs/LogsCenterView.vue'),
    meta: { layout: 'dashboard', title: '日志与审计中心', requiresAuth: true }
  },
  {
    path: '/settings',
    redirect: '/admin/users'
  },
  // 验收部署 / 接口管理路由已移除（不属于运维控制台功能）
  // /reports, /api-center, /deployment, /dev/reports, /dev/protocol, /dev/diagnostics 不再可访问
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/NotFoundView.vue'),
    meta: { layout: 'blank', title: '404' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 })
})

// 全局前置守卫：登录校验 + 权限校验
router.beforeEach(async (to, from, next) => {
  const authStore = useAuthStore()
  // 设置标题
  document.title = `${to.meta.title || ''} - ${projectBranding.projectName}`

  // 不需要登录的页面
  if (!to.meta.requiresAuth) {
    next()
    return
  }

  // 未登录跳转登录页
  if (!authStore.isAuthenticated) {
    logger.info('Router', `Not authenticated, redirect to login`)
    next({ path: ROUTE_CONFIG.loginPath, query: { redirect: to.fullPath } })
    return
  }

  // 已登录但未加载用户信息（刷新页面场景）
  if (!authStore.user) {
    try {
      await authStore.fetchCurrentUser()
    } catch {
      next({ path: ROUTE_CONFIG.loginPath })
      return
    }
  }

  // 权限校验
  if (!hasRoutePermission(authStore.permissions, to.path)) {
    logger.warn('Router', `Permission denied for ${to.path}`)
    next({ path: ROUTE_CONFIG.dashboardPath })
    return
  }

  next()
})

export default router
