import { onMounted, onUnmounted, ref } from 'vue'
import { apiClient, type V2ApiClient } from '@/api/client'
import { createEvidenceQaFixture } from '@/dev/evidence-fixtures'
import { loadEvidenceViewModel } from '@/services/evidence'
import { createUnknownEvidenceViewModel, type EvidenceViewModel } from '@/view-models/evidence'

function useFixture() { return import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' }
export function useEvidenceViewModel(client: Pick<V2ApiClient, 'get'> = apiClient) { const viewModel = ref<EvidenceViewModel>(createUnknownEvidenceViewModel('LOADING')); const isLoading = ref(true); const error = ref<string | null>(null); let controller: AbortController | null = null; async function reload() { controller?.abort(); controller = new AbortController(); isLoading.value = true; error.value = null; try { if (useFixture()) { viewModel.value = createEvidenceQaFixture(); return } viewModel.value = await loadEvidenceViewModel(client, controller.signal); if (viewModel.value.sourceState === 'ERROR') error.value = 'Unable to load evidence records' } catch (cause) { if ((cause as DOMException).name !== 'AbortError') error.value = 'Unable to load evidence records' } finally { if (!controller.signal.aborted) isLoading.value = false } } onMounted(reload); onUnmounted(() => controller?.abort()); return { viewModel, isLoading, error, reload } }
