import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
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
  { path: '/overview', name: 'overview', component: OverviewPage, meta: { title: 'Overview', description: 'Platform situation at a glance' } },
  { path: '/vehicles', name: 'vehicles', component: VehiclesPage, meta: { title: 'Vehicles', description: 'Fleet state, binding, and availability' } },
  { path: '/vehicles/:vehicleId', name: 'vehicle360', component: Vehicle360Page, meta: { title: 'Vehicle360', description: 'Identity, authority, operations, evidence, and activity' } },
  { path: '/tasks', name: 'tasks', component: TasksPage, meta: { title: 'Tasks', description: 'Business operations in motion' } },
  { path: '/tasks/:operationId', name: 'operation360', component: OperationDetailPage, meta: { title: 'Operation360', description: 'Canonical operation lifecycle and responsibility chain' } },
  { path: '/monitoring', name: 'monitoring', component: MonitoringPage, meta: { title: 'Monitoring', description: 'Live observability across the ecosystem' } },
  { path: '/security', name: 'security', component: SecurityOperationsPage, meta: { title: 'Security Operations', description: 'Incidents that need action' } },
  { path: '/evidence', name: 'evidence', component: EvidencePage, meta: { title: 'Evidence', description: 'Proof, integrity, and chain of custody' } },
  { path: '/chain', name: 'chain', component: ChainNetworkPage, meta: { title: 'Chain / Network', description: 'Trusted infrastructure state' } },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundPage, meta: { title: 'Not found', description: 'This route is not part of Console V2' } }
]

const router = createRouter({
  history: createWebHistory(),
  routes: routeRecords,
  scrollBehavior: () => ({ top: 0 })
})

export default router
