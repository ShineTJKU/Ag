import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

export type ApiErrorCategory =
  | 'TIMEOUT'
  | 'HTTP_4XX'
  | 'HTTP_5XX'
  | 'PROXY_ERROR'
  | 'SCHEMA_MISMATCH'
  | 'STALE_DATA'
  | 'REQUEST_ABORTED'
  | 'NETWORK_ERROR'
  | 'BUSINESS_ERROR'

export interface ApiErrorLogEntry {
  id: string
  source: 'FRONTEND_RUNTIME'
  category: ApiErrorCategory
  code: string
  message: string
  path: string
  method: string
  page: string
  status?: number
  requestId?: string
  timestamp: string
}

const MAX_ENTRIES = 200

export const useApiErrorLogStore = defineStore('apiErrorLog', () => {
  const entries = ref<ApiErrorLogEntry[]>([])

  const latestEntry = computed(() => entries.value[0] ?? null)
  const total = computed(() => entries.value.length)

  function capture(entry: Omit<ApiErrorLogEntry, 'id' | 'timestamp' | 'source'> & { timestamp?: string }): void {
    const next: ApiErrorLogEntry = {
      id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
      source: 'FRONTEND_RUNTIME',
      timestamp: entry.timestamp ?? new Date().toISOString(),
      ...entry
    }
    entries.value = [next, ...entries.value].slice(0, MAX_ENTRIES)
  }

  function clear(): void {
    entries.value = []
  }

  return {
    entries,
    latestEntry,
    total,
    capture,
    clear
  }
})
