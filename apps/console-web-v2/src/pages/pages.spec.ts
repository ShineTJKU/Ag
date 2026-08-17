import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ChainNetworkPage from './ChainNetworkPage.vue'
import EvidencePage from './EvidencePage.vue'
import MonitoringPage from './MonitoringPage.vue'
import NotFoundPage from './NotFoundPage.vue'
import OverviewPage from './OverviewPage.vue'
import SecurityOperationsPage from './SecurityOperationsPage.vue'
import TasksPage from './TasksPage.vue'
import VehiclesPage from './VehiclesPage.vue'

const pages = [
  ['Overview', OverviewPage],
  ['Vehicles', VehiclesPage],
  ['Tasks', TasksPage],
  ['Monitoring', MonitoringPage],
  ['Security', SecurityOperationsPage],
  ['Evidence', EvidencePage],
  ['Chain', ChainNetworkPage],
  ['Not found', NotFoundPage]
] as const

describe('Console V2 page surfaces', () => {
  it.each(pages)('mounts the %s page without a data dependency', (_, Page) => {
    const wrapper = mount(Page, { global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } } })

    expect(wrapper.find('.page-shell').exists()).toBe(true)
    expect(wrapper.text()).toMatch(/UNKNOWN|NOT AVAILABLE|NOT_AVAILABLE|LOADING|UNAVAILABLE|DESIGN STRUCTURE ONLY|404/)
  })
})
