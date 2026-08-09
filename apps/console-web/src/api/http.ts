/**
 * AegisDrive Cloud API v12.11 HTTP 客户端
 *
 * 基于 Axios 创建统一 HTTP 实例，提供：
 * - 请求拦截器：注入 JWT（Cookie + Bearer 双通道）
 * - 响应拦截器：统一解包 ApiResponse，错误处理
 * - 自定义 ApiError 错误类型
 * - 通用 request / requestWithRetry 方法
 */
import axios, { type AxiosInstance, type AxiosRequestConfig, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import type { ApiResponse } from '@/types/api/common'
import { API_CONFIG } from '@/config/app.config'
import { useApiErrorLogStore, type ApiErrorCategory } from '@/stores/apiErrorLog.store'
import { logger } from '@/utils/logger'

/**
 * 自定义 API 错误
 *
 * 由响应拦截器统一抛出，携带错误码、错误详情与请求追踪 ID，
 * 供上层业务（UI 提示、日志上报）使用。
 */
export class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
    public details?: Record<string, unknown>,
    public requestId?: string,
    public status?: number,
    public url?: string
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

/** 创建 Axios 实例 */
const http: AxiosInstance = axios.create({
  baseURL: API_CONFIG.baseURL,
  timeout: API_CONFIG.timeout,
  withCredentials: API_CONFIG.withCredentials
})

function captureRuntimeApiError(category: ApiErrorCategory, payload: {
  code: string
  message: string
  path?: string
  method?: string
  status?: number
  requestId?: string
}): void {
  try {
    useApiErrorLogStore().capture({
      category,
      code: payload.code,
      message: payload.message,
      path: payload.path || 'UNKNOWN_PATH',
      method: (payload.method || 'GET').toUpperCase(),
      status: payload.status,
      requestId: payload.requestId,
      page: window.location.pathname
    })
  } catch {
    // Ignore store bootstrap issues to avoid masking the original API error.
  }
}

// 请求拦截器：注入 JWT（Cookie + Bearer 双通道）
http.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  // 登录/登出接口严禁携带旧 token —— 否则后端可能因 Bearer 头校验失败而 401，
  // 进而触发响应拦截器跳回 /login，形成"永远登不进去"的死循环。
  // 典型场景：Docker 重建后 token 失效，用户在 /login 输正确密码也登不进。
  const url = config.url || ''
  const isAuthEndpoint = url.includes('/auth/login') || url.includes('/auth/logout')
  if (isAuthEndpoint) {
    if (config.headers) {
      delete config.headers.Authorization
    }
    return config
  }
  // 其他接口从 localStorage 读取 token，注入 Authorization Header（Cookie 自动携带）
  const token = localStorage.getItem('aegisdrive_3d_token')
  if (token && config.headers) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
}, (error) => Promise.reject(error))

