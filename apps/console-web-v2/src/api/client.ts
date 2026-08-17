import { emitAuthFailure } from '@/auth/events'

export interface ApiClientOptions {
  baseUrl?: string
  fetcher?: typeof fetch
}

export interface ApiRequestOptions {
  /** Do not attach the shared browser token (used by the public login call). */
  skipAuth?: boolean
  /** Do not emit the central 401/403 auth event for a deliberately handled call. */
  suppressAuthFailure?: boolean
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(message: string, status: number, code = 'API_ERROR') {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

export class V2ApiClient {
  private readonly baseUrl: string
  private readonly fetcher: typeof fetch

  constructor(options: ApiClientOptions = {}) {
    this.baseUrl = options.baseUrl ?? '/api'
    this.fetcher = options.fetcher ?? fetch.bind(globalThis)
  }

  async get<T>(path: string, init: RequestInit = {}, options: ApiRequestOptions = {}): Promise<T> {
    return this.request<T>(path, { ...init, method: 'GET' }, options)
  }

  async request<T>(path: string, init: RequestInit = {}, options: ApiRequestOptions = {}): Promise<T> {
    const accessToken = options.skipAuth ? null : readAccessToken()
    const response = await this.fetcher(`${this.baseUrl}${path}`, {
      ...init,
      credentials: 'include',
      headers: {
        Accept: 'application/json',
        ...(init.body ? { 'Content-Type': 'application/json' } : {}),
        ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        ...init.headers
      }
    })

    if (!response.ok) {
      if (!options.suppressAuthFailure && (response.status === 401 || response.status === 403)) {
        emitAuthFailure(response.status)
      }
      throw new ApiError(`Backend request failed with HTTP ${response.status}`, response.status, await readErrorCode(response))
    }

    return unwrapEnvelope<T>(await response.json())
  }
}

async function readErrorCode(response: Response): Promise<string> {
  try {
    const body = await response.clone().json() as { code?: unknown }
    return typeof body.code === 'string' ? body.code : 'API_ERROR'
  } catch {
    return 'API_ERROR'
  }
}

function unwrapEnvelope<T>(body: unknown): T {
  if (isRecord(body) && typeof body.success === 'boolean' && 'data' in body) {
    return body.data as T
  }
  return body as T
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

export const ACCESS_TOKEN_KEY = 'aegisdrive_3d_token'

export function readAccessToken(): string | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage.getItem(ACCESS_TOKEN_KEY)
  } catch {
    return null
  }
}

export function writeAccessToken(token: string): void {
  if (typeof localStorage !== 'undefined') localStorage.setItem(ACCESS_TOKEN_KEY, token)
}

export function clearAccessToken(): void {
  if (typeof localStorage !== 'undefined') localStorage.removeItem(ACCESS_TOKEN_KEY)
}


export const apiClient = new V2ApiClient()

// CPDL is registered at the Cloud API root (`/console/*`), outside the
// versioned `/api` groups. Keep that boundary explicit instead of silently
// rewriting a product endpoint to a different namespace.
export const cpdlClient = new V2ApiClient({ baseUrl: '' })
