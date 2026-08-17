import { ApiError, apiClient, type V2ApiClient } from '@/api/client'
import { getChainSnapshot } from '@/api/chain'
import { buildChainViewModel, createUnknownChainViewModel, type ChainViewModel } from '@/view-models/chain'

export type ChainErrorKind = 'UNAVAILABLE' | 'PERMISSION_DENIED' | 'ERROR'
export function classifyChainError(error: unknown): ChainErrorKind { if (error instanceof ApiError) { if (error.status === 401 || error.status === 403) return 'PERMISSION_DENIED'; if (error.status >= 500 || error.status === 0) return 'UNAVAILABLE' } if (error instanceof TypeError || error instanceof SyntaxError || (error instanceof Error && /fetch|network|failed to fetch/i.test(error.message))) return 'UNAVAILABLE'; return 'ERROR' }
export async function loadChainViewModel(client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<ChainViewModel> { try { return buildChainViewModel(await getChainSnapshot(client, signal)) } catch (error) { if (error instanceof DOMException && error.name === 'AbortError') throw error; return createUnknownChainViewModel(classifyChainError(error) === 'ERROR' ? 'ERROR' : 'UNAVAILABLE') } }
