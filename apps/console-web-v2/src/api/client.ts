export interface ApiClientOptions {
  baseUrl?: string
  fetcher?: typeof fetch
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

  async get<T>(path: string, init: RequestInit = {}): Promise<T> {
    return this.request<T>(path, { ...init, method: 'GET' })
  }

  async request<T>(path: string, init: RequestInit = {}): Promise<T> {
    const accessToken = readAccessToken()
    const response = await this.fetcher(`${this.baseUrl}${path}`, {
      ...init,
      credentials: 'include',
      headers: {
        Accept: 'application/json',
        ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        ...init.headers
      }
    })

    if (!response.ok) {
      throw new ApiError(`Backend request failed with HTTP ${response.status}`, response.status)
    }

    return response.json() as Promise<T>
  }
}

function readAccessToken(): string | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage.getItem('aegisdrive_3d_token')
  } catch {
    return null
  }
}

export const apiClient = new V2ApiClient()

// CPDL is registered at the Cloud API root (`/console/*`), outside the
// versioned `/api` groups. Keep that boundary explicit instead of silently
// rewriting a product endpoint to a different namespace.
export const cpdlClient = new V2ApiClient({ baseUrl: '' })
