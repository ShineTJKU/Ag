import { ApiError, apiClient, type V2ApiClient } from '@/api/client'
import { getEvidenceSnapshot } from '@/api/evidence'
import { buildEvidenceViewModel, createUnknownEvidenceViewModel, type EvidenceViewModel } from '@/view-models/evidence'

export type EvidenceErrorKind = 'UNAVAILABLE' | 'PERMISSION_DENIED' | 'ERROR'
export function classifyEvidenceError(error: unknown): EvidenceErrorKind { if (error instanceof ApiError) { if (error.status === 401 || error.status === 403) return 'PERMISSION_DENIED'; if (error.status >= 500 || error.status === 0) return 'UNAVAILABLE' } if (error instanceof TypeError || error instanceof SyntaxError || (error instanceof Error && /fetch|network|failed to fetch/i.test(error.message))) return 'UNAVAILABLE'; return 'ERROR' }
export async function loadEvidenceViewModel(client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<EvidenceViewModel> { try { return buildEvidenceViewModel(await getEvidenceSnapshot(client, signal)) } catch (error) { if (error instanceof DOMException && error.name === 'AbortError') throw error; return createUnknownEvidenceViewModel(classifyEvidenceError(error) === 'ERROR' ? 'ERROR' : 'UNAVAILABLE') } }
