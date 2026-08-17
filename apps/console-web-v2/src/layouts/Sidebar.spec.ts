import { createRouter, createMemoryHistory } from 'vue-router'
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import Sidebar from './Sidebar.vue'
import { routeRecords } from '@/router'

describe('Sidebar', () => {
  it('renders all primary destinations and active route state', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes: routeRecords })
    router.push('/vehicles')
    await router.isReady()
    const wrapper = mount(Sidebar, { props: { collapsed: false }, global: { plugins: [router] } })

    expect(wrapper.find('[aria-label="Vehicles"]').classes()).toContain('is-active')
    expect(wrapper.findAll('.sidebar__link')).toHaveLength(7)
  })

  it('emits a toggle action from the keyboard-accessible control', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes: routeRecords })
    const wrapper = mount(Sidebar, { props: { collapsed: true }, global: { plugins: [router] } })
    const toggle = wrapper.get('button[aria-label="Expand navigation"]')

    await toggle.trigger('click')
    expect(wrapper.emitted('toggle')).toHaveLength(1)
    expect(wrapper.find('.sidebar').classes()).toContain('is-collapsed')
  })
})
