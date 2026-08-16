import { onMounted, onUnmounted, ref } from 'vue'
import { apiClient, type V2ApiClient } from '@/api/client'
import { createMonitoringQaFixture } from '@/dev/monitoring-fixtures'
import { loadMonitoringViewModel } from '@/services/monitoring'
import { createUnknownMonitoringViewModel, type MonitoringViewModel } from '@/view-models/monitoring'

function useFixture() { return import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' }
export function useMonitoringViewModel(client: Pick<V2ApiClient, 'get'> = apiClient) {
  const viewModel = ref<MonitoringViewModel>(createUnknownMonitoringViewModel('LOADING'))
  const isLoading = ref(true)
  const error = ref<string | null>(null)
  let controller: AbortController | null = null
  async function reload() { controller?.abort(); controller = new AbortController(); isLoading.value = true; error.value = null; try { if (useFixture()) { viewModel.value = createMonitoringQaFixture(); return } viewModel.value = await loadMonitoringViewModel(client, controller.signal); if (viewModel.value.sourceState === 'ERROR') error.value = 'Unable to load monitoring snapshot' } catch (cause) { if ((cause as DOMException).name !== 'AbortError') error.value = 'Unable to load monitoring snapshot' } finally { if (!controller.signal.aborted) isLoading.value = false } }
  onMounted(reload); onUnmounted(() => controller?.abort()); return { viewModel, isLoading, error, reload }
}
