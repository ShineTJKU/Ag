import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import DataTableShell from './DataTableShell.vue'
import StatusBadge from './StatusBadge.vue'
import TruthStateBadge from './TruthStateBadge.vue'

describe('shared truth-aware components', () => {
  it('renders truth badges with explicit neutral state', () => {
    const wrapper = mount(TruthStateBadge, { props: { kind: 'availability', state: 'UNKNOWN' } })

    expect(wrapper.text()).toContain('UNKNOWN')
    expect(wrapper.find('.status-badge--unknown').exists()).toBe(true)
  })

  it('supports semantic status tone without hidden business defaults', () => {
    const wrapper = mount(StatusBadge, { props: { label: 'NOT AVAILABLE', tone: 'danger' } })

    expect(wrapper.classes()).toContain('status-badge--danger')
    expect(wrapper.text()).toContain('NOT AVAILABLE')
  })

  it('keeps empty tables explicit', () => {
    const wrapper = mount(DataTableShell, { props: { columns: ['ID', 'Status'], emptyTitle: 'No records' } })

    expect(wrapper.find('thead').text()).toContain('ID')
    expect(wrapper.text()).toContain('No records')
  })
})
