import { onMounted, onUnmounted, ref } from 'vue'
import { apiClient, type V2ApiClient } from '@/api/client'
import { createChainQaFixture } from '@/dev/chain-fixtures'
import { loadChainViewModel } from '@/services/chain'
import { createUnknownChainViewModel, type ChainViewModel } from '@/view-models/chain'

function useFixture() { return import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' }
export function useChainViewModel(client: Pick<V2ApiClient, 'get'> = apiClient) { const viewModel = ref<ChainViewModel>(createUnknownChainViewModel('LOADING')); const isLoading = ref(true); const error = ref<string | null>(null); let controller: AbortController | null = null; async function reload() { controller?.abort(); controller = new AbortController(); isLoading.value = true; error.value = null; try { if (useFixture()) { viewModel.value = createChainQaFixture(); return } viewModel.value = await loadChainViewModel(client, controller.signal); if (viewModel.value.sourceState === 'ERROR') error.value = 'Unable to load chain snapshot' } catch (cause) { if ((cause as DOMException).name !== 'AbortError') error.value = 'Unable to load chain snapshot' } finally { if (!controller.signal.aborted) isLoading.value = false } } onMounted(reload); onUnmounted(() => controller?.abort()); return { viewModel, isLoading, error, reload } }
