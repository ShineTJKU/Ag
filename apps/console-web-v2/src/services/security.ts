import { ApiError, apiClient, type V2ApiClient } from '@/api/client'
import { getSecurityEvents } from '@/api/security'
import { buildSecurityViewModel, createUnknownSecurityViewModel, type SecurityViewModel } from '@/view-models/security'
export type SecurityErrorKind = 'UNAVAILABLE' | 'PERMISSION_DENIED' | 'ERROR'
export function classifySecurityError(error: unknown): SecurityErrorKind { if (error instanceof ApiError) { if (error.status === 401 || error.status === 403) return 'PERMISSION_DENIED'; if (error.status >= 500 || error.status === 0) return 'UNAVAILABLE' } if (error instanceof TypeError || error instanceof SyntaxError || (error instanceof Error && /fetch|network|failed to fetch/i.test(error.message))) return 'UNAVAILABLE'; return 'ERROR' }
export async function loadSecurityViewModel(client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<SecurityViewModel> { try { return buildSecurityViewModel(await getSecurityEvents(client, signal)) } catch (error) { if (error instanceof DOMException && error.name === 'AbortError') throw error; return createUnknownSecurityViewModel(classifySecurityError(error) === 'ERROR' ? 'ERROR' : 'UNAVAILABLE') } }
