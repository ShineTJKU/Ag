import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import LoginPage from '@/pages/LoginPage.vue'
import { authSession } from '@/auth/session'
import { safeReturnPath } from '@/auth/redirect'
import OverviewPage from '@/pages/OverviewPage.vue'
import VehiclesPage from '@/pages/VehiclesPage.vue'
import Vehicle360Page from '@/pages/Vehicle360Page.vue'
import TasksPage from '@/pages/TasksPage.vue'
import OperationDetailPage from '@/pages/OperationDetailPage.vue'
import MonitoringPage from '@/pages/MonitoringPage.vue'
import SecurityOperationsPage from '@/pages/SecurityOperationsPage.vue'
import EvidencePage from '@/pages/EvidencePage.vue'
import ChainNetworkPage from '@/pages/ChainNetworkPage.vue'
import NotFoundPage from '@/pages/NotFoundPage.vue'

export const routeRecords: RouteRecordRaw[] = [
  { path: '/', redirect: '/overview' },
  { path: '/login', name: 'login', component: LoginPage, meta: { title: 'Sign in', description: 'Establish a Console V2 operator session' } },
  { path: '/overview', name: 'overview', component: OverviewPage, meta: { title: 'Overview', description: 'Platform situation at a glance', requiresAuth: true } },
  { path: '/vehicles', name: 'vehicles', component: VehiclesPage, meta: { title: 'Vehicles', description: 'Fleet state, binding, and availability', requiresAuth: true } },
  { path: '/vehicles/:vehicleId', name: 'vehicle360', component: Vehicle360Page, meta: { title: 'Vehicle360', description: 'Identity, authority, operations, evidence, and activity', requiresAuth: true } },
  { path: '/tasks', name: 'tasks', component: TasksPage, meta: { title: 'Tasks', description: 'Business operations in motion', requiresAuth: true } },
  { path: '/tasks/:operationId', name: 'operation360', component: OperationDetailPage, meta: { title: 'Operation360', description: 'Canonical operation lifecycle and responsibility chain', requiresAuth: true } },
  { path: '/monitoring', name: 'monitoring', component: MonitoringPage, meta: { title: 'Monitoring', description: 'Live observability across the ecosystem', requiresAuth: true } },
  { path: '/security', name: 'security', component: SecurityOperationsPage, meta: { title: 'Security Operations', description: 'Incidents that need action', requiresAuth: true } },
  { path: '/evidence', name: 'evidence', component: EvidencePage, meta: { title: 'Evidence', description: 'Proof, integrity, and chain of custody', requiresAuth: true } },
  { path: '/chain', name: 'chain', component: ChainNetworkPage, meta: { title: 'Chain / Network', description: 'Trusted infrastructure state', requiresAuth: true } },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundPage, meta: { title: 'Not found', description: 'This route is not part of Console V2' } }
]

const router = createRouter({
  history: createWebHistory(),
  routes: routeRecords,
  scrollBehavior: () => ({ top: 0 })
})

router.beforeEach((to) => {
  if (to.meta.requiresAuth && !authSession.hasToken()) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }

  if (to.name === 'login' && authSession.hasToken()) {
    return safeReturnPath(to.query.redirect)
  }

  authSession.clearPermissionDenied()
  return true
})

export default router
