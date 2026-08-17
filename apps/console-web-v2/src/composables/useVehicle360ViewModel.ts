import { onMounted, onUnmounted, ref, watch, type Ref } from 'vue'
import { cpdlClient, type V2ApiClient } from '@/api/client'
import { loadVehicle360ViewModel, type VehicleErrorKind } from '@/services/vehicle'
import { createUnknownVehicle360ViewModel, type Vehicle360ViewModel } from '@/view-models/vehicle360'
import { createVehicleQaFixture } from '@/dev/vehicle-fixtures'

export function useVehicle360ViewModel(vehicleId: Ref<string>, client: Pick<V2ApiClient, 'get'> = cpdlClient) {
  const viewModel = ref<Vehicle360ViewModel>(createUnknownVehicle360ViewModel(vehicleId.value, 'LOADING'))
  const isLoading = ref(true)
  const error = ref<VehicleErrorKind | null>(null)
  let controller: AbortController | null = null

  async function reload() {
    controller?.abort()
    controller = new AbortController()
    isLoading.value = true
    error.value = null
    try {
      if (import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' && vehicleId.value === 'veh-m2-bound') {
        viewModel.value = createVehicleQaFixture().vehicle360
        isLoading.value = false
        return
      }
      const result = await loadVehicle360ViewModel(vehicleId.value, client, controller.signal)
      viewModel.value = result.model
      error.value = result.error
    } catch (cause) {
      if ((cause as DOMException).name !== 'AbortError') error.value = 'ERROR'
    } finally {
      if (!controller.signal.aborted) isLoading.value = false
    }
  }

  onMounted(reload)
  watch(vehicleId, reload)
  onUnmounted(() => controller?.abort())

  return { viewModel, isLoading, error, reload }
}
