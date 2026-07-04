import { ref, onBeforeUnmount } from 'vue'

/**
 * RAF 循环 hook
 * @param callback 每帧回调（参数为 delta time 秒）
 * @param fps 目标 FPS（0 表示不限制，默认 0）
 */
export function useRafLoop(callback: (delta: number) => void, fps = 0) {
  const isRunning = ref(false)
  let rafId: number | null = null
  let lastTime = 0
  const frameInterval = fps > 0 ? 1000 / fps : 0

  const tick = (now: number) => {
    if (!isRunning.value) return
    const delta = (now - lastTime) / 1000
    if (frameInterval === 0 || delta * 1000 >= frameInterval) {
      callback(delta)
      lastTime = now
    }
    rafId = requestAnimationFrame(tick)
  }

  const start = () => {
    if (isRunning.value) return
    isRunning.value = true
    lastTime = performance.now()
    rafId = requestAnimationFrame(tick)
  }

  const stop = () => {
    isRunning.value = false
    if (rafId !== null) {
      cancelAnimationFrame(rafId)
      rafId = null
    }
  }

  // Visibility Pause：标签页隐藏时暂停，可见时恢复
  const handleVisibility = () => {
    if (document.hidden) {
      stop()
    } else if (!isRunning.value) {
      start()
    }
  }
  document.addEventListener('visibilitychange', handleVisibility)

  onBeforeUnmount(() => {
    stop()
    document.removeEventListener('visibilitychange', handleVisibility)
  })

  return { isRunning, start, stop }
}
