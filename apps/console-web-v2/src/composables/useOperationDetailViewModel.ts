import { onMounted, onUnmounted, ref } from 'vue'
import { apiClient, type V2ApiClient } from '@/api/client'
import { fixtureBundle } from '@/dev/operation-fixtures'
import { loadOperationDetailViewModel, type OperationErrorKind } from '@/services/operation'
import { buildOperationDetailViewModel, createUnknownOperationDetailViewModel, type OperationDetailViewModel } from '@/view-models/operations'

function useFixture() { return import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' }

export function useOperationDetailViewModel(operationId: string, client: Pick<V2ApiClient, 'get'> = apiClient) {
  const viewModel = ref<OperationDetailViewModel>(createUnknownOperationDetailViewModel(operationId, 'ERROR'))
  const isLoading = ref(true)
  const error = ref<OperationErrorKind | null>(null)
  let controller: AbortController | null = null

  async function reload() {
    controller?.abort()
    controller = new AbortController()
    isLoading.value = true
    error.value = null
    try {
      if (useFixture()) {
        const bundle = fixtureBundle(operationId)
        if (bundle) viewModel.value = buildOperationDetailViewModel(bundle)
        else { viewModel.value = createUnknownOperationDetailViewModel(operationId, 'NOT_FOUND'); error.value = 'NOT_FOUND' }
        return
      }
      const result = await loadOperationDetailViewModel(operationId, client, controller.signal)
      viewModel.value = result.model
      error.value = result.error
    } catch (cause) {
      if ((cause as DOMException).name !== 'AbortError') error.value = 'ERROR'
    } finally {
      if (!controller.signal.aborted) isLoading.value = false
    }
  }

  onMounted(reload)
  onUnmounted(() => controller?.abort())
  return { viewModel, isLoading, error, reload }
}