// 响应拦截器：统一解包 ApiResponse，错误处理
http.interceptors.response.use((response: AxiosResponse<ApiResponse>) => {
  const apiResp = response.data
  const success = typeof apiResp?.success === 'boolean'
    ? apiResp.success
    : typeof apiResp?.ok === 'boolean'
      ? apiResp.ok
      : undefined
  if (typeof apiResp !== 'object' || apiResp === null || typeof success !== 'boolean') {
    captureRuntimeApiError('SCHEMA_MISMATCH', {
      code: 'SCHEMA_MISMATCH',
      message: '响应体不符合 ApiResponse 结构',
      path: response.config.url,
      method: response.config.method,
      status: response.status
    })
    return Promise.reject(new ApiError('SCHEMA_MISMATCH', '响应体不符合 ApiResponse 结构', undefined, undefined, response.status, response.config.url))
  }
  if (!success) {
    logger.error('API', apiResp.message, { code: apiResp.code, request_id: apiResp.request_id })
    captureRuntimeApiError(apiResp.code === 'STALE_DATA' ? 'STALE_DATA' : 'BUSINESS_ERROR', {
      code: apiResp.code,
      message: apiResp.message,
      path: response.config.url,
      method: response.config.method,
      status: response.status,
      requestId: apiResp.request_id
    })
    return Promise.reject(new ApiError(apiResp.code, apiResp.message, apiResp.details, apiResp.request_id))
  }
  return apiResp.data as any  // 解包 data 字段
}, (error) => {
  // 网络错误、超时、HTTP 状态码错误
  if (error.response) {
    const status = error.response.status
    const apiResp = error.response.data as ApiResponse
    const category: ApiErrorCategory =
      status === 502 || status === 503 || status === 504 ? 'PROXY_ERROR'
        : status >= 500 ? 'HTTP_5XX'
          : 'HTTP_4XX'
    captureRuntimeApiError(category, {
      code: apiResp?.code || `HTTP_${status}`,
      message: apiResp?.message || error.message,
      path: error.config?.url,
      method: error.config?.method,
      status,
      requestId: apiResp?.request_id
    })
    if (status === 401) {
      // 未认证，清除 token，跳转登录
      // 但豁免 /auth/login 本身 —— 否则用户输错密码（401）也会触发跳转，
      // 把刚输入的表单状态清掉，看起来像"登不进去"。
      const errUrl = error.config?.url || ''
      const isAuthEndpoint = errUrl.includes('/auth/login') || errUrl.includes('/auth/logout')
      if (!isAuthEndpoint) {
        localStorage.removeItem('aegisdrive_3d_token')
        // 用 replace 而不是 href，避免在历史栈留下死页
        if (window.location.pathname !== '/login') {
          window.location.replace('/login')
        }
      }
    }
    return Promise.reject(new ApiError(
      apiResp?.code || `HTTP_${status}`,
      apiResp?.message || error.message,
      apiResp?.details,
      apiResp?.request_id,
      status,
      error.config?.url
    ))
  }
  if (error.code === 'ERR_CANCELED') {
    captureRuntimeApiError('REQUEST_ABORTED', {
      code: 'REQUEST_ABORTED',
      message: '请求被取消',
      path: error.config?.url,
      method: error.config?.method
    })
    return Promise.reject(new ApiError('REQUEST_ABORTED', '请求被取消', undefined, undefined, undefined, error.config?.url))
  }
  if (error.code === 'ECONNABORTED') {
    captureRuntimeApiError('TIMEOUT', {
      code: 'TIMEOUT',
      message: '请求超时',
      path: error.config?.url,
      method: error.config?.method
    })
    return Promise.reject(new ApiError('TIMEOUT', '请求超时', undefined, undefined, undefined, error.config?.url))
  }
  captureRuntimeApiError('NETWORK_ERROR', {
    code: 'NETWORK_ERROR',
    message: error.message,
    path: error.config?.url,
    method: error.config?.method
  })
  return Promise.reject(new ApiError('NETWORK_ERROR', error.message, undefined, undefined, undefined, error.config?.url))
})

/**
 * 通用请求方法
 *
 * 响应已被拦截器解包，直接返回 ApiResponse.data 字段（即业务数据）。
 * @typeParam T - 业务数据类型
 * @param config - Axios 请求配置
 */
export async function request<T = unknown>(config: AxiosRequestConfig): Promise<T> {
  return http.request<unknown, T>(config)
}

/**
 * 带重试的请求
 *
 * 仅对网络错误（NETWORK_ERROR）和超时（TIMEOUT）重试，
 * 不对 4xx 业务错误重试，避免副作用放大。
 * @typeParam T - 业务数据类型
 * @param config - Axios 请求配置
 * @param retryCount - 剩余重试次数，默认取 API_CONFIG.retryCount
 */
export async function requestWithRetry<T = unknown>(config: AxiosRequestConfig, retryCount: number = API_CONFIG.retryCount): Promise<T> {
  try {
    return await request<T>(config)
  } catch (err) {
    if (retryCount <= 0) throw err
    const apiError = err as ApiError
    // 仅对网络错误和超时重试，不对 4xx 业务错误重试
    if (apiError.code === 'NETWORK_ERROR' || apiError.code === 'TIMEOUT') {
      await new Promise((resolve) => setTimeout(resolve, API_CONFIG.retryDelay))
      return requestWithRetry<T>(config, retryCount - 1)
    }
    throw err
  }
}

export default http

export interface ApiFailureView {
  code: string
  message: string
  requestId?: string
  status?: number
  url?: string
}

export function toApiFailure(error: unknown): ApiFailureView {
  if (error instanceof ApiError) {
    return {
      code: error.code,
      message: error.message,
      requestId: error.requestId,
      status: error.status,
      url: error.url
    }
  }
  if (error instanceof Error) {
    return { code: 'UNKNOWN_ERROR', message: error.message }
  }
  return { code: 'UNKNOWN_ERROR', message: String(error) }
}
