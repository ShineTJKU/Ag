import { onMounted, ref } from 'vue'
import { createUnknownOverviewViewModel, loadOverviewViewModel, type OverviewViewModel } from '@/view-models/overview'

export function useOverviewViewModel() {
  const viewModel = ref<OverviewViewModel>(createUnknownOverviewViewModel())
  const isLoading = ref(true)
  const loadError = ref<string | null>(null)

  async function refresh() {
    isLoading.value = true
    loadError.value = null
    try {
      viewModel.value = await loadOverviewViewModel()
    } catch (error) {
      loadError.value = error instanceof Error ? error.message : 'Overview binding failed'
    } finally {
      isLoading.value = false
    }
  }

  onMounted(() => {
    void refresh()
  })

  return { viewModel, isLoading, loadError, refresh }
}
