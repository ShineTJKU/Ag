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
    path: '/dev/reports',
    name: 'Reports',
    component: () => import('@/views/reports/ReportsView.vue'),
    meta: { layout: 'dashboard', title: '开发测试报告', requiresAuth: true }
  },
  {
    path: '/dev/protocol',
    name: 'ApiCenter',
    component: () => import('@/views/api/ApiCenterView.vue'),
    meta: { layout: 'dashboard', title: '开发接口注册表', requiresAuth: true }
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
  {
    path: '/dev/diagnostics',
    name: 'Deployment',
    component: () => import('@/views/deployment/DeploymentView.vue'),
    meta: { layout: 'dashboard', title: '开发部署诊断', requiresAuth: true }
  },
  {
    path: '/reports',
    redirect: '/dev/reports'
  },
  {
    path: '/api-center',
    redirect: '/dev/protocol'
  },
  {
    path: '/deployment',
    redirect: '/dev/diagnostics'
  },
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
