import { ref, onBeforeUnmount, type Ref } from 'vue'
import { logger } from '@/utils/logger'

interface PollingOptions {
  interval: number  // 毫秒
  immediate?: boolean  // 是否立即执行一次，默认 true
  retryOnError?: boolean  // 出错是否重试，默认 true
  maxRetries?: number  // 最大重试次数，默认 3
  pauseWhenHidden?: boolean  // 标签页隐藏时暂停，默认 true
}

/**
 * 接口轮询 hook
 * @param fetcher 数据获取函数
 * @param options 轮询选项
 */
export function usePolling<T>(
  fetcher: () => Promise<T>,
  options: PollingOptions
) {
  const data: Ref<T | null> = ref(null)
  const error = ref<Error | null>(null)
  const isLoading = ref(false)
  const isPolling = ref(false)
  let timer: ReturnType<typeof setTimeout> | null = null
  let retryCount = 0
  let isPaused = false

  const scheduleNext = (delay: number) => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(execute, delay)
  }

  const execute = async () => {
    if (isPaused) return
    isLoading.value = true
    try {
      const result = await fetcher()
      data.value = result
      error.value = null
      retryCount = 0
    } catch (err) {
      error.value = err as Error
      logger.warn('Polling', `Error: ${(err as Error).message}`)
      if (options.retryOnError && retryCount < (options.maxRetries || 3)) {
        retryCount++
        // 重试时延长间隔
        const delay = options.interval * retryCount
        scheduleNext(delay)
        return
      }
    } finally {
      isLoading.value = false
    }
    if (isPolling.value) {
      scheduleNext(options.interval)
    }
  }

  const start = () => {
    if (isPolling.value) return
    isPolling.value = true
    isPaused = false
    if (options.immediate !== false) {
      execute()
    } else {
      scheduleNext(options.interval)
    }
  }

  const stop = () => {
    isPolling.value = false
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
  }

  const pause = () => {
    isPaused = true
  }

  const resume = () => {
    isPaused = false
    if (isPolling.value && !timer) {
      execute()
    }
  }

  // 标签页可见性
  if (options.pauseWhenHidden !== false) {
    const handleVisibility = () => {
      if (document.hidden) {
        pause()
      } else {
        resume()
      }
    }
    document.addEventListener('visibilitychange', handleVisibility)
    onBeforeUnmount(() => {
      document.removeEventListener('visibilitychange', handleVisibility)
    })
  }

  onBeforeUnmount(stop)

  return { data, error, isLoading, isPolling, start, stop, pause, resume }
}
