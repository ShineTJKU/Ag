/**
 * useAnimatedNumber - 数字平滑滚动 hook
 * 用法：const display = useAnimatedNumber(() => store.value, { duration: 800, decimals: 0 })
 * 状态变化时使用 requestAnimationFrame + easeOutCubic 平滑过渡
 */
import { ref, watch, onUnmounted, type Ref } from 'vue'

export interface AnimatedNumberOptions {
  duration?: number
  decimals?: number
  easing?: (t: number) => number
}

const easeOutCubic = (t: number) => 1 - Math.pow(1 - t, 3)

export function useAnimatedNumber(
  source: () => number | undefined | null,
  options: AnimatedNumberOptions = {}
): Ref<number> {
  const { duration = 700, decimals = 0, easing = easeOutCubic } = options
  const display = ref<number>(Number(source() ?? 0))
  let rafId: number | null = null
  let fromValue = display.value
  let toValue = display.value
  let startTime = 0

  function tick(now: number) {
    const elapsed = now - startTime
    const t = Math.min(elapsed / duration, 1)
    const eased = easing(t)
    const current = fromValue + (toValue - fromValue) * eased
    display.value = decimals > 0 ? parseFloat(current.toFixed(decimals)) : Math.round(current)
    if (t < 1) {
      rafId = requestAnimationFrame(tick)
    } else {
      rafId = null
    }
  }

  watch(
    () => Number(source() ?? 0),
    (newVal) => {
      if (newVal === toValue) return
      toValue = newVal
      fromValue = display.value
      startTime = performance.now()
      if (rafId !== null) cancelAnimationFrame(rafId)
      rafId = requestAnimationFrame(tick)
    }
  )

  onUnmounted(() => {
    if (rafId !== null) cancelAnimationFrame(rafId)
  })

  return display
}
