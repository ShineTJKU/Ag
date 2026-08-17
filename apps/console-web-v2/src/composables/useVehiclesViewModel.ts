import { computed, onMounted, onUnmounted, ref } from 'vue'
import { cpdlClient, type V2ApiClient } from '@/api/client'
import { loadVehiclesViewModel } from '@/services/vehicle'
import { createUnknownVehiclesViewModel, defaultVehicleFilters, filterFleetVehicles, type VehicleFilters, type VehiclesViewModel } from '@/view-models/vehicles'
import { createVehicleQaFixture } from '@/dev/vehicle-fixtures'

export function useVehiclesViewModel(client: Pick<V2ApiClient, 'get'> = cpdlClient) {
  const viewModel = ref<VehiclesViewModel>(createUnknownVehiclesViewModel('LOADING'))
  const filters = ref<VehicleFilters>({ ...defaultVehicleFilters })
  const isLoading = ref(true)
  const error = ref<string | null>(null)
  let controller: AbortController | null = null

  const filteredItems = computed(() => filterFleetVehicles(viewModel.value.items, filters.value))

  async function reload() {
    controller?.abort()
    controller = new AbortController()
    isLoading.value = true
    error.value = null
    try {
      if (import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1') {
        viewModel.value = createVehicleQaFixture().vehicles
        isLoading.value = false
        return
      }
      viewModel.value = await loadVehiclesViewModel(client, controller.signal)
      if (viewModel.value.sourceState === 'ERROR') error.value = 'Unable to load vehicle records'
    } catch (cause) {
      if ((cause as DOMException).name !== 'AbortError') error.value = 'Unable to load vehicle records'
    } finally {
      if (!controller.signal.aborted) isLoading.value = false
    }
  }

  function resetFilters() { filters.value = { ...defaultVehicleFilters } }

  onMounted(reload)
  onUnmounted(() => controller?.abort())

  return { viewModel, filters, filteredItems, isLoading, error, reload, resetFilters }
}
