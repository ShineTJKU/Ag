import { ApiError, apiClient, cpdlClient, type V2ApiClient } from '@/api/client'
import { getOperationBundle, getOperationIndex } from '@/api/operation'
import { buildOperationDetailViewModel, buildOperationsViewModel, createUnknownOperationDetailViewModel, createUnknownOperationsViewModel, type OperationDetailViewModel, type OperationsViewModel } from '@/view-models/operations'

export type OperationErrorKind = 'UNAVAILABLE' | 'PERMISSION_DENIED' | 'NOT_FOUND' | 'ERROR'

export function classifyOperationError(error: unknown): OperationErrorKind {
  if (error instanceof ApiError) {
    if (error.status === 401 || error.status === 403) return 'PERMISSION_DENIED'
    if (error.status === 404) return 'NOT_FOUND'
    if (error.status >= 500 || error.status === 0) return 'UNAVAILABLE'
  }
  if (error instanceof DOMException && error.name === 'AbortError') return 'ERROR'
  if (error instanceof TypeError || error instanceof SyntaxError || (error instanceof Error && /fetch|network|failed to fetch/i.test(error.message))) return 'UNAVAILABLE'
  return 'ERROR'
}

export async function loadOperationsViewModel(client: Pick<V2ApiClient, 'get'> = cpdlClient, signal?: AbortSignal): Promise<OperationsViewModel> {
  try {
    return buildOperationsViewModel(await getOperationIndex(client, signal))
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    return createUnknownOperationsViewModel(classifyOperationError(error) === 'ERROR' ? 'ERROR' : 'UNAVAILABLE')
  }
}

export async function loadOperationDetailViewModel(operationId: string, client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<{ model: OperationDetailViewModel; error: OperationErrorKind | null }> {
  try {
    const bundle = await getOperationBundle(operationId, client, signal)
    return { model: buildOperationDetailViewModel(bundle), error: null }
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    const kind = classifyOperationError(error)
    return { model: createUnknownOperationDetailViewModel(operationId, kind === 'NOT_FOUND' ? 'NOT_FOUND' : kind === 'PERMISSION_DENIED' ? 'UNAVAILABLE' : kind), error: kind }
  }
}
