import { onMounted, onUnmounted, ref } from 'vue'
import { cpdlClient, type V2ApiClient } from '@/api/client'
import { createOperationQaFixture } from '@/dev/operation-fixtures'
import { loadOperationsViewModel } from '@/services/operation'
import { createUnknownOperationsViewModel, type OperationsViewModel } from '@/view-models/operations'

function useFixture() { return import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' }

export function useOperationsViewModel(client: Pick<V2ApiClient, 'get'> = cpdlClient) {
  const viewModel = ref<OperationsViewModel>(createUnknownOperationsViewModel('LOADING'))
  const isLoading = ref(true)
  const error = ref<string | null>(null)
  let controller: AbortController | null = null

  async function reload() {
    controller?.abort()
    controller = new AbortController()
    isLoading.value = true
    error.value = null
    try {
      if (useFixture()) {
        viewModel.value = createOperationQaFixture().operations
        return
      }
      viewModel.value = await loadOperationsViewModel(client, controller.signal)
      if (viewModel.value.sourceState === 'ERROR') error.value = 'Unable to load operation records'
    } catch (cause) {
      if ((cause as DOMException).name !== 'AbortError') error.value = 'Unable to load operation records'
    } finally {
      if (!controller.signal.aborted) isLoading.value = false
    }
  }

  onMounted(reload)
  onUnmounted(() => controller?.abort())
  return { viewModel, isLoading, error, reload }
}
