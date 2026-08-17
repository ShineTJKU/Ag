import { mount } from '@vue/test-utils'
import WorldMapFallback from './WorldMapFallback.vue'
import { countries } from './geography'

describe('world map fallback', () => {
  it('renders the bundled boundaries and supports keyboard country selection', async () => {
    const wrapper = mount(WorldMapFallback, { props: { countries, selectedCountryId: null } })
    const firstCountry = wrapper.find('.world-map-fallback__country')
    expect(await wrapper.findAll('.world-map-fallback__country').length).toBeGreaterThan(150)
    await firstCountry.trigger('keydown.enter')
    expect(wrapper.emitted('countrySelected')?.[0]?.[0]).toEqual(countries[0])
  })
})
